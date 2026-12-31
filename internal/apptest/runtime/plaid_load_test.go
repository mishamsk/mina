package runtime_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

const plaidLoading = httpclient.BackgroundOperationIdPlaidTransactionLoading

func TestPlaidLoadingDoesNotExistWithoutAUsableProvider(t *testing.T) {
	for name, test := range map[string]struct {
		option apptest.Option
		reason string
	}{
		"missing keys":             {option: apptest.WithPlaidKeyValues("", ""), reason: "MINA_PLAID_CLIENT_ID"},
		"unreadable configuration": {option: apptest.WithPlaidConfiguration("{"), reason: "provider configuration"},
	} {
		t.Run(name, func(t *testing.T) {
			options := []apptest.Option{apptest.WithPlaidKeys(), apptest.WithPlaidLoadScheduleUTC("0 6 * * *"), test.option}
			client := newSharedClient(t, options...)
			ctx := context.Background()

			want := []httpclient.BackgroundOperationId{
				httpclient.BackgroundOperationIdExchangeRateLoading, httpclient.BackgroundOperationIdDatabaseBackup,
				httpclient.BackgroundOperationIdAuditLogCompaction, httpclient.BackgroundOperationIdRecurringCatchUp,
				httpclient.BackgroundOperationIdInflationIndexLoading,
			}
			if listed := listedOperations(t, client); !reflect.DeepEqual(listed, want) {
				t.Fatalf("operations = %v, want %v", listed, want)
			}
			started, err := client.REST().StartPlaidTransactionLoadingRunWithResponse(ctx, httpclient.PlaidTransactionLoadingStartRequest{})
			requireClientResponse(t, "start a load", err, started.StatusCode(), http.StatusConflict, started.Body)
			if !strings.Contains(started.JSON409.Error.Message, test.reason) {
				t.Fatalf("refusal = %q, want it to name %q", started.JSON409.Error.Message, test.reason)
			}
			status, err := client.REST().GetPlaidTransactionLoadingStatusWithResponse(ctx)
			requireClientResponse(t, "read the loading status", err, status.StatusCode(), http.StatusNotFound, status.Body)
			run, err := client.REST().GetPlaidTransactionLoadingRunWithResponse(ctx, 1)
			requireClientResponse(t, "read a load", err, run.StatusCode(), http.StatusNotFound, run.Body)
		})
	}
}

func TestPlaidLoadingIsManualWithoutASchedule(t *testing.T) {
	client := newSharedClient(t, apptest.WithOperationsEnabled(true), apptest.WithPlaidKeys())

	if !slices.Contains(listedOperations(t, client), plaidLoading) {
		t.Fatal("loading is not listed with both keys")
	}
	if status := client.PlaidTransactionLoadingStatus(); !status.Enabled || status.ScheduleUtc != "" || status.RunCount != 0 {
		t.Fatalf("status = %+v, want enabled without a schedule or a run", status)
	}
	if run := client.LoadPlaid(); run.Trigger != httpclient.BackgroundOperationRunTriggerManual || len(run.Connections) != 0 || run.ProposedLinks != 0 {
		t.Fatalf("run without a connection = %+v, want a manual one with nothing in it", run)
	}
}

func TestPlaidLoadingRunsOnItsSchedule(t *testing.T) {
	clock := apptest.NewFakeClock(apptest.Timestamp("2026-08-14T05:00:00Z"))
	client := newSharedClient(t,
		apptest.WithClock(clock), apptest.WithOperationsEnabled(true), apptest.WithPlaidKeys(), apptest.WithPlaidLoadScheduleUTC("0 6 * * *"),
	)

	if status := client.PlaidTransactionLoadingStatus(); status.ScheduleUtc != "0 6 * * *" {
		t.Fatalf("schedule = %q, want the configured one", status.ScheduleUtc)
	}
	scheduled := apptest.Timestamp("2026-08-14T06:00:00Z")
	clock.WaitForDeadline(t, scheduled)
	clock.Advance(time.Hour)
	client.AwaitBackgroundOperationRun(plaidLoading, httpclient.BackgroundOperationRunTriggerScheduled, httpclient.BackgroundOperationRunOutcomeSucceeded, scheduled)
}

func TestPlaidLoadWorksInTheOneShotProfile(t *testing.T) {
	bank := apptest.PreparedPlaidConnection("bank")
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerHealthy(bank)
	plaid.AnswerChanges(bank, "", apptest.PlaidChanges(apptest.PlaidPage{Next: "read"}))
	client := newSharedClient(t,
		apptest.WithOneShotExecutionProfile(), apptest.WithPlaidKeys(), apptest.WithPlaidLoadScheduleUTC("* * * * *"),
		apptest.WithPlaidConnections(bank), apptest.WithFakePlaid(plaid),
	)

	requireLoaded(t, client.LoadPlaid(), "bank")
	if status := client.PlaidTransactionLoadingStatus(); status.RunCount != 1 {
		t.Fatalf("runs = %d, want only the manual one", status.RunCount)
	}
}

func TestPlaidLoadingIsListedButUnavailableInDemo(t *testing.T) {
	client := newSharedClient(t, apptest.WithDemo())

	if !slices.Contains(listedOperations(t, client), plaidLoading) {
		t.Fatal("loading is not listed in demo")
	}
	if status := client.PlaidTransactionLoadingStatus(); status.Enabled {
		t.Fatalf("status in demo = %+v, want it not enabled", status)
	}
	started, err := client.REST().StartPlaidTransactionLoadingRunWithResponse(context.Background(), httpclient.PlaidTransactionLoadingStartRequest{})
	requireClientResponse(t, "start a load in demo", err, started.StatusCode(), http.StatusConflict, started.Body)
	if !strings.Contains(started.JSON409.Error.Message, "unavailable in demo") {
		t.Fatalf("refusal = %q, want it to name demo", started.JSON409.Error.Message)
	}
}

func TestPlaidLoadReadsEveryPageOfAConnection(t *testing.T) {
	bank := apptest.PreparedPlaidConnection("bank", apptest.PlaidBankAccount{AccountID: "bank-checking", Name: "Checking", Type: "depository", Mapping: map[string]any{}})
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerHealthy(bank)
	plaid.AnswerChanges(bank, "", apptest.PlaidChanges(apptest.PlaidPage{
		Added: []apptest.PlaidLine{{ID: "line-1", AccountID: "bank-checking", Amount: "12.50", Date: "2026-08-02", Name: "Bakery"}}, Next: "page-2", HasMore: true,
	}))
	plaid.AnswerChanges(bank, "page-2", apptest.PlaidChanges(apptest.PlaidPage{
		Added: []apptest.PlaidLine{{ID: "line-2", AccountID: "bank-checking", Amount: "-20", Date: "2026-06-30", Name: "Refund"}}, Next: "page-3", HasMore: true,
	}))
	plaid.AnswerChanges(bank, "page-3", apptest.PlaidChanges(apptest.PlaidPage{Next: "read"}))
	client := newPlaidClient(t, plaid, bank)

	run := client.LoadPlaid()

	noPosition := httpclient.ConnectionLoadFromStartReasonNoPosition
	want := []httpclient.ConnectionLoad{{
		ConnectionHandle: "bank", BankName: "Bank of bank", FromStartReason: &noPosition, LeftOut: []httpclient.ConnectionLoadLeftOutLine{},
	}}
	if !reflect.DeepEqual(run.Connections, want) {
		t.Fatalf("detail = %+v, want a connection without a line, because its account is undecided", run.Connections)
	}
	requirePlaidPositions(t, plaid, bank, "", "page-2", "page-3")
	for _, request := range plaidRequestsTo(plaid, "/transactions/sync") {
		var sent struct {
			Count   int `json:"count"`
			Options struct {
				IncludeOriginalDescription bool `json:"include_original_description"`
			} `json:"options"`
		}
		if err := json.Unmarshal([]byte(request.Body), &sent); err != nil {
			t.Fatalf("decode a read: %v", err)
		}
		if sent.Count != 500 || !sent.Options.IncludeOriginalDescription {
			t.Fatalf("read = %s, want 500 lines with the original description", request.Body)
		}
	}
	connection := getPlaid(t, client).Connections[0]
	if want := (httpclient.ProviderConnectionLastLoad{FinishedAt: apptest.Timestamp("2026-08-14T12:00:00Z")}); connection.LastLoad == nil || *connection.LastLoad != want {
		t.Fatalf("last load = %+v, want %+v", connection.LastLoad, want)
	}
	if connection.Period == nil || connection.Period.From.String() != "2026-06-30" || connection.Period.Through.String() != "2026-08-14" {
		t.Fatalf("period = %+v, want it from the earliest line to the day of the read", connection.Period)
	}

	if run := client.LoadPlaidFromStart(); *run.Connections[0].FromStartReason != httpclient.ConnectionLoadFromStartReasonAsked {
		t.Fatalf("a load asked to read from the start says %q", *run.Connections[0].FromStartReason)
	}
}

func TestPlaidLoadReadsAgainWhenDataChangesWhileItReads(t *testing.T) {
	bank := apptest.PreparedPlaidConnection("bank")
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerHealthy(bank)
	plaid.AnswerChanges(bank, "", apptest.PlaidChanges(apptest.PlaidPage{Next: "page-2", HasMore: true}))
	plaid.AnswerChanges(bank, "page-2",
		apptest.PlaidError(http.StatusBadRequest, "TRANSACTIONS_ERROR", "TRANSACTIONS_SYNC_MUTATION_DURING_PAGINATION"),
		apptest.PlaidChanges(apptest.PlaidPage{Next: "read"}),
	)
	client := newPlaidClient(t, plaid, bank)

	requireLoaded(t, client.LoadPlaid(), "bank")
	requirePlaidPositions(t, plaid, bank, "", "page-2", "", "page-2")
}

func TestPlaidLoadLeavesAConnectionWithoutHistoryForTheNextOne(t *testing.T) {
	bank := apptest.PreparedPlaidConnection("bank")
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerHealthy(bank)
	plaid.AnswerChanges(bank, "", apptest.PlaidChanges(apptest.PlaidPage{Status: "NOT_READY"}), apptest.PlaidChanges(apptest.PlaidPage{Next: "read"}))
	client := newPlaidClient(t, plaid, bank)

	requireSkipped(t, client.LoadPlaid(), "bank", httpclient.ConnectionLoadSkipReasonHistoryNotReady)
	requireLoaded(t, client.LoadPlaid(), "bank")
}

func TestPlaidLoadSkipsAConnectionInTroubleAndLoadsTheOthers(t *testing.T) {
	more := apptest.PlaidChanges(apptest.PlaidPage{Next: "page-2", HasMore: true})
	for name, test := range map[string]struct {
		script     func(*apptest.FakePlaid, apptest.PlaidConnection)
		want       httpclient.ConnectionLoadSkipReason
		wantHealth httpclient.ProviderConnectionHealth
	}{
		"rate limit": {
			script: func(plaid *apptest.FakePlaid, bank apptest.PlaidConnection) {
				plaid.AnswerChanges(bank, "", apptest.PlaidError(http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "TRANSACTIONS_SYNC_LIMIT"))
			},
			want: httpclient.ConnectionLoadSkipReasonTryLater, wantHealth: httpclient.ProviderConnectionHealthHealthy,
		},
		"unreachable bank": {
			script: func(plaid *apptest.FakePlaid, bank apptest.PlaidConnection) {
				plaid.AnswerAccounts(bank, apptest.PlaidError(http.StatusBadRequest, "INSTITUTION_ERROR", "INSTITUTION_DOWN"))
			},
			want: httpclient.ConnectionLoadSkipReasonBankUnavailable, wantHealth: httpclient.ProviderConnectionHealthHealthy,
		},
		"sign-in required in the middle of a run": {
			script: func(plaid *apptest.FakePlaid, bank apptest.PlaidConnection) {
				plaid.AnswerChanges(bank, "", more)
				plaid.AnswerChanges(bank, "page-2", apptest.PlaidError(http.StatusBadRequest, "ITEM_ERROR", "ITEM_LOGIN_REQUIRED"))
			},
			want: httpclient.ConnectionLoadSkipReasonNeedsRepair, wantHealth: httpclient.ProviderConnectionHealthNeedsRepair,
		},
	} {
		t.Run(name, func(t *testing.T) {
			failing := apptest.PreparedPlaidConnection("failing")
			working := apptest.PreparedPlaidConnection("working", apptest.PlaidBankAccount{AccountID: "working-checking", Name: "Checking", Type: "depository", Mapping: map[string]any{}})
			plaid := apptest.NewFakePlaid(t)
			plaid.AnswerHealthy(failing, working)
			plaid.AnswerChanges(working, "", apptest.PlaidChanges(apptest.PlaidPage{
				Added: []apptest.PlaidLine{{ID: "bakery", AccountID: "working-checking", Amount: "12.50", Date: "2026-08-02", Name: "Bakery"}}, Next: "read",
			}))
			test.script(plaid, failing)
			client := newPlaidClient(t, plaid, failing, working)
			checking := client.Scenario().AccountWithCurrency("checking:Everyday", "USD")
			setPlaidMapping(t, client, mapTo("working", "working-checking-handle", checking.AccountId, "2026-06-01"))

			run := client.LoadPlaid()

			requireSkipped(t, run, "failing", test.want)
			requireLoaded(t, run, "working")
			if books := booksOf(t, client); !slices.Equal(books, []string{"2026-08-02: checking:Everyday -12.5 posted 2026-08-02 #bakery | system:suspense 12.5"}) {
				t.Fatalf("books = %q, want the other connection's line", books)
			}
			response, err := client.REST().GetProviderWithResponse(context.Background(), httpclient.ProviderIdPlaid)
			requireClientResponse(t, "read Plaid", err, response.StatusCode(), http.StatusOK, response.Body)
			connection := response.JSON200.Connections[0]
			if connection.Health != test.wantHealth || connection.LastLoad == nil || connection.LastLoad.SkipReason == nil || *connection.LastLoad.SkipReason != test.want {
				t.Fatalf("connection = %+v, want health %q and a last load skipped because of %q", connection, test.wantHealth, test.want)
			}
			if (connection.LastError == nil) != (test.wantHealth == httpclient.ProviderConnectionHealthNeedsRepair) {
				t.Fatalf("last error = %+v beside health %q", connection.LastError, connection.Health)
			}
			if bytes.Contains(response.Body, []byte(apptest.PlaidTestErrorMessage)) || bytes.Contains(response.Body, []byte(apptest.PlaidTestRequestID)) {
				t.Fatal("the status holds Plaid's raw error")
			}
		})
	}
}

func TestPlaidLoadStartedDuringALoadIsSkipped(t *testing.T) {
	bank := apptest.PreparedPlaidConnection("bank")
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerHealthy(bank)
	answer, hold := apptest.PlaidChanges(apptest.PlaidPage{Next: "read"}).Held()
	plaid.AnswerChanges(bank, "", answer)
	client := newPlaidClient(t, plaid, bank)

	first := client.StartPlaidLoad(false)
	hold.WaitUntilReached(t)
	second := client.AwaitPlaidLoad(client.StartPlaidLoad(true))
	hold.Release()

	if second.Outcome != httpclient.BackgroundOperationRunOutcomeSkipped || len(second.Connections) != 0 {
		t.Fatalf("second load = %+v, want it skipped without a connection", second)
	}
	requireLoaded(t, client.AwaitPlaidLoad(first), "bank")
}

func newPlaidClient(t *testing.T, plaid *apptest.FakePlaid, connections ...apptest.PlaidConnection) *apptest.Client {
	t.Helper()
	return newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithFakePlaid(plaid), apptest.WithPlaidConnections(connections...))
}

func listedOperations(t *testing.T, client *apptest.Client) []httpclient.BackgroundOperationId {
	t.Helper()
	response, err := client.REST().ListBackgroundOperationsWithResponse(context.Background())
	requireClientResponse(t, "list operations", err, response.StatusCode(), http.StatusOK, response.Body)
	var listed []httpclient.BackgroundOperationId
	for _, operation := range response.JSON200.Operations {
		listed = append(listed, operation.OperationId)
	}
	return listed
}

func connectionLoad(t *testing.T, run *httpclient.PlaidTransactionLoadingRun, handle string) httpclient.ConnectionLoad {
	t.Helper()
	for _, connection := range run.Connections {
		if connection.ConnectionHandle == handle {
			return connection
		}
	}
	t.Fatalf("run = %+v, want it to name connection %q", run, handle)
	return httpclient.ConnectionLoad{}
}

func requireLoaded(t *testing.T, run *httpclient.PlaidTransactionLoadingRun, handle string) {
	t.Helper()
	if connection := connectionLoad(t, run, handle); connection.SkipReason != nil {
		t.Fatalf("connection %q was skipped because of %q", handle, *connection.SkipReason)
	}
}

func requireSkipped(t *testing.T, run *httpclient.PlaidTransactionLoadingRun, handle string, reason httpclient.ConnectionLoadSkipReason) {
	t.Helper()
	if connection := connectionLoad(t, run, handle); connection.SkipReason == nil || *connection.SkipReason != reason {
		t.Fatalf("connection = %+v, want it skipped because of %q", connection, reason)
	}
}

// requirePlaidPositions checks from which positions a connection's changes were asked for, in order.
func requirePlaidPositions(t *testing.T, plaid *apptest.FakePlaid, connection apptest.PlaidConnection, want ...string) {
	t.Helper()
	var positions []string
	for _, request := range plaidRequestsTo(plaid, "/transactions/sync") {
		var sent struct {
			AccessToken string `json:"access_token"`
			Cursor      string `json:"cursor"`
		}
		if err := json.Unmarshal([]byte(request.Body), &sent); err != nil {
			t.Fatalf("decode a read: %v", err)
		}
		if sent.AccessToken == connection.AccessToken {
			positions = append(positions, sent.Cursor)
		}
	}
	if !slices.Equal(positions, want) {
		t.Fatalf("read positions = %q, want %q", positions, want)
	}
}
