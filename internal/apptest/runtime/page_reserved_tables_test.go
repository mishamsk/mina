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

// newContributionLedger has a refund and a clawback in June, two stored USD amounts whose sign is not their record's own
// and an unconverted purchase in July, and in August a transfer beside a cancelled, a deleted and an expected purchase.
func newContributionLedger(t *testing.T) (*apptest.Client, *semanticFixture) {
	t.Helper()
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
	return client, f
}

func TestPageSQLRecordsSumLikeFlowReports(t *testing.T) {
	client, _ := newContributionLedger(t)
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
