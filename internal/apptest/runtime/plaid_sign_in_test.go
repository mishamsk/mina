package runtime_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

const (
	plaidLinkToken   = "first-link-token"
	plaidAddress     = "https://secure.plaid.example/hl/first-address"
	plaidPublicToken = "first-public-token"
	plaidExpiration  = "2026-08-14T12:30:00Z"
)

// firstBank is the connection that a sign-in scripted by finishPlaidSignIn makes, apart from its handles.
func firstBank() apptest.PlaidConnection {
	return apptest.PreparedPlaidConnection("first",
		apptest.PlaidBankAccount{AccountID: "first-checking", Name: "Everyday Checking", LastDigits: "0101", Type: "depository", Subtype: "checking", Mapping: map[string]any{}},
		apptest.PlaidBankAccount{AccountID: "first-card", Name: "Travel Card", LastDigits: "0202", Type: "credit", Subtype: "credit card", Mapping: map[string]any{}},
	)
}

func TestPlaidConnectsABank(t *testing.T) {
	bank := firstBank()
	otherEnvironment := apptest.PreparedPlaidConnection("other-environment")
	otherEnvironment.Environment = "production"
	plaid := apptest.NewFakePlaid(t)
	database := filepath.Join(t.TempDir(), "mina.duckdb")
	client := newSharedClient(t, apptest.WithDatabasePath(database), apptest.WithPlaidKeys(), apptest.WithPlaidConnections(otherEnvironment), apptest.WithFakePlaid(plaid))

	started := startPlaidSignIn(t, client, plaid)
	if started.Address != plaidAddress || started.SignIn.State != httpclient.ProviderSignInStatePending || !started.SignIn.ExpiresAt.Equal(apptest.Timestamp(plaidExpiration)) {
		t.Fatalf("started sign-in = %+v, want pending with Plaid's address and expiry", started)
	}
	wantStart := `{"client_name":"Mina","language":"en","country_codes":["US"],"user":{"client_user_id":"mina-household"},` +
		`"products":["transactions"],"hosted_link":{"url_lifetime_seconds":1800},"transactions":{"days_requested":730}}`
	if requests := plaid.Requests(); len(requests) != 1 || !sameJSON(t, requests[0].Body, wantStart) {
		t.Fatalf("Plaid requests = %+v, want one link token with %s", requests, wantStart)
	}
	if listed := getPlaid(t, client).SignIns; !reflect.DeepEqual(listed, []httpclient.ProviderSignIn{started.SignIn}) {
		t.Fatalf("sign-ins = %+v, want the started one", listed)
	}

	for name, sessions := range map[string][]apptest.PlaidLinkSession{
		"not opened": nil,
		"open":       {{}},
		"left once and opened again": {
			{FinishedAt: "2026-08-14T12:05:00Z", Left: true}, {},
		},
	} {
		plaid.AnswerLinkCheck(plaidLinkToken, apptest.PlaidLinkSessions(sessions...))
		if checked := checkPlaidSignIn(t, client, started.SignIn.Handle); !reflect.DeepEqual(checked, started.SignIn) {
			t.Fatalf("check of a sign-in page that is %s = %+v, want it pending", name, checked)
		}
	}

	finishPlaidSignIn(plaid, bank)
	connected := checkPlaidSignIn(t, client, started.SignIn.Handle)
	if connected.State != httpclient.ProviderSignInStateConnected || connected.ConnectionHandle == nil || len(connected.Matches) != 0 {
		t.Fatalf("check of a finished sign-in = %+v, want connected", connected)
	}
	provider := getPlaid(t, client)
	if len(provider.SignIns) != 0 || len(provider.Connections) != 1 {
		t.Fatalf("Plaid = %+v, want one connection and no sign-in in progress", provider)
	}
	got := provider.Connections[0]
	if got.Handle != *connected.ConnectionHandle || got.BankName != "Bank of first" || got.Health != httpclient.ProviderConnectionHealthHealthy ||
		len(got.BankAccounts) != 2 || got.BankAccounts[0].Mapping.State != httpclient.ProviderBankAccountMappingStateUndecided || got.BankAccounts[0].Balance == nil {
		t.Fatalf("connection = %+v, want the bank, healthy, with undecided accounts and a balance", got)
	}

	stored := storedPlaidConnections(t, client)
	if len(stored) != 2 || !reflect.DeepEqual(stored[0], otherEnvironment) {
		t.Fatalf("stored connections = %+v, want the other environment's one untouched, then the new one", stored)
	}
	want := bank
	want.Handle = got.Handle
	want.BankAccounts = slices.Clone(bank.BankAccounts)
	for index, account := range stored[1].BankAccounts {
		if account.Handle == "" {
			t.Fatalf("stored bank account = %+v, want a handle", account)
		}
		want.BankAccounts[index].Handle = account.Handle
	}
	if !reflect.DeepEqual(stored[1], want) {
		t.Fatalf("stored connection = %+v, want %+v", stored[1], want)
	}
	info, err := os.Stat(filepath.Join(client.ConfigDirectory(), "provider-plaid.json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("provider configuration = %v, %v; want it readable and writable by its owner only", info, err)
	}

	asked := len(plaid.Requests())
	if again := checkPlaidSignIn(t, client, started.SignIn.Handle); !reflect.DeepEqual(again, connected) || len(plaid.Requests()) != asked {
		t.Fatalf("second check = %+v, want %+v without another Plaid request", again, connected)
	}

	client.Close()
	restarted := newSharedClient(t, apptest.WithDatabasePath(database), apptest.WithConfigDirectory(client.ConfigDirectory()), apptest.WithPlaidKeys())
	if connections := getPlaid(t, restarted).Connections; len(connections) != 1 || connections[0].Handle != got.Handle {
		t.Fatalf("connections after a restart = %+v, want the new one", connections)
	}
}

func TestPlaidForgetsASignInOnRestart(t *testing.T) {
	plaid := apptest.NewFakePlaid(t)
	database := filepath.Join(t.TempDir(), "mina.duckdb")
	client := newSharedClient(t, apptest.WithDatabasePath(database), apptest.WithPlaidKeys(), apptest.WithFakePlaid(plaid))
	started := startPlaidSignIn(t, client, plaid)
	client.Close()

	restarted := newSharedClient(t, apptest.WithDatabasePath(database), apptest.WithConfigDirectory(client.ConfigDirectory()), apptest.WithPlaidKeys(), apptest.WithFakePlaid(plaid))
	if listed := getPlaid(t, restarted).SignIns; len(listed) != 0 {
		t.Fatalf("sign-ins after a restart = %+v, want none", listed)
	}
	response, err := restarted.REST().CheckProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInCheckRequest{Handle: started.SignIn.Handle})
	requireClientResponse(t, "check a forgotten sign-in", err, response.StatusCode(), http.StatusNotFound, response.Body)
}

func TestPlaidAsksBeforeConnectingABankAgain(t *testing.T) {
	existing := apptest.PreparedPlaidConnection("existing", apptest.PlaidBankAccount{
		AccountID: "existing-checking", Name: "Everyday Checking", LastDigits: "0101", Type: "depository", Mapping: map[string]any{},
	})
	existing.InstitutionID = "first-institution"
	for name, test := range map[string]struct {
		accept      bool
		state       httpclient.ProviderSignInState
		connections int
	}{
		"accepted": {accept: true, state: httpclient.ProviderSignInStateConnected, connections: 2},
		"declined": {accept: false, state: httpclient.ProviderSignInStateDeclined, connections: 1},
	} {
		t.Run(name, func(t *testing.T) {
			plaid := apptest.NewFakePlaid(t)
			client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConnections(existing), apptest.WithFakePlaid(plaid))
			started := startPlaidSignIn(t, client, plaid)
			finishPlaidSignIn(plaid, firstBank())

			waiting := checkPlaidSignIn(t, client, started.SignIn.Handle)
			wantMatches := []httpclient.ProviderSignInMatch{{
				ConnectionHandle: "existing", BankName: "Bank of existing", AccountName: "Everyday Checking", LastDigits: apptest.StringPtr("0101"),
			}}
			if waiting.State != httpclient.ProviderSignInStateLooksLikeExisting || !reflect.DeepEqual(waiting.Matches, wantMatches) {
				t.Fatalf("check = %+v, want it to look like %+v", waiting, wantMatches)
			}
			if listed := getPlaid(t, client).SignIns; !reflect.DeepEqual(listed, []httpclient.ProviderSignIn{waiting}) {
				t.Fatalf("sign-ins = %+v, want the one that waits for an answer", listed)
			}
			if exchanged := plaidRequestsTo(plaid, "/item/public_token/exchange"); len(exchanged) != 0 {
				t.Fatalf("exchanges before an answer = %+v, want none", exchanged)
			}

			// The bank cancelled its older sign-in when the person signed in again.
			plaid.AnswerItem(existing, apptest.PlaidItemInError("ITEM_ERROR", "ITEM_LOGIN_REQUIRED"))
			decided := decidePlaidSignIn(t, client, started.SignIn.Handle, test.accept)
			if decided.State != test.state || len(decided.Matches) != 0 {
				t.Fatalf("answer = %+v, want %s", decided, test.state)
			}
			provider := getPlaid(t, client)
			if len(provider.SignIns) != 0 || len(provider.Connections) != test.connections || len(storedPlaidConnections(t, client)) != test.connections {
				t.Fatalf("Plaid = %+v, want %d connections and no sign-in in progress", provider, test.connections)
			}
			if provider.Connections[0].Health != httpclient.ProviderConnectionHealthNeedsRepair {
				t.Fatalf("existing connection = %+v, want its health read again", provider.Connections[0])
			}
			if exchanged := plaidRequestsTo(plaid, "/item/public_token/exchange"); len(exchanged) != test.connections-1 {
				t.Fatalf("exchanges = %+v, want %d", exchanged, test.connections-1)
			}
			if again := checkPlaidSignIn(t, client, started.SignIn.Handle); !reflect.DeepEqual(again, decided) {
				t.Fatalf("check after the answer = %+v, want %+v", again, decided)
			}
		})
	}
}

func TestPlaidEndsASignInWithoutAConnection(t *testing.T) {
	for name, test := range map[string]struct {
		answer apptest.PlaidAnswer
		now    string
		want   httpclient.ProviderSignInState
	}{
		"abandoned": {
			answer: apptest.PlaidLinkSessions(apptest.PlaidLinkSession{FinishedAt: "2026-08-14T12:05:00Z", Left: true}),
			now:    "2026-08-14T12:06:00Z", want: httpclient.ProviderSignInStateExited,
		},
		"expired": {
			answer: apptest.PlaidLinkSessions(),
			now:    "2026-08-14T12:30:00Z", want: httpclient.ProviderSignInStateExpired,
		},
		"expired at Plaid": {
			answer: apptest.PlaidError(http.StatusBadRequest, "INVALID_INPUT", "INVALID_LINK_TOKEN"),
			now:    "2026-08-14T12:29:59Z", want: httpclient.ProviderSignInStateExpired,
		},
	} {
		t.Run(name, func(t *testing.T) {
			plaid := apptest.NewFakePlaid(t)
			client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithFakePlaid(plaid))
			started := startPlaidSignIn(t, client, plaid)
			client.SetTime(apptest.Timestamp(test.now))
			plaid.AnswerLinkCheck(plaidLinkToken, test.answer)

			ended := checkPlaidSignIn(t, client, started.SignIn.Handle)
			asked := len(plaid.Requests())
			if again := checkPlaidSignIn(t, client, started.SignIn.Handle); ended.State != test.want || !reflect.DeepEqual(again, ended) || len(plaid.Requests()) != asked {
				t.Fatalf("checks = %+v, then %+v; want %s twice, the second without a Plaid request", ended, again, test.want)
			}
			if provider := getPlaid(t, client); len(provider.SignIns) != 0 || len(provider.Connections) != 0 {
				t.Fatalf("Plaid = %+v, want nothing left of the sign-in", provider)
			}
			if _, err := os.Stat(filepath.Join(client.ConfigDirectory(), "provider-plaid.json")); !os.IsNotExist(err) {
				t.Fatalf("provider configuration = %v, want none", err)
			}
		})
	}
}

func TestPlaidKeepsAConnectionWhoseFirstReadsFail(t *testing.T) {
	bank := firstBank()
	plaid := apptest.NewFakePlaid(t)
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithFakePlaid(plaid))
	started := startPlaidSignIn(t, client, plaid)
	finishPlaidSignIn(plaid, bank)
	plaid.AnswerItem(bank, apptest.PlaidNoAnswer())

	if checked := checkPlaidSignIn(t, client, started.SignIn.Handle); checked.State != httpclient.ProviderSignInStateConnected {
		t.Fatalf("check = %+v, want connected", checked)
	}
	got := getPlaid(t, client).Connections[0]
	if got.Health != httpclient.ProviderConnectionHealthNotChecked || got.LastError == nil || len(got.BankAccounts) != 2 {
		t.Fatalf("connection = %+v, want its accounts and the failed read", got)
	}

	plaid.AnswerItem(bank, apptest.PlaidItem(""))
	if got := refreshPlaid(t, client).Connections[0]; got.Health != httpclient.ProviderConnectionHealthHealthy || got.LastError != nil {
		t.Fatalf("connection after a refresh = %+v, want healthy", got)
	}
}

func TestPlaidFindsThatItCannotSaveBeforeConnecting(t *testing.T) {
	t.Run("no config-file location", func(t *testing.T) {
		// No answer is scripted, so any Plaid request fails the test.
		client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithoutConfigFileLocation(), apptest.WithFakePlaid(apptest.NewFakePlaid(t)))

		response, err := client.REST().StartProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInStartRequest{})
		requireClientResponse(t, "start a sign-in", err, response.StatusCode(), http.StatusConflict, response.Body)
		if !strings.Contains(response.JSON409.Error.Message, "config-file location") {
			t.Fatalf("refusal = %s, want it to say that there is no config-file location", response.Body)
		}
	})
	t.Run("config directory became read-only", func(t *testing.T) {
		plaid := apptest.NewFakePlaid(t)
		client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithFakePlaid(plaid))
		started := startPlaidSignIn(t, client, plaid)
		finishPlaidSignIn(plaid, firstBank())
		setMode := func(mode os.FileMode) {
			t.Helper()
			if err := os.Chmod(client.ConfigDirectory(), mode); err != nil {
				t.Fatalf("change the config directory's mode: %v", err)
			}
		}
		setMode(0o500)
		t.Cleanup(func() { setMode(0o700) })

		response, err := client.REST().CheckProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInCheckRequest{Handle: started.SignIn.Handle})
		requireClientResponse(t, "check a sign-in that cannot be saved", err, response.StatusCode(), http.StatusConflict, response.Body)
		if exchanged := plaidRequestsTo(plaid, "/item/public_token/exchange"); len(exchanged) != 0 {
			t.Fatalf("exchanges = %+v, want none", exchanged)
		}

		setMode(0o700)
		if checked := checkPlaidSignIn(t, client, started.SignIn.Handle); checked.State != httpclient.ProviderSignInStateConnected {
			t.Fatalf("check of the same sign-in once the directory is writable = %+v, want connected", checked)
		}
	})
}

func TestPlaidDoesNotGuessAboutAnExchangeWithoutAnAnswer(t *testing.T) {
	plaid := apptest.NewFakePlaid(t)
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithFakePlaid(plaid))
	started := startPlaidSignIn(t, client, plaid)
	finishPlaidSignIn(plaid, firstBank())
	plaid.AnswerExchange(plaidPublicToken, apptest.PlaidNoAnswer())

	for range 2 {
		response, err := client.REST().CheckProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInCheckRequest{Handle: started.SignIn.Handle})
		requireClientResponse(t, "check a sign-in", err, response.StatusCode(), http.StatusInternalServerError, response.Body)
		if message := response.JSON500.Error.Message; !strings.Contains(message, "cannot know") || !strings.Contains(message, "dashboard") {
			t.Fatalf("answer = %s, want it to say that Mina cannot know and where to look", response.Body)
		}
	}
	if exchanged := plaidRequestsTo(plaid, "/item/public_token/exchange"); len(exchanged) != 1 {
		t.Fatalf("exchanges = %+v, want one", exchanged)
	}
	if provider := getPlaid(t, client); len(provider.SignIns) != 0 || len(provider.Connections) != 0 {
		t.Fatalf("Plaid = %+v, want neither a connection nor a sign-in in progress", provider)
	}
}

func TestPlaidReportsItsConnectionLimit(t *testing.T) {
	plaid := apptest.NewFakePlaid(t)
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithFakePlaid(plaid))
	started := startPlaidSignIn(t, client, plaid)
	finishPlaidSignIn(plaid, firstBank())
	limit := apptest.PlaidError(http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "TRIAL_CONNECTION_LIMIT")
	plaid.AnswerLinkStart(limit)
	plaid.AnswerExchange(plaidPublicToken, limit)

	start, err := client.REST().StartProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInStartRequest{})
	requireClientResponse(t, "start a sign-in", err, start.StatusCode(), http.StatusConflict, start.Body)
	check, err := client.REST().CheckProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInCheckRequest{Handle: started.SignIn.Handle})
	requireClientResponse(t, "check a sign-in", err, check.StatusCode(), http.StatusConflict, check.Body)
	for _, message := range []string{start.JSON409.Error.Message, check.JSON409.Error.Message} {
		if !strings.Contains(message, "connection limit") || strings.Contains(message, apptest.PlaidTestErrorMessage) {
			t.Fatalf("refusal = %q, want the connection limit in Mina's own words", message)
		}
	}
	if connections := getPlaid(t, client).Connections; len(connections) != 0 {
		t.Fatalf("connections = %+v, want none", connections)
	}
}

func TestPlaidSignInIsRefusedWhereItCannotWork(t *testing.T) {
	for name, test := range map[string]struct {
		options []apptest.Option
		reason  string
	}{
		"missing keys": {reason: "MINA_PLAID_CLIENT_ID"},
		"demo":         {options: []apptest.Option{apptest.WithDemo()}, reason: "unavailable in demo"},
		"one-shot session": {
			options: []apptest.Option{apptest.WithPlaidKeys(), apptest.WithOneShotExecutionProfile(), apptest.WithDatabasePath(filepath.Join(t.TempDir(), "mina.duckdb"))},
			reason:  "running Mina server",
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := newSharedClient(t, test.options...)

			start, err := client.REST().StartProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInStartRequest{})
			requireClientResponse(t, "start a sign-in", err, start.StatusCode(), http.StatusConflict, start.Body)
			check, err := client.REST().CheckProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInCheckRequest{Handle: "any"})
			requireClientResponse(t, "check a sign-in", err, check.StatusCode(), http.StatusConflict, check.Body)
			for _, message := range []string{start.JSON409.Error.Message, check.JSON409.Error.Message} {
				if !strings.Contains(message, test.reason) {
					t.Fatalf("refusal = %q, want it to say %q", message, test.reason)
				}
			}
		})
	}
}

// startPlaidSignIn starts the one sign-in of a test.
func startPlaidSignIn(t *testing.T, client *apptest.Client, plaid *apptest.FakePlaid) httpclient.ProviderStartedSignIn {
	t.Helper()
	plaid.AnswerLinkStart(apptest.PlaidLinkToken(plaidLinkToken, plaidAddress, plaidExpiration))
	response, err := client.REST().StartProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInStartRequest{})
	requireClientResponse(t, "start a sign-in", err, response.StatusCode(), http.StatusOK, response.Body)
	return *response.JSON200
}

// finishPlaidSignIn scripts everything Plaid answers once the person has signed in at bank.
func finishPlaidSignIn(plaid *apptest.FakePlaid, bank apptest.PlaidConnection) {
	plaid.AnswerLinkCheck(plaidLinkToken, finishedPlaidVisit(bank, bank.BankAccounts))
	plaid.AnswerExchange(plaidPublicToken, apptest.PlaidAccessToken(bank.AccessToken, bank.ItemID))
	plaid.AnswerItem(bank, apptest.PlaidItem(""))
	plaid.AnswerAccounts(bank, sharedPlaidAccounts(bank.BankAccounts...))
}

// finishedPlaidVisit is the end of a sign-in at bank, whether it connects or repairs.
func finishedPlaidVisit(bank apptest.PlaidConnection, shared []apptest.PlaidBankAccount) apptest.PlaidAnswer {
	return apptest.PlaidLinkSessions(apptest.PlaidLinkSession{
		FinishedAt: "2026-08-14T12:03:00Z",
		Result: &apptest.PlaidLinkResult{
			PublicToken: plaidPublicToken, InstitutionID: bank.InstitutionID, InstitutionName: bank.InstitutionName, Accounts: shared,
		},
	})
}

// sharedPlaidAccounts answers /accounts/get with the bank accounts that a person shares.
func sharedPlaidAccounts(shared ...apptest.PlaidBankAccount) apptest.PlaidAnswer {
	accounts := make([]apptest.PlaidAccount, 0, len(shared))
	for _, account := range shared {
		accounts = append(accounts, apptest.PlaidAccount{
			AccountID: account.AccountID, Name: account.Name, LastDigits: account.LastDigits, Type: account.Type, Subtype: account.Subtype,
			Current: "10", Currency: "USD",
		})
	}
	return apptest.PlaidAccounts(accounts...)
}

func checkPlaidSignIn(t *testing.T, client *apptest.Client, handle string) httpclient.ProviderSignIn {
	t.Helper()
	response, err := client.REST().CheckProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInCheckRequest{Handle: handle})
	requireClientResponse(t, "check a sign-in", err, response.StatusCode(), http.StatusOK, response.Body)
	return *response.JSON200
}

func decidePlaidSignIn(t *testing.T, client *apptest.Client, handle string, accept bool) httpclient.ProviderSignIn {
	t.Helper()
	response, err := client.REST().DecideProviderSignInWithResponse(context.Background(), httpclient.ProviderIdPlaid, httpclient.ProviderSignInDecisionRequest{Handle: handle, Accept: accept})
	requireClientResponse(t, "answer a sign-in", err, response.StatusCode(), http.StatusOK, response.Body)
	return *response.JSON200
}

func storedPlaidConnections(t *testing.T, client *apptest.Client) []apptest.PlaidConnection {
	t.Helper()
	var stored struct {
		Document struct {
			Connections []apptest.PlaidConnection `json:"connections"`
		} `json:"document"`
	}
	if err := json.Unmarshal(client.PlaidConfiguration(), &stored); err != nil {
		t.Fatalf("decode Plaid provider configuration: %v", err)
	}
	return stored.Document.Connections
}

func plaidRequestsTo(plaid *apptest.FakePlaid, path string) []apptest.PlaidRequest {
	return slices.DeleteFunc(plaid.Requests(), func(request apptest.PlaidRequest) bool { return request.Path != path })
}

func sameJSON(t *testing.T, got string, want string) bool {
	t.Helper()
	var gotValue, wantValue any
	decoder := json.NewDecoder(bytes.NewReader([]byte(got)))
	if err := decoder.Decode(&gotValue); err != nil {
		t.Fatalf("decode %s: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("decode %s: %v", want, err)
	}
	return reflect.DeepEqual(gotValue, wantValue)
}
