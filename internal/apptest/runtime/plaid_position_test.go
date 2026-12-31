package runtime_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestPlaidReadsAHistoryThatArrivesInTwoParts(t *testing.T) {
	database := filepath.Join(t.TempDir(), "mina.duckdb")
	household := newPlaidHousehold(t, apptest.WithDatabasePath(database))
	coffee := apptest.PlaidLine{ID: "coffee", AccountID: bankChecking, Amount: "3", Date: "2026-08-01", Name: "Coffee"}
	twin := coffee
	twin.ID = "twin"
	older := apptest.PlaidLine{ID: "older", AccountID: bankChecking, Amount: "20", Date: "2026-06-02", Name: "Grocer"}

	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{coffee, twin}, Status: "INITIAL_UPDATE_COMPLETE"}), 2, 0, 0)
	household.restart(database)
	household.position = ""
	complete := household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{older, twin, coffee}})
	household.requireCounts(complete, 1, 0, 0)
	requireFromStart(t, complete, httpclient.ConnectionLoadFromStartReasonNoPosition)
	household.requireCounts(household.load(apptest.PlaidPage{}), 0, 0, 0)

	requirePlaidPositions(t, household.plaid, household.bank, "", "", "position-2")
	household.requireBooks(
		"2026-06-02: checking:Everyday -20 posted 2026-06-02 #older | system:suspense 20",
		"2026-08-01: checking:Everyday -3 posted 2026-08-01 #coffee | system:suspense 3",
		"2026-08-01: checking:Everyday -3 posted 2026-08-01 #twin | system:suspense 3",
	)
}

func TestPlaidKeepsAPositionThatIsNotAccepted(t *testing.T) {
	household := newPlaidHousehold(t)
	line := apptest.PlaidLine{ID: "bakery", AccountID: bankChecking, Amount: "12.50", Date: "2026-08-02", Name: "Corner Bakery"}
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{line}})
	household.plaid.AnswerChanges(household.bank, "position-1", apptest.PlaidError(http.StatusBadRequest, "INVALID_REQUEST", "INVALID_FIELD"))

	for range 2 {
		requireSkipped(t, household.LoadPlaid(), "bank", httpclient.ConnectionLoadSkipReasonPositionNotAccepted)
	}
	household.answer("", apptest.PlaidPage{Added: []apptest.PlaidLine{line}})
	household.requireCounts(connectionLoad(t, household.LoadPlaidFromStart(), "bank"), 0, 0, 0)
	if connection := getPlaid(t, household.Client).Connections[0]; connection.LastError != nil {
		t.Fatalf("connection = %+v, want no error after a load that replaced the position", connection)
	}
	household.requireCounts(household.load(apptest.PlaidPage{}), 0, 0, 0)

	requirePlaidPositions(t, household.plaid, household.bank, "", "position-1", "position-1", "position-1", "", "position-2")
}

func TestPlaidDiscardsAReadWhenAMappingChangesMeanwhile(t *testing.T) {
	household := newPlaidHousehold(t)
	page := apptest.PlaidPage{Added: []apptest.PlaidLine{{ID: "bakery", AccountID: bankChecking, Amount: "12.50", Date: "2026-08-02", Name: "Corner Bakery"}}, Next: "read"}
	answer, hold := apptest.PlaidChanges(page).Held()
	household.plaid.AnswerChanges(household.bank, "", answer, apptest.PlaidChanges(page))

	run := household.StartPlaidLoad(false)
	hold.WaitUntilReached(t)
	setPlaidMapping(t, household.Client, mapTo("bank", bankChecking+"-handle", household.checking.AccountId, "2026-08-01"))
	hold.Release()

	requireSkipped(t, household.AwaitPlaidLoad(run), "bank", httpclient.ConnectionLoadSkipReasonMappingChanged)
	household.requireBooks()
	household.requireCounts(connectionLoad(t, household.LoadPlaid(), "bank"), 1, 0, 0)
	requirePlaidPositions(t, household.plaid, household.bank, "", "")
}

// twoLines are one line on each account of the household.
func twoLines() (apptest.PlaidLine, apptest.PlaidLine) {
	return apptest.PlaidLine{ID: "rent", AccountID: bankChecking, Amount: "900", Date: "2026-07-01", Name: "Rent"},
		apptest.PlaidLine{ID: "cinema", AccountID: bankCard, Amount: "18", Date: "2026-07-05", Name: "Cinema"}
}

func TestPlaidContinuesFromTheStoredPositionAfterARestart(t *testing.T) {
	database := filepath.Join(t.TempDir(), "mina.duckdb")
	household := newPlaidHousehold(t, apptest.WithDatabasePath(database))
	rent, cinema := twoLines()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{rent, cinema}})

	household.restart(database)
	household.requireCounts(household.load(apptest.PlaidPage{Removed: []string{"cinema"}}), 0, 0, 1)

	requirePlaidPositions(t, household.plaid, household.bank, "", "position-1")
	household.requireBooks("2026-07-01: checking:Everyday -900 posted 2026-07-01 #rent | system:suspense 900")
}

func TestPlaidContinuesFromThePositionOfARestoredDatabase(t *testing.T) {
	directory := t.TempDir()
	database, backup := filepath.Join(directory, "mina.duckdb"), filepath.Join(directory, "backup.duckdb")
	household := newPlaidHousehold(t, apptest.WithDatabasePath(database))
	rent, cinema := twoLines()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{rent}})
	household.Close()
	earlier, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read the database to back up: %v", err)
	}
	if err := os.WriteFile(backup, earlier, 0o600); err != nil {
		t.Fatalf("write the backup: %v", err)
	}
	household.restart(database)
	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{cinema}, Removed: []string{"rent"}}), 1, 0, 1)
	household.load(apptest.PlaidPage{})

	household.restart(backup)
	household.requireBooks("2026-07-01: checking:Everyday -900 posted 2026-07-01 #rent | system:suspense 900")
	household.requireCounts(connectionLoad(t, household.LoadPlaid(), "bank"), 1, 0, 1)

	requirePlaidPositions(t, household.plaid, household.bank, "", "position-1", "position-2", "position-1")
	household.requireBooks("2026-07-05: card:Travel -18 posted 2026-07-05 #cinema | system:suspense 18")
}

func TestPlaidReadsHistoryAndChangesAfterAMappingChange(t *testing.T) {
	household := newPlaidHousehold(t)
	rent, cinema := twoLines()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{rent, cinema}})
	early := apptest.PlaidLine{ID: "early", AccountID: bankCard, Amount: "7", Date: "2026-05-20", Name: "Kiosk"}
	fresh := apptest.PlaidLine{ID: "fresh", AccountID: bankCard, Amount: "9", Date: "2026-08-01", Name: "Museum"}
	setPlaidMapping(t, household.Client, mapTo("bank", bankCard+"-handle", household.card.AccountId, "2026-05-01"))

	// The history can still list a line in the state that a reported change has replaced.
	stale := cinema
	cinema.Amount = "20"
	household.answerHistory(
		apptest.PlaidPage{Added: []apptest.PlaidLine{early, stale, fresh}},
		apptest.PlaidPage{Added: []apptest.PlaidLine{fresh}, Modified: []apptest.PlaidLine{cinema}, Removed: []string{"rent"}},
	)
	load := connectionLoad(t, household.LoadPlaid(), "bank")

	household.requireCounts(load, 2, 1, 1)
	requireFromStart(t, load, httpclient.ConnectionLoadFromStartReasonMappingChanged)
	household.requireBooks(
		"2026-05-20: card:Travel -7 posted 2026-05-20 #early | system:suspense 7",
		"2026-07-05: card:Travel -20 posted 2026-07-05 #cinema | system:suspense 20",
		"2026-08-01: card:Travel -9 posted 2026-08-01 #fresh | system:suspense 9",
	)
	household.requireCounts(household.load(apptest.PlaidPage{}), 0, 0, 0)
	requirePlaidPositions(t, household.plaid, household.bank, "", "position-1", "", "position-3")
}

func TestPlaidAppliesNothingWhenHalfOfAReadFails(t *testing.T) {
	household := newPlaidHousehold(t)
	rent, cinema := twoLines()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{rent}})
	household.answerHistory(apptest.PlaidPage{}, apptest.PlaidPage{Added: []apptest.PlaidLine{cinema}, Removed: []string{"rent"}})
	household.plaid.AnswerChanges(household.bank, "", apptest.PlaidError(http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "TRANSACTIONS_SYNC_LIMIT"))

	requireSkipped(t, household.LoadPlaidFromStart(), "bank", httpclient.ConnectionLoadSkipReasonTryLater)

	household.requireBooks("2026-07-01: checking:Everyday -900 posted 2026-07-01 #rent | system:suspense 900")
	household.requireCounts(connectionLoad(t, household.LoadPlaid(), "bank"), 1, 0, 1)
	requirePlaidPositions(t, household.plaid, household.bank, "", "position-1", "", "position-1")
}

func TestPlaidBringsTheHistoryOfAnAccountMappedLater(t *testing.T) {
	household := newPlaidHousehold(t)
	setPlaidMapping(t, household.Client, httpclient.ProviderMappingRequest{
		ConnectionHandle: "bank", BankAccountHandle: bankCard + "-handle", State: httpclient.ProviderBankAccountMappingStateUndecided,
	})
	rent, cinema := twoLines()
	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{rent, cinema}}), 1, 0, 0)

	setPlaidMapping(t, household.Client, mapTo("bank", bankCard+"-handle", household.card.AccountId, "2026-06-01"))
	household.answerHistory(apptest.PlaidPage{Added: []apptest.PlaidLine{rent, cinema}}, apptest.PlaidPage{})
	household.requireCounts(connectionLoad(t, household.LoadPlaid(), "bank"), 1, 0, 0)

	household.requireBooks(
		"2026-07-01: checking:Everyday -900 posted 2026-07-01 #rent | system:suspense 900",
		"2026-07-05: card:Travel -18 posted 2026-07-05 #cinema | system:suspense 18",
	)
}

func TestPlaidKeepsAPendingLineThatTheHistoryLeavesOut(t *testing.T) {
	household := newPlaidHousehold(t)
	bill := apptest.PlaidLine{ID: "bill", AccountID: bankChecking, Amount: "61", Date: "2026-08-10", Name: "Power", Pending: true}
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bill}})

	household.requireCounts(household.loadHistory(apptest.PlaidPage{}, apptest.PlaidPage{}), 0, 0, 0)

	household.requireBooks("2026-08-10: checking:Everyday -61 pending 2026-08-10 #bill | system:suspense 61")
}
