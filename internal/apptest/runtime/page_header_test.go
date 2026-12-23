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

func TestBuiltinPagesFrameTheirTablesAndOfferOneHeaderAction(t *testing.T) {
	client := apptest.New(t)
	list := func(id, title, kind, label string) string {
		return `{"id":"` + id + `","title":"` + title + `",` +
			`"header":{"action":{"label":"` + label + `","target":{"widget":"list","command":"create"}}},` +
			`"primary_widget":"list","widgets":[{"id":"list","kind":"` + kind + `","show_header":false,"show_add":false,"fill":true,"config":{}}]}`
	}
	for id, want := range map[string]string{
		"recurring":  list("recurring", "Recurring", "recurring_list", "New definition"),
		"accounts":   list("accounts", "Accounts", "account_list", "New account"),
		"categories": list("categories", "Categories", "category_list", "New category"),
		"tags":       list("tags", "Tags", "tag_list", "New tag"),
		"members":    list("members", "Members", "member_list", "New member"),
		"templates":  list("templates", "Templates", "template_list", "New template"),
		"transactions": `{"id":"transactions","title":"Transactions",` +
			`"header":{"action":{"label":"New transaction","target":{"editor":"transaction"}}},` +
			`"primary_widget":"list","widgets":[{"id":"list","kind":"transactions","show_header":false,"show_add":false,"fill":true,"config":{"form":"full"}}]}`,
		"member": `{"id":"member","title":"Member","scope":{"source":"url","entity_kind":"member","scope_kind":"leaf"},"primary_widget":"list",` +
			`"widgets":[{"id":"list","kind":"transactions","show_header":false,"show_add":false,"fill":true,"scope":{"source":"shell"},"config":{"form":"full"}}]}`,
		"account": `{"id":"account","title":"Account","scope":{"source":"url","entity_kind":"account","scope_kind":"leaf"},"primary_widget":"register","widgets":[` +
			`{"id":"summary","kind":"account_summary","scope":{"source":"shell"},"config":{}},` +
			`{"id":"register","kind":"account_register","show_header":false,"fill":true,"scope":{"source":"shell"},"config":{}}]}`,
		"account_group": `{"id":"account_group","title":"Account group","scope":{"source":"url","entity_kind":"account","scope_kind":"group"},"primary_widget":"register","widgets":[` +
			`{"id":"summary","kind":"account_summary","show_header":false,"scope":{"source":"shell"},"config":{}},` +
			`{"id":"register","kind":"account_register","show_header":false,"fill":true,"scope":{"source":"shell"},"config":{}}]}`,
	} {
		requireDefinition(t, "default "+id, getPage(t, client, id, nil).Definition, want)
	}
}

func TestPageSwitchesAndHeaderActionsRoundTripAsWritten(t *testing.T) {
	client := apptest.New(t)
	for _, definition := range []string{
		`{"id":"custom_desk","title":"Desk","header":{"action":{"label":"Record spend","target":{"editor":"transaction"}}},"widgets":[` +
			`{"id":"recent","kind":"transactions","width":"wide","show_header":false,"config":{"form":"preview","limit":3}},` +
			`{"id":"funds","kind":"balances","width":"narrow","show_header":true,"config":{}}]}`,
		`{"id":"custom_help","title":"Help","header":{"action":{"label":"Read the guide","target":{"link":"https://example.com/mina/guide?section=pages#top"}}},"widgets":[{"id":"pulse","kind":"month_pulse","config":{}}]}`,
		`{"id":"overview","title":"Overview","header":{"action":{"label":"Spending","target":{"link":"/transactions?filter=class%3Aspend"}}},"widgets":[{"id":"flow","kind":"flow_report","show_header":false,"config":{}}]}`,
		`{"id":"custom_plain","title":"Plain","header":{},"widgets":[{"id":"report","kind":"sql","show_header":false,"config":{"query":"SELECT 1 AS one","display":"table"}}]}`,
		`{"id":"tags","title":"Tags","header":{"action":{"label":"New template","target":{"editor":"template"}}},"primary_widget":"list","widgets":[{"id":"list","kind":"tag_list","show_header":true,"show_add":true,"fill":false,"config":{}}]}`,
		`{"id":"categories","title":"Categories","primary_widget":"list","widgets":[{"id":"list","kind":"category_list","config":{}}]}`,
		`{"id":"recurring","title":"Recurring","header":{"action":{"label":"Plan a bill","target":{"editor":"recurring"}}},"primary_widget":"list","widgets":[{"id":"list","kind":"recurring_list","width":"full","fill":true,"config":{}}]}`,
		`{"id":"members","title":"People","header":{"action":{"label":"Add person","target":{"widget":"people","command":"create"}}},"primary_widget":"people","widgets":[{"id":"people","kind":"member_list","show_add":false,"config":{}}]}`,
		`{"id":"transactions","title":"Transactions","header":{"action":{"label":"Ledger guide","target":{"link":"/pages/custom_help"}}},"primary_widget":"list","widgets":[{"id":"list","kind":"transactions","show_add":true,"fill":false,"config":{"form":"full"}}]}`,
		`{"id":"account","title":"Account","scope":{"source":"url","entity_kind":"account","scope_kind":"leaf"},"primary_widget":"register","widgets":[` +
			`{"id":"register","kind":"account_register","show_header":true,"fill":false,"scope":{"source":"shell"},"config":{}},` +
			`{"id":"summary","kind":"account_summary","show_header":false,"scope":{"source":"shell"},"config":{}}]}`,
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

func TestPageSwitchesAndHeaderActionsRejectEveryInvalidPart(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()
	const valid = `{"id":"custom_desk","title":"Desk","widgets":[{"id":"funds","kind":"balances","config":{}}]}`
	putPage(t, client, "custom_desk", valid)
	custom := func(header string, widgets string) string {
		if header != "" {
			header = `"header":` + header + ","
		}
		return `{"id":"custom_desk","title":"Desk",` + header + `"widgets":[` + widgets + `]}`
	}
	const funds = `{"id":"funds","kind":"balances","config":{}}`
	action := func(target string) string {
		return custom(`{"action":{"label":"Go","target":`+target+`}}`, funds)
	}
	tags := func(header string, widget string) string {
		if header != "" {
			header = `"header":` + header + ","
		}
		return `{"id":"tags","title":"Tags",` + header + `"primary_widget":"list","widgets":[` + widget + `]}`
	}
	const tagList = `{"id":"list","kind":"tag_list","config":{}}`
	const badLink = "header.action.target.link: must be an in-app path starting with / or an https URL"
	for _, testCase := range []struct {
		name     string
		id       string
		body     string
		fragment string
	}{
		{name: "show_header not a boolean", body: custom("", `{"id":"funds","kind":"balances","show_header":"no","config":{}}`), fragment: "widgets[0].show_header: must be a boolean"},
		{name: "null fill", id: "tags", body: tags("", `{"id":"list","kind":"tag_list","fill":null,"config":{}}`), fragment: "widgets[0].fill: must not be null"},
		{name: "show_add without an add button", body: custom("", `{"id":"funds","kind":"balances","show_add":false,"config":{}}`), fragment: "widgets[0].show_add: balances has no add button"},
		{name: "show_add on a preview", body: custom("", `{"id":"recent","kind":"transactions","show_add":true,"config":{"form":"preview","limit":3}}`), fragment: "widgets[0].show_add: a transactions preview has no add button"},
		{name: "show_add on a register", id: "account", body: `{"id":"account","title":"Account","scope":{"source":"url","entity_kind":"account","scope_kind":"leaf"},"primary_widget":"register","widgets":[` +
			`{"id":"summary","kind":"account_summary","scope":{"source":"shell"},"config":{}},` +
			`{"id":"register","kind":"account_register","show_add":true,"scope":{"source":"shell"},"config":{}}]}`, fragment: "widgets[1].show_add: account_register has no add button"},
		{name: "fill on a summary", id: "account", body: `{"id":"account","title":"Account","scope":{"source":"url","entity_kind":"account","scope_kind":"leaf"},"primary_widget":"register","widgets":[` +
			`{"id":"summary","kind":"account_summary","fill":false,"scope":{"source":"shell"},"config":{}},` +
			`{"id":"register","kind":"account_register","scope":{"source":"shell"},"config":{}}]}`, fragment: "widgets[0].fill: account_summary cannot fill the page"},
		{name: "fill on a preview", body: custom("", `{"id":"recent","kind":"transactions","fill":true,"config":{"form":"preview","limit":3}}`), fragment: "widgets[0].fill: a transactions preview cannot fill the page"},
		{name: "narrow fill", id: "tags", body: tags("", `{"id":"list","kind":"tag_list","width":"narrow","fill":true,"config":{}}`), fragment: "widgets[0].fill: needs full width"},
		{name: "header not an object", body: custom(`"New"`, funds), fragment: "header"},
		{name: "unknown header property", body: custom(`{"color":"blue"}`, funds), fragment: "header"},
		{name: "action without a label", body: custom(`{"action":{"target":{"editor":"transaction"}}}`, funds), fragment: "header.action"},
		{name: "blank label", body: custom(`{"action":{"label":"  ","target":{"editor":"transaction"}}}`, funds), fragment: "header.action.label: must be nonblank plain text"},
		{name: "label with a line break", body: custom(`{"action":{"label":"New\ntag","target":{"editor":"transaction"}}}`, funds), fragment: "header.action.label: must be nonblank plain text"},
		{name: "target naming nothing", body: action(`{}`), fragment: "header.action.target: must name exactly one of editor, widget or link"},
		{name: "target naming two", body: action(`{"editor":"transaction","link":"/transactions"}`), fragment: "header.action.target: must name exactly one of editor, widget or link"},
		{name: "unknown editor", body: action(`{"editor":"account"}`), fragment: "header.action.target.editor: must be transaction, template or recurring"},
		{name: "command beside an editor", body: action(`{"editor":"transaction","command":"create"}`), fragment: "header.action.target.command: is supported only with widget"},
		{name: "widget not on the page", id: "tags", body: tags(`{"action":{"label":"New tag","target":{"widget":"tags","command":"create"}}}`, tagList), fragment: "header.action.target.widget: must name a widget on the page"},
		{name: "widget without create", body: action(`{"widget":"funds","command":"create"}`), fragment: "header.action.target.widget: balances has no create command"},
		{name: "full browser without create", id: "transactions", body: `{"id":"transactions","title":"Transactions","header":{"action":{"label":"New","target":{"widget":"list","command":"create"}}},"primary_widget":"list","widgets":[{"id":"list","kind":"transactions","config":{"form":"full"}}]}`, fragment: "header.action.target.widget: transactions has no create command"},
		{name: "widget without a command", id: "tags", body: tags(`{"action":{"label":"New tag","target":{"widget":"list"}}}`, tagList), fragment: "header.action.target.command: is required"},
		{name: "unknown command", id: "tags", body: tags(`{"action":{"label":"New tag","target":{"widget":"list","command":"delete"}}}`, tagList), fragment: "header.action.target.command: must be create"},
		{name: "relative link", body: action(`{"link":"transactions"}`), fragment: badLink},
		{name: "empty link", body: action(`{"link":""}`), fragment: badLink},
		{name: "protocol-relative link", body: action(`{"link":"//example.com/mina"}`), fragment: badLink},
		{name: "backslash link", body: action(`{"link":"/\\example.com"}`), fragment: badLink},
		{name: "plain http link", body: action(`{"link":"http://example.com"}`), fragment: badLink},
		{name: "script link", body: action(`{"link":"javascript:alert(1)"}`), fragment: badLink},
		{name: "link with a space", body: action(`{"link":"/transactions?q=a b"}`), fragment: badLink},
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
	for _, id := range []string{"tags", "transactions", "account"} {
		if source := getPage(t, client, id, nil).Source; source != httpclient.PageSourceDefault {
			t.Fatalf("%s source after rejected writes = %s, want default", id, source)
		}
	}
}
