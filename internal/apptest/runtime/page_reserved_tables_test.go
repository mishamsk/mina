package runtime_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
	"github.com/oapi-codegen/nullable"
)

func TestPageSQLRecordsSumLikeFlowReports(t *testing.T) {
	client := newSharedClient(t, apptest.WithClock(apptest.NewFakeClock(time.Date(2026, time.August, 15, 12, 0, 0, 0, time.UTC))))
	f := newSemanticFixture(t, client)
	usd := func(entry httpclient.CreateJournalRecordRequest, amountUSD string) httpclient.CreateJournalRecordRequest {
		entry.AmountUsd = &amountUSD
		return entry
	}
	spend := func(date, amount string) httpclient.Transaction {
		return createOverviewTransaction(t, client, date, balanceRecord(f.checking.AccountId, "USD", negate(amount)), record(f.supermarket.AccountId, f.groceries.CategoryId, "USD", amount))
	}
	pay := func(date, amount string) httpclient.Transaction {
		return createOverviewTransaction(t, client, date, balanceRecord(f.checking.AccountId, "USD", amount), record(f.employer.AccountId, f.salary.CategoryId, "USD", negate(amount)))
	}
	spend("2026-06-01", "54.10")
	spend("2026-06-20", "-4.10")
	pay("2026-06-15", "1000")
	pay("2026-06-30", "-100")
	createOverviewTransaction(t, client, "2026-07-05", balanceRecord(f.checking.AccountId, "USD", "-10"), usd(record(f.supermarket.AccountId, f.groceries.CategoryId, "USD", "10"), "-10"))
	createOverviewTransaction(t, client, "2026-07-06", balanceRecord(f.checking.AccountId, "USD", "200"), usd(record(f.employer.AccountId, f.salary.CategoryId, "USD", "-200"), "200"))
	createOverviewTransaction(t, client, "2026-07-07", balanceRecord(f.cashEUR.AccountId, "EUR", "-25"), record(f.supermarket.AccountId, f.groceries.CategoryId, "EUR", "25"))
	spend("2026-08-01", "1")
	createOverviewTransaction(t, client, "2026-08-02", balanceRecord(f.checking.AccountId, "USD", "-300"), balanceRecord(f.savings.AccountId, "USD", "300"))
	pending := balanceRecord(f.checking.AccountId, "USD", "-70")
	pending.Settlement = apptest.PendingSettlement()
	dropped := createOverviewTransaction(t, client, "2026-08-03", pending, record(f.supermarket.AccountId, f.groceries.CategoryId, "USD", "70"))
	cancelled, err := client.REST().CancelTransactionWithResponse(t.Context(), dropped.TransactionId)
	requireClientResponse(t, "cancel", err, cancelled.StatusCode(), http.StatusOK, cancelled.Body)
	deleted, err := client.REST().DeleteTransactionWithResponse(t.Context(), spend("2026-08-04", "33").TransactionId)
	requireClientResponse(t, "delete", err, deleted.StatusCode(), http.StatusNoContent, deleted.Body)
	createRecurringDefinition(t, client, httpclient.RecurringDefinitionWriteRequest{
		Fqn: "Monthly:Box", ScheduleRule: intervalRule(1, "MONTH"), AnchorDate: apptest.Date("2026-08-05"),
		Records: &[]httpclient.RecurringDefinitionRecordRequest{
			{AccountId: &f.checking.AccountId, Currency: ptrTo("USD"), Amount: ptrTo("-900")},
			{AccountId: &f.supermarket.AccountId, Currency: ptrTo("USD"), Amount: ptrTo("900"), CategoryId: nullable.NewNullableWithValue(f.groceries.CategoryId)},
		},
	})
	runRecurringCatchUp(t, client)
	for lifecycle, want := range map[string]int64{"active": 9, "expected": 1, "cancelled": 1} {
		listed, err := client.REST().ListTransactionsWithResponse(t.Context(), &httpclient.ListTransactionsParams{Filter: ptrTo("lifecycle:" + lifecycle)})
		requireClientResponse(t, "list "+lifecycle, err, listed.StatusCode(), http.StatusOK, listed.Body)
		if listed.JSON200.TotalCount != want {
			t.Fatalf("%s transactions = %d, want %d", lifecycle, listed.JSON200.TotalCount, want)
		}
	}

	requireSQLRows(t, client, "SELECT strftime(date, '%Y-%m'), sum(net_spend), sum(net_income), count(*) FROM records WHERE role <> 'balance' GROUP BY 1 ORDER BY 1",
		"2026-06 50.00000000 900.00000000 4 / 2026-07 10.00000000 200.00000000 3 / 2026-08 1.00000000 NULL 1")
	requireSQLRows(t, client, "SELECT role, currency, amount, amount_usd, net_spend, net_income FROM records WHERE date BETWEEN DATE '2026-07-01' AND DATE '2026-07-31' AND role <> 'balance' ORDER BY date",
		"expense USD 10.00000000 -10.00000000 10.00000000 NULL / income USD -200.00000000 200.00000000 NULL 200.00000000 / expense EUR 25.00000000 NULL NULL NULL")
	for intent, column := range map[httpclient.CategoryEconomicIntent]string{httpclient.CategoryEconomicIntentExpense: "net_spend", httpclient.CategoryEconomicIntentIncome: "net_income"} {
		report := getHouseholdFlowReportWithParams(t, client, &httpclient.GetHouseholdFlowReportParams{EconomicIntent: &intent, PeriodCount: ptrTo(3)})
		months := []string{}
		for _, period := range report.Periods {
			amount := "0.00000000"
			for _, group := range period.BarGroupTotals {
				amount = amountText(group.AmountUsd)
			}
			months = append(months, period.Label+" "+amount)
		}
		requireSQLRows(t, client, fmt.Sprintf("SELECT strftime(m.month, '%%Y-%%m'), coalesce(sum(r.%s), 0.00000000) FROM generate_series(DATE '2026-06-01', DATE '2026-08-01', INTERVAL 1 MONTH) AS m(month) LEFT JOIN records r ON date_trunc('month', r.date) = m.month GROUP BY 1 ORDER BY 1", column), strings.Join(months, " / "))
	}
}

func TestPageSQLRecordsCarryNames(t *testing.T) {
	client := newSharedClient(t)
	f := newSemanticFixture(t, client)
	avery := client.Scenario().Member("Avery")
	trip, gift := client.Scenario().Tag("Trips:Coast"), client.Scenario().Tag("Gifts")
	bought := withOverviewTags(record(f.supermarket.AccountId, f.groceries.CategoryId, "USD", "20"), trip.TagId, gift.TagId)
	bought.Memo, bought.MemberId = ptrTo("Picnic"), &avery.MemberId
	created := createOverviewTransaction(t, client, "2026-05-04", balanceRecord(f.checking.AccountId, "USD", "-20"), bought)
	requireSQLRows(t, client, "SELECT date, role, account, category, member, memo, currency, amount, length(tags) FROM records ORDER BY amount",
		fmt.Sprintf("2026-05-04 balance %s NULL NULL NULL USD -20.00000000 0 / 2026-05-04 expense %s %s Avery Picnic USD 20.00000000 2", f.checking.Fqn, f.supermarket.Fqn, f.groceries.Fqn))
	requireSQLRows(t, client, fmt.Sprintf("SELECT record_id = %d, transaction_id = %d, account_id = %d, category_id = %d, member_id = %d, list_contains(tag_ids, %d), list_contains(tags, 'Gifts') FROM records WHERE role = 'expense'",
		created.Records[1].RecordId, created.TransactionId, f.supermarket.AccountId, f.groceries.CategoryId, avery.MemberId, trip.TagId), "true true true true true true true")
	requireSQLRows(t, client, "SELECT t.tag, r.net_spend FROM records r, unnest(r.tags) AS t(tag)", "Trips:Coast 20.00000000 / Gifts 20.00000000")
}

func TestPageSQLReadsTheChosenPriceIndex(t *testing.T) {
	f := newCPIReportFixture(t)
	requireSQLRows(t, f.client, "SELECT count(*) FROM cpi", "0")
	f.loadNationalIndex(t)
	months := []string{}
	for _, month := range f.client.InflationIndex("", "").Months {
		months = append(months, fmt.Sprintf("%s %s %s", month.Month, month.Value, month.Kind))
	}
	if len(months) == 0 {
		t.Fatal("the index read serves no months")
	}
	requireSQLRows(t, f.client, "SELECT strftime(month, '%Y-%m'), index_value, kind FROM cpi ORDER BY month", strings.Join(months, " / "))
	response := previewVariables(t, f.client, `[{"id":"base","kind":"value","label":"Base","type":"date","value":"2025-12-01"}]`,
		"SELECT c.index_value, (SELECT count(*) FROM records) FROM cpi c WHERE c.month = $base")
	requireClientResponse(t, "cpi beside records and a value", nil, response.StatusCode(), http.StatusOK, response.Body)
	if got := sqlRows(response.JSON200.Rows); got != "100.00000000 0" {
		t.Fatalf("base index = %q", got)
	}
}

func TestPageSQLReservedTablesCannotBeReplaced(t *testing.T) {
	client := newSharedClient(t)
	for _, query := range []string{
		"WITH records AS (SELECT 1 AS n) SELECT n FROM records",
		"WITH Records AS (SELECT 1 AS n) SELECT 1",
		"SELECT * FROM (WITH records AS (SELECT 1 AS n) SELECT n FROM records)",
	} {
		requireSQLRefusal(t, client, query, "CTE records has the name of a reserved table; rename the CTE")
	}
	requireSQLRefusal(t, client, "WITH unused AS (WITH cpi AS (SELECT 1) SELECT 1) SELECT 1", "CTE cpi has the name of a reserved table; rename the CTE")
	requireSQLRows(t, client, "WITH account AS (SELECT 7 AS n) SELECT n, (SELECT count(*) FROM records) FROM account", "7 0")
	requireSQLRefusal(t, client, "SELECT _half_even(1)", "unsupported function _half_even")
	requireSQLRefusal(t, client, "SELECT $øcpi_source FROM cpi", "unknown $ name")
}

func TestPageSQLAggregatesExactly(t *testing.T) {
	client := newSharedClient(t)
	rows := func(values ...string) string {
		return "(SELECT CAST(" + strings.Join(values, " AS DECIMAL(18,8)) AS v UNION ALL SELECT CAST(") + " AS DECIMAL(18,8)) AS v)"
	}
	for _, tc := range []struct{ query, want string }{
		{"SELECT string_agg(s, ', ' ORDER BY s DESC), greatest(1, 3, 2), least(DATE '2026-02-01', DATE '2026-01-31'), date_diff('month', DATE '2025-11-30', DATE '2026-02-01') FROM (SELECT 'a' AS s UNION ALL SELECT 'b')", "b, a 3 2026-01-31 3"},
		{"SELECT median(i), quantile_cont(i, 0.25), quantile_cont(i, 0), quantile_cont(i, 1), quantile_cont(i, 0.9) FROM range(1, 5) r(i)", "2.50000000 1.75000000 1.00000000 4.00000000 3.70000000"},
		{"SELECT quantile_cont(i, 3 / 10), quantile_cont(i, CAST(1.0 / 3 AS DECIMAL(9,8))) FROM range(1, 5) r(i)", "1.90000000 1.99999999"},
		{"SELECT median(v) FROM " + rows("0.00000001", "0.00000002"), "0.00000002"},
		{"SELECT median(v) FROM " + rows("0.00000002", "0.00000003"), "0.00000002"},
		{"SELECT median(v) FROM " + rows("-0.00000001", "-0.00000002"), "-0.00000002"},
		{"SELECT median(v), quantile_cont(v, 0.25) FROM " + rows("-3", "1"), "-1.00000000 -2.00000000"},
		{"SELECT median(v) FROM " + rows("90071992.54740993"), "90071992.54740993"},
		{"SELECT median(v) FROM " + rows("90071992.54740993", "90071992.54740995"), "90071992.54740994"},
		{"SELECT median(v), quantile_cont(v, 0.99999999) FROM " + rows("9999999999.99999999", "-9999999999.99999999"), "0.00000000 9999999799.99999999"},
		{"SELECT median(v) FROM " + rows("NULL", "2", "NULL", "4"), "3.00000000"},
		{"SELECT median(v), count(*) FROM " + rows("1") + " WHERE v > 1", "NULL 0"},
		{"SELECT i % 2, median(i), max(i) FROM range(6) r(i) GROUP BY 1 HAVING median(i) > 1 ORDER BY median(i) DESC", "1 3.00000000 5 / 0 2.00000000 4"},
		{"WITH totals AS (SELECT i % 3 AS q, sum(i) AS items FROM range(9) r(i) GROUP BY 1) SELECT median(items), quantile_cont(q, 0.5) FROM totals", "12.00000000 1.00000000"},
	} {
		requireSQLRows(t, client, tc.query, tc.want)
	}
	for _, query := range []string{"SELECT median(i) OVER () FROM range(3) r(i)", "SELECT median(i) FILTER (WHERE i > 1) FROM range(3) r(i)", "SELECT median(DISTINCT i) FROM range(3) r(i)"} {
		requireSQLRefusal(t, client, query, "median takes no OVER, FILTER, DISTINCT or ORDER BY; pick its rows in a subquery")
	}
	for _, fraction := range []string{"1.5", "50", "1.0 / 3", "0.333333333", "'0.333333333'", "NULL", "max(i) / 7"} {
		requireSQLRefusal(t, client, "SELECT quantile_cont(i, "+fraction+") FROM range(3) r(i)", "quantile_cont takes a fraction from 0 to 1 with at most 8 decimals; round it with CAST(x AS DECIMAL(9,8))")
	}
	requireSQLRefusal(t, client, "SELECT quantile_disc(i, 0.5) FROM range(3) r(i)", "unsupported function quantile_disc")
	response := previewVariables(t, client, pageVariables, "SELECT quantile_cont(i, CAST($rate AS DECIMAL(18,8))) FROM range(101) r(i)")
	requireClientResponse(t, "quantile by variable", nil, response.StatusCode(), http.StatusOK, response.Body)
	if got := sqlRows(response.JSON200.Rows); got != "3.00000000" {
		t.Fatalf("quantile by variable = %q", got)
	}
}
