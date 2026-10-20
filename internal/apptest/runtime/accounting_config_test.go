package runtime_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestAccountingConfigDiscoveryReplacementAndValidation(t *testing.T) {
	client := apptest.New(t, apptest.WithAccountingConfigFixture(7, 0))
	ctx := context.Background()
	listed, err := client.REST().ListAccountingConfigWithResponse(ctx)
	requireClientResponse(t, "discover accounting configuration", err, listed.StatusCode(), http.StatusOK, listed.Body)
	if len(listed.JSON200.Sections) != 2 || listed.JSON200.Sections[0].Section != "exchange-rate-source" || listed.JSON200.Sections[1].Section != "reporting-policy" {
		t.Fatalf("discovered sections = %+v", listed.JSON200.Sections)
	}
	for _, record := range listed.JSON200.Sections {
		if record.Revision != 1 {
			t.Fatalf("initial revision of %s = %d", record.Section, record.Revision)
		}
	}
	get, err := client.REST().GetAccountingConfigWithResponse(ctx, "reporting-policy")
	requireClientResponse(t, "read reporting policy", err, get.StatusCode(), http.StatusOK, get.Body)
	if string(get.JSON200.Value) != `{"threshold":7}` {
		t.Fatalf("initial reporting policy = %s", get.JSON200.Value)
	}

	for _, value := range []string{`{"threshold":0}`, `{"threshold":1,"unknown":true}`, `{"threshold":"1"}`} {
		invalid, err := client.REST().ReplaceAccountingConfigWithResponse(ctx, "reporting-policy", httpclient.AccountingConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(value)})
		requireClientResponse(t, "reject invalid accounting configuration", err, invalid.StatusCode(), http.StatusBadRequest, invalid.Body)
	}
	unknown, err := client.REST().ReplaceAccountingConfigWithResponse(ctx, "unregistered", httpclient.AccountingConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{}`)})
	requireClientResponse(t, "reject unregistered section", err, unknown.StatusCode(), http.StatusNotFound, unknown.Body)
	unknownRead, err := client.REST().GetAccountingConfigWithResponse(ctx, "unregistered")
	requireClientResponse(t, "reject unregistered section read", err, unknownRead.StatusCode(), http.StatusNotFound, unknownRead.Body)
	unchanged, err := client.REST().ListAccountingConfigWithResponse(ctx)
	requireClientResponse(t, "discover configuration after rejected requests", err, unchanged.StatusCode(), http.StatusOK, unchanged.Body)
	if !reflect.DeepEqual(unchanged.JSON200, listed.JSON200) {
		t.Fatalf("configuration changed after rejected requests: got %+v, want %+v", unchanged.JSON200, listed.JSON200)
	}

	const exact = `{"threshold":9007199254740993}`
	replaced, err := client.REST().ReplaceAccountingConfigWithResponse(ctx, "reporting-policy", httpclient.AccountingConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(exact)})
	requireClientResponse(t, "replace reporting policy", err, replaced.StatusCode(), http.StatusOK, replaced.Body)
	if replaced.JSON200.Revision != 2 || string(replaced.JSON200.Value) != exact {
		t.Fatalf("replaced reporting policy = %+v", replaced.JSON200)
	}
	noOp, err := client.REST().ReplaceAccountingConfigWithResponse(ctx, "reporting-policy", httpclient.AccountingConfigReplaceRequest{ExpectedRevision: 2, Value: json.RawMessage(`{ "threshold" : 9007199254740993 }`)})
	requireClientResponse(t, "canonical no-op", err, noOp.StatusCode(), http.StatusOK, noOp.Body)
	if noOp.JSON200.Revision != 2 || string(noOp.JSON200.Value) != exact {
		t.Fatalf("canonical no-op = %+v", noOp.JSON200)
	}
	stale, err := client.REST().ReplaceAccountingConfigWithResponse(ctx, "reporting-policy", httpclient.AccountingConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"threshold":9}`)})
	requireClientResponse(t, "reject stale revision", err, stale.StatusCode(), http.StatusPreconditionFailed, stale.Body)

	provider, err := client.REST().ReplaceAccountingConfigWithResponse(ctx, "exchange-rate-source", httpclient.AccountingConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"mode":"manual"}`)})
	requireClientResponse(t, "replace provider-related section", err, provider.StatusCode(), http.StatusOK, provider.Body)
	if provider.JSON200.Revision != 2 {
		t.Fatalf("provider-related revision = %d", provider.JSON200.Revision)
	}
	current, err := client.REST().ListAccountingConfigWithResponse(ctx)
	requireClientResponse(t, "read effective configuration", err, current.StatusCode(), http.StatusOK, current.Body)
	if string(current.JSON200.Sections[0].Value) != `{"mode":"manual"}` || string(current.JSON200.Sections[1].Value) != exact {
		t.Fatalf("effective configuration = %+v", current.JSON200.Sections)
	}
	if string(listed.JSON200.Sections[1].Value) != `{"threshold":7}` {
		t.Fatalf("earlier discovery snapshot changed after replacement: %+v", listed.JSON200.Sections[1])
	}
}

func TestConcurrentAccountingConfigReplacementRejectsLostUpdate(t *testing.T) {
	client := apptest.New(t, apptest.WithAccountingConfigFixture(7, 0))
	ctx := context.Background()
	type outcome struct {
		status int
		body   string
		err    error
	}
	request := func(value string) func(httpclient.RequestEditorFn) outcome {
		return func(editor httpclient.RequestEditorFn) outcome {
			response, err := client.REST().ReplaceAccountingConfigWithResponse(ctx, "reporting-policy", httpclient.AccountingConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(value)}, editor)
			if err != nil {
				return outcome{err: err}
			}
			return outcome{status: response.StatusCode(), body: string(response.Body)}
		}
	}
	results := apptest.RunConcurrentRequests(t, request(`{"threshold":11}`), request(`{"threshold":12}`))
	successes, stale := 0, 0
	for _, result := range results {
		if result.err != nil {
			t.Fatalf("concurrent request: %v", result.err)
		}
		switch result.status {
		case http.StatusOK:
			successes++
		case http.StatusPreconditionFailed:
			stale++
		default:
			t.Fatalf("concurrent status = %d, body %s", result.status, result.body)
		}
	}
	if successes != 1 || stale != 1 {
		t.Fatalf("concurrent outcomes: %d succeeded, %d stale", successes, stale)
	}
	current, err := client.REST().GetAccountingConfigWithResponse(ctx, "reporting-policy")
	requireClientResponse(t, "read concurrent winner", err, current.StatusCode(), http.StatusOK, current.Body)
	if current.JSON200.Revision != 2 {
		t.Fatalf("winner revision = %d", current.JSON200.Revision)
	}
}

func TestAccountingConfigPersistsAcrossReopenAndBackup(t *testing.T) {
	ctx := context.Background()
	database := filepath.Join(t.TempDir(), "household.duckdb")
	backupDir := filepath.Join(t.TempDir(), "backups")
	client := apptest.New(t, apptest.WithDatabasePath(database), apptest.WithBackupFileDirectory(backupDir), apptest.WithAccountingConfigFixture(7, 0))
	replaced, err := client.REST().ReplaceAccountingConfigWithResponse(ctx, "reporting-policy", httpclient.AccountingConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"threshold":13}`)})
	requireClientResponse(t, "store portable configuration", err, replaced.StatusCode(), http.StatusOK, replaced.Body)
	started, err := client.REST().StartDatabaseBackupRunWithResponse(ctx)
	requireClientResponse(t, "back up portable configuration", err, started.StatusCode(), http.StatusAccepted, started.Body)
	if run := client.PollDatabaseBackupRun(started.JSON202.OperationRunId); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
		t.Fatalf("backup outcome = %q", run.Outcome)
	}
	client.Close()
	withoutDefinitions := apptest.New(t, apptest.WithDatabasePath(database))
	hidden, err := withoutDefinitions.REST().ListAccountingConfigWithResponse(ctx)
	requireClientResponse(t, "read without registered feature", err, hidden.StatusCode(), http.StatusOK, hidden.Body)
	if len(hidden.JSON200.Sections) != 0 {
		t.Fatalf("unregistered persisted sections leaked into discovery: %+v", hidden.JSON200.Sections)
	}
	withoutDefinitions.Close()
	reopened := apptest.New(t, apptest.WithDatabasePath(database), apptest.WithAccountingConfigFixture(99, 0))
	reopened.AssertAccountingConfigValue("reporting-policy", `{"threshold":13}`, 2)
	reopened.Close()
	files := providerBackupFiles(t, backupDir)
	if len(files) != 1 {
		t.Fatalf("backup files = %v", files)
	}
	restored := apptest.New(t, apptest.WithDatabasePath(filepath.Join(backupDir, files[0])), apptest.WithAccountingConfigFixture(99, 0))
	restored.AssertAccountingConfigValue("reporting-policy", `{"threshold":13}`, 2)
}

func TestAccountingConfigFullValidationChecksRegisteredPayload(t *testing.T) {
	ctx := context.Background()
	database := filepath.Join(t.TempDir(), "household.duckdb")
	client := apptest.New(t, apptest.WithDatabasePath(database), apptest.WithAccountingConfigFixture(7, 0))
	replaced, err := client.REST().ReplaceAccountingConfigWithResponse(ctx, "reporting-policy", httpclient.AccountingConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"threshold":13}`)})
	requireClientResponse(t, "store previously valid payload", err, replaced.StatusCode(), http.StatusOK, replaced.Body)
	client.Close()
	_, err = apptest.NewResult(t, apptest.WithDatabasePath(database), apptest.WithStartupValidation("full"), apptest.WithAccountingConfigFixture(7, 10))
	if err == nil || !strings.Contains(err.Error(), "threshold exceeds supported maximum") {
		t.Fatalf("full validation error = %v, want registered payload finding", err)
	}
}

func TestAccountingConfigAuditOmitsBodies(t *testing.T) {
	client := apptest.New(t, apptest.WithAccountingConfigFixture(7, 0))
	ctx := context.Background()
	valid, err := client.REST().ReplaceAccountingConfigWithResponse(ctx, "reporting-policy", httpclient.AccountingConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"threshold":8}`)})
	requireClientResponse(t, "store audited accounting configuration", err, valid.StatusCode(), http.StatusOK, valid.Body)
	if valid.JSON200 == nil || string(valid.JSON200.Value) != `{"threshold":8}` || valid.JSON200.Revision != 2 {
		t.Fatalf("successful public response = %s, want replaced value and revision", valid.Body)
	}
	const secret = "synthetic-test-secret"
	for _, testCase := range []struct {
		name string
		body string
	}{
		{name: "secret inside value", body: `{"expected_revision":2,"value":{"threshold":9,"credential":"` + secret + `"}}`},
		{name: "unexpected top-level secret", body: `{"expected_revision":2,"value":{"threshold":9},"credential":"` + secret + `"}`},
		{name: "non-object body", body: `[]`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			invalid, err := client.REST().ReplaceAccountingConfigWithResponse(ctx, "reporting-policy", httpclient.AccountingConfigReplaceRequest{}, func(_ context.Context, request *http.Request) error {
				request.Body = io.NopCloser(strings.NewReader(testCase.body))
				request.ContentLength = int64(len(testCase.body))
				return nil
			})
			requireClientResponse(t, "reject invalid configuration body", err, invalid.StatusCode(), http.StatusBadRequest, invalid.Body)
			if invalid.JSON400 == nil {
				t.Fatalf("rejected public response = %s, want JSON error", invalid.Body)
			}
		})
	}
	operation := "replaceAccountingConfig"
	entries := listAPIAuditEntries(t, client, &httpclient.ListAPIAuditEntriesParams{OperationId: &operation})
	if entries.TotalCount != 4 || len(entries.Entries) != 4 {
		t.Fatalf("configuration audit entries = %+v, want 4", entries)
	}
	statuses := map[int]int{}
	for _, entry := range entries.Entries {
		if entry.OperationId != operation || entry.Method != http.MethodPut || entry.RequestUri != "/api/accounting-config/reporting-policy" || entry.ClientSurface != httpclient.Rest || entry.OccurredAt.IsZero() || entry.DurationMicroseconds < 0 {
			t.Fatalf("configuration audit metadata = %+v", entry)
		}
		if entry.RequestJsonPresent || entry.RequestJson != nil || entry.ResponseJsonPresent || entry.ResponseJson != nil {
			t.Fatalf("configuration audit retained a body: %+v", entry)
		}
		statuses[entry.ResponseStatus]++
	}
	if statuses[http.StatusOK] != 1 || statuses[http.StatusBadRequest] != 3 {
		t.Fatalf("configuration audit statuses = %+v, want one success and three rejections", statuses)
	}
}

func TestAccountingConfigIsolatedAcrossDatabasesWithSameHostSettings(t *testing.T) {
	ctx := context.Background()
	directory := t.TempDir()
	first := apptest.New(t, apptest.WithDatabasePath(filepath.Join(directory, "first.duckdb")), apptest.WithAccountingConfigFixture(7, 0))
	second := apptest.New(t, apptest.WithDatabasePath(filepath.Join(directory, "second.duckdb")), apptest.WithAccountingConfigFixture(7, 0))
	response, err := first.REST().ReplaceAccountingConfigWithResponse(ctx, "reporting-policy", httpclient.AccountingConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"threshold":21}`)})
	requireClientResponse(t, "change first database", err, response.StatusCode(), http.StatusOK, response.Body)
	first.AssertAccountingConfigValue("reporting-policy", `{"threshold":21}`, 2)
	second.AssertAccountingConfigValue("reporting-policy", `{"threshold":7}`, 1)
}
