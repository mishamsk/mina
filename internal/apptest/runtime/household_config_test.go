package runtime_test

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestHouseholdConfigDiscoveryReplacementAndValidation(t *testing.T) {
	client := apptest.New(t, apptest.WithHouseholdConfigFixture(apptest.HouseholdConfigFixture{ReportingDefault: 7}))
	ctx := context.Background()
	listed, err := client.REST().ListHouseholdConfigWithResponse(ctx)
	requireClientResponse(t, "discover household config", err, listed.StatusCode(), http.StatusOK, listed.Body)
	if len(listed.JSON200.Sections) != 5 || listed.JSON200.Sections[1].Section != "exchange-rate-source" || listed.JSON200.Sections[3].Section != apptest.InflationIndexSection || listed.JSON200.Sections[4].Section != "reporting-policy" {
		t.Fatalf("discovered sections = %+v", listed.JSON200.Sections)
	}
	for _, record := range listed.JSON200.Sections {
		if record.Revision != 1 {
			t.Fatalf("initial revision of %s = %d", record.Section, record.Revision)
		}
	}
	get, err := client.REST().GetHouseholdConfigWithResponse(ctx, "reporting-policy")
	requireClientResponse(t, "read reporting policy", err, get.StatusCode(), http.StatusOK, get.Body)
	if string(get.JSON200.Value) != `{"threshold":7}` {
		t.Fatalf("initial reporting policy = %s", get.JSON200.Value)
	}

	for _, value := range []string{`{"threshold":0}`, `{"threshold":1,"unknown":true}`, `{"threshold":"1"}`} {
		invalid, err := client.REST().ReplaceHouseholdConfigWithResponse(ctx, "reporting-policy", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(value)})
		requireClientResponse(t, "reject invalid household config", err, invalid.StatusCode(), http.StatusBadRequest, invalid.Body)
	}
	unknown, err := client.REST().ReplaceHouseholdConfigWithResponse(ctx, "unregistered", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{}`)})
	requireClientResponse(t, "reject unregistered section", err, unknown.StatusCode(), http.StatusNotFound, unknown.Body)
	unknownRead, err := client.REST().GetHouseholdConfigWithResponse(ctx, "unregistered")
	requireClientResponse(t, "reject unregistered section read", err, unknownRead.StatusCode(), http.StatusNotFound, unknownRead.Body)
	unchanged, err := client.REST().ListHouseholdConfigWithResponse(ctx)
	requireClientResponse(t, "discover configuration after rejected requests", err, unchanged.StatusCode(), http.StatusOK, unchanged.Body)
	if !reflect.DeepEqual(unchanged.JSON200, listed.JSON200) {
		t.Fatalf("configuration changed after rejected requests: got %+v, want %+v", unchanged.JSON200, listed.JSON200)
	}

	const exact = `{"threshold":9007199254740993}`
	replaced, err := client.REST().ReplaceHouseholdConfigWithResponse(ctx, "reporting-policy", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(exact)})
	requireClientResponse(t, "replace reporting policy", err, replaced.StatusCode(), http.StatusOK, replaced.Body)
	if replaced.JSON200.Revision != 2 || string(replaced.JSON200.Value) != exact {
		t.Fatalf("replaced reporting policy = %+v", replaced.JSON200)
	}
	noOp, err := client.REST().ReplaceHouseholdConfigWithResponse(ctx, "reporting-policy", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 2, Value: json.RawMessage(`{ "threshold" : 9007199254740993 }`)})
	requireClientResponse(t, "canonical no-op", err, noOp.StatusCode(), http.StatusOK, noOp.Body)
	if noOp.JSON200.Revision != 2 || string(noOp.JSON200.Value) != exact {
		t.Fatalf("canonical no-op = %+v", noOp.JSON200)
	}
	stale, err := client.REST().ReplaceHouseholdConfigWithResponse(ctx, "reporting-policy", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"threshold":9}`)})
	requireClientResponse(t, "reject stale revision", err, stale.StatusCode(), http.StatusPreconditionFailed, stale.Body)

	provider, err := client.REST().ReplaceHouseholdConfigWithResponse(ctx, "exchange-rate-source", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"mode":"manual"}`)})
	requireClientResponse(t, "replace provider-related section", err, provider.StatusCode(), http.StatusOK, provider.Body)
	if provider.JSON200.Revision != 2 {
		t.Fatalf("provider-related revision = %d", provider.JSON200.Revision)
	}
	current, err := client.REST().ListHouseholdConfigWithResponse(ctx)
	requireClientResponse(t, "read effective configuration", err, current.StatusCode(), http.StatusOK, current.Body)
	if string(current.JSON200.Sections[1].Value) != `{"mode":"manual"}` || string(current.JSON200.Sections[4].Value) != exact {
		t.Fatalf("effective configuration = %+v", current.JSON200.Sections)
	}
}

func TestConcurrentHouseholdConfigReplacementRejectsLostUpdate(t *testing.T) {
	client := apptest.New(t, apptest.WithHouseholdConfigFixture(apptest.HouseholdConfigFixture{ReportingDefault: 7}))
	ctx := context.Background()
	type outcome struct {
		status int
		body   string
		err    error
	}
	request := func(value string) func(httpclient.RequestEditorFn) outcome {
		return func(editor httpclient.RequestEditorFn) outcome {
			response, err := client.REST().ReplaceHouseholdConfigWithResponse(ctx, "reporting-policy", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(value)}, editor)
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
	current, err := client.REST().GetHouseholdConfigWithResponse(ctx, "reporting-policy")
	requireClientResponse(t, "read concurrent winner", err, current.StatusCode(), http.StatusOK, current.Body)
	if current.JSON200.Revision != 2 {
		t.Fatalf("winner revision = %d", current.JSON200.Revision)
	}
}

func TestHouseholdConfigPersistsAcrossReopenAndBackup(t *testing.T) {
	ctx := context.Background()
	database := filepath.Join(t.TempDir(), "household.duckdb")
	backupDir := filepath.Join(t.TempDir(), "backups")
	client := apptest.New(t, apptest.WithFreshHousehold(), apptest.WithDatabasePath(database), apptest.WithBackupFileDirectory(backupDir), apptest.WithHouseholdConfigFixture(apptest.HouseholdConfigFixture{ReportingDefault: 7}))
	initializeEuro(t, client)
	replaced, err := client.REST().ReplaceHouseholdConfigWithResponse(ctx, "reporting-policy", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"threshold":13}`)})
	requireClientResponse(t, "store household config", err, replaced.StatusCode(), http.StatusOK, replaced.Body)
	started, err := client.REST().StartDatabaseBackupRunWithResponse(ctx)
	requireClientResponse(t, "back up household config", err, started.StatusCode(), http.StatusAccepted, started.Body)
	if run := client.PollDatabaseBackupRun(started.JSON202.OperationRunId); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
		t.Fatalf("backup outcome = %q", run.Outcome)
	}
	client.Close()
	withoutDefinitions := apptest.New(t, apptest.WithDatabasePath(database), apptest.WithStartupValidation("full"))
	hidden, err := withoutDefinitions.REST().ListHouseholdConfigWithResponse(ctx)
	requireClientResponse(t, "read without registered feature", err, hidden.StatusCode(), http.StatusOK, hidden.Body)
	if len(hidden.JSON200.Sections) != 3 || hidden.JSON200.Sections[2].Section != apptest.InflationIndexSection {
		t.Fatalf("unregistered persisted sections leaked into discovery: %+v", hidden.JSON200.Sections)
	}
	hiddenRead, err := withoutDefinitions.REST().GetHouseholdConfigWithResponse(ctx, "reporting-policy")
	requireClientResponse(t, "read stored section without registered feature", err, hiddenRead.StatusCode(), http.StatusNotFound, hiddenRead.Body)
	hiddenReplace, err := withoutDefinitions.REST().ReplaceHouseholdConfigWithResponse(ctx, "reporting-policy", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 2, Value: json.RawMessage(`{"threshold":14}`)})
	requireClientResponse(t, "replace stored section without registered feature", err, hiddenReplace.StatusCode(), http.StatusNotFound, hiddenReplace.Body)
	withoutDefinitions.Close()
	reopened := apptest.New(t, apptest.WithDatabasePath(database), apptest.WithHouseholdConfigFixture(apptest.HouseholdConfigFixture{ReportingDefault: 99}))
	reopened.AssertHouseholdConfigValue("reporting-policy", `{"threshold":13}`, 2)
	reopened.AssertHouseholdConfigValue("base-currency", `{"currency":"EUR"}`, 1)
	reopened.AssertHouseholdConfigValue("inflation-country", `{"country":"DE"}`, 1)
	reopened.Close()
	files := providerBackupFiles(t, backupDir)
	if len(files) != 1 {
		t.Fatalf("backup files = %v", files)
	}
	restored := apptest.New(t, apptest.WithDatabasePath(filepath.Join(backupDir, files[0])), apptest.WithHouseholdConfigFixture(apptest.HouseholdConfigFixture{ReportingDefault: 99}))
	restored.AssertHouseholdConfigValue("reporting-policy", `{"threshold":13}`, 2)
	restored.AssertHouseholdConfigValue("base-currency", `{"currency":"EUR"}`, 1)
	restored.AssertHouseholdConfigValue("inflation-country", `{"country":"DE"}`, 1)
}

func TestHouseholdConfigFullValidationAcceptsWhatTheCurrentValidatorAccepts(t *testing.T) {
	ctx := context.Background()
	database := filepath.Join(t.TempDir(), "household.duckdb")
	client := apptest.New(t, apptest.WithDatabasePath(database), apptest.WithHouseholdConfigFixture(apptest.HouseholdConfigFixture{ReportingDefault: 7}))
	replaced, err := client.REST().ReplaceHouseholdConfigWithResponse(ctx, "reporting-policy", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"threshold":13}`)})
	requireClientResponse(t, "store value under the first definition", err, replaced.StatusCode(), http.StatusOK, replaced.Body)
	client.Close()

	extended := apptest.New(t, apptest.WithDatabasePath(database), apptest.WithStartupValidation("full"), apptest.WithHouseholdConfigFixture(apptest.HouseholdConfigFixture{ReportingDefault: 7, ReportingRounding: true}))
	extended.AssertHouseholdConfigValue("reporting-policy", `{"threshold":13}`, 2)
	extended.Close()

	_, err = apptest.NewResult(t, apptest.WithDatabasePath(database), apptest.WithStartupValidation("full"), apptest.WithHouseholdConfigFixture(apptest.HouseholdConfigFixture{ReportingDefault: 7, ReportingMaximum: 10}))
	if err == nil || !strings.Contains(err.Error(), "threshold exceeds supported maximum") {
		t.Fatalf("full validation error = %v, want registered payload finding", err)
	}
}

func TestHouseholdConfigRefusesSectionNamesOutsideKebabCase(t *testing.T) {
	for _, section := range []string{"reporting_policy", "Reporting-policy"} {
		t.Run(section, func(t *testing.T) {
			_, err := apptest.NewResult(t, apptest.WithHouseholdConfigFixture(apptest.HouseholdConfigFixture{ReportingDefault: 7, ReportingSection: section}))
			if err == nil || !strings.Contains(err.Error(), "invalid household config definition") {
				t.Fatalf("composition error = %v, want refused section name", err)
			}
		})
	}
}

func TestHouseholdConfigAuditKeepsOnlyAcceptedReplacementBodies(t *testing.T) {
	client := apptest.New(t, apptest.WithHouseholdConfigFixture(apptest.HouseholdConfigFixture{ReportingDefault: 7}))
	ctx := context.Background()
	valid, err := client.REST().ReplaceHouseholdConfigWithResponse(ctx, "reporting-policy", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"threshold":8}`)})
	requireClientResponse(t, "store audited household config", err, valid.StatusCode(), http.StatusOK, valid.Body)
	if valid.JSON200 == nil || string(valid.JSON200.Value) != `{"threshold":8}` || valid.JSON200.Revision != 2 {
		t.Fatalf("successful public response = %s, want replaced value and revision", valid.Body)
	}
	const secret = "synthetic-test-secret"
	for _, testCase := range []struct {
		name    string
		section string
		body    string
		status  int
	}{
		{name: "secret inside value", section: "reporting-policy", body: `{"expected_revision":2,"value":{"threshold":9,"credential":"` + secret + `"}}`, status: http.StatusBadRequest},
		{name: "unexpected top-level secret", section: "reporting-policy", body: `{"expected_revision":2,"value":{"threshold":9},"credential":"` + secret + `"}`, status: http.StatusBadRequest},
		{name: "non-object body", section: "reporting-policy", body: `[]`, status: http.StatusBadRequest},
		{name: "unknown section", section: "unregistered", body: `{"expected_revision":1,"value":{"credential":"` + secret + `"}}`, status: http.StatusNotFound},
		{name: "stale revision", section: "reporting-policy", body: `{"expected_revision":1,"value":{"threshold":9}}`, status: http.StatusPreconditionFailed},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			rejected, err := client.REST().ReplaceHouseholdConfigWithBodyWithResponse(ctx, testCase.section, "application/json", strings.NewReader(testCase.body))
			requireClientResponse(t, "reject configuration replacement", err, rejected.StatusCode(), testCase.status, rejected.Body)
			if rejected.JSON400 == nil && rejected.JSON404 == nil && rejected.JSON412 == nil {
				t.Fatalf("rejected public response = %s, want JSON error", rejected.Body)
			}
		})
	}
	operation := "replaceHouseholdConfig"
	entries := listAPIAuditEntries(t, client, &httpclient.ListAPIAuditEntriesParams{OperationId: &operation})
	if entries.TotalCount != 6 || len(entries.Entries) != 6 {
		t.Fatalf("configuration audit entries = %+v, want 6", entries)
	}
	statuses := map[int]int{}
	for _, entry := range entries.Entries {
		if entry.OperationId != operation || entry.Method != http.MethodPut || !strings.HasPrefix(entry.RequestUri, "/api/household-config/") || entry.ClientSurface != httpclient.Rest || entry.OccurredAt.IsZero() || entry.DurationMicroseconds < 0 {
			t.Fatalf("configuration audit metadata = %+v", entry)
		}
		statuses[entry.ResponseStatus]++
		if entry.ResponseStatus == http.StatusOK {
			requestJSON, requestErr := json.Marshal(entry.RequestJson)
			responseJSON, responseErr := json.Marshal(entry.ResponseJson)
			if !entry.RequestJsonPresent || !entry.ResponseJsonPresent || requestErr != nil || responseErr != nil ||
				string(requestJSON) != `{"expected_revision":1,"value":{"threshold":8}}` ||
				string(responseJSON) != `{"revision":2,"section":"reporting-policy","value":{"threshold":8}}` {
				t.Fatalf("accepted replacement audit bodies = request %s response %s, entry %+v", requestJSON, responseJSON, entry)
			}
			continue
		}
		if entry.RequestJsonPresent || entry.RequestJson != nil || entry.ResponseJsonPresent || entry.ResponseJson != nil {
			t.Fatalf("rejected replacement audit retained a body: %+v", entry)
		}
	}
	if statuses[http.StatusOK] != 1 || statuses[http.StatusBadRequest] != 3 || statuses[http.StatusNotFound] != 1 || statuses[http.StatusPreconditionFailed] != 1 {
		t.Fatalf("configuration audit statuses = %+v, want one success and five rejections", statuses)
	}
}

func TestHouseholdConfigIsolatedAcrossDatabasesWithSameHostSettings(t *testing.T) {
	ctx := context.Background()
	directory := t.TempDir()
	first := apptest.New(t, apptest.WithDatabasePath(filepath.Join(directory, "first.duckdb")), apptest.WithHouseholdConfigFixture(apptest.HouseholdConfigFixture{ReportingDefault: 7}))
	second := apptest.New(t, apptest.WithDatabasePath(filepath.Join(directory, "second.duckdb")), apptest.WithHouseholdConfigFixture(apptest.HouseholdConfigFixture{ReportingDefault: 7}))
	response, err := first.REST().ReplaceHouseholdConfigWithResponse(ctx, "reporting-policy", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"threshold":21}`)})
	requireClientResponse(t, "change first database", err, response.StatusCode(), http.StatusOK, response.Body)
	first.AssertHouseholdConfigValue("reporting-policy", `{"threshold":21}`, 2)
	second.AssertHouseholdConfigValue("reporting-policy", `{"threshold":7}`, 1)
}

func initializeEuro(t *testing.T, client *apptest.Client) {
	t.Helper()
	res, err := client.REST().InitializeHouseholdWithResponse(t.Context(), httpclient.InitializationRequest{BaseCurrency: apptest.StringPtr("EUR"), InflationCountry: apptest.StringPtr("DE")})
	requireClientResponse(t, "initialize EUR", err, res.StatusCode(), 200, res.Body)
}

func TestConcurrentHouseholdSetup(t *testing.T) {
	client := apptest.New(t, apptest.WithFreshHousehold())
	rest := client.REST()
	ctx := t.Context()
	trailing, err := rest.InitializeHouseholdWithBodyWithResponse(ctx, "application/json", strings.NewReader(`{} {"base_currency":"EUR"}`))
	requireClientResponse(t, "trailing setup document", err, trailing.StatusCode(), 400, trailing.Body)
	for _, codes := range [][2]string{{"C::BTC", "US"}, {"usd", "US"}, {"EUR", "ZZ"}, {"EUR", "de"}, {"EUR", "UK"}} {
		res, err := rest.InitializeHouseholdWithResponse(ctx, httpclient.InitializationRequest{BaseCurrency: &codes[0], InflationCountry: &codes[1]})
		requireClientResponse(t, "invalid codes", err, res.StatusCode(), 400, res.Body)
	}
	status, err := rest.GetInitializationWithResponse(ctx)
	if err != nil || status.JSON200 == nil || status.JSON200.Initialized {
		t.Fatalf("partial setup %+v %v", status, err)
	}
	attempt := func(currency, country string) func(httpclient.RequestEditorFn) int {
		return func(editor httpclient.RequestEditorFn) int {
			res, err := rest.InitializeHouseholdWithResponse(ctx, httpclient.InitializationRequest{BaseCurrency: &currency, InflationCountry: &country}, editor)
			if err != nil {
				return 0
			}
			return res.StatusCode()
		}
	}
	outcomes := apptest.RunConcurrentRequests(t, attempt("EUR", "DE"), attempt("GBP", "GB"))
	if outcomes[0] == 200 && outcomes[1] == 409 {
		client.AssertHouseholdConfigValue("base-currency", `{"currency":"EUR"}`, 1)
		client.AssertHouseholdConfigValue("inflation-country", `{"country":"DE"}`, 1)
	} else if outcomes[1] == 200 && outcomes[0] == 409 {
		client.AssertHouseholdConfigValue("base-currency", `{"currency":"GBP"}`, 1)
		client.AssertHouseholdConfigValue("inflation-country", `{"country":"GB"}`, 1)
	} else {
		t.Fatalf("setup outcomes %v", outcomes)
	}
	for section, value := range map[string]string{"base-currency": `{"currency":"USD"}`, "inflation-country": `{"country":"US"}`} {
		res, err := rest.ReplaceHouseholdConfigWithResponse(ctx, section, httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(value)})
		requireClientResponse(t, "locked "+section, err, res.StatusCode(), 400, res.Body)
	}
	client.ChooseInflationArea("0000")
}

func TestFreshSchemaInExistingFile(t *testing.T) {
	db := apptest.WithDatabasePath(filepath.Join(t.TempDir(), "households.duckdb"))
	apptest.New(t, db, apptest.WithAccountingSchema("Épargne")).Close()
	for range 2 {
		client := apptest.New(t, db, apptest.WithAccountingSchema("épargne"), apptest.WithFreshHousehold(), apptest.WithStartupValidation("full"))
		status, err := client.REST().GetInitializationWithResponse(t.Context())
		if err != nil || status.JSON200 == nil || status.JSON200.Initialized {
			t.Fatalf("fresh status %+v %v", status, err)
		}
		client.Close()
	}
	upper := apptest.New(t, db, apptest.WithAccountingSchema("ÉPARGNE"), apptest.WithFreshHousehold())
	upper.AssertHouseholdConfigValue("base-currency", `{"currency":"USD"}`, 1)
}
