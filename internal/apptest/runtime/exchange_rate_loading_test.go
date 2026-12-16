package runtime_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestExchangeRateLoadingExpectedBehavior(t *testing.T) {
	t.Run("rejects a repeated provider key atomically", func(t *testing.T) {
		clock := apptest.NewFakeClock(apptest.Timestamp("2026-04-01T12:00:00Z"))
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Add("EUR", "2026-04-01", "1.12000000")
		provider.Add("EUR", "2026-04-01", "1.13000000")
		provider.Add("CHF", "2026-04-01", "0.94000000")
		client := newSharedClient(t, apptest.WithClock(clock), apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{Currency: "EUR", InitiatedDate: "2026-04-01", PostedAt: apptest.TimestampPtr("2026-04-01T12:00:00Z")})
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{Currency: "CHF", InitiatedDate: "2026-04-01", PostedAt: apptest.TimestampPtr("2026-04-01T12:00:00Z")})

		started, err := client.REST().StartExchangeRateLoadingRunWithResponse(context.Background())
		requireClientResponse(t, "start repeated-key exchange-rate load", err, started.StatusCode(), http.StatusAccepted, started.Body)
		run := client.PollExchangeRateLoadingRun(started.JSON202.OperationRunId)
		if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed {
			t.Fatalf("repeated-key load outcome = %q, want failed; error = %v", run.Outcome, run.Error)
		}
		if rates := listExchangeRatesForPair(t, client, "USD", "EUR"); len(rates) != 0 {
			t.Fatalf("EUR rates after repeated-key load = %+v, want none", rates)
		}
		if rates := listExchangeRatesForPair(t, client, "USD", "CHF"); len(rates) != 0 {
			t.Fatalf("CHF rates after repeated-key load = %+v, want none", rates)
		}
	})

	t.Run("updates existing active rates", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-03-31", "1.12000000")
		provider.Set("EUR", "2026-04-01", "1.13000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-03-31",
			PostedAt:      apptest.TimestampPtr("2026-03-31T12:00:00Z"),
		})
		existing := client.Scenario().ExchangeRate("USD", "EUR", "2026-03-31T00:00:00Z")

		triggerAndWaitForExchangeRateLoad(t, client)

		rate := getExchangeRate(t, client, existing.ExchangeRateId)
		if rate.Rate != "1.12000000" {
			t.Fatalf("updated rate = %q, want 1.12000000", rate.Rate)
		}
	})

	t.Run("keeps existing intraday active rates when loading daily rates", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-03-31", "1.12000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-03-31",
			PostedAt:      apptest.TimestampPtr("2026-03-31T12:00:00Z"),
		})
		created, err := client.REST().CreateExchangeRateWithResponse(context.Background(), httpclient.CreateExchangeRateRequest{
			FromCurrency:  "USD",
			ToCurrency:    "EUR",
			Rate:          "1.10000000",
			EffectiveDate: apptest.Timestamp("2026-03-31T12:00:00Z"),
		})
		requireClientResponse(t, "create non-midnight exchange rate", err, created.StatusCode(), http.StatusCreated, created.Body)

		triggerAndWaitForExchangeRateLoad(t, client)

		rate := getExchangeRate(t, client, created.JSON201.ExchangeRateId)
		if rate.Rate != "1.10000000" {
			t.Fatalf("intraday rate = %q, want unchanged 1.10000000", rate.Rate)
		}
		if effectiveDate := rate.EffectiveDate.Format(time.RFC3339); effectiveDate != "2026-03-31T12:00:00Z" {
			t.Fatalf("intraday effective date = %q, want unchanged 2026-03-31T12:00:00Z", effectiveDate)
		}
		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-03-31")
		rates := listExchangeRatesForPair(t, client, "USD", "EUR")
		if len(rates) != 2 {
			t.Fatalf("rate count = %d, want intraday and daily active rates; rates = %+v", len(rates), rates)
		}
	})

	t.Run("creates missing active rates", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-03-31", "1.12000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-03-31",
			PostedAt:      apptest.TimestampPtr("2026-03-31T12:00:00Z"),
		})

		triggerAndWaitForExchangeRateLoad(t, client)

		rates := listExchangeRatesForPair(t, client, "USD", "EUR")
		if len(rates) != 1 || rates[0].Rate != "1.12000000" {
			t.Fatalf("rates = %+v, want one created USD/EUR rate at 1.12000000", rates)
		}
	})

	t.Run("new transaction currency invalidates needed currency cache", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-03-31", "1.12000000")
		provider.Set("CHF", "2026-04-10", "0.94000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-03-31",
			PostedAt:      apptest.TimestampPtr("2026-03-31T12:00:00Z"),
		})
		triggerAndWaitForExchangeRateLoad(t, client)
		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-03-31")

		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "CHF",
			InitiatedDate: "2026-04-10",
			PostedAt:      apptest.TimestampPtr("2026-04-10T12:00:00Z"),
		})
		triggerAndWaitForExchangeRateLoad(t, client)

		assertExchangeRateRateOnDate(t, client, "USD", "CHF", "2026-04-10", "0.94000000")
	})

	t.Run("recurring materialization invalidates needed currency cache", func(t *testing.T) {
		clock := apptest.NewFakeClock(apptest.Timestamp("2026-04-10T12:00:00Z"))
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-04-10", "1.12000000")
		provider.Set("CHF", "2026-04-10", "0.94000000")
		client := newSharedClient(
			t,
			apptest.WithClock(clock),
			apptest.WithExchangeRateLoading(false),
			apptest.WithExchangeRateProviderFactory(provider),
		)
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-04-10",
			PostedAt:      apptest.TimestampPtr("2026-04-10T12:00:00Z"),
		})
		triggerAndWaitForExchangeRateLoad(t, client)
		assertExchangeRateRateOnDate(t, client, "USD", "EUR", "2026-04-10", "1.12000000")

		refs := createRecurringDefinitionRefs(t, client, "RecurringCurrencyCache")
		checking := client.Scenario().AccountWithCurrency("checking:RecurringCurrencyCache:CHF", "CHF")
		refs.CheckingAccountID = checking.AccountId
		request := recurringDefinitionRequest(
			"RecurringCurrencyCache:CHF",
			refs,
			"-10.00000000",
			"10.00000000",
			intervalRule(1, "MONTH"),
			"2026-04-10",
		)
		records := *request.Records
		records[0].Currency = recurringStringPtr("CHF")
		records[1].Currency = recurringStringPtr("CHF")
		request.Records = &records
		definition := createRecurringDefinition(t, client, request)
		runRecurringCatchUp(t, client)
		materialized := listExpectedTransactions(t, client, nil)
		if len(materialized) != 1 || materialized[0].RecurringDefinitionId == nil || *materialized[0].RecurringDefinitionId != definition.JSON201.RecurringDefinitionId {
			t.Fatalf("recurring currency materialization = %+v, want one direct transaction", materialized)
		}

		triggerAndWaitForExchangeRateLoad(t, client)
		assertExchangeRateRateOnDate(t, client, "USD", "CHF", "2026-04-10", "0.94000000")
	})

	t.Run("replacement transaction currency invalidates needed currency cache", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-03-31", "1.12000000")
		provider.Set("CHF", "2026-04-10", "0.94000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		transaction := createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-03-31",
			PostedAt:      apptest.TimestampPtr("2026-03-31T12:00:00Z"),
		})
		triggerAndWaitForExchangeRateLoad(t, client)
		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-03-31")
		current := getTransaction(t, client, transaction.TransactionId)

		checking := client.Scenario().AccountWithCurrency("checking:ReplacementCHF", "CHF")
		counterparty := client.Scenario().Account("counterparty:ReplacementCHF")
		category := client.Scenario().Category("Transfers:ReplacementCHF")
		pendingAt := apptest.Timestamp("2026-04-10T12:00:00Z")
		postedAt := apptest.TimestampPtr("2026-04-10T12:00:00Z")
		replaced, err := client.ReplaceTransactionRetainingRecords(context.Background(), current.JSON200, httpclient.CreateTransactionRequest{
			InitiatedDate: apptest.Date("2026-04-10"),
			Records: []httpclient.CreateJournalRecordRequest{
				{
					AccountId:            checking.AccountId,
					Amount:               "-10.00000000",
					Currency:             "CHF",
					Settlement:           &httpclient.SettlementIntent{Status: httpclient.SettlementStatusPosted, PendingDate: &pendingAt, PostedDate: postedAt},
					ReconciliationStatus: httpclient.Reconciled,
					Source:               httpclient.WritableSourceManual,
				},
				{
					AccountId:            counterparty.AccountId,
					Amount:               "10.00000000",
					CategoryId:           apptest.Int64Ptr(category.CategoryId),
					Currency:             "CHF",
					ReconciliationStatus: httpclient.Reconciled,
					Source:               httpclient.WritableSourceManual,
				},
			},
		})
		requireClientResponse(t, "replace transaction with foreign-currency transaction", err, replaced.StatusCode(), http.StatusOK, replaced.Body)

		triggerAndWaitForExchangeRateLoad(t, client)

		assertExchangeRateRateOnDate(t, client, "USD", "CHF", "2026-04-10", "0.94000000")
	})

	t.Run("loads forward rates for tracked currency whose records are already resolved", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-04-02", "1.14000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-04-01",
			PostedAt:      apptest.TimestampPtr("2026-04-01T12:00:00Z"),
			AmountBase:    "10.00000000",
		})
		client.Scenario().ExchangeRate("USD", "EUR", "2026-04-01T00:00:00Z")

		triggerAndWaitForExchangeRateLoad(t, client)

		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-04-01")
		assertExchangeRateRateOnDate(t, client, "USD", "EUR", "2026-04-02", "1.14000000")
	})

	t.Run("new resolved tracked currency starts at provider settled date only", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("CHF", "2026-01-15", "0.91000000")
		provider.Set("CHF", "2026-04-10", "0.94000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "CHF",
			InitiatedDate: "2026-01-15",
			PostedAt:      apptest.TimestampPtr("2026-01-15T12:00:00Z"),
			AmountBase:    "10.00000000",
		})

		triggerAndWaitForExchangeRateLoad(t, client)

		assertExchangeRateDateMissing(t, client, "USD", "CHF", "2026-01-15")
		assertExchangeRateRateOnDate(t, client, "USD", "CHF", "2026-04-10", "0.94000000")
	})

	t.Run("backfills null amount_base after load runs", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-04-01", "1.00000000")
		provider.Set("EUR", "2026-04-11", "1.20000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		cash := client.Scenario().AccountWithCurrency("cash:Backfill:EUR", "EUR")
		counterparty := client.Scenario().Account("counterparty:Backfill:EUR")
		category := client.Scenario().Category("Backfill:EUR")

		createBackfillTransaction := func(date string, amount string) httpclient.Transaction {
			t.Helper()

			response, err := client.REST().CreateTransactionWithResponse(context.Background(), httpclient.CreateTransactionRequest{
				InitiatedDate: apptest.Date(date),
				Records: []httpclient.CreateJournalRecordRequest{
					{
						AccountId:            cash.AccountId,
						Amount:               "-" + amount,
						Currency:             "EUR",
						Settlement:           apptest.PostedSettlement(),
						ReconciliationStatus: httpclient.Reconciled,
						Source:               httpclient.WritableSourceManual,
					},
					{
						AccountId:            counterparty.AccountId,
						Amount:               amount,
						CategoryId:           apptest.Int64Ptr(category.CategoryId),
						Currency:             "EUR",
						ReconciliationStatus: httpclient.Reconciled,
						Source:               httpclient.WritableSourceManual,
					},
				},
			})
			requireClientResponse(t, "create backfill transaction", err, response.StatusCode(), http.StatusCreated, response.Body)
			assertRecordAmountBaseNil(t, *response.JSON201, cash.AccountId)
			assertRecordAmountBaseNil(t, *response.JSON201, counterparty.AccountId)

			return *response.JSON201
		}
		readTransaction := func(id int64) httpclient.Transaction {
			t.Helper()

			response, err := client.REST().GetTransactionWithResponse(context.Background(), id, nil)
			requireClientResponse(t, "get backfill transaction", err, response.StatusCode(), http.StatusOK, response.Body)

			return *response.JSON200
		}

		exact := createBackfillTransaction("2026-04-01", "10.00")
		exactAgain := createBackfillTransaction("2026-04-01", "20.00")
		large := createBackfillTransaction("2026-04-01", "1234567890.12345678")
		largest := createBackfillTransaction("2026-04-01", "9999999999.99999999")
		interior := createBackfillTransaction("2026-04-06", "11.00")
		outside := createBackfillTransaction("2026-04-12", "12.00")

		triggerAndWaitForExchangeRateLoad(t, client)

		exactAfterBackfill := readTransaction(exact.TransactionId)
		if !exact.UpdatedAt.Before(exactAfterBackfill.UpdatedAt) {
			t.Fatalf("backfilled transaction updated_at = %s, want after %s", exactAfterBackfill.UpdatedAt, exact.UpdatedAt)
		}
		assertRecordAmountBase(t, exactAfterBackfill, cash.AccountId, "-10.00000000")
		assertRecordAmountBase(t, exactAfterBackfill, counterparty.AccountId, "10.00000000")
		assertRecordAmountBase(t, readTransaction(exactAgain.TransactionId), cash.AccountId, "-20.00000000")
		assertRecordAmountBase(t, readTransaction(exactAgain.TransactionId), counterparty.AccountId, "20.00000000")
		assertRecordAmountBase(t, readTransaction(large.TransactionId), cash.AccountId, "-1234567890.12345678")
		assertRecordAmountBase(t, readTransaction(large.TransactionId), counterparty.AccountId, "1234567890.12345678")
		assertRecordAmountBase(t, readTransaction(largest.TransactionId), cash.AccountId, "-9999999999.99999999")
		assertRecordAmountBase(t, readTransaction(largest.TransactionId), counterparty.AccountId, "9999999999.99999999")
		assertRecordAmountBase(t, readTransaction(interior.TransactionId), cash.AccountId, "-10.00000000")
		assertRecordAmountBase(t, readTransaction(interior.TransactionId), counterparty.AccountId, "10.00000000")
		assertRecordAmountBaseNil(t, readTransaction(outside.TransactionId), cash.AccountId)
		assertRecordAmountBaseNil(t, readTransaction(outside.TransactionId), counterparty.AccountId)

		provider.Set("EUR", "2026-04-12", "1.20000000")
		triggerAndWaitForExchangeRateLoad(t, client)

		assertRecordAmountBase(t, readTransaction(outside.TransactionId), cash.AccountId, "-10.00000000")
		assertRecordAmountBase(t, readTransaction(outside.TransactionId), counterparty.AccountId, "10.00000000")
	})

	t.Run("leaves unrepresentable cache-backed conversion unresolved", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-04-01", "0.00000001")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		cash := client.Scenario().AccountWithCurrency("cash:BackfillOverflow:EUR", "EUR")
		counterparty := client.Scenario().Account("counterparty:BackfillOverflow:EUR")
		category := client.Scenario().Category("BackfillOverflow:EUR")

		response, err := client.REST().CreateTransactionWithResponse(context.Background(), httpclient.CreateTransactionRequest{
			InitiatedDate: apptest.Date("2026-04-01"),
			Records: []httpclient.CreateJournalRecordRequest{
				{
					AccountId:            cash.AccountId,
					Amount:               "-100.00000000",
					Currency:             "EUR",
					Settlement:           apptest.PostedSettlement(),
					ReconciliationStatus: httpclient.Reconciled,
					Source:               httpclient.WritableSourceManual,
				},
				{
					AccountId:            counterparty.AccountId,
					Amount:               "100.00000000",
					CategoryId:           apptest.Int64Ptr(category.CategoryId),
					Currency:             "EUR",
					ReconciliationStatus: httpclient.Reconciled,
					Source:               httpclient.WritableSourceManual,
				},
			},
		})
		requireClientResponse(t, "create overflow backfill transaction", err, response.StatusCode(), http.StatusCreated, response.Body)
		assertRecordAmountBaseNil(t, *response.JSON201, cash.AccountId)
		assertRecordAmountBaseNil(t, *response.JSON201, counterparty.AccountId)

		triggerAndWaitForExchangeRateLoad(t, client)

		read, err := client.REST().GetTransactionWithResponse(context.Background(), response.JSON201.TransactionId, nil)
		requireClientResponse(t, "get overflow backfill transaction", err, read.StatusCode(), http.StatusOK, read.Body)
		assertRecordAmountBaseNil(t, *read.JSON200, cash.AccountId)
		assertRecordAmountBaseNil(t, *read.JSON200, counterparty.AccountId)
	})

	t.Run("rounds cache-backed conversions half-even and leaves rounded zero unresolved", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-04-01", "2.00000000")
		provider.Set("CHF", "2026-04-01", "4.00000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		halfEven := createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-04-01",
			Amount:        "0.00000005",
		})
		roundedZero := createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "CHF",
			InitiatedDate: "2026-04-01",
			Amount:        "0.00000001",
		})

		triggerAndWaitForExchangeRateLoad(t, client)

		halfEvenRead, err := client.REST().GetTransactionWithResponse(context.Background(), halfEven.TransactionId, nil)
		requireClientResponse(t, "get half-even backfill transaction", err, halfEvenRead.StatusCode(), http.StatusOK, halfEvenRead.Body)
		assertRecordAmountBase(t, *halfEvenRead.JSON200, halfEven.Records[0].AccountId, "-0.00000002")
		assertRecordAmountBase(t, *halfEvenRead.JSON200, halfEven.Records[1].AccountId, "0.00000002")

		roundedZeroRead, err := client.REST().GetTransactionWithResponse(context.Background(), roundedZero.TransactionId, nil)
		requireClientResponse(t, "get rounded-zero backfill transaction", err, roundedZeroRead.StatusCode(), http.StatusOK, roundedZeroRead.Body)
		assertRecordAmountBaseNil(t, *roundedZeroRead.JSON200, roundedZero.Records[0].AccountId)
		assertRecordAmountBaseNil(t, *roundedZeroRead.JSON200, roundedZero.Records[1].AccountId)
	})

	t.Run("loads prior bracket for first unresolved provider-gap date", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-04-03", "1.10000000")
		provider.Set("EUR", "2026-04-06", "1.10000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		cash := client.Scenario().AccountWithCurrency("cash:Backfill:WeekendEUR", "EUR")
		counterparty := client.Scenario().Account("counterparty:Backfill:WeekendEUR")
		category := client.Scenario().Category("Backfill:WeekendEUR")

		response, err := client.REST().CreateTransactionWithResponse(context.Background(), httpclient.CreateTransactionRequest{
			InitiatedDate: apptest.Date("2026-04-05"),
			Records: []httpclient.CreateJournalRecordRequest{
				{
					AccountId:            cash.AccountId,
					Amount:               "-11.00",
					Currency:             "EUR",
					Settlement:           apptest.PostedSettlement(),
					ReconciliationStatus: httpclient.Reconciled,
					Source:               httpclient.WritableSourceManual,
				},
				{
					AccountId:            counterparty.AccountId,
					Amount:               "11.00",
					CategoryId:           apptest.Int64Ptr(category.CategoryId),
					Currency:             "EUR",
					ReconciliationStatus: httpclient.Reconciled,
					Source:               httpclient.WritableSourceManual,
				},
			},
		})
		requireClientResponse(t, "create weekend backfill transaction", err, response.StatusCode(), http.StatusCreated, response.Body)
		assertRecordAmountBaseNil(t, *response.JSON201, cash.AccountId)
		assertRecordAmountBaseNil(t, *response.JSON201, counterparty.AccountId)

		triggerAndWaitForExchangeRateLoad(t, client)

		read, err := client.REST().GetTransactionWithResponse(context.Background(), response.JSON201.TransactionId, nil)
		requireClientResponse(t, "get weekend backfill transaction", err, read.StatusCode(), http.StatusOK, read.Body)
		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-04-03")
		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-04-06")
		assertRecordAmountBase(t, *read.JSON200, cash.AccountId, "-10.00000000")
		assertRecordAmountBase(t, *read.JSON200, counterparty.AccountId, "10.00000000")
	})

	t.Run("backdated unresolved record pulls window back and resolves", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("NOK", "2026-03-14", "10.00000000")
		provider.Set("NOK", "2026-03-16", "10.00000000")
		provider.Set("NOK", "2026-04-10", "11.00000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		created := createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "NOK",
			InitiatedDate: "2026-03-15",
			PostedAt:      apptest.TimestampPtr("2026-03-15T12:00:00Z"),
		})
		client.Scenario().ExchangeRate("USD", "NOK", "2026-04-10T00:00:00Z")
		assertRecordAmountBaseNil(t, created, created.Records[0].AccountId)
		assertRecordAmountBaseNil(t, created, created.Records[1].AccountId)

		triggerAndWaitForExchangeRateLoad(t, client)

		read, err := client.REST().GetTransactionWithResponse(context.Background(), created.TransactionId, nil)
		requireClientResponse(t, "get backdated unresolved transaction", err, read.StatusCode(), http.StatusOK, read.Body)
		assertExchangeRateDateExists(t, client, "USD", "NOK", "2026-03-14")
		assertExchangeRateDateExists(t, client, "USD", "NOK", "2026-03-16")
		assertRecordAmountBase(t, *read.JSON200, created.Records[0].AccountId, "-1.00000000")
		assertRecordAmountBase(t, *read.JSON200, created.Records[1].AccountId, "1.00000000")
	})

	t.Run("posted date wins over initiated date", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-04-02", "1.00000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		created := createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-03-31",
			PostedAt:      apptest.TimestampPtr("2026-04-02T12:00:00Z"),
		})

		triggerAndWaitForExchangeRateLoad(t, client)

		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-04-02")
		assertExchangeRateDateMissing(t, client, "USD", "EUR", "2026-03-31")
		read, err := client.REST().GetTransactionWithResponse(context.Background(), created.TransactionId, nil)
		requireClientResponse(t, "get posted-date backfill transaction", err, read.StatusCode(), http.StatusOK, read.Body)
		assertRecordAmountBase(t, *read.JSON200, created.Records[0].AccountId, "-10.00000000")
		assertRecordAmountBaseNil(t, *read.JSON200, created.Records[1].AccountId)
	})

	t.Run("recurring actual date aligns default posted date", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-08-10", "2.00000000")
		provider.Set("EUR", "2026-08-14", "4.00000000")
		client := newSharedClient(
			t,
			apptest.WithClock(apptest.NewFakeClock(apptest.Timestamp("2026-08-14T12:00:00Z"))),
			apptest.WithExchangeRateLoading(false),
			apptest.WithExchangeRateProviderFactory(provider),
		)
		refs := createRecurringDefinitionRefs(t, client, "RecurringBackfillActualDate")
		eur := "EUR"
		client.SetAccountCurrency(refs.CheckingAccountID, &eur)
		request := recurringDefinitionRequest(
			"RecurringBackfillActualDate:Monthly",
			refs,
			"-10.00000000",
			"10.00000000",
			intervalRule(1, "MONTH"),
			"2026-08-09",
		)
		for index := range *request.Records {
			(*request.Records)[index].Currency = recurringStringPtr("EUR")
		}
		definition := createRecurringDefinition(t, client, request)
		runRecurringCatchUp(t, client)
		materialized := listExpectedTransactions(t, client, nil)
		if len(materialized) != 1 || materialized[0].RecurringDefinitionId == nil || *materialized[0].RecurringDefinitionId != definition.JSON201.RecurringDefinitionId {
			t.Fatalf("recurring actual-date materialization = %+v, want one direct transaction", materialized)
		}
		transactionID := materialized[0].TransactionId
		assertRecordAmountBaseNil(t, *getTransaction(t, client, transactionID).JSON200, refs.CheckingAccountID)

		actualDate := apptest.Date("2026-08-10")
		confirmed, err := client.REST().ConfirmExpectedTransactionWithResponse(
			context.Background(),
			transactionID,
			expectedConfirmRequest(*apptest.PostedSettlement(), &actualDate),
		)
		requireClientResponse(t, "confirm unresolved expected transaction", err, confirmed.StatusCode(), http.StatusOK, confirmed.Body)
		assertRecordAmountBaseNil(t, *getTransaction(t, client, transactionID).JSON200, refs.CheckingAccountID)

		triggerAndWaitForExchangeRateLoad(t, client)

		read := getTransaction(t, client, transactionID)
		assertRecordAmountBase(t, *read.JSON200, refs.CheckingAccountID, "-5.00000000")
	})

	t.Run("recurring actual date immediately revalues expected records", func(t *testing.T) {
		client := newSharedClient(t, apptest.WithClock(apptest.NewFakeClock(apptest.Timestamp("2026-08-14T12:00:00Z"))), apptest.WithExchangeRateLoading(false))
		refs := createRecurringDefinitionRefs(t, client, "RecurringActualDateRevaluation")
		eur := "EUR"
		client.SetAccountCurrency(refs.CheckingAccountID, &eur)
		request := recurringDefinitionRequest("RecurringActualDateRevaluation:Monthly", refs, "-10.00000000", "10.00000000", intervalRule(1, "MONTH"), "2026-08-09")
		for index := range *request.Records {
			(*request.Records)[index].Currency = recurringStringPtr("EUR")
		}
		createRecurringDefinition(t, client, request)
		runRecurringCatchUp(t, client)
		materialized := listExpectedTransactions(t, client, nil)
		if len(materialized) != 1 {
			t.Fatalf("recurring actual-date materialization = %+v, want one transaction", materialized)
		}
		assertRecordAmountBaseNil(t, materialized[0], refs.CheckingAccountID)

		rate, err := client.REST().CreateExchangeRateWithResponse(context.Background(), httpclient.CreateExchangeRateRequest{FromCurrency: "USD", ToCurrency: "EUR", Rate: "2.00000000", EffectiveDate: apptest.Timestamp("2026-08-10T00:00:00Z")})
		requireClientResponse(t, "create actual-date exchange rate", err, rate.StatusCode(), http.StatusCreated, rate.Body)
		actualDate := apptest.Date("2026-08-10")
		confirmed, err := client.REST().ConfirmExpectedTransactionWithResponse(context.Background(), materialized[0].TransactionId, expectedConfirmRequest(*apptest.PostedSettlement(), &actualDate))
		requireClientResponse(t, "confirm expected transaction on valued actual date", err, confirmed.StatusCode(), http.StatusOK, confirmed.Body)
		assertRecordAmountBase(t, *confirmed.JSON200, refs.CheckingAccountID, "-5.00000000")
		assertRecordAmountBase(t, *getTransaction(t, client, materialized[0].TransactionId).JSON200, refs.CheckingAccountID, "-5.00000000")
	})

	t.Run("null posted date uses initiated date", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-03-31", "1.00000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		created := createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-03-31",
		})

		triggerAndWaitForExchangeRateLoad(t, client)

		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-03-31")
		read, err := client.REST().GetTransactionWithResponse(context.Background(), created.TransactionId, nil)
		requireClientResponse(t, "get initiated-date backfill transaction", err, read.StatusCode(), http.StatusOK, read.Body)
		assertRecordAmountBase(t, *read.JSON200, created.Records[0].AccountId, "-10.00000000")
		assertRecordAmountBase(t, *read.JSON200, created.Records[1].AccountId, "10.00000000")
	})

	t.Run("loads later rates without removing existing active rates", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-04-02", "1.12000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-04-02",
			PostedAt:      apptest.TimestampPtr("2026-04-02T12:00:00Z"),
		})
		client.Scenario().ExchangeRate("USD", "EUR", "2026-04-01T00:00:00Z")

		triggerAndWaitForExchangeRateLoad(t, client)

		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-04-01")
		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-04-02")
	})

	t.Run("backfills missing historical rates before latest active rate", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-03-31", "1.11000000")
		provider.Set("EUR", "2026-04-02", "1.12000000")
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithExchangeRateProviderFactory(provider))
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-03-31",
			PostedAt:      apptest.TimestampPtr("2026-03-31T12:00:00Z"),
		})
		client.Scenario().ExchangeRate("USD", "EUR", "2026-04-01T00:00:00Z")

		triggerAndWaitForExchangeRateLoad(t, client)

		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-03-31")
		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-04-02")
	})

}

type foreignCurrencyTransaction struct {
	Currency      string
	InitiatedDate string
	PostedAt      *time.Time
	Amount        string
	AmountBase    string
}

func createForeignCurrencyTransaction(t *testing.T, client *apptest.Client, fixture foreignCurrencyTransaction) httpclient.Transaction {
	t.Helper()

	fqnSuffix := strings.NewReplacer(":", "-").Replace(fixture.Currency)
	checking := client.Scenario().AccountWithCurrency("checking:"+fqnSuffix, fixture.Currency)
	counterparty := client.Scenario().Account("counterparty:" + fqnSuffix)
	category := client.Scenario().Category("Transfers:" + fqnSuffix)
	pendingAt := apptest.Timestamp(fixture.InitiatedDate + "T12:00:00Z")
	amount := fixture.Amount
	if amount == "" {
		amount = "10.00000000"
	}
	var sourceAmountBase *string
	var counterpartyAmountBase *string
	if fixture.AmountBase != "" {
		sourceAmountBase = apptest.StringPtr("-" + fixture.AmountBase)
		counterpartyAmountBase = apptest.StringPtr(fixture.AmountBase)
	}
	response, err := client.REST().CreateTransactionWithResponse(context.Background(), httpclient.CreateTransactionRequest{
		InitiatedDate: apptest.Date(fixture.InitiatedDate),
		Records: []httpclient.CreateJournalRecordRequest{
			{
				AccountId:            checking.AccountId,
				Amount:               "-" + amount,
				AmountBase:           sourceAmountBase,
				Currency:             fixture.Currency,
				Settlement:           &httpclient.SettlementIntent{Status: httpclient.SettlementStatusPosted, PendingDate: &pendingAt, PostedDate: fixture.PostedAt},
				ReconciliationStatus: httpclient.Reconciled,
				Source:               httpclient.WritableSourceManual,
			},
			{
				AccountId:            counterparty.AccountId,
				Amount:               amount,
				AmountBase:           counterpartyAmountBase,
				CategoryId:           apptest.Int64Ptr(category.CategoryId),
				Currency:             fixture.Currency,
				ReconciliationStatus: httpclient.Reconciled,
				Source:               httpclient.WritableSourceManual,
			},
		},
	})
	requireClientResponse(t, "create foreign-currency transaction", err, response.StatusCode(), http.StatusCreated, response.Body)

	return *response.JSON201
}

func triggerAndWaitForExchangeRateLoad(t *testing.T, client *apptest.Client) {
	t.Helper()

	before := client.ExchangeRateLoadingStatus().CompletedRunRevision
	started, err := client.REST().StartExchangeRateLoadingRunWithResponse(context.Background())
	requireClientResponse(t, "start exchange-rate loading run", err, started.StatusCode(), http.StatusAccepted, started.Body)
	status := client.PollExchangeRateLoadingStatusRevision(before + 1)
	if status.LastSuccess == nil || !*status.LastSuccess {
		t.Fatalf("exchange-rate loading status = %+v, want successful run", status)
	}
}

func getExchangeRate(t *testing.T, client *apptest.Client, id int64) *httpclient.ExchangeRate {
	t.Helper()

	response, err := client.REST().GetExchangeRateWithResponse(context.Background(), id, nil)
	requireClientResponse(t, "get exchange rate", err, response.StatusCode(), http.StatusOK, response.Body)

	return response.JSON200
}

func listExchangeRatesForPair(t *testing.T, client *apptest.Client, fromCurrency string, toCurrency string) []httpclient.ExchangeRate {
	t.Helper()

	response, err := client.REST().ListExchangeRatesWithResponse(context.Background(), &httpclient.ListExchangeRatesParams{
		FromCurrency: &fromCurrency,
		ToCurrency:   &toCurrency,
	})
	requireClientResponse(t, "list exchange rates", err, response.StatusCode(), http.StatusOK, response.Body)

	return response.JSON200.ExchangeRates
}

func assertExchangeRateDateExists(t *testing.T, client *apptest.Client, fromCurrency string, toCurrency string, date string) {
	t.Helper()

	effectiveDate := apptest.Timestamp(date + "T00:00:00Z")
	response, err := client.REST().ListExchangeRatesWithResponse(context.Background(), &httpclient.ListExchangeRatesParams{
		FromCurrency:  &fromCurrency,
		ToCurrency:    &toCurrency,
		EffectiveDate: &effectiveDate,
	})
	requireClientResponse(t, "list exchange rates by date", err, response.StatusCode(), http.StatusOK, response.Body)
	if len(response.JSON200.ExchangeRates) == 0 {
		t.Fatalf("missing %s/%s exchange rate for %s", fromCurrency, toCurrency, date)
	}
}

func assertExchangeRateRateOnDate(t *testing.T, client *apptest.Client, fromCurrency string, toCurrency string, date string, rate string) {
	t.Helper()

	effectiveDate := apptest.Timestamp(date + "T00:00:00Z")
	response, err := client.REST().ListExchangeRatesWithResponse(context.Background(), &httpclient.ListExchangeRatesParams{
		FromCurrency:  &fromCurrency,
		ToCurrency:    &toCurrency,
		EffectiveDate: &effectiveDate,
	})
	requireClientResponse(t, "list exchange rates by date", err, response.StatusCode(), http.StatusOK, response.Body)
	if len(response.JSON200.ExchangeRates) != 1 {
		t.Fatalf("rate count for %s/%s on %s = %d, want 1; rates = %+v",
			fromCurrency,
			toCurrency,
			date,
			len(response.JSON200.ExchangeRates),
			response.JSON200.ExchangeRates,
		)
	}
	if response.JSON200.ExchangeRates[0].Rate != rate {
		t.Fatalf("rate for %s/%s on %s = %q, want %q", fromCurrency, toCurrency, date, response.JSON200.ExchangeRates[0].Rate, rate)
	}
}

func assertExchangeRateDateMissing(t *testing.T, client *apptest.Client, fromCurrency string, toCurrency string, date string) {
	t.Helper()

	effectiveDate := apptest.Timestamp(date + "T00:00:00Z")
	response, err := client.REST().ListExchangeRatesWithResponse(context.Background(), &httpclient.ListExchangeRatesParams{
		FromCurrency:  &fromCurrency,
		ToCurrency:    &toCurrency,
		EffectiveDate: &effectiveDate,
	})
	requireClientResponse(t, "list exchange rates by date", err, response.StatusCode(), http.StatusOK, response.Body)
	if len(response.JSON200.ExchangeRates) != 0 {
		t.Fatalf("found %s/%s exchange rate for %s: %+v", fromCurrency, toCurrency, date, response.JSON200.ExchangeRates)
	}
}

func TestEuroHouseholdValuation(t *testing.T) {
	provider := apptest.NewFakeExchangeRateProvider()
	provider.Set("USD", "2026-04-01", "1.25")
	provider.Set("USD", "2026-04-02", "1.20")
	provider.Set("USD", "2026-04-04", "1.30")
	fake := apptest.NewFakeBLS()
	client := apptest.New(t, apptest.WithFreshHousehold(), apptest.WithClock(apptest.NewFakeClock(apptest.Timestamp("2026-04-04T12:00:00Z"))), apptest.WithExchangeRateProviderFactory(provider), apptest.WithFakeBLS(fake))
	setup, err := client.REST().InitializeHouseholdWithResponse(t.Context(), httpclient.InitializationRequest{BaseCurrency: apptest.StringPtr("EUR")})
	requireClientResponse(t, "initialize EUR/US", err, setup.StatusCode(), http.StatusOK, setup.Body)
	tx := createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{Currency: "USD", Amount: "120", InitiatedDate: "2026-04-01", PostedAt: apptest.TimestampPtr("2026-04-02T12:00:00Z")})
	account := tx.Records[0].AccountId
	assertRecordAmountBaseNil(t, tx, account)
	triggerAndWaitForExchangeRateLoad(t, client)
	assertExchangeRateRateOnDate(t, client, "EUR", "USD", "2026-04-02", "1.20000000")
	assertRecordAmountBase(t, *getTransaction(t, client, tx.TransactionId).JSON200, account, "-100.00000000")
	rest := client.REST()
	ctx := t.Context()
	balances, err := rest.ListAccountBalancesWithResponse(ctx, nil)
	requireClientResponse(t, "balances", err, balances.StatusCode(), 200, balances.Body)
	found := false
	for _, b := range balances.JSON200.Balances {
		if b.AccountId == account && b.CurrentBalanceBase == "-100.00000000" {
			found = true
		}
	}
	if !found {
		t.Fatalf("balances %s", balances.Body)
	}
	totals, err := rest.GetTransactionMonthTotalsWithResponse(ctx, &httpclient.GetTransactionMonthTotalsParams{Month: "2026-04"})
	requireClientResponse(t, "totals", err, totals.StatusCode(), 200, totals.Body)
	// The flow record has no posted timestamp and uses the April 1 rate of 1.25.
	assertMonthTotal(t, "EUR", totals.JSON200.Spend, "96.00000000", 0)
	filtered, err := rest.ListTransactionsWithResponse(ctx, &httpclient.ListTransactionsParams{Filter: apptest.StringPtr("amount_base=96")})
	requireClientResponse(t, "base filter", err, filtered.StatusCode(), 200, filtered.Body)
	assertTransactionIDs(t, filtered.JSON200.Transactions, []int64{tx.TransactionId})
	bad, err := rest.ListTransactionsWithResponse(ctx, &httpclient.ListTransactionsParams{Filter: apptest.StringPtr("amount_usd=96")})
	requireClientResponse(t, "obsolete filter", err, bad.StatusCode(), 400, bad.Body)
	native := createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{Currency: "EUR", InitiatedDate: "2026-04-02"})
	assertRecordAmountBase(t, native, native.Records[0].AccountId, "-10.00000000")
	override := createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{Currency: "GBP", InitiatedDate: "2026-04-02", AmountBase: "7.5"})
	provider.Set("GBP", "2026-04-02", "0.80")
	triggerAndWaitForExchangeRateLoad(t, client)
	assertExchangeRateRateOnDate(t, client, "EUR", "GBP", "2026-04-02", "0.80000000")
	assertRecordAmountBase(t, *getTransaction(t, client, override.TransactionId).JSON200, override.Records[0].AccountId, "-7.50000000")
	refs := createRecurringDefinitionRefs(t, client, "EuroRecurring")
	createRecurringDefinition(t, client, recurringDefinitionRequest("EuroRecurring:Rent", refs, "-125", "125", intervalRule(1, "MONTH"), "2026-04-03"))
	runRecurringCatchUp(t, client)
	expected := listExpectedTransactions(t, client, nil)
	if len(expected) != 1 {
		t.Fatalf("expected transactions %+v", expected)
	}
	assertRecordAmountBase(t, expected[0], refs.CheckingAccountID, "-100.00000000")
	assertUnmatchedNationalIndex(t, client, fake)
}

func TestUSDHouseholdWithDifferentInflationCountry(t *testing.T) {
	fake := apptest.NewFakeBLS()
	client := apptest.New(t, apptest.WithFreshHousehold(), apptest.WithFakeBLS(fake), apptest.WithClock(apptest.NewFakeClock(apptest.Timestamp("2026-04-04T12:00:00Z"))))
	res, err := client.REST().InitializeHouseholdWithResponse(t.Context(), httpclient.InitializationRequest{InflationCountry: apptest.StringPtr("DE")})
	requireClientResponse(t, "initialize USD/DE", err, res.StatusCode(), http.StatusOK, res.Body)
	createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{Currency: "USD", InitiatedDate: "2026-04-02"})
	assertUnmatchedNationalIndex(t, client, fake)
	nominal := getHouseholdFlowReportWithParams(t, client, nil)
	assertEntityOverviewMetric(t, "nominal USD", nominal.TopLine.CurrentMonthTotal, "-10.00000000", 0)
}

func assertUnmatchedNationalIndex(t *testing.T, client *apptest.Client, fake *apptest.FakeBLS) {
	t.Helper()
	f := cpiReportFixture{client: client, fake: fake}
	f.loadNationalIndex(t)
	if index := client.InflationIndex("", ""); index.Readiness != httpclient.Unmatched || len(index.Months) != 0 {
		t.Fatalf("unmatched CPI %+v", index)
	}
	cpi := httpclient.Cpi
	adjusted := getHouseholdFlowReportWithParams(t, client, &httpclient.GetHouseholdFlowReportParams{InflationAdjustment: &cpi, InflationBasePeriod: apptest.StringPtr("2026-04")})
	requireEveryAmountNull(t, "unmatched", adjusted)
	if adjusted.Inflation == nil || adjusted.Inflation.BasePeriod == nil || *adjusted.Inflation.BasePeriod != "2026-04" {
		t.Errorf("unmatched disclosure %+v", adjusted.Inflation)
	}
	if report := getHouseholdFlowReportWithParams(t, client, nil); report.TopLine.CurrentMonthTotal.AmountBase == nil {
		t.Fatal("missing nominal total")
	}
}
