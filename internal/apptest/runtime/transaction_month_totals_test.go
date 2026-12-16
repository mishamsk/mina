package runtime_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestTransactionMonthTotalsBoundary(t *testing.T) {
	client := newSharedClient(t)
	fixture := newClassificationFixture(t, client)
	scenario := client.Scenario()

	createMonthTotalsTransaction(t, client, "2024-06-03",
		balanceRecord(fixture.checking.AccountId, "USD", "-100.00"),
		record(fixture.merchant.AccountId, fixture.expenseCategory.CategoryId, "USD", "100.00"),
	)
	createMonthTotalsTransaction(t, client, "2024-06-04",
		balanceRecord(fixture.checking.AccountId, "USD", "-5.00"),
		record(fixture.feeProvider.AccountId, fixture.feeCategory.CategoryId, "USD", "5.00"),
	)
	createMonthTotalsTransaction(t, client, "2024-06-05",
		balanceRecord(fixture.checking.AccountId, "USD", "20.00"),
		record(fixture.merchant.AccountId, fixture.refundCategory.CategoryId, "USD", "-20.00"),
	)
	createMonthTotalsTransaction(t, client, "2024-06-06",
		balanceRecord(fixture.checking.AccountId, "USD", "200.00"),
		record(fixture.employer.AccountId, fixture.incomeCategory.CategoryId, "USD", "-200.00"),
	)
	createMonthTotalsTransaction(t, client, "2024-06-06",
		balanceRecord(fixture.checking.AccountId, "USD", "-50.00"),
		record(fixture.employer.AccountId, fixture.incomeCategory.CategoryId, "USD", "50.00"),
	)
	createMonthTotalsTransaction(t, client, "2024-06-07",
		balanceRecord(fixture.checking.AccountId, "USD", "-50.00"),
		balanceRecord(fixture.savings.AccountId, "USD", "50.00"),
	)
	createMonthTotalsTransaction(t, client, "2024-06-08",
		balanceRecord(fixture.checking.AccountId, "USD", "-110.00"),
		semanticRecordWithoutSettlement(fixture.exchangeProvider.AccountId, "110.00", "USD", nil),
		semanticRecordWithoutSettlement(fixture.exchangeProvider.AccountId, "-100.00", "EUR", nil),
		balanceRecord(fixture.cashEUR.AccountId, "EUR", "100.00"),
	)
	createMonthTotalsTransaction(t, client, "2024-06-08",
		balanceRecord(fixture.checking.AccountId, "USD", "-26.00"),
		balanceRecord(fixture.savings.AccountId, "USD", "25.00"),
		record(fixture.feeProvider.AccountId, fixture.feeCategory.CategoryId, "USD", "1.00"),
	)

	createExchangeRate(t, client, "USD", "EUR", "1.10000000", "2024-06-09T00:00:00Z")
	createMonthTotalsTransaction(t, client, "2024-06-09",
		balanceRecord(fixture.cashEUR.AccountId, "EUR", "-11.00"),
		record(fixture.merchant.AccountId, fixture.expenseCategory.CategoryId, "EUR", "11.00"),
	)

	cryptoCash := scenario.AccountWithCurrency("crypto:MonthTotals:BTC", "C::BTC")
	cryptoMerchant := scenario.Account("merchant:MonthTotals:Crypto")
	createMonthTotalsTransaction(t, client, "2024-06-10",
		balanceRecord(cryptoCash.AccountId, "C::BTC", "-1.00"),
		record(cryptoMerchant.AccountId, fixture.expenseCategory.CategoryId, "C::BTC", "1.00"),
	)
	createMonthTotalsTransaction(t, client, "2024-06-11",
		balanceRecord(cryptoCash.AccountId, "C::BTC", "2.00"),
		record(cryptoMerchant.AccountId, fixture.incomeCategory.CategoryId, "C::BTC", "-2.00"),
	)
	createMonthTotalsTransaction(t, client, "2024-06-12",
		balanceRecord(fixture.checking.AccountId, "USD", "40.00"),
		semanticRecordWithoutSettlement(fixture.openingSystem.AccountId, "-40.00", "USD", nil),
	)
	createMonthTotalsTransaction(t, client, "2024-06-13",
		balanceRecord(fixture.checking.AccountId, "USD", "3.00"),
		semanticRecordWithoutSettlement(fixture.correctionSystem.AccountId, "-3.00", "USD", nil),
	)
	createMonthTotalsTransaction(t, client, "2024-05-31",
		balanceRecord(fixture.checking.AccountId, "USD", "-999.00"),
		record(fixture.merchant.AccountId, fixture.expenseCategory.CategoryId, "USD", "999.00"),
	)
	cancelled := createMonthTotalsTransaction(t, client, "2024-06-14",
		balanceRecord(fixture.checking.AccountId, "USD", "-300.00"),
		record(fixture.merchant.AccountId, fixture.expenseCategory.CategoryId, "USD", "300.00"),
	)
	cancelTransactionRecords(t, client, cancelled)
	deleted := createMonthTotalsTransaction(t, client, "2024-06-15",
		balanceRecord(fixture.checking.AccountId, "USD", "-400.00"),
		record(fixture.merchant.AccountId, fixture.expenseCategory.CategoryId, "USD", "400.00"),
	)
	deleteTransaction(t, client, deleted.TransactionId)

	june, err := client.REST().GetTransactionMonthTotalsWithResponse(context.Background(), &httpclient.GetTransactionMonthTotalsParams{Month: "2024-06"})
	if err != nil {
		t.Fatalf("month totals request: %v", err)
	}
	if june.StatusCode() != http.StatusOK {
		t.Fatalf("month totals status = %d, want %d; body %s", june.StatusCode(), http.StatusOK, june.Body)
	}
	if june.JSON200.Month != "2024-06" {
		t.Fatalf("month = %q, want 2024-06", june.JSON200.Month)
	}
	assertMonthTotal(t, "spend", june.JSON200.Spend, "96.00000000", 1)
	assertMonthTotal(t, "income", june.JSON200.Income, "150.00000000", 1)

	july, err := client.REST().GetTransactionMonthTotalsWithResponse(context.Background(), &httpclient.GetTransactionMonthTotalsParams{Month: "2024-07"})
	if err != nil {
		t.Fatalf("empty month totals request: %v", err)
	}
	if july.StatusCode() != http.StatusOK {
		t.Fatalf("empty month totals status = %d, want %d; body %s", july.StatusCode(), http.StatusOK, july.Body)
	}
	assertMonthTotal(t, "empty spend", july.JSON200.Spend, "0.00000000", 0)
	assertMonthTotal(t, "empty income", july.JSON200.Income, "0.00000000", 0)
}

func TestTransactionMonthTotalsRejectsInvalidMonth(t *testing.T) {
	client := newSharedClient(t)

	response, err := client.REST().GetTransactionMonthTotalsWithResponse(context.Background(), &httpclient.GetTransactionMonthTotalsParams{Month: "2024-13"})
	if err != nil {
		t.Fatalf("invalid month totals request: %v", err)
	}
	if response.StatusCode() != http.StatusBadRequest {
		t.Fatalf("invalid month status = %d, want %d; body %s", response.StatusCode(), http.StatusBadRequest, response.Body)
	}
	if response.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest {
		t.Fatalf("invalid month code = %q, want %q", response.JSON400.Error.Code, httpclient.APIErrorCodeInvalidRequest)
	}
}

func createMonthTotalsTransaction(t *testing.T, client *apptest.Client, date string, records ...httpclient.CreateJournalRecordRequest) httpclient.Transaction {
	t.Helper()

	request := classificationRequest(records...)
	request.InitiatedDate = apptest.Date(date)
	response, err := client.REST().CreateTransactionWithResponse(context.Background(), request)
	if err != nil {
		t.Fatalf("create month totals transaction request: %v", err)
	}
	if response.StatusCode() != http.StatusCreated {
		t.Fatalf("create month totals transaction status = %d, want %d; body %s", response.StatusCode(), http.StatusCreated, response.Body)
	}

	return *response.JSON201
}

func cancelTransactionRecords(t *testing.T, client *apptest.Client, transaction httpclient.Transaction) {
	t.Helper()

	recordIDs := make([]int64, 0, len(transaction.Records))
	for _, record := range transaction.Records {
		if record.Settlement != nil {
			recordIDs = append(recordIDs, record.RecordId)
		}
	}
	settled, err := client.REST().BulkSetJournalRecordSettlementWithResponse(context.Background(), httpclient.BulkSetRecordSettlementRequest{
		RecordIds:  recordIDs,
		Settlement: httpclient.SettlementStatusPending,
	})
	if err != nil {
		t.Fatalf("set month totals transaction pending request: %v", err)
	}
	if settled.StatusCode() != http.StatusOK {
		t.Fatalf("set month totals transaction pending status = %d, want %d; body %s", settled.StatusCode(), http.StatusOK, settled.Body)
	}
	response, err := client.REST().CancelTransactionWithResponse(context.Background(), transaction.TransactionId)
	if err != nil {
		t.Fatalf("cancel month totals transaction request: %v", err)
	}
	if response.StatusCode() != http.StatusOK {
		t.Fatalf("cancel month totals transaction status = %d, want %d; body %s", response.StatusCode(), http.StatusOK, response.Body)
	}
}

func deleteTransaction(t *testing.T, client *apptest.Client, transactionID int64) {
	t.Helper()

	response, err := client.REST().DeleteTransactionWithResponse(context.Background(), transactionID)
	if err != nil {
		t.Fatalf("delete month totals transaction request: %v", err)
	}
	if response.StatusCode() != http.StatusNoContent {
		t.Fatalf("delete month totals transaction status = %d, want %d; body %s", response.StatusCode(), http.StatusNoContent, response.Body)
	}
}

func assertMonthTotal(t *testing.T, label string, got httpclient.TransactionMonthTotal, wantAmountBase string, wantUnconverted int64) {
	t.Helper()

	if got.AmountBase != wantAmountBase {
		t.Fatalf("%s amount_base = %q, want %q", label, got.AmountBase, wantAmountBase)
	}
	if got.UnconvertedCount != wantUnconverted {
		t.Fatalf("%s unconverted_count = %d, want %d", label, got.UnconvertedCount, wantUnconverted)
	}
}
