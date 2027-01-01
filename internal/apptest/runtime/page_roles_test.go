package runtime_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

var pageRoleNames = []string{"overview", "transactions", "review", "recurring", "accounts", "categories", "tags", "members", "templates", "account", "account_group", "category", "category_group", "tag", "tag_group", "member"}

func readPageRoles(t *testing.T, client *apptest.Client) httpclient.PageRolesSetting {
	t.Helper()
	response, err := client.REST().GetShellWithResponse(context.Background())
	requireClientResponse(t, "read shell", err, response.StatusCode(), http.StatusOK, response.Body)
	return response.JSON200.PageRoles
}

// requireEffectiveRoles checks every role's page read; a role absent from remapped reads its built-in page.
func requireEffectiveRoles(t *testing.T, roles httpclient.PageRolesSetting, remapped map[string]string) {
	t.Helper()
	if len(roles.Effective) != len(pageRoleNames) {
		t.Fatalf("effective roles = %+v", roles.Effective)
	}
	for _, name := range pageRoleNames {
		want := name
		if id, ok := remapped[name]; ok {
			want = id
		}
		if got := roles.Effective[name]; got.PageId != want || got.View != nil {
			t.Fatalf("effective %s = %+v, want page %s", name, got, want)
		}
	}
}

func TestPageRolesStockState(t *testing.T) {
	client := apptest.NewWithUnreadablePage(t, "overview")
	ctx := context.Background()
	broken, err := client.REST().GetPageWithResponse(ctx, "overview", nil)
	requireNoTransportError(t, "read unreadable override", err)
	requireRequestError(t, "read unreadable override", broken.StatusCode(), broken.Body, 500, "internal_error", "stored page")
	if pages := listPages(t, client); len(pages) != len(builtinPageCatalog)-1 || pages[0].Id != "transactions" {
		t.Fatalf("pages with unreadable override = %+v", pages)
	}
	fallback := readPageRoles(t, client)
	target := fallback.Effective["overview"]
	if len(fallback.Notices) != 1 || target.PageId != "overview" || target.View == nil || *target.View != httpclient.PageViewModeDefault {
		t.Fatalf("overview fallback = %+v", fallback)
	}
	requireDefinition(t, "fallback", getPage(t, client, target.PageId, &httpclient.GetPageParams{View: target.View}).Definition, defaultOverviewDefinition)
	putPage(t, client, "custom_notes", notesPage)
	deleted, err := client.REST().DeletePageWithResponse(ctx, "overview")
	requireClientResponse(t, "remove unreadable override", err, deleted.StatusCode(), http.StatusNoContent, deleted.Body)

	roles := readPageRoles(t, client)
	if roles.Revision != 1 || roles.Value != nil || len(roles.Notices) != 0 {
		t.Fatalf("stock page roles = %+v", roles)
	}
	requireEffectiveRoles(t, roles, nil)

	listed, err := client.REST().ListHouseholdConfigWithResponse(ctx)
	requireClientResponse(t, "discover household config", err, listed.StatusCode(), http.StatusOK, listed.Body)
	index := slices.IndexFunc(listed.JSON200.Sections, func(record httpclient.HouseholdConfigRecord) bool { return record.Section == "page-roles" })
	if index < 0 || string(listed.JSON200.Sections[index].Value) != `{}` || listed.JSON200.Sections[index].Revision != 1 {
		t.Fatalf("discovered sections = %+v", listed.JSON200.Sections)
	}
	generic, err := client.REST().ReplaceHouseholdConfigWithResponse(ctx, "page-roles", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"account":"overview"}`)})
	requireClientResponse(t, "reject generic page roles write", err, generic.StatusCode(), http.StatusBadRequest, generic.Body)
	if !strings.Contains(string(generic.Body), "shell page-roles") {
		t.Fatal(string(generic.Body))
	}
}

const accountPage = `{"id":"custom_bank","title":"Bank","scope":{"source":"url","entity_kind":"account","scope_kind":"leaf"},"widgets":[{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`

const notesPage = `{"id":"custom_notes","title":"Notes","widgets":[{"id":"funds","kind":"balances","config":{}}]}`

func setPageRoles(t *testing.T, client *apptest.Client, revision int64, value map[string]string, status int) *httpclient.ReplacePageRolesResponse {
	t.Helper()
	response, err := client.REST().ReplacePageRolesWithResponse(context.Background(), httpclient.PageRolesReplacement{ExpectedRevision: revision, Value: value})
	requireClientResponse(t, "map page roles", err, response.StatusCode(), status, response.Body)
	return response
}

func resetPageRoles(t *testing.T, client *apptest.Client, revision int64, status int) *httpclient.DeletePageRolesResponse {
	t.Helper()
	response, err := client.REST().DeletePageRolesWithResponse(context.Background(), &httpclient.DeletePageRolesParams{ExpectedRevision: revision})
	requireClientResponse(t, "reset page roles", err, response.StatusCode(), status, response.Body)
	return response
}

func TestPageRolesMapSystemLinksToHouseholdPages(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()
	putPage(t, client, "custom_bank", accountPage)
	putPage(t, client, "custom_notes", notesPage)

	if mapped := setPageRoles(t, client, 1, map[string]string{"account": "custom_bank"}, http.StatusOK); mapped.JSON200.Revision != 2 {
		t.Fatalf("mapped revision = %d", mapped.JSON200.Revision)
	}
	roles := readPageRoles(t, client)
	if roles.Revision != 2 || roles.Value == nil || len(*roles.Value) != 1 || (*roles.Value)["account"] != "custom_bank" || len(roles.Notices) != 0 {
		t.Fatalf("mapped page roles = %+v", roles)
	}
	requireEffectiveRoles(t, roles, map[string]string{"account": "custom_bank"})

	for _, rejected := range []struct {
		value map[string]string
		want  string
	}{
		{map[string]string{"account": "custom_missing"}, `value.account: page \"custom_missing\" is missing`},
		{map[string]string{"account": "custom_notes"}, `value.account: page \"custom_notes\" needs scope`},
		{map[string]string{"tag_group": "custom_bank"}, `value.tag_group: page \"custom_bank\" needs scope`},
		{map[string]string{"recurring": "custom_notes"}, `value.recurring: page \"custom_notes\" needs an unscoped recurring_list editor`},
		{map[string]string{"transactions": "member"}, `value.transactions: page \"member\" must open without an entity from its address`},
		{map[string]string{"transactions": "overview"}, `value.transactions: page \"overview\" needs an unscoped transactions editor`},
		{map[string]string{"accounts": "custom_notes"}, `value.accounts: page \"custom_notes\" needs an unscoped account_list editor`},
		{map[string]string{"overview": "custom_bank"}, `value.overview: page \"custom_bank\" must open without an entity from its address`},
	} {
		response := setPageRoles(t, client, 2, rejected.value, http.StatusBadRequest)
		if !strings.Contains(string(response.Body), rejected.want) {
			t.Fatalf("%v rejected with %s, want %s", rejected.value, response.Body, rejected.want)
		}
	}
	unknown, err := client.REST().ReplacePageRolesWithBodyWithResponse(ctx, "application/json", strings.NewReader(`{"expected_revision":2,"value":{"status":"custom_bank"}}`))
	requireClientResponse(t, "reject unknown role", err, unknown.StatusCode(), http.StatusBadRequest, unknown.Body)
	if !strings.Contains(string(unknown.Body), "status") {
		t.Fatal(string(unknown.Body))
	}

	if same := setPageRoles(t, client, 2, map[string]string{"account": "custom_bank", "tag": "tag"}, http.StatusOK); same.JSON200.Revision != 2 {
		t.Fatalf("unchanged map revision = %d", same.JSON200.Revision)
	}
	setPageRoles(t, client, 1, map[string]string{}, http.StatusPreconditionFailed)
	if sparse := setPageRoles(t, client, 2, map[string]string{}, http.StatusOK); sparse.JSON200.Revision != 3 {
		t.Fatalf("sparse map revision = %d", sparse.JSON200.Revision)
	}
	if roles := readPageRoles(t, client); roles.Value != nil {
		t.Fatalf("role left out of the map = %+v", roles)
	}
	setPageRoles(t, client, 3, map[string]string{"account": "custom_bank"}, http.StatusOK)
	resetPageRoles(t, client, 3, http.StatusPreconditionFailed)
	if reset := resetPageRoles(t, client, 4, http.StatusOK); reset.JSON200.Revision != 5 {
		t.Fatalf("reset revision = %d", reset.JSON200.Revision)
	}
	roles = readPageRoles(t, client)
	if roles.Value != nil || len(roles.Notices) != 0 {
		t.Fatalf("reset page roles = %+v", roles)
	}
	requireEffectiveRoles(t, roles, nil)

	for operation, want := range map[string]map[int]int{
		"replacePageRoles": {200: 4, 400: 9, 412: 1},
		"deletePageRoles":  {200: 1, 412: 1},
	} {
		entries := listAPIAuditEntries(t, client, &httpclient.ListAPIAuditEntriesParams{OperationId: &operation})
		counts := map[int]int{}
		for _, entry := range entries.Entries {
			counts[entry.ResponseStatus]++
			accepted := entry.ResponseStatus == http.StatusOK
			if entry.RequestJsonPresent != (accepted && operation == "replacePageRoles") || entry.ResponseJsonPresent != accepted {
				t.Fatal(operation, entry)
			}
		}
		if !reflect.DeepEqual(counts, want) {
			t.Fatalf("%s audit counts = %v, want %v", operation, counts, want)
		}
	}
}

func TestPageRolesGuardPageAndNavigationWrites(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()
	putPage(t, client, "custom_bank", accountPage)
	setPageRoles(t, client, 1, map[string]string{"account": "custom_bank"}, http.StatusOK)
	putPage(t, client, "custom_bank", strings.Replace(accountPage, `"title":"Bank"`, `"title":"Checking"`, 1))

	unscoped := `{"id":"custom_bank","title":"Bank","widgets":[{"id":"funds","kind":"balances","config":{}}]}`
	saved, err := client.REST().PutPageWithBodyWithResponse(ctx, "custom_bank", "application/json", strings.NewReader(unscoped))
	requireClientResponse(t, "save a mapped page without its scope", err, saved.StatusCode(), http.StatusConflict, saved.Body)
	deleted, err := client.REST().DeletePageWithResponse(ctx, "custom_bank")
	requireClientResponse(t, "delete a mapped page", err, deleted.StatusCode(), http.StatusConflict, deleted.Body)
	for _, body := range [][]byte{saved.Body, deleted.Body} {
		if !strings.Contains(string(body), `page \"custom_bank\" serves the account role, which needs scope`) || !strings.Contains(string(body), `; remap the role first"`) {
			t.Fatal(string(body))
		}
	}
	resetPageRoles(t, client, 2, http.StatusOK)
	putPage(t, client, "custom_bank", unscoped)
	deleted, err = client.REST().DeletePageWithResponse(ctx, "custom_bank")
	requireClientResponse(t, "delete an unmapped page", err, deleted.StatusCode(), http.StatusNoContent, deleted.Body)

	const tagOverview = `{"id":"overview","title":"Overview","scope":{"source":"url","entity_kind":"tag","scope_kind":"leaf"},"widgets":[{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`
	saved, err = client.REST().PutPageWithBodyWithResponse(ctx, "overview", "application/json", strings.NewReader(tagOverview))
	requireClientResponse(t, "scope Overview by address while it serves overview", err, saved.StatusCode(), http.StatusConflict, saved.Body)
	if !strings.Contains(string(saved.Body), `page \"overview\" serves the overview role`) {
		t.Fatal(string(saved.Body))
	}
	const leafCategoryGroup = `{"id":"category_group","title":"Category group","scope":{"source":"url","entity_kind":"category","scope_kind":"leaf"},"widgets":[{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`
	saved, err = client.REST().PutPageWithBodyWithResponse(ctx, "category_group", "application/json", strings.NewReader(leafCategoryGroup))
	requireClientResponse(t, "scope Category group by a leaf while it serves category_group", err, saved.StatusCode(), http.StatusConflict, saved.Body)
	if !strings.Contains(string(saved.Body), `page \"category_group\" serves the category_group role, which needs scope`) {
		t.Fatal(string(saved.Body))
	}
	client.Scenario().Category("Food:Groceries")
	const membersBrowser = `{"id":"members","title":"Members","primary_widget":"list","widgets":[{"id":"list","kind":"transactions","config":{"form":"full"}}]}`
	for _, lost := range []struct{ name, role, editor, body string }{
		{"an editor of another kind", "members", "member_list", membersBrowser},
		{"a bound editor", "transactions", "transactions", `{"id":"transactions","title":"Transactions","primary_widget":"list","widgets":[{"id":"list","kind":"transactions","scope":{"source":"fixed","entity_kind":"category","scope_kind":"group","path":"Food"},"config":{"form":"full"}}]}`},
		{"no editor", "tags", "tag_list", `{"id":"tags","title":"Tags","primary_widget":"list","widgets":[{"id":"list","kind":"tag_list","config":{"read_only":true}}]}`},
	} {
		saved, err = client.REST().PutPageWithBodyWithResponse(ctx, lost.role, "application/json", strings.NewReader(lost.body))
		requireClientResponse(t, "leave a role's page with "+lost.name, err, saved.StatusCode(), http.StatusConflict, saved.Body)
		if !strings.Contains(string(saved.Body), `page \"`+lost.role+`\" serves the `+lost.role+` role, which needs`) || !strings.Contains(string(saved.Body), "holds an unscoped "+lost.editor+" editor") {
			t.Fatal(string(saved.Body))
		}
	}
	putPage(t, client, "custom_notes", notesPage)
	setPageRoles(t, client, 3, map[string]string{"overview": "custom_notes"}, http.StatusOK)
	putPage(t, client, "overview", tagOverview)
	before := readPageRoles(t, client)
	for _, body := range [][]byte{
		setPageRoles(t, client, 4, map[string]string{}, http.StatusBadRequest).Body,
		resetPageRoles(t, client, 4, http.StatusBadRequest).Body,
	} {
		if !strings.Contains(string(body), "value.overview") || !reflect.DeepEqual(before, readPageRoles(t, client)) {
			t.Fatalf("return to scoped Overview: %s", body)
		}
	}
	setPageRoles(t, client, 4, map[string]string{"overview": "custom_notes", "tag": "overview"}, http.StatusOK)
	restored, err := client.REST().DeletePageWithResponse(ctx, "overview")
	requireClientResponse(t, "reset a mapped Overview", err, restored.StatusCode(), http.StatusConflict, restored.Body)
	if !strings.Contains(string(restored.Body), `page \"overview\" serves the tag role`) {
		t.Fatal(string(restored.Body))
	}
	setPageRoles(t, client, 5, map[string]string{"overview": "custom_notes"}, http.StatusOK)
	restored, err = client.REST().DeletePageWithResponse(ctx, "overview")
	requireClientResponse(t, "reset a remapped Overview", err, restored.StatusCode(), http.StatusNoContent, restored.Body)
	putPage(t, client, "custom_people", `{"id":"custom_people","title":"People","primary_widget":"list","widgets":[{"id":"list","kind":"member_list","config":{}}]}`)
	setPageRoles(t, client, 6, map[string]string{"overview": "custom_notes", "members": "custom_people"}, http.StatusOK)
	putPage(t, client, "members", membersBrowser)

	for body, want := range map[string]string{
		`{"expected_revision":1,"value":{"hidden":[],"show_featured_balances":true,"order":[{"kind":"page","page_id":"transactions"}]}}`:                               "value.order must list the plain transactions role",
		`{"expected_revision":1,"value":{"hidden":[{"kind":"role","role":"transactions"}],"show_featured_balances":true,"order":[{"kind":"role","role":"overview"}]}}`: "value.order must list the plain transactions role",
	} {
		response, err := client.REST().ReplaceNavigationWithBodyWithResponse(ctx, "application/json", strings.NewReader(body))
		requireClientResponse(t, "unlist Transactions", err, response.StatusCode(), http.StatusBadRequest, response.Body)
		if !strings.Contains(string(response.Body), want) {
			t.Fatalf("%s missing %s", response.Body, want)
		}
	}
}

func TestCustomPagesServeEntityRolesAsMinasDefaultsDo(t *testing.T) {
	client := apptest.New(t)
	defaultView := httpclient.PageViewModeDefault
	remapped := map[string]string{}
	for _, role := range []string{"account", "account_group", "category", "category_group", "tag", "tag_group", "member"} {
		id := "custom_" + role
		definition := withPageID(t, getPage(t, client, role, &httpclient.GetPageParams{View: &defaultView}).Definition, id)
		putPage(t, client, id, definition)
		stored := getPage(t, client, id, nil)
		requireDefinition(t, id, stored.Definition, definition)
		if len(stored.Notices) != 0 {
			t.Fatalf("%s notices = %+v, want none", id, stored.Notices)
		}
		remapped[role] = id
	}
	setPageRoles(t, client, 1, remapped, http.StatusOK)
	requireEffectiveRoles(t, readPageRoles(t, client), remapped)
}

// withPageID is a page definition stored under another page ID, with nothing else changed.
func withPageID(t *testing.T, definition json.RawMessage, id string) string {
	t.Helper()
	var page map[string]any
	if err := json.Unmarshal(definition, &page); err != nil {
		t.Fatal(err)
	}
	page["id"] = id
	renamed, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}
	return string(renamed)
}
