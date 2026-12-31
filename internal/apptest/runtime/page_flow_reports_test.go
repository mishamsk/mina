package runtime_test

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/httpclient"
)

func flowPage(variables, widget string) string {
	return fmt.Sprintf(`{"id":"custom_flow","title":"Flow","variables":[%s],"widgets":[%s]}`, variables, widget)
}

const flowWidget = `{"id":"flow","kind":"flow_report","config":{"filter":"picks"}}`

// narrowedBy asks the report of params over what the picks filter of the stored page picks.
func narrowedBy(params httpclient.GetHouseholdFlowReportParams) *httpclient.GetHouseholdFlowReportParams {
	params.PageId, params.Filter = ptrTo("custom_flow"), ptrTo("picks")
	return &params
}

func TestFlowReportOverAFilterEqualsTheReportOverWhatItPicks(t *testing.T) {
	l := newFilterLedger(t)
	kept, lake := l.client.Scenario().Tag("Kept").TagId, l.client.Scenario().Tag("Trips:Lake").TagId
	var dropped []int64
	for index, month := range []string{"2025-07", "2026-04", "2026-05", "2026-06", "2026-07", "2026-08"} {
		for _, side := range []struct {
			amount int
			tags   []int64
		}{{100 + index, []int64{kept, lake}}, {900 + index, []int64{lake}}} {
			balance := func(account httpclient.Account, currency string, amount int) httpclient.CreateJournalRecordRequest {
				return withOverviewTags(balanceRecord(account.AccountId, currency, fmt.Sprint(amount)), side.tags...)
			}
			for day, records := range [][]httpclient.CreateJournalRecordRequest{
				{balance(l.f.checking, "USD", -side.amount), record(l.f.supermarket.AccountId, l.f.groceries.CategoryId, "USD", fmt.Sprint(side.amount))},
				{balance(l.f.checking, "USD", 5*side.amount), record(l.f.employer.AccountId, l.f.salary.CategoryId, "USD", fmt.Sprint(-5*side.amount))},
				{balance(l.f.cashEUR, "EUR", -side.amount), record(l.f.merchantA.AccountId, l.f.travel.CategoryId, "EUR", fmt.Sprint(side.amount))},
				{balance(l.f.checking, "USD", 7), semanticRecordWithoutSettlement(l.f.correction.AccountId, "-7", "USD", nil)},
				{balance(l.f.checking, "USD", -330), semanticRecordWithoutSettlement(l.f.exchange.AccountId, "330", "USD", nil),
					semanticRecordWithoutSettlement(l.f.exchange.AccountId, "-300", "EUR", nil), balance(l.f.cashEUR, "EUR", 300)},
			} {
				created := createOverviewTransaction(t, l.client, fmt.Sprintf("%s-%02d", month, day+1), records...)
				if len(side.tags) == 1 {
					dropped = append(dropped, created.TransactionId)
				}
			}
		}
	}
	for _, name := range []string{"shop", "dinner", "pay", "market"} {
		dropped = append(dropped, l.transactions[name].TransactionId)
	}
	putPage(t, l.client, "custom_flow", flowPage(
		`{"id":"wanted","kind":"list","label":"Wanted","type":"text","values":["Kept"]},`+pickedBy("transactions", "tag:$(wanted) or lifecycle:expected or lifecycle:cancelled"), flowWidget))

	requests := map[string]httpclient.GetHouseholdFlowReportParams{
		"alone":           {},
		"beside a tag":    {IncludeTagPath: &[]string{"Trips"}, Trend: ptrTo(httpclient.HouseholdFlowTrendRollingSum)},
		"beside spending": {EconomicIntent: ptrTo(httpclient.CategoryEconomicIntentExpense), PeriodCount: ptrTo(3)},
		"beside a path":   {IncludeCategoryPath: &[]string{"Food"}, Breakdown: ptrTo(httpclient.HouseholdFlowBreakdownDimensionAccounts)},
	}
	read := func(params *httpclient.GetHouseholdFlowReportParams) (httpclient.HouseholdFlowDataset, *httpclient.FlowSelection) {
		report := getHouseholdFlowReportWithParams(t, l.client, params)
		scope := report.Configuration.Scope
		report.Configuration.Scope = nil
		return report, scope
	}
	narrowed := map[string]httpclient.HouseholdFlowDataset{}
	for name, params := range requests {
		report, scope := read(narrowedBy(params))
		if scope == nil || *scope.Filter != "picks" {
			t.Errorf("%s: scope = %+v, want the filter", name, scope)
		}
		if whole, _ := read(&params); reflect.DeepEqual(report, whole) {
			t.Errorf("%s: the filter left the report as it was", name)
		}
		narrowed[name] = report
	}
	if excluded := narrowed["alone"].ExcludedActivity; excluded.AdjustmentTransactionCount != 5 || excluded.ExchangeTransactionCount != 5 {
		t.Errorf("excluded activity = %+v, want the five picked months of the last twelve", excluded)
	}
	for _, id := range dropped {
		deleted, err := l.client.REST().DeleteTransactionWithResponse(t.Context(), id)
		requireClientResponse(t, "delete", err, deleted.StatusCode(), http.StatusNoContent, deleted.Body)
	}
	for name, params := range requests {
		if want, _ := read(&params); !reflect.DeepEqual(narrowed[name], want) {
			t.Errorf("%s:\n got %+v\nwant %+v", name, narrowed[name], want)
		}
	}
}

func TestFlowReportReadsThePageItNames(t *testing.T) {
	l := newFilterLedger(t)
	variables := strings.Join([]string{
		pickedBy("transactions", `category:$(place) and initiated>=$(start)`),
		`{"id":"place","kind":"value","label":"Place","type":"text","value":"Food"}`,
		`{"id":"start","kind":"value","label":"Start","type":"date","value":"2026-07-01"}`,
		`{"id":"split","kind":"filter","label":"Split","over":"records","expression":"category:$(place)"}`,
		queryVariable("broken", `"columns":{"day":"date"}`, "SELECT CAST(account AS DATE) AS day FROM records LIMIT 1"),
		`{"id":"later","kind":"filter","label":"Later","expression":"initiated>$(broken.day)"}`,
		`{"id":"shopping","kind":"filter","label":"Shopping","expression":"category:\"Food:Groceries\""}`,
	}, ",")
	putPage(t, l.client, "custom_flow", flowPage(variables, flowWidget))
	june := func(report httpclient.HouseholdFlowDataset) string {
		return *report.Periods[len(report.Periods)-3].BarGroupTotals[0].AmountUsd
	}
	spending := httpclient.GetHouseholdFlowReportParams{EconomicIntent: ptrTo(httpclient.CategoryEconomicIntentExpense)}
	if got := june(getHouseholdFlowReportWithParams(t, l.client, narrowedBy(spending))); got != "0.00000000" {
		t.Errorf("June from the page's own start = %s, want 0", got)
	}
	spending.Input = &[]string{"start=2026-06-05", "place=Food:Restaurants"}
	if got := june(getHouseholdFlowReportWithParams(t, l.client, narrowedBy(spending))); got != "54.00000000" {
		t.Errorf("June from June 5 = %s, want the dinner alone", got)
	}

	moved, err := l.client.REST().RestructureCategoriesWithResponse(t.Context(), httpclient.RestructureRequest{FromFqn: "Food:Groceries", ToFqn: "Food:Provisions"})
	requireClientResponse(t, "move", err, moved.StatusCode(), http.StatusOK, moved.Body)
	for _, tc := range []struct {
		params httpclient.GetHouseholdFlowReportParams
		want   string
	}{
		{httpclient.GetHouseholdFlowReportParams{Filter: ptrTo("picks")}, "filter needs page_id"},
		{httpclient.GetHouseholdFlowReportParams{PageId: ptrTo("custom_flow")}, "page_id and input need filter"},
		{httpclient.GetHouseholdFlowReportParams{PageId: ptrTo("custom_flow"), Filter: ptrTo("place")}, "filter: must be the ID of a filter variable of the page"},
		{httpclient.GetHouseholdFlowReportParams{PageId: ptrTo("custom_flow"), Filter: ptrTo("split")}, "filter must be a filter over transactions"},
		{httpclient.GetHouseholdFlowReportParams{PageId: ptrTo("custom_flow"), Filter: ptrTo("later")}, "variables[4].sql: could not execute SELECT"},
		{httpclient.GetHouseholdFlowReportParams{PageId: ptrTo("custom_flow"), Filter: ptrTo("shopping")}, "variables[6].expression: "},
	} {
		response, err := l.client.REST().GetHouseholdFlowReportWithResponse(t.Context(), &tc.params)
		requireClientResponse(t, "refuse", err, response.StatusCode(), http.StatusBadRequest, response.Body)
		if message := response.JSON400.Error.Message; !strings.HasPrefix(message, tc.want) {
			t.Errorf("refusal = %q, want %q", message, tc.want)
		}
	}
}

func TestFlowReportFiltersAreRejectedByField(t *testing.T) {
	client := newSharedClient(t)
	variables := pickedBy("transactions", "class:spend") +
		`,{"id":"split","kind":"filter","label":"Split","over":"records","expression":"class:spend"},{"id":"word","kind":"value","label":"Word","type":"text","value":"x"}`
	naming := func(id string) string { return strings.Replace(flowWidget, "picks", id, 1) }
	follows := strings.Replace(flowPage(variables, strings.Replace(flowWidget, `"config"`, `"scope":{"source":"shell"},"config"`, 1)),
		`"variables"`, `"scope":{"source":"url","entity_kind":"tag","scope_kind":"leaf"},"variables"`, 1)
	requireRejections(t, client, "custom_flow", []rejection{
		{name: "unknown", body: flowPage(variables, naming("nothing")), fragment: "widgets[0].config.filter: must be the ID of a filter variable of the page"},
		{name: "not a filter", body: flowPage(variables, naming("word")), fragment: "widgets[0].config.filter: must be the ID of a filter variable of the page"},
		{name: "over records", body: flowPage(variables, naming("split")), fragment: "widgets[0].config.filter: must be a filter over transactions"},
		{name: "follows the page's tag", body: follows, fragment: "widgets[0].config.filter: is not a supported property"},
	})
}
