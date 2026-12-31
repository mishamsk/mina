package runtime_test

import (
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func listsPage(variables string, widgets ...string) string {
	return fmt.Sprintf(`{"id":"custom_lists","title":"Lists","variables":[%s],"widgets":[%s]}`, variables, strings.Join(widgets, ","))
}

func listWidget(id, filter string) string {
	return fmt.Sprintf(`{"id":%q,"kind":"transactions","config":{"form":"preview","limit":5,"filter":%s}}`, id, jsonText(filter))
}

// listThroughPage lists every transaction a filter picks with the names of a page.
func listThroughPage(t *testing.T, client *apptest.Client, page, filter string, inputs ...string) *httpclient.ListTransactionsResponse {
	t.Helper()
	params := &httpclient.ListTransactionsParams{PageId: &page, Filter: &filter}
	if len(inputs) > 0 {
		params.Input = &inputs
	}
	response, err := client.REST().ListTransactionsWithResponse(t.Context(), params)
	requireNoTransportError(t, "list "+filter, err)
	return response
}

func TestTransactionListReadsPageNamesOnStoredAndProjectedAlike(t *testing.T) {
	f := newFilterParityFixture(t)
	putPage(t, f.client, "custom_lists", listsPage(strings.Join([]string{
		`{"id":"places","kind":"list","label":"Places","type":"text","values":["bank:Harbor:Savings","shops"]}`,
		`{"id":"nothing","kind":"list","label":"Nothing","type":"text","values":[]}`,
		`{"id":"health","kind":"value","label":"Health","type":"text","value":"Health"}`,
		`{"id":"goals","kind":"list","label":"Goals","type":"text","values":["Goals:Save"]}`,
		`{"id":"person","kind":"value","label":"Person","type":"text","value":"Blake"}`,
		`{"id":"plans","kind":"list","label":"Plans","type":"text","values":["Daily:refund","Daily:mixed"]}`,
		`{"id":"dues","kind":"value","label":"Dues","type":"text","value":"monthly DUES"}`,
		`{"id":"size","kind":"value","label":"Size","type":"decimal","value":"50"}`,
		queryVariable("dates", `"columns":{"before":"date","never":"date"}`, "SELECT $today - 1 AS before, CAST(NULL AS DATE) AS never"),
		queryVariable("found", `"list":"text"`, "SELECT fqn FROM category WHERE fqn LIKE 'Work%'"),
		queryVariable("ids", `"list":"integer"`, `SELECT transaction_id FROM "transaction"`),
	}, ","), listWidget("one", "class:spend")))
	f.page = ptrTo("custom_lists")

	const all = "spend refund income clawback transfer exchange adjustment mixed"
	for _, tc := range []struct{ expression, stored, projected string }{
		{"account:$(places)", "spend refund transfer mixed", "spend refund transfer mixed"},
		{"account:$(nothing)", "", ""},
		{"category:$(health)", "spend", "spend"},
		{"category:$(found)", "income clawback mixed", "income clawback mixed"},
		{"tag:$(goals)", "spend transfer", "spend transfer"},
		{"tag:$(nothing)", "", ""},
		{"member:$(person)", "refund income", "refund income"},
		{"recurring_definition:$(plans)", "refund mixed", "refund mixed"},
		{"recurring_definition:$(nothing)", "", ""},
		{"memo:$(dues)", "spend", "spend"},
		{"memo=$(dues)", "", ""},
		{"amount>=$(size)", "spend income transfer", "spend income transfer"},
		{"initiated<=$(today)", all, ""},
		{"initiated>$(dates.before)", all, all},
		{"initiated>$(dates.never)", "", ""},
		{"posted>$(dates.never)", "", ""},
		{"transaction:$(ids)", all, ""},
	} {
		f.require(t, tc.expression, tc.stored, tc.projected)
	}
}

func TestTransactionListReadsAPageThroughItsVariables(t *testing.T) {
	l := newFilterLedger(t)
	putPage(t, l.client, "custom_lists", listsPage(l.expand(ledgerVariables)+","+queryVariable("bad", `"columns":{"day":"date"}`, "SELECT date AS day FROM records"),
		listWidget("one", "category:$(food)")))
	names := func(response *httpclient.ListTransactionsResponse) string {
		t.Helper()
		requireClientResponse(t, "list", nil, response.StatusCode(), http.StatusOK, response.Body)
		var found []string
		for name, transaction := range l.transactions {
			if slices.ContainsFunc(response.JSON200.Transactions, func(listed httpclient.Transaction) bool { return listed.TransactionId == transaction.TransactionId }) {
				found = append(found, name)
			}
		}
		slices.Sort(found)
		return strings.Join(found, " ")
	}
	if got := names(listThroughPage(t, l.client, "custom_lists", "category:$(food) and initiated>=$(cut) and not lifecycle:expected")); got != "market void" {
		t.Errorf("list = %q, want market void", got)
	}
	if got := names(listThroughPage(t, l.client, "custom_lists", "category:$(food) and initiated>=$(cut)", "food=Food:Restaurants", "cut=2026-06-01")); got != "dinner" {
		t.Errorf("list with inputs = %q, want dinner", got)
	}
	if got := names(listThroughPage(t, l.client, "overview", "initiated=$(today)")); got != "" {
		t.Errorf("list of today = %q, want none", got)
	}

	unknown := listThroughPage(t, l.client, "custom_gone", "initiated=$(today)")
	requireRequestError(t, "unknown page", unknown.StatusCode(), unknown.Body, http.StatusNotFound, "not_found", "page not found")
	for _, tc := range []struct {
		page, filter, want string
		inputs             []string
	}{
		{"custom_lists", "initiated>$(bad.day)", "variables[12].sql: returned 10 rows; a query with columns returns at most one", nil},
		{"custom_lists", "initiated>$(lost)", "filter names $(lost), which is not a variable of the page, at byte 10", nil},
		{"overview", "category:$(food)", "filter names $(food), which is not a variable of the page, at byte 9", nil},
		{"custom_lists", "category:$(cut)", "filter field category needs a text or a text list, and $(cut) is of type date at byte 9", nil},
		{"custom_lists", "category:$(food)", `input: \"spots\" is not a value variable`, []string{"spots=Food"}},
		{"custom_lists", "category:$(food)", "Food::Bad", []string{"food=Food::Bad"}},
	} {
		response := listThroughPage(t, l.client, tc.page, tc.filter, tc.inputs...)
		requireRequestError(t, tc.filter, response.StatusCode(), response.Body, http.StatusBadRequest, "invalid_request", tc.want)
	}
	alone, err := l.client.REST().ListTransactionsWithResponse(t.Context(), &httpclient.ListTransactionsParams{Filter: ptrTo("class:spend"), Input: &[]string{"food=Food"}})
	requireNoTransportError(t, "input alone", err)
	requireRequestError(t, "input alone", alone.StatusCode(), alone.Body, http.StatusBadRequest, "invalid_request", "input needs page_id")
}

func TestPageListsNameFilters(t *testing.T) {
	l := newFilterLedger(t)
	const variables = `{"id":"home","kind":"value","label":"Home","type":"text","value":"Household"},
		{"id":"goods","kind":"filter","label":"Goods","expression":"category:$(home)"},
		{"id":"rows","kind":"filter","label":"Rows","over":"records","expression":"category:$(home)"},
		{"id":"day","kind":"value","label":"Day","type":"date","value":"2026-01-01"}`
	var rejections []rejection
	for _, tc := range []struct{ filter, want string }{
		{"$(gone)", "names $(gone), which is not a variable of the page"},
		{"$(day)", "names $(day), which is not a filter"},
		{"$(rows)", "names $(rows), a filter over records; a list takes one over transactions"},
		{"$(today)", "names $(today), which is not a filter"},
		{"category:$(gone)", "filter names $(gone), which is not a variable of the page, at byte 9"},
		{"category:$(goods)", "filter names $(goods), another filter, at byte 9"},
		{"category:$(day)", "filter field category needs a text or a text list, and $(day) is of type date at byte 9"},
		{"$(goods) and class:spend", `filter term "$" needs a field:value`},
	} {
		rejections = append(rejections, rejection{name: tc.filter, body: listsPage(variables, listWidget("one", tc.filter)), fragment: "widgets[0].config.filter: " + tc.want})
	}
	for _, form := range []string{`"form":"browse"`, `"form":"full"`} {
		rejections = append(rejections, rejection{name: form, body: listsPage(variables, `{"id":"one","kind":"transactions","config":{`+form+`,"filter":"$(rows)"}}`), fragment: "widgets[0].config.filter: names $(rows)"})
	}
	requireRejections(t, l.client, "custom_lists", rejections)

	putPage(t, l.client, "custom_lists", listsPage(variables, listWidget("named", "$(goods)"), listWidget("reads", "not category:$(home)"), listWidget("plain", "class:spend")))
	moved, err := l.client.REST().RestructureCategoriesWithResponse(t.Context(), httpclient.RestructureRequest{FromFqn: "Household", ToFqn: "Goods"})
	requireClientResponse(t, "move", err, moved.StatusCode(), http.StatusOK, moved.Body)
	const missing, group = `category path "Household" has no active category at or under it`, "the missing category group “Household”."
	want := []httpclient.PageNotice{
		{WidgetId: "named", Field: "variables[0].value", Message: missing, Reference: group},
		{WidgetId: "reads", Field: "variables[0].value", Message: missing + "; under not, the filter can match every row", Reference: group + " This condition can match every transaction."},
	}
	if notices := getPage(t, l.client, "custom_lists", nil).Notices; !reflect.DeepEqual(notices, want) {
		t.Errorf("notices = %+v, want %+v", notices, want)
	}
}
