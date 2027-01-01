package runtime_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func periodVariable(fields string) string {
	return fmt.Sprintf(`{"id":"review","kind":"period","label":"Review window"%s}`, fields)
}

func TestPagePeriodIsReadByName(t *testing.T) {
	client := newSharedClient(t, apptest.WithClock(apptest.NewFakeClock(time.Date(2026, time.August, 15, 12, 0, 0, 0, time.UTC))))
	f := newSemanticFixture(t, client)
	// Every sum of these amounts tells which days are in it.
	for date, amount := range map[string]string{"2026-04-01": "1", "2026-04-30": "2", "2026-05-01": "4", "2026-06-30": "8", "2026-07-01": "16"} {
		createOverviewTransaction(t, client, date, balanceRecord(f.checking.AccountId, "USD", negate(amount)), record(f.supermarket.AccountId, f.groceries.CategoryId, "USD", amount))
	}
	variables := strings.Join([]string{
		`{"id":"inside","kind":"filter","label":"Inside","over":"records","expression":"category:\"Food:Groceries\" and initiated>=$(review.first_day) and initiated<=$(review.last_day)"}`,
		`{"id":"food","kind":"filter","label":"Food","expression":"category:\"Food:Groceries\""}`,
		periodVariable(`,"grain":"month","period_count":2,"anchor_date":"2026-06-10"`),
	}, ",")
	putPage(t, client, "custom_figures", figuresPage(variables,
		`{"id":"sums","kind":"sql","config":{"display":"table","query":"SELECT p.first_day, p.last_day, p.grain, sum(r.net_spend), (SELECT count(*) FROM inside) FROM records r, review p WHERE r.date BETWEEN p.first_day AND p.last_day GROUP BY ALL"}}`,
		`{"id":"big","kind":"stat","config":{"label":"Food, {{review.first_day | month}} to {{review.last_day}} by {{review.grain}}","measure":"net_spend","filter":"food","from":"$(review.first_day)","to":"$(review.last_day)"}}`,
	))
	for _, tc := range []struct {
		inputs                    []string
		rows, sum, figures, dates string
		listed                    int64
	}{
		{nil, "2026-05-01 2026-06-30 month 12.00000000 2", "12.00000000", "review.first_day | month=2026-05-01\nreview.last_day=2026-06-30\nreview.grain=month", "2026-05-01 2026-06-30", 2},
		{[]string{"review=month:3:2026-06-01"}, "2026-04-01 2026-06-30 month 15.00000000 4", "15.00000000", "review.first_day | month=2026-04-01\nreview.last_day=2026-06-30\nreview.grain=month", "2026-04-01 2026-06-30", 4},
	} {
		sql, figures := &httpclient.GetSQLWidgetDataParams{}, &httpclient.GetWidgetFiguresParams{}
		if tc.inputs != nil {
			sql.Input, figures.Input = &tc.inputs, &tc.inputs
		}
		rows, err := client.REST().GetSQLWidgetDataWithResponse(t.Context(), "custom_figures", "sums", sql)
		requireClientResponse(t, "read SQL", err, rows.StatusCode(), http.StatusOK, rows.Body)
		if got := sqlRows(rows.JSON200.Rows); got != tc.rows {
			t.Errorf("%v: SQL = %q, want %q", tc.inputs, got, tc.rows)
		}
		big, err := client.REST().GetWidgetFiguresWithResponse(t.Context(), "custom_figures", "big", figures)
		requireClientResponse(t, "read measure", err, big.StatusCode(), http.StatusOK, big.Body)
		measure := big.JSON200.Measure
		if got, dates := amountText(measure.Value), fmt.Sprintf("%s %s", measure.From, measure.To); got != tc.sum || dates != tc.dates {
			t.Errorf("%v: measure = %s over %s, want %s over %s", tc.inputs, got, dates, tc.sum, tc.dates)
		}
		requireFigures(t, figureLines(big.JSON200), tc.figures)
		listed := listThroughPage(t, client, "custom_figures", "initiated>=$(review.first_day) and initiated<=$(review.last_day)", tc.inputs...)
		requireClientResponse(t, "list", nil, listed.StatusCode(), http.StatusOK, listed.Body)
		if listed.JSON200.TotalCount != tc.listed {
			t.Errorf("%v: list = %d transactions, want %d", tc.inputs, listed.JSON200.TotalCount, tc.listed)
		}
	}
}

func TestPagePeriodWithoutAnEndFollowsToday(t *testing.T) {
	clock := apptest.NewFakeClock(time.Date(2026, time.May, 31, 12, 0, 0, 0, time.UTC))
	client := newSharedClient(t, apptest.WithClock(clock))
	variables := "[" + periodVariable("") + `,{"id":"years","kind":"period","label":"Years","grain":"year"}]`
	require := func(want string, inputs ...string) {
		t.Helper()
		response := previewVariables(t, client, variables, "SELECT r.first_day, r.last_day, y.first_day, y.last_day FROM review r, years y", inputs...)
		requireClientResponse(t, "preview", nil, response.StatusCode(), http.StatusOK, response.Body)
		if got := sqlRows(response.JSON200.Rows); got != want {
			t.Errorf("%v at %s = %q, want %q", inputs, clock.Now(), got, want)
		}
	}
	require("2025-06-01 2026-05-31 2021-01-01 2026-12-31")
	clock.Advance(24 * time.Hour)
	require("2025-07-01 2026-06-30 2021-01-01 2026-12-31")
	require("2023-01-01 2025-12-31 2026-04-01 2026-06-30", "review=year:3:2025-12-31", "years=month:3")
}

func TestPagePeriodsAreRejectedByField(t *testing.T) {
	client := newSharedClient(t, apptest.WithClock(apptest.NewFakeClock(time.Date(2026, time.May, 31, 12, 0, 0, 0, time.UTC))))
	for _, tc := range []struct{ fields, want string }{
		{`,"grain":"day"`, "grain: grain must be month or year"},
		{`,"period_count":25`, "period_count: month period_count must be between 2 and 24"},
		{`,"grain":"year","period_count":2`, "period_count: year period_count must be at least 3"},
		{`,"anchor_date":"2026-02-30"`, "anchor_date: must be a date in YYYY-MM-DD form"},
		{`,"anchor_date":"2026-06-01"`, "anchor_date: anchor_date cannot be in the future"},
		{`,"value":"2026-05-01"`, "value: is not a supported property"},
	} {
		variables := "[" + periodVariable(tc.fields) + "]"
		preview := previewVariables(t, client, variables, "SELECT 1")
		requireRequestError(t, "preview "+tc.fields, preview.StatusCode(), preview.Body, http.StatusBadRequest, "invalid_request", `"message":"variables[0].`+tc.want)
		saved, err := client.REST().PutPageWithBodyWithResponse(t.Context(), "custom_report", "application/json", strings.NewReader(reportPage(variables, "SELECT 1")))
		requireNoTransportError(t, "put "+tc.fields, err)
		requireRequestError(t, "save "+tc.fields, saved.StatusCode(), saved.Body, http.StatusBadRequest, "invalid_request", `"message":"variables[0].`+tc.want)
	}
	requireRejections(t, client, "custom_figures", []rejection{
		{"bare name", figuresPage(periodVariable("")+","+pickedBy("records", "initiated>=$(review)"), liveWidget("text")), "variables[1].expression: filter names $(review), which holds figures, so write one as $(review.first_day)"},
		{"input control", figuresPage(periodVariable(""), `{"id":"set","kind":"input","config":{"variable":"review"}}`), `widgets[0].config.variable: "review" is not a value variable`},
	})
	input := previewVariables(t, client, "["+periodVariable("")+"]", "SELECT 1", "review=2026-05-01")
	requireRequestError(t, "input", input.StatusCode(), input.Body, http.StatusBadRequest, "invalid_request", `"message":"input: \"review\" must be written \u003cgrain\u003e:\u003cperiod_count\u003e`)
}
