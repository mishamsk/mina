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
	for _, unsafe := range []string{"SELECT 1e400", "SELECT 1; -- note", "SELECT 1;;", "DELETE FROM category", "SELECT 1; SELECT 2", "select * from main.account", "with bad as (select * from page) select 1", "select * from read_csv('file')", "select nextval('x')", "select * from x", "select ?", "select * from range(current_setting('threads'))"} {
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
		{"SELECT 1; /* done */", "table", 400, "final semicolon"},
		{`SELECT economic_intent, created_at FROM category WHERE false`, "table", 200, `"instant"`},
		{`SELECT trim(' hi '),extract(month FROM current_date), TIMESTAMPTZ '2026-05-01 00:00:00+00'`, "table", 200, "2026-05-01T00:00:00Z"},
		{`WITH "résumé totals" AS (SELECT 1 AS total) SELECT total FROM "résumé totals"`, "table", 200, `[["1"]]`},
		{"SELECT acct.fqn FROM account AS a", "table", 400, "acct"},
		{"SELECT max(amount, 3) FROM journal_record WHERE false GROUP BY amount", "table", 400, "unsupported type"},
		{"SELECT count(*) FROM account JOIN journal_record USING (acount_id)", "table", 400, "acount_id"},
		{"SELECT CAST(date_trunc('quarter', DATE '2026-05-31') - INTERVAL 1 QUARTER AS DATE)", "table", 200, "2026-01-01"},
		{"SELECT fqn FROM category WHERE fqn ILIKE 'travel!_%' ESCAPE '!'", "table", 200, "fqn"},
		{"SELECT * FROM", "table", 400, "position"},
		{"SELECT 1 WHERE 1e999 > 0", "table", 400, "query"},
		{"SELECT 1.0 / 2", "table", 400, "DECIMAL"},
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
