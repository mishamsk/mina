package runtime_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestReportTemplatesServeAPrimaryTablePreviewBoundToTheShell(t *testing.T) {
	client := apptest.New(t)
	for _, template := range []struct{ id, title, entityKind, scopeKind string }{
		{"category", "Category", "category", "leaf"},
		{"category_group", "Category group", "category", "group"},
		{"tag", "Tag", "tag", "leaf"},
		{"tag_group", "Tag group", "tag", "group"},
	} {
		want := `{"id":"` + template.id + `","title":"` + template.title + `",` +
			`"scope":{"source":"url","entity_kind":"` + template.entityKind + `","scope_kind":"` + template.scopeKind + `"},"primary_widget":"recent","widgets":[` +
			`{"id":"flow","kind":"flow_report","show_header":false,"scope":{"source":"shell"},"config":{}},` +
			`{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8,"style":"table"}}]}`
		requireDefinition(t, "default "+template.id, withoutHeaderText(t, getPage(t, client, template.id, nil).Definition), want)
	}
}

func TestTablePreviewNeedsACategoryOrTagScopeAndNoFilter(t *testing.T) {
	client := apptest.New(t)
	dining := client.Scenario().Category("Food:Dining").CategoryId
	checking := client.Scenario().Account("Bank:Checking").AccountId
	fixedDining := fmt.Sprintf(`{"source":"fixed","entity_kind":"category","scope_kind":"leaf","id":%d}`, dining)
	definition := `{"id":"custom_dining","title":"Dining","primary_widget":"recent","widgets":[` +
		`{"id":"recent","kind":"transactions","scope":` + fixedDining + `,"config":{"form":"preview","limit":5,"style":"table"}},` +
		fmt.Sprintf(`{"id":"flow","kind":"flow_report","config":{"include_category_id":[%d]}}]}`, dining)
	putPage(t, client, "custom_dining", definition)
	stored := getPage(t, client, "custom_dining", nil)
	requireDefinition(t, "custom page with a table preview", stored.Definition, definition)
	if len(stored.Notices) != 0 {
		t.Fatalf("notices = %+v, want none", stored.Notices)
	}

	preview := func(scope, config string) string {
		if scope != "" {
			scope = `"scope":` + scope + ","
		}
		return `{"id":"custom_dining","title":"Dining","widgets":[{"id":"recent","kind":"transactions",` + scope + `"config":` + config + `}]}`
	}
	requireRejections(t, client, "custom_dining", []rejection{
		{name: "unknown style", body: preview(fixedDining, `{"form":"preview","limit":5,"style":"grid"}`), fragment: "widgets[0].config.style: must be compact or table"},
		{name: "table without a scope", body: preview("", `{"form":"preview","limit":5,"style":"table"}`), fragment: "widgets[0].config.style: table needs a scope binding that resolves to a Category or Tag"},
		{name: "table on an account", body: preview(fmt.Sprintf(`{"source":"fixed","entity_kind":"account","scope_kind":"leaf","id":%d}`, checking), `{"form":"preview","limit":5,"style":"table"}`), fragment: "widgets[0].config.style: table needs a scope binding that resolves to a Category or Tag"},
		{name: "table with a filter", body: preview(fixedDining, `{"form":"preview","limit":5,"style":"table","filter":"class:spend"}`), fragment: "widgets[0].config.filter: is not supported by a table preview"},
	})
}

func TestTagPageTakesMoreBoundReportsAndPreviewsBesideReadOnlyWidgets(t *testing.T) {
	client := apptest.New(t)
	tag := func(primary string, widgets ...string) string {
		return `{"id":"tag","title":"Tag","scope":{"source":"url","entity_kind":"tag","scope_kind":"leaf"},"primary_widget":"` + primary + `","widgets":[` + strings.Join(widgets, ",") + `]}`
	}
	const (
		flow    = `{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{}}`
		recent  = `{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8,"style":"table"}}`
		yearly  = `{"id":"yearly","kind":"flow_report","scope":{"source":"shell"},"config":{"grain":"year"}}`
		older   = `{"id":"older","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":4,"style":"table"}}`
		balance = `{"id":"balances","kind":"balances","config":{}}`
	)
	for _, primary := range []string{"recent", "older"} {
		definition := tag(primary, flow, recent, balance, yearly, older)
		putPage(t, client, "tag", definition)
		stored := getPage(t, client, "tag", nil)
		requireDefinition(t, "tag page with two reports and two previews, primary "+primary, stored.Definition, definition)
		if len(stored.Notices) != 0 {
			t.Fatalf("notices = %+v, want none", stored.Notices)
		}
	}

	requireRejections(t, client, "tag", []rejection{
		{name: "only report unbound", body: tag("recent", `{"id":"flow","kind":"flow_report","config":{}}`, recent), fragment: `widgets: must hold at least one flow_report and one transactions preview without a filter, each bound to the shell on page "tag"`},
		{name: "primary report", body: tag("flow", flow, recent), fragment: `primary_widget: must be a transactions preview without a filter bound to the shell on page "tag"`},
		{name: "editor", body: tag("list", flow, recent, `{"id":"list","kind":"tag_list","config":{}}`), fragment: `widgets[2]: is not allowed; page "tag" holds at least`},
	})
}

type rejection struct{ name, body, fragment string }

func requireRejections(t *testing.T, client *apptest.Client, id string, rejections []rejection) {
	t.Helper()
	for _, testCase := range rejections {
		t.Run(testCase.name, func(t *testing.T) {
			rejected, err := client.REST().PutPageWithBodyWithResponse(context.Background(), id, "application/json", strings.NewReader(testCase.body))
			requireClientResponse(t, "reject "+testCase.name, err, rejected.StatusCode(), http.StatusBadRequest, rejected.Body)
			if rejected.JSON400 == nil || rejected.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest || !strings.Contains(rejected.JSON400.Error.Message, testCase.fragment) {
				t.Fatalf("rejection = %s, want invalid_request naming %q", rejected.Body, testCase.fragment)
			}
		})
	}
}
