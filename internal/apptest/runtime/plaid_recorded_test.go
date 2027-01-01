package runtime_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

// recordedPlaidScenarios are the ones whose answers come from Plaid Sandbox. They check what holds for any bank data.
var recordedPlaidScenarios = []struct {
	name  string
	setup apptest.PlaidSetup
	run   func(*testing.T, *apptest.PlaidScenario)
}{
	{name: "import", setup: apptest.PlaidSetup{User: "user_good"}, run: importsTwoAccounts},
	// This test user has hundreds of transactions a month.
	{name: "updates", setup: apptest.PlaidSetup{User: "user_transactions_dynamic", HistoryDays: 2}, run: followsNewActivity},
	{name: "needs-repair", setup: apptest.PlaidSetup{User: "user_good", NeedsRepair: true}, run: skipsAConnectionThatNeedsRepair},
	{name: "disconnect", setup: apptest.PlaidSetup{User: "user_good"}, run: disconnectsABank},
	{name: "connect", run: connectsABank},
	{name: "repair", setup: apptest.PlaidSetup{User: "user_good", NeedsRepair: true}, run: repairsABank},
}

func TestPlaidRecorded(t *testing.T) {
	for _, recorded := range recordedPlaidScenarios {
		t.Run(recorded.name, func(t *testing.T) { recorded.run(t, apptest.ReplayPlaid(t, recorded.name)) })
	}
}

func newRecordedClient(t *testing.T, plaid *apptest.PlaidScenario, options ...apptest.Option) *apptest.Client {
	t.Helper()
	return newSharedClient(t, append([]apptest.Option{
		apptest.WithPlaidKeys(), apptest.WithPlaidSource(plaid), apptest.WithClock(apptest.NewFakeClock(plaid.Now)),
	}, options...)...)
}

// followsNewActivity loads twice, and new transactions arrive and pending ones post in between.
func followsNewActivity(t *testing.T, plaid *apptest.PlaidScenario) {
	client := newRecordedClient(t, plaid, apptest.WithPlaidConnections(plaid.Connection))
	account := client.Scenario().AccountWithCurrency("checking:Everyday", "USD")
	setPlaidMapping(t, client, mapTo(plaid.Connection.Handle, plaid.Connection.BankAccounts[0].Handle, account.AccountId, "2026-06-01"))
	connectionLoad(t, client.LoadPlaid(), plaid.Connection.Handle)
	first := bankLinesByID(activeTransactions(t, client))

	plaid.AddActivity()
	load := connectionLoad(t, client.LoadPlaid(), plaid.Connection.Handle)
	if load.SkipReason != nil || load.Added == 0 || load.Changed == 0 {
		t.Fatalf("load after new activity = %+v, want added and changed lines", load)
	}
	second := bankLinesByID(activeTransactions(t, client))
	posted := 0
	for id, before := range first {
		if before.PostedDate != nil {
			continue
		}
		if _, isStillThere := second[id]; isStillThere {
			continue
		}
		for _, after := range second {
			if after.RecordId == before.RecordId && after.PostedDate != nil && after.PendingDate != nil {
				posted++
				apptest.RequirePlaidObject(t, plaid, *after.ExternalId, after.ImportDetails.RawPayload)
			}
		}
	}
	if posted == 0 || len(second) != len(first)+load.Added-load.Deleted {
		t.Fatalf("%d of the pending lines posted, and %d lines became %d in %+v", posted, len(first), len(second), load)
	}
}

func bankLinesByID(transactions []httpclient.Transaction) map[string]httpclient.JournalRecord {
	lines := map[string]httpclient.JournalRecord{}
	for _, transaction := range transactions {
		for _, record := range transaction.Records {
			if record.ExternalId != nil {
				lines[*record.ExternalId] = record
			}
		}
	}

	return lines
}

func skipsAConnectionThatNeedsRepair(t *testing.T, plaid *apptest.PlaidScenario) {
	client := newRecordedClient(t, plaid, apptest.WithPlaidConnections(plaid.Connection))
	if connection := refreshPlaid(t, client).Connections[0]; connection.Health != httpclient.ProviderConnectionHealthNeedsRepair {
		t.Fatalf("connection = %+v, want it to need repair", connection)
	}
	requireSkipped(t, client.LoadPlaid(), plaid.Connection.Handle, httpclient.ConnectionLoadSkipReasonNeedsRepair)
}

func disconnectsABank(t *testing.T, plaid *apptest.PlaidScenario) {
	client := newRecordedClient(t, plaid, apptest.WithPlaidConnections(plaid.Connection))
	disconnectPlaid(t, client, plaid.Connection.Handle, http.StatusOK)
	if stored := storedPlaidConnections(t, client); len(stored) != 0 {
		t.Fatalf("stored connections = %+v, want none", stored)
	}
}

func connectsABank(t *testing.T, plaid *apptest.PlaidScenario) {
	client := newRecordedClient(t, plaid)
	started := startRecordedSignIn(t, client, httpclient.ProviderSignInStartRequest{})
	if pending := checkPlaidSignIn(t, client, started.SignIn.Handle); pending.State != httpclient.ProviderSignInStatePending {
		t.Fatalf("check before the sign-in = %+v, want it pending", pending)
	}

	plaid.SignIn(started.Address)
	connected := checkPlaidSignIn(t, client, started.SignIn.Handle)
	if connected.State != httpclient.ProviderSignInStateConnected || connected.ConnectionHandle == nil {
		t.Fatalf("check after the sign-in = %+v, want it connected", connected)
	}
	connections := getPlaid(t, client).Connections
	if len(connections) != 1 || connections[0].Handle != *connected.ConnectionHandle || connections[0].BankName == "" ||
		connections[0].Health != httpclient.ProviderConnectionHealthHealthy || len(connections[0].BankAccounts) == 0 {
		t.Fatalf("connections = %+v, want the new one, healthy and with its bank accounts", connections)
	}
	for _, account := range connections[0].BankAccounts {
		if account.Name == "" || account.Balance == nil || account.Mapping.State != httpclient.ProviderBankAccountMappingStateUndecided {
			t.Fatalf("bank account = %+v, want its name and balance, and no decision yet", account)
		}
	}
}

func repairsABank(t *testing.T, plaid *apptest.PlaidScenario) {
	client := newRecordedClient(t, plaid, apptest.WithPlaidConnections(plaid.Connection))
	if connection := refreshPlaid(t, client).Connections[0]; connection.Health != httpclient.ProviderConnectionHealthNeedsRepair {
		t.Fatalf("connection = %+v, want it to need repair", connection)
	}
	started := startRecordedSignIn(t, client, httpclient.ProviderSignInStartRequest{ConnectionHandle: &plaid.Connection.Handle})

	plaid.SignIn(started.Address)
	if repaired := checkPlaidSignIn(t, client, started.SignIn.Handle); repaired.State != httpclient.ProviderSignInStateRepaired {
		t.Fatalf("check after the sign-in = %+v, want it repaired", repaired)
	}
	connection := getPlaid(t, client).Connections[0]
	if connection.Handle != plaid.Connection.Handle || connection.Health != httpclient.ProviderConnectionHealthHealthy {
		t.Fatalf("connection = %+v, want the same one, healthy", connection)
	}
	if stored := storedPlaidConnections(t, client); len(stored) != 1 || stored[0].AccessToken != plaid.Connection.AccessToken {
		t.Fatal("the repair changed the stored connection's token")
	}
}

func startRecordedSignIn(t *testing.T, client *apptest.Client, request httpclient.ProviderSignInStartRequest) httpclient.ProviderStartedSignIn {
	t.Helper()
	response, err := client.REST().StartProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, request)
	requireClientResponse(t, "start a sign-in", err, response.StatusCode(), http.StatusOK, response.Body)
	if response.JSON200.Address == "" {
		t.Fatal("the started sign-in has no address")
	}

	return *response.JSON200
}
