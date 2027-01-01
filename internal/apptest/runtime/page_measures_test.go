package runtime_test

import (
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

// readMeasure stores a big number with the measure config describes and renders what its read answers: the sum, or the
// matches of a count, then how much matched and how many records are unconverted, and with a comparison the baseline the
// same way and the change in percent.
func readMeasure(t *testing.T, client *apptest.Client, variables, config string) string {
	t.Helper()
	putPage(t, client, "custom_figures", figuresPage(variables, `{"id":"big","kind":"stat","config":{"label":"Sum",`+config+`}}`))
	response, err := client.REST().GetWidgetFiguresWithResponse(t.Context(), "custom_figures", "big", nil)
	requireClientResponse(t, "read measure", err, response.StatusCode(), http.StatusOK, response.Body)
	measure := response.JSON200.Measure
	if measure.State != httpclient.MeasureHasValue {
		return string(measure.State)
	}
	read := fmt.Sprintf("%s of %d %s, %d unconverted", amountText(measure.Value), *measure.Matched, measure.Counts, *measure.Unconverted)
	if baseline := measure.Baseline; baseline != nil {
		read += fmt.Sprintf("; %s to %s: %s of %d, %d unconverted, %s%%", baseline.From, baseline.To, amountText(baseline.Value), baseline.Matched, baseline.Unconverted, amountText(measure.ChangePercent))
	}
	return read
}

func pickedBy(over, expression string) string {
	return fmt.Sprintf(`{"id":"picks","kind":"filter","label":"Picks","over":%q,"expression":%s}`, over, jsonText(expression))
}

func measureOf(measure, from, to string) string {
	return fmt.Sprintf(`"measure":%q,"filter":"picks","from":%q,"to":%q`, measure, from, to)
}

func TestMeasuresSumLikeFlowReports(t *testing.T) {
	client, _ := newContributionLedger(t)
	for measure, params := range map[string]httpclient.GetHouseholdFlowReportParams{
		"net_spend":  {EconomicIntent: ptrTo(httpclient.CategoryEconomicIntentExpense)},
		"net_income": {EconomicIntent: ptrTo(httpclient.CategoryEconomicIntentIncome)},
		"net_flow":   {},
	} {
		params.PeriodCount = ptrTo(3)
		report := getHouseholdFlowReportWithParams(t, client, &params)
		for index, month := range []struct {
			last    string
			matched int
		}{{"2026-06-30", 4}, {"2026-07-31", 3}, {"2026-08-31", 2}} {
			total, unconverted := new(big.Rat), int64(0)
			for _, group := range report.Periods[index].BarGroupTotals {
				amount, _ := new(big.Rat).SetString(*group.AmountUsd)
				total.Add(total, amount)
				unconverted += group.UnconvertedCount
			}
			want := fmt.Sprintf("%s of %d transactions, %d unconverted", total.FloatString(8), month.matched, unconverted)
			if got := readMeasure(t, client, pickedBy("transactions", "initiated>=2000-01-01"), measureOf(measure, month.last[:8]+"01", month.last)); got != want {
				t.Errorf("%s to %s = %q, want the flow report's %q", measure, month.last, got, want)
			}
		}
	}
	for _, tc := range []struct{ measure, from, to, want string }{
		{"amount", "2026-07-05", "2026-07-06", "190.00000000 of 2 records, 0 unconverted"},
		{"amount", "2026-07-01", "2026-07-31", "190.00000000 of 3 records, 1 unconverted"},
		{"net_flow", "2026-07-07", "2026-07-07", "null of 1 records, 1 unconverted"},
		{"count", "2026-07-07", "2026-07-07", "null of 1 records, 0 unconverted"},
		{"amount", "2026-05-01", "2026-05-31", "0.00000000 of 0 records, 0 unconverted"},
	} {
		if got := readMeasure(t, client, pickedBy("records", "not role:balance"), measureOf(tc.measure, tc.from, tc.to)); got != tc.want {
			t.Errorf("%s from %s to %s = %q, want %q", tc.measure, tc.from, tc.to, got, tc.want)
		}
	}
}

func TestMeasuresFollowWhatTheFilterPicks(t *testing.T) {
	l := newFilterLedger(t)
	createOverviewTransaction(t, l.client, "2026-06-12", balanceRecord(l.f.checking.AccountId, "USD", "30"),
		record(l.f.restaurant.AccountId, l.f.expense.CategoryId, "USD", "20"), record(l.f.employer.AccountId, l.f.salary.CategoryId, "USD", "-50"))
	for _, tc := range []struct{ measure, over, expression, want string }{
		{"net_spend", "transactions", "transaction:#{dinner}", "54.00000000 of 1 transactions, 0 unconverted"},
		{"net_spend", "transactions", `category:"Food:Restaurants"`, "74.00000000 of 2 transactions, 0 unconverted"},
		{"net_flow", "transactions", `category:"Food:Restaurants"`, "-24.00000000 of 2 transactions, 0 unconverted"},
		{"net_income", "records", `category:"Food:Restaurants"`, "0.00000000 of 2 records, 0 unconverted"},
		{"net_spend", "records", `category:"Food:Groceries"`, "80.00000000 of 1 records, 0 unconverted"},
		{"net_spend", "transactions", `category:"Food:Groceries"`, "120.00000000 of 1 transactions, 0 unconverted"},
		{"net_spend", "records", `tag:"Trips:Coast"`, "0.00000000 of 1 records, 0 unconverted"},
		{"net_spend", "transactions", `tag:"Trips:Coast"`, "54.00000000 of 1 transactions, 0 unconverted"},
		{"amount", "records", `tag:"Trips:Coast"`, "-72.00000000 of 1 records, 0 unconverted"},
		{"count", "transactions", `category:"Food:*"`, "null of 3 transactions, 0 unconverted"},
		{"count", "records", "transaction:#{shop}", "null of 3 records, 0 unconverted"},
		{"count", "transactions", "lifecycle:expected or lifecycle:cancelled", "null of 0 transactions, 0 unconverted"},
	} {
		if got := readMeasure(t, l.client, pickedBy(tc.over, l.expand(tc.expression)), measureOf(tc.measure, "2026-06-01", "2026-06-30")); got != tc.want {
			t.Errorf("%s of %s with %s = %q, want %q", tc.measure, tc.over, tc.expression, got, tc.want)
		}
	}
}

func TestMeasuresCompareWithAYearEarlier(t *testing.T) {
	client := newSharedClient(t)
	f := newSemanticFixture(t, client)
	for date, amount := range map[string]string{"2022-02-28": "0.00000001", "2023-02-28": "5", "2024-02-29": "7", "2025-06-30": "40", "2026-06-01": "20", "2026-06-30": "30"} {
		createOverviewTransaction(t, client, date, balanceRecord(f.checking.AccountId, "USD", negate(amount)), record(f.supermarket.AccountId, f.groceries.CategoryId, "USD", amount))
	}
	createOverviewTransaction(t, client, "2025-06-20", balanceRecord(f.cashEUR.AccountId, "EUR", "-25"), record(f.supermarket.AccountId, f.groceries.CategoryId, "EUR", "25"))
	variables := pickedBy("transactions", "category:$(food)") + `,{"id":"food","kind":"value","label":"Food","type":"text","value":"Food:Groceries"},
		{"id":"start","kind":"value","label":"Start","type":"date","value":"2026-06-01"},` +
		queryVariable("dates", `"columns":{"cut":"date","gone":"date"}`, "SELECT DATE '2026-06-30' AS cut, CAST(NULL AS DATE) AS gone") + "," +
		queryVariable("broken", `"columns":{"day":"date"}`, "SELECT CAST(account AS DATE) AS day FROM records LIMIT 1") +
		`,{"id":"later","kind":"filter","label":"Later","expression":"initiated>$(broken.day)"}`
	const compare = `,"compare":"previous_year"`
	for _, tc := range []struct{ name, config, want string }{
		{"named window", measureOf("net_spend", "$(start)", "$(dates.cut)") + compare, "50.00000000 of 2 transactions, 0 unconverted; 2025-06-01 to 2025-06-30: 40.00000000 of 2, 1 unconverted, 25.00000000%"},
		{"count", measureOf("count", "$(start)", "$(dates.cut)") + compare, "null of 2 transactions, 0 unconverted; 2025-06-01 to 2025-06-30: null of 2, 0 unconverted, 0.00000000%"},
		{"leap day", measureOf("net_spend", "2024-02-29", "2024-02-29") + compare, "7.00000000 of 1 transactions, 0 unconverted; 2023-02-28 to 2023-02-28: 5.00000000 of 1, 0 unconverted, 40.00000000%"},
		{"zero baseline", measureOf("net_spend", "2025-06-01", "2025-06-30") + compare, "40.00000000 of 2 transactions, 1 unconverted; 2024-06-01 to 2024-06-30: 0.00000000 of 0, 0 unconverted, null%"},
		{"change out of range", measureOf("net_spend", "2023-02-28", "2023-02-28") + compare, "5.00000000 of 1 transactions, 0 unconverted; 2022-02-28 to 2022-02-28: 0.00000001 of 1, 0 unconverted, null%"},
		{"beside a value", measureOf("net_spend", "$(start)", "$(dates.cut)") + `,"value":"1"`, "50.00000000 of 2 transactions, 0 unconverted"},
		{"missing date", measureOf("net_spend", "$(start)", "$(dates.gone)"), "missing"},
		{"failed date", measureOf("net_spend", "$(broken.day)", "$(today)"), "failed"},
		{"failed filter", strings.Replace(measureOf("count", "$(start)", "$(today)"), "picks", "later", 1), "failed"},
	} {
		if got := readMeasure(t, client, variables, tc.config); got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, got, tc.want)
		}
	}
	requireFigures(t, readFigures(t, client, "big"), "Q: variables[4].sql: could not execute SELECT; check identifiers, arithmetic and casts")
}

func TestMeasuresAreRejectedByField(t *testing.T) {
	client := newSharedClient(t)
	variables := pickedBy("transactions", "class:spend") + `,{"id":"word","kind":"value","label":"Word","type":"text","value":"x"}`
	var rejections []rejection
	for _, tc := range []struct{ config, want string }{
		{measureOf("spend", "2026-01-01", "$(today)"), "measure: must be net_spend, net_income, net_flow, count or amount"},
		{measureOf("amount", "2026-01-01", "$(today)"), "measure: amount takes a filter over records"},
		{strings.Replace(measureOf("count", "2026-01-01", "$(today)"), "picks", "word", 1), "filter: must be the ID of a filter variable of the page"},
		{measureOf("count", "today", "$(today)"), "from: must be a YYYY-MM-DD date or $(name) for one"},
		{measureOf("count", "2026-01-01", "$(gone)"), "to: names $(gone), which is not a variable of the page"},
		{measureOf("count", "2026-01-01", "$(word)"), "to: names $(word), which holds no date"},
		{`"measure":"count","filter":"picks","from":"2026-01-01"`, "to: is required"},
		{measureOf("count", "2026-01-01", "$(today)") + `,"compare":"last_month"`, "compare: must be previous_year"},
	} {
		rejections = append(rejections, rejection{name: tc.config, body: figuresPage(variables, `{"id":"big","kind":"stat","config":{"label":"Sum",`+tc.config+`}}`), fragment: "widgets[0].config." + tc.want})
	}
	requireRejections(t, client, "custom_figures", rejections)
}
