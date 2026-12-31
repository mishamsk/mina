package runtime_test

import (
	"context"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestPlaidMapsBankAccounts(t *testing.T) {
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConnections(firstBank()))
	owned := client.Scenario().AccountWithCurrency("checking:Everyday", "USD")
	party := createSearchAccount(t, client, httpclient.CreateAccountRequest{Fqn: "person:Avery", AccountType: httpclient.WritableAccountTypeParty})
	flow := client.Scenario().Account("expense:Grocer")
	deleted := client.Scenario().AccountWithCurrency("checking:Closed", "USD")
	deleteAccount(t, client, deleted.AccountId)
	before := string(client.PlaidConfiguration())

	for name, test := range map[string]struct {
		request httpclient.ProviderMappingRequest
		status  int
	}{
		"unknown connection":         {request: mapTo("other", "first-checking-handle", owned.AccountId, "2026-06-01"), status: http.StatusNotFound},
		"unknown bank account":       {request: mapTo("first", "other", owned.AccountId, "2026-06-01"), status: http.StatusNotFound},
		"flow account":               {request: mapTo("first", "first-checking-handle", flow.AccountId, "2026-06-01"), status: http.StatusBadRequest},
		"deleted account":            {request: mapTo("first", "first-checking-handle", deleted.AccountId, "2026-06-01"), status: http.StatusNotFound},
		"mapped without first day":   {request: httpclient.ProviderMappingRequest{ConnectionHandle: "first", BankAccountHandle: "first-checking-handle", State: httpclient.ProviderBankAccountMappingStateMapped, AccountId: &owned.AccountId}, status: http.StatusBadRequest},
		"left out with an account":   {request: httpclient.ProviderMappingRequest{ConnectionHandle: "first", BankAccountHandle: "first-checking-handle", State: httpclient.ProviderBankAccountMappingStateDoNotImport, AccountId: &owned.AccountId}, status: http.StatusBadRequest},
		"undecided with a first day": {request: httpclient.ProviderMappingRequest{ConnectionHandle: "first", BankAccountHandle: "first-checking-handle", State: httpclient.ProviderBankAccountMappingStateUndecided, FirstDay: apptest.DatePtr("2026-06-01")}, status: http.StatusBadRequest},
	} {
		response, err := client.REST().SetProviderMappingWithResponse(context.Background(), httpclient.ProviderIdPlaid, test.request)
		requireClientResponse(t, name, err, response.StatusCode(), test.status, response.Body)
	}
	if after := string(client.PlaidConfiguration()); after != before {
		t.Fatalf("provider configuration after refused mappings = %s, want it unchanged", after)
	}

	mapped := setPlaidMapping(t, client, mapTo("first", "first-checking-handle", owned.AccountId, "2026-06-01"))
	wantMapping := httpclient.ProviderBankAccountMapping{
		State: httpclient.ProviderBankAccountMappingStateMapped, AccountId: &owned.AccountId, AccountName: apptest.StringPtr("checking:Everyday"), FirstDay: apptest.DatePtr("2026-06-01"),
	}
	if mapped.Unlinked != nil || mapped.BankAccount.Handle != "first-checking-handle" || !reflect.DeepEqual(mapped.BankAccount.Mapping, wantMapping) {
		t.Fatalf("mapping = %+v, want %+v with nothing unlinked", mapped, wantMapping)
	}
	setPlaidMapping(t, client, mapTo("first", "first-card-handle", party.AccountId, "2026-07-01"))
	accounts := getPlaid(t, client).Connections[0].BankAccounts
	if !reflect.DeepEqual(accounts[0].Mapping, wantMapping) || *accounts[1].Mapping.AccountId != party.AccountId {
		t.Fatalf("bank accounts = %+v, want both mapped", accounts)
	}
	stored := storedPlaidConnections(t, client)[0].BankAccounts[0].Mapping["account"].(map[string]any)
	if stored["name"] != "checking:Everyday" || stored["first_day"] != "2026-06-01" || stored["created_at"] == nil {
		t.Fatalf("stored mapping = %+v, want the account's name and creation time with the first day", stored)
	}

	leftOut := setPlaidMapping(t, client, httpclient.ProviderMappingRequest{
		ConnectionHandle: "first", BankAccountHandle: "first-card-handle", State: httpclient.ProviderBankAccountMappingStateDoNotImport,
	})
	if want := (httpclient.ProviderBankAccountMapping{State: httpclient.ProviderBankAccountMappingStateDoNotImport}); !reflect.DeepEqual(leftOut.BankAccount.Mapping, want) {
		t.Fatalf("mapping = %+v, want do not import", leftOut.BankAccount.Mapping)
	}
}

func TestPlaidMovesAFeedToAnotherBankAccount(t *testing.T) {
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConnections(firstBank(), apptest.PreparedPlaidConnection("second",
		apptest.PlaidBankAccount{AccountID: "second-checking", Name: "Other Checking", LastDigits: "0303", Type: "depository", Mapping: map[string]any{}},
	)))
	account := client.Scenario().AccountWithCurrency("checking:Everyday", "USD")
	mapping := func(connection int, bankAccount int) httpclient.ProviderBankAccountMappingState {
		return getPlaid(t, client).Connections[connection].BankAccounts[bankAccount].Mapping.State
	}

	setPlaidMapping(t, client, mapTo("first", "first-checking-handle", account.AccountId, "2026-06-01"))
	setPlaidMapping(t, client, httpclient.ProviderMappingRequest{ConnectionHandle: "first", BankAccountHandle: "first-checking-handle", State: httpclient.ProviderBankAccountMappingStateUndecided})
	if freed := setPlaidMapping(t, client, mapTo("first", "first-card-handle", account.AccountId, "2026-06-01")); freed.Unlinked != nil {
		t.Fatalf("mapping to an account that nothing feeds = %+v, want nothing unlinked", freed)
	}

	moved := setPlaidMapping(t, client, mapTo("second", "second-checking-handle", account.AccountId, "2026-06-01"))
	want := httpclient.ProviderUnlinkedBankAccount{ConnectionHandle: "first", BankAccountHandle: "first-card-handle", BankName: "Bank of first", Name: "Travel Card"}
	if moved.Unlinked == nil || *moved.Unlinked != want {
		t.Fatalf("unlinked = %+v, want %+v", moved.Unlinked, want)
	}
	if mapping(0, 0) != httpclient.ProviderBankAccountMappingStateUndecided || mapping(0, 1) != httpclient.ProviderBankAccountMappingStateUndecided || mapping(1, 0) != httpclient.ProviderBankAccountMappingStateMapped {
		t.Fatalf("connections = %+v, want only the last mapping", getPlaid(t, client).Connections)
	}
}

func TestPlaidMappingWaitsForItsAccount(t *testing.T) {
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConnections(firstBank()))
	gone := client.Scenario().AccountWithCurrency("checking:Gone", "USD")
	other := client.Scenario().AccountWithCurrency("checking:Other", "USD")
	setPlaidMapping(t, client, mapTo("first", "first-checking-handle", gone.AccountId, "2026-06-01"))
	deleteAccount(t, client, gone.AccountId)

	waiting := getPlaid(t, client).Connections[0].BankAccounts[0].Mapping
	if waiting.WaitingReason == nil || *waiting.WaitingReason != httpclient.ProviderMappingWaitingReasonAccountGone || *waiting.AccountName != "checking:Gone" {
		t.Fatalf("mapping = %+v, want it to wait because its account is gone, under the account's old name", waiting)
	}
	if mapped := setPlaidMapping(t, client, mapTo("first", "first-checking-handle", other.AccountId, "2026-06-01")); mapped.BankAccount.Mapping.WaitingReason != nil {
		t.Fatalf("mapping set again = %+v, want it to hold", mapped.BankAccount.Mapping)
	}
}

func TestPlaidMappingWaitsWhenItsAccountIsAnotherOne(t *testing.T) {
	database := filepath.Join(t.TempDir(), "mina.duckdb")
	client := newSharedClient(t, apptest.WithDatabasePath(database))
	account := client.Scenario().AccountWithCurrency("checking:Everyday", "USD")
	client.Close()
	bank := firstBank()
	bank.BankAccounts[0].Mapping = map[string]any{"account": map[string]any{
		"id": account.AccountId, "created_at": "2026-05-01T08:00:00Z", "name": "checking:Earlier", "first_day": "2026-06-01",
	}}
	client = newSharedClient(t, apptest.WithDatabasePath(database), apptest.WithPlaidKeys(), apptest.WithPlaidConnections(bank))

	waiting := getPlaid(t, client).Connections[0].BankAccounts[0].Mapping
	if waiting.WaitingReason == nil || *waiting.WaitingReason != httpclient.ProviderMappingWaitingReasonOtherAccount || *waiting.AccountName != "checking:Earlier" {
		t.Fatalf("mapping = %+v, want it to wait because the id belongs to another account", waiting)
	}
	confirmed := setPlaidMapping(t, client, mapTo("first", "first-checking-handle", account.AccountId, "2026-06-01")).BankAccount.Mapping
	if confirmed.WaitingReason != nil || *confirmed.AccountName != "checking:Everyday" {
		t.Fatalf("confirmed mapping = %+v, want it to hold", confirmed)
	}
}

func TestPlaidSuggestsTheAccountOfAnEarlierSignIn(t *testing.T) {
	earlier, again, elsewhere := firstBank(), firstBank(), firstBank()
	again.Handle, again.AccessToken, again.ItemID = "again", "again-access-token", "again-item"
	elsewhere.Handle, elsewhere.InstitutionID = "elsewhere", "elsewhere-institution"
	for _, connection := range []*apptest.PlaidConnection{&again, &elsewhere} {
		for index := range connection.BankAccounts {
			connection.BankAccounts[index].Handle = connection.Handle + "-" + connection.BankAccounts[index].Handle
			connection.BankAccounts[index].AccountID = connection.Handle + "-" + connection.BankAccounts[index].AccountID
		}
	}
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConnections(earlier, again, elsewhere))
	account := client.Scenario().AccountWithCurrency("checking:Everyday", "USD")
	setPlaidMapping(t, client, mapTo("first", "first-checking-handle", account.AccountId, "2026-06-01"))

	connections := getPlaid(t, client).Connections
	want := &httpclient.ProviderSuggestedAccount{AccountId: account.AccountId, AccountName: "checking:Everyday"}
	if got := connections[1].BankAccounts[0]; got.Mapping.State != httpclient.ProviderBankAccountMappingStateUndecided || !reflect.DeepEqual(got.SuggestedAccount, want) {
		t.Fatalf("bank account of the later sign-in = %+v, want undecided with %+v suggested", got, want)
	}
	for _, other := range []httpclient.ProviderBankAccount{connections[0].BankAccounts[0], connections[1].BankAccounts[1], connections[2].BankAccounts[0]} {
		if other.SuggestedAccount != nil {
			t.Fatalf("bank account = %+v, want no suggestion for a mapped one, one never mapped, or one at another bank", other)
		}
	}
}

func TestPlaidSuggestsTheFirstDayToImport(t *testing.T) {
	client := newSharedClient(t)
	refs := client.Scenario().TransactionRefs()
	empty := client.Scenario().AccountWithCurrency("checking:Empty", "USD")
	client.Scenario().BalancedTransaction(refs)

	for name, test := range map[string]struct {
		accountID int64
		want      httpclient.ProviderSuggestedFirstDay
	}{
		"after the newest posted record": {
			accountID: refs.CheckingAccountID,
			want:      httpclient.ProviderSuggestedFirstDay{FirstDay: apptest.Date("2024-01-03"), Basis: httpclient.ProviderFirstDayBasisNewestPostedRecord},
		},
		"two years back": {
			accountID: empty.AccountId,
			want:      httpclient.ProviderSuggestedFirstDay{FirstDay: apptest.Date("2024-08-14"), Basis: httpclient.ProviderFirstDayBasisNoPostedRecords},
		},
	} {
		response, err := client.REST().GetProviderSuggestedFirstDayWithResponse(context.Background(), httpclient.ProviderIdPlaid, &httpclient.GetProviderSuggestedFirstDayParams{AccountId: test.accountID})
		requireClientResponse(t, name, err, response.StatusCode(), http.StatusOK, response.Body)
		if *response.JSON200 != test.want {
			t.Fatalf("%s = %+v, want %+v", name, *response.JSON200, test.want)
		}
	}
	refused, err := client.REST().GetProviderSuggestedFirstDayWithResponse(context.Background(), httpclient.ProviderIdPlaid, &httpclient.GetProviderSuggestedFirstDayParams{AccountId: refs.MerchantAccountID})
	requireClientResponse(t, "suggest a first day for a flow account", err, refused.StatusCode(), http.StatusBadRequest, refused.Body)
}

func TestPlaidMappingSetInAOneShotSessionStays(t *testing.T) {
	database := filepath.Join(t.TempDir(), "mina.duckdb")
	oneShot := newSharedClient(t, apptest.WithOneShotExecutionProfile(), apptest.WithDatabasePath(database), apptest.WithPlaidKeys(), apptest.WithPlaidConnections(firstBank()))
	account := oneShot.Scenario().AccountWithCurrency("checking:Everyday", "USD")
	mapped := setPlaidMapping(t, oneShot, mapTo("first", "first-checking-handle", account.AccountId, "2026-06-01"))
	if stored := storedPlaidConnections(t, oneShot)[0].BankAccounts[0].Mapping["account"]; stored == nil {
		t.Fatal("provider configuration does not hold the mapping")
	}
	oneShot.Close()

	server := newSharedClient(t, apptest.WithDatabasePath(database), apptest.WithConfigDirectory(oneShot.ConfigDirectory()), apptest.WithPlaidKeys())
	if got := getPlaid(t, server).Connections[0].BankAccounts[0]; !reflect.DeepEqual(got, mapped.BankAccount) {
		t.Fatalf("bank account in a later process = %+v, want %+v", got, mapped.BankAccount)
	}
}

func TestPlaidMappingNeedsProviderConfiguration(t *testing.T) {
	client := newSharedClient(t)

	response, err := client.REST().SetProviderMappingWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderMappingRequest{
		ConnectionHandle: "any", BankAccountHandle: "any", State: httpclient.ProviderBankAccountMappingStateUndecided,
	})
	requireClientResponse(t, "set a mapping without keys", err, response.StatusCode(), http.StatusConflict, response.Body)
	if !strings.Contains(response.JSON409.Error.Message, "MINA_PLAID_CLIENT_ID") {
		t.Fatalf("refusal = %s, want the missing key", response.Body)
	}
}

func mapTo(connection string, bankAccount string, accountID int64, firstDay string) httpclient.ProviderMappingRequest {
	return httpclient.ProviderMappingRequest{
		ConnectionHandle: connection, BankAccountHandle: bankAccount,
		State: httpclient.ProviderBankAccountMappingStateMapped, AccountId: &accountID, FirstDay: apptest.DatePtr(firstDay),
	}
}

func setPlaidMapping(t *testing.T, client *apptest.Client, request httpclient.ProviderMappingRequest) httpclient.ProviderMappingResponse {
	t.Helper()
	response, err := client.REST().SetProviderMappingWithResponse(context.Background(), httpclient.ProviderIdPlaid, request)
	requireClientResponse(t, "set a mapping", err, response.StatusCode(), http.StatusOK, response.Body)
	return *response.JSON200
}
