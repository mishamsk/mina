package runtime_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestInflationIndexLoadsAtStartupAndOnItsDailyUTCSchedule(t *testing.T) {
	clock := apptest.NewFakeClock(apptest.Timestamp("2026-08-14T12:00:00Z"))
	fake := apptest.NewFakeBLS()
	setMonthly(fake, nationalSeries, "2026-05", "320", "321")
	schema := apptest.AccountingSchemaName(t, "inflation_startup_schedule")
	setup := newSharedClient(t, apptest.WithAccountingSchema(schema), apptest.WithClock(clock), apptest.WithFakeBLS(fake))
	setup.ChooseInflationArea("0000")
	setup.Close()

	client := newSharedClient(t,
		apptest.WithAccountingSchema(schema), apptest.WithClock(clock), apptest.WithFakeBLS(fake),
		apptest.WithOperationsEnabled(true), apptest.WithInflationIndexLoading(true),
	)
	operations, err := client.REST().ListBackgroundOperationsWithResponse(context.Background())
	requireClientResponse(t, "list operations with inflation index loading", err, operations.StatusCode(), http.StatusOK, operations.Body)
	loading := requireOperationSummary(t, operations.JSON200.Operations, httpclient.BackgroundOperationIdInflationIndexLoading)
	if loading.Links.Status != "/api/background-operations/inflation-index-loading/status" ||
		loading.Links.StartRun != "/api/background-operations/inflation-index-loading/runs" ||
		loading.Links.Run != "/api/background-operations/inflation-index-loading/runs/{operation_run_id}" ||
		loading.Links.Runs != "/api/background-operations/runs?operation_id=inflation-index-loading" {
		t.Fatalf("inflation index loading links = %+v", loading.Links)
	}
	client.AwaitBackgroundOperationRun(
		httpclient.BackgroundOperationIdInflationIndexLoading,
		httpclient.BackgroundOperationRunTriggerStartup,
		httpclient.BackgroundOperationRunOutcomeSucceeded,
		clock.Now(),
	)
	clock.WaitForPendingDeadlineWaits(t, 3)
	status := client.InflationIndexLoadingStatus()
	if !status.Enabled || status.ScheduleUtc != "0 15 * * *" || status.RunCount != 1 {
		t.Fatalf("status after the startup run = %+v", status)
	}
	requireCoverage(t, client.InflationIndex("", ""), httpclient.Ready, "2026-05", "2026-06")

	fake.Set(nationalSeries, "2026-07", "322")
	scheduledAt := apptest.Timestamp("2026-08-14T15:00:00Z")
	clock.WaitForDeadline(t, scheduledAt)
	clock.Advance(3 * time.Hour)
	client.AwaitBackgroundOperationRun(
		httpclient.BackgroundOperationIdInflationIndexLoading,
		httpclient.BackgroundOperationRunTriggerScheduled,
		httpclient.BackgroundOperationRunOutcomeSucceeded,
		scheduledAt,
	)
	requireCoverage(t, client.InflationIndex("", ""), httpclient.Ready, "2026-05", "2026-07")

	if run := client.LoadInflationIndex(); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded || run.Trigger != httpclient.BackgroundOperationRunTriggerManual {
		t.Fatalf("manual run with automatic loading on = %+v", run)
	}
}

func TestInflationIndexLoadingTurnedOffRunsOnlyWhenStartedManually(t *testing.T) {
	clock := apptest.NewFakeClock(apptest.Timestamp("2026-08-14T14:59:00Z"))
	fake := apptest.NewFakeBLS()
	setMonthly(fake, nationalSeries, "2026-05", "320")
	schema := apptest.AccountingSchemaName(t, "inflation_automatic_off")
	setup := newSharedClient(t, apptest.WithAccountingSchema(schema), apptest.WithClock(clock), apptest.WithFakeBLS(fake))
	setup.ChooseInflationArea("0000")
	setup.Close()

	client := newSharedClient(t,
		apptest.WithAccountingSchema(schema), apptest.WithClock(clock), apptest.WithFakeBLS(fake),
		apptest.WithOperationsEnabled(true), apptest.WithInflationIndexLoading(false),
	)
	client.AwaitBackgroundOperationRun(
		httpclient.BackgroundOperationIdRecurringCatchUp,
		httpclient.BackgroundOperationRunTriggerStartup,
		httpclient.BackgroundOperationRunOutcomeSucceeded,
		clock.Now(),
	)
	// Only audit-log compaction and recurring catch-up wait on a schedule; an inflation schedule would make a third wait.
	clock.WaitForPendingDeadlineWaits(t, 2)
	clock.Advance(2 * time.Minute)
	clock.WaitForPendingDeadlineWaits(t, 2)
	status := client.InflationIndexLoadingStatus()
	if status.Enabled || status.ScheduleUtc != "0 15 * * *" || status.RunCount != 0 || len(fake.Requests()) != 0 {
		t.Fatalf("status with automatic loading off = %+v after %d BLS requests", status, len(fake.Requests()))
	}
	if run := client.LoadInflationIndex(); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
		t.Fatalf("manual run with automatic loading off = %+v", run)
	}
	requireCoverage(t, client.InflationIndex("", ""), httpclient.Ready, "2026-05", "2026-05")
}

func TestInflationIndexManualLoadWorksInTheOneShotProfile(t *testing.T) {
	fake := apptest.NewFakeBLS()
	setMonthly(fake, nationalSeries, "2026-05", "320")
	client := apptest.New(t, apptest.WithFakeBLS(fake), apptest.WithOneShotExecutionProfile(), apptest.WithInflationIndexLoading(true))
	client.ChooseInflationArea("0000")
	if run := client.LoadInflationIndex(); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
		t.Fatalf("one-shot manual run = %+v", run)
	}
	if requests := len(fake.Requests()); requests != 1 {
		t.Fatalf("one-shot BLS requests = %d, want only the manual run", requests)
	}
}

func TestSettingsShowTheInflationGroup(t *testing.T) {
	client := apptest.New(t)
	response, err := client.REST().GetSettingsWithResponse(context.Background())
	requireSettingsResponse(t, err, response.StatusCode(), response.Body)
	group := settingsGroup(t, response.JSON200.Groups, "inflation", "Inflation", 35)
	automatic := settingsField(t, group.Fields, "inflation.automatic_loading_enabled", 10)
	if automatic.Control != httpclient.Boolean || automatic.Value != "false" || automatic.Label != "Automatic loading" {
		t.Fatalf("automatic loading setting = %+v", automatic)
	}
	schedule := settingsField(t, group.Fields, "inflation.load_schedule_utc", 20)
	if schedule.Value != "0 15 * * *" || schedule.Source != httpclient.Default {
		t.Fatalf("load schedule setting = %+v", schedule)
	}
	baseURL := settingsField(t, group.Fields, "inflation.bls.base_url", 30)
	if baseURL.Value != "https://api.bls.gov/publicAPI/v2" || baseURL.Source != httpclient.Default {
		t.Fatalf("BLS base URL setting = %+v", baseURL)
	}
	if len(group.Fields) != 3 {
		t.Fatalf("inflation settings = %+v, want three fields", group.Fields)
	}
}
