package runtime_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestBackgroundOperationExpectedBehavior(t *testing.T) {
	t.Run("run envelope listing is newest-first, paged, and supports typed operation filters", func(t *testing.T) {
		client := newSharedClient(t, apptest.WithExchangeRateLoading(false), apptest.WithBackupFileDirectory(t.TempDir()))
		runIDs := make([]int64, 0, 3)
		for range 2 {
			started, err := client.REST().StartExchangeRateLoadingRunWithResponse(context.Background())
			requireClientResponse(t, "start exchange-rate loading run", err, started.StatusCode(), http.StatusAccepted, started.Body)
			client.PollExchangeRateLoadingRun(started.JSON202.OperationRunId)
			runIDs = append(runIDs, started.JSON202.OperationRunId)
		}
		backup, err := client.REST().StartDatabaseBackupRunWithResponse(context.Background())
		requireClientResponse(t, "start database backup run", err, backup.StatusCode(), http.StatusAccepted, backup.Body)
		client.PollDatabaseBackupRun(backup.JSON202.OperationRunId)
		runIDs = append(runIDs, backup.JSON202.OperationRunId)

		limit := 1
		firstPage, err := client.REST().ListBackgroundOperationRunEnvelopesWithResponse(
			context.Background(),
			&httpclient.ListBackgroundOperationRunEnvelopesParams{Limit: &limit},
		)
		requireClientResponse(t, "list newest run envelope", err, firstPage.StatusCode(), http.StatusOK, firstPage.Body)
		if firstPage.JSON200.TotalCount != 3 || len(firstPage.JSON200.Runs) != 1 {
			t.Fatalf("first run page = %+v, want one run from total three", firstPage.JSON200)
		}
		if firstPage.JSON200.Runs[0].OperationRunId != runIDs[2] {
			t.Fatalf("newest run id = %d, want %d", firstPage.JSON200.Runs[0].OperationRunId, runIDs[2])
		}
		if firstPage.JSON200.Runs[0].Trigger != httpclient.BackgroundOperationRunTriggerManual {
			t.Fatalf("trigger = %q, want manual", firstPage.JSON200.Runs[0].Trigger)
		}

		offset := 1
		secondPage, err := client.REST().ListBackgroundOperationRunEnvelopesWithResponse(
			context.Background(),
			&httpclient.ListBackgroundOperationRunEnvelopesParams{Limit: &limit, Offset: &offset},
		)
		requireClientResponse(t, "list second run envelope", err, secondPage.StatusCode(), http.StatusOK, secondPage.Body)
		if secondPage.JSON200.TotalCount != 3 || len(secondPage.JSON200.Runs) != 1 {
			t.Fatalf("second run page = %+v, want one run from total three", secondPage.JSON200)
		}
		if secondPage.JSON200.Runs[0].OperationRunId != runIDs[1] {
			t.Fatalf("second newest run id = %d, want %d", secondPage.JSON200.Runs[0].OperationRunId, runIDs[1])
		}

		operationID := httpclient.BackgroundOperationIdExchangeRateLoading
		filtered, err := client.REST().ListBackgroundOperationRunEnvelopesWithResponse(
			context.Background(),
			&httpclient.ListBackgroundOperationRunEnvelopesParams{OperationId: &operationID},
		)
		requireClientResponse(t, "filter run envelopes", err, filtered.StatusCode(), http.StatusOK, filtered.Body)
		if filtered.JSON200.TotalCount != 2 || len(filtered.JSON200.Runs) != 2 {
			t.Fatalf("filtered run page = %+v, want two exchange-rate loading runs", filtered.JSON200)
		}
		for _, run := range filtered.JSON200.Runs {
			if run.OperationId != operationID {
				t.Fatalf("filtered run operation_id = %q, want %q", run.OperationId, operationID)
			}
		}

		invalid, err := client.REST().ListBackgroundOperationRunEnvelopesWithResponse(
			context.Background(),
			&httpclient.ListBackgroundOperationRunEnvelopesParams{OperationId: func() *httpclient.BackgroundOperationId {
				value := httpclient.BackgroundOperationId("unknown-operation")
				return &value
			}()},
		)
		requireClientResponse(t, "reject invalid operation filter", err, invalid.StatusCode(), http.StatusBadRequest, invalid.Body)

		rawClient := client.REST().ClientInterface.(*httpclient.Client)
		removedRequest, err := http.NewRequestWithContext(
			context.Background(),
			http.MethodGet,
			"http://mina.test/api/background-operations/exchange-rate-loading/runs",
			nil,
		)
		if err != nil {
			t.Fatalf("build removed-route request: %v", err)
		}
		removedResponse, err := rawClient.Client.Do(removedRequest)
		if err != nil {
			t.Fatalf("request removed route: %v", err)
		}
		defer func() { _ = removedResponse.Body.Close() }()
		if removedResponse.StatusCode != http.StatusMethodNotAllowed && removedResponse.StatusCode != http.StatusNotFound {
			t.Fatalf("removed route status = %d, want 404 or 405", removedResponse.StatusCode)
		}
	})

	t.Run("status exposes process state fields", func(t *testing.T) {
		client := newSharedClient(t, apptest.WithExchangeRateLoading(true), apptest.WithExchangeRateLoadScheduleUTC("5 18 * * *"))

		response, err := client.REST().GetExchangeRateLoadingStatusWithResponse(context.Background())
		requireClientResponse(t, "get exchange-rate loading status", err, response.StatusCode(), http.StatusOK, response.Body)

		status := response.JSON200
		if !status.Enabled {
			t.Fatal("enabled = false, want true")
		}
		if status.ScheduleUtc != "5 18 * * *" {
			t.Fatalf("schedule_utc = %q, want %q", status.ScheduleUtc, "5 18 * * *")
		}
		if status.State != httpclient.ExchangeRateLoadingStatusResponseStateIdle {
			t.Fatalf("state = %q, want idle", status.State)
		}
		if status.LastStartedAt != nil || status.LastCompletedAt != nil || status.LastSuccess != nil || status.LastError != nil {
			t.Fatalf("initial terminal fields = started:%v completed:%v success:%v error:%v, want nils", status.LastStartedAt, status.LastCompletedAt, status.LastSuccess, status.LastError)
		}
		if status.RunCount != 0 || status.CompletedRunRevision != 0 {
			t.Fatalf("run counters = %d/%d, want 0/0", status.RunCount, status.CompletedRunRevision)
		}
	})

	t.Run("manual trigger records asynchronous invocation", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-03-31", "1.09000000")
		client := newSharedClient(
			t,
			apptest.WithExchangeRateLoading(false),
			apptest.WithExchangeRateProviderFactory(provider),
		)
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-03-31",
			PostedAt:      apptest.TimestampPtr("2026-04-01T12:00:00Z"),
		})

		started, err := client.REST().StartExchangeRateLoadingRunWithResponse(context.Background())
		requireClientResponse(t, "start exchange-rate loading run", err, started.StatusCode(), http.StatusAccepted, started.Body)
		if started.JSON202.OperationRunId <= 0 {
			t.Fatalf("operation_run_id = %d, want positive generated id", started.JSON202.OperationRunId)
		}
		wantStatusURL := fmt.Sprintf("/api/background-operations/exchange-rate-loading/runs/%d", started.JSON202.OperationRunId)
		if started.JSON202.StatusUrl != wantStatusURL {
			t.Fatalf("status_url = %q, want %q", started.JSON202.StatusUrl, wantStatusURL)
		}

		run := client.PollExchangeRateLoadingRun(started.JSON202.OperationRunId)
		if run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
			t.Fatalf("run outcome = %q, want succeeded; error = %v", run.Outcome, run.Error)
		}
		status := client.ExchangeRateLoadingStatus()
		if status.RunCount != 1 || status.CompletedRunRevision != 1 || status.LastSuccess == nil || !*status.LastSuccess {
			t.Fatalf("status after trigger = %+v, want one successful completed run", status)
		}
	})

	t.Run("manual trigger exposes running state until provider completes", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-03-31", "1.09000000")
		provider.BlockUntilReleased()
		client := newSharedClient(
			t,
			apptest.WithExchangeRateLoading(false),
			apptest.WithExchangeRateProviderFactory(provider),
		)
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-03-31",
			PostedAt:      apptest.TimestampPtr("2026-03-31T12:00:00Z"),
		})

		started, err := client.REST().StartExchangeRateLoadingRunWithResponse(context.Background())
		requireClientResponse(t, "start exchange-rate loading run", err, started.StatusCode(), http.StatusAccepted, started.Body)
		provider.WaitUntilBlocked(t)

		runResponse, err := client.REST().GetExchangeRateLoadingRunWithResponse(
			context.Background(),
			started.JSON202.OperationRunId,
		)
		requireClientResponse(t, "get running exchange-rate loading run", err, runResponse.StatusCode(), http.StatusOK, runResponse.Body)
		if runResponse.JSON200.Outcome != httpclient.BackgroundOperationRunOutcomeRunning || runResponse.JSON200.CompletedAt != nil {
			t.Fatalf("running run = %+v, want running with no completed_at", runResponse.JSON200)
		}

		status := client.ExchangeRateLoadingStatus()
		if status.State != httpclient.ExchangeRateLoadingStatusResponseStateRunning ||
			status.RunCount != 0 ||
			status.CompletedRunRevision != 0 {
			t.Fatalf("running status = %+v, want running with no terminal runs", status)
		}

		skipped, err := client.REST().StartExchangeRateLoadingRunWithResponse(context.Background())
		requireClientResponse(t, "start concurrent exchange-rate loading run", err, skipped.StatusCode(), http.StatusAccepted, skipped.Body)
		skippedRun := client.PollExchangeRateLoadingRun(skipped.JSON202.OperationRunId)
		if skippedRun.Outcome != httpclient.BackgroundOperationRunOutcomeSkipped {
			t.Fatalf("concurrent run outcome = %q, want skipped; error = %v", skippedRun.Outcome, skippedRun.Error)
		}

		provider.Release()
		run := client.PollExchangeRateLoadingRun(started.JSON202.OperationRunId)
		if run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
			t.Fatalf("released run outcome = %q, want succeeded; error = %v", run.Outcome, run.Error)
		}
	})

	t.Run("startup load completes when enabled", func(t *testing.T) {
		schema := apptest.AccountingSchemaName(t, "startup_exchange_rate_loading_fixture")
		cacheDir := filepath.Join(t.TempDir(), "mina")
		installFrankfurterCacheFixture(t, cacheDir)
		clock := apptest.NewFakeClock(apptest.Timestamp("2026-04-01T12:00:00Z"))
		setup := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithClock(clock),
			apptest.WithExchangeRateLoading(false),
		)
		createForeignCurrencyTransaction(t, setup, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-03-31",
			PostedAt:      apptest.TimestampPtr("2026-04-01T12:00:00Z"),
		})
		setup.Close()

		client := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithCacheDir(cacheDir),
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
		)
		status := client.PollExchangeRateLoadingStatusRevision(1)
		if status.LastSuccess == nil || !*status.LastSuccess {
			t.Fatalf("startup status = %+v, want successful startup run", status)
		}
		requireLatestRunEnvelopeTrigger(t, client, httpclient.BackgroundOperationIdExchangeRateLoading, httpclient.BackgroundOperationRunTriggerStartup)
		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-04-01")
	})

	t.Run("startup load ignores provider-only cache quote codes", func(t *testing.T) {
		schema := apptest.AccountingSchemaName(t, "startup_exchange_rate_loading_provider_quotes")
		cacheDir := filepath.Join(t.TempDir(), "mina")
		feed := frankfurterCacheRow("2024-04-02", "USDT", "1.0001") +
			frankfurterCacheRow("2024-04-02", "GGP", "0.79000000") +
			frankfurterCacheRow("2024-04-02", "EUR", "0.93000000") +
			frankfurterCacheRow("2024-04-02", "AAVE", "0.0042") +
			frankfurterCacheRow("2024-04-02", "BTC", "0.0000095123")
		clock := apptest.NewFakeClock(apptest.Timestamp("2024-04-02T12:00:00Z"))
		setup := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithClock(clock),
			apptest.WithExchangeRateLoading(false),
		)
		createForeignCurrencyTransaction(t, setup, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2024-04-02",
			PostedAt:      apptest.TimestampPtr("2024-04-02T12:00:00Z"),
		})
		setup.Close()

		client := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithCacheDir(cacheDir),
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
			apptest.WithFrankfurterCacheHTTPClient(cacheHTTPClient(func(_ *http.Request) io.ReadCloser {
				return io.NopCloser(strings.NewReader(feed))
			})),
		)
		status := client.PollExchangeRateLoadingStatusRevision(1)
		if status.LastSuccess == nil || !*status.LastSuccess {
			t.Fatalf("startup status = %+v, want successful startup run", status)
		}
		assertFrankfurterCache(t, cacheDir, feed)
		assertExchangeRateRateOnDate(t, client, "USD", "EUR", "2024-04-02", "0.93000000")
	})

	t.Run("startup rejects excess precision for an unrequested supported quote", func(t *testing.T) {
		schema := apptest.AccountingSchemaName(t, "startup_exchange_rate_loading_precision")
		cacheDir := filepath.Join(t.TempDir(), "mina")
		clock := apptest.NewFakeClock(apptest.Timestamp("2024-04-03T12:00:00Z"))
		seedExchangeRateLoadingTransaction(t, schema, clock)
		existing := frankfurterCacheRow("2024-04-02", "EUR", "0.93000000")
		writeFrankfurterCache(t, cacheDir, existing)
		feed := existing + frankfurterCacheRow("2024-04-03", "EUR", "0.94000000") +
			frankfurterCacheRow("2024-04-03", "GBP", "0.790000001")

		client := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithCacheDir(cacheDir),
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
			apptest.WithFrankfurterCacheHTTPClient(cacheHTTPClient(func(_ *http.Request) io.ReadCloser {
				return io.NopCloser(strings.NewReader(feed))
			})),
		)
		status := client.PollExchangeRateLoadingStatusRevision(1)
		if status.LastSuccess == nil || *status.LastSuccess || status.LastError == nil {
			t.Fatalf("startup status = %+v, want failed startup run", status)
		}
		assertFrankfurterCache(t, cacheDir, existing)
	})

	t.Run("startup load accepts safe partial cache and app remains usable", func(t *testing.T) {
		schema := apptest.AccountingSchemaName(t, "startup_exchange_rate_loading_partial_cache")
		cacheDir := filepath.Join(t.TempDir(), "mina")
		writeFrankfurterCache(t, cacheDir, frankfurterCacheRow("2024-04-02", "EUR", "0.93000000"))
		clock := apptest.NewFakeClock(apptest.Timestamp("2024-04-02T12:00:00Z"))
		setup := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithClock(clock),
			apptest.WithExchangeRateLoading(false),
		)
		createForeignCurrencyTransaction(t, setup, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2024-04-02",
			PostedAt:      apptest.TimestampPtr("2024-04-02T12:00:00Z"),
		})
		setup.Close()

		client := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithCacheDir(cacheDir),
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
		)
		status := client.PollExchangeRateLoadingStatusRevision(1)
		if status.LastSuccess == nil || !*status.LastSuccess {
			t.Fatalf("startup status = %+v, want successful startup run", status)
		}
		assertExchangeRateRateOnDate(t, client, "USD", "EUR", "2024-04-02", "0.93000000")

		response, err := client.REST().ListMembersWithResponse(context.Background(), nil)
		requireClientResponse(t, "list members after partial-cache startup", err, response.StatusCode(), http.StatusOK, response.Body)
	})

	t.Run("startup load replaces malformed cache with a full refetch", func(t *testing.T) {
		schema := apptest.AccountingSchemaName(t, "startup_exchange_rate_loading_malformed_cache")
		cacheDir := filepath.Join(t.TempDir(), "mina")
		clock := apptest.NewFakeClock(apptest.Timestamp("2026-04-01T12:00:00Z"))
		seedExchangeRateLoadingTransaction(t, schema, clock)
		writeFrankfurterCache(t, cacheDir,
			frankfurterCacheRow("2024-04-02", "EUR", "0.93000000")+
				frankfurterCacheRow("2024-04-01", "EUR", "0.92000000"),
		)
		refetched := frankfurterCacheRow("2024-04-02", "EUR", "0.93000000") +
			frankfurterCacheRow("2026-04-01", "EUR", "1.09000000")
		jsonRefetched := "[" + strings.TrimSpace(frankfurterCacheRow("2024-04-02", "EUR", "0.93000000")) + "," +
			strings.TrimSpace(frankfurterCacheRow("2026-04-01", "EUR", "1.09000000")) + "]"

		client := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithCacheDir(cacheDir),
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
			apptest.WithFrankfurterCacheHTTPClient(cacheHTTPClientWithContentType("application/json", func(_ *http.Request) io.ReadCloser {
				return io.NopCloser(bytes.NewBufferString(jsonRefetched))
			})),
		)
		status := client.PollExchangeRateLoadingStatusRevision(1)
		if status.LastSuccess == nil || !*status.LastSuccess {
			t.Fatalf("malformed-cache startup status = %+v, want successful startup run", status)
		}
		assertFrankfurterCache(t, cacheDir, refetched)
		assertExchangeRateRateOnDate(t, client, "USD", "EUR", "2024-04-02", "0.93000000")
	})

	t.Run("interrupted cache population preserves partial cache and later resumes", func(t *testing.T) {
		schema := apptest.AccountingSchemaName(t, "startup_exchange_rate_loading_interrupted_cache")
		cacheDir := filepath.Join(t.TempDir(), "mina")
		clock := apptest.NewFakeClock(apptest.Timestamp("2026-04-01T12:00:00Z"))
		seedExchangeRateLoadingTransaction(t, schema, clock)

		client := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithCacheDir(cacheDir),
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
			apptest.WithFrankfurterCacheHTTPClient(cacheHTTPClient(func(_ *http.Request) io.ReadCloser {
				return pipeCacheBody(func(w *io.PipeWriter) {
					writePipeString(w, frankfurterCacheRow("2024-04-02", "EUR", "0.93000000"))
					writePipeString(w, frankfurterCacheRow("2026-04-01", "EUR", "1.09000000"))
					_ = w.CloseWithError(io.ErrUnexpectedEOF)
				})
			})),
		)
		status := client.PollExchangeRateLoadingStatusRevision(1)
		if status.LastSuccess == nil || *status.LastSuccess || status.LastError == nil {
			t.Fatalf("interrupted startup status = %+v, want failed startup run", status)
		}
		assertFrankfurterCache(t, cacheDir, frankfurterCacheRow("2024-04-02", "EUR", "0.93000000"))
		assertNoFrankfurterCacheTemps(t, cacheDir)
		client.Close()

		resumedRequestFrom := make(chan string, 1)
		resumed := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithCacheDir(cacheDir),
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
			apptest.WithFrankfurterCacheHTTPClient(cacheHTTPClient(func(request *http.Request) io.ReadCloser {
				select {
				case resumedRequestFrom <- request.URL.Query().Get("from"):
				default:
				}
				return io.NopCloser(bytes.NewBufferString(
					frankfurterCacheRow("2024-04-02", "EUR", "0.93000000") +
						frankfurterCacheRow("2026-04-01", "EUR", "1.09000000"),
				))
			})),
		)
		resumedStatus := resumed.PollExchangeRateLoadingStatusRevision(1)
		if resumedStatus.LastSuccess == nil || !*resumedStatus.LastSuccess {
			t.Fatalf("resumed startup status = %+v, want successful startup run", resumedStatus)
		}
		if got := apptest.AwaitValue(t, resumedRequestFrom, "resumed provider request"); got != "2024-04-02" {
			t.Fatalf("resumed provider request from = %q, want %q", got, "2024-04-02")
		}
		assertExchangeRateRateOnDate(t, resumed, "USD", "EUR", "2024-04-02", "0.93000000")
	})

	t.Run("canceled cache population preserves safe partial cache", func(t *testing.T) {
		schema := apptest.AccountingSchemaName(t, "startup_exchange_rate_loading_canceled_cache")
		cacheDir := filepath.Join(t.TempDir(), "mina")
		clock := apptest.NewFakeClock(apptest.Timestamp("2026-04-01T12:00:00Z"))
		seedExchangeRateLoadingTransaction(t, schema, clock)
		blocked := make(chan struct{})

		client := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithCacheDir(cacheDir),
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
			apptest.WithFrankfurterCacheHTTPClient(cacheHTTPClient(func(request *http.Request) io.ReadCloser {
				return pipeCacheBody(func(w *io.PipeWriter) {
					writePipeString(w, frankfurterCacheRow("2024-04-02", "EUR", "0.93000000"))
					writePipeString(w, frankfurterCacheRow("2026-04-01", "EUR", "1.09000000"))
					close(blocked)
					<-request.Context().Done()
					_ = w.CloseWithError(request.Context().Err())
				})
			})),
		)
		apptest.AwaitSignal(t, blocked, "cache population to block")
		client.Close()

		assertFrankfurterCache(t, cacheDir, frankfurterCacheRow("2024-04-02", "EUR", "0.93000000"))
		assertNoFrankfurterCacheTemps(t, cacheDir)
	})

	t.Run("startup accepts CDN JSON and keeps it when the cache read expires", func(t *testing.T) {
		schema := apptest.AccountingSchemaName(t, "startup_exchange_rate_loading_timed_out_cache")
		cacheDir := filepath.Join(t.TempDir(), "mina")
		clock := apptest.NewFakeClock(apptest.Timestamp("2026-04-01T12:00:00Z"))
		seedExchangeRateLoadingTransaction(t, schema, clock)
		cacheClient := cacheHTTPClientWithContentType("application/json", func(_ *http.Request) io.ReadCloser {
			return pipeCacheBody(func(w *io.PipeWriter) {
				writePipeString(w, "["+frankfurterCacheRow("2024-04-02", "EUR", "0.93000000")+",")
				writePipeString(w, frankfurterCacheRow("2025-04-01", "EUR", "1.01000000")+",")
				writePipeString(w, `{"date":"2026-04-01","base":"USD"`)
				_ = w.CloseWithError(context.DeadlineExceeded)
			})
		})

		client := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithCacheDir(cacheDir),
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
			apptest.WithFrankfurterCacheHTTPClient(cacheClient),
		)
		status := client.PollExchangeRateLoadingStatusRevision(1)
		if status.LastSuccess == nil || !*status.LastSuccess {
			t.Fatalf("timed-out cache startup status = %+v, want successful startup run", status)
		}
		assertFrankfurterCache(t, cacheDir, frankfurterCacheRow("2024-04-02", "EUR", "0.93000000"))
		assertExchangeRateRateOnDate(t, client, "USD", "EUR", "2024-04-02", "0.93000000")
		assertNoFrankfurterCacheTemps(t, cacheDir)
	})

	t.Run("slow cache stream installs a final cache", func(t *testing.T) {
		schema := apptest.AccountingSchemaName(t, "startup_exchange_rate_loading_slow_cache")
		cacheDir := filepath.Join(t.TempDir(), "mina")
		clock := apptest.NewFakeClock(apptest.Timestamp("2026-04-01T12:00:00Z"))
		seedExchangeRateLoadingTransaction(t, schema, clock)
		blocked := make(chan struct{})
		requestHasDeadline := make(chan bool, 1)
		release := make(chan struct{})

		client := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithCacheDir(cacheDir),
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
			apptest.WithFrankfurterCacheHTTPClient(cacheHTTPClient(func(request *http.Request) io.ReadCloser {
				_, ok := request.Context().Deadline()
				requestHasDeadline <- ok
				return pipeCacheBody(func(w *io.PipeWriter) {
					writePipeString(w, frankfurterCacheRow("2024-04-02", "EUR", "0.93000000"))
					close(blocked)
					select {
					case <-release:
						writePipeString(w, frankfurterCacheRow("2026-04-01", "EUR", "1.09000000"))
						_ = w.Close()
					case <-request.Context().Done():
						_ = w.CloseWithError(request.Context().Err())
					}
				})
			})),
		)
		apptest.AwaitSignal(t, blocked, "cache stream to pause")
		if !apptest.AwaitValue(t, requestHasDeadline, "startup cache request deadline") {
			t.Fatal("startup cache request has no deadline")
		}
		close(release)
		status := client.PollExchangeRateLoadingStatusRevision(1)
		if status.LastSuccess == nil || !*status.LastSuccess {
			t.Fatalf("slow stream status = %+v, want successful startup run", status)
		}
		assertFrankfurterCache(t, cacheDir,
			frankfurterCacheRow("2024-04-02", "EUR", "0.93000000")+
				frankfurterCacheRow("2026-04-01", "EUR", "1.09000000"),
		)
		assertNoFrankfurterCacheTemps(t, cacheDir)
	})

	t.Run("cache population preserves competing install", func(t *testing.T) {
		schema := apptest.AccountingSchemaName(t, "startup_exchange_rate_loading_competing_cache")
		cacheDir := filepath.Join(t.TempDir(), "mina")
		clock := apptest.NewFakeClock(apptest.Timestamp("2026-04-01T12:00:00Z"))
		seedExchangeRateLoadingTransaction(t, schema, clock)
		competing := frankfurterCacheRow("2024-04-02", "EUR", "1.23000000") +
			frankfurterCacheRow("2026-04-01", "EUR", "1.45000000")

		client := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithCacheDir(cacheDir),
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
			apptest.WithFrankfurterCacheHTTPClient(cacheHTTPClient(func(_ *http.Request) io.ReadCloser {
				return pipeCacheBody(func(w *io.PipeWriter) {
					writePipeString(w, frankfurterCacheRow("2024-04-02", "EUR", "0.93000000"))
					writePipeString(w, frankfurterCacheRow("2026-04-01", "EUR", "1.09000000"))
					writeFrankfurterCache(t, cacheDir, competing)
					_ = w.Close()
				})
			})),
		)
		status := client.PollExchangeRateLoadingStatusRevision(1)
		if status.LastSuccess == nil || !*status.LastSuccess {
			t.Fatalf("competing install status = %+v, want successful startup run", status)
		}
		assertFrankfurterCache(t, cacheDir, competing)
		assertExchangeRateRateOnDate(t, client, "USD", "EUR", "2024-04-02", "1.23000000")
	})

	t.Run("cache population preserves competing resume", func(t *testing.T) {
		schema := apptest.AccountingSchemaName(t, "startup_exchange_rate_loading_competing_resume")
		cacheDir := filepath.Join(t.TempDir(), "mina")
		clock := apptest.NewFakeClock(apptest.Timestamp("2026-04-01T12:00:00Z"))
		seedExchangeRateLoadingTransaction(t, schema, clock)
		writeFrankfurterCache(t, cacheDir, frankfurterCacheRow("2024-04-02", "EUR", "0.93000000"))
		competing := frankfurterCacheRow("2024-04-02", "EUR", "1.23000000") +
			frankfurterCacheRow("2026-04-01", "EUR", "1.45000000")

		client := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithCacheDir(cacheDir),
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
			apptest.WithFrankfurterCacheHTTPClient(cacheHTTPClient(func(_ *http.Request) io.ReadCloser {
				return pipeCacheBody(func(w *io.PipeWriter) {
					writePipeString(w, frankfurterCacheRow("2024-04-02", "EUR", "0.93000000"))
					writePipeString(w, frankfurterCacheRow("2026-04-01", "EUR", "1.09000000"))
					writeFrankfurterCache(t, cacheDir, competing)
					_ = w.Close()
				})
			})),
		)
		status := client.PollExchangeRateLoadingStatusRevision(1)
		if status.LastSuccess == nil || !*status.LastSuccess {
			t.Fatalf("competing resume status = %+v, want successful startup run", status)
		}
		assertFrankfurterCache(t, cacheDir, competing)
		assertExchangeRateRateOnDate(t, client, "USD", "EUR", "2024-04-02", "1.23000000")
	})

	t.Run("startup provider failure is observable and REST remains usable", func(t *testing.T) {
		schema := apptest.AccountingSchemaName(t, "startup_exchange_rate_loading_failure_fixture")
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Fail("provider unavailable")
		setup := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithExchangeRateLoading(false),
			apptest.WithExchangeRateProviderFactory(provider),
		)
		createForeignCurrencyTransaction(t, setup, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-03-31",
			PostedAt:      apptest.TimestampPtr("2026-04-01T12:00:00Z"),
		})
		setup.Close()

		client := newSharedClient(
			t,
			apptest.WithAccountingSchema(schema),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
			apptest.WithExchangeRateProviderFactory(provider),
		)
		status := client.PollExchangeRateLoadingStatusRevision(1)
		if status.LastSuccess == nil || *status.LastSuccess || status.LastError == nil {
			t.Fatalf("startup failure status = %+v, want failed startup run", status)
		}

		created, err := client.REST().CreateExchangeRateWithResponse(context.Background(), httpclient.CreateExchangeRateRequest{
			FromCurrency:  "USD",
			ToCurrency:    "EUR",
			Rate:          "1.09000000",
			EffectiveDate: apptest.Timestamp("2026-03-31T00:00:00Z"),
		})
		requireClientResponse(t, "create exchange rate after startup loader failure", err, created.StatusCode(), http.StatusCreated, created.Body)
	})

	t.Run("recurring load follows fake-clock cron schedule", func(t *testing.T) {
		clock := apptest.NewFakeClock(apptest.Timestamp("2026-04-02T17:59:00Z"))
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Set("EUR", "2026-04-01", "1.09000000")
		client := newSharedClient(
			t,
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(true),
			apptest.WithExchangeRateLoadScheduleUTC("0 18 * * *"),
			apptest.WithExchangeRateProviderFactory(provider),
		)
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-04-01",
			PostedAt:      apptest.TimestampPtr("2026-04-01T12:00:00Z"),
		})

		client.AwaitBackgroundOperationRun(
			httpclient.BackgroundOperationIdExchangeRateLoading,
			httpclient.BackgroundOperationRunTriggerStartup,
			httpclient.BackgroundOperationRunOutcomeSucceeded,
			clock.Now(),
		)
		scheduledAt := apptest.Timestamp("2026-04-02T18:00:00Z")
		clock.WaitForDeadline(t, scheduledAt)
		clock.Advance(time.Minute)
		client.AwaitBackgroundOperationRun(
			httpclient.BackgroundOperationIdExchangeRateLoading,
			httpclient.BackgroundOperationRunTriggerScheduled,
			httpclient.BackgroundOperationRunOutcomeSucceeded,
			scheduledAt,
		)
		assertExchangeRateDateExists(t, client, "USD", "EUR", "2026-04-01")
	})

	t.Run("disabled automatic loading skips startup and recurring runs", func(t *testing.T) {
		clock := apptest.NewFakeClock(apptest.Timestamp("2026-04-02T17:59:00Z"))
		provider := apptest.NewFakeExchangeRateProvider()
		client := newSharedClient(
			t,
			apptest.WithClock(clock),
			apptest.WithOperationsEnabled(true),
			apptest.WithExchangeRateLoading(false),
			apptest.WithExchangeRateLoadScheduleUTC("0 18 * * *"),
			apptest.WithExchangeRateProviderFactory(provider),
		)

		clock.Advance(2 * time.Minute)
		status := client.ExchangeRateLoadingStatus()
		if status.RunCount != 0 || status.CompletedRunRevision != 0 {
			t.Fatalf("disabled status = %+v, want no automatic runs", status)
		}
	})

	t.Run("provider failure is observable and regular exchange-rate CRUD still works", func(t *testing.T) {
		provider := apptest.NewFakeExchangeRateProvider()
		provider.Fail("provider unavailable")
		client := newSharedClient(
			t,
			apptest.WithExchangeRateLoading(false),
			apptest.WithExchangeRateProviderFactory(provider),
		)
		transaction := createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-04-01",
			PostedAt:      apptest.TimestampPtr("2026-04-01T12:00:00Z"),
		})
		assertRecordAmountBaseNil(t, transaction, transaction.Records[0].AccountId)
		assertRecordAmountBaseNil(t, transaction, transaction.Records[1].AccountId)
		createSourceExchangeRate(t, client, "EUR", "2026-04-01T00:00:00Z", "2.00000000")

		started, err := client.REST().StartExchangeRateLoadingRunWithResponse(context.Background())
		requireClientResponse(t, "start failing exchange-rate loading run", err, started.StatusCode(), http.StatusAccepted, started.Body)
		status := client.PollExchangeRateLoadingStatusRevision(1)
		if status.LastSuccess == nil || *status.LastSuccess || status.LastError == nil {
			t.Fatalf("failure status = %+v, want visible failure", status)
		}
		run := client.PollExchangeRateLoadingRun(started.JSON202.OperationRunId)
		if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed || run.Error == nil || *run.Error != "provider unavailable" {
			t.Fatalf("failure run = %+v, want failed run with provider error", run)
		}
		daily := client.AwaitDailyExchangeRateCount(1)
		if daily.JSON200.ExchangeRates[0].ToCurrency != "EUR" || daily.JSON200.ExchangeRates[0].Rate != "2.00000000" {
			t.Fatalf("daily rates after provider failure = %+v, want EUR rate 2.00000000", daily.JSON200)
		}
		read, err := client.REST().GetTransactionWithResponse(context.Background(), transaction.TransactionId, nil)
		requireClientResponse(t, "read transaction after provider failure", err, read.StatusCode(), http.StatusOK, read.Body)
		assertRecordAmountBase(t, *read.JSON200, transaction.Records[0].AccountId, "-5.00000000")
		assertRecordAmountBase(t, *read.JSON200, transaction.Records[1].AccountId, "5.00000000")

		created, err := client.REST().CreateExchangeRateWithResponse(context.Background(), httpclient.CreateExchangeRateRequest{
			FromCurrency:  "USD",
			ToCurrency:    "EUR",
			Rate:          "1.09000000",
			EffectiveDate: apptest.Timestamp("2026-03-31T00:00:00Z"),
		})
		requireClientResponse(t, "create exchange rate after loader failure", err, created.StatusCode(), http.StatusCreated, created.Body)
	})

	t.Run("transient provider failure is observable", func(t *testing.T) {
		provider := apptest.NewUnavailableExchangeRateProvider()
		client := newSharedClient(
			t,
			apptest.WithExchangeRateLoading(false),
			apptest.WithExchangeRateProviderFactory(provider),
		)
		createForeignCurrencyTransaction(t, client, foreignCurrencyTransaction{
			Currency:      "EUR",
			InitiatedDate: "2026-03-31",
			PostedAt:      apptest.TimestampPtr("2026-04-01T12:00:00Z"),
		})

		started, err := client.REST().StartExchangeRateLoadingRunWithResponse(context.Background())
		requireClientResponse(t, "start transient failing exchange-rate loading run", err, started.StatusCode(), http.StatusAccepted, started.Body)
		run := client.PollExchangeRateLoadingRun(started.JSON202.OperationRunId)
		if run.Outcome != httpclient.BackgroundOperationRunOutcomeFailed {
			t.Fatalf("transient failure run outcome = %q, want failed; error = %v", run.Outcome, run.Error)
		}
		if run.Error == nil || *run.Error != "exchange-rate provider unavailable" {
			t.Fatalf("transient failure run error = %v, want provider unavailable", run.Error)
		}
	})
}

func requireLatestRunEnvelopeTrigger(t *testing.T, client *apptest.Client, operationID httpclient.BackgroundOperationId, trigger httpclient.BackgroundOperationRunTrigger) {
	t.Helper()

	limit := 1
	response, err := client.REST().ListBackgroundOperationRunEnvelopesWithResponse(
		context.Background(),
		&httpclient.ListBackgroundOperationRunEnvelopesParams{
			Limit:       &limit,
			OperationId: &operationID,
		},
	)
	requireClientResponse(t, "list operation run envelopes", err, response.StatusCode(), http.StatusOK, response.Body)
	if len(response.JSON200.Runs) != 1 {
		t.Fatalf("run envelopes = %+v, want one latest run", response.JSON200)
	}
	if response.JSON200.Runs[0].Trigger != trigger {
		t.Fatalf("trigger = %q, want %q", response.JSON200.Runs[0].Trigger, trigger)
	}
}

func installFrankfurterCacheFixture(t *testing.T, cacheDir string) string {
	t.Helper()

	cachePath := filepath.Join(cacheDir, "frankfurter-usd-rates.ndjson")
	fixture, err := os.ReadFile(frankfurterCacheFixturePath(t))
	if err != nil {
		t.Fatalf("read Frankfurter cache fixture: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(cachePath), 0o755); err != nil {
		t.Fatalf("create Frankfurter cache fixture dir: %v", err)
	}
	if err := os.WriteFile(cachePath, fixture, 0o644); err != nil {
		t.Fatalf("write Frankfurter cache fixture: %v", err)
	}

	return cachePath
}

func frankfurterCacheFixturePath(t *testing.T) string {
	t.Helper()

	_, file, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("resolve test file path")
	}

	return filepath.Join(filepath.Dir(file), "..", "testdata", "frankfurter-usd-rates.ndjson")
}

func seedExchangeRateLoadingTransaction(t *testing.T, schema string, clock *apptest.FakeClock) {
	t.Helper()

	setup := newSharedClient(
		t,
		apptest.WithAccountingSchema(schema),
		apptest.WithClock(clock),
		apptest.WithExchangeRateLoading(false),
	)
	createForeignCurrencyTransaction(t, setup, foreignCurrencyTransaction{
		Currency:      "EUR",
		InitiatedDate: "2024-04-02",
		PostedAt:      apptest.TimestampPtr("2024-04-02T12:00:00Z"),
	})
	setup.Close()
}

func frankfurterCacheRow(date string, quote string, rate string) string {
	return fmt.Sprintf(`{"date":%q,"base":"USD","quote":%q,"rate":%s}`+"\n", date, quote, rate)
}

func writeFrankfurterCache(t *testing.T, cacheDir string, contents string) string {
	t.Helper()

	cachePath := filepath.Join(cacheDir, "frankfurter-usd-rates.ndjson")
	if err := os.MkdirAll(filepath.Dir(cachePath), 0o755); err != nil {
		t.Fatalf("create Frankfurter cache fixture dir: %v", err)
	}
	if err := os.WriteFile(cachePath, []byte(contents), 0o644); err != nil {
		t.Fatalf("write Frankfurter cache fixture: %v", err)
	}

	return cachePath
}

func assertFrankfurterCache(t *testing.T, cacheDir string, want string) {
	t.Helper()

	got, err := os.ReadFile(filepath.Join(cacheDir, "frankfurter-usd-rates.ndjson"))
	if err != nil {
		t.Fatalf("read Frankfurter cache: %v", err)
	}
	if string(got) != want {
		t.Fatalf("Frankfurter cache = %q, want %q", string(got), want)
	}
}

func assertNoFrankfurterCacheTemps(t *testing.T, cacheDir string) {
	t.Helper()

	matches, err := filepath.Glob(filepath.Join(cacheDir, ".frankfurter-usd-rates.ndjson.*.tmp"))
	if err != nil {
		t.Fatalf("glob Frankfurter cache temp files: %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("Frankfurter cache temp files = %v, want none", matches)
	}
}

type cacheRoundTripFunc func(*http.Request) (*http.Response, error)

func (f cacheRoundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func cacheHTTPClient(body func(*http.Request) io.ReadCloser) *http.Client {
	return cacheHTTPClientWithContentType("", body)
}

func cacheHTTPClientWithContentType(contentType string, body func(*http.Request) io.ReadCloser) *http.Client {
	return &http.Client{
		Transport: cacheRoundTripFunc(func(request *http.Request) (*http.Response, error) {
			header := make(http.Header)
			if contentType != "" {
				header.Set("Content-Type", contentType)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       body(request),
				Header:     header,
				Request:    request,
			}, nil
		}),
	}
}

func pipeCacheBody(write func(*io.PipeWriter)) io.ReadCloser {
	reader, writer := io.Pipe()
	go write(writer)

	return reader
}

func writePipeString(writer *io.PipeWriter, value string) {
	if _, err := writer.Write([]byte(value)); err != nil {
		_ = writer.CloseWithError(err)
	}
}

func requireClientResponse(t *testing.T, label string, err error, got int, want int, body []byte) {
	t.Helper()

	if err != nil {
		t.Fatalf("%s request: %v", label, err)
	}
	if got != want {
		t.Fatalf("%s status = %d, want %d; body %s", label, got, want, body)
	}
}

func TestEuroFrankfurterCache(t *testing.T) {
	schema := apptest.WithAccountingSchema(apptest.AccountingSchemaName(t, "euro_cache"))
	dir := t.TempDir()
	usd := frankfurterCacheRow("2026-04-02", "EUR", "0.93")
	writeFrankfurterCache(t, dir, usd)
	clock := apptest.WithClock(apptest.NewFakeClock(apptest.Timestamp("2026-04-02T12:00:00Z")))
	feed := `{"date":"2026-04-02","base":"EUR","quote":"USD","rate":1.2}` + "\n"
	options := []apptest.Option{schema, clock, apptest.WithCacheDir(dir), apptest.WithOperationsEnabled(true), apptest.WithExchangeRateLoading(true), apptest.WithFrankfurterCacheHTTPClient(cacheHTTPClient(func(req *http.Request) io.ReadCloser {
		if req.URL.Query().Get("base") != "EUR" {
			t.Errorf("request %s", req.URL)
		}
		return io.NopCloser(strings.NewReader(feed))
	}))}
	setup := newSharedClient(t, append(options, apptest.WithFreshHousehold())...)
	initializeEuro(t, setup)
	if status := setup.PollExchangeRateLoadingStatusRevision(1); status.LastSuccess == nil || !*status.LastSuccess {
		t.Fatalf("interactive EUR startup %+v", status)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "frankfurter-eur-rates.ndjson")); err != nil || string(data) != feed {
		t.Fatalf("interactive EUR cache %q: %v", data, err)
	}
	createForeignCurrencyTransaction(t, setup, foreignCurrencyTransaction{Currency: "USD", InitiatedDate: "2026-04-02"})
	setup.Close()
	client := newSharedClient(t, options...)
	status := client.PollExchangeRateLoadingStatusRevision(1)
	if status.LastSuccess == nil || !*status.LastSuccess {
		t.Fatalf("EUR load %+v", status)
	}
	assertFrankfurterCache(t, dir, usd)
	assertExchangeRateRateOnDate(t, client, "EUR", "USD", "2026-04-02", "1.20000000")
}
