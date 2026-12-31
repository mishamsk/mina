package runtime_test

import (
	"cmp"
	"math/big"
	"net/http"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestPlaidImport(t *testing.T) {
	bank := apptest.PreparedPlaidConnection("bank",
		apptest.PlaidBankAccount{AccountID: bankChecking, Name: "Everyday", LastDigits: "0101", Type: "depository", Subtype: "checking", Mapping: map[string]any{}},
		apptest.PlaidBankAccount{AccountID: bankCard, Name: "Travel Card", LastDigits: "0202", Type: "credit", Subtype: "credit card", Mapping: map[string]any{}},
	)
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerHealthy(bank)
	plaid.AnswerChanges(bank, "", apptest.PlaidChanges(apptest.PlaidPage{
		Added: []apptest.PlaidLine{
			{
				ID: "salary", AccountID: bankChecking, Amount: "-2500.75", Date: "2026-06-30", Name: "ACME Payroll",
				OriginalDescription: "ACME CORP PAYROLL 0630", Merchant: "Acme", Category: "INCOME_WAGES",
			},
			{ID: "before-first-day", AccountID: bankChecking, Amount: "40", Date: "2026-05-31", Name: "Too Early"},
			{ID: "bakery", AccountID: bankCard, Amount: "12.5", Date: "2026-08-12", AuthorizedDate: "2026-08-11", Name: "Corner Bakery", Pending: true},
		},
		Next: "page-2", HasMore: true,
	}))
	plaid.AnswerChanges(bank, "page-2", apptest.PlaidChanges(apptest.PlaidPage{
		Added: []apptest.PlaidLine{
			{ID: "card-payment", AccountID: bankCard, Amount: "-120", Date: "2026-07-20", AuthorizedDate: "2026-07-18", Name: "Payment, thank you"},
			{
				ID: "timed", AccountID: bankChecking, Amount: "8.05", Date: "2026-08-03", Datetime: "2026-08-03T18:20:30Z",
				AuthorizedDate: "2026-08-02", AuthorizedDatetime: "2026-08-02T09:10:11Z", Name: "Transit",
			},
		},
		Next: "read",
	}))
	plaid.AnswerChanges(bank, "read", apptest.PlaidChanges(apptest.PlaidPage{Next: "read"}))

	importsTwoAccounts(t, bank, plaid)
}

// importsTwoAccounts imports a connection's first two bank accounts, loads again, loads after a restart, and reads from the
// start. What it checks holds for any bank data, so it runs on scripted answers and on recorded ones.
func importsTwoAccounts(t *testing.T, bank apptest.PlaidConnection, plaid *apptest.FakePlaid) {
	database := filepath.Join(t.TempDir(), "mina.duckdb")
	client := newSharedClient(t, apptest.WithDatabasePath(database), apptest.WithPlaidKeys(), apptest.WithFakePlaid(plaid), apptest.WithPlaidConnections(bank))
	accounts := map[string]int64{}
	for index, name := range []string{"checking:Everyday", "card:Travel"} {
		accounts[bank.BankAccounts[index].AccountID] = client.Scenario().AccountWithCurrency(name, "USD").AccountId
		setPlaidMapping(t, client, mapTo(bank.Handle, bank.BankAccounts[index].Handle, accounts[bank.BankAccounts[index].AccountID], "2026-06-01"))
	}

	first := connectionLoad(t, client.LoadPlaid(), bank.Handle)
	var expected []apptest.PlaidLine
	for _, answer := range plaid.ChangeAnswers() {
		for _, line := range apptest.PlaidAddedLines(t, answer) {
			if _, isMapped := accounts[line.AccountID]; isMapped && line.Date >= "2026-06-01" {
				expected = append(expected, line)
			}
		}
	}
	if len(expected) == 0 || first.SkipReason != nil || first.Added != len(expected) || first.Changed != 0 || first.Deleted != 0 || len(first.LeftOut) != 0 {
		t.Fatalf("first load = %+v, want %d new transactions", first, len(expected))
	}
	books := activeTransactions(t, client)
	requireImported(t, books, expected, accounts)

	requireNothingNew := func(client *apptest.Client, load httpclient.ConnectionLoad) {
		t.Helper()
		if load.SkipReason != nil || load.Added != 0 || load.Changed != 0 || load.Deleted != 0 {
			t.Fatalf("load = %+v, want nothing new", load)
		}
		if again := activeTransactions(t, client); !reflect.DeepEqual(again, books) {
			t.Fatalf("books = %+v, want them unchanged: %+v", again, books)
		}
	}
	again := connectionLoad(t, client.LoadPlaid(), bank.Handle)
	requireNothingNew(client, again)
	if again.FromStartReason != nil {
		t.Fatalf("second load read from the start because of %q", *again.FromStartReason)
	}
	client.Close()

	restarted := newSharedClient(t,
		apptest.WithDatabasePath(database), apptest.WithStartupValidation("full"), apptest.WithConfigDirectory(client.ConfigDirectory()),
		apptest.WithPlaidKeys(), apptest.WithFakePlaid(plaid),
	)
	afterRestart := connectionLoad(t, restarted.LoadPlaid(), bank.Handle)
	requireNothingNew(restarted, afterRestart)
	if afterRestart.FromStartReason != nil {
		t.Fatalf("the load after a restart read from the start because of %q", *afterRestart.FromStartReason)
	}
	requireNothingNew(restarted, connectionLoad(t, restarted.LoadPlaidFromStart(), bank.Handle))
}

// requireImported compares every transaction with the bank line that it was made from.
func requireImported(t *testing.T, books []httpclient.Transaction, lines []apptest.PlaidLine, accounts map[string]int64) {
	t.Helper()
	if len(books) != len(lines) {
		t.Fatalf("%d transactions for %d bank lines", len(books), len(lines))
	}
	byID := map[string]httpclient.Transaction{}
	for _, transaction := range books {
		if len(transaction.Records) != 2 || transaction.Records[0].ExternalId == nil {
			t.Fatalf("transaction = %+v, want a bank record and its suspense", transaction)
		}
		byID[*transaction.Records[0].ExternalId] = transaction
	}
	for _, line := range lines {
		transaction := byID[line.ID]
		bank, suspense := transaction.Records[0], transaction.Records[1]
		wantStatus, wantDay := httpclient.SettlementStatusPosted, bank.PostedDate
		if line.Pending {
			wantStatus, wantDay = httpclient.SettlementStatusPending, bank.PendingDate
		}
		if wantDay == nil || (bank.PendingDate == nil) == (bank.PostedDate == nil) || wantDay.UTC().Format("2006-01-02") != line.Date {
			t.Fatalf("line %+v is booked as %+v, want one %s day", line, bank, wantStatus)
		}
		if got, want := transaction.InitiatedDate.String(), cmp.Or(line.AuthorizedDate, line.Date); got != want {
			t.Fatalf("line %+v is dated %s, want %s", line, got, want)
		}
		amount, _ := new(big.Rat).SetString(line.Amount)
		if !sameAmount(bank.Amount, new(big.Rat).Neg(amount)) || !sameAmount(suspense.Amount, amount) || bank.AccountId != accounts[line.AccountID] {
			t.Fatalf("line %+v is booked as %+v against %+v", line, bank, suspense)
		}
		if bank.Source != httpclient.Imported || *bank.ExternalSystem != "plaid" || suspense.Source != httpclient.Manual || suspense.ExternalId != nil ||
			bank.ReconciliationStatus != httpclient.Unreconciled || suspense.ReconciliationStatus != httpclient.Unreconciled {
			t.Fatalf("line %+v is booked as %+v against %+v", line, bank, suspense)
		}
		details := bank.ImportDetails
		if details == nil || suspense.ImportDetails != nil {
			t.Fatalf("line %+v has details %+v, want them on the bank record only", line, details)
		}
		if textOf(details.Description) != cmp.Or(line.OriginalDescription, line.Name) || textOf(details.MerchantName) != line.Merchant ||
			textOf(details.BankCategory) != line.Category || details.Status != wantStatus || details.BankDate.String() != line.Date ||
			details.Currency != "USD" || details.Amount != bank.Amount || details.BankDeletedAt != nil ||
			(details.AuthorizedDate == nil) != (line.AuthorizedDate == "") || (details.BankDateAt == nil) != (line.Datetime == "") ||
			(details.AuthorizedAt == nil) != (line.AuthorizedDatetime == "") {
			t.Fatalf("line %+v has details %+v", line, details)
		}
	}
}

func sameAmount(amount string, want *big.Rat) bool {
	got, ok := new(big.Rat).SetString(amount)
	return ok && got.Cmp(want) == 0
}

func textOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func TestPlaidKeepsExactBankTimes(t *testing.T) {
	household := newPlaidHousehold(t)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{{
		ID: "timed", AccountID: bankChecking, Amount: "8.05", Date: "2026-08-03", Datetime: "2026-08-03T18:20:30Z", AuthorizedDatetime: "2026-08-02T09:10:11Z", Name: "Transit",
	}}})

	household.requireBooks("2026-08-03: checking:Everyday -8.05 posted 2026-08-03T18:20:30Z #timed | system:suspense 8.05")
	details := household.details("timed")
	if !details.BankDateAt.Equal(apptest.Timestamp("2026-08-03T18:20:30Z")) || !details.AuthorizedAt.Equal(apptest.Timestamp("2026-08-02T09:10:11Z")) {
		t.Fatalf("details = %+v, want the bank's times", details)
	}
}

func TestPlaidImportsInAOneShotSession(t *testing.T) {
	household := newPlaidHousehold(t, apptest.WithOneShotExecutionProfile())

	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		{ID: "bakery", AccountID: bankChecking, Amount: "12.50", Date: "2026-08-02", Name: "Corner Bakery"},
	}}), 1, 0, 0)

	household.requireBooks("2026-08-02: checking:Everyday -12.5 posted 2026-08-02 #bakery | system:suspense 12.5")
}

func TestPlaidNamesLinesThatCannotBeBooked(t *testing.T) {
	household := newPlaidHousehold(t)
	lines := []apptest.PlaidLine{
		{ID: "bakery", AccountID: bankChecking, Amount: "12.50", Date: "2026-08-02", Name: "Corner Bakery"},
		{ID: "abroad", AccountID: bankChecking, Amount: "9", Currency: "EUR", Date: "2026-08-03", Name: "Boulangerie"},
		{ID: "points", AccountID: bankCard, Amount: "300", Unofficial: "POINTS", Date: "2026-08-04", Name: "Points"},
		{ID: "waived", AccountID: bankCard, Amount: "0", Date: "2026-08-05", Name: "Waived fee"},
		{ID: "early", AccountID: bankChecking, Amount: "9", Currency: "EUR", Date: "2026-05-05", Name: "Before the first day"},
	}

	load := household.load(apptest.PlaidPage{Added: lines})

	household.requireCounts(load, 1, 0, 0)
	want := []httpclient.ConnectionLoadLeftOutLine{
		{Day: apptest.Date("2026-08-03"), Description: "Boulangerie", Amount: "-9.00000000", Currency: apptest.StringPtr("EUR"), Reason: httpclient.ConnectionLoadLeftOutLineReasonAccountCurrency},
		{Day: apptest.Date("2026-08-04"), Description: "Points", Amount: "-300.00000000", Reason: httpclient.ConnectionLoadLeftOutLineReasonNoCurrency},
		{Day: apptest.Date("2026-08-05"), Description: "Waived fee", Amount: "0.00000000", Currency: apptest.StringPtr("USD"), Reason: httpclient.ConnectionLoadLeftOutLineReasonNoAmount},
	}
	if !reflect.DeepEqual(load.LeftOut, want) {
		t.Fatalf("left out = %+v, want %+v", load.LeftOut, want)
	}

	euros := household.Scenario().AccountWithCurrency("checking:Euros", "EUR")
	setPlaidMapping(t, household.Client, mapTo("bank", bankChecking+"-handle", euros.AccountId, "2026-06-01"))
	household.requireCounts(household.loadHistory(apptest.PlaidPage{Added: lines}), 1, 0, 0)
	household.requireBooks(
		"2026-08-02: checking:Everyday -12.5 posted 2026-08-02 #bakery | system:suspense 12.5",
		"2026-08-03: checking:Euros -9 EUR posted 2026-08-03 #abroad | system:suspense 9 EUR",
	)
}

func TestPlaidReconcilesWholeTransactions(t *testing.T) {
	household := newPlaidHousehold(t)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		{ID: "bulk", AccountID: bankChecking, Amount: "10", Date: "2026-08-01", Name: "Grocer"},
		{ID: "edit", AccountID: bankChecking, Amount: "20", Date: "2026-08-02", Name: "Grocer"},
		{ID: "other-side", AccountID: bankChecking, Amount: "30", Date: "2026-08-03", Name: "Grocer"},
	}})
	unreconciled := httpclient.Unreconciled
	for _, line := range []struct{ id, food, treats string }{{"bulk", "4", "6"}, {"edit", "5", "15"}} {
		household.categorize(line.id, unreconciled, "",
			side{account: household.grocer, category: &household.food, amount: line.food}, side{account: household.grocer, category: &household.food, amount: line.treats},
		)
	}

	bulk, bank := household.line("bulk")
	household.reconcile(bulk.Records[bank].RecordId)
	edit, _ := household.line("edit")
	records := make([]httpclient.UpdateTransactionRequest_Records_Item, 0, len(edit.Records))
	for _, record := range edit.Records {
		kept := retainedRecord(record)
		if record.ImportDetails != nil {
			kept.ReconciliationStatus = httpclient.Reconciled
		}
		records = append(records, apptest.ExistingTransactionRecord(record.RecordId, kept))
	}
	household.replace(edit, records)
	other, bank := household.line("other-side")
	household.reconcile(other.Records[1-bank].RecordId)

	household.requireBooks(
		"2026-08-01: checking:Everyday -10 posted 2026-08-01 reconciled #bulk | expense:Grocer 4 [Food] reconciled | expense:Grocer 6 [Food] reconciled",
		"2026-08-02: checking:Everyday -20 posted 2026-08-02 reconciled #edit | expense:Grocer 5 [Food] reconciled | expense:Grocer 15 [Food] reconciled",
		"2026-08-03: checking:Everyday -30 posted 2026-08-03 #other-side | system:suspense 30 reconciled",
	)
}

func TestPlaidKeepsNoPositionBeforeTheHistoryIsComplete(t *testing.T) {
	household := newPlaidHousehold(t)
	recent := apptest.PlaidLine{ID: "recent", AccountID: bankChecking, Amount: "10", Date: "2026-08-01", Name: "Grocer"}
	older := apptest.PlaidLine{ID: "older", AccountID: bankChecking, Amount: "20", Date: "2026-06-02", Name: "Grocer"}

	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{recent}, Status: "INITIAL_UPDATE_COMPLETE"}), 1, 0, 0)
	household.position = ""
	complete := household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{recent, older}})
	household.requireCounts(complete, 1, 0, 0)
	if complete.FromStartReason == nil || *complete.FromStartReason != httpclient.ConnectionLoadFromStartReasonNoPosition {
		t.Fatalf("load after a partial history = %+v, want it from the start for want of a position", complete)
	}
	household.requireCounts(household.load(apptest.PlaidPage{}), 0, 0, 0)

	requirePlaidPositions(t, household.plaid, household.bank, "", "", "position-2")
	household.requireBooks(
		"2026-06-02: checking:Everyday -20 posted 2026-06-02 #older | system:suspense 20",
		"2026-08-01: checking:Everyday -10 posted 2026-08-01 #recent | system:suspense 10",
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
	household.requireCounts(household.loadHistory(apptest.PlaidPage{Added: []apptest.PlaidLine{line}}), 0, 0, 0)
	household.requireCounts(household.load(apptest.PlaidPage{}), 0, 0, 0)

	requirePlaidPositions(t, household.plaid, household.bank, "", "position-1", "position-1", "", "position-2")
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

func TestPlaidDisconnectKeepsTransactionsAndForgetsThePosition(t *testing.T) {
	database := filepath.Join(t.TempDir(), "mina.duckdb")
	household := newPlaidHousehold(t, apptest.WithDatabasePath(database))
	page := apptest.PlaidPage{Added: []apptest.PlaidLine{{ID: "bakery", AccountID: bankChecking, Amount: "12.50", Date: "2026-08-02", Name: "Corner Bakery"}}}
	household.load(page)
	configuration := string(household.PlaidConfiguration())
	household.plaid.AnswerRemove(household.bank, apptest.PlaidRemoved())

	disconnectPlaid(t, household.Client, "bank", http.StatusOK)
	household.requireBooks("2026-08-02: checking:Everyday -12.5 posted 2026-08-02 #bakery | system:suspense 12.5")
	household.Close()

	// The same connection in a provider configuration that was put back finds no position.
	household.Client = newSharedClient(t,
		apptest.WithDatabasePath(database), apptest.WithPlaidKeys(), apptest.WithFakePlaid(household.plaid), apptest.WithPlaidConfiguration(configuration),
	)
	household.position = ""
	load := household.load(page)
	household.requireCounts(load, 0, 0, 0)
	if load.FromStartReason == nil || *load.FromStartReason != httpclient.ConnectionLoadFromStartReasonNoPosition {
		t.Fatalf("load = %+v, want it from the start for want of a position", load)
	}
}
