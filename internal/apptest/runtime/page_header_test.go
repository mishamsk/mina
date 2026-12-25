package runtime_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestBuiltinPagesSetWidgetSwitchesAndHeaderActions(t *testing.T) {
	client := apptest.New(t)
	const headerControls = `{"id":"controls","kind":"controls","area":"header","config":{}}`
	list := func(id, title, kind, label string) string {
		return `{"id":"` + id + `","title":"` + title + `","header":{"action":{"label":"` + label + `","target":{"widget":"list","command":"create"}}},` +
			`"primary_widget":"list","widgets":[` + headerControls + `,{"id":"list","kind":"` + kind + `","show_header":false,"show_add":false,"fill":true,"controls":"controls","config":{}}]}`
	}
	account := func(id, title, scopeKind, header, summary string) string {
		return `{"id":"` + id + `","title":"` + title + `",` + header + `"scope":{"source":"url","entity_kind":"account","scope_kind":"` + scopeKind + `"},"primary_widget":"register","widgets":[` +
			`{"id":"summary","kind":"account_summary",` + summary + `"scope":{"source":"shell"},"config":{}},` +
			`{"id":"register","kind":"account_register","show_header":false,"fill":true,"scope":{"source":"shell"},"config":{}}]}`
	}
	for id, want := range map[string]string{
		"recurring":  list("recurring", "Recurring", "recurring_list", "New definition"),
		"accounts":   list("accounts", "Accounts", "account_list", "New account"),
		"categories": list("categories", "Categories", "category_list", "New category"),
		"tags":       list("tags", "Tags", "tag_list", "New tag"),
		"members":    list("members", "Members", "member_list", "New member"),
		"templates":  list("templates", "Templates", "template_list", "New template"),
		"account": account("account", "Account", "leaf",
			`"header":{"action":{"label":"Transactions","target":{"link":"/transactions?filter=account%3A%23{id}&page=1"}}},`, ""),
		"account_group": account("account_group", "Account group", "group", "", `"show_header":false,`),
		"transactions": `{"id":"transactions","title":"Transactions","header":{"action":{"label":"New transaction","target":{"editor":"transaction"}}},` +
			`"primary_widget":"list","widgets":[` + headerControls + `,{"id":"list","kind":"transactions","show_header":false,"show_add":false,"fill":true,"controls":"controls","config":{"form":"full"}}]}`,
		"member": `{"id":"member","title":"Member","scope":{"source":"url","entity_kind":"member","scope_kind":"leaf"},"primary_widget":"list",` +
			`"widgets":[{"id":"controls","kind":"controls","config":{}},` +
			`{"id":"list","kind":"transactions","show_header":false,"show_add":false,"fill":true,"controls":"controls","scope":{"source":"shell"},"config":{"form":"full"}}]}`,
		"category": `{"id":"category","title":"Category","scope":{"source":"url","entity_kind":"category","scope_kind":"leaf"},"primary_widget":"recent","widgets":[` +
			`{"id":"flow","kind":"flow_report","show_header":false,"scope":{"source":"shell"},"config":{}},` +
			`{"id":"recent","kind":"transactions","title":"Recent transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8,"style":"table","filter":"lifecycle:active and initiated<=+0d"}}]}`,
	} {
		requireDefinition(t, "default "+id, withoutHeaderText(t, getPage(t, client, id, nil).Definition), want)
	}
}

// withoutHeaderText drops a definition's header eyebrow, help and entity title, keeping its action.
func withoutHeaderText(t *testing.T, definition json.RawMessage) json.RawMessage {
	t.Helper()
	var page map[string]any
	if err := json.Unmarshal(definition, &page); err != nil {
		t.Fatal(err)
	}
	if header, ok := page["header"].(map[string]any); ok {
		delete(header, "eyebrow")
		delete(header, "help")
		delete(header, "entity_title")
		if len(header) == 0 {
			delete(page, "header")
		}
	}
	stripped, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}
	return stripped
}

func TestBuiltinPagesCarryEyebrowHelpAndEntityTitles(t *testing.T) {
	client := apptest.New(t)
	for _, id := range builtinPageCatalog {
		var page struct {
			Header struct {
				Eyebrow     string `json:"eyebrow"`
				Help        string `json:"help"`
				EntityTitle *bool  `json:"entity_title"`
			} `json:"header"`
		}
		if err := json.Unmarshal(getPage(t, client, id, nil).Definition, &page); err != nil {
			t.Fatal(err)
		}
		_, detail := detailPageScopes[id]
		if page.Header.Eyebrow == "" || page.Header.Help == "" || (page.Header.EntityTitle != nil) != detail || (detail && !*page.Header.EntityTitle) {
			t.Fatalf("%s header = %+v, want eyebrow and help, and an entity title only on detail pages", id, page.Header)
		}
	}
}

func TestPageSwitchesAndHeaderActionsRoundTripAsWritten(t *testing.T) {
	client := apptest.New(t)
	for _, definition := range []string{
		`{"id":"custom_desk","title":"Desk","header":{"action":{"label":"Record spend","target":{"editor":"transaction"}}},"widgets":[` +
			`{"id":"recent","kind":"transactions","show_header":false,"config":{"form":"preview","limit":3}}]}`,
		`{"id":"custom_trip","title":"Trip","header":{"eyebrow":"Travel","help":"Spending on this trip.","entity_title":true,"action":{"label":"All lines","target":{"link":"/transactions?filter=tag%3A%23{id}"}}},` +
			`"scope":{"source":"url","entity_kind":"tag","scope_kind":"leaf"},"widgets":[{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":3}}]}`,
		`{"id":"members","title":"People","header":{"action":{"label":"Add person","target":{"widget":"people","command":"create"}}},"primary_widget":"people",` +
			`"widgets":[{"id":"people","kind":"member_list","show_header":true,"show_add":false,"fill":false,"controls":"search","config":{}},{"id":"search","kind":"controls","config":{}}]}`,
		`{"id":"tags","title":"Tags","primary_widget":"list","widgets":[{"id":"bar","kind":"controls","area":"header","config":{}},{"id":"list","kind":"tag_list","controls":"bar","config":{}}]}`,
		`{"id":"transactions","title":"Transactions","header":{"action":{"label":"Guide","target":{"link":"https://example.com/guide?page=1#top"}}},"primary_widget":"list",` +
			`"widgets":[{"id":"list","kind":"transactions","show_add":true,"fill":true,"config":{"form":"full"}}]}`,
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

func TestPageSwitchesAndHeaderActionsRejectInvalidValues(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()
	const valid = `{"id":"custom_desk","title":"Desk","widgets":[{"id":"funds","kind":"balances","config":{}}]}`
	putPage(t, client, "custom_desk", valid)
	custom := func(widget, target string) string {
		header := ""
		if target != "" {
			header = `"header":{"action":{"label":"Go","target":` + target + `}},`
		}
		return `{"id":"custom_desk","title":"Desk",` + header + `"widgets":[` + widget + `]}`
	}
	const funds = `{"id":"funds","kind":"balances","config":{}}`
	tags := func(widget, target string) string {
		return `{"id":"tags","title":"Tags","header":{"action":{"label":"New tag","target":` + target + `}},"primary_widget":"list","widgets":[` + widget + `]}`
	}
	const tagList = `{"id":"list","kind":"tag_list","config":{}}`
	const badLink = "header.action.target.link: must be an https URL or an in-app path, a / followed by neither / nor \\ and without control characters"
	for _, testCase := range []struct {
		name     string
		id       string
		body     string
		fragment string
	}{
		{name: "switch not a boolean", body: custom(`{"id":"funds","kind":"balances","show_header":"no","config":{}}`, ""), fragment: "widgets[0].show_header: must be a boolean"},
		{name: "show_add without an add button", body: custom(`{"id":"funds","kind":"balances","show_add":false,"config":{}}`, ""), fragment: "widgets[0].show_add: is not supported by balances"},
		{name: "fill on a preview", body: custom(`{"id":"recent","kind":"transactions","fill":true,"config":{"form":"preview","limit":3}}`, ""), fragment: "widgets[0].fill: is not supported by a transactions preview"},
		{name: "narrow fill", id: "tags", body: tags(`{"id":"list","kind":"tag_list","width":"narrow","fill":true,"config":{}}`, `{"editor":"template"}`), fragment: "widgets[0].fill: needs full width"},
		{name: "area on a table", id: "tags", body: `{"id":"tags","title":"Tags","primary_widget":"list","widgets":[{"id":"list","kind":"tag_list","area":"header","config":{}}]}`, fragment: "widgets[0].area: is not supported by tag_list"},
		{name: "controls on a kind without a row", body: custom(`{"id":"funds","kind":"balances","controls":"funds","config":{}}`, ""), fragment: "widgets[0].controls: balances has no search and filter row"},
		{name: "controls naming another kind", id: "tags", body: `{"id":"tags","title":"Tags","primary_widget":"list","widgets":[{"id":"list","kind":"tag_list","controls":"list","config":{}}]}`, fragment: "widgets[0].controls: must name a controls widget on the page"},
		{name: "controls widget named twice", id: "tags", body: `{"id":"tags","title":"Tags","primary_widget":"list","widgets":[{"id":"bar","kind":"controls","config":{}},` +
			`{"id":"list","kind":"tag_list","controls":"bar","config":{}},{"id":"more","kind":"tag_list","controls":"bar","config":{}}]}`, fragment: "widgets[2].controls: names the controls widget widgets[1] already names"},
		{name: "controls widget named by none", id: "tags", body: `{"id":"tags","title":"Tags","primary_widget":"list","widgets":[{"id":"bar","kind":"controls","config":{}},{"id":"list","kind":"tag_list","config":{}}]}`, fragment: "widgets[0]: is a controls widget no table names"},
		{name: "blank help", body: `{"id":"custom_desk","title":"Desk","header":{"help":" "},"widgets":[` + funds + `]}`, fragment: "header.help: must be nonblank plain text"},
		{name: "entity title without a scope", body: `{"id":"custom_desk","title":"Desk","header":{"entity_title":true},"widgets":[` + funds + `]}`, fragment: "header.entity_title: needs a page scope"},
		{name: "id link without a scope", body: custom(funds, `{"link":"/accounts/{id}"}`), fragment: "header.action.target.link: uses {id}, which needs a page scope naming one entity"},
		{name: "id link on a group scope", body: `{"id":"custom_desk","title":"Desk","scope":{"source":"url","entity_kind":"tag","scope_kind":"group"},"header":{"action":{"label":"Go","target":{"link":"/tags/{id}"}}},"widgets":[` + funds + `]}`, fragment: "header.action.target.link: uses {id}, which needs a page scope naming one entity"},
		{name: "blank label", body: `{"id":"custom_desk","title":"Desk","header":{"action":{"label":" ","target":{"editor":"transaction"}}},"widgets":[` + funds + `]}`, fragment: "header.action.label: must be nonblank plain text"},
		{name: "target naming nothing", body: custom(funds, `{}`), fragment: "header.action.target: must name exactly one of editor, widget or link"},
		{name: "target naming two", body: custom(funds, `{"editor":"transaction","link":"/transactions"}`), fragment: "header.action.target: must name exactly one of editor, widget or link"},
		{name: "unknown editor", body: custom(funds, `{"editor":"account"}`), fragment: "header.action.target.editor: must be transaction, template or recurring"},
		{name: "command beside an editor", body: custom(funds, `{"editor":"transaction","command":"create"}`), fragment: "header.action.target.command: is not a supported property"},
		{name: "widget not on the page", id: "tags", body: tags(tagList, `{"widget":"tags","command":"create"}`), fragment: "header.action.target.widget: must name a widget on the page"},
		{name: "widget without create", body: custom(funds, `{"widget":"funds","command":"create"}`), fragment: "header.action.target.widget: balances has no create command"},
		{name: "unknown command", id: "tags", body: tags(tagList, `{"widget":"list","command":"delete"}`), fragment: "header.action.target.command: must be create"},
		{name: "script link", body: custom(funds, `{"link":"javascript:alert(1)"}`), fragment: badLink},
		{name: "protocol-relative link", body: custom(funds, `{"link":"//example.com/guide"}`), fragment: badLink},
		{name: "backslash link", body: custom(funds, `{"link":"/\\example.com/guide"}`), fragment: badLink},
		{name: "tab-split link", body: custom(funds, `{"link":"/\t/example.com/guide"}`), fragment: badLink},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			id := testCase.id
			if id == "" {
				id = "custom_desk"
			}
			rejected, err := client.REST().PutPageWithBodyWithResponse(ctx, id, "application/json", strings.NewReader(testCase.body))
			requireClientResponse(t, "reject "+testCase.name, err, rejected.StatusCode(), http.StatusBadRequest, rejected.Body)
			if rejected.JSON400 == nil || rejected.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest || !strings.Contains(rejected.JSON400.Error.Message, testCase.fragment) {
				t.Fatalf("rejection = %s, want invalid_request naming %q", rejected.Body, testCase.fragment)
			}
		})
	}
	requireDefinition(t, "custom page after rejected writes", getPage(t, client, "custom_desk", nil).Definition, valid)
}
