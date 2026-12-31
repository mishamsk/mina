package runtime_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

const defaultOverviewDefinition = `{"id":"overview","title":"Overview",` +
	`"header":{"eyebrow":"Household pulse","help":"Current balance-account standing and the newest ledger activity."},"widgets":[` +
	`{"id":"flow","kind":"flow_report","config":{}},` +
	`{"id":"balances","kind":"balances","config":{}},` +
	`{"id":"month_pulse","kind":"month_pulse","width":"narrow","config":{}},` +
	`{"id":"recent_activity","kind":"transactions","width":"wide","config":{"form":"preview","limit":8}}]}`

func putPage(t *testing.T, client *apptest.Client, id string, definition string) httpclient.PageRecord {
	t.Helper()
	response, err := client.REST().PutPageWithBodyWithResponse(context.Background(), id, "application/json", strings.NewReader(definition))
	requireClientResponse(t, "store page "+id, err, response.StatusCode(), http.StatusOK, response.Body)
	return *response.JSON200
}

func getPage(t *testing.T, client *apptest.Client, id string, params *httpclient.GetPageParams) httpclient.PageRecord {
	t.Helper()
	response, err := client.REST().GetPageWithResponse(context.Background(), id, params)
	requireClientResponse(t, "read page "+id, err, response.StatusCode(), http.StatusOK, response.Body)
	return *response.JSON200
}

func listPages(t *testing.T, client *apptest.Client) []httpclient.PageSummary {
	t.Helper()
	response, err := client.REST().ListPagesWithResponse(context.Background())
	requireClientResponse(t, "list pages", err, response.StatusCode(), http.StatusOK, response.Body)
	return response.JSON200.Pages
}

func requireDefinition(t *testing.T, label string, got json.RawMessage, want string) {
	t.Helper()
	var gotValue, wantValue any
	if err := json.Unmarshal(got, &gotValue); err != nil {
		t.Fatalf("%s: decode definition %s: %v", label, got, err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("%s: decode expected definition: %v", label, err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Fatalf("%s definition = %s, want %s", label, got, want)
	}
}

func TestPagesServeDefaultsOverridesAndCustomPages(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()
	defaultView := httpclient.PageViewModeDefault

	pages := listPages(t, client)
	if len(pages) != len(builtinPageCatalog) || pages[0] != (httpclient.PageSummary{Id: "overview", Title: "Overview", Source: httpclient.PageSourceDefault}) {
		t.Fatalf("pages on an empty store = %+v", pages)
	}
	initial := getPage(t, client, "overview", nil)
	requireDefinition(t, "default overview", initial.Definition, defaultOverviewDefinition)
	if initial.Source != httpclient.PageSourceDefault || len(initial.Notices) != 0 {
		t.Fatalf("default overview record = %+v", initial)
	}

	const reportOnly = `{"id":"overview","title":"Overview","widgets":[{"id":"flow","kind":"flow_report","config":{"grain":"month","period_count":2,"named_series_count":10,"anchor_date":"2026-05-31"}}]}`
	stored := putPage(t, client, "overview", reportOnly)
	requireDefinition(t, "stored overview", stored.Definition, reportOnly)
	if stored.Source != httpclient.PageSourceOverride {
		t.Fatalf("stored overview source = %q", stored.Source)
	}
	requireDefinition(t, "read overridden overview", getPage(t, client, "overview", nil).Definition, reportOnly)
	original := getPage(t, client, "overview", &httpclient.GetPageParams{View: &defaultView})
	requireDefinition(t, "default view under override", original.Definition, defaultOverviewDefinition)
	if original.Source != httpclient.PageSourceDefault {
		t.Fatalf("default view source = %q", original.Source)
	}

	// An identical copy of the default is still a stored override until deleted.
	putPage(t, client, "overview", defaultOverviewDefinition)
	requireDefinition(t, "frozen copy", getPage(t, client, "overview", nil).Definition, defaultOverviewDefinition)
	if pages := listPages(t, client); pages[0].Source != httpclient.PageSourceOverride {
		t.Fatalf("copy of the default listed as %+v", pages[0])
	}
	deleted, err := client.REST().DeletePageWithResponse(ctx, "overview")
	requireClientResponse(t, "reset overview", err, deleted.StatusCode(), http.StatusNoContent, deleted.Body)
	if reset := getPage(t, client, "overview", nil); reset.Source != httpclient.PageSourceDefault {
		t.Fatalf("overview after reset = %+v", reset)
	}
	again, err := client.REST().DeletePageWithResponse(ctx, "overview")
	requireClientResponse(t, "reset overview without a stored row", err, again.StatusCode(), http.StatusNotFound, again.Body)

	putPage(t, client, "custom_review", `{"id":"custom_review","title":"Alpha","widgets":[{"id":"balances","kind":"balances","config":{}}]}`)
	putPage(t, client, "custom_budget", `{"id":"custom_budget","title":"Review","widgets":[{"id":"pulse","kind":"month_pulse","config":{}}]}`)
	putPage(t, client, "custom_alpha", `{"id":"custom_alpha","title":"review","widgets":[{"id":"pulse","kind":"month_pulse","config":{}}]}`)
	putPage(t, client, "custom_a", `{"id":"custom_a","title":"Σ","widgets":[{"id":"pulse","kind":"month_pulse","config":{}}]}`)
	putPage(t, client, "custom_b", `{"id":"custom_b","title":"ς","widgets":[{"id":"pulse","kind":"month_pulse","config":{}}]}`)
	wantOrder := append(slices.Clone(builtinPageCatalog), "custom_review", "custom_alpha", "custom_budget", "custom_a", "custom_b")
	gotOrder := []string{}
	for _, page := range listPages(t, client) {
		gotOrder = append(gotOrder, page.Id)
	}
	if !reflect.DeepEqual(gotOrder, wantOrder) {
		t.Fatalf("page order = %v, want built-ins then customs by case-folded title and ID %v", gotOrder, wantOrder)
	}
	if custom := getPage(t, client, "custom_review", nil); custom.Source != httpclient.PageSourceCustom {
		t.Fatalf("custom page source = %q", custom.Source)
	}

	for _, read := range []struct {
		id     string
		params *httpclient.GetPageParams
	}{
		{id: "custom_review", params: &httpclient.GetPageParams{View: &defaultView}},
		{id: "custom_missing"},
		{id: "unknown"},
	} {
		missing, err := client.REST().GetPageWithResponse(ctx, read.id, read.params)
		requireClientResponse(t, "read missing page "+read.id, err, missing.StatusCode(), http.StatusNotFound, missing.Body)
	}
	removed, err := client.REST().DeletePageWithResponse(ctx, "custom_review")
	requireClientResponse(t, "delete custom page", err, removed.StatusCode(), http.StatusNoContent, removed.Body)
	gone, err := client.REST().GetPageWithResponse(ctx, "custom_review", nil)
	requireClientResponse(t, "read deleted custom page", err, gone.StatusCode(), http.StatusNotFound, gone.Body)
}

func TestPagePreservesOmissionsAndAuthoredText(t *testing.T) {
	database := filepath.Join(t.TempDir(), "pages.duckdb")
	client := apptest.New(t, apptest.WithDatabasePath(database))
	client.Scenario().CategoryWithIntent("Food:Groceries", httpclient.CategoryEconomicIntentExpense)
	const definition = `{"id":"custom_review","title":"Review <weekly> & more","primary_widget":"flow","widgets":[` +
		`{"id":"flow","kind":"flow_report","width":"wide","config":{"excluded_contributor_id":[],"inflation_adjustment":"cpi"}},` +
		`{"id":"recent","kind":"transactions","config":{"limit":3,"form":"preview","filter":"category:\"Food:*\"  and initiated>=-29d"}}]}`
	stored := putPage(t, client, "custom_review", definition)
	requireDefinition(t, "stored definition", stored.Definition, definition)
	client.Close()

	reopened := apptest.New(t, apptest.WithDatabasePath(database), apptest.WithStartupValidation("full"))
	requireDefinition(t, "reopened definition", getPage(t, reopened, "custom_review", nil).Definition, definition)
}

func TestPageRootFieldsRoundTripAndRejectNull(t *testing.T) {
	client := newSharedClient(t)
	client.Scenario().Category("Food:Groceries")
	root := map[string]string{
		"id":             `"custom_desk"`,
		"title":          `"Desk"`,
		"header":         `{"eyebrow":"Weekly","help":"Read on Sunday.","entity_title":true,"action":{"label":"Accounts","target":{"link":"/accounts"}}}`,
		"scope":          `{"source":"fixed","entity_kind":"category","scope_kind":"group","path":"Food"}`,
		"primary_widget": `"list"`,
		"widgets": `[{"id":"list","kind":"transactions","width":"full","title":"Food","show_header":true,"show_add":false,"fill":false,"controls":"filters","scope":{"source":"shell"},"config":{"form":"full"}},` +
			`{"id":"filters","kind":"controls","config":{}},{"id":"total","kind":"sql","config":{"query":"SELECT 1 AS total;","display":"table"}}]`,
	}
	page := func(changed string, value string) string {
		fields := []string{}
		for _, field := range slices.Sorted(maps.Keys(root)) {
			if field != changed {
				fields = append(fields, fmt.Sprintf("%q:%s", field, root[field]))
			}
		}
		if changed != "" {
			fields = append(fields, fmt.Sprintf("%q:%s", changed, value))
		}
		return "{" + strings.Join(fields, ",") + "}"
	}
	complete := page("", "")
	putPage(t, client, "custom_desk", complete)
	requireDefinition(t, "every root field", getPage(t, client, "custom_desk", nil).Definition, complete)

	for _, field := range append(slices.Sorted(maps.Keys(root)), "footer") {
		message := `"message":"` + field + ": "
		if field == "footer" {
			message = `property \"footer\" is unsupported`
		}
		response, err := client.REST().PutPageWithBodyWithResponse(t.Context(), "custom_desk", "application/json", strings.NewReader(page(field, "null")))
		requireNoTransportError(t, "null "+field, err)
		requireRequestError(t, "null "+field, response.StatusCode(), response.Body, http.StatusBadRequest, "invalid_request", message)
	}
	requireDefinition(t, "after rejected writes", getPage(t, client, "custom_desk", nil).Definition, complete)
}

func TestPagePutRejectsInvalidDefinitionsByField(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()
	account := client.Scenario().AccountWithType("Merchants:Grocer", httpclient.WritableAccountTypeFlow).AccountId
	const valid = `{"id":"overview","title":"Overview","widgets":[{"id":"flow","kind":"flow_report","config":{}}]}`
	putPage(t, client, "overview", valid)
	widget := func(kind string, config string) string {
		return `{"id":"overview","title":"Overview","widgets":[{"id":"w","kind":"` + kind + `","config":` + config + `}]}`
	}
	for _, testCase := range []struct {
		name     string
		id       string
		body     string
		fragment string
	}{
		{name: "unresolved exclusion", body: widget("flow_report", `{"exclude_category_path":["Housing:Mortgage"]}`), fragment: "widgets[0].config.exclude_category_path[0]"},
		{name: "nonchild", body: widget("flow_report", `{"include_category_path":["Housing"],"excluded_contributor_id":["category:Housing:Mortgage:Principal"]}`), fragment: "widgets[0].config.excluded_contributor_id[0]"},
		{name: "empty selection array", body: widget("flow_report", `{"include_tag_id":[]}`), fragment: "widgets[0].config.include_tag_id"},
		{name: "duplicate path", body: widget("flow_report", `{"include_category_path":["Food","Food"]}`), fragment: "widgets[0].config.include_category_path"},
		{name: "invalid path", body: widget("flow_report", `{"exclude_tag_path":["Home::Work"]}`), fragment: "widgets[0].config.exclude_tag_path[0]"},
		{name: "single category with intent", body: widget("flow_report", `{"economic_intent":"expense","include_category_id":[1],"breakdown":"categories"}`), fragment: "widgets[0].config.breakdown"},
		{name: "unknown nested key", body: widget("flow_report", `{"grain":"month","bogus":1}`), fragment: "widgets[0].config.bogus"},
		{name: "monthly period count of one", body: widget("flow_report", `{"grain":"month","period_count":1}`), fragment: "widgets[0].config.period_count: month period_count must be between 2 and 24"},
		{name: "year period count below three", body: widget("flow_report", `{"grain":"year","period_count":2}`), fragment: "widgets[0].config.period_count"},
		{name: "named series below five", body: widget("flow_report", `{"named_series_count":4}`), fragment: "widgets[0].config.named_series_count"},
		{name: "future anchor", body: widget("flow_report", `{"anchor_date":"2026-08-15"}`), fragment: "widgets[0].config.anchor_date"},
		{name: "base month without cpi", body: widget("flow_report", `{"inflation_base_period":"2026-01"}`), fragment: "widgets[0].config.inflation_base_period"},
		{name: "contributor outside breakdown", body: widget("flow_report", `{"excluded_contributor_id":["account:1"]}`), fragment: "widgets[0].config.excluded_contributor_id[0]: must be other or a category contributor identity"},
		{name: "missing contributor account", body: widget("flow_report", `{"breakdown":"accounts","excluded_contributor_id":["other","account:999"]}`), fragment: "widgets[0].config.excluded_contributor_id[1]: account #999 is not active"},
		{name: "null field", body: widget("flow_report", `{"grain":null}`), fragment: "widgets[0].config.grain"},
		{name: "non-empty empty config", body: widget("balances", `{"x":1}`), fragment: "widgets[0].config.x"},
		{name: "unsupported kind", body: widget("unknown_widget", `{}`), fragment: `widgets[0].kind: unsupported widget kind "unknown_widget"`},
		{name: "preview limit above eight", body: widget("transactions", `{"form":"preview","limit":9}`), fragment: "widgets[0].config.limit"},
		{name: "filter syntax", body: widget("transactions", `{"form":"preview","limit":3,"filter":"category:"}`), fragment: "widgets[0].config.filter"},
		{name: "missing filter ID", body: widget("transactions", `{"form":"preview","limit":3,"filter":"account:#999"}`), fragment: "widgets[0].config.filter: account #999 is not active"},
		{name: "unresolved filter name", body: widget("transactions", `{"form":"preview","limit":3,"filter":"category:\"Food:Groceries\""}`), fragment: `widgets[0].config.filter: category "Food:Groceries" is not active`},
		{name: "unpopulated filter path", body: widget("transactions", `{"form":"preview","limit":3,"filter":"not tag:\"Trips:*\""}`), fragment: `widgets[0].config.filter: tag path "Trips" has no active tag at or under it`},
		{name: "path and body IDs differ", id: "custom_review", body: valid, fragment: "id:"},
		{name: "custom ID pattern", id: "Custom_X", body: `{"id":"Custom_X","title":"X","widgets":[{"id":"w","kind":"balances","config":{}}]}`, fragment: "id:"},
		{name: "blank title", body: `{"id":"overview","title":"  ","widgets":[{"id":"w","kind":"balances","config":{}}]}`, fragment: "title"},
		{name: "no widgets", body: `{"id":"overview","title":"Overview","widgets":[]}`, fragment: "widgets"},
		{name: "duplicate widget IDs", body: `{"id":"overview","title":"Overview","widgets":[{"id":"w","kind":"balances","config":{}},{"id":"w","kind":"month_pulse","config":{}}]}`, fragment: "widgets[1].id"},
		{name: "primary not on page", body: `{"id":"overview","title":"Overview","primary_widget":"x","widgets":[{"id":"w","kind":"balances","config":{}}]}`, fragment: "primary_widget"},
		{name: "unknown top-level property", body: `{"id":"overview","title":"Overview","editable":true,"widgets":[{"id":"w","kind":"balances","config":{}}]}`, fragment: "editable"},
		{name: "incomplete definition with trailing JSON", body: `{"id":"overview","title":"Overview"} {}`, fragment: "invalid JSON request body"},
		{name: "trailing JSON", body: widget("balances", `{}`) + " {}", fragment: "invalid JSON request body"},
		{name: "malformed JSON", body: `{"id":`, fragment: "invalid JSON request body"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			id := testCase.id
			if id == "" {
				id = "overview"
			}
			rejected, err := client.REST().PutPageWithBodyWithResponse(ctx, id, "application/json", strings.NewReader(testCase.body))
			requireClientResponse(t, "reject invalid page", err, rejected.StatusCode(), http.StatusBadRequest, rejected.Body)
			if rejected.JSON400 == nil || rejected.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest || !strings.Contains(rejected.JSON400.Error.Message, testCase.fragment) {
				t.Fatalf("rejection = %s, want invalid_request naming %q", rejected.Body, testCase.fragment)
			}
		})
	}
	requireDefinition(t, "overview after rejected writes", getPage(t, client, "overview", nil).Definition, valid)
	putPage(t, client, "overview", fmt.Sprintf(`{"id":"overview","title":"Overview","widgets":[{"id":"flow","kind":"flow_report","config":{"breakdown":"accounts","excluded_contributor_id":["account:%d"]}}]}`, account))
}

func TestPageReferencesFollowIDsAndWarnWhenPathsVanish(t *testing.T) {
	database := filepath.Join(t.TempDir(), "pages.duckdb")
	client := apptest.New(t, apptest.WithDatabasePath(database))
	ctx := context.Background()
	groceries := client.Scenario().CategoryWithIntent("Food:Groceries", httpclient.CategoryEconomicIntentExpense).CategoryId
	avery := client.Scenario().Member("Avery").MemberId
	pantry := client.Scenario().AccountWithType("Merchants:Pantry", httpclient.WritableAccountTypeFlow).AccountId
	definition := fmt.Sprintf(`{"id":"custom_review","title":"Review","widgets":[`+
		`{"id":"balances","kind":"balances","config":{}},`+
		`{"id":"food","kind":"transactions","config":{"form":"preview","limit":5,"filter":"category:\"Food:*\" or category:#%d or (category:\"Food:*\" and member:Avery)"}},`+
		`{"id":"not_food","kind":"transactions","config":{"form":"preview","limit":5,"filter":"not category:\"Food:*\""}},`+
		`{"id":"not_pantry","kind":"transactions","config":{"form":"preview","limit":3,"filter":"not account:#%d"}},`+
		`{"id":"flow","kind":"flow_report","config":{"breakdown":"accounts","excluded_contributor_id":["account:%d"]}}]}`, groceries, pantry, pantry)
	putPage(t, client, "custom_review", definition)
	if notices := getPage(t, client, "custom_review", nil).Notices; len(notices) != 0 {
		t.Fatalf("notices before changes = %+v", notices)
	}

	restructureCategories(t, client, "Food", "Meals")
	deletedAccount, err := client.REST().DeleteAccountWithResponse(ctx, pantry)
	requireClientResponse(t, "delete referenced account", err, deletedAccount.StatusCode(), http.StatusNoContent, deletedAccount.Body)
	renamed, err := client.REST().UpdateMemberWithResponse(ctx, avery, httpclient.UpdateMemberRequest{Name: "Blair"})
	requireClientResponse(t, "rename member named inside a nested AND", err, renamed.StatusCode(), http.StatusOK, renamed.Body)
	moved := getPage(t, client, "custom_review", nil)
	requireDefinition(t, "definition keeps authored text after moves", moved.Definition, definition)
	want := []httpclient.PageNotice{
		{WidgetId: "food", Field: "filter", Message: `category path "Food" has no active category at or under it`, Reference: `the missing category group “Food”.`},
		{WidgetId: "food", Field: "filter", Message: `member "Avery" is not active`, Reference: `the missing member “Avery”.`},
		{WidgetId: "not_food", Field: "filter", Message: `category path "Food" has no active category at or under it; under not, the filter can match every row`, Reference: `the missing category group “Food”. This condition can match every transaction.`},
		{WidgetId: "not_pantry", Field: "filter", Message: fmt.Sprintf("account #%d is not active; under not, the filter can match every row", pantry), Reference: "a missing account. This condition can match every transaction."},
		{WidgetId: "flow", Field: "excluded_contributor_id[0]", Message: fmt.Sprintf("account #%d is not active", pantry), Reference: "a missing account."},
	}
	if !reflect.DeepEqual(moved.Notices, want) {
		t.Fatalf("notices after moves = %+v, want %+v", moved.Notices, want)
	}
	client.Close()

	reopened, err := apptest.NewResult(t, apptest.WithDatabasePath(database), apptest.WithStartupValidation("full"))
	if err != nil {
		t.Fatalf("full startup validation with dangling page references = %v, want warnings only", err)
	}
	reopened.Scenario().CategoryWithIntent("Food:Snacks", httpclient.CategoryEconomicIntentExpense)
	recovered := getPage(t, reopened, "custom_review", nil)
	requireDefinition(t, "unchanged after path reuse", recovered.Definition, definition)
	if wantRecovered := []httpclient.PageNotice{want[1], want[3], want[4]}; !reflect.DeepEqual(recovered.Notices, wantRecovered) {
		t.Fatalf("notices after path reuse = %+v, want %+v", recovered.Notices, wantRecovered)
	}
	repaired := strings.NewReplacer("member:Avery", "member:Blair", fmt.Sprintf("not account:#%d", pantry), "account:*", fmt.Sprintf(`"account:%d"`, pantry), `"other"`).Replace(definition)
	putPage(t, reopened, "custom_review", repaired)
	if notices := getPage(t, reopened, "custom_review", nil).Notices; len(notices) != 0 {
		t.Fatalf("notices after repair = %+v", notices)
	}
}

func TestPageKeepsCancelledRecurringProvenance(t *testing.T) {
	client := apptest.New(t)
	refs := createRecurringDefinitionRefs(t, client, "Page")
	created := createRecurringDefinition(t, client, recurringDefinitionRequest("Video", refs, "-10.00000000", "10.00000000", intervalRule(2, "WEEK"), "2026-12-01"))
	id := created.JSON201.RecurringDefinitionId
	byID := fmt.Sprintf(`{"id":"provenance","kind":"transactions","config":{"form":"preview","limit":3,"filter":"recurring_definition:#%d"}}`, id)
	const byName = `{"id":"named","kind":"transactions","config":{"form":"preview","limit":3,"filter":"not recurring_definition:Video"}}`
	const page = `{"id":"overview","title":"Overview","widgets":[%s]}`
	putPage(t, client, "overview", fmt.Sprintf(page, byID+","+byName))

	cancelled, err := client.REST().DeleteRecurringDefinitionWithResponse(context.Background(), id)
	requireClientResponse(t, "cancel recurring definition", err, cancelled.StatusCode(), http.StatusNoContent, cancelled.Body)
	want := []httpclient.PageNotice{{WidgetId: "named", Field: "filter", Message: `recurring definition "Video" is not active`, Reference: `the missing recurring definition “Video”.`}}
	if notices := getPage(t, client, "overview", nil).Notices; !reflect.DeepEqual(notices, want) {
		t.Fatalf("notices after cancellation = %+v, want %+v", notices, want)
	}
	putPage(t, client, "overview", fmt.Sprintf(page, byID))
}

func TestPageAuditKeepsOnlyAcceptedWriteBodies(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()
	const valid = `{"id":"custom_review","title":"Review","widgets":[{"id":"pulse","kind":"month_pulse","config":{}}]}`
	putPage(t, client, "custom_review", valid)
	rejected, err := client.REST().PutPageWithBodyWithResponse(ctx, "custom_review", "application/json", strings.NewReader(`{"id":"custom_review","title":"Review","widgets":[{"id":"pulse","kind":"month_pulse","config":{"secret":"synthetic"}}]}`))
	requireClientResponse(t, "reject page write", err, rejected.StatusCode(), http.StatusBadRequest, rejected.Body)
	deleted, err := client.REST().DeletePageWithResponse(ctx, "custom_review")
	requireClientResponse(t, "delete page", err, deleted.StatusCode(), http.StatusNoContent, deleted.Body)
	again, err := client.REST().DeletePageWithResponse(ctx, "custom_review")
	requireClientResponse(t, "reject missing page deletion", err, again.StatusCode(), http.StatusNotFound, again.Body)

	operation := "putPage"
	entries := listAPIAuditEntries(t, client, &httpclient.ListAPIAuditEntriesParams{OperationId: &operation})
	if entries.TotalCount != 2 {
		t.Fatalf("page write audit entries = %+v, want 2", entries)
	}
	for _, entry := range entries.Entries {
		switch entry.ResponseStatus {
		case http.StatusOK:
			request, _ := json.Marshal(entry.RequestJson)
			requireDefinition(t, "audited accepted request", request, valid)
			if !entry.ResponseJsonPresent {
				t.Fatalf("accepted page write audit lacks its response: %+v", entry)
			}
		case http.StatusBadRequest:
			if entry.RequestJsonPresent || entry.ResponseJsonPresent {
				t.Fatalf("rejected page write audit retained a body: %+v", entry)
			}
		default:
			t.Fatalf("page write audit entry = %+v", entry)
		}
	}
	deleteOperation := "deletePage"
	deletes := listAPIAuditEntries(t, client, &httpclient.ListAPIAuditEntriesParams{OperationId: &deleteOperation})
	statuses := map[int]bool{}
	for _, entry := range deletes.Entries {
		statuses[entry.ResponseStatus] = true
		if entry.RequestJsonPresent || entry.ResponseJsonPresent {
			t.Fatalf("page delete audit retained a body: %+v", entry)
		}
	}
	if deletes.TotalCount != 2 || !statuses[http.StatusNoContent] || !statuses[http.StatusNotFound] {
		t.Fatalf("page delete audit entries = %+v", deletes)
	}
}

// Stored report configurations replay as report requests: an omitted CPI base follows the latest published month,
// a stored one stays pinned.
func TestStoredFlowReportCPIBaseFollowsOrPinsAcrossPublications(t *testing.T) {
	f := newCPIReportFixture(t)
	f.spend(t, "2026-03-10", f.category(t, "Food:Groceries"), "8.00")
	f.loadNationalIndex(t)
	const definition = `{"id":"custom_real","title":"Real","widgets":[` +
		`{"id":"following","kind":"flow_report","config":{"inflation_adjustment":"cpi"}},` +
		`{"id":"pinned","kind":"flow_report","config":{"inflation_adjustment":"cpi","inflation_base_period":"2026-03"}}]}`
	putPage(t, f.client, "custom_real", definition)
	replay := func() map[string]string {
		t.Helper()
		page := getPage(t, f.client, "custom_real", nil)
		var stored struct {
			Widgets []struct {
				ID     string          `json:"id"`
				Config json.RawMessage `json:"config"`
			} `json:"widgets"`
		}
		if err := json.Unmarshal(page.Definition, &stored); err != nil {
			t.Fatalf("decode stored page: %v", err)
		}
		bases := map[string]string{}
		for _, widget := range stored.Widgets {
			var params httpclient.GetHouseholdFlowReportParams
			if err := json.Unmarshal(widget.Config, &params); err != nil {
				t.Fatalf("stored configuration %s is not a report request: %v", widget.Config, err)
			}
			dataset := getHouseholdFlowReportWithParams(t, f.client, &params)
			bases[widget.ID] = "null"
			if base := dataset.Configuration.InflationBasePeriod; base != nil {
				bases[widget.ID] = *base
			}
		}
		return bases
	}
	if bases := replay(); !reflect.DeepEqual(bases, map[string]string{"following": "2026-05", "pinned": "2026-03"}) {
		t.Fatalf("bases before the publication = %v", bases)
	}
	f.fake.Set(nationalSeries, "2026-06", "210")
	if run := f.client.LoadInflationIndex(); run.Outcome != httpclient.BackgroundOperationRunOutcomeSucceeded {
		t.Fatalf("load new publication = %+v", run)
	}
	if bases := replay(); !reflect.DeepEqual(bases, map[string]string{"following": "2026-06", "pinned": "2026-03"}) {
		t.Fatalf("bases after the publication = %v", bases)
	}
	requireDefinition(t, "stored page after replay", getPage(t, f.client, "custom_real", nil).Definition, definition)
}

func TestSavedSelectionFollowsIDsAndReusedPaths(t *testing.T) {
	client := newSharedClient(t, apptest.WithClock(apptest.NewFakeClock(time.Date(2026, time.August, 15, 12, 0, 0, 0, time.UTC))))
	f := newSemanticFixture(t, client)
	principal := f.mortgage[0].CategoryId
	interest := f.mortgage[1].CategoryId
	unused := client.Scenario().Category("Housing:Unused").CategoryId
	shared := client.Scenario().Tag("Shared").TagId
	createOverviewTransaction(t, client, "2026-08-01", withOverviewTags(balanceRecord(f.checking.AccountId, "USD", "-100"), shared),
		record(f.mortgageBank.AccountId, principal, "USD", "90"), record(f.mortgageBank.AccountId, interest, "USD", "10"))
	const child = "category:Housing:Mortgage"
	const parent = `{"id":"housing","kind":"flow_report","config":{"include_category_path":["Housing"],"excluded_contributor_id":["category:Housing:Mortgage"]}}`
	const page = `{"id":"overview","title":"Overview","widgets":[%s]}`
	putPage(t, client, "overview", fmt.Sprintf(page, parent))
	partialParent := fmt.Sprintf(`{"id":"housing","kind":"flow_report","config":{"include_category_path":["Housing"],"excluded_contributor_id":["category:Housing:Mortgage"],"economic_intent":"expense","include_tag_id":[%d],"exclude_category_id":[%d]}}`, shared, interest)
	putPage(t, client, "overview", fmt.Sprintf(page, partialParent))
	definition := fmt.Sprintf(page, parent+fmt.Sprintf(`,
 {"id":"loan","kind":"flow_report","config":{"include_category_path":["Housing:Mortgage"]}},
 {"id":"principal","kind":"flow_report","config":{"include_category_id":[%d],"exclude_category_id":[%d]}}`, principal, unused))
	putPage(t, client, "overview", definition)
	params := &httpclient.GetHouseholdFlowReportParams{IncludeCategoryPath: &[]string{"Housing"}, ExcludedContributorId: &[]string{child},
		IncludeTagId: &[]int64{shared}, ExcludeCategoryId: &[]int64{interest}, EconomicIntent: new(httpclient.CategoryEconomicIntentExpense)}
	partial := getHouseholdFlowReportWithParams(t, client, params)
	assertEntityOverviewMetric(t, "partial child", partial.TopLine.CurrentMonthTotal, "90.00000000", 0)
	assertMonthlyBarGroupTotal(t, partial, "2026-08", "net", "0.00000000")
	if len(partial.Breakdown) != 1 || partial.Breakdown[0].SeriesId != child {
		t.Fatalf("partial child = %+v", partial.Breakdown)
	}
	overlap := getHouseholdFlowReportWithParams(t, client, &httpclient.GetHouseholdFlowReportParams{IncludeCategoryPath: params.IncludeCategoryPath, IncludeCategoryId: &[]int64{principal}})
	assertRankedBreakdown(t, overlap.Breakdown, "Housing:Mortgage:Principal", "Housing:Mortgage:Interest")
	assertEntityOverviewMetric(t, "overlap", overlap.TopLine.CurrentMonthTotal, "100.00000000", 0)
	restructureCategories(t, client, "Housing:Mortgage", "Loan")
	notices := getPage(t, client, "overview", nil).Notices
	if len(notices) != 2 || notices[0].Field != "excluded_contributor_id[0]" || notices[1].Field != "include_category_path[0]" {
		t.Fatalf("missing references = %+v", notices)
	}
	byID := &httpclient.GetHouseholdFlowReportParams{IncludeCategoryId: &[]int64{principal}, ExcludeCategoryId: &[]int64{unused}}
	moved := getHouseholdFlowReportWithParams(t, client, byID)
	if moved.Configuration.Scope.IncludeCategories[0].Fqn != "Loan:Principal" {
		t.Fatalf("moved scope = %+v", moved.Configuration.Scope)
	}
	byPath := &httpclient.GetHouseholdFlowReportParams{IncludeCategoryPath: &[]string{"Housing:Mortgage"}}
	missing, err := client.REST().GetHouseholdFlowReportWithResponse(t.Context(), byPath)
	requireNoTransportError(t, "missing path", err)
	requireRequestError(t, "missing path", missing.StatusCode(), missing.Body, 400, "invalid_request", "include_category_path[0]")
	housing := &httpclient.GetHouseholdFlowReportParams{IncludeCategoryPath: params.IncludeCategoryPath, ExcludedContributorId: params.ExcludedContributorId}
	getHouseholdFlowReportWithParams(t, client, housing)
	leaf := client.Scenario().Category("Housing:Mortgage").CategoryId
	createOverviewTransaction(t, client, "2026-08-05", balanceRecord(f.checking.AccountId, "USD", "-50"), record(f.mortgageBank.AccountId, leaf, "USD", "50"))
	if notices := getPage(t, client, "overview", nil).Notices; len(notices) != 0 {
		t.Fatalf("reused path = %+v", notices)
	}
	for _, p := range []*httpclient.GetHouseholdFlowReportParams{housing, byPath} {
		report := getHouseholdFlowReportWithParams(t, client, p)
		id, total := child, "0.00000000"
		if p == byPath {
			id, total = fmt.Sprintf("category:%d", leaf), "50.00000000"
		}
		assertRankedBreakdown(t, report.Breakdown, "Housing:Mortgage")
		series := report.Breakdown[0]
		if series.SeriesId != id || series.CategoryId == nil || *series.CategoryId != leaf {
			t.Fatalf("replacement link = %+v", series)
		}
		assertMonthlyBarGroupTotal(t, report, "2026-08", "net", total)
	}
	deleted, err := client.REST().DeleteCategoryWithResponse(t.Context(), unused)
	requireClientResponse(t, "delete unused exclusion", err, deleted.StatusCode(), 204, deleted.Body)
	missing, err = client.REST().GetHouseholdFlowReportWithResponse(t.Context(), byID)
	requireNoTransportError(t, "missing exclusion", err)
	requireRequestError(t, "missing exclusion", missing.StatusCode(), missing.Body, 400, "invalid_request", "exclude_category_id[0]")
	if notices := getPage(t, client, "overview", nil).Notices; len(notices) != 1 || notices[0].Field != "exclude_category_id[0]" {
		t.Fatalf("unused exclusion = %+v", notices)
	}
}

func TestPageAndItsWidgetReadsNameOneVersion(t *testing.T) {
	client := newSharedClient(t)
	definition := func(label string) string {
		return `{"id":"custom_version","title":"Version","widgets":[
			{"id":"one","kind":"stat","config":{"label":"` + label + `","value":"{{today}}"}},
			{"id":"rows","kind":"sql","config":{"query":"SELECT 1 AS n","display":"table"}}]}`
	}
	version := func(label string) httpclient.PageVersion {
		t.Helper()
		saved := putPage(t, client, "custom_version", definition(label)).Version
		if saved == nil {
			t.Fatal("a stored page has no version")
		}
		figures, err := client.REST().GetWidgetFiguresWithResponse(t.Context(), "custom_version", "one", nil)
		requireClientResponse(t, "read figures", err, figures.StatusCode(), http.StatusOK, figures.Body)
		rows, err := client.REST().GetSQLWidgetDataWithResponse(t.Context(), "custom_version", "rows", nil)
		requireClientResponse(t, "read rows", err, rows.StatusCode(), http.StatusOK, rows.Body)
		for name, read := range map[string]*httpclient.PageVersion{
			"page": getPage(t, client, "custom_version", nil).Version, "figures": figures.JSON200.Version, "rows": rows.JSON200.Version,
		} {
			if read == nil || *read != *saved {
				t.Errorf("%s version = %v, want %s", name, read, *saved)
			}
		}
		return *saved
	}
	if spending := version("Spending"); version("Income") == spending || version("Spending") != spending {
		t.Error("a version must follow the stored definition")
	}
	if builtin := getPage(t, client, "accounts", nil).Version; builtin != nil {
		t.Errorf("built-in version = %s, want none", *builtin)
	}
}
