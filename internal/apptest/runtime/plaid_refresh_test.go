package runtime_test

import (
	"bytes"
	"context"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestPlaidRefreshReadsHealthAndBalances(t *testing.T) {
	undecided := map[string]any{}
	connection := apptest.PreparedPlaidConnection("first",
		apptest.PlaidBankAccount{AccountID: "first-checking", Name: "Checking", Type: "depository", Mapping: undecided},
		apptest.PlaidBankAccount{AccountID: "first-card", Name: "Card", Type: "credit", Mapping: undecided},
		apptest.PlaidBankAccount{AccountID: "first-loan", Name: "Loan", Type: "loan", Mapping: undecided},
		apptest.PlaidBankAccount{AccountID: "first-silent", Name: "Silent", Type: "depository", Mapping: undecided},
		apptest.PlaidBankAccount{AccountID: "first-points", Name: "Points", Type: "other", Mapping: undecided},
	)
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerItem(connection, apptest.PlaidItem("2026-10-01T09:30:00Z"))
	plaid.AnswerAccounts(connection, apptest.PlaidAccounts(
		apptest.PlaidAccount{AccountID: "first-checking", Type: "depository", Current: "1203.42", Currency: "USD"},
		apptest.PlaidAccount{AccountID: "first-card", Type: "credit", Current: "410", Currency: "USD"},
		apptest.PlaidAccount{AccountID: "first-loan", Type: "loan", Current: "65262.01", Currency: "USD"},
		apptest.PlaidAccount{AccountID: "first-silent", Type: "depository", Currency: "USD"},
		apptest.PlaidAccount{AccountID: "first-points", Type: "other", Current: "7", Unofficial: "PTS"},
		apptest.PlaidAccount{AccountID: "first-new", Type: "depository", Current: "55", Currency: "USD"},
	))
	clock := apptest.NewFakeClock(apptest.Timestamp("2026-08-14T12:00:00Z"))
	client := newSharedClient(t, apptest.WithClock(clock), apptest.WithPlaidKeys(), apptest.WithPlaidConnections(connection), apptest.WithFakePlaid(plaid))

	refreshed := refreshPlaid(t, client)
	if len(refreshed.Connections) != 1 {
		t.Fatalf("connections = %+v, want one", refreshed.Connections)
	}
	got := refreshed.Connections[0]
	if got.Health != httpclient.ProviderConnectionHealthHealthy || got.RepairReason != nil || got.LastError != nil {
		t.Fatalf("connection = %+v, want healthy without an error", got)
	}
	if got.ConsentExpiresAt == nil || !got.ConsentExpiresAt.Equal(apptest.Timestamp("2026-10-01T09:30:00Z")) || got.ConsentExpiring {
		t.Fatalf("consent = %v, expiring %t; want the bank's date, not expiring yet", got.ConsentExpiresAt, got.ConsentExpiring)
	}
	balance := func(amount string) *httpclient.ProviderBankAccountBalance {
		return &httpclient.ProviderBankAccountBalance{Amount: amount, Currency: "USD", ReadAt: apptest.Timestamp("2026-08-14T12:00:00Z")}
	}
	want := map[string]*httpclient.ProviderBankAccountBalance{
		"Checking": balance("1203.42000000"), "Card": balance("-410.00000000"), "Loan": balance("-65262.01000000"), "Silent": nil, "Points": nil,
	}
	balances := map[string]*httpclient.ProviderBankAccountBalance{}
	for _, account := range got.BankAccounts {
		balances[account.Name] = account.Balance
	}
	if !reflect.DeepEqual(balances, want) {
		t.Fatalf("balances = %+v, want %+v", balances, want)
	}

	clock.Set(apptest.Timestamp("2026-09-01T09:29:00Z"))
	if getPlaid(t, client).Connections[0].ConsentExpiring {
		t.Fatal("consent is reported as expiring more than 30 days ahead")
	}
	clock.Set(apptest.Timestamp("2026-09-01T09:31:00Z"))
	if !getPlaid(t, client).Connections[0].ConsentExpiring {
		t.Fatal("consent is not reported as expiring within 30 days")
	}
}

func TestPlaidRefreshReportsConnectionsToRepair(t *testing.T) {
	inside, called, gone := apptest.PreparedPlaidConnection("inside"), apptest.PreparedPlaidConnection("called"), apptest.PreparedPlaidConnection("gone")
	// No connection has a balance answer, so asking for one fails the test.
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerItem(inside, apptest.PlaidItemInError("ITEM_ERROR", "ITEM_LOGIN_REQUIRED"))
	plaid.AnswerItem(called, apptest.PlaidError(http.StatusBadRequest, "ITEM_ERROR", "ITEM_LOGIN_REQUIRED"))
	plaid.AnswerItem(gone, apptest.PlaidError(http.StatusBadRequest, "ITEM_ERROR", "ITEM_NOT_FOUND"))
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConnections(inside, called, gone), apptest.WithFakePlaid(plaid))

	want := []httpclient.ProviderConnectionRepairReason{
		httpclient.ProviderConnectionRepairReasonSignInRequired, httpclient.ProviderConnectionRepairReasonSignInRequired, httpclient.ProviderConnectionRepairReasonConnectionGone,
	}
	for index, connection := range refreshPlaid(t, client).Connections {
		if connection.Health != httpclient.ProviderConnectionHealthNeedsRepair || connection.LastError != nil ||
			connection.RepairReason == nil || *connection.RepairReason != want[index] {
			t.Fatalf("connection = %+v, want needs repair because of %q", connection, want[index])
		}
	}
}

func TestPlaidRefreshCarriesOnPastAFailedConnection(t *testing.T) {
	for name, test := range map[string]struct {
		fail func(*apptest.FakePlaid, apptest.PlaidConnection)
		want httpclient.ProviderConnectionErrorKind
	}{
		"institution error": {
			fail: func(plaid *apptest.FakePlaid, connection apptest.PlaidConnection) {
				plaid.AnswerAccounts(connection, apptest.PlaidError(http.StatusBadRequest, "INSTITUTION_ERROR", "INSTITUTION_NOT_RESPONDING"))
			},
			want: httpclient.ProviderConnectionErrorKindBankUnavailable,
		},
		"rate limit": {
			fail: func(plaid *apptest.FakePlaid, connection apptest.PlaidConnection) {
				plaid.AnswerItem(connection, apptest.PlaidError(http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "ITEM_GET_LIMIT"))
			},
			want: httpclient.ProviderConnectionErrorKindTryLater,
		},
		"no answer": {
			fail: func(plaid *apptest.FakePlaid, connection apptest.PlaidConnection) {
				plaid.AnswerItem(connection, apptest.PlaidNoAnswer())
			},
			want: httpclient.ProviderConnectionErrorKindTryLater,
		},
	} {
		t.Run(name, func(t *testing.T) {
			failing, working := apptest.PreparedPlaidConnection("failing"), apptest.PreparedPlaidConnection("working")
			plaid := apptest.NewFakePlaid(t)
			for _, connection := range []apptest.PlaidConnection{failing, working} {
				plaid.AnswerItem(connection, apptest.PlaidItem(""))
				plaid.AnswerAccounts(connection, apptest.PlaidAccounts())
			}
			test.fail(plaid, failing)
			client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConnections(failing, working), apptest.WithFakePlaid(plaid))

			connections := refreshPlaid(t, client).Connections
			wantError := httpclient.ProviderConnectionError{Kind: test.want, OccurredAt: apptest.Timestamp("2026-08-14T12:00:00Z")}
			if connections[0].LastError == nil || *connections[0].LastError != wantError {
				t.Fatalf("last error = %+v, want %+v", connections[0].LastError, wantError)
			}
			if connections[1].Health != httpclient.ProviderConnectionHealthHealthy || connections[1].LastError != nil {
				t.Fatalf("the other connection = %+v, want it refreshed", connections[1])
			}

			plaid.AnswerItem(failing, apptest.PlaidItem(""))
			plaid.AnswerAccounts(failing, apptest.PlaidAccounts())
			recovered := refreshPlaid(t, client).Connections[0]
			if recovered.Health != httpclient.ProviderConnectionHealthHealthy || recovered.LastError != nil {
				t.Fatalf("connection after a successful refresh = %+v, want healthy without an error", recovered)
			}
		})
	}
}

func TestPlaidRefreshReportsRejectedKeys(t *testing.T) {
	connection := apptest.PreparedPlaidConnection("first")
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerItem(connection, apptest.PlaidError(http.StatusBadRequest, "INVALID_INPUT", "INVALID_API_KEYS"))
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConnections(connection), apptest.WithFakePlaid(plaid))

	got := refreshPlaid(t, client).Connections[0]
	if got.Health != httpclient.ProviderConnectionHealthNotChecked || got.LastError == nil || got.LastError.Kind != httpclient.ProviderConnectionErrorKindNotConfigured {
		t.Fatalf("connection = %+v, want not checked with rejected keys as its last error", got)
	}
}

func TestPlaidKeepsWhatARefreshFoundWithoutRawErrors(t *testing.T) {
	healthy, failing, broken := apptest.PreparedPlaidConnection("healthy",
		apptest.PlaidBankAccount{AccountID: "healthy-checking", Name: "Checking", Type: "depository", Mapping: map[string]any{}},
	), apptest.PreparedPlaidConnection("failing"), apptest.PreparedPlaidConnection("broken")
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerItem(healthy, apptest.PlaidItem("2026-08-20T00:00:00Z"))
	plaid.AnswerAccounts(healthy, apptest.PlaidAccounts(apptest.PlaidAccount{AccountID: "healthy-checking", Type: "depository", Current: "12.5", Currency: "USD"}))
	plaid.AnswerItem(failing, apptest.PlaidError(http.StatusInternalServerError, "API_ERROR", "INTERNAL_SERVER_ERROR"))
	plaid.AnswerItem(broken, apptest.PlaidItemInError("ITEM_ERROR", "ITEM_LOGIN_REQUIRED"))
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConnections(healthy, failing, broken), apptest.WithFakePlaid(plaid))

	refreshed, err := client.REST().RefreshProviderWithResponse(context.Background(), httpclient.ProviderIdPlaid)
	requireClientResponse(t, "refresh Plaid", err, refreshed.StatusCode(), http.StatusOK, refreshed.Body)
	asked := len(plaid.Requests())
	read, err := client.REST().GetProviderWithResponse(context.Background(), httpclient.ProviderIdPlaid)
	requireClientResponse(t, "read Plaid", err, read.StatusCode(), http.StatusOK, read.Body)

	if !reflect.DeepEqual(read.JSON200, refreshed.JSON200) || len(plaid.Requests()) != asked {
		t.Fatalf("read after a refresh = %s, want what the refresh answered, %s, without another Plaid request", read.Body, refreshed.Body)
	}
	kept := read.JSON200.Connections
	if kept[0].BankAccounts[0].Balance == nil || kept[0].ConsentExpiresAt == nil || kept[1].LastError == nil || kept[2].Health != httpclient.ProviderConnectionHealthNeedsRepair {
		t.Fatalf("connections = %s, want the balance, consent expiry, last error, and health of the refresh", read.Body)
	}
	for _, raw := range []string{apptest.PlaidTestErrorMessage, apptest.PlaidTestRequestID} {
		if bytes.Contains(refreshed.Body, []byte(raw)) || bytes.Contains(read.Body, []byte(raw)) {
			t.Fatalf("Plaid's raw error %q reached an answer", raw)
		}
	}
}

func TestPlaidRefreshIsRefusedUnlessReady(t *testing.T) {
	prepared := apptest.WithPlaidConnections(apptest.PreparedPlaidConnection("first"))
	for name, test := range map[string]struct {
		options []apptest.Option
		reason  string
	}{
		"missing key":              {options: []apptest.Option{apptest.WithPlaidKeyValues(apptest.PlaidTestClientID, ""), prepared}, reason: "MINA_PLAID_SECRET"},
		"unreadable configuration": {options: []apptest.Option{apptest.WithPlaidKeys(), apptest.WithPlaidConfiguration("not JSON")}, reason: "provider configuration"},
		"demo":                     {options: []apptest.Option{apptest.WithDemo(), apptest.WithPlaidKeys(), prepared}, reason: "unavailable in demo"},
	} {
		t.Run(name, func(t *testing.T) {
			client := newSharedClient(t, test.options...)

			response, err := client.REST().RefreshProviderWithResponse(context.Background(), httpclient.ProviderIdPlaid)
			requireClientResponse(t, "refresh Plaid", err, response.StatusCode(), http.StatusConflict, response.Body)
			if response.JSON409.Error.Code != httpclient.APIErrorCodeConflict || !strings.Contains(response.JSON409.Error.Message, test.reason) {
				t.Fatalf("refusal = %s, want a conflict that says %q", response.Body, test.reason)
			}
		})
	}
}

func TestPlaidRefreshAnswersInAOneShotSession(t *testing.T) {
	connection := apptest.PreparedPlaidConnection("first")
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerItem(connection, apptest.PlaidItem(""))
	plaid.AnswerAccounts(connection, apptest.PlaidAccounts())
	client := newSharedClient(t,
		apptest.WithOneShotExecutionProfile(),
		apptest.WithDatabasePath(filepath.Join(t.TempDir(), "mina.duckdb")),
		apptest.WithPlaidKeys(), apptest.WithPlaidConnections(connection), apptest.WithFakePlaid(plaid),
	)

	if got := refreshPlaid(t, client).Connections[0]; got.Health != httpclient.ProviderConnectionHealthHealthy {
		t.Fatalf("one-shot refresh = %+v, want the refreshed health", got)
	}
}

func TestPlaidRefreshSendsTheConfiguredKeysToTheConfiguredEnvironment(t *testing.T) {
	for environment, test := range map[string]struct {
		host  string
		other string
	}{
		"sandbox":    {host: "sandbox.plaid.com", other: "production"},
		"production": {host: "production.plaid.com", other: "sandbox"},
	} {
		t.Run(environment, func(t *testing.T) {
			running, otherEnvironment, otherClient := apptest.PreparedPlaidConnection("running"), apptest.PreparedPlaidConnection("other-environment"), apptest.PreparedPlaidConnection("other-client")
			running.Environment, otherEnvironment.Environment, otherClient.Environment = environment, test.other, environment
			otherClient.ClientIDDigest = apptest.PlaidClientIDDigest("another-client-id")
			// The two connections that do not count have no answers, so asking about one fails the test.
			plaid := apptest.NewFakePlaid(t)
			plaid.AnswerItem(running, apptest.PlaidItem(""))
			plaid.AnswerAccounts(running, apptest.PlaidAccounts())
			client := newSharedClient(t, apptest.WithPlaidEnvironment(environment), apptest.WithPlaidKeys(),
				apptest.WithPlaidConnections(otherEnvironment, running, otherClient), apptest.WithFakePlaid(plaid))

			refreshPlaid(t, client)
			request := apptest.PlaidRequest{
				Host: test.host, Path: "/item/get", AccessToken: running.AccessToken,
				ClientID: apptest.PlaidTestClientID, Secret: apptest.PlaidTestSecret, Version: "2020-09-14",
			}
			accounts := request
			accounts.Path = "/accounts/get"
			if got, want := plaid.Requests(), []apptest.PlaidRequest{request, accounts}; !reflect.DeepEqual(got, want) {
				t.Fatalf("Plaid requests = %+v, want %+v", got, want)
			}
		})
	}
}

func TestPlaidForgetsARefreshOnRestart(t *testing.T) {
	connection := apptest.PreparedPlaidConnection("first",
		apptest.PlaidBankAccount{AccountID: "first-checking", Name: "Checking", Type: "depository", Mapping: map[string]any{}},
	)
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerItem(connection, apptest.PlaidItem("2026-08-20T00:00:00Z"))
	plaid.AnswerAccounts(connection, apptest.PlaidAccounts(apptest.PlaidAccount{AccountID: "first-checking", Type: "depository", Current: "12.5", Currency: "USD"}))
	database := filepath.Join(t.TempDir(), "mina.duckdb")
	client := newSharedClient(t, apptest.WithDatabasePath(database), apptest.WithPlaidKeys(), apptest.WithPlaidConnections(connection), apptest.WithFakePlaid(plaid))
	prepared := client.PlaidConfiguration()
	if got := refreshPlaid(t, client).Connections[0]; got.BankAccounts[0].Balance == nil {
		t.Fatalf("refreshed connection = %+v, want a balance", got)
	}
	client.Close()

	restarted := newSharedClient(t, apptest.WithDatabasePath(database), apptest.WithConfigDirectory(client.ConfigDirectory()), apptest.WithPlaidKeys())
	got := getPlaid(t, restarted).Connections[0]
	if got.Health != httpclient.ProviderConnectionHealthNotChecked || got.ConsentExpiresAt != nil || got.BankAccounts[0].Balance != nil {
		t.Fatalf("connection after a restart = %+v, want nothing of the refresh", got)
	}
	if !bytes.Equal(restarted.PlaidConfiguration(), prepared) {
		t.Fatal("provider configuration changed")
	}
}

func TestPlaidRefreshIsAuditedWithoutBodies(t *testing.T) {
	connection := apptest.PreparedPlaidConnection("first")
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerItem(connection, apptest.PlaidItem(""))
	plaid.AnswerAccounts(connection, apptest.PlaidAccounts())
	for name, test := range map[string]struct {
		options []apptest.Option
		status  int
	}{
		"refreshed": {options: []apptest.Option{apptest.WithPlaidKeys(), apptest.WithPlaidConnections(connection), apptest.WithFakePlaid(plaid)}, status: http.StatusOK},
		"refused":   {status: http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			client := newSharedClient(t, test.options...)
			response, err := client.REST().RefreshProviderWithResponse(context.Background(), httpclient.ProviderIdPlaid)
			requireClientResponse(t, "refresh Plaid", err, response.StatusCode(), test.status, response.Body)

			operation := "refreshProvider"
			entries := listAPIAuditEntries(t, client, &httpclient.ListAPIAuditEntriesParams{OperationId: &operation})
			if len(entries.Entries) != 1 || entries.Entries[0].ResponseStatus != test.status {
				t.Fatalf("audit entries = %+v, want one with status %d", entries.Entries, test.status)
			}
			if entry := entries.Entries[0]; entry.RequestJsonPresent || entry.ResponseJsonPresent {
				t.Fatalf("audit entry = %+v, want neither body", entry)
			}
		})
	}
}

func refreshPlaid(t *testing.T, client *apptest.Client) *httpclient.ProviderResponse {
	t.Helper()
	response, err := client.REST().RefreshProviderWithResponse(context.Background(), httpclient.ProviderIdPlaid)
	requireClientResponse(t, "refresh Plaid", err, response.StatusCode(), http.StatusOK, response.Body)
	return response.JSON200
}
