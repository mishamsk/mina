package runtime_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func requireVariableRows(t *testing.T, client *apptest.Client, variables string, query string, want string) {
	t.Helper()
	response := previewVariables(t, client, variables, query)
	requireClientResponse(t, query, nil, response.StatusCode(), http.StatusOK, response.Body)
	if got := sqlRows(response.JSON200.Rows); got != want {
		t.Errorf("%s = %q, want %q", query, got, want)
	}
}

func queryVariable(id, shape, sql string) string {
	return fmt.Sprintf(`{"id":%q,"kind":"query","label":"Q",%s,"sql":%s}`, id, shape, jsonText(sql))
}

func TestPageQueryVariablesResolveInAnyOrder(t *testing.T) {
	l := newFilterLedger(t)
	declared := []string{
		queryVariable("headline", `"columns":{"spent":"decimal","shops":"integer","lines":"integer","since":"date","note":"text"}`,
			"SELECT sum(r.net_spend) AS spent, count(DISTINCT r.account) AS shops, sum(1) AS lines, (SELECT year_start FROM dates) AS since, $note AS note FROM records r JOIN eaten USING (record_id)"),
		`{"id":"eaten","kind":"filter","label":"Eaten","over":"records","expression":"category:$(meals) and initiated>=$(dates.year_start) and amount<$(dates.cap)"}`,
		queryVariable("meals", `"list":"text"`, "SELECT fqn FROM category WHERE starts_with(fqn, $prefix) ORDER BY fqn"),
		queryVariable("dates", `"columns":{"year_start":"date","cap":"decimal"}`, "SELECT 100 AS cap, date_trunc('year', $as_of) AS year_start"),
		`{"id":"prefix","kind":"value","label":"Prefix","type":"text","value":"Food"}`,
		`{"id":"as_of","kind":"value","label":"As of","type":"date","value":"2026-08-15"}`,
		`{"id":"note","kind":"value","label":"Note","type":"text","value":"so far"}`,
	}
	const query = "SELECT spent, spent * 2, shops, lines, since, note, list_contains($meals, 'Food:Groceries'), (SELECT count(*) FROM eaten) FROM headline"
	const want = "134.00000000 268.00000000 3 3 2026-01-01 so far true 5"
	requireVariableRows(t, l.client, "["+strings.Join(declared, ",")+"]", query, want)
	slices.Reverse(declared)
	requireVariableRows(t, l.client, "["+strings.Join(declared, ",")+"]", query, want)

	putPage(t, l.client, "custom_report", reportPage("["+strings.Join(declared, ",")+"]", query))
	for _, tc := range []struct{ input, want string }{
		{"as_of=2027-01-01", "NULL NULL 0 NULL 2027-01-01 so far true 0"},
		{"prefix=Food:R", "54.00000000 108.00000000 1 1 2026-01-01 so far false 1"},
	} {
		read := readReport(t, l.client, tc.input)
		requireClientResponse(t, tc.input, nil, read.StatusCode(), http.StatusOK, read.Body)
		if got := sqlRows(read.JSON200.Rows); got != tc.want {
			t.Errorf("%s = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestPageQueryVariablesHandRowsFromFilterToFilter(t *testing.T) {
	l := newFilterLedger(t)
	requireVariableRows(t, l.client, `[
		{"id":"pay","kind":"filter","label":"Pay","expression":"account:\"employers:*\" and role:income"},`+
		queryVariable("pay_ids", `"list":"integer"`, "SELECT transaction_id FROM pay")+`,
		{"id":"deposits","kind":"filter","label":"Deposits","over":"records","expression":"transaction:$(pay_ids) and account:\"banks:*\""}]`,
		"SELECT sum(amount), count(*) FROM records JOIN deposits USING (record_id)", "1000.00000000 1")
	// Records without a member leave no NULL in the list.
	requireVariableRows(t, l.client, "["+queryVariable("who", `"list":"text"`, "SELECT DISTINCT member FROM records ORDER BY member")+"]", "SELECT $who", "[Avery, Blake]")
	// FROM category reads the accounting table beside the list $category, and payoff reads the rows of its own WITH.
	requireVariableRows(t, l.client, "["+queryVariable("category", `"list":"text"`, "SELECT fqn FROM category WHERE starts_with(fqn, 'Food')")+","+
		queryVariable("payoff", `"columns":{"months":"integer"}`, "WITH RECURSIVE payoff AS (SELECT 0 AS n, 1200 AS owed UNION ALL SELECT n + 1, owed - 100 FROM payoff WHERE owed > 0) SELECT max(n) AS months FROM payoff")+"]",
		"SELECT string_agg(fqn, ' ' ORDER BY fqn), max(months) FROM category, payoff WHERE list_contains($category, fqn)", "Food:Groceries Food:Restaurants 12")

	split := `[` + queryVariable("split", `"list":"integer"`, "SELECT transaction_id FROM records WHERE category_id IS NOT NULL GROUP BY transaction_id HAVING count(DISTINCT category_id) > 1") + `,
		{"id":"whole","kind":"filter","label":"Whole","expression":"category:\"*\" and lifecycle:active and not transaction:$(split)"}]`
	requireVariableRows(t, l.client, split, l.expand("SELECT count(*), list_contains($split, {shop}), (SELECT count(*) FROM unnest($split) AS t(id)) FROM whole"), "3 true 1")
}

func TestPageQueryVariablesMissingAndEmpty(t *testing.T) {
	l := newFilterLedger(t)
	variables := `[` + queryVariable("gone", `"columns":{"day":"date","size":"decimal","n":"integer","word":"text"}`, "SELECT date AS day, amount AS size, record_id AS n, memo AS word FROM records WHERE false") + `,` +
		queryVariable("partly", `"columns":{"day":"date","n":"integer"}`, "SELECT CAST(NULL AS DATE) AS day, 7 AS n") + `,` +
		queryVariable("empty", `"list":"text"`, "SELECT fqn FROM category WHERE false") + `,` +
		queryVariable("narrowed", `"list":"text"`, "SELECT path FROM unnest($empty) AS t(path) WHERE path <> 'Food'") + `,` +
		queryVariable("first", `"columns":{"day":"date","path":"text"}`, "SELECT NULL AS day, min(path) AS path FROM unnest($empty) AS t(path)") + `,
		{"id":"early","kind":"filter","label":"Early","expression":"initiated<$(gone.day) or amount>$(gone.size) or memo:$(gone.word) or transaction:$(gone.n) or category:$(gone.word) or posted<$(gone.day)"},
		{"id":"late","kind":"filter","label":"Late","expression":"not initiated<$(gone.day)"},
		{"id":"none","kind":"filter","label":"None","expression":"category:$(empty)"},
		{"id":"any","kind":"filter","label":"Any","expression":"not category:$(empty)"}]`
	requireVariableRows(t, l.client, variables, "SELECT g.day, g.size, g.n, g.word, coalesce(g.size, CAST(1 AS DECIMAL(18,8))), p.day, p.n FROM gone g, partly p", "NULL NULL NULL NULL 1.00000000 NULL 7")
	requireVariableRows(t, l.client, variables, "SELECT (SELECT count(*) FROM early), (SELECT count(*) FROM late), (SELECT count(*) FROM none), (SELECT count(*) FROM \"any\"), list_contains($empty, 'Food')", "0 6 0 6 false")
	// The database does not know the type of a bare NULL.
	requireVariableRows(t, l.client, variables, "SELECT path, day, list_contains($narrowed, 'Food') FROM first", "NULL NULL false")
	requireVariableRows(t, l.client, variables, "SELECT path FROM unnest($narrowed) AS t(path)", "")
}

func TestPageQueryVariablesFailByField(t *testing.T) {
	l := newFilterLedger(t)
	const later = `{"id":"after","kind":"filter","label":"After","expression":"initiated>$(bad.day)"}`
	for _, tc := range []struct{ shape, sql, want string }{
		{`"columns":{"day":"date"}`, "SELECT date AS day FROM records", "returned 10 rows; a query with columns returns at most one"},
		{`"columns":{"day":"date","n":"integer"}`, "SELECT $today AS day", "must return exactly the declared columns day date, n integer; it returned day date"},
		{`"columns":{"day":"date"}`, "SELECT $today AS day, 1 AS n", "must return exactly the declared columns day date; it returned day date, n integer"},
		{`"columns":{"day":"date"}`, "SELECT $today AS date", "must return exactly the declared columns day date; it returned date date"},
		{`"columns":{"day":"date"}`, "SELECT '2026-01-01' AS day", "must return exactly the declared columns day date; it returned day text"},
		{`"columns":{"day":"date"}`, "SELECT lunch AS day FROM records", "Check column lunch in the accounting schema"},
	} {
		variables := `[` + later + `,` + queryVariable("bad", tc.shape, tc.sql) + `,` + queryVariable("next", `"list":"integer"`, "SELECT transaction_id FROM after") + `]`
		response := previewVariables(t, l.client, variables, "SELECT count(*) FROM unnest($next) AS t(id)")
		requireRequestError(t, tc.sql, response.StatusCode(), response.Body, http.StatusBadRequest, "invalid_request", `"message":"variables[1].sql: `+tc.want)
		requireVariableRows(t, l.client, variables, "SELECT 1", "1")
	}
	for _, tc := range []struct{ typ, sql, want string }{
		{"text", "SELECT record_id FROM records", "must return one column of type text for its list; it returned record_id integer"},
		{"integer", "SELECT record_id, 1 AS n FROM records", "must return one column of type integer for its list; it returned record_id integer, n integer"},
	} {
		response := previewVariables(t, l.client, `[`+queryVariable("bad", `"list":"`+tc.typ+`"`, tc.sql)+`]`, "SELECT len($bad)")
		requireRequestError(t, tc.sql, response.StatusCode(), response.Body, http.StatusBadRequest, "invalid_request", `"message":"variables[0].sql: `+tc.want)
	}

	page := `{"id":"custom_report","title":"Report","variables":[` + queryVariable("bad", `"columns":{"day":"date"}`, "SELECT date AS day FROM records") + `,` + later + `],"widgets":[
		{"id":"sums","kind":"sql","config":{"query":"SELECT count(*) FROM after","display":"table"}},{"id":"fine","kind":"sql","config":{"query":"SELECT count(*) FROM records","display":"table"}}]}`
	putPage(t, l.client, "custom_report", page)
	failed := readReport(t, l.client)
	requireRequestError(t, "stored", failed.StatusCode(), failed.Body, http.StatusBadRequest, "invalid_request", "variables[0].sql: returned 10 rows")
	fine, err := l.client.REST().GetSQLWidgetDataWithResponse(t.Context(), "custom_report", "fine", nil)
	requireClientResponse(t, "independent widget", err, fine.StatusCode(), http.StatusOK, fine.Body)
}

func TestPageQueryVariablesAreRejectedByField(t *testing.T) {
	client := newSharedClient(t)
	filter := func(id, expression string) string {
		return fmt.Sprintf(`{"id":%q,"kind":"filter","label":"F","expression":%s}`, id, jsonText(expression))
	}
	dates := queryVariable("dates", `"columns":{"as_of":"date","n":"integer"}`, "SELECT $today AS as_of, 1 AS n")
	for _, tc := range []struct{ variables, query, want string }{
		{queryVariable("q", `"columns":{"n":"integer"},"list":"text"`, "SELECT 1"), "SELECT 1", "variables[0].columns: give either columns or list"},
		{`{"id":"q","kind":"query","label":"Q","sql":"SELECT 1"}`, "SELECT 1", "variables[0].columns: give either columns or list"},
		{`{"id":"q","kind":"query","label":"Q","list":"text"}`, "SELECT 1", "variables[0].sql: is required"},
		{queryVariable("q", `"list":"date"`, "SELECT 1"), "SELECT 1", "variables[0].list: must be text or integer"},
		{queryVariable("q", `"columns":{}`, "SELECT 1"), "SELECT 1", "variables[0].columns: must declare at least one figure"},
		{queryVariable("q", `"columns":{"n":"money"}`, "SELECT 1"), "SELECT 1", "variables[0].columns.n: must be date, integer, decimal or text"},
		{queryVariable("q", `"columns":{"Total":"integer"}`, "SELECT 1"), "SELECT 1", `variables[0].columns: figure name \"Total\" must match`},
		{queryVariable("q", `"list":"text"`, " "), "SELECT 1", "variables[0].sql: expected nonblank SQL without NUL"},
		{queryVariable("q", `"list":"text"`, "DELETE FROM category"), "SELECT 1", "variables[0].sql: expected one SELECT statement"},
		{queryVariable("q", `"list":"text"`, "SELECT $missing"), "SELECT 1", `variables[0].sql: \"$missing\" is not a value or list of the page`},
		{dates, "SELECT $dates", `query: \"$dates\" is not a value or list of the page`},
		{dates + "," + filter("f", "initiated<$(dates)"), "SELECT 1", "variables[1].expression: filter names $(dates), which holds figures, so write one as $(dates.as_of), at byte 10"},
		{dates + "," + filter("f", "initiated<$(dates.end)"), "SELECT 1", "variables[1].expression: filter names $(dates.end), and dates has no figure end, at byte 10"},
		{dates + "," + filter("f", "initiated<$(dates.n)"), "SELECT 1", "variables[1].expression: filter field initiated needs a date, and $(dates.n) is of type integer at byte 10"},
		{dates + "," + filter("f", "initiated<$(today.day)"), "SELECT 1", "variables[1].expression: filter names $(today.day), and today has no figure day, at byte 10"},
		{queryVariable("q", `"list":"integer"`, "SELECT n FROM unnest($q) AS t(n)"), "SELECT 1", "variables[0].sql: needs itself: q → q"},
		{queryVariable("a", `"list":"integer"`, "SELECT transaction_id FROM b") + "," + filter("b", "transaction:$(c)") + "," + queryVariable("c", `"list":"integer"`, "SELECT n FROM unnest($a) AS t(n)"), "SELECT 1", "variables[0].sql: needs itself: a → b → c → a"},
		{filter("b", "transaction:$(a)") + "," + queryVariable("a", `"list":"integer"`, "SELECT transaction_id FROM b"), "SELECT 1", "variables[0].expression: needs itself: b → a → b"},
	} {
		variables := "[" + tc.variables + "]"
		preview := previewVariables(t, client, variables, tc.query)
		requireRequestError(t, "preview "+variables, preview.StatusCode(), preview.Body, http.StatusBadRequest, "invalid_request", `"message":"`+tc.want)
		saved, err := client.REST().PutPageWithBodyWithResponse(t.Context(), "custom_report", "application/json", strings.NewReader(reportPage(variables, tc.query)))
		requireNoTransportError(t, "put "+variables, err)
		want := tc.want
		if strings.HasPrefix(want, "query: ") {
			want = "widgets[0].config." + want
		}
		requireRequestError(t, "save "+variables, saved.StatusCode(), saved.Body, http.StatusBadRequest, "invalid_request", `"message":"`+want)
	}
}

func TestConcurrentPageQueryVariableDeadline(t *testing.T) {
	clock := apptest.NewFakeClock(time.Date(2026, 5, 31, 12, 0, 0, 0, time.UTC))
	client := apptest.New(t, apptest.WithClock(clock))
	// The second variable runs first and never ends, so its deadline is the only one set.
	variables := "[" + queryVariable("total", `"columns":{"n":"integer"}`, "SELECT sum(n) AS n FROM unnest($endless) AS t(n)") + "," +
		queryVariable("endless", `"list":"integer"`, "SELECT sum(i % 2) FROM range(9223372036854775807) t(i)") + "]"
	const want = `"message":"variables[1].sql: execution exceeded two seconds`
	done := make(chan error, 1)
	go func() {
		response, err := client.REST().PreviewSQLWidgetWithResponse(t.Context(), httpclient.SQLWidgetPreview{Query: "SELECT n FROM total", Display: "table", Variables: ptrTo(json.RawMessage(variables))})
		if err == nil && !strings.Contains(string(response.Body), want) {
			err = fmt.Errorf("response %s, want %s", response.Body, want)
		}
		done <- err
	}()
	clock.WaitForDeadline(t, clock.Now().Add(2*time.Second))
	clock.Advance(2 * time.Second)
	if err := apptest.AwaitValue(t, done, "variable timeout"); err != nil {
		t.Fatal(err)
	}
}

// steppingClock moves a tenth of a second whenever it is read, so the queries of one read start at later and later times
// however long they really run.
type steppingClock struct{ *apptest.FakeClock }

func (c steppingClock) Now() time.Time {
	now := c.FakeClock.Now()
	c.Advance(100 * time.Millisecond)
	return now
}

// A read longer than two seconds passes, because each of its queries has its own, and midnight does not change its date.
func TestPageQueryVariablesOutlastOneDeadlineOnOneDate(t *testing.T) {
	clock := apptest.NewFakeClock(time.Date(2026, 5, 31, 12, 0, 0, 0, time.UTC))
	client := newSharedClient(t, apptest.WithClock(steppingClock{clock}))
	const shape = `"columns":{"day":"date"}`
	variables := []string{queryVariable("day0", shape, "SELECT $today AS day")}
	for n := range 24 {
		variables = append(variables, queryVariable(fmt.Sprintf("day%d", n+1), shape, fmt.Sprintf("SELECT CASE WHEN day = $today THEN day END AS day FROM day%d", n)))
	}
	midnight := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	clock.Set(midnight.Add(-2 * time.Second))
	response := previewVariables(t, client, "["+strings.Join(variables, ",")+"]", "SELECT day, $today FROM day24")
	if want := `"rows":[["2026-05-31","2026-05-31"]],"today":"2026-05-31","today_ends_at":"2026-06-01T00:00:00Z"`; !strings.Contains(string(response.Body), want) {
		t.Fatalf("response %s, want %s", response.Body, want)
	}
	if now := clock.Now(); !now.After(midnight) {
		t.Fatalf("the read ended at %s, want one of more than two seconds that crosses midnight", now)
	}
}

func TestPageRecordSaysWhatItsVariablesAndWidgetsRead(t *testing.T) {
	l := newFilterLedger(t)
	definition := `{"id":"custom_reads","title":"Reads","variables":[
		{"id":"meals","kind":"filter","label":"Meals","expression":"category:$(food) and initiated<=$(bounds.cutoff)"},` +
		queryVariable("bounds", `"columns":{"cutoff":"date"}`, "SELECT cutoff FROM DATES") + `,` +
		queryVariable("dates", `"columns":{"cutoff":"date"}`, "SELECT $as_of AS cutoff, 'food' AS food") + `,` +
		queryVariable("cutoff", `"columns":{"day":"date"}`, "SELECT $today AS day") + `,
		{"id":"as_of","kind":"value","label":"As of","type":"date","value":"2026-08-15"},
		{"id":"food","kind":"value","label":"Food","type":"text","value":"Food"}],
		"widgets":[
		{"id":"note","kind":"markdown","config":{"text":"Costs $food"}},
		{"id":"spent","kind":"stat","config":{"label":"Through {{as_of}}","measure":"net_spend","filter":"meals","from":"2026-01-01","to":"$(dates.cutoff)"}},
		{"id":"shops","kind":"sql","config":{"query":"WITH cutoff AS (SELECT 1) SELECT count(*) AS cutoff FROM cutoff, records JOIN Meals USING (transaction_id)","display":"table"}},
		{"id":"list","kind":"transactions","config":{"form":"preview","limit":3,"style":"table","filter":"initiated<=$(cutoff.day)"}}]}`
	want := httpclient.PageReads{
		Variables: map[string][]string{"meals": {"bounds", "dates", "as_of", "food"}, "bounds": {"dates", "as_of"}, "dates": {"as_of"}},
		Widgets:   map[string][]string{"spent": {"meals", "bounds", "dates", "as_of", "food"}, "shops": {"meals", "bounds", "dates", "as_of", "food"}, "list": {"cutoff"}},
	}
	if got := putPage(t, l.client, "custom_reads", definition).Reads; !reflect.DeepEqual(got, want) {
		t.Errorf("saved reads = %v, want %v", got, want)
	}
	if got := getPage(t, l.client, "custom_reads", nil).Reads; !reflect.DeepEqual(got, want) {
		t.Errorf("stored reads = %v, want %v", got, want)
	}
}
