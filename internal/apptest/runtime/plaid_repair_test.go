package runtime_test

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestPlaidRepairsAConnection(t *testing.T) {
	household := newPlaidHousehold(t)
	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{groceries()}}), 1, 0, 0)
	before := storedPlaidConnections(t, household.Client)
	household.needsRepair()

	started := household.startRepair()
	wantStart := `{"client_name":"Mina","language":"en","country_codes":["US"],"user":{"client_user_id":"mina-household"},` +
		`"access_token":"bank-access-token","update":{"account_selection_enabled":true},"hosted_link":{"url_lifetime_seconds":1800}}`
	if requests := plaidRequestsTo(household.plaid, "/link/token/create"); len(requests) != 1 || !sameJSON(t, requests[0].Body, wantStart) {
		t.Fatalf("Plaid requests = %+v, want one link token with %s", requests, wantStart)
	}
	if started.State != httpclient.ProviderSignInStatePending || started.ConnectionHandle == nil || *started.ConnectionHandle != "bank" {
		t.Fatalf("started repair = %+v, want pending for the connection", started)
	}
	household.plaid.AnswerLinkCheck(plaidLinkToken, apptest.PlaidLinkSessions(apptest.PlaidLinkSession{}))
	if checked := checkPlaidSignIn(t, household.Client, started.Handle); !reflect.DeepEqual(checked, started) {
		t.Fatalf("check while the person is still there = %+v, want it pending", checked)
	}

	household.finishRepair(household.bank.BankAccounts...)
	if repaired := checkPlaidSignIn(t, household.Client, started.Handle); repaired.State != httpclient.ProviderSignInStateRepaired || *repaired.ConnectionHandle != "bank" {
		t.Fatalf("check of a finished repair = %+v, want the connection repaired", repaired)
	}
	provider := getPlaid(t, household.Client)
	if len(provider.SignIns) != 0 || len(provider.Connections) != 1 || provider.Connections[0].Health != httpclient.ProviderConnectionHealthHealthy {
		t.Fatalf("Plaid = %+v, want one healthy connection and no sign-in in progress", provider)
	}
	if after := storedPlaidConnections(t, household.Client); !reflect.DeepEqual(after, before) {
		t.Fatalf("stored connections = %+v, want them as before the repair: %+v", after, before)
	}
	if exchanged := plaidRequestsTo(household.plaid, "/item/public_token/exchange"); len(exchanged) != 0 {
		t.Fatalf("exchanges = %+v, want none in a repair", exchanged)
	}
	household.requireCounts(household.load(apptest.PlaidPage{}), 0, 0, 0)
}

func TestPlaidRepairAddsNewlySharedAccounts(t *testing.T) {
	household := newPlaidHousehold(t)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{groceries()}})
	books := booksOf(t, household.Client)
	household.needsRepair()
	started := household.startRepair()

	// Plaid gave the checking account a new id, and the person shared a savings account in place of the card.
	shared := []apptest.PlaidBankAccount{
		{AccountID: "bank-checking-again", Name: "Everyday", LastDigits: "0101", Type: "depository", Subtype: "checking"},
		{AccountID: "bank-savings", Name: "Rainy Day", LastDigits: "0303", Type: "depository", Subtype: "savings"},
	}
	household.finishRepair(shared...)
	household.plaid.AnswerAccounts(household.bank, apptest.PlaidNoAnswer())
	failed, err := household.REST().CheckProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInCheckRequest{Handle: started.Handle})
	requireClientResponse(t, "check a repair whose accounts cannot be read", err, failed.StatusCode(), http.StatusConflict, failed.Body)
	if provider := getPlaid(t, household.Client); len(provider.Connections[0].BankAccounts) != 2 || !reflect.DeepEqual(provider.SignIns, []httpclient.ProviderSignIn{started}) {
		t.Fatalf("Plaid = %+v, want the repair still in progress", provider)
	}

	household.finishRepair(shared...)
	if repaired := checkPlaidSignIn(t, household.Client, started.Handle); repaired.State != httpclient.ProviderSignInStateRepaired {
		t.Fatalf("second check = %+v, want the connection repaired", repaired)
	}
	listed := getPlaid(t, household.Client).Connections[0].BankAccounts
	type listedAccount struct {
		name, digits, subtype, mapping, suggested string
	}
	got, handles := make([]listedAccount, 0, len(listed)), []string{}
	for _, account := range listed {
		view := listedAccount{name: account.Name, digits: *account.LastDigits, subtype: *account.Subtype, mapping: string(account.Mapping.State)}
		if account.SuggestedAccount != nil {
			view.suggested = account.SuggestedAccount.AccountName
		}
		got, handles = append(got, view), append(handles, account.Handle)
	}
	want := []listedAccount{
		{name: "Everyday", digits: "0101", subtype: "checking", mapping: "mapped"},
		{name: "Travel Card", digits: "0202", subtype: "credit card", mapping: "mapped"},
		{name: "Everyday", digits: "0101", subtype: "checking", mapping: "undecided", suggested: "checking:Everyday"},
		{name: "Rainy Day", digits: "0303", subtype: "savings", mapping: "undecided"},
	}
	if !reflect.DeepEqual(got, want) || len(slices.Compact(slices.Sorted(slices.Values(handles)))) != len(want) {
		t.Fatalf("bank accounts = %+v with handles %v, want %+v with a handle each", got, handles, want)
	}
	household.requireBooks(books...)
}

func TestPlaidLeavesAConnectionAsItIsWhenItsRepairIsNotFinished(t *testing.T) {
	household := newPlaidHousehold(t)
	before := storedPlaidConnections(t, household.Client)
	household.needsRepair()
	started := household.startRepair()

	household.plaid.AnswerLinkCheck(plaidLinkToken, apptest.PlaidLinkSessions(apptest.PlaidLinkSession{FinishedAt: "2026-08-14T12:05:00Z", Left: true}))
	if left := checkPlaidSignIn(t, household.Client, started.Handle); left.State != httpclient.ProviderSignInStateExited {
		t.Fatalf("check of a repair the person left = %+v, want exited", left)
	}
	provider := getPlaid(t, household.Client)
	if len(provider.SignIns) != 0 || provider.Connections[0].Health != httpclient.ProviderConnectionHealthNeedsRepair {
		t.Fatalf("Plaid = %+v, want the connection still in need of repair", provider)
	}
	if after := storedPlaidConnections(t, household.Client); !reflect.DeepEqual(after, before) {
		t.Fatalf("stored connections = %+v, want %+v", after, before)
	}
}

func TestPlaidRenewsAConsentThatExpiresSoon(t *testing.T) {
	household := newPlaidHousehold(t)
	household.plaid.AnswerItem(household.bank, apptest.PlaidItem("2026-08-20T00:00:00Z"))
	if connection := refreshPlaid(t, household.Client).Connections[0]; !connection.ConsentExpiring || connection.Health != httpclient.ProviderConnectionHealthHealthy {
		t.Fatalf("connection = %+v, want it healthy with a consent that expires soon", connection)
	}
	started := household.startRepair()
	household.finishRepair(household.bank.BankAccounts...)
	household.plaid.AnswerItem(household.bank, apptest.PlaidItem("2027-08-14T00:00:00Z"))

	checkPlaidSignIn(t, household.Client, started.Handle)
	connection := getPlaid(t, household.Client).Connections[0]
	if connection.ConsentExpiring || connection.ConsentExpiresAt == nil || !connection.ConsentExpiresAt.Equal(apptest.Timestamp("2027-08-14T00:00:00Z")) {
		t.Fatalf("connection = %+v, want the renewed consent", connection)
	}
}

func TestPlaidRepairNeedsAConnectionThatPlaidStillHas(t *testing.T) {
	household := newPlaidHousehold(t)
	household.plaid.AnswerRepairStart(household.bank, apptest.PlaidError(http.StatusBadRequest, "INVALID_INPUT", "INVALID_ACCESS_TOKEN"))
	for name, test := range map[string]struct {
		handle string
		status int
		want   string
	}{
		"unknown to Mina":  {handle: "another", status: http.StatusNotFound, want: "connection not found"},
		"unknown to Plaid": {handle: "bank", status: http.StatusConflict, want: "connect the bank again"},
	} {
		response, err := household.REST().StartProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInStartRequest{ConnectionHandle: &test.handle})
		requireClientResponse(t, name, err, response.StatusCode(), test.status, response.Body)
		if !strings.Contains(string(response.Body), test.want) {
			t.Fatalf("%s: refusal = %s, want it to say %q", name, response.Body, test.want)
		}
	}
}

func TestPlaidConnectsABankAgainAsNew(t *testing.T) {
	household := newPlaidHousehold(t)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{groceries()}})

	again := apptest.PreparedPlaidConnection("again",
		apptest.PlaidBankAccount{AccountID: "again-checking", Name: "Everyday", LastDigits: "0101", Type: "depository", Subtype: "checking"},
	)
	again.InstitutionID = household.bank.InstitutionID
	started := startPlaidSignIn(t, household.Client, household.plaid)
	finishPlaidSignIn(household.plaid, again)
	checkPlaidSignIn(t, household.Client, started.SignIn.Handle)
	connected := decidePlaidSignIn(t, household.Client, started.SignIn.Handle, true)

	bankAccount := getPlaid(t, household.Client).Connections[1].BankAccounts[0]
	if bankAccount.Mapping.State != httpclient.ProviderBankAccountMappingStateUndecided || bankAccount.SuggestedAccount == nil || bankAccount.SuggestedAccount.AccountId != household.checking.AccountId {
		t.Fatalf("bank account = %+v, want undecided with the Mina account of the old connection suggested", bankAccount)
	}
	suggested, err := household.REST().GetProviderSuggestedFirstDayWithResponse(context.Background(), httpclient.ProviderIdPlaid, &httpclient.GetProviderSuggestedFirstDayParams{AccountId: bankAccount.SuggestedAccount.AccountId})
	requireClientResponse(t, "suggest a first day", err, suggested.StatusCode(), http.StatusOK, suggested.Body)
	wantDay := httpclient.ProviderSuggestedFirstDay{FirstDay: apptest.Date("2026-08-04"), Basis: httpclient.ProviderFirstDayBasisNewestBankLine}
	if *suggested.JSON200 != wantDay {
		t.Fatalf("suggested first day = %+v, want the day after the newest posted bank line: %+v", *suggested.JSON200, wantDay)
	}

	moved := setPlaidMapping(t, household.Client, mapTo(*connected.ConnectionHandle, bankAccount.Handle, bankAccount.SuggestedAccount.AccountId, suggested.JSON200.FirstDay.String()))
	wantUnlinked := httpclient.ProviderUnlinkedBankAccount{ConnectionHandle: "bank", BankAccountHandle: bankChecking + "-handle", BankName: "Bank of bank", Name: "Everyday"}
	if moved.Unlinked == nil || *moved.Unlinked != wantUnlinked {
		t.Fatalf("unlinked = %+v, want %+v", moved.Unlinked, wantUnlinked)
	}
}

// needsRepair makes the bank ask for a new sign-in, and Mina learn of it.
func (h *plaidHousehold) needsRepair() {
	h.t.Helper()
	h.plaid.AnswerItem(h.bank, apptest.PlaidItemInError("ITEM_ERROR", "ITEM_LOGIN_REQUIRED"))
	if health := refreshPlaid(h.t, h.Client).Connections[0].Health; health != httpclient.ProviderConnectionHealthNeedsRepair {
		h.t.Fatalf("health = %s, want needs repair", health)
	}
}

func (h *plaidHousehold) startRepair() httpclient.ProviderSignIn {
	h.t.Helper()
	h.plaid.AnswerRepairStart(h.bank, apptest.PlaidLinkToken(plaidLinkToken, plaidAddress, plaidExpiration))
	response, err := h.REST().StartProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInStartRequest{ConnectionHandle: &h.bank.Handle})
	requireClientResponse(h.t, "start a repair", err, response.StatusCode(), http.StatusOK, response.Body)
	return response.JSON200.SignIn
}

// finishRepair scripts everything Plaid answers once the person has signed in again and shares accounts.
func (h *plaidHousehold) finishRepair(accounts ...apptest.PlaidBankAccount) {
	h.plaid.AnswerLinkCheck(plaidLinkToken, apptest.PlaidLinkSessions(apptest.PlaidLinkSession{FinishedAt: "2026-08-14T12:03:00Z"}))
	h.plaid.AnswerItem(h.bank, apptest.PlaidItem(""))
	h.plaid.AnswerAccounts(h.bank, sharedPlaidAccounts(accounts...))
}
