package runtime_test

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

// cpiReportFixture loads a national index with published months 2025-01..2026-05 except 2026-02:
// 2025 is 100, 2026-01 is 150, 2026-02 interpolates to 160, 2026-03 is 170, 2026-04 is 180, and 2026-05 is 200.
// With the default base month 2026-05, 2025 amounts double, 2026-02 amounts grow by a quarter, and 2026-05 onward keep their amount.
type cpiReportFixture struct {
	client   *apptest.Client
	fake     *apptest.FakeBLS
	checking int64
	eurCash  int64
	merchant int64
}

func newCPIReportFixture(t *testing.T, options ...apptest.Option) cpiReportFixture {
	t.Helper()
	fake := apptest.NewFakeBLS()
	client := apptest.New(t, append([]apptest.Option{apptest.WithFakeBLS(fake)}, options...)...)
	return cpiReportFixture{
		client:   client,
		fake:     fake,
		checking: client.Scenario().AccountWithCurrency("banks:Checking", "USD").AccountId,
		eurCash:  client.Scenario().AccountWithCurrency("cash:Travel:EUR", "EUR").AccountId,
		merchant: client.Scenario().AccountWithType("merchants:Market", httpclient.WritableAccountTypeFlow).AccountId,
	}
}

func (f cpiReportFixture) loadNationalIndex(t *testing.T) {
	t.Helper()
	setMonthly(f.fake, nationalSeries, "2025-01", "100", "100", "100", "100", "100", "100", "100", "100", "100", "100", "100", "100", "150", "-", "170", "180", "200")
	f.client.ChooseInflationArea("0000")
	if run := f.client.LoadInflationIndex(); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
		t.Fatalf("load national index = %+v", run)
	}
}

func (f cpiReportFixture) category(t *testing.T, fqn string) int64 {
	t.Helper()
	return f.client.Scenario().CategoryWithIntent(fqn, httpclient.CategoryEconomicIntentExpense).CategoryId
}

func (f cpiReportFixture) spend(t *testing.T, date string, categoryID int64, amount string, tagIDs ...int64) httpclient.Transaction {
	t.Helper()
	expense := record(f.merchant, categoryID, "USD", amount)
	if len(tagIDs) > 0 {
		expense = withOverviewTags(expense, tagIDs...)
	}
	return createOverviewTransaction(t, f.client, date, balanceRecord(f.checking, "USD", negate(amount)), expense)
}

func (f cpiReportFixture) unconvertedSpend(t *testing.T, date string, categoryID int64, amount string) httpclient.Transaction {
	t.Helper()
	return createOverviewTransaction(t, f.client, date, balanceRecord(f.eurCash, "EUR", negate(amount)), record(f.merchant, categoryID, "EUR", amount))
}

func negate(amount string) string {
	if strings.HasPrefix(amount, "-") {
		return strings.TrimPrefix(amount, "-")
	}
	return "-" + amount
}

func cpiCategoryParams(base string, options ...func(*httpclient.GetCategoryOverviewParams)) *httpclient.GetCategoryOverviewParams {
	adjustment := httpclient.Cpi
	params := &httpclient.GetCategoryOverviewParams{InflationAdjustment: &adjustment}
	if base != "" {
		params.InflationBasePeriod = &base
	}
	for _, option := range options {
		option(params)
	}
	return params
}

func categoryOverviewResponse(t *testing.T, client *apptest.Client, id int64, params *httpclient.GetCategoryOverviewParams) *httpclient.GetCategoryOverviewResponse {
	t.Helper()
	response, err := client.REST().GetCategoryOverviewWithResponse(context.Background(), id, params)
	requireNoTransportError(t, "get category overview", err)
	return response
}

func requireRequestError(t *testing.T, label string, status int, body []byte, wantStatus int, wantCode string, fragments ...string) {
	t.Helper()
	if status != wantStatus || !strings.Contains(string(body), `"code":"`+wantCode+`"`) {
		t.Fatalf("%s = %d %s, want %d %s", label, status, body, wantStatus, wantCode)
	}
	for _, fragment := range fragments {
		if !strings.Contains(string(body), fragment) {
			t.Fatalf("%s message %s lacks %q", label, body, fragment)
		}
	}
}

func requireDisclosure(t *testing.T, dataset httpclient.HouseholdFlowDataset, base string, first string, last string) {
	t.Helper()
	requireIndexState(t, dataset, base, true, true)
	if disclosure := dataset.Inflation; *disclosure.First != first || *disclosure.Last != last {
		t.Fatalf("disclosure covers %s..%s, want %s..%s", *disclosure.First, *disclosure.Last, first, last)
	}
}

// requireIndexState checks the echoed base month ("" for none) and which disclosure fields the index state fills.
func requireIndexState(t *testing.T, dataset httpclient.HouseholdFlowDataset, base string, chosen, loaded bool) {
	t.Helper()
	if dataset.Configuration.InflationAdjustment != httpclient.Cpi || amountText(dataset.Configuration.InflationBasePeriod) != nullableText(base) {
		t.Fatalf("configuration echo = %+v, want cpi based on %s", dataset.Configuration, nullableText(base))
	}
	disclosure := dataset.Inflation
	if disclosure == nil || amountText(disclosure.BasePeriod) != nullableText(base) {
		t.Fatalf("disclosure = %+v, want base %s", disclosure, nullableText(base))
	}
	if gotChosen := disclosure.Source != nil && *disclosure.Source == "bls-cpi-u" && disclosure.Area != nil && *disclosure.Area == "0000" &&
		disclosure.AreaLabel != nil && *disclosure.AreaLabel == "U.S. city average"; gotChosen != chosen ||
		(!chosen && (disclosure.Source != nil || disclosure.Area != nil || disclosure.AreaLabel != nil)) {
		t.Fatalf("disclosure area = %+v, want chosen %t", disclosure, chosen)
	}
	if gotLoaded := disclosure.First != nil && disclosure.Last != nil && disclosure.RetrievedAt != nil && !disclosure.RetrievedAt.IsZero(); gotLoaded != loaded ||
		(!loaded && (disclosure.First != nil || disclosure.Last != nil || disclosure.RetrievedAt != nil)) {
		t.Fatalf("disclosure coverage = %+v, want loaded %t", disclosure, loaded)
	}
}

func nullableText(value string) string {
	if value == "" {
		return "null"
	}
	return value
}

// requireEveryAmountNull checks that no amount of the dataset has a value: every period is empty and has no trend.
func requireEveryAmountNull(t *testing.T, label string, dataset httpclient.HouseholdFlowDataset) {
	t.Helper()
	top := dataset.TopLine
	for _, amount := range []*string{
		top.CurrentMonthTotal.AmountUsd, top.TrailingThreeMonthAverage.AmountUsd,
		top.MonthOverMonth.Current.AmountUsd, top.MonthOverMonth.Baseline.AmountUsd, top.MonthOverMonth.ChangePercent,
		top.YearOverYear.Current.AmountUsd, top.YearOverYear.Baseline.AmountUsd, top.YearOverYear.ChangePercent,
	} {
		if amount != nil {
			t.Fatalf("%s top line = %+v, want every amount null", label, top)
		}
	}
	for _, period := range dataset.Periods {
		assertEmptyCPIPeriod(t, period, len(dataset.Configuration.BarGroups))
		if period.Trend.AmountUsd != nil {
			t.Fatalf("%s %s trend = %s, want null", label, period.Label, *period.Trend.AmountUsd)
		}
	}
}

func TestCPIAdjustedFlowReportsOnEveryEndpoint(t *testing.T) {
	f := newCPIReportFixture(t)
	f.loadNationalIndex(t)
	groceries := f.category(t, "Food:Groceries")
	summer := f.client.Scenario().Tag("Trips:Summer").TagId
	f.spend(t, "2025-07-10", groceries, "10.00", summer)
	f.spend(t, "2026-02-10", groceries, "8.00")
	f.spend(t, "2026-05-10", groceries, "12.34")
	f.spend(t, "2026-07-10", groceries, "5.00")
	ctx := context.Background()
	cpi := httpclient.Cpi

	leaf := getCategoryOverviewWithParams(t, f.client, groceries, cpiCategoryParams("")).Dataset
	requireDisclosure(t, leaf, "2026-05", "2025-01", "2026-05")
	assertPeriodBarGroupSum(t, leaf, "2026-02", "10.00000000")
	assertPeriodBarGroupSum(t, leaf, "2026-05", "12.34000000")
	assertPeriodBarGroupSum(t, leaf, "2026-07", "5.00000000")
	if amountText(leaf.TopLine.YearOverYear.Baseline.AmountUsd) != "20.00000000" || amountText(leaf.TopLine.YearOverYear.Current.AmountUsd) != "5.00000000" {
		t.Fatalf("year-over-year = %+v, want adjusted 2025-07 baseline", leaf.TopLine.YearOverYear)
	}

	group := getCategoryGroupOverviewWithParams(t, f.client, &httpclient.GetCategoryGroupOverviewParams{Fqn: "Food", InflationAdjustment: &cpi}).Dataset
	requireDisclosure(t, group, "2026-05", "2025-01", "2026-05")
	assertPeriodBarGroupSum(t, group, "2026-02", "10.00000000")
	tag := getTagOverviewWithParams(t, f.client, summer, &httpclient.GetTagOverviewParams{InflationAdjustment: &cpi}).Dataset
	requireDisclosure(t, tag, "2026-05", "2025-01", "2026-05")
	if amountText(tag.TopLine.YearOverYear.Baseline.AmountUsd) != "-20.00000000" {
		t.Fatalf("tag year-over-year baseline = %+v", tag.TopLine.YearOverYear)
	}
	tagGroup := getTagGroupOverviewWithParams(t, f.client, &httpclient.GetTagGroupOverviewParams{Fqn: "Trips", InflationAdjustment: &cpi}).Dataset
	requireDisclosure(t, tagGroup, "2026-05", "2025-01", "2026-05")
	if amountText(tagGroup.TopLine.YearOverYear.Baseline.AmountUsd) != "-20.00000000" {
		t.Fatalf("tag group year-over-year baseline = %+v", tagGroup.TopLine.YearOverYear)
	}
	household := getHouseholdFlowReportWithParams(t, f.client, &httpclient.GetHouseholdFlowReportParams{InflationAdjustment: &cpi})
	requireDisclosure(t, household, "2026-05", "2025-01", "2026-05")
	assertPeriodBarGroupSum(t, household, "2026-02", "-10.00000000")

	for label, status := range map[string]func() (int, []byte){
		"category group": func() (int, []byte) {
			response, err := f.client.REST().GetCategoryGroupOverviewWithResponse(ctx, &httpclient.GetCategoryGroupOverviewParams{Fqn: "Food", InflationBasePeriod: apptest.StringPtr("2026-01")})
			requireNoTransportError(t, "category group refusal", err)
			return response.StatusCode(), response.Body
		},
		"tag": func() (int, []byte) {
			response, err := f.client.REST().GetTagOverviewWithResponse(ctx, summer, &httpclient.GetTagOverviewParams{InflationBasePeriod: apptest.StringPtr("2026-01")})
			requireNoTransportError(t, "tag refusal", err)
			return response.StatusCode(), response.Body
		},
		"tag group": func() (int, []byte) {
			response, err := f.client.REST().GetTagGroupOverviewWithResponse(ctx, &httpclient.GetTagGroupOverviewParams{Fqn: "Trips", InflationBasePeriod: apptest.StringPtr("2026-01")})
			requireNoTransportError(t, "tag group refusal", err)
			return response.StatusCode(), response.Body
		},
		"household": func() (int, []byte) {
			response, err := f.client.REST().GetHouseholdFlowReportWithResponse(ctx, &httpclient.GetHouseholdFlowReportParams{InflationBasePeriod: apptest.StringPtr("2026-01")})
			requireNoTransportError(t, "household refusal", err)
			return response.StatusCode(), response.Body
		},
	} {
		code, body := status()
		requireRequestError(t, label+" base month without cpi", code, body, http.StatusBadRequest, "invalid_request", "inflation_adjustment=cpi")
	}
}

func TestCPIAdjustmentArithmetic(t *testing.T) {
	f := newCPIReportFixture(t)
	f.loadNationalIndex(t)

	identity := f.category(t, "Arithmetic:Identity")
	f.spend(t, "2026-05-31", identity, "12.34")
	f.spend(t, "2026-07-01", identity, "5.00")
	report := getCategoryOverviewWithParams(t, f.client, identity, cpiCategoryParams("")).Dataset
	assertPeriodBarGroupSum(t, report, "2026-05", "12.34000000")
	assertPeriodBarGroupSum(t, report, "2026-07", "5.00000000")
	explicit := getCategoryOverviewWithParams(t, f.client, identity, cpiCategoryParams("2025-12")).Dataset
	requireDisclosure(t, explicit, "2025-12", "2025-01", "2026-05")
	assertPeriodBarGroupSum(t, explicit, "2026-05", "6.17000000")
	assertPeriodBarGroupSum(t, explicit, "2026-07", "2.50000000")
	interpolatedBase := getCategoryOverviewWithParams(t, f.client, identity, cpiCategoryParams("2026-02")).Dataset
	assertPeriodBarGroupSum(t, interpolatedBase, "2026-05", "9.87200000")

	refunds := f.category(t, "Arithmetic:Refunds")
	f.spend(t, "2026-01-05", refunds, "3.00")
	f.spend(t, "2026-01-20", refunds, "-1.50")
	f.spend(t, "2026-03-20", refunds, "-1.00")
	report = getCategoryOverviewWithParams(t, f.client, refunds, cpiCategoryParams("")).Dataset
	assertPeriodBarGroupSum(t, report, "2026-01", "2.00000000")
	assertPeriodBarGroupSum(t, report, "2026-03", "-1.17647059")

	roundsDown := f.category(t, "Arithmetic:TieDown")
	roundsUp := f.category(t, "Arithmetic:TieUp")
	f.spend(t, "2026-02-14", roundsDown, "0.00000002")
	f.spend(t, "2026-02-14", roundsUp, "0.00000006")
	assertPeriodBarGroupSum(t, getCategoryOverviewWithParams(t, f.client, roundsDown, cpiCategoryParams("")).Dataset, "2026-02", "0.00000002")
	assertPeriodBarGroupSum(t, getCategoryOverviewWithParams(t, f.client, roundsUp, cpiCategoryParams("")).Dataset, "2026-02", "0.00000008")

	yearly := f.category(t, "Arithmetic:Yearly")
	f.spend(t, "2025-07-01", yearly, "10.00")
	f.spend(t, "2025-08-01", yearly, "10.00")
	f.spend(t, "2026-01-31", yearly, "1.00")
	f.spend(t, "2026-02-01", yearly, "8.00")
	year := httpclient.HouseholdFlowGrainYear
	three := 3
	yearReport := getCategoryOverviewWithParams(t, f.client, yearly, cpiCategoryParams("", func(params *httpclient.GetCategoryOverviewParams) {
		params.Grain = &year
		params.PeriodCount = &three
	})).Dataset
	assertPeriodLabels(t, yearReport, "2024", "2025", "2026")
	assertPeriodBarGroupSum(t, yearReport, "2025", "40.00000000")
	assertPeriodBarGroupSum(t, yearReport, "2026", "11.33333333")
}

func TestCPIAdjustmentRanksContributorsByAdjustedAmounts(t *testing.T) {
	f := newCPIReportFixture(t)
	f.loadNationalIndex(t)
	older := f.category(t, "Ranking:Older")
	newer := f.category(t, "Ranking:Newer")
	// Nominally Newer leads, $100 to $60; in base-month dollars Older leads, $120 to $100.
	f.spend(t, "2025-10-15", older, "60.00")
	f.spend(t, "2026-06-15", newer, "100.00")
	ranks := func(dataset httpclient.HouseholdFlowDataset) map[string]int {
		result := map[string]int{}
		for _, series := range dataset.Breakdown {
			if series.Fqn != nil {
				result[*series.Fqn] = series.Rank
			}
		}
		return result
	}
	nominal := getCategoryGroupOverview(t, f.client, "Ranking").Dataset
	if got := ranks(nominal); got["Ranking:Newer"] != 1 || got["Ranking:Older"] != 2 {
		t.Fatalf("nominal ranks = %v, want Newer first", got)
	}
	cpi := httpclient.Cpi
	adjusted := getCategoryGroupOverviewWithParams(t, f.client, &httpclient.GetCategoryGroupOverviewParams{Fqn: "Ranking", InflationAdjustment: &cpi}).Dataset
	if got := ranks(adjusted); got["Ranking:Older"] != 1 || got["Ranking:Newer"] != 2 {
		t.Fatalf("adjusted ranks = %v, want Older first", got)
	}
	assertPeriodBarGroupSum(t, adjusted, "2025-10", "120.00000000")
	assertPeriodBarGroupSum(t, adjusted, "2026-06", "100.00000000")
}

func TestCPIAdjustmentOverflowFailsTheReport(t *testing.T) {
	f := newCPIReportFixture(t)
	f.loadNationalIndex(t)
	large := f.category(t, "Overflow:Large")
	f.spend(t, "2025-07-01", large, "9000000000.00")
	if nominal := categoryOverviewResponse(t, f.client, large, nil); nominal.StatusCode() != http.StatusOK {
		t.Fatalf("nominal report status = %d; body %s", nominal.StatusCode(), nominal.Body)
	}
	adjusted := categoryOverviewResponse(t, f.client, large, cpiCategoryParams(""))
	if adjusted.StatusCode() != http.StatusInternalServerError {
		t.Fatalf("overflowing adjusted report status = %d, want %d; body %s", adjusted.StatusCode(), http.StatusInternalServerError, adjusted.Body)
	}
	if fits := categoryOverviewResponse(t, f.client, large, cpiCategoryParams("2026-04")); fits.StatusCode() != http.StatusInternalServerError {
		t.Fatalf("adjusted report at base 2026-04 status = %d, want overflow; body %s", fits.StatusCode(), fits.Body)
	}
	if fits := categoryOverviewResponse(t, f.client, large, cpiCategoryParams("2025-12")); fits.StatusCode() != http.StatusOK {
		t.Fatalf("adjusted report at a base that keeps the amount = %d; body %s", fits.StatusCode(), fits.Body)
	}
}

func TestCPIAdjustedReportKeepsNominalSurfacesAndDefaults(t *testing.T) {
	f := newCPIReportFixture(t)
	groceries := f.category(t, "Food:Groceries")
	f.spend(t, "2026-02-10", groceries, "8.00")
	f.unconvertedSpend(t, "2026-02-11", groceries, "4.00")
	f.spend(t, "2023-03-01", groceries, "7.00")
	f.spend(t, "2026-07-10", groceries, "5.00")
	createOverviewTransaction(t, f.client, "2026-07-12",
		balanceRecord(f.checking, "USD", "-1.00"),
		semanticRecordWithoutSettlement(fixedSystemAccounts(t, f.client)["system:correction"].AccountId, "1.00", "USD", nil),
	)

	before := getCategoryOverview(t, f.client, groceries)
	if before.Dataset.Configuration.InflationAdjustment != httpclient.None || before.Dataset.Configuration.InflationBasePeriod != nil || before.Dataset.Inflation != nil {
		t.Fatalf("nominal configuration = %+v, inflation %+v", before.Dataset.Configuration, before.Dataset.Inflation)
	}
	beforeHousehold := getHouseholdFlowReport(t, f.client)
	f.loadNationalIndex(t)
	none := httpclient.None
	if after := getCategoryOverview(t, f.client, groceries); !reflect.DeepEqual(after, before) {
		t.Fatalf("nominal report changed after choosing an index:\n%+v\nwant\n%+v", after, before)
	}
	if explicit := getCategoryOverviewWithParams(t, f.client, groceries, &httpclient.GetCategoryOverviewParams{InflationAdjustment: &none}); !reflect.DeepEqual(explicit, before) {
		t.Fatalf("explicit nominal report differs from the default")
	}
	if household := getHouseholdFlowReport(t, f.client); !reflect.DeepEqual(household, beforeHousehold) {
		t.Fatalf("nominal household report changed after choosing an index")
	}

	adjusted := getCategoryOverviewWithParams(t, f.client, groceries, cpiCategoryParams(""))
	assertPeriodBarGroupSum(t, adjusted.Dataset, "2026-02", "10.00000000")
	assertPeriodUnconvertedCounts(t, adjusted.Dataset, "2026-02", 0, 1, 1)
	if !reflect.DeepEqual(adjusted.Transactions, before.Transactions) {
		t.Fatalf("adjusted preview = %+v, want the nominal preview %+v", adjusted.Transactions, before.Transactions)
	}
	cpi := httpclient.Cpi
	adjustedHousehold := getHouseholdFlowReportWithParams(t, f.client, &httpclient.GetHouseholdFlowReportParams{InflationAdjustment: &cpi})
	if adjustedHousehold.ExcludedActivity != beforeHousehold.ExcludedActivity || adjustedHousehold.ExcludedActivity.AdjustmentTransactionCount != 1 {
		t.Fatalf("adjusted excluded activity = %+v, want nominal %+v", adjustedHousehold.ExcludedActivity, beforeHousehold.ExcludedActivity)
	}
}

func TestCPIAdjustedReportAnswersInEveryIndexState(t *testing.T) {
	// Today is 2026-12-15: month reports analyze 2025-10 onward, and the index below covers 2025-12..2026-05, carried through 2026-11.
	f := newCPIReportFixture(t, apptest.WithClock(apptest.NewFakeClock(apptest.Timestamp("2026-12-15T12:00:00Z"))))
	early := f.category(t, "Coverage:Early")
	late := f.category(t, "Coverage:Late")
	covered := f.category(t, "Coverage:Covered")
	old := f.category(t, "Coverage:Old")
	unconverted := f.category(t, "Coverage:Unconverted")
	// The analysis start is 2025-10-01: a record on that day is read, one the day before is not.
	f.spend(t, "2025-10-01", early, "10.00")
	f.spend(t, "2026-12-01", late, "10.00")
	f.spend(t, "2026-03-01", covered, "10.00")
	f.spend(t, "2025-09-30", old, "10.00")
	edge := f.category(t, "Coverage:Edge")
	f.spend(t, "2025-12-01", edge, "10.00")
	f.spend(t, "2026-11-30", edge, "10.00")
	foreign := f.unconvertedSpend(t, "2025-11-10", unconverted, "4.00")

	malformed := categoryOverviewResponse(t, f.client, covered, cpiCategoryParams("2026-3"))
	requireRequestError(t, "malformed base month", malformed.StatusCode(), malformed.Body, http.StatusBadRequest, "invalid_request", "YYYY-MM")
	impossible := categoryOverviewResponse(t, f.client, covered, cpiCategoryParams("2026-13"))
	requireRequestError(t, "impossible base month", impossible.StatusCode(), impossible.Body, http.StatusBadRequest, "invalid_request", "YYYY-MM")
	withoutCPI := categoryOverviewResponse(t, f.client, covered, &httpclient.GetCategoryOverviewParams{InflationBasePeriod: apptest.StringPtr("2026-03")})
	requireRequestError(t, "base month without cpi", withoutCPI.StatusCode(), withoutCPI.Body, http.StatusBadRequest, "invalid_request", "inflation_adjustment=cpi")

	// The household report holds the unconverted November record: its counts survive every all-null report.
	cpi := httpclient.Cpi
	requireUnconvertedNovember := func(label string, dataset httpclient.HouseholdFlowDataset) {
		t.Helper()
		requireEveryAmountNull(t, label, dataset)
		if dataset.TopLine.YearOverYear.Baseline.UnconvertedCount != 1 || dataset.Periods[0].Trend.UnconvertedCount != 1 {
			t.Fatalf("%s lost the unconverted November record: %+v", label, dataset.TopLine.YearOverYear.Baseline)
		}
	}
	notChosen := getHouseholdFlowReportWithParams(t, f.client, &httpclient.GetHouseholdFlowReportParams{InflationAdjustment: &cpi})
	requireIndexState(t, notChosen, "", false, false)
	requireUnconvertedNovember("no area chosen", notChosen)
	notChosenBase := getCategoryOverviewWithParams(t, f.client, covered, cpiCategoryParams("2026-03")).Dataset
	requireIndexState(t, notChosenBase, "2026-03", false, false)
	requireEveryAmountNull(t, "no area chosen with a base month", notChosenBase)

	f.client.ChooseInflationArea("0000")
	notLoaded := getHouseholdFlowReportWithParams(t, f.client, &httpclient.GetHouseholdFlowReportParams{InflationAdjustment: &cpi})
	requireIndexState(t, notLoaded, "", true, false)
	requireUnconvertedNovember("nothing loaded", notLoaded)
	notLoadedBase := getCategoryOverviewWithParams(t, f.client, early, cpiCategoryParams("2026-03")).Dataset
	requireIndexState(t, notLoadedBase, "2026-03", true, false)
	requireEveryAmountNull(t, "nothing loaded with a base month", notLoadedBase)
	malformedFirst := categoryOverviewResponse(t, f.client, early, cpiCategoryParams("June"))
	requireRequestError(t, "malformed base month before loading", malformedFirst.StatusCode(), malformedFirst.Body, http.StatusBadRequest, "invalid_request", "YYYY-MM")

	setMonthly(f.fake, nationalSeries, "2025-12", "300", "301", "302", "303", "304", "305")
	f.client.LoadInflationIndex()
	if index := f.client.InflationIndex("", ""); index.Readiness != httpclient.Stale {
		t.Fatalf("index readiness = %s, want stale", index.Readiness)
	}

	outside := getHouseholdFlowReportWithParams(t, f.client, &httpclient.GetHouseholdFlowReportParams{InflationAdjustment: &cpi, InflationBasePeriod: apptest.StringPtr("2025-11")})
	requireDisclosure(t, outside, "2025-11", "2025-12", "2026-05")
	requireUnconvertedNovember("base month before first", outside)
	defaultBase := getHouseholdFlowReportWithParams(t, f.client, &httpclient.GetHouseholdFlowReportParams{InflationAdjustment: &cpi})
	requireDisclosure(t, defaultBase, "2026-05", "2025-12", "2026-05")
	carried := getHouseholdFlowReportWithParams(t, f.client, &httpclient.GetHouseholdFlowReportParams{InflationAdjustment: &cpi, InflationBasePeriod: apptest.StringPtr("2026-06")})
	requireDisclosure(t, carried, "2026-06", "2025-12", "2026-05")
	if !reflect.DeepEqual(carried.TopLine, defaultBase.TopLine) || !reflect.DeepEqual(carried.Periods, defaultBase.Periods) || !reflect.DeepEqual(carried.Breakdown, defaultBase.Breakdown) {
		t.Fatalf("carried base month 2026-06 amounts differ from the default base 2026-05")
	}

	before := getCategoryOverviewWithParams(t, f.client, early, cpiCategoryParams("")).Dataset
	if before.Periods[0].Trend.AmountUsd != nil {
		t.Fatal("January average includes uncovered October in the lookback")
	}
	assertPeriodTrend(t, before, "2026-02", "null")
	assertPeriodTrend(t, before, "2026-03", "0.00000000")
	after := getCategoryOverviewWithParams(t, f.client, late, cpiCategoryParams("")).Dataset
	assertEmptyCPIPeriod(t, after.Periods[11], 1)
	assertPeriodTrend(t, after, "2026-12", "0.00000000")
	assertEmptyCPIPeriod(t, defaultBase.Periods[11], 2)
	if defaultBase.Periods[0].Trend.AmountUsd != nil || defaultBase.TopLine.CurrentMonthTotal.AmountUsd != nil {
		t.Fatal("expected gaps in January trend and December total")
	}
	assertPeriodBarGroupSum(t, defaultBase, "2026-11", "-10.00000000")
	assertPeriodTrend(t, defaultBase, "2026-12", "-3.33333333")
	// The rolling sum keeps its value through November and turns null at the empty December.
	rollingSum := httpclient.HouseholdFlowTrendRollingSum
	summed := getHouseholdFlowReportWithParams(t, f.client, &httpclient.GetHouseholdFlowReportParams{InflationAdjustment: &cpi, Trend: &rollingSum})
	assertPeriodTrend(t, summed, "2026-11", "-20.06600660")
	assertPeriodTrend(t, summed, "2026-12", "null")

	// On the stale index the current month has no CPI, so it is empty although it holds no Covered transaction.
	stale := getCategoryOverviewWithParams(t, f.client, covered, cpiCategoryParams("")).Dataset
	assertPeriodBarGroupSum(t, stale, "2026-03", "10.06600660")
	assertEmptyCPIPeriod(t, stale.Periods[11], 1)
	if stale.TopLine.CurrentMonthTotal.AmountUsd != nil {
		t.Fatalf("stale index current-month total = %s, want null", *stale.TopLine.CurrentMonthTotal.AmountUsd)
	}
	edges := getCategoryOverviewWithParams(t, f.client, edge, cpiCategoryParams("")).Dataset
	assertPeriodBarGroupSum(t, edges, "2026-11", "10.00000000")
	for _, base := range []string{"2025-12", "2026-05"} {
		requireDisclosure(t, getCategoryOverviewWithParams(t, f.client, covered, cpiCategoryParams(base)).Dataset, base, "2025-12", "2026-05")
	}
	requireDisclosure(t, getCategoryOverviewWithParams(t, f.client, old, cpiCategoryParams("")).Dataset, "2026-05", "2025-12", "2026-05")

	exempt := getCategoryOverviewWithParams(t, f.client, unconverted, cpiCategoryParams("")).Dataset
	assertEntityOverviewMetric(t, "unconverted November baseline", exempt.TopLine.YearOverYear.Baseline, "null", 1)
	converted := httpclient.CreateTransactionRequest{
		InitiatedDate: foreign.InitiatedDate,
		Records: []httpclient.CreateJournalRecordRequest{
			balanceRecord(f.eurCash, "EUR", "-4.00"),
			record(f.merchant, unconverted, "EUR", "4.00"),
		},
	}
	converted.Records[0].AmountUsd = apptest.StringPtr("-4.40")
	converted.Records[1].AmountUsd = apptest.StringPtr("4.40")
	replaced, err := f.client.ReplaceTransactionRetainingRecords(context.Background(), &foreign, converted)
	requireNoTransportError(t, "give the record a USD value", err)
	assertStatus(t, "give the record a USD value", replaced.StatusCode(), http.StatusOK, replaced.Body)
	updated := getCategoryOverviewWithParams(t, f.client, unconverted, cpiCategoryParams("")).Dataset
	if updated.TopLine.YearOverYear.Baseline.AmountUsd != nil || updated.TopLine.YearOverYear.ChangePercent != nil {
		t.Fatal("a converted record in a month without CPI must leave the comparison unavailable")
	}
}

func assertEmptyCPIPeriod(t *testing.T, period httpclient.HouseholdFlowPeriod, groups int) {
	t.Helper()
	if period.Stacks == nil || len(period.Stacks) != 0 || len(period.BarGroupTotals) != groups {
		t.Fatalf("expected empty stacks and %d totals in %+v", groups, period)
	}
	for _, total := range period.BarGroupTotals {
		if total.AmountUsd != nil {
			t.Fatalf("%s %s total = %s, want null", period.Label, total.BarGroup, amountText(total.AmountUsd))
		}
	}
}

func TestCPIGapsAcrossScopesAndGrains(t *testing.T) {
	f := newCPIReportFixture(t)
	setMonthly(f.fake, nationalSeries, "2025-07", "100", "100", "100", "100", "100", "100", "100", "100", "100")
	f.client.ChooseInflationArea("0000")
	f.client.LoadInflationIndex()
	early := f.category(t, "Food:Early")
	covered := f.category(t, "Food:Covered")
	tag := f.client.Scenario().Tag("Trips:Summer").TagId
	f.spend(t, "2025-06-15", early, "20", tag)
	f.spend(t, "2025-07-15", early, "100", tag)
	f.spend(t, "2026-07-15", covered, "9", tag)
	cpi := httpclient.Cpi
	count := 16
	monthly := getHouseholdFlowReportWithParams(t, f.client, &httpclient.GetHouseholdFlowReportParams{InflationAdjustment: &cpi, PeriodCount: &count})
	// May 2025 holds no transaction but has no CPI, so it is empty like June.
	assertMonthlyBarGroupTotal(t, monthly, "2025-05", "inflow", "null")
	assertMonthlyBarGroupTotal(t, monthly, "2025-05", "outflow", "null")
	assertEmptyCPIPeriod(t, monthly.Periods[1], 2)
	assertPeriodBarGroupSum(t, monthly, "2025-07", "-100.00000000")
	for _, period := range monthly.Periods[2:5] {
		if period.Trend.AmountUsd != nil {
			t.Fatalf("%s average includes June", period.Label)
		}
	}
	assertPeriodTrend(t, monthly, "2025-10", "-33.33333333")
	selected := getHouseholdFlowReportWithParams(t, f.client, &httpclient.GetHouseholdFlowReportParams{InflationAdjustment: &cpi, PeriodCount: &count, IncludeCategoryPath: &[]string{"Food"}, ExcludeCategoryId: &[]int64{early}, IncludeTagId: &[]int64{tag}})
	assertEmptyCPIPeriod(t, selected.Periods[1], 1)
	assertMonthlyBarGroupTotal(t, selected, "2025-07", "net", "0.00000000")
	assertMonthlyBarGroupTotal(t, selected, "2026-07", "net", "9.00000000")

	year, three := httpclient.HouseholdFlowGrainYear, 3
	params := &httpclient.GetHouseholdFlowReportParams{InflationAdjustment: &cpi, Grain: &year, PeriodCount: &three}
	household := getHouseholdFlowReportWithParams(t, f.client, params)
	if len(household.Breakdown) != 2 || household.Breakdown[0].Label != "Covered" || household.Breakdown[1].Label != "Early" {
		t.Fatalf("empty year must contribute zero to ranks: %+v", household.Breakdown)
	}
	params.ExcludedContributorId = &[]string{household.Breakdown[1].SeriesId}
	filtered := getHouseholdFlowReportWithParams(t, f.client, params)
	for _, report := range []httpclient.HouseholdFlowDataset{
		household, filtered,
		getTagOverviewWithParams(t, f.client, tag, &httpclient.GetTagOverviewParams{InflationAdjustment: &cpi, Grain: &year, PeriodCount: &three}).Dataset,
		getTagGroupOverviewWithParams(t, f.client, &httpclient.GetTagGroupOverviewParams{Fqn: "Trips", InflationAdjustment: &cpi, Grain: &year, PeriodCount: &three}).Dataset,
	} {
		assertEmptyCPIPeriod(t, report.Periods[0], 2)
		assertEmptyCPIPeriod(t, report.Periods[1], 2)
		assertPeriodBarGroupSum(t, report, "2026", "-9.00000000")
		for _, period := range report.Periods {
			if period.Trend.AmountUsd != nil {
				t.Fatalf("%s rolling sum must be null from the empty 2024 onward", period.Label)
			}
		}
		assertEntityOverviewMetric(t, "July baseline", report.TopLine.YearOverYear.Baseline, "-100.00000000", 0)
	}
	rollingAverage := httpclient.HouseholdFlowTrendRollingAverage
	params.Trend, params.ExcludedContributorId = &rollingAverage, nil
	for _, period := range getHouseholdFlowReportWithParams(t, f.client, params).Periods {
		if period.Trend.AmountUsd != nil {
			t.Fatalf("%s rolling average reads years before the index", period.Label)
		}
	}
	group := getCategoryGroupOverviewWithParams(t, f.client, &httpclient.GetCategoryGroupOverviewParams{Fqn: "Food", InflationAdjustment: &cpi, Grain: &year, PeriodCount: &three}).Dataset
	assertEmptyCPIPeriod(t, group.Periods[1], 1)
	assertPeriodBarGroupSum(t, group, "2026", "9.00000000")
}

func TestCPIRollingSumKeepsValueWhenOnlyTheLookbackIsUncovered(t *testing.T) {
	// Today is 2026-08-14: twelve months show 2025-09..2026-08 and look back to 2025-06, which precedes the index.
	f := newCPIReportFixture(t)
	setMonthly(f.fake, nationalSeries, "2025-07", "100", "100", "100", "100", "100", "100", "100", "100", "100")
	f.client.ChooseInflationArea("0000")
	f.client.LoadInflationIndex()
	food := f.category(t, "Food")
	f.spend(t, "2025-06-15", food, "20")
	f.spend(t, "2025-09-15", food, "100")
	f.spend(t, "2026-07-15", food, "9")
	rollingSum := httpclient.HouseholdFlowTrendRollingSum
	report := getCategoryOverviewWithParams(t, f.client, food, cpiCategoryParams("", func(params *httpclient.GetCategoryOverviewParams) {
		params.Trend = &rollingSum
	})).Dataset
	if report.Periods[0].Label != "2025-09" {
		t.Fatalf("first visible period = %s, want 2025-09", report.Periods[0].Label)
	}
	for _, period := range report.Periods {
		if period.Trend.AmountUsd == nil {
			t.Fatalf("%s rolling sum is null, but only the lookback lacks the index", period.Label)
		}
	}
	assertPeriodTrend(t, report, "2025-09", "100.00000000")
	assertPeriodTrend(t, report, "2026-08", "109.00000000")
}

func TestCPIUncoveredComparisonMonth(t *testing.T) {
	f := newCPIReportFixture(t)
	setMonthly(f.fake, nationalSeries, "2025-12", "100")
	f.client.ChooseInflationArea("0000")
	f.client.LoadInflationIndex()
	food := f.category(t, "Food")
	f.spend(t, "2026-06-10", food, "8")
	f.spend(t, "2026-07-10", food, "10")
	f.unconvertedSpend(t, "2026-07-11", food, "4")
	report := getCategoryOverviewWithParams(t, f.client, food, cpiCategoryParams("")).Dataset
	top := report.TopLine
	assertEntityOverviewMetric(t, "June", top.MonthOverMonth.Baseline, "8.00000000", 0)
	assertEntityOverviewMetric(t, "August", top.CurrentMonthTotal, "null", 0)
	if top.TrailingThreeMonthAverage.AmountUsd != nil || top.MonthOverMonth.Current.AmountUsd != nil || top.MonthOverMonth.ChangePercent != nil {
		t.Fatal("July must make the average and month-over-month comparison unavailable")
	}
	assertEmptyCPIPeriod(t, report.Periods[10], 1)
	if top.TrailingThreeMonthAverage.UnconvertedCount != 1 || report.Periods[10].BarGroupTotals[0].UnconvertedCount != 1 || report.Periods[11].Trend.UnconvertedCount != 1 {
		t.Fatal("missing CPI must preserve unconverted counts")
	}
}
