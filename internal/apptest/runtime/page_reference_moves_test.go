package runtime_test

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestPageReferencesAfterLeafToGroupAndPartialMoves(t *testing.T) {
	client := apptest.New(t, apptest.WithClock(apptest.NewFakeClock(time.Date(2026, time.August, 15, 12, 0, 0, 0, time.UTC))))
	scenario := client.Scenario()
	checking := scenario.AccountWithCurrency("banks:Checking", "USD").AccountId
	shop := scenario.AccountWithType("merchants:Shop", httpclient.WritableAccountTypeFlow).AccountId
	groceries := scenario.CategoryWithIntent("Food:Groceries", httpclient.CategoryEconomicIntentExpense).CategoryId
	dining := scenario.CategoryWithIntent("Food:Dining", httpclient.CategoryEconomicIntentExpense).CategoryId
	bought := createOverviewTransaction(t, client, "2026-08-01", balanceRecord(checking, "USD", "-40"), record(shop, groceries, "USD", "40")).TransactionId
	dined := createOverviewTransaction(t, client, "2026-08-02", balanceRecord(checking, "USD", "-25"), record(shop, dining, "USD", "25")).TransactionId
	definition := fmt.Sprintf(`{"id":"custom_food","title":"Food",`+
		`"scope":{"source":"fixed","entity_kind":"category","scope_kind":"group","path":"Food"},"widgets":[`+
		`{"id":"food","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":5}},`+
		`{"id":"by_id","kind":"transactions","scope":{"source":"fixed","entity_kind":"category","scope_kind":"leaf","id":%d},"config":{"form":"preview","limit":5}},`+
		`{"id":"exact","kind":"transactions","config":{"form":"preview","limit":5,"filter":"category:\"Food:Groceries\""}},`+
		`{"id":"by_path","kind":"transactions","config":{"form":"preview","limit":5,"filter":"category:\"Food:Groceries:*\""}},`+
		`{"id":"flow","kind":"flow_report","config":{"include_category_path":["Food:Groceries"]}},`+
		`{"id":"balances","kind":"balances","config":{}}]}`, groceries)
	putPage(t, client, "custom_food", definition)

	// Leaf-to-group: the ID and the path follow the leaf, while the exact FQN now names a group.
	restructureCategories(t, client, "Food:Groceries", "Food:Groceries:Store")
	page := getPage(t, client, "custom_food", nil)
	requireDefinition(t, "definition after leaf-to-group", page.Definition, definition)
	want := []httpclient.PageNotice{{WidgetId: "exact", Field: "filter", Message: `category "Food:Groceries" is not active`, Reference: `the missing category “Food:Groceries”.`}}
	if !reflect.DeepEqual(page.Notices, want) {
		t.Fatalf("notices after leaf-to-group = %+v, want %+v", page.Notices, want)
	}
	assertTransactionIDs(t, listTransactionsWithDSLFilter(t, client, fmt.Sprintf("category:#%d", groceries)).JSON200.Transactions, []int64{bought})
	assertTransactionIDs(t, listTransactionsWithDSLFilter(t, client, `category:"Food:Groceries:*"`).JSON200.Transactions, []int64{bought})
	report := getHouseholdFlowReportWithParams(t, client, &httpclient.GetHouseholdFlowReportParams{IncludeCategoryPath: &[]string{"Food:Groceries"}})
	assertRankedBreakdown(t, report.Breakdown, "Food:Groceries:Store")

	// Partial move: the page scope still resolves, so its selection shrinks without a warning.
	assertTransactionIDs(t, listTransactionsWithDSLFilter(t, client, `category:"Food:*"`).JSON200.Transactions, []int64{dined, bought})
	restructureCategories(t, client, "Food:Dining", "Meals:Dining")
	page = getPage(t, client, "custom_food", nil)
	requireDefinition(t, "definition after partial move", page.Definition, definition)
	if !reflect.DeepEqual(page.Notices, want) {
		t.Fatalf("notices after partial move = %+v, want %+v", page.Notices, want)
	}
	assertTransactionIDs(t, listTransactionsWithDSLFilter(t, client, `category:"Food:*"`).JSON200.Transactions, []int64{bought})
}

func TestNativePagesWarnWhenTheLastDescendantOfASavedPathMoves(t *testing.T) {
	client := apptest.New(t)
	client.Scenario().Category("Food:Dining:Cafe")
	client.Scenario().Category("Food:Groceries")
	browser := `{"id":"transactions","title":"Transactions","primary_widget":"list","widgets":[` +
		`{"id":"list","kind":"transactions","config":{"form":"full","filter":"not category:\"Food:Dining:*\""}}]}`
	group := `{"id":"category_group","title":"Category group","scope":{"source":"url","entity_kind":"category","scope_kind":"group"},"primary_widget":"recent","widgets":[` +
		`{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{"excluded_contributor_id":["category:Food:Dining"]}},` +
		`{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`
	putPage(t, client, "transactions", browser)
	putPage(t, client, "category_group", group)

	restructureCategories(t, client, "Food:Dining:Cafe", "Meals:Cafe")
	const message = `category path "Food:Dining" has no active category at or under it`
	const missing = `the missing category group “Food:Dining”.`
	for _, testCase := range []struct {
		id, definition string
		want           httpclient.PageNotice
	}{
		{id: "transactions", definition: browser, want: httpclient.PageNotice{WidgetId: "list", Field: "filter", Message: message + "; under not, the filter can match every row", Reference: missing + " This condition can match every transaction."}},
		{id: "category_group", definition: group, want: httpclient.PageNotice{WidgetId: "flow", Field: "excluded_contributor_id[0]", Message: message, Reference: missing}},
	} {
		page := getPage(t, client, testCase.id, nil)
		requireDefinition(t, testCase.id+" after the move", page.Definition, testCase.definition)
		if want := []httpclient.PageNotice{testCase.want}; !reflect.DeepEqual(page.Notices, want) {
			t.Fatalf("%s notices = %+v, want %+v", testCase.id, page.Notices, want)
		}
	}
}
