package runtime_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

// builtinPageCatalog lists every built-in page in catalog order: sidebar pages, then detail templates.
var builtinPageCatalog = []string{
	"overview", "transactions", "recurring", "accounts", "categories", "tags", "members", "templates",
	"account", "account_group", "category", "category_group", "tag", "tag_group", "member",
}

// detailPageScopes is the URL scope each detail template declares; every widget on it inherits that scope from the shell.
var detailPageScopes = map[string]string{
	"account":        `{"source":"url","entity_kind":"account","scope_kind":"leaf"}`,
	"account_group":  `{"source":"url","entity_kind":"account","scope_kind":"group"}`,
	"category":       `{"source":"url","entity_kind":"category","scope_kind":"leaf"}`,
	"category_group": `{"source":"url","entity_kind":"category","scope_kind":"group"}`,
	"tag":            `{"source":"url","entity_kind":"tag","scope_kind":"leaf"}`,
	"tag_group":      `{"source":"url","entity_kind":"tag","scope_kind":"group"}`,
	"member":         `{"source":"url","entity_kind":"member","scope_kind":"leaf"}`,
}

// requireDeclaredScopes checks that a read returns the page's declared scope and a shell binding on each widget, or
// neither on unscoped pages.
func requireDeclaredScopes(t *testing.T, id string, definition json.RawMessage) {
	t.Helper()
	var page struct {
		Scope   json.RawMessage `json:"scope"`
		Widgets []struct {
			Scope json.RawMessage `json:"scope"`
		} `json:"widgets"`
	}
	if err := json.Unmarshal(definition, &page); err != nil {
		t.Fatal(err)
	}
	want, scoped := detailPageScopes[id]
	if scoped {
		requireDefinition(t, id+" scope", page.Scope, want)
	} else if page.Scope != nil {
		t.Fatalf("%s scope = %s, want none", id, page.Scope)
	}
	for index, widget := range page.Widgets {
		if scoped {
			requireDefinition(t, fmt.Sprintf("%s widgets[%d].scope", id, index), widget.Scope, `{"source":"shell"}`)
		} else if widget.Scope != nil {
			t.Fatalf("%s widgets[%d].scope = %s, want none", id, index, widget.Scope)
		}
	}
}

func TestBuiltinPagesRoundTripAsFrozenOverrides(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()

	pages := listPages(t, client)
	if len(pages) != len(builtinPageCatalog) {
		t.Fatalf("listed pages = %+v", pages)
	}
	for index, summary := range pages {
		if summary.Id != builtinPageCatalog[index] || summary.Source != httpclient.PageSourceDefault {
			t.Fatalf("listed page %d = %+v, want default %s", index, summary, builtinPageCatalog[index])
		}
	}

	for _, id := range builtinPageCatalog {
		original := getPage(t, client, id, nil)
		requireDeclaredScopes(t, id, original.Definition)
		putPage(t, client, id, string(original.Definition))
		stored := getPage(t, client, id, nil)
		if stored.Source != httpclient.PageSourceOverride {
			t.Fatalf("stored %s source = %s", id, stored.Source)
		}
		requireDefinition(t, "stored "+id, stored.Definition, string(original.Definition))

		deleted, err := client.REST().DeletePageWithResponse(ctx, id)
		requireClientResponse(t, "reset "+id, err, deleted.StatusCode(), http.StatusNoContent, deleted.Body)
		restored := getPage(t, client, id, nil)
		if restored.Source != httpclient.PageSourceDefault {
			t.Fatalf("restored %s source = %s", id, restored.Source)
		}
		requireDefinition(t, "restored "+id, restored.Definition, string(original.Definition))
	}
}

func TestNativePageOverridesKeepAuthoredConfiguration(t *testing.T) {
	client := apptest.New(t)
	client.Scenario().Category("Food:Groceries")

	for _, definition := range []string{
		`{"id":"accounts","title":"Owned and party","primary_widget":"list","widgets":[{"id":"list","kind":"account_list","config":{"account_type":["owned","party"],"hide_zero_balances":true,"q":""}}]}`,
		`{"id":"categories","title":"Categories","primary_widget":"list","widgets":[{"id":"list","kind":"category_list","width":"full","config":{"economic_intent":"expense","include_hidden":false}}]}`,
		`{"id":"transactions","title":"Review","primary_widget":"browser","widgets":[{"id":"browser","kind":"transactions","config":{"form":"full","filter":"not category:* and initiated>=-29d","transaction_class":[],"search":"","sort":"updated_at","sort_dir":"asc"}}]}`,
		`{"id":"account_group","title":"Account group","scope":{"source":"url","entity_kind":"account","scope_kind":"group"},"primary_widget":"register","widgets":[{"id":"register","kind":"account_register","scope":{"source":"shell"},"config":{}},{"id":"summary","kind":"account_summary","scope":{"source":"shell"},"config":{}}]}`,
		`{"id":"category_group","title":"Category group","scope":{"source":"url","entity_kind":"category","scope_kind":"group"},"primary_widget":"recent","widgets":[{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":5}},{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{"breakdown":"categories","excluded_contributor_id":["category:Food:Groceries"]}}]}`,
		`{"id":"category","title":"Category","scope":{"source":"url","entity_kind":"category","scope_kind":"leaf"},"primary_widget":"recent","widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{"breakdown":"accounts","grain":"year"}},{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`,
		`{"id":"account","title":"Account","scope":{"source":"url","entity_kind":"account","scope_kind":"leaf"},"primary_widget":"ledger","widgets":[{"id":"ledger","kind":"account_register","scope":{"source":"shell"},"config":{}},{"id":"chart","kind":"account_summary","width":"full","scope":{"source":"shell"},"config":{}}]}`,
		`{"id":"tag","title":"Tag","scope":{"source":"url","entity_kind":"tag","scope_kind":"leaf"},"primary_widget":"recent","widgets":[{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":3}},{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{"breakdown":"categories"}}]}`,
		`{"id":"tag_group","title":"Tag group","scope":{"source":"url","entity_kind":"tag","scope_kind":"group"},"primary_widget":"recent","widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{"grain":"year","trend":"rolling_sum"}},{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`,
		`{"id":"member","title":"Member","scope":{"source":"url","entity_kind":"member","scope_kind":"leaf"},"primary_widget":"list","widgets":[{"id":"list","kind":"transactions","scope":{"source":"shell"},"config":{"form":"full","filter":"tag:*","sort":"created_at"}}]}`,
	} {
		var page struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(definition), &page); err != nil {
			t.Fatal(err)
		}
		putPage(t, client, page.ID, definition)
		requireDefinition(t, "read "+page.ID, getPage(t, client, page.ID, nil).Definition, definition)
	}
}

func TestNativePageCompositionRejectsMisplacedWidgetsAndSecondEditors(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()
	client.Scenario().Member("Alex")
	client.Scenario().Category("Food:Groceries")

	for _, testCase := range []struct {
		name     string
		id       string
		body     string
		fragment string
	}{
		{
			name:     "selectors cannot override the inherited category",
			id:       "category",
			body:     `{"id":"category","title":"Category","scope":{"source":"url","entity_kind":"category","scope_kind":"leaf"},"widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{"include_category_path":["Food"]}},{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`,
			fragment: "widgets[0].config.include_category_path",
		}, {
			name:     "misplaced editor",
			id:       "overview",
			body:     `{"id":"overview","title":"Overview","widgets":[{"id":"accounts","kind":"account_list","config":{}}]}`,
			fragment: "widgets[0].kind",
		},
		{
			name:     "wrong primary list",
			id:       "accounts",
			body:     `{"id":"accounts","title":"Accounts","primary_widget":"list","widgets":[{"id":"list","kind":"category_list","config":{}}]}`,
			fragment: "widgets[0]: is not allowed",
		},
		{
			name:     "second editor",
			id:       "accounts",
			body:     `{"id":"accounts","title":"Accounts","primary_widget":"list","widgets":[{"id":"list","kind":"account_list","config":{}},{"id":"browser","kind":"transactions","config":{"form":"full"}}]}`,
			fragment: "widgets[1]: is a second editable widget",
		},
		{
			name:     "full browser on a dashboard",
			id:       "overview",
			body:     `{"id":"overview","title":"Overview","widgets":[{"id":"browser","kind":"transactions","config":{"form":"full"}}]}`,
			fragment: "widgets[0].config.form",
		},
		{
			name:     "non-primary full browser",
			id:       "transactions",
			body:     `{"id":"transactions","title":"Transactions","widgets":[{"id":"list","kind":"transactions","config":{"form":"full"}}]}`,
			fragment: "primary_widget",
		},
		{
			name:     "missing scoped preview",
			id:       "tag",
			body:     `{"id":"tag","title":"Tag","scope":{"source":"url","entity_kind":"tag","scope_kind":"leaf"},"widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{}}]}`,
			fragment: "widgets: must hold exactly",
		},
		{
			name:     "duplicate scoped preview",
			id:       "tag_group",
			body:     `{"id":"tag_group","title":"Tag group","scope":{"source":"url","entity_kind":"tag","scope_kind":"group"},"widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{}},{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}},{"id":"older","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":4}}]}`,
			fragment: "widgets[2]",
		},
		{
			name:     "fixed filter on a scoped preview",
			id:       "category",
			body:     `{"id":"category","title":"Category","scope":{"source":"url","entity_kind":"category","scope_kind":"leaf"},"widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{"breakdown":"accounts"}},{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8,"filter":"tag:*"}}]}`,
			fragment: "widgets[1]",
		},
		{
			name:     "second account chart",
			id:       "account",
			body:     `{"id":"account","title":"Account","scope":{"source":"url","entity_kind":"account","scope_kind":"leaf"},"primary_widget":"register","widgets":[{"id":"summary","kind":"account_summary","scope":{"source":"shell"},"config":{}},{"id":"register","kind":"account_register","scope":{"source":"shell"},"config":{}},{"id":"again","kind":"account_summary","scope":{"source":"shell"},"config":{}}]}`,
			fragment: "widgets[2]",
		},
		{
			name:     "shared row on a list page",
			id:       "members",
			body:     `{"id":"members","title":"Members","primary_widget":"list","widgets":[{"id":"list","kind":"member_list","width":"wide","config":{}}]}`,
			fragment: "widgets[0].width",
		},
		{
			name:     "member term on the member template",
			id:       "member",
			body:     `{"id":"member","title":"Member","scope":{"source":"url","entity_kind":"member","scope_kind":"leaf"},"primary_widget":"list","widgets":[{"id":"list","kind":"transactions","scope":{"source":"shell"},"config":{"form":"full","filter":"member:Alex or tag:*"}}]}`,
			fragment: "widgets[0].config.filter",
		},
		{
			name:     "category leaf by categories",
			id:       "category",
			body:     `{"id":"category","title":"Category","scope":{"source":"url","entity_kind":"category","scope_kind":"leaf"},"widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{"breakdown":"categories"}},{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`,
			fragment: "widgets[0].config.breakdown",
		},
		{
			name:     "group exclusion without a child segment",
			id:       "category_group",
			body:     `{"id":"category_group","title":"Category group","scope":{"source":"url","entity_kind":"category","scope_kind":"group"},"widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{"breakdown":"categories","excluded_contributor_id":["category:Food"]}},{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`,
			fragment: "widgets[0].config.excluded_contributor_id[0]",
		},
		{
			name:     "report primary",
			id:       "tag",
			body:     `{"id":"tag","title":"Tag","scope":{"source":"url","entity_kind":"tag","scope_kind":"leaf"},"primary_widget":"flow","widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{}},{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`,
			fragment: `primary_widget: must be "recent" on page "tag"`,
		},
		{
			name:     "missing page scope",
			id:       "category_group",
			body:     `{"id":"category_group","title":"Category group","widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{}},{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`,
			fragment: "scope: is required",
		},
		{
			name:     "wrong page scope",
			id:       "category_group",
			body:     `{"id":"category_group","title":"Category group","scope":{"source":"url","entity_kind":"category","scope_kind":"leaf"},"widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{}},{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`,
			fragment: "scope: must be",
		},
		{
			name:     "member group scope",
			id:       "member",
			body:     `{"id":"member","title":"Member","scope":{"source":"url","entity_kind":"member","scope_kind":"group"},"primary_widget":"list","widgets":[{"id":"list","kind":"transactions","scope":{"source":"shell"},"config":{"form":"full"}}]}`,
			fragment: "scope.scope_kind: must be leaf for a member",
		},
		{
			name:     "URL scope on Overview",
			id:       "overview",
			body:     `{"id":"overview","title":"Overview","scope":{"source":"url","entity_kind":"category","scope_kind":"leaf"},"widgets":[{"id":"flow","kind":"flow_report","config":{}}]}`,
			fragment: "scope.source: must be fixed",
		},
		{
			name:     "missing widget binding",
			id:       "category",
			body:     `{"id":"category","title":"Category","scope":{"source":"url","entity_kind":"category","scope_kind":"leaf"},"widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{"breakdown":"accounts"}},{"id":"recent","kind":"transactions","config":{"form":"preview","limit":8}}]}`,
			fragment: "widgets[1].scope: is required",
		},
		{
			name:     "wrong widget binding",
			id:       "category_group",
			body:     `{"id":"category_group","title":"Category group","scope":{"source":"url","entity_kind":"category","scope_kind":"group"},"widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"url"},"config":{}},{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`,
			fragment: "widgets[0].scope.source",
		},
		{
			name:     "inheriting binding on an unscoped Overview",
			id:       "overview",
			body:     `{"id":"overview","title":"Overview","widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{}}]}`,
			fragment: "widgets[0].scope: inherits nothing",
		},
		{
			name:     "unsupported widget binding",
			id:       "account",
			body:     `{"id":"account","title":"Account","scope":{"source":"url","entity_kind":"account","scope_kind":"leaf"},"primary_widget":"register","widgets":[{"id":"summary","kind":"flow_report","scope":{"source":"shell"},"config":{}},{"id":"register","kind":"account_register","scope":{"source":"shell"},"config":{}}]}`,
			fragment: "widgets[0].scope: flow_report cannot inherit account scope",
		},
		{
			name:     "unknown list field",
			id:       "templates",
			body:     `{"id":"templates","title":"Templates","primary_widget":"list","widgets":[{"id":"list","kind":"template_list","config":{"include_hidden":true}}]}`,
			fragment: "widgets[0].config.include_hidden",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			rejected, err := client.REST().PutPageWithBodyWithResponse(ctx, testCase.id, "application/json", strings.NewReader(testCase.body))
			requireClientResponse(t, "reject "+testCase.name, err, rejected.StatusCode(), http.StatusBadRequest, rejected.Body)
			if rejected.JSON400 == nil || rejected.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest || !strings.Contains(rejected.JSON400.Error.Message, testCase.fragment) {
				t.Fatalf("rejection = %s, want invalid_request naming %q", rejected.Body, testCase.fragment)
			}
			if unchanged := getPage(t, client, testCase.id, nil); unchanged.Source != httpclient.PageSourceDefault {
				t.Fatalf("source after rejection = %s", unchanged.Source)
			}
		})
	}
}
