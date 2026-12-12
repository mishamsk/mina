package runtime_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

const (
	nationalSeries      = "CUUR0000SA0"
	sanFranciscoSeries  = "CUURS49BSA0"
	inflationSourceName = "bls-cpi-u"
)

type indexMonth struct {
	month string
	value string
	kind  httpclient.InflationIndexMonthKind
}

func indexMonths(index *httpclient.InflationIndexResponse) []indexMonth {
	months := make([]indexMonth, 0, len(index.Months))
	for _, month := range index.Months {
		months = append(months, indexMonth{month: month.Month, value: month.Value, kind: month.Kind})
	}
	return months
}

func requireIndexMonths(t *testing.T, index *httpclient.InflationIndexResponse, want []indexMonth) {
	t.Helper()
	if got := indexMonths(index); !reflect.DeepEqual(got, want) {
		t.Fatalf("index months =\n%v\nwant\n%v", got, want)
	}
}

func requireCoverage(t *testing.T, index *httpclient.InflationIndexResponse, readiness httpclient.InflationIndexReadiness, first string, last string) {
	t.Helper()
	if index.Readiness != readiness || index.First == nil || *index.First != first || index.Last == nil || *index.Last != last {
		t.Fatalf("index = readiness %s first %v last %v, want %s %s..%s", index.Readiness, index.First, index.Last, readiness, first, last)
	}
}

func setMonthly(fake *apptest.FakeBLS, series string, first string, values ...string) {
	month, err := time.Parse("2006-01", first)
	if err != nil {
		panic(err)
	}
	for _, value := range values {
		fake.Set(series, month.Format("2006-01"), value)
		month = month.AddDate(0, 1, 0)
	}
}

type spendReferences struct {
	checking int64
	merchant int64
	category int64
}

func newSpendReferences(t *testing.T, client *apptest.Client) spendReferences {
	t.Helper()
	return spendReferences{
		checking: client.Scenario().AccountWithCurrency("checking:Primary", "USD").AccountId,
		merchant: client.Scenario().Account("expense:Grocer").AccountId,
		category: client.Scenario().Category("Food:Groceries").CategoryId,
	}
}

func (refs spendReferences) spendOn(t *testing.T, client *apptest.Client, date string, amount string) httpclient.Transaction {
	t.Helper()
	return createSpendTransaction(t, client, httpclient.CreateSpendTransactionRequest{
		InitiatedDate:         apptest.Date(date),
		FundingAccountId:      refs.checking,
		CounterpartyAccountId: refs.merchant,
		CategoryId:            refs.category,
		Currency:              "USD",
		Amount:                amount,
	})
}

func TestInflationIndexReadinessFollowsChoiceDataAndCalendar(t *testing.T) {
	fake := apptest.NewFakeBLS()
	client := apptest.New(t, apptest.WithFakeBLS(fake))

	none := client.InflationIndex("", "")
	if none.Readiness != httpclient.NotConfigured || none.Area != nil || none.Series != nil || none.First != nil || none.Notice != nil || len(none.Months) != 0 {
		t.Fatalf("index without a choice = %+v", none)
	}
	if run := client.LoadInflationIndex(); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
		t.Fatalf("load without a choice = %+v, want success", run)
	}
	if requests := fake.Requests(); len(requests) != 0 {
		t.Fatalf("load without a choice sent %d BLS requests", len(requests))
	}

	client.ChooseInflationArea("0000")
	empty := client.InflationIndex("", "")
	if empty.Readiness != httpclient.NoData || empty.Area == nil || empty.Area.Label != "U.S. city average" || empty.Series == nil || *empty.Series != nationalSeries ||
		empty.First != nil || empty.RetrievedAt != nil || empty.Notice == nil || !strings.Contains(*empty.Notice, "BLS.gov cannot vouch") {
		t.Fatalf("index before a load = %+v", empty)
	}
	if empty.Choice.Source == nil || string(*empty.Choice.Source) != inflationSourceName || empty.Choice.Area == nil || *empty.Choice.Area != "0000" {
		t.Fatalf("index choice = %+v", empty.Choice)
	}

	setMonthly(fake, nationalSeries, "2026-01", "320.00000", "321.0", "322", "323", "324", "325")
	loadedAt := client.Now()
	if run := client.LoadInflationIndex(); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
		t.Fatalf("load = %+v", run)
	}
	ready := client.InflationIndex("2026-06", "")
	requireCoverage(t, ready, httpclient.Ready, "2026-01", "2026-06")
	if ready.RetrievedAt == nil || !ready.RetrievedAt.Equal(loadedAt) {
		t.Fatalf("retrieved_at = %v, want %v", ready.RetrievedAt, loadedAt)
	}
	requireIndexMonths(t, ready, []indexMonth{
		{"2026-06", "325.00000000", httpclient.Published},
		{"2026-07", "325.00000000", httpclient.Carried},
		{"2026-08", "325.00000000", httpclient.Carried},
		{"2026-09", "325.00000000", httpclient.Carried},
		{"2026-10", "325.00000000", httpclient.Carried},
		{"2026-11", "325.00000000", httpclient.Carried},
		{"2026-12", "325.00000000", httpclient.Carried},
	})

	client.SetTime(apptest.Timestamp("2026-12-31T12:00:00Z"))
	requireCoverage(t, client.InflationIndex("", ""), httpclient.Ready, "2026-01", "2026-06")
	client.SetTime(apptest.Timestamp("2027-01-15T12:00:00Z"))
	requireCoverage(t, client.InflationIndex("", ""), httpclient.Stale, "2026-01", "2026-06")
}

func TestInflationIndexInterpolatesInsideCoverageAndEndsCoverageAtLongGaps(t *testing.T) {
	fake := apptest.NewFakeBLS()
	client := apptest.New(t, apptest.WithFakeBLS(fake))
	client.ChooseInflationArea("S49B")
	// An older run ends at a gap of 7 months; a gap of exactly 6 months stays inside coverage.
	fake.Set(sanFranciscoSeries, "2024-01", "300")
	fake.Set(sanFranciscoSeries, "2024-08", "310")
	fake.Set(sanFranciscoSeries, "2025-02", "100.00000000")
	fake.Set(sanFranciscoSeries, "2025-06", "100.00000002")
	fake.Set(sanFranciscoSeries, "2025-12", "106")
	// Every other month, as BLS publishes metro areas.
	fake.Set(sanFranciscoSeries, "2026-02", "107.5")
	fake.Set(sanFranciscoSeries, "2026-04", "108.25")
	fake.Set(sanFranciscoSeries, "2026-06", "108")
	client.LoadInflationIndex()

	index := client.InflationIndex("", "")
	requireCoverage(t, index, httpclient.Ready, "2024-08", "2026-06")
	requireIndexMonths(t, index, []indexMonth{
		{"2024-08", "310.00000000", httpclient.Published},
		{"2024-09", "275.00000000", httpclient.Interpolated},
		{"2024-10", "240.00000000", httpclient.Interpolated},
		{"2024-11", "205.00000000", httpclient.Interpolated},
		{"2024-12", "170.00000000", httpclient.Interpolated},
		{"2025-01", "135.00000000", httpclient.Interpolated},
		{"2025-02", "100.00000000", httpclient.Published},
		// Halfway points round half to even.
		{"2025-03", "100.00000000", httpclient.Interpolated},
		{"2025-04", "100.00000001", httpclient.Interpolated},
		{"2025-05", "100.00000002", httpclient.Interpolated},
		{"2025-06", "100.00000002", httpclient.Published},
		{"2025-07", "101.00000002", httpclient.Interpolated},
		{"2025-08", "102.00000001", httpclient.Interpolated},
		{"2025-09", "103.00000001", httpclient.Interpolated},
		{"2025-10", "104.00000001", httpclient.Interpolated},
		{"2025-11", "105.00000000", httpclient.Interpolated},
		{"2025-12", "106.00000000", httpclient.Published},
		{"2026-01", "106.75000000", httpclient.Interpolated},
		{"2026-02", "107.50000000", httpclient.Published},
		{"2026-03", "107.87500000", httpclient.Interpolated},
		{"2026-04", "108.25000000", httpclient.Published},
		{"2026-05", "108.12500000", httpclient.Interpolated},
		{"2026-06", "108.00000000", httpclient.Published},
		{"2026-07", "108.00000000", httpclient.Carried},
		{"2026-08", "108.00000000", httpclient.Carried},
		{"2026-09", "108.00000000", httpclient.Carried},
		{"2026-10", "108.00000000", httpclient.Carried},
		{"2026-11", "108.00000000", httpclient.Carried},
		{"2026-12", "108.00000000", httpclient.Carried},
	})

	ranged := client.InflationIndex("2023-06", "2024-09")
	requireIndexMonths(t, ranged, []indexMonth{
		{"2024-08", "310.00000000", httpclient.Published},
		{"2024-09", "275.00000000", httpclient.Interpolated},
	})
	requireIndexMonths(t, client.InflationIndex("2027-01", "2027-03"), []indexMonth{})
	for _, params := range []httpclient.GetInflationIndexParams{
		{From: apptest.StringPtr("2026-05"), To: apptest.StringPtr("2026-04")},
		{From: apptest.StringPtr("2026-13")},
		{To: apptest.StringPtr("2026-4")},
	} {
		response, err := client.REST().GetInflationIndexWithResponse(context.Background(), &params)
		requireClientResponse(t, "reject index range", err, response.StatusCode(), http.StatusBadRequest, response.Body)
	}
}

func TestInflationIndexReadsRecordedBLSResponsesWithTheShutdownMonthInterpolated(t *testing.T) {
	fake := apptest.NewFakeBLS()
	fake.LoadRecorded(t, filepath.Join("..", "testdata", "bls", "cpi-u-2025-areas-0000-to-s35b.json"))
	fake.LoadRecorded(t, filepath.Join("..", "testdata", "bls", "cpi-u-2025-areas-s35c-to-s49g.json"))
	client := apptest.New(t, apptest.WithFakeBLS(fake), apptest.WithClock(apptest.NewFakeClock(apptest.Timestamp("2026-02-10T12:00:00Z"))))

	client.ChooseInflationArea("0000")
	client.LoadInflationIndex()
	national := client.InflationIndex("2025-09", "2025-11")
	requireCoverage(t, national, httpclient.Ready, "2025-01", "2025-12")
	requireIndexMonths(t, national, []indexMonth{
		{"2025-09", "324.80000000", httpclient.Published},
		{"2025-10", "324.46100000", httpclient.Interpolated},
		{"2025-11", "324.12200000", httpclient.Published},
	})

	client.ChooseInflationArea("S49B")
	client.LoadInflationIndex()
	sanFrancisco := client.InflationIndex("2025-07", "2026-01")
	requireCoverage(t, sanFrancisco, httpclient.Ready, "2025-02", "2025-12")
	requireIndexMonths(t, sanFrancisco, []indexMonth{
		{"2025-07", "357.22600000", httpclient.Interpolated},
		{"2025-08", "357.99200000", httpclient.Published},
		{"2025-09", "358.13600000", httpclient.Interpolated},
		{"2025-10", "358.28000000", httpclient.Interpolated},
		{"2025-11", "358.42400000", httpclient.Interpolated},
		{"2025-12", "358.56800000", httpclient.Published},
		{"2026-01", "358.56800000", httpclient.Carried},
	})
}

func TestInflationIndexKeepsEveryAreaAndReplacesRepublishedValues(t *testing.T) {
	fake := apptest.NewFakeBLS()
	client := apptest.New(t, apptest.WithFakeBLS(fake))
	setMonthly(fake, sanFranciscoSeries, "2026-04", "200", "201")
	setMonthly(fake, nationalSeries, "2026-04", "300", "301", "302")

	client.ChooseInflationArea("S49B")
	client.LoadInflationIndex()
	firstLoad := client.InflationIndex("", "2026-05")
	client.ChooseInflationArea("0000")
	if national := client.InflationIndex("", ""); national.Readiness != httpclient.NoData {
		t.Fatalf("national index before its load = %+v, want no data", national)
	}
	client.LoadInflationIndex()
	requireCoverage(t, client.InflationIndex("", ""), httpclient.Ready, "2026-04", "2026-06")

	requests := len(fake.Requests())
	client.ChooseInflationArea("S49B")
	if switchedBack := client.InflationIndex("", "2026-05"); !reflect.DeepEqual(switchedBack, firstLoad) {
		t.Fatalf("San Francisco index after switching back = %+v, want %+v", switchedBack, firstLoad)
	}
	if len(fake.Requests()) != requests {
		t.Fatalf("switching the area sent BLS requests")
	}

	fake.Set(sanFranciscoSeries, "2026-05", "201.5")
	client.AdvanceTime(time.Hour)
	reloadedAt := client.Now()
	if run := client.LoadInflationIndex(); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
		t.Fatalf("reload = %+v", run)
	}
	republished := client.InflationIndex("", "2026-05")
	requireIndexMonths(t, republished, []indexMonth{
		{"2026-04", "200.00000000", httpclient.Published},
		{"2026-05", "201.50000000", httpclient.Published},
	})
	if republished.RetrievedAt == nil || !republished.RetrievedAt.Equal(reloadedAt) {
		t.Fatalf("retrieved_at after reload = %v, want %v", republished.RetrievedAt, reloadedAt)
	}
}

func TestInflationIndexLoadCommitsTheWholeWindowOrNothing(t *testing.T) {
	fake := apptest.NewFakeBLS()
	client := apptest.New(t, apptest.WithFakeBLS(fake))
	newSpendReferences(t, client).spendOn(t, client, "2012-03-15", "10")
	client.ChooseInflationArea("0000")
	setMonthly(fake, nationalSeries, "2012-01", "230", "231")
	setMonthly(fake, nationalSeries, "2026-01", "320", "321")
	client.LoadInflationIndex()
	before := client.InflationIndex("", "")

	fake.Set(nationalSeries, "2026-01", "330")
	fake.Set(nationalSeries, "2012-01", "240")
	// A write from the first, successful request would advance the series retrieval time.
	client.AdvanceTime(time.Hour)
	fake.AnswerNext()
	fake.RespondNext(http.StatusBadGateway, "upstream unavailable")
	fake.RespondNext(http.StatusBadGateway, "upstream unavailable")
	fake.RespondNext(http.StatusBadGateway, "upstream unavailable")
	failed := client.LoadInflationIndex()
	if failed.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || failed.Error == nil || !strings.Contains(*failed.Error, "HTTP 502") {
		t.Fatalf("run with a failed second request = %+v, want failure", failed)
	}
	if after := client.InflationIndex("", ""); !reflect.DeepEqual(after, before) {
		t.Fatalf("failed run changed the index: %+v, want %+v", after, before)
	}

	fake.Set(nationalSeries, "2025-05", "abc")
	malformed := client.LoadInflationIndex()
	if malformed.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || malformed.Error == nil || !strings.Contains(*malformed.Error, "malformed") {
		t.Fatalf("run with a malformed value = %+v, want failure", malformed)
	}
	if after := client.InflationIndex("", ""); !reflect.DeepEqual(after, before) {
		t.Fatalf("malformed run changed the index: %+v, want %+v", after, before)
	}
}

func TestInflationIndexLoadWindowCoversHistoryAndTenYearsInProviderSizedRequests(t *testing.T) {
	type span struct{ start, end int }
	spans := func(requests []apptest.BLSRequest) []span {
		result := []span{}
		for _, request := range requests {
			result = append(result, span{request.StartYear, request.EndYear})
		}
		return result
	}

	t.Run("an empty ledger loads the last ten years", func(t *testing.T) {
		fake := apptest.NewFakeBLS()
		client := apptest.New(t, apptest.WithFakeBLS(fake))
		client.ChooseInflationArea("0000")
		client.LoadInflationIndex()
		requests := fake.Requests()
		if got := spans(requests); !reflect.DeepEqual(got, []span{{2017, 2026}}) {
			t.Fatalf("requested years = %v", got)
		}
		request := requests[0]
		if request.Method != http.MethodPost || request.Path != "/publicAPI/v2/timeseries/data/" || !reflect.DeepEqual(request.SeriesIDs, []string{nationalSeries}) || request.RegistrationKey != "" {
			t.Fatalf("request = %+v", request)
		}
	})

	t.Run("recent history still loads ten years", func(t *testing.T) {
		fake := apptest.NewFakeBLS()
		client := apptest.New(t, apptest.WithFakeBLS(fake))
		newSpendReferences(t, client).spendOn(t, client, "2024-06-01", "10")
		client.ChooseInflationArea("0000")
		client.LoadInflationIndex()
		if got := spans(fake.Requests()); !reflect.DeepEqual(got, []span{{2017, 2026}}) {
			t.Fatalf("requested years = %v", got)
		}
	})

	t.Run("older history starts a year before the earliest record, ten years per request without a key", func(t *testing.T) {
		fake := apptest.NewFakeBLS()
		client := apptest.New(t, apptest.WithFakeBLS(fake))
		newSpendReferences(t, client).spendOn(t, client, "2004-12-31", "10")
		client.ChooseInflationArea("0000")
		client.LoadInflationIndex()
		if got := spans(fake.Requests()); !reflect.DeepEqual(got, []span{{2003, 2012}, {2013, 2022}, {2023, 2026}}) {
			t.Fatalf("requested years = %v", got)
		}
	})

	t.Run("the window never starts before the source's first year, 1913", func(t *testing.T) {
		fake := apptest.NewFakeBLS()
		client := apptest.New(t, apptest.WithFakeBLS(fake))
		newSpendReferences(t, client).spendOn(t, client, "1900-03-01", "10")
		client.ChooseInflationArea("0000")
		client.LoadInflationIndex()
		want := []span{}
		for year := 1913; year <= 2026; year += 10 {
			want = append(want, span{year, min(year+9, 2026)})
		}
		if got := spans(fake.Requests()); !reflect.DeepEqual(got, want) {
			t.Fatalf("requested years = %v, want %v", got, want)
		}
	})

	t.Run("a registration key allows twenty years per request", func(t *testing.T) {
		const key = "bls-key-fixture"
		fake := apptest.NewFakeBLS()
		client := apptest.New(t, apptest.WithFakeBLS(fake), apptest.WithBLSRegistrationKey(key))
		newSpendReferences(t, client).spendOn(t, client, "2004-12-31", "10")
		client.ChooseInflationArea("0000")
		client.LoadInflationIndex()
		requests := fake.Requests()
		if got := spans(requests); !reflect.DeepEqual(got, []span{{2003, 2022}, {2023, 2026}}) {
			t.Fatalf("requested years = %v", got)
		}
		for _, request := range requests {
			if request.RegistrationKey != key {
				t.Fatalf("request key = %q, want the configured key", request.RegistrationKey)
			}
		}
	})
}

func TestInflationIndexProviderAnswersMapToRunOutcomes(t *testing.T) {
	newLoad := func(t *testing.T, options ...apptest.Option) (*apptest.Client, *apptest.FakeBLS) {
		fake := apptest.NewFakeBLS()
		client := apptest.New(t, append([]apptest.Option{apptest.WithFakeBLS(fake)}, options...)...)
		client.ChooseInflationArea("0000")
		return client, fake
	}

	t.Run("only monthly published values are observations", func(t *testing.T) {
		client, fake := newLoad(t)
		setMonthly(fake, nationalSeries, "2026-02", "-", "310", "-", "312")
		fake.SetPeriod(nationalSeries, 2025, "M13", "305")
		fake.SetPeriod(nationalSeries, 2026, "S01", "303")
		fake.SetPeriod(nationalSeries, 2025, "S02", "307")
		if run := client.LoadInflationIndex(); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
			t.Fatalf("load = %+v", run)
		}
		index := client.InflationIndex("", "2026-05")
		requireCoverage(t, index, httpclient.Ready, "2026-03", "2026-05")
		requireIndexMonths(t, index, []indexMonth{
			{"2026-03", "310.00000000", httpclient.Published},
			{"2026-04", "311.00000000", httpclient.Interpolated},
			{"2026-05", "312.00000000", httpclient.Published},
		})
	})

	t.Run("a malformed or missing period fails the run and keeps the index", func(t *testing.T) {
		for _, period := range []string{"M1", "", "M00", "Q01"} {
			client, fake := newLoad(t)
			setMonthly(fake, nationalSeries, "2026-03", "320", "321")
			client.LoadInflationIndex()
			before := client.InflationIndex("", "")
			fake.SetPeriod(nationalSeries, 2026, period, "322")
			run := client.LoadInflationIndex()
			if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || run.Error == nil || !strings.Contains(*run.Error, "malformed") {
				t.Fatalf("load with period %q = %+v, want a malformed-response failure", period, run)
			}
			if after := client.InflationIndex("", ""); !reflect.DeepEqual(after, before) {
				t.Fatalf("load with period %q changed the index: %+v, want %+v", period, after, before)
			}
		}
	})

	t.Run("an answer for another series fails the run and keeps the index", func(t *testing.T) {
		client, fake := newLoad(t)
		setMonthly(fake, nationalSeries, "2026-03", "320", "321")
		client.LoadInflationIndex()
		before := client.InflationIndex("", "")
		client.AdvanceTime(time.Hour)
		fake.RespondNext(http.StatusOK, `{"status":"REQUEST_SUCCEEDED","message":[],"Results":{"series":[{"seriesID":"`+sanFranciscoSeries+`","data":[`+
			`{"year":"2026","period":"M05","value":"400.0","footnotes":[{}]},{"year":"2026","period":"M04","value":"399.0","footnotes":[{}]}]}]}}`)
		run := client.LoadInflationIndex()
		if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || run.Error == nil || !strings.Contains(*run.Error, sanFranciscoSeries) {
			t.Fatalf("load answered with another series = %+v, want failure", run)
		}
		if after := client.InflationIndex("", ""); !reflect.DeepEqual(after, before) {
			t.Fatalf("load answered with another series changed the index: %+v, want %+v", after, before)
		}
	})

	t.Run("a present series without data is a normal answer", func(t *testing.T) {
		client, fake := newLoad(t)
		if run := client.LoadInflationIndex(); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
			t.Fatalf("load of a series without data = %+v, want success", run)
		}
		if requests := len(fake.Requests()); requests != 1 {
			t.Fatalf("requests = %d", requests)
		}
		if index := client.InflationIndex("", ""); index.Readiness != httpclient.NoData {
			t.Fatalf("index after loading a series without data = %+v", index)
		}
	})

	t.Run("a value that is not positive fails the run and keeps the index", func(t *testing.T) {
		for _, value := range []string{"0", "0.000", "-1.5"} {
			client, fake := newLoad(t)
			setMonthly(fake, nationalSeries, "2026-03", "320", "321")
			client.LoadInflationIndex()
			before := client.InflationIndex("", "")
			client.AdvanceTime(time.Hour)
			fake.Set(nationalSeries, "2026-05", value)
			run := client.LoadInflationIndex()
			if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || run.Error == nil || !strings.Contains(*run.Error, "not positive") {
				t.Fatalf("load with value %q = %+v, want a failure", value, run)
			}
			if after := client.InflationIndex("", ""); !reflect.DeepEqual(after, before) {
				t.Fatalf("load with value %q changed the index: %+v, want %+v", value, after, before)
			}
		}
	})

	t.Run("a field outside the shape BLS returns fails the run and keeps the index", func(t *testing.T) {
		quote := func(value string) string {
			encoded, err := json.Marshal(value)
			if err != nil {
				t.Fatalf("encode %q: %v", value, err)
			}
			return string(encoded)
		}
		notices := func(notice string) string {
			list := []string{}
			for year := 2017; year <= 2024; year++ {
				list = append(list, quote(fmt.Sprintf("No Data Available for Series %s Year: %d", nationalSeries, year)))
			}
			return "[" + strings.Join(append(list, notice), ",") + "]"
		}
		standardNotice := quote("No Data Available for Series " + nationalSeries + " Year: 2025")
		answer := func(status, notice, seriesID, year, period, value string) string {
			return `{"status":` + status + `,"message":` + notices(notice) + `,"Results":{"series":[{"seriesID":` + seriesID +
				`,"data":[{"year":` + year + `,"period":` + period + `,"value":` + value + `,"footnotes":[{}]}]}]}}`
		}
		valid := func(field string, raw string) string {
			parts := map[string]string{
				"status": quote("REQUEST_SUCCEEDED"), "notice": standardNotice, "series": quote(nationalSeries),
				"year": quote("2026"), "period": quote("M04"), "value": quote("322.0"),
			}
			parts[field] = raw
			return answer(parts["status"], parts["notice"], parts["series"], parts["year"], parts["period"], parts["value"])
		}
		cases := map[string]string{}
		for _, period := range []string{"M+1", "M+01", "M-1", "M 1", " M04", "M04 ", "m04", "M4", "M004", "M0x4", "M0_4", "M0٤", "M４", "MO4"} {
			cases["period "+quote(period)] = valid("period", quote(period))
		}
		for _, year := range []string{"+2026", "+026", " 2026", "2026 ", "２０２６", "202٦", "2_026", "0x7EA", "2.026e3", ""} {
			cases["year "+quote(year)] = valid("year", quote(year))
		}
		for _, value := range []string{"+322", " 322", "322 ", "3.22e2", "322e0", "inf", "Inf", "NaN", "0x142", "3_22", "", ".5", "322.", "３２２", "32٢", "1.123456789"} {
			cases["value "+quote(value)] = valid("value", quote(value))
		}
		for _, seriesID := range []string{"cuur0000sa0", " " + nationalSeries, nationalSeries + " ", ""} {
			cases["series "+quote(seriesID)] = valid("series", quote(seriesID))
		}
		for _, notice := range []string{
			"No Data Available for Series " + nationalSeries + " Year: +202",
			"No Data Available for Series " + nationalSeries + " Year: ２０２５",
			" No Data Available for Series " + nationalSeries + " Year: 2025",
			"no data available for series " + nationalSeries + " year: 2025",
			"No Data Available for Series " + nationalSeries + " Year: 2025 ",
		} {
			cases["notice "+quote(notice)] = valid("notice", quote(notice))
		}
		for field, raw := range map[string]string{"year": "2026", "period": "4", "value": "322.0", "series": "0", "status": "1", "notice": "2025"} {
			cases[field+" as a JSON number"] = valid(field, raw)
		}
		for _, status := range []string{"request_succeeded", " REQUEST_SUCCEEDED", ""} {
			cases["status "+quote(status)] = valid("status", quote(status))
		}
		for name, body := range cases {
			t.Run(name, func(t *testing.T) {
				client, fake := newLoad(t)
				setMonthly(fake, nationalSeries, "2026-03", "320", "321")
				client.LoadInflationIndex()
				before := client.InflationIndex("", "")
				client.AdvanceTime(time.Hour)
				fake.RespondNext(http.StatusOK, body)
				run := client.LoadInflationIndex()
				if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || run.Error == nil || len(fake.Requests()) != 2 {
					t.Fatalf("load answered with %s = %+v, want a failure without retry", name, run)
				}
				if !strings.HasPrefix(name, "status ") && !strings.Contains(*run.Error, "malformed") {
					t.Fatalf("load answered with %s failed with %q, want a malformed answer", name, *run.Error)
				}
				if after := client.InflationIndex("", ""); !reflect.DeepEqual(after, before) {
					t.Fatalf("load answered with %s changed the index: %+v, want %+v", name, after, before)
				}
			})
		}
		// The unmodified answer is accepted, so every case above fails only because of its one field.
		client, fake := newLoad(t)
		fake.RespondNext(http.StatusOK, valid("value", quote("322.0")))
		if run := client.LoadInflationIndex(); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
			t.Fatalf("load answered with the unmodified answer = %+v, want success", run)
		}
	})

	t.Run("a month sent twice fails the run and keeps the index", func(t *testing.T) {
		client, fake := newLoad(t)
		setMonthly(fake, nationalSeries, "2026-03", "320", "321")
		client.LoadInflationIndex()
		before := client.InflationIndex("", "")
		client.AdvanceTime(time.Hour)
		notices := []string{}
		for year := 2017; year <= 2025; year++ {
			notices = append(notices, fmt.Sprintf(`"No Data Available for Series %s Year: %d"`, nationalSeries, year))
		}
		fake.RespondNext(http.StatusOK, `{"status":"REQUEST_SUCCEEDED","message":[`+strings.Join(notices, ",")+`],"Results":{"series":[{"seriesID":"`+nationalSeries+`","data":[`+
			`{"year":"2026","period":"M04","value":"322.0","footnotes":[{}]},{"year":"2026","period":"M04","value":"323.0","footnotes":[{}]}]}]}}`)
		run := client.LoadInflationIndex()
		if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || run.Error == nil || !strings.Contains(*run.Error, "repeated") {
			t.Fatalf("load with a month sent twice = %+v, want a failure", run)
		}
		if after := client.InflationIndex("", ""); !reflect.DeepEqual(after, before) {
			t.Fatalf("load with a month sent twice changed the index: %+v, want %+v", after, before)
		}
	})

	t.Run("a successful answer that is not the complete answer fails the run and keeps the index", func(t *testing.T) {
		noData := func(series string, years ...int) string {
			notices := []string{}
			for _, year := range years {
				notices = append(notices, fmt.Sprintf(`"No Data Available for Series %s Year: %d"`, series, year))
			}
			return "[" + strings.Join(notices, ",") + "]"
		}
		series := func(id string, rows string) string {
			return `{"seriesID":"` + id + `","data":[` + rows + `]}`
		}
		answer := func(messages string, results string) string {
			return `{"status":"REQUEST_SUCCEEDED","message":` + messages + `,"Results":` + results + `}`
		}
		row := func(year int, period string) string {
			return fmt.Sprintf(`{"year":"%d","period":"%s","value":"330.0","footnotes":[{}]}`, year, period)
		}
		allYears := []int{2017, 2018, 2019, 2020, 2021, 2022, 2023, 2024, 2025}
		for name, body := range map[string]string{
			"no results":              `{"status":"REQUEST_SUCCEEDED"}`,
			"no series":               answer(noData(nationalSeries, allYears...), `{"series":[]}`),
			"an extra series":         answer(noData(nationalSeries, allYears...), `{"series":[`+series(nationalSeries, row(2026, "M04"))+`,`+series(sanFranciscoSeries, "")+`]}`),
			"a missing year":          answer(noData(nationalSeries, 2017, 2018, 2019, 2020, 2021, 2022, 2023, 2024), `{"series":[`+series(nationalSeries, row(2026, "M04"))+`]}`),
			"a truncated range":       answer(`["Year range has been reduced to the system-allowed limit of 10 years."]`, `{"series":[`+series(nationalSeries, "")+`]}`),
			"a notice for a far year": answer(noData(nationalSeries, append(allYears, 2030)...), `{"series":[`+series(nationalSeries, row(2026, "M04"))+`]}`),
			"a row for a far year":    answer(noData(nationalSeries, allYears...), `{"series":[`+series(nationalSeries, row(2026, "M04")+","+row(2030, "M01"))+`]}`),
		} {
			t.Run(name, func(t *testing.T) {
				client, fake := newLoad(t)
				setMonthly(fake, nationalSeries, "2026-03", "320", "321")
				client.LoadInflationIndex()
				before := client.InflationIndex("", "")
				client.AdvanceTime(time.Hour)
				fake.RespondNext(http.StatusOK, body)
				run := client.LoadInflationIndex()
				if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || run.Error == nil || !strings.Contains(*run.Error, "malformed") {
					t.Fatalf("load answered with %s = %+v, want a malformed-response failure", name, run)
				}
				if after := client.InflationIndex("", ""); !reflect.DeepEqual(after, before) {
					t.Fatalf("load answered with %s changed the index: %+v, want %+v", name, after, before)
				}
			})
		}
	})

	t.Run("the HTTP outcome decides retries and a BLS body only refines quota and key failures", func(t *testing.T) {
		const (
			timedOut   = `{"status":"REQUEST_NOT_PROCESSED","message":["Request timed out"],"Results":{}}`
			failed     = `{"status":"REQUEST_FAILED","message":["Internal error"],"Results":{}}`
			threshold  = `{"status":"REQUEST_NOT_PROCESSED","message":["daily threshold for total number of requests reached"],"Results":{}}`
			invalidKey = `{"status":"REQUEST_NOT_PROCESSED","message":["The key provided by the User is invalid."],"Results":{}}`
			succeeded  = `{"status":"REQUEST_SUCCEEDED","message":[],"Results":{"series":[]}}`
			// An unrecognized status and wording must still reach the run error verbatim.
			unrecognized     = `{"status":"REQUEST_DEFERRED","message":["Series queued for review","Try again tomorrow"],"Results":{}}`
			unrecognizedText = "BLS REQUEST_DEFERRED: Series queued for review; Try again tomorrow"
			failedText       = "BLS REQUEST_FAILED: Internal error"
			thresholdText    = "BLS REQUEST_NOT_PROCESSED: daily threshold for total number of requests reached"
			invalidKeyText   = "BLS REQUEST_NOT_PROCESSED: The key provided by the User is invalid."
		)
		for _, testCase := range []struct {
			name   string
			status int
			body   string
			retry  bool
			error  string
			// text is the BLS status and message the run error must carry as returned.
			text string
		}{
			{name: "408 with a BLS error", status: http.StatusRequestTimeout, body: timedOut, retry: true},
			{name: "408 with a BLS success", status: http.StatusRequestTimeout, body: succeeded, retry: true},
			{name: "408 without a body", status: http.StatusRequestTimeout, retry: true},
			{name: "503 with a BLS error", status: http.StatusServiceUnavailable, body: failed, retry: true},
			{name: "503 with a key message", status: http.StatusServiceUnavailable, body: invalidKey, retry: true},
			{name: "500 with a non-JSON body", status: http.StatusInternalServerError, body: "<html>busy</html>", retry: true},
			{name: "503 with a spent quota", status: http.StatusServiceUnavailable, body: threshold, error: "quota exhausted", text: thresholdText},
			{name: "408 with a spent quota", status: http.StatusRequestTimeout, body: threshold, error: "quota exhausted", text: thresholdText},
			{name: "429 without a body", status: http.StatusTooManyRequests, error: "quota exhausted"},
			{name: "429 with a BLS error", status: http.StatusTooManyRequests, body: failed, error: "quota exhausted", text: failedText},
			{name: "401 with a key message", status: http.StatusUnauthorized, body: invalidKey, error: "authentication failed", text: invalidKeyText},
			{name: "403 without a body", status: http.StatusForbidden, error: "authentication failed"},
			{name: "400 with a key message", status: http.StatusBadRequest, body: invalidKey, error: "authentication failed", text: invalidKeyText},
			{name: "404 with a BLS error", status: http.StatusNotFound, body: failed, error: "rejected the request", text: failedText},
			{name: "400 with a BLS success", status: http.StatusBadRequest, body: succeeded, error: "rejected the request"},
			{name: "200 with a BLS error", status: http.StatusOK, body: failed, error: "rejected the request", text: failedText},
			{name: "200 with an unrecognized status", status: http.StatusOK, body: unrecognized, error: "rejected the request", text: unrecognizedText},
			{name: "200 with a key message", status: http.StatusOK, body: invalidKey, error: "authentication failed", text: invalidKeyText},
			{name: "200 with a spent quota", status: http.StatusOK, body: threshold, error: "quota exhausted", text: thresholdText},
			{name: "200 with a non-JSON body", status: http.StatusOK, body: "<html>maintenance</html>", error: "malformed"},
			{name: "200 without a status", status: http.StatusOK, body: `{"Results":{}}`, error: "malformed"},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				client, fake := newLoad(t)
				setMonthly(fake, nationalSeries, "2026-03", "320")
				fake.RespondNext(testCase.status, testCase.body)
				run := client.LoadInflationIndex()
				requests := len(fake.Requests())
				if testCase.retry {
					if run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded || requests != 2 {
						t.Fatalf("run = %+v after %d requests, want a retried success", run, requests)
					}
					return
				}
				if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || run.Error == nil || !strings.Contains(*run.Error, testCase.error) || requests != 1 {
					t.Fatalf("run = %+v after %d requests, want one request failing with %q", run, requests, testCase.error)
				}
				if !strings.Contains(*run.Error, testCase.text) {
					t.Fatalf("run error %q lacks the BLS answer %q", *run.Error, testCase.text)
				}
				if status := client.InflationIndexLoadingStatus(); status.LastError == nil || *status.LastError != *run.Error {
					t.Fatalf("status last_error = %v, want the run error %q", status.LastError, *run.Error)
				}
			})
		}
	})

	t.Run("a timeout that outlasts the retries fails with the BLS answer", func(t *testing.T) {
		client, fake := newLoad(t)
		for range 3 {
			fake.RespondNext(http.StatusRequestTimeout, `{"status":"REQUEST_NOT_PROCESSED","message":["Request timed out"],"Results":{}}`)
		}
		run := client.LoadInflationIndex()
		if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || run.Error == nil ||
			!strings.Contains(*run.Error, "unavailable") || !strings.Contains(*run.Error, "BLS REQUEST_NOT_PROCESSED: Request timed out") || len(fake.Requests()) != 3 {
			t.Fatalf("run = %+v after %d requests, want three attempts failing with the BLS answer", run, len(fake.Requests()))
		}
	})

	t.Run("outages are retried", func(t *testing.T) {
		client, fake := newLoad(t)
		setMonthly(fake, nationalSeries, "2026-03", "320")
		fake.FailNext("connection refused")
		fake.RespondNext(http.StatusServiceUnavailable, "")
		if run := client.LoadInflationIndex(); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
			t.Fatalf("load after two outages = %+v, want success", run)
		}
		if requests := len(fake.Requests()); requests != 3 {
			t.Fatalf("requests = %d, want two retries", requests)
		}
		requireCoverage(t, client.InflationIndex("", ""), httpclient.Ready, "2026-03", "2026-03")
	})

	t.Run("a spent quota is not retried", func(t *testing.T) {
		client, fake := newLoad(t)
		fake.RejectNext("REQUEST_NOT_PROCESSED", "Request could not be serviced, as the daily threshold for total number of requests allocated to the user has been reached.")
		run := client.LoadInflationIndex()
		if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || run.Error == nil || !strings.Contains(*run.Error, "quota exhausted") {
			t.Fatalf("load with a spent quota = %+v", run)
		}
		if requests := len(fake.Requests()); requests != 1 {
			t.Fatalf("requests = %d, want no retry", requests)
		}
	})

	t.Run("a non-success status fails with or without HTTP success", func(t *testing.T) {
		client, fake := newLoad(t)
		fake.RejectNext("REQUEST_FAILED", "Invalid parameters")
		run := client.LoadInflationIndex()
		if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || run.Error == nil || !strings.Contains(*run.Error, "REQUEST_FAILED") {
			t.Fatalf("load with a failed status = %+v", run)
		}
		fake.RespondNext(http.StatusTooManyRequests, `{"status":"REQUEST_NOT_PROCESSED","message":["daily threshold reached"]}`)
		run = client.LoadInflationIndex()
		if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || run.Error == nil || !strings.Contains(*run.Error, "quota exhausted") {
			t.Fatalf("load with a quota status and HTTP 429 = %+v", run)
		}
		if index := client.InflationIndex("", ""); index.Readiness != httpclient.NoData {
			t.Fatalf("index after failed loads = %+v", index)
		}
	})

	t.Run("the registration key never appears in errors or settings", func(t *testing.T) {
		const key = "bls-secret-fixture"
		client, fake := newLoad(t, apptest.WithBLSRegistrationKey(key))
		fake.RejectNext("REQUEST_NOT_PROCESSED", fmt.Sprintf("The key %s provided by the User is invalid.", key))
		run := client.LoadInflationIndex()
		if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || run.Error == nil || !strings.Contains(*run.Error, "authentication failed") {
			t.Fatalf("load with a rejected key = %+v", run)
		}
		status := client.InflationIndexLoadingStatus()
		settings, err := client.REST().GetSettingsWithResponse(context.Background())
		requireSettingsResponse(t, err, settings.StatusCode(), settings.Body)
		for _, text := range []string{*run.Error, *status.LastError, string(settings.Body)} {
			if strings.Contains(text, key) {
				t.Fatalf("registration key leaked into %q", text)
			}
		}
		if strings.Contains(string(settings.Body), "MINA_BLS_REGISTRATION_KEY") {
			t.Fatalf("settings mention the registration key")
		}
	})
}
