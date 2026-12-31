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

func TestFlowReportOverRecordsSumsOnlyWhatItPicks(t *testing.T) {
	l := newFilterLedger(t)
	found := l.client.Scenario().Tag("Found").TagId
	createOverviewTransaction(t, l.client, "2026-06-20",
		balanceRecord(l.f.checking.AccountId, "USD", "-20"),
		record(l.f.supermarket.AccountId, l.f.groceries.CategoryId, "USD", "25"),
		withOverviewTags(semanticRecordWithoutSettlement(l.f.correction.AccountId, "-5", "USD", nil), found))
	expense, coast, food, household := ptrTo(httpclient.CategoryEconomicIntentExpense), &[]string{"Trips:Coast"}, &[]string{"Food"}, &[]string{"Household"}
	for _, tc := range []struct {
		name, expression string
		params           httpclient.GetHouseholdFlowReportParams
		june             string
		julyUnconverted  int64
		adjustments      int64
	}{
		{name: "one record of a split shop", expression: `category:"Food:Groceries"`, june: "105.00000000", julyUnconverted: 1},
		{name: "its sibling", expression: `category:Household`, june: "40.00000000"},
		{name: "an adjustment record alone", expression: `tag:Found`, june: "0.00000000"},
		{name: "a tag on a balance record", expression: `tag:"Trips:Coast"`, june: "0.00000000"},
		{name: "beside that tag as a selector", expression: `category:"Food:*"`, params: httpclient.GetHouseholdFlowReportParams{IncludeTagPath: coast}, june: "54.00000000"},
		{name: "beside a category it rejects", expression: `category:"Food:*" or tag:Found`, params: httpclient.GetHouseholdFlowReportParams{IncludeCategoryPath: household}, june: "0.00000000"},
		{name: "beside a category it picks", expression: `category:"Food:Groceries" or tag:Found`, params: httpclient.GetHouseholdFlowReportParams{IncludeCategoryPath: food}, june: "105.00000000", julyUnconverted: 1, adjustments: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			putPage(t, l.client, "custom_flow", flowPage(pickedBy("records", tc.expression), flowWidget))
			tc.params.EconomicIntent = expense
			report := getHouseholdFlowReportWithParams(t, l.client, narrowedBy(tc.params))
			june, july := report.Periods[len(report.Periods)-3].BarGroupTotals[0], report.Periods[len(report.Periods)-2].BarGroupTotals[0]
			if *june.AmountUsd != tc.june || july.UnconvertedCount != tc.julyUnconverted || report.ExcludedActivity.AdjustmentTransactionCount != tc.adjustments {
				t.Errorf("June %s, July unconverted %d, adjustments %d, want %s, %d, %d", *june.AmountUsd, july.UnconvertedCount, report.ExcludedActivity.AdjustmentTransactionCount, tc.june, tc.julyUnconverted, tc.adjustments)
			}
		})
	}
	putPage(t, l.client, "custom_flow", flowPage(pickedBy("records", `tag:Found`), flowWidget))
	if got := getHouseholdFlowReportWithParams(t, l.client, narrowedBy(httpclient.GetHouseholdFlowReportParams{})).ExcludedActivity.AdjustmentTransactionCount; got != 1 {
		t.Errorf("adjustments without a category rule = %d, want 1", got)
	}
}

func TestFlowReportReadsThePageItNames(t *testing.T) {
	l := newFilterLedger(t)
	variables := strings.Join([]string{
		pickedBy("transactions", `category:$(place) and initiated>=$(start)`),
		`{"id":"place","kind":"value","label":"Place","type":"text","value":"Food"}`,
		`{"id":"start","kind":"value","label":"Start","type":"date","value":"2026-07-01"}`,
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
		{httpclient.GetHouseholdFlowReportParams{PageId: ptrTo("custom_flow"), Filter: ptrTo("later")}, "variables[3].sql: could not execute SELECT"},
		{httpclient.GetHouseholdFlowReportParams{PageId: ptrTo("custom_flow"), Filter: ptrTo("shopping")}, "variables[5].expression: "},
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
		`,{"id":"word","kind":"value","label":"Word","type":"text","value":"x"}`
	naming := func(id string) string { return strings.Replace(flowWidget, "picks", id, 1) }
	follows := strings.Replace(flowPage(variables, strings.Replace(flowWidget, `"config"`, `"scope":{"source":"shell"},"config"`, 1)),
		`"variables"`, `"scope":{"source":"url","entity_kind":"tag","scope_kind":"leaf"},"variables"`, 1)
	requireRejections(t, client, "custom_flow", []rejection{
		{name: "unknown", body: flowPage(variables, naming("nothing")), fragment: "widgets[0].config.filter: must be the ID of a filter variable of the page"},
		{name: "not a filter", body: flowPage(variables, naming("word")), fragment: "widgets[0].config.filter: must be the ID of a filter variable of the page"},
		{name: "follows the page's tag", body: follows, fragment: "widgets[0].config.filter: is not a supported property"},
	})
}
