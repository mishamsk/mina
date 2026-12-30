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
			`{"id":"recent","kind":"transactions","title":"Recent transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8,"style":"table","filter":"lifecycle:active and initiated<=+0d"}}]}`
		requireDefinition(t, "default "+template.id, withoutHeaderText(t, getPage(t, client, template.id, nil).Definition), want)
	}
}

func TestTablePreviewWithAnAccountAndFilter(t *testing.T) {
	client := apptest.New(t)
	checking := client.Scenario().Account("Bank:Checking").AccountId
	definition := fmt.Sprintf(`{"id":"custom_checking","title":"Checking","widgets":[{"id":"recent","kind":"transactions",`+
		`"scope":{"source":"fixed","entity_kind":"account","scope_kind":"leaf","id":%d},`+
		`"config":{"form":"preview","limit":5,"style":"table","filter":"class:spend"}}]}`, checking)
	putPage(t, client, "custom_checking", definition)
	stored := getPage(t, client, "custom_checking", nil)
	requireDefinition(t, "custom page with a table preview", stored.Definition, definition)
	if len(stored.Notices) != 0 {
		t.Fatalf("notices = %+v, want none", stored.Notices)
	}

	requireRejections(t, client, "custom_checking", []rejection{
		{name: "unknown style", body: strings.Replace(definition, `"table"`, `"grid"`, 1), fragment: "widgets[0].config.style: must be compact or table"},
	})
}

func TestTagPageTakesMoreBoundReportsAndPreviewsBesideOtherWidgets(t *testing.T) {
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
	for _, definition := range []string{
		tag("recent", flow, recent, balance, yearly, older),
		tag("older", flow, recent, balance, yearly, older),
		tag("list", flow, recent, `{"id":"list","kind":"tag_list","config":{}}`),
	} {
		putPage(t, client, "tag", definition)
		stored := getPage(t, client, "tag", nil)
		requireDefinition(t, "tag page", stored.Definition, definition)
		if len(stored.Notices) != 0 {
			t.Fatalf("notices = %+v, want none", stored.Notices)
		}
	}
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

func TestPageGroups(t *testing.T) {
	client := apptest.New(t)
	const definition = `{"id":"custom_groups","title":"Groups","widgets":[` +
		`{"id":"chart","kind":"sql","width":"narrow","group":"card","config":{"query":"SELECT 1 AS spent","display":"table"}},` +
		`{"id":"card","kind":"group","title":"Travel","width":"wide","config":{"split":[1,3]}},` +
		`{"id":"note","kind":"markdown","group":"card","config":{"text":"Mostly flights."}}]}`
	putPage(t, client, "custom_groups", definition)
	requireDefinition(t, "groups", getPage(t, client, "custom_groups", nil).Definition, definition)
	with := func(old, new string) string { return strings.Replace(definition, old, new, 1) }
	requireRejections(t, client, "custom_groups", []rejection{
		{name: "unknown group", body: with(`"group":"card"`, `"group":"cards"`), fragment: "widgets[0].group: must name a group on the page"},
		{name: "not a group", body: with(`"group":"card"`, `"group":"note"`), fragment: "widgets[0].group: must name a group on the page"},
		{name: "empty group", body: strings.ReplaceAll(definition, `"group":"card",`, ""), fragment: "widgets[1]: is a group no widget names"},
		{name: "group in a group", body: with(`"title":"Travel"`, `"group":"card"`), fragment: "widgets[1].group: is not supported by group"},
		{name: "kind without a flat form", body: with(`"kind":"markdown","group":"card","config":{"text":"Mostly flights."}`, `"kind":"balances","group":"card","config":{}`), fragment: "widgets[2].group: is not supported by balances"},
		{name: "one column", body: with(`[1,3]`, `[1]`), fragment: "widgets[1].config.split: must hold two to four columns"},
		{name: "five columns", body: with(`[1,3]`, `[1,1,1,1,1]`), fragment: "widgets[1].config.split: must hold two to four columns"},
		{name: "no share", body: with(`[1,3]`, `[1,0]`), fragment: "widgets[1].config.split[1]: must be a positive integer"},
		{name: "text share", body: with(`[1,3]`, `["1",3]`), fragment: "widgets[1].config.split[0]: must be a positive integer"},
	})
}
