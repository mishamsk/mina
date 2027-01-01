package runtime_test

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

// plaidHousehold has one bank with a checking account and a credit card, each mapped to a Mina account from 2026-06-01 on.
type plaidHousehold struct {
	*apptest.Client
	t        *testing.T
	plaid    *apptest.FakePlaid
	bank     apptest.PlaidConnection
	checking httpclient.Account
	card     httpclient.Account
	grocer   httpclient.Account
	food     httpclient.Category
	// position is the one the bank gave last; empty until a load ran.
	position string
	loads    int
	// database is the file that the match-link tests open again at their end.
	database string
}

const (
	bankChecking = "bank-checking"
	bankCard     = "bank-card"
)

func newPlaidHousehold(t *testing.T, options ...apptest.Option) *plaidHousehold {
	t.Helper()
	bank := apptest.PreparedPlaidConnection("bank",
		apptest.PlaidBankAccount{AccountID: bankChecking, Name: "Everyday", LastDigits: "0101", Type: "depository", Subtype: "checking", Mapping: map[string]any{}},
		apptest.PlaidBankAccount{AccountID: bankCard, Name: "Travel Card", LastDigits: "0202", Type: "credit", Subtype: "credit card", Mapping: map[string]any{}},
	)
	plaid := apptest.NewFakePlaid(t)
	plaid.AnswerHealthy(bank)
	client := newSharedClient(t, append([]apptest.Option{apptest.WithPlaidKeys(), apptest.WithFakePlaid(plaid), apptest.WithPlaidConnections(bank)}, options...)...)
	household := &plaidHousehold{
		Client: client, t: t, plaid: plaid, bank: bank,
		checking: client.Scenario().AccountWithCurrency("checking:Everyday", "USD"),
		card:     client.Scenario().AccountWithCurrency("card:Travel", "USD"),
		grocer:   client.Scenario().Account("expense:Grocer"),
		food:     client.Scenario().CategoryWithIntent("Food", httpclient.CategoryEconomicIntentExpense),
	}
	setPlaidMapping(t, client, mapTo("bank", bankChecking+"-handle", household.checking.AccountId, "2026-06-01"))
	setPlaidMapping(t, client, mapTo("bank", bankCard+"-handle", household.card.AccountId, "2026-06-01"))

	return household
}

// load reads what the bank says since the last load.
func (h *plaidHousehold) load(page apptest.PlaidPage) httpclient.ConnectionLoad {
	h.t.Helper()
	h.answer(h.position, page)
	return connectionLoad(h.t, h.LoadPlaid(), "bank")
}

// loadHistory asks for a read from the start. The bank lists history and reports since from the stored position on.
func (h *plaidHousehold) loadHistory(history apptest.PlaidPage, since apptest.PlaidPage) httpclient.ConnectionLoad {
	h.t.Helper()
	h.answerHistory(history, since)
	return connectionLoad(h.t, h.LoadPlaidFromStart(), "bank")
}

func (h *plaidHousehold) answerHistory(history apptest.PlaidPage, since apptest.PlaidPage) {
	stored := h.position
	h.answer("", history)
	h.answer(stored, since)
}

// restart continues with a new process on the same database and provider configuration.
func (h *plaidHousehold) restart(database string) {
	h.t.Helper()
	h.Close()
	h.Client = newSharedClient(h.t,
		apptest.WithDatabasePath(database), apptest.WithStartupValidation("full"), apptest.WithConfigDirectory(h.ConfigDirectory()),
		apptest.WithPlaidKeys(), apptest.WithFakePlaid(h.plaid),
	)
}

func requireFromStart(t *testing.T, load httpclient.ConnectionLoad, want httpclient.ConnectionLoadFromStartReason) {
	t.Helper()
	if load.FromStartReason == nil || *load.FromStartReason != want {
		t.Fatalf("load = %+v, want it from the start because of %q", load, want)
	}
}

func (h *plaidHousehold) answer(position string, page apptest.PlaidPage) {
	h.loads++
	h.position = fmt.Sprintf("position-%d", h.loads)
	page.Next = h.position
	h.plaid.AnswerChanges(h.bank, position, apptest.PlaidChanges(page))
}

func (h *plaidHousehold) requireCounts(load httpclient.ConnectionLoad, added int, changed int, deleted int) {
	h.t.Helper()
	if load.SkipReason != nil || load.Added != added || load.Changed != changed || load.Deleted != deleted {
		h.t.Fatalf("load = %+v, want %d added, %d changed, %d deleted", load, added, changed, deleted)
	}
}

// requireBooks compares every transaction with one text line each, oldest first.
func (h *plaidHousehold) requireBooks(want ...string) {
	h.t.Helper()
	if got := booksOf(h.t, h.Client); !reflect.DeepEqual(got, append([]string{}, want...)) {
		h.t.Fatalf("books =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func booksOf(t *testing.T, client *apptest.Client) []string {
	t.Helper()
	names := map[int64]string{}
	accounts, err := client.REST().ListAccountsWithResponse(context.Background(), nil)
	requireClientResponse(t, "list accounts", err, accounts.StatusCode(), http.StatusOK, accounts.Body)
	for _, account := range accounts.JSON200.Accounts {
		names[account.AccountId] = account.Fqn
	}
	categories, err := client.REST().ListCategoriesWithResponse(context.Background(), nil)
	requireClientResponse(t, "list categories", err, categories.StatusCode(), http.StatusOK, categories.Body)
	for _, category := range categories.JSON200.Categories {
		names[category.CategoryId] = category.Fqn
	}
	books := []string{}
	for _, transaction := range activeTransactions(t, client) {
		records := make([]string, 0, len(transaction.Records))
		for _, record := range transaction.Records {
			records = append(records, bookedRecord(record, names))
		}
		lifecycle := ""
		if transaction.LifecycleStatus != httpclient.Active {
			lifecycle = " " + string(transaction.LifecycleStatus)
		}
		books = append(books, transaction.InitiatedDate.String()+lifecycle+": "+strings.Join(records, " | "))
	}

	return books
}

func bookedRecord(record httpclient.JournalRecord, names map[int64]string) string {
	text := names[record.AccountId] + " " + strings.TrimSuffix(strings.TrimRight(record.Amount, "0"), ".")
	if record.Currency != "USD" {
		text += " " + record.Currency
	}
	if record.CategoryId != nil {
		text += " [" + names[*record.CategoryId] + "]"
	}
	text += settledOn(" pending ", record.PendingDate) + settledOn(" posted ", record.PostedDate)
	if record.ReconciliationStatus == httpclient.Reconciled {
		text += " reconciled"
	}
	if record.ExternalId != nil {
		text += " #" + *record.ExternalId
	}

	return text
}

// settledOn shows only the day of a time that was made from a day.
func settledOn(label string, at *time.Time) string {
	switch {
	case at == nil:
		return ""
	case at.UTC().Format(time.TimeOnly) == "23:59:59":
		return label + at.UTC().Format(time.DateOnly)
	default:
		return label + at.UTC().Format(time.RFC3339)
	}
}

// activeTransactions lists every transaction that is not deleted, oldest first.
func activeTransactions(t *testing.T, client *apptest.Client) []httpclient.Transaction {
	t.Helper()
	ascending := httpclient.ListTransactionsParamsSortDirAsc
	response, err := client.REST().ListTransactionsWithResponse(context.Background(), &httpclient.ListTransactionsParams{SortDir: &ascending})
	requireClientResponse(t, "list transactions", err, response.StatusCode(), http.StatusOK, response.Body)

	return response.JSON200.Transactions
}

// line returns the transaction and the position of the record that carries a bank line's id.
func (h *plaidHousehold) line(id string) (httpclient.Transaction, int) {
	h.t.Helper()
	for _, transaction := range activeTransactions(h.t, h.Client) {
		for index, record := range transaction.Records {
			if record.ExternalId != nil && *record.ExternalId == id {
				return transaction, index
			}
		}
	}
	h.t.Fatalf("no transaction holds bank line %q", id)
	return httpclient.Transaction{}, 0
}

func (h *plaidHousehold) details(id string) httpclient.ImportDetails {
	h.t.Helper()
	transaction, index := h.line(id)
	if transaction.Records[index].ImportDetails == nil {
		h.t.Fatalf("bank line %q has no import details", id)
	}
	return *transaction.Records[index].ImportDetails
}

// side is one record that a person puts against a bank line. Its currency is USD when empty.
type side struct {
	account  httpclient.Account
	category *httpclient.Category
	amount   string
	currency string
	settles  bool
}

// categorize replaces everything but the bank record; bankAmount is empty when the person leaves the bank's amount alone.
func (h *plaidHousehold) categorize(id string, status httpclient.ReconciliationStatus, bankAmount string, sides ...side) {
	h.t.Helper()
	transaction, bank := h.line(id)
	kept := retainedRecord(transaction.Records[bank])
	kept.ReconciliationStatus = status
	if bankAmount != "" {
		kept.Amount = bankAmount
	}
	records := []httpclient.UpdateTransactionRequest_Records_Item{apptest.ExistingTransactionRecord(transaction.Records[bank].RecordId, kept)}
	for _, side := range sides {
		records = append(records, apptest.NewTransactionRecord(side.record()))
	}
	h.replace(transaction, records)
}

func (s side) record() httpclient.CreateJournalRecordRequest {
	record := httpclient.CreateJournalRecordRequest{
		AccountId: s.account.AccountId, Amount: s.amount, Currency: "USD", ReconciliationStatus: httpclient.Unreconciled,
		Source: httpclient.WritableSourceManual,
	}
	if s.currency != "" {
		record.Currency = s.currency
	}
	if s.category != nil {
		record.CategoryId = &s.category.CategoryId
	}
	if s.settles {
		record.Settlement = apptest.PostedSettlement()
	}

	return record
}

// enter types a transaction in by hand.
func (h *plaidHousehold) enter(date string, sides ...side) httpclient.Transaction {
	h.t.Helper()
	request := httpclient.CreateTransactionRequest{InitiatedDate: apptest.Date(date)}
	for _, side := range sides {
		request.Records = append(request.Records, side.record())
	}
	response, err := h.REST().CreateTransactionWithResponse(context.Background(), request)
	requireClientResponse(h.t, "create transaction", err, response.StatusCode(), http.StatusCreated, response.Body)

	return *response.JSON201
}

func (h *plaidHousehold) replace(transaction httpclient.Transaction, records []httpclient.UpdateTransactionRequest_Records_Item) {
	h.t.Helper()
	response, err := h.REST().ReplaceTransactionWithResponse(context.Background(), transaction.TransactionId,
		&httpclient.ReplaceTransactionParams{IfMatch: transaction.Etag},
		httpclient.UpdateTransactionRequest{InitiatedDate: transaction.InitiatedDate, Records: records},
	)
	requireClientResponse(h.t, "replace transaction", err, response.StatusCode(), http.StatusOK, response.Body)
}

func retainedRecord(record httpclient.JournalRecord) httpclient.CreateJournalRecordRequest {
	kept := httpclient.CreateJournalRecordRequest{
		AccountId: record.AccountId, Amount: record.Amount, CategoryId: record.CategoryId, Currency: record.Currency, MemberId: record.MemberId,
		Memo: record.Memo, ReconciliationStatus: record.ReconciliationStatus, TagIds: &record.TagIds,
	}
	if record.Settlement != nil {
		kept.Settlement = &httpclient.SettlementIntent{Status: *record.Settlement, PendingDate: record.PendingDate, PostedDate: record.PostedDate}
	}

	return kept
}

func (h *plaidHousehold) reconcile(recordIDs ...int64) {
	h.t.Helper()
	response, err := h.REST().BulkSetJournalRecordReconciliationWithResponse(context.Background(), httpclient.BulkSetRecordReconciliationRequest{
		RecordIds: recordIDs, ReconciliationStatus: httpclient.Reconciled,
	})
	requireClientResponse(h.t, "reconcile records", err, response.StatusCode(), http.StatusOK, response.Body)
}

func (h *plaidHousehold) deleteLine(id string) {
	h.t.Helper()
	transaction, _ := h.line(id)
	response, err := h.REST().DeleteTransactionWithResponse(context.Background(), transaction.TransactionId)
	requireClientResponse(h.t, "delete transaction", err, response.StatusCode(), http.StatusNoContent, response.Body)
}

func (h *plaidHousehold) cancelLine(id string) {
	h.t.Helper()
	transaction, _ := h.line(id)
	response, err := h.REST().CancelTransactionWithResponse(context.Background(), transaction.TransactionId)
	requireClientResponse(h.t, "cancel transaction", err, response.StatusCode(), http.StatusOK, response.Body)
}
