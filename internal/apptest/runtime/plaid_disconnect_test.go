package runtime_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestPlaidDisconnectsWhenPlaidNoLongerHasTheConnection(t *testing.T) {
	for name, answer := range map[string]apptest.PlaidAnswer{
		"confirmed":      apptest.PlaidRemoved(),
		"already absent": apptest.PlaidError(http.StatusBadRequest, "ITEM_ERROR", "ITEM_NOT_FOUND"),
	} {
		t.Run(name, func(t *testing.T) {
			leaving, staying := apptest.PreparedPlaidConnection("leaving"), apptest.PreparedPlaidConnection("staying")
			plaid := apptest.NewFakePlaid(t)
			plaid.AnswerRemove(leaving, answer)
			client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConnections(leaving, staying), apptest.WithFakePlaid(plaid))

			response := disconnectPlaid(t, client, "leaving", http.StatusOK)
			if connections := response.JSON200.Connections; len(connections) != 1 || connections[0].Handle != "staying" {
				t.Fatalf("connections = %+v, want only the other one", connections)
			}
			if stored := storedPlaidConnections(t, client); len(stored) != 1 || stored[0].Handle != "staying" {
				t.Fatalf("stored connections = %+v, want only the other one", stored)
			}
			disconnectPlaid(t, client, "leaving", http.StatusNotFound)
		})
	}
}

func TestPlaidKeepsAConnectionThatPlaidDidNotRemove(t *testing.T) {
	connection := apptest.PreparedPlaidConnection("first")
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerRemove(connection, apptest.PlaidError(http.StatusInternalServerError, "API_ERROR", "INTERNAL_SERVER_ERROR"))
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConnections(connection), apptest.WithFakePlaid(plaid))
	before := string(client.PlaidConfiguration())

	response := disconnectPlaid(t, client, "first", http.StatusConflict)
	if message := response.JSON409.Error.Message; !strings.Contains(message, "try again") || strings.Contains(message, apptest.PlaidTestErrorMessage) {
		t.Fatalf("refusal = %q, want advice in Mina's own words", message)
	}
	if connections := getPlaid(t, client).Connections; len(connections) != 1 || string(client.PlaidConfiguration()) != before {
		t.Fatalf("connections = %+v, want the connection still there", connections)
	}
}

func TestPlaidDisconnectIsUnavailableInDemo(t *testing.T) {
	client := newSharedClient(t, apptest.WithDemo())

	response := disconnectPlaid(t, client, "any", http.StatusConflict)
	if !strings.Contains(response.JSON409.Error.Message, "unavailable in demo") {
		t.Fatalf("refusal = %s, want unavailable in demo", response.Body)
	}
}

func TestPlaidOperationsLeaveNothingPrivateInTheAuditLog(t *testing.T) {
	bank := firstBank()
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerRemove(bank, apptest.PlaidRemoved())
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithFakePlaid(plaid))
	started := startPlaidSignIn(t, client, plaid)
	finishPlaidSignIn(plaid, bank)
	connected := checkPlaidSignIn(t, client, started.SignIn.Handle)
	accounts := storedPlaidConnections(t, client)[0].BankAccounts
	mapped := client.Scenario().AccountWithCurrency("checking:Everyday", "USD")
	setPlaidMapping(t, client, mapTo(*connected.ConnectionHandle, accounts[0].Handle, mapped.AccountId, "2019-03-07"))
	refused, err := client.REST().SetProviderMappingWithResponse(context.Background(), httpclient.ProviderIdPlaid, mapTo(*connected.ConnectionHandle, "refused-handle", mapped.AccountId, "2019-03-07"))
	requireClientResponse(t, "map an unknown bank account", err, refused.StatusCode(), http.StatusNotFound, refused.Body)
	disconnectPlaid(t, client, *connected.ConnectionHandle, http.StatusOK)

	entries := listAPIAuditEntries(t, client, nil)
	if len(entries.Entries) != 6 {
		t.Fatalf("audit entries = %+v, want the start, the check, the new account, both mappings, and the disconnect", entries.Entries)
	}
	response, err := client.REST().ListAPIAuditEntriesWithResponse(context.Background(), nil)
	requireClientResponse(t, "read the audit log", err, response.StatusCode(), http.StatusOK, response.Body)
	private := []string{
		plaidLinkToken, plaidAddress, plaidPublicToken, bank.AccessToken, bank.ItemID, bank.InstitutionID,
		started.SignIn.Handle, *connected.ConnectionHandle, "refused-handle", "2019-03-07",
	}
	for _, account := range accounts {
		private = append(private, account.Handle, account.AccountID)
	}
	for _, value := range private {
		if strings.Contains(string(response.Body), value) {
			t.Fatalf("audit log holds %q: %s", value, response.Body)
		}
	}
}

func disconnectPlaid(t *testing.T, client *apptest.Client, handle string, wantStatus int) *httpclient.DisconnectProviderResponse {
	t.Helper()
	response, err := client.REST().DisconnectProviderWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderDisconnectRequest{ConnectionHandle: handle})
	requireClientResponse(t, "disconnect", err, response.StatusCode(), wantStatus, response.Body)
	return response
}
