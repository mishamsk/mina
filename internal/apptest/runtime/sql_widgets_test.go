package runtime_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestSQLWidget(t *testing.T) {
	c := apptest.New(t)
	ctx := context.Background()
	const query = `WITH months AS (SELECT CAST(d AS DATE) AS month FROM generate_series(DATE '2026-01-01', DATE '2026-02-01', INTERVAL 1 MONTH) t(d)) SELECT month, lag(1.25) over(order by month) AS previous FROM months ORDER BY month; `
	preview, err := c.REST().PreviewSQLWidgetWithResponse(ctx, httpclient.SQLWidgetPreview{Query: query, Display: "trend"})
	requireClientResponse(t, "preview", err, preview.StatusCode(), 200, preview.Body)
	if rows := preview.JSON200.Rows; len(rows) != 2 || rows[0][1] != nil || *rows[1][1] != "1.25000000" {
		t.Fatalf("trend %s", preview.Body)
	}
	const definition = `{"id":"custom_report","title":"Review","widgets":[{"id":"food","kind":"sql","config":{"query":%q,"display":"trend"}},{"id":"balances","kind":"balances","config":{}},{"id":"broken","kind":"sql","config":{"query":"SELECT missing_field FROM category","display":"table"}}]}`
	saved := fmt.Sprintf(definition, query)
	putPage(t, c, "custom_report", saved)
	for _, unsafe := range []string{"SELECT 1e400", "DELETE FROM category", "SELECT 1; SELECT 2", "select * from 'file.csv'", "with bad as (select * from read_csv('file')) select 1", "select ?"} {
		r, err := c.REST().PutPageWithBodyWithResponse(ctx, "custom_report", "application/json", strings.NewReader(fmt.Sprintf(definition, unsafe)))
		requireClientResponse(t, unsafe, err, r.StatusCode(), 400, r.Body)
		if !strings.Contains(string(r.Body), "widgets[0].config.query") {
			t.Fatal(string(r.Body))
		}
	}
	requireDefinition(t, "unchanged", getPage(t, c, "custom_report", nil).Definition, saved)
	for _, tc := range []struct {
		page, id string
		status   int
		want     string
	}{{"custom_report", "broken", 400, "missing_field"}, {"custom_report", "absent", 404, "not_found"}, {"overview", "balances", 404, "not_found"}, {"custom_report", "balances", 404, "not_found"}, {"custom_report", "food", 200, "1.25000000"}} {
		r, err := c.REST().GetSQLWidgetDataWithResponse(ctx, tc.page, tc.id, nil)
		requireClientResponse(t, tc.id, err, r.StatusCode(), tc.status, r.Body)
		if r.HTTPResponse.Header.Get("Cache-Control") != "no-store" || !strings.Contains(string(r.Body), tc.want) {
			t.Fatal(string(r.Body))
		}
	}
}

func TestSQLPreview(t *testing.T) {
	c := apptest.New(t)
	refs := c.Scenario().TransactionRefs()
	c.Scenario().BalancedTransaction(refs)
	cases := []struct {
		q       string
		display httpclient.SQLWidgetDisplay
		status  int
		want    string
	}{
		{fmt.Sprintf(`SELECT initiated_date, count(*) FROM journal_record JOIN "transaction" USING(transaction_id) WHERE list_contains(tag_ids, %d) GROUP BY initiated_date`, refs.TagID), "trend", 200, `["2024-01-02","1"]`},
		{"SELECT 1; /* done */", "table", 200, `[["1"]]`},
		{`SELECT economic_intent, created_at FROM category WHERE false`, "table", 200, `"instant"`},
		{`SELECT trim(' hi '),extract(month FROM current_date), TIMESTAMPTZ '2026-05-01 00:00:00+00'`, "table", 200, "2026-05-01T00:00:00Z"},
		{`WITH "résumé totals" AS (SELECT 1 AS total) SELECT total FROM "résumé totals"`, "table", 200, `[["1"]]`},
		{"SELECT acct.fqn FROM account AS a", "table", 400, "acct"},
		{"SELECT count(*) FROM account JOIN journal_record USING (acount_id)", "table", 400, "acount_id"},
		{"SELECT CAST(date_trunc('quarter', DATE '2026-05-31') - INTERVAL 1 QUARTER AS DATE)", "table", 200, "2026-01-01"},
		{"SELECT fqn FROM category WHERE fqn ILIKE 'travel!_%' ESCAPE '!'", "table", 200, "fqn"},
		{"SELECT * FROM", "table", 400, "position"},
		{"SELECT 1 WHERE 1e999 > 0", "table", 400, "query"},
		{"SELECT 1", "trend", 400, "display"},
		{"SELECT current_date, 1 FROM range(2)", "trend", 400, "increasing"},
		{"SELECT 1; INSERT INTO tag DEFAULT VALUES", "table", 400, "SELECT"},
		{"SELECT NULL::DATE, 2", "trend", 400, "increasing"},
	}
	for _, tc := range cases {
		r, err := c.REST().PreviewSQLWidgetWithResponse(context.Background(), httpclient.SQLWidgetPreview{Query: tc.q, Display: tc.display})
		requireClientResponse(t, tc.q, err, r.StatusCode(), tc.status, r.Body)
		if !strings.Contains(string(r.Body), tc.want) {
			t.Fatalf("%s: %s", tc.q, r.Body)
		}
	}
	operation := "previewSQLWidget"
	entries := listAPIAuditEntries(t, c, &httpclient.ListAPIAuditEntriesParams{OperationId: &operation})
	if int(entries.TotalCount) != len(cases) {
		t.Fatal(entries.TotalCount)
	}
	for _, e := range entries.Entries {
		if e.RequestJsonPresent || e.ResponseJsonPresent {
			t.Fatal("preview retained bodies")
		}
	}
}

func TestSQLFormats(t *testing.T) {
	c := apptest.New(t)
	ctx := context.Background()
	const definition = `{"id":"custom_formats","title":"Formats","widgets":[{"id":"totals","kind":"sql","config":{"query":"SELECT 5.25 AS spent, DATE '2026-05-01' AS month, 'Food' AS name","display":"table","formats":{"spent":"usd_compact","month":"month"}}},{"id":"typo","kind":"sql","config":{"query":"SELECT 1 AS spent","display":"table","formats":{"spend":"usd"}}}]}`
	putPage(t, c, "custom_formats", definition)
	requireDefinition(t, "formats", getPage(t, c, "custom_formats", nil).Definition, definition)
	requireRejections(t, c, "custom_formats", []rejection{
		{name: "unknown format", body: strings.Replace(definition, `"usd_compact"`, `"eur"`, 1), fragment: "widgets[0].config.formats.spent: must be usd, usd_compact"},
		{name: "unnamed format", body: strings.Replace(definition, `"usd_compact"`, `null`, 1), fragment: "widgets[0].config.formats.spent"},
	})
	data, err := c.REST().GetSQLWidgetDataWithResponse(ctx, "custom_formats", "totals", nil)
	requireClientResponse(t, "formatted columns", err, data.StatusCode(), 200, data.Body)
	data, err = c.REST().GetSQLWidgetDataWithResponse(ctx, "custom_formats", "typo", nil)
	requireClientResponse(t, "format of an absent column", err, data.StatusCode(), 400, data.Body)
	if !strings.Contains(data.JSON400.Error.Message, `formats: the query returned no column "spend"`) {
		t.Fatal(string(data.Body))
	}
	for _, tc := range []struct {
		column string
		format httpclient.FigureFormat
		status int
		want   string
	}{
		{"1", httpclient.FormatPct, 200, `[["1"]]`},
		{"1.5", httpclient.FormatNumber, 200, `[["1.50000000"]]`},
		{"DATE '2026-05-01'", httpclient.FormatDate, 200, "2026-05-01"},
		{"DATE '2026-05-01'", httpclient.FormatMonthName, 200, "2026-05-01"},
		{"DATE '2026-05-01'", httpclient.FormatUSD, 400, "formats: column \\\"figure\\\": date takes the format date, month or month_name"},
		{"1", httpclient.FormatMonth, 400, "integer takes the format usd"},
		{"'Food'", httpclient.FormatNumber, 400, "text takes no format"},
	} {
		formats := httpclient.SQLWidgetFormats{"figure": tc.format}
		r, err := c.REST().PreviewSQLWidgetWithResponse(ctx, httpclient.SQLWidgetPreview{Query: "SELECT " + tc.column + " AS figure", Display: "table", Formats: &formats})
		requireClientResponse(t, tc.column, err, r.StatusCode(), tc.status, r.Body)
		if !strings.Contains(string(r.Body), tc.want) {
			t.Fatalf("%s as %s: %s", tc.column, tc.format, r.Body)
		}
	}
}

func TestSQLBars(t *testing.T) {
	c := apptest.New(t)
	ctx := context.Background()
	const spending = "SELECT 'Food' AS name, 10.10 AS spent, 20.20 AS planned, NULL::BIGINT AS gifts UNION ALL SELECT 'Rent', 0, 0, 0 UNION ALL SELECT 'Fun', 1, 1, 1 UNION ALL SELECT NULL, NULL, NULL, NULL"
	preview := func(query string, chart httpclient.SQLWidgetChart) *httpclient.PreviewSQLWidgetResponse {
		t.Helper()
		r, err := c.REST().PreviewSQLWidgetWithResponse(ctx, httpclient.SQLWidgetPreview{Query: query, Display: httpclient.SQLDisplayBar, Chart: &chart})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	yes, sideways, tilted := true, httpclient.BarSideways, httpclient.SQLWidgetChartOrientation("tilted")
	for _, tc := range []struct {
		name  string
		chart httpclient.SQLWidgetChart
		want  string
	}{
		{"grouped", httpclient.SQLWidgetChart{Light: &[]string{"planned"}}, ``},
		{"stacked", httpclient.SQLWidgetChart{Stack: &yes, Orientation: &sideways}, `"chart":{"totals":["30.30000000","0.00000000","3.00000000",null]}`},
		{"shares", httpclient.SQLWidgetChart{Stack: &yes, Shares: &yes}, `"shares":[["33.33333333","66.66666667",null],[null,null,null],["33.33333333","33.33333333","33.33333333"],[null,null,null]]`},
	} {
		r := preview(spending, tc.chart)
		requireClientResponse(t, tc.name, nil, r.StatusCode(), 200, r.Body)
		if !strings.Contains(string(r.Body), tc.want) || tc.want == "" && r.JSON200.Chart != nil {
			t.Fatalf("%s: %s", tc.name, r.Body)
		}
	}
	for _, tc := range []struct {
		query string
		chart httpclient.SQLWidgetChart
		want  string
	}{
		{"SELECT 'Food' AS name", httpclient.SQLWidgetChart{}, "display: bar needs a text or integer axis first and at least one numeric series"},
		{"SELECT DATE '2026-01-01' AS month, 1 AS spent", httpclient.SQLWidgetChart{}, "display: bar needs a text or integer axis"},
		{"SELECT 'Food' AS name, 1 AS spent, 'x' AS note", httpclient.SQLWidgetChart{}, "display: bar column 3 must be integer or decimal"},
		{spending, httpclient.SQLWidgetChart{Light: &[]string{"plan"}}, "display: light names no series"},
		{spending, httpclient.SQLWidgetChart{Light: &[]string{"spent"}}, "display: light names the first series"},
		{"SELECT 'Food' AS name, -1 AS spent, 2 AS planned", httpclient.SQLWidgetChart{Stack: &yes, Shares: &yes}, "display: shares take no negative value"},
		{spending, httpclient.SQLWidgetChart{Shares: &yes}, "chart.shares: needs stack"},
		{spending, httpclient.SQLWidgetChart{Orientation: &tilted}, "chart.orientation: value is not one of the allowed values"},
	} {
		r := preview(tc.query, tc.chart)
		requireClientResponse(t, tc.want, nil, r.StatusCode(), 400, r.Body)
		if !strings.Contains(r.JSON400.Error.Message, tc.want) {
			t.Fatalf("%s: %s", tc.want, r.Body)
		}
	}
	const definition = `{"id":"custom_bars","title":"Bars","widgets":[{"id":"bars","kind":"sql","config":{"query":"SELECT 2026 AS year, 5 AS spent, 6 AS restated","display":"bar","chart":{"stack":true,"light":["restated"]}}}]}`
	putPage(t, c, "custom_bars", definition)
	requireDefinition(t, "bars", getPage(t, c, "custom_bars", nil).Definition, definition)
	data, err := c.REST().GetSQLWidgetDataWithResponse(ctx, "custom_bars", "bars", nil)
	requireClientResponse(t, "stored bars", err, data.StatusCode(), 200, data.Body)
	if totals := data.JSON200.Chart.Totals; totals == nil || *(*totals)[0] != "11.00000000" {
		t.Fatal(string(data.Body))
	}
	requireRejections(t, c, "custom_bars", []rejection{
		{name: "chart of a table", body: strings.Replace(definition, `"bar"`, `"table"`, 1), fragment: "widgets[0].config.chart: is not supported by the display table"},
		{name: "unknown setting", body: strings.Replace(definition, `"stack":true`, `"height":3`, 1), fragment: "widgets[0].config.chart.height: is not a supported property"},
		{name: "repeated series", body: strings.Replace(definition, `["restated"]`, `["restated","restated"]`, 1), fragment: "widgets[0].config.chart.light[1]: repeats a series"},
		{name: "unknown orientation", body: strings.Replace(definition, `"stack":true`, `"orientation":"tilted"`, 1), fragment: "widgets[0].config.chart.orientation: must be upright or sideways"},
		{name: "shares alone", body: strings.Replace(definition, `"stack":true`, `"shares":true`, 1), fragment: "widgets[0].config.chart.shares: needs stack"},
	})
}

func TestSQLCombo(t *testing.T) {
	c := apptest.New(t)
	const months = "SELECT 'Jan' AS month, 10 AS spent, 12 AS forecast, 11 AS target, 9 AS restated"
	yes := true
	for _, tc := range []struct {
		query string
		chart httpclient.SQLWidgetChart
		want  string
	}{
		{months, httpclient.SQLWidgetChart{Lines: &[]string{"target", "forecast"}, Light: &[]string{"restated"}}, ""},
		{months, httpclient.SQLWidgetChart{}, "chart.lines: combo needs one to 2 series to draw as lines"},
		{months, httpclient.SQLWidgetChart{Lines: &[]string{"spent", "forecast", "target"}}, "chart.lines: combo needs one to 2 series"},
		{months, httpclient.SQLWidgetChart{Lines: &[]string{"target"}, Light: &[]string{"target"}}, "chart.light[0]: repeats a series"},
		{months, httpclient.SQLWidgetChart{Lines: &[]string{"target"}, Stack: &yes}, "chart.stack: is not supported by the display combo"},
		{months, httpclient.SQLWidgetChart{Lines: &[]string{"plan"}}, "display: lines names no series"},
		{months, httpclient.SQLWidgetChart{Lines: &[]string{"spent"}, Light: &[]string{"forecast"}}, "display: light names the first series"},
		{"SELECT 'Jan' AS month, 12 AS forecast", httpclient.SQLWidgetChart{Lines: &[]string{"forecast"}}, "display: combo needs a series left to draw as bars"},
	} {
		r, err := c.REST().PreviewSQLWidgetWithResponse(t.Context(), httpclient.SQLWidgetPreview{Query: tc.query, Display: httpclient.SQLDisplayCombo, Chart: &tc.chart})
		status := 200
		if tc.want != "" {
			status = 400
		}
		requireClientResponse(t, tc.want, err, r.StatusCode(), status, r.Body)
		if tc.want != "" && !strings.Contains(r.JSON400.Error.Message, tc.want) {
			t.Fatalf("%s: %s", tc.want, r.Body)
		}
	}
}

func TestSQLScatter(t *testing.T) {
	c := apptest.New(t)
	const trips = "SELECT 'Lisbon' AS trip, 9 AS nights, 6210.40 AS cost, 4 AS travellers, 'City' AS kind UNION ALL SELECT NULL, NULL, 12, NULL, NULL"
	for _, tc := range []struct {
		chart httpclient.SQLWidgetChart
		want  string
	}{
		{httpclient.SQLWidgetChart{X: new("nights"), Y: new("cost"), Size: new("travellers"), Series: new("kind"), Name: new("trip")}, ""},
		{httpclient.SQLWidgetChart{X: new("nights"), Y: new("cost")}, ""},
		{httpclient.SQLWidgetChart{X: new("nights")}, "chart: scatter needs the columns for x and y"},
		{httpclient.SQLWidgetChart{X: new("nights"), Y: new("cost"), Light: &[]string{"cost"}}, "chart.light: is not supported by the display scatter"},
		{httpclient.SQLWidgetChart{X: new("nights"), Y: new("price")}, `display: y names no column "price"`},
		{httpclient.SQLWidgetChart{X: new("nights"), Y: new("cost"), Name: new("place")}, `display: name names no column "place"`},
		{httpclient.SQLWidgetChart{X: new("nights"), Y: new("cost"), Size: new("kind")}, `display: size must be integer or decimal, and "kind" is text`},
	} {
		r, err := c.REST().PreviewSQLWidgetWithResponse(t.Context(), httpclient.SQLWidgetPreview{Query: trips, Display: httpclient.SQLDisplayScatter, Chart: &tc.chart})
		status := 200
		if tc.want != "" {
			status = 400
		}
		requireClientResponse(t, tc.want, err, r.StatusCode(), status, r.Body)
		if tc.want != "" && !strings.Contains(r.JSON400.Error.Message, tc.want) {
			t.Fatalf("%s: %s", tc.want, r.Body)
		}
	}
}

func TestSQLDonut(t *testing.T) {
	c := apptest.New(t)
	const five = "SELECT 'Rent' AS name, 30 AS spent UNION ALL SELECT 'Food', 25 UNION ALL SELECT 'Other', 20 UNION ALL SELECT 'Fun', 15 UNION ALL SELECT 'Gifts', NULL"
	for _, tc := range []struct{ name, query, want string }{
		{"five rows", five, `"chart":{"shares":[["33.33333333"],["27.77777778"],["22.22222222"],["16.66666667"],[null]],"total":"90.00000000"}`},
		{"five rows as returned", five, `"rows":[["Rent","30"],["Food","25"],["Other","20"],["Fun","15"],["Gifts",null]]`},
		{"rest folded", five + " UNION ALL SELECT 'Pets', 5 UNION ALL SELECT 'Trips', 5 UNION ALL SELECT 'Books', 100", `"rows":[["Rent","30"],["Food","25"],["Fun","15"],["Pets","5"],["Books","100"],["Other","25"]]`},
		{"rest folded exactly", "SELECT 'Slice ' || i AS name, CAST(0.1 * i AS DECIMAL(18,8)) AS spent FROM range(1, 9) t(i)", `["Slice 8","0.80000000"],["Other","0.60000000"]]`},
		{"nothing spent", "SELECT 'Food' AS name, 0 AS spent", `"chart":{"shares":[[null]],"total":"0.00000000"}`},
		{"negative", five + " UNION ALL SELECT 'Refund', -1", `display: donut takes no negative amount; \"spent\" has one`},
		{"two amounts", "SELECT 'Food' AS name, 1 AS spent, 2 AS planned", "display: donut needs a text name and then one numeric amount"},
	} {
		r, err := c.REST().PreviewSQLWidgetWithResponse(t.Context(), httpclient.SQLWidgetPreview{Query: tc.query, Display: httpclient.SQLDisplayDonut})
		status := 200
		if strings.HasPrefix(tc.want, "display:") {
			status = 400
		}
		requireClientResponse(t, tc.name, err, r.StatusCode(), status, r.Body)
		if !strings.Contains(string(r.Body), tc.want) {
			t.Fatalf("%s: %s", tc.name, r.Body)
		}
	}
}

func TestSQLAuthentication(t *testing.T) {
	fixture := apptest.NewAuthenticationFixture(t)
	c := newSharedClient(t, apptest.WithAuthenticationFile(fixture.Path))
	ctx := context.Background()
	r, err := c.REST().PreviewSQLWidgetWithResponse(ctx, httpclient.SQLWidgetPreview{Query: "SELECT 1", Display: "table"})
	assertAuthenticationError(t, err, r.StatusCode(), r.Body, http.StatusUnauthorized, "unauthenticated")
	data, err := c.REST().GetSQLWidgetDataWithResponse(ctx, "overview", "food", nil)
	assertAuthenticationError(t, err, data.StatusCode(), data.Body, http.StatusUnauthorized, "unauthenticated")
}

func TestConcurrentSQLDeadline(t *testing.T) {
	clock := apptest.NewFakeClock(time.Date(2026, 5, 31, 12, 0, 0, 0, time.UTC))
	c := apptest.New(t, apptest.WithClock(clock))
	ctx := context.Background()
	const slow = "SELECT sum(i % 2) FROM range(10000000000) t(i)"
	previewDone := make(chan error, 1)
	go func() {
		r, err := c.REST().PreviewSQLWidgetWithResponse(ctx, httpclient.SQLWidgetPreview{Query: slow, Display: "table"})
		if err == nil && (r.StatusCode() != 400 || !strings.Contains(string(r.Body), "two seconds")) {
			err = fmt.Errorf("deadline response %s", r.Body)
		}
		previewDone <- err
	}()
	clock.WaitForDeadline(t, clock.Now().Add(2*time.Second))
	page := fmt.Sprintf(`{"id":"overview","title":"Overview","widgets":[{"id":"slow","kind":"sql","config":{"query":%q,"display":"table"}},{"id":"ok","kind":"sql","config":{"query":"select 1","display":"table"}}]}`, slow)
	putPage(t, c, "overview", page)
	waits := clock.DeadlineWaitCalls()
	savedDone := make(chan error, 1)
	started := make(chan struct{})
	go func() {
		r, err := c.REST().GetSQLWidgetDataWithResponse(ctx, "overview", "slow", nil, func(context.Context, *http.Request) error { close(started); return nil })
		if err == nil && (r.StatusCode() != 400 || !strings.Contains(string(r.Body), "two seconds")) {
			err = fmt.Errorf("saved report deadline response %s", r.Body)
		}
		savedDone <- err
	}()
	apptest.AwaitSignal(t, started, "saved report dispatch")
	// Page saves bypass both reads. Only the preview should have a deadline yet.
	putPage(t, c, "overview", page)
	if clock.DeadlineWaitCalls() != waits {
		t.Fatal("queued report started its deadline before admission")
	}
	clock.Advance(2 * time.Second)
	if err := apptest.AwaitValue(t, previewDone, "preview timeout"); err != nil {
		t.Fatal(err)
	}
	// The saved report gets a fresh execution window after the preview releases the slot.
	clock.WaitForDeadline(t, clock.Now().Add(2*time.Second))
	clock.Advance(2 * time.Second)
	if err := apptest.AwaitValue(t, savedDone, "saved report timeout"); err != nil {
		t.Fatal(err)
	}
	data, err := c.REST().GetSQLWidgetDataWithResponse(ctx, "overview", "ok", nil)
	requireClientResponse(t, "after timeout", err, data.StatusCode(), 200, data.Body)
}
