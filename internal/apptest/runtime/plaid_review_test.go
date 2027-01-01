package runtime_test

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestPlaidReviewListHoldsUnreconciledBankLines(t *testing.T) {
	household := newPlaidHousehold(t)
	household.enter("2026-07-01", side{account: household.checking, amount: "-7", settles: true}, side{account: household.grocer, category: &household.food, amount: "7"})
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		{ID: "earlier", AccountID: bankChecking, Amount: "30", Date: "2026-08-01", Name: "GROCER 12", Merchant: "Grocer"},
		{ID: "new", AccountID: bankCard, Amount: "20", Date: "2026-08-02", Name: "GROCER 77", Merchant: "Grocer"},
	}})
	household.requireReview("bank_line:unreconciled and lifecycle:active", "earlier", "new")
	household.requireReview("bank_line:reconciled")

	household.replaceSuspense(http.StatusOK, household.grocer, &household.food, "earlier")
	household.requireReview("bank_line:unreconciled and lifecycle:active", "earlier", "new")
	household.reconcileLine("earlier")
	household.requireReview("bank_line:unreconciled and lifecycle:active", "new")
	household.requireReview("bank_line:reconciled", "earlier")
	picked := previewVariables(t, household.Client,
		`[{"id":"picks","kind":"filter","label":"Picks","over":"records","expression":"bank_line:unreconciled"}]`, "SELECT record_id FROM picks",
	)
	requireClientResponse(t, "pick bank lines over records", nil, picked.StatusCode(), http.StatusOK, picked.Body)
	unreconciled, index := household.line("new")
	want := fmt.Sprint(unreconciled.Records[index].RecordId)
	if len(picked.JSON200.Rows) != 1 || *picked.JSON200.Rows[0][0] != want {
		t.Fatalf("records picked = %s, want the unreconciled bank line %s alone, without its other side", picked.Body, want)
	}

	suggested := household.suggestions()["new"]
	if suggested == nil {
		t.Fatal("the new line has no suggestion, want the account and category of the earlier one")
	}
	household.replaceSuspense(http.StatusOK, httpclient.Account{AccountId: suggested.AccountId}, &httpclient.Category{CategoryId: suggested.CategoryId}, "new")
	household.reconcileLine("new")
	household.requireReview("bank_line:unreconciled and lifecycle:active")
	household.requireBooks(
		"2026-07-01: checking:Everyday -7 posted 2026-07-01 | expense:Grocer 7 [Food]",
		"2026-08-01: checking:Everyday -30 posted 2026-08-01 reconciled #earlier | expense:Grocer 30 [Food] reconciled",
		"2026-08-02: card:Travel -20 posted 2026-08-02 reconciled #new | expense:Grocer 20 [Food] reconciled",
	)
}

func TestPlaidSearchFindsWhatTheBankSays(t *testing.T) {
	household := newPlaidHousehold(t)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		{ID: "bistro", AccountID: bankCard, Amount: "20", Date: "2026-08-01", Name: "SQ *CORNER 77", Merchant: "Corner Bistro", Category: "FOOD_AND_DRINK"},
		{ID: "tailor", AccountID: bankCard, Amount: "30", Date: "2026-08-02", Name: "TAILOR 12"},
	}})
	household.replaceSuspense(http.StatusOK, household.grocer, &household.food, "bistro")
	for term, want := range map[string][]string{"corner bis": {"bistro"}, "sq *corner": {"bistro"}, "tailor": {"tailor"}, "and_drink": {}} {
		household.requireListed("a search for "+term, httpclient.ListTransactionsParams{Search: &term}, want...)
	}
}

func TestPlaidSuggestsWhereTheLatestReconciledLineWent(t *testing.T) {
	household := newPlaidHousehold(t)
	market := household.Scenario().Account("expense:Market")
	bought := func(id string, date string, merchant string, name string) apptest.PlaidLine {
		return apptest.PlaidLine{ID: id, AccountID: bankChecking, Amount: "10", Date: date, Merchant: merchant, Name: name}
	}
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		bought("first", "2026-07-01", "Grocer", "GROCER 1"),
		bought("latest", "2026-07-03", "Grocer", "GROCER 2"),
		bought("not-reconciled", "2026-07-05", "Grocer", "GROCER 3"),
		bought("without-merchant", "2026-07-02", "", "CORNER SHOP"),
		bought("mall", "2026-07-01", "Mall", "MALL"),
		bought("mall-split", "2026-07-04", "Mall", "MALL"),
		bought("new-merchant", "2026-08-01", "Grocer", "GROCER 9"),
		bought("new-without-merchant", "2026-08-02", "", "CORNER SHOP"),
		bought("new-after-a-split", "2026-08-03", "Mall", "MALL"),
		bought("new-never-seen", "2026-08-04", "Tailor", "TAILOR"),
	}})
	household.replaceSuspense(http.StatusOK, household.grocer, &household.food, "first", "not-reconciled", "without-merchant", "mall")
	household.replaceSuspense(http.StatusOK, market, &household.food, "latest")
	household.categorize("mall-split", httpclient.Unreconciled, "",
		side{account: household.grocer, category: &household.food, amount: "4"}, side{account: market, category: &household.food, amount: "6"},
	)
	household.reconcileLine("first", "latest", "without-merchant", "mall", "mall-split")

	suggestion := func(account httpclient.Account, basis string) *httpclient.TransactionCategorySuggestion {
		transaction, _ := household.line(basis)
		return &httpclient.TransactionCategorySuggestion{AccountId: account.AccountId, CategoryId: household.food.CategoryId, TransactionId: transaction.TransactionId, InitiatedDate: transaction.InitiatedDate}
	}
	want := map[string]*httpclient.TransactionCategorySuggestion{
		"first": nil, "latest": nil, "not-reconciled": nil, "without-merchant": nil, "mall": nil, "mall-split": nil,
		"new-merchant": suggestion(market, "latest"), "new-without-merchant": suggestion(household.grocer, "without-merchant"),
		"new-after-a-split": nil, "new-never-seen": nil,
	}
	if got := household.suggestions(); !reflect.DeepEqual(got, want) {
		t.Fatalf("suggestions = %+v, want %+v", got, want)
	}
	for _, transaction := range activeTransactions(t, household.Client) {
		if transaction.CategorySuggestion != nil {
			t.Fatalf("transaction = %+v, want no suggestion in a list that did not ask for one", transaction)
		}
	}
}

func TestPlaidReplacesSuspenseByTheOtherSideOfATransfer(t *testing.T) {
	database := filepath.Join(t.TempDir(), "mina.duckdb")
	household := newPlaidHousehold(t, apptest.WithDatabasePath(database))
	savings := household.Scenario().AccountWithCurrency("savings:Rainy Day", "USD")
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		{ID: "posted", AccountID: bankChecking, Amount: "100", Date: "2026-08-03", Name: "Transfer"},
		{ID: "pending", AccountID: bankChecking, Amount: "200", Date: "2026-08-12", Name: "Transfer", Pending: true},
	}})
	household.categorize("posted", httpclient.Unreconciled, "",
		side{account: household.grocer, category: &household.food, amount: "30"}, side{account: household.accountNamed("system:suspense"), amount: "70"},
	)
	household.replaceSuspense(http.StatusOK, savings, &household.food, "posted", "pending")
	household.restart(database)
	household.requireBooks(
		"2026-08-03: checking:Everyday -100 posted 2026-08-03 #posted | expense:Grocer 30 [Food] | savings:Rainy Day 70 posted 2026-08-03",
		"2026-08-12: checking:Everyday -200 pending 2026-08-12 #pending | savings:Rainy Day 200 pending 2026-08-12",
	)
}

func TestPlaidReplacesSuspenseByACounterparty(t *testing.T) {
	household := newPlaidHousehold(t)
	out := bankLine("out", bankChecking, "200", "2026-08-10")
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		bankLine("plain", bankChecking, "10", "2026-08-01"), bankLine("split", bankChecking, "20", "2026-08-02"), out, bankLine("in", bankCard, "-200", "2026-08-10"),
	}})
	household.categorize("split", httpclient.Unreconciled, "",
		side{account: household.grocer, category: &household.food, amount: "5"}, side{account: household.accountNamed("system:suspense"), amount: "15"},
	)
	household.requireMerged(household.linkOf("out"))
	out.Amount = "210"
	household.load(changed(out))
	before := booksOf(t, household.Client)

	for name, refused := range map[string]struct {
		account httpclient.Account
		want    string
	}{
		"an owned account where one of them holds two bank lines": {account: household.Scenario().AccountWithCurrency("savings:Rainy Day", "USD"), want: "exactly one bank line"},
		"a flow account and no category":                          {account: household.grocer, want: "requires a category"},
	} {
		if response := household.replaceSuspense(http.StatusBadRequest, refused.account, nil, "plain", "out"); !strings.Contains(string(response.Body), refused.want) {
			t.Fatalf("%s: refusal = %s, want it to say %q", name, response.Body, refused.want)
		}
	}
	household.requireBooks(before...)
	household.requireSuspenseReplacements(false, "out")
	household.requireSuspenseReplacements(false, "plain", "out")
	household.requireSuspenseReplacements(true, "plain", "split")

	household.replaceSuspense(http.StatusOK, household.Scenario().Account("expense:Market"), &household.food, "plain", "split", "out")
	household.requireBooks(
		"2026-08-01: checking:Everyday -10 posted 2026-08-01 #plain | expense:Market 10 [Food]",
		"2026-08-02: checking:Everyday -20 posted 2026-08-02 #split | expense:Grocer 5 [Food] | expense:Market 15 [Food]",
		"2026-08-10: checking:Everyday -210 posted 2026-08-10 #out | card:Travel 200 posted 2026-08-10 #in | expense:Market 10 [Food]",
	)
}

func TestPlaidComparesBalances(t *testing.T) {
	household := newPlaidHousehold(t)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		{ID: "salary", AccountID: bankChecking, Amount: "-1000", Date: "2026-08-01", Name: "Employer"},
		{ID: "groceries", AccountID: bankChecking, Amount: "50", Date: "2026-08-03", Name: "Grocer"},
		{ID: "coffee", AccountID: bankChecking, Amount: "20", Date: "2026-08-12", Name: "Cafe", Pending: true},
	}})
	compared := func(state httpclient.ProviderBalanceComparisonState, difference string) *httpclient.ProviderBalanceComparison {
		posted, withPending := "950.00000000", "930.00000000"
		return &httpclient.ProviderBalanceComparison{State: state, PostedBalance: &posted, BalanceWithPending: &withPending, Difference: &difference}
	}
	notCompared := &httpclient.ProviderBalanceComparison{State: httpclient.ProviderBalanceComparisonStateNotCompared}
	for name, test := range map[string]struct {
		bank apptest.PlaidAccount
		want *httpclient.ProviderBalanceComparison
	}{
		"the posted balance":        {bank: apptest.PlaidAccount{Current: "950", Currency: "USD"}, want: compared(httpclient.ProviderBalanceComparisonStateMatches, "0.00000000")},
		"the balance with pending":  {bank: apptest.PlaidAccount{Current: "930", Currency: "USD"}, want: compared(httpclient.ProviderBalanceComparisonStateMatches, "0.00000000")},
		"another figure":            {bank: apptest.PlaidAccount{Current: "912.5", Currency: "USD"}, want: compared(httpclient.ProviderBalanceComparisonStateDiffers, "-37.50000000")},
		"no figure":                 {want: notCompared},
		"a figure in another money": {bank: apptest.PlaidAccount{Current: "950", Currency: "EUR"}, want: notCompared},
	} {
		test.bank.AccountID, test.bank.Type = bankChecking, "depository"
		household.plaid.AnswerAccounts(household.bank, apptest.PlaidAccounts(test.bank))
		if got := refreshPlaid(t, household.Client).Connections[0].BankAccounts[0].BalanceComparison; !reflect.DeepEqual(got, test.want) {
			t.Fatalf("comparison with %s = %+v, want %+v", name, got, test.want)
		}
	}

	setPlaidMapping(t, household.Client, httpclient.ProviderMappingRequest{ConnectionHandle: "bank", BankAccountHandle: bankChecking + "-handle", State: httpclient.ProviderBankAccountMappingStateUndecided})
	if got := getPlaid(t, household.Client).Connections[0].BankAccounts[0].BalanceComparison; got != nil {
		t.Fatalf("comparison of a bank account that is not mapped = %+v, want none", got)
	}
}

func TestPlaidComparesNothingUntilItKnowsAgain(t *testing.T) {
	database := filepath.Join(t.TempDir(), "mina.duckdb")
	household := newPlaidHousehold(t, apptest.WithDatabasePath(database))
	other := apptest.PreparedPlaidConnection("other", apptest.PlaidBankAccount{AccountID: "other-savings", Name: "Savings", Type: "depository", Mapping: map[string]any{}})
	household.Close()
	household.Client = newSharedClient(t,
		apptest.WithDatabasePath(database), apptest.WithPlaidKeys(), apptest.WithFakePlaid(household.plaid),
		apptest.WithPlaidConnections(household.bank, other),
	)
	setPlaidMapping(t, household.Client, mapTo("bank", bankChecking+"-handle", household.checking.AccountId, "2026-06-01"))
	setPlaidMapping(t, household.Client, mapTo("other", "other-savings-handle", household.Scenario().AccountWithCurrency("savings:Rainy Day", "USD").AccountId, "2026-06-01"))
	household.plaid.AnswerHealthy(other)
	household.plaid.AnswerAccounts(household.bank, apptest.PlaidAccounts(apptest.PlaidAccount{AccountID: bankChecking, Type: "depository", Current: "-50", Currency: "USD"}))
	household.plaid.AnswerAccounts(other, apptest.PlaidAccounts(apptest.PlaidAccount{AccountID: "other-savings", Type: "depository", Current: "0", Currency: "USD"}))
	household.plaid.AnswerChanges(other, "", apptest.PlaidChanges(apptest.PlaidPage{Next: "other-position"}))
	household.plaid.AnswerChanges(other, "other-position", apptest.PlaidChanges(apptest.PlaidPage{Next: "other-position"}))
	requireStates := func(when string, want ...httpclient.ProviderBalanceComparisonState) {
		t.Helper()
		got := []httpclient.ProviderBalanceComparisonState{}
		for _, connection := range getPlaid(t, household.Client).Connections {
			got = append(got, connection.BankAccounts[0].BalanceComparison.State)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("comparisons %s = %v, want %v", when, got, want)
		}
	}
	const matches, differs, notCompared = httpclient.ProviderBalanceComparisonStateMatches, httpclient.ProviderBalanceComparisonStateDiffers, httpclient.ProviderBalanceComparisonStateNotCompared

	requireStates("before a refresh", notCompared, notCompared)
	refreshPlaid(t, household.Client)
	requireStates("after a refresh and before a load", differs, matches)

	household.plaid.AnswerChanges(household.bank, "", apptest.PlaidError(http.StatusInternalServerError, "API_ERROR", "INTERNAL_SERVER_ERROR"))
	household.LoadPlaid()
	requireStates("after a load that could not read one bank's changes", notCompared, matches)

	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{groceries()}})
	requireStates("after a load of both", matches, matches)
}

// requireReview compares the bank lines that a filter lists, by id.
func (h *plaidHousehold) requireReview(filter string, want ...string) {
	h.t.Helper()
	h.requireListed(filter, httpclient.ListTransactionsParams{Filter: &filter}, want...)
}

func (h *plaidHousehold) requireListed(what string, params httpclient.ListTransactionsParams, want ...string) {
	h.t.Helper()
	response, err := h.REST().ListTransactionsWithResponse(context.Background(), &params)
	requireClientResponse(h.t, "list "+what, err, response.StatusCode(), http.StatusOK, response.Body)
	got := []string{}
	for _, transaction := range response.JSON200.Transactions {
		for _, record := range transaction.Records {
			if record.ExternalId != nil {
				got = append(got, *record.ExternalId)
			}
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) || len(response.JSON200.Transactions) != len(want) {
		h.t.Fatalf("%s lists %v in %d transactions, want %v", what, got, len(response.JSON200.Transactions), want)
	}
}

// suggestions lists every bank line with its suggestion, if it has one.
func (h *plaidHousehold) suggestions() map[string]*httpclient.TransactionCategorySuggestion {
	h.t.Helper()
	suggest := true
	response, err := h.REST().ListTransactionsWithResponse(context.Background(), &httpclient.ListTransactionsParams{SuggestCategories: &suggest})
	requireClientResponse(h.t, "list transactions with suggestions", err, response.StatusCode(), http.StatusOK, response.Body)
	suggestions := map[string]*httpclient.TransactionCategorySuggestion{}
	for _, transaction := range response.JSON200.Transactions {
		for _, record := range transaction.Records {
			if record.ExternalId != nil {
				suggestions[*record.ExternalId] = transaction.CategorySuggestion
			}
		}
	}

	return suggestions
}

func (h *plaidHousehold) replaceSuspense(wantStatus int, account httpclient.Account, category *httpclient.Category, ids ...string) *httpclient.BulkReplaceTransactionAccountResponse {
	h.t.Helper()
	request := httpclient.BulkReplaceTransactionAccountRequest{SourceAccountId: h.accountNamed("system:suspense").AccountId, ReplacementAccountId: account.AccountId}
	if category != nil {
		request.CategoryId = &category.CategoryId
	}
	for _, id := range ids {
		transaction, _ := h.line(id)
		request.TransactionIds = append(request.TransactionIds, transaction.TransactionId)
	}
	response, err := h.REST().BulkReplaceTransactionAccountWithResponse(context.Background(), request)
	requireClientResponse(h.t, "replace system:suspense", err, response.StatusCode(), wantStatus, response.Body)

	return response
}

// requireSuspenseReplacements requires that account search offers system:suspense to replace on the transactions of the bank
// lines, with a flow account in its place, and compares whether it also offers an owned one.
func (h *plaidHousehold) requireSuspenseReplacements(wantOwned bool, ids ...string) {
	h.t.Helper()
	transactionIDs := make([]int64, 0, len(ids))
	for _, id := range ids {
		transaction, _ := h.line(id)
		transactionIDs = append(transactionIDs, transaction.TransactionId)
	}
	search := func(params httpclient.SearchAccountsParams) []string {
		h.t.Helper()
		params.TransactionIds, params.Limit = &transactionIDs, 100
		response, err := h.REST().SearchAccountsWithResponse(context.Background(), &params)
		requireClientResponse(h.t, "search accounts", err, response.StatusCode(), http.StatusOK, response.Body)
		found := []string{}
		for _, item := range response.JSON200.Items {
			found = append(found, item.Fqn)
		}
		return found
	}
	if sources := search(httpclient.SearchAccountsParams{Context: httpclient.SearchAccountsParamsContextBulkSource}); !slices.Contains(sources, "system:suspense") {
		h.t.Fatalf("accounts to replace on %v = %v, want system:suspense among them", ids, sources)
	}
	source := h.accountNamed("system:suspense").AccountId
	replacements := search(httpclient.SearchAccountsParams{Context: httpclient.SearchAccountsParamsContextBulkReplacement, SourceAccountId: &source})
	for fqn, want := range map[string]bool{h.grocer.Fqn: true, h.card.Fqn: wantOwned} {
		if slices.Contains(replacements, fqn) != want {
			h.t.Fatalf("accounts in place of system:suspense on %v = %v, want %s among them: %t", ids, replacements, fqn, want)
		}
	}
	if slices.ContainsFunc(replacements, func(fqn string) bool { return strings.HasPrefix(fqn, "system") }) {
		h.t.Fatalf("accounts in place of system:suspense = %v, want no system account", replacements)
	}
}

func (h *plaidHousehold) reconcileLine(ids ...string) {
	h.t.Helper()
	records := make([]int64, 0, len(ids))
	for _, id := range ids {
		transaction, bank := h.line(id)
		records = append(records, transaction.Records[bank].RecordId)
	}
	h.reconcile(records...)
}

func (h *plaidHousehold) accountNamed(fqn string) httpclient.Account {
	h.t.Helper()
	response, err := h.REST().ListAccountsWithResponse(context.Background(), nil)
	requireClientResponse(h.t, "list accounts", err, response.StatusCode(), http.StatusOK, response.Body)
	index := slices.IndexFunc(response.JSON200.Accounts, func(account httpclient.Account) bool { return account.Fqn == fqn })
	if index < 0 {
		h.t.Fatalf("no account %q", fqn)
	}

	return response.JSON200.Accounts[index]
}
