package runtime_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestMarkdownAndDividerWidgetsRoundTripAsWritten(t *testing.T) {
	client := apptest.New(t)
	const notes = `"# Plan\n\nPay <rent> & \"utilities\" by the 1st.\n\n<b>bold?</b> <script>alert(1)</script>\n\n| Who | Owes |\n| --- | ---: |\n| Sam | 5 < 6 |\n"`
	for _, page := range []struct{ id, definition string }{
		{"overview", `{"id":"overview","title":"Overview","widgets":[` +
			`{"id":"household_notes","kind":"markdown","width":"narrow","config":{"text":` + notes + `}},` +
			`{"id":"balances","kind":"balances","width":"wide","config":{}},` +
			`{"id":"rule","kind":"divider","config":{}},` +
			`{"id":"aside","kind":"markdown","width":"wide","show_header":false,"config":{"text":"- [ ] file taxes\n- [x] ~~renew~~ <i>card</i>"}}]}`},
		{"custom_household_notes", `{"id":"custom_household_notes","title":"Notes","widgets":[` +
			`{"id":"recent","kind":"transactions","width":"wide","config":{"form":"preview","limit":3}},` +
			`{"id":"plan","kind":"markdown","width":"narrow","show_header":true,"config":{"text":` + notes + `}},` +
			`{"id":"top_rule","kind":"divider","width":"full","config":{}},` +
			`{"id":"second_rule","kind":"divider","config":{}},` +
			`{"id":"quiet","kind":"markdown","show_header":false,"config":{"text":"---\ntitle: not front matter\n---"}}]}`},
	} {
		requireDefinition(t, "stored "+page.id, putPage(t, client, page.id, page.definition).Definition, page.definition)
		requireDefinition(t, "read "+page.id, getPage(t, client, page.id, nil).Definition, page.definition)
	}
}

func TestMarkdownAndDividerWidgetsRejectWhatTheyDoNotTake(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()
	custom := func(widget string) string {
		return `{"id":"custom_notes","title":"Notes","widgets":[` + widget + `]}`
	}
	const tagScope = `{"source":"fixed","entity_kind":"tag","scope_kind":"leaf","id":1}`
	for _, testCase := range []struct {
		name     string
		id       string
		body     string
		fragment string
	}{
		{name: "markdown without text", body: custom(`{"id":"notes","kind":"markdown","config":{}}`), fragment: "widgets[0].config.text: is required"},
		{name: "markdown blank text", body: custom(`{"id":"notes","kind":"markdown","config":{"text":" \n\t"}}`), fragment: "widgets[0].config.text: must be nonblank Markdown text"},
		{name: "markdown non-string text", body: custom(`{"id":"notes","kind":"markdown","config":{"text":["# Plan"]}}`), fragment: "widgets[0].config.text: must be a string"},
		{name: "markdown other config key", body: custom(`{"id":"notes","kind":"markdown","config":{"text":"Plan","title":"Plan"}}`), fragment: "widgets[0].config.title: is not a supported property"},
		{name: "markdown show_add", body: custom(`{"id":"notes","kind":"markdown","show_add":false,"config":{"text":"Plan"}}`), fragment: "widgets[0].show_add: is not supported by markdown"},
		{name: "markdown fill", body: custom(`{"id":"notes","kind":"markdown","fill":true,"config":{"text":"Plan"}}`), fragment: "widgets[0].fill: is not supported by markdown"},
		{name: "markdown scope", body: custom(`{"id":"notes","kind":"markdown","scope":` + tagScope + `,"config":{"text":"Plan"}}`), fragment: "widgets[0].scope: markdown cannot take a fixed tag scope"},
		{name: "divider config key", body: custom(`{"id":"rule","kind":"divider","config":{"style":"dashed"}}`), fragment: "widgets[0].config.style: is not a supported property"},
		{name: "divider show_header", body: custom(`{"id":"rule","kind":"divider","show_header":true,"config":{}}`), fragment: "widgets[0].show_header: is not supported by divider"},
		{name: "divider show_add", body: custom(`{"id":"rule","kind":"divider","show_add":false,"config":{}}`), fragment: "widgets[0].show_add: is not supported by divider"},
		{name: "divider fill", body: custom(`{"id":"rule","kind":"divider","fill":false,"config":{}}`), fragment: "widgets[0].fill: is not supported by divider"},
		{name: "divider scope", body: custom(`{"id":"rule","kind":"divider","scope":` + tagScope + `,"config":{}}`), fragment: "widgets[0].scope: divider cannot take a fixed tag scope"},
		{
			name:     "header action on markdown",
			body:     `{"id":"custom_notes","title":"Notes","header":{"action":{"label":"Add","target":{"widget":"notes","command":"create"}}},"widgets":[{"id":"notes","kind":"markdown","config":{"text":"Plan"}}]}`,
			fragment: "header.action.target.widget: markdown has no create command",
		},
		{
			name:     "markdown on a list page",
			id:       "tags",
			body:     `{"id":"tags","title":"Tags","primary_widget":"list","widgets":[{"id":"list","kind":"tag_list","config":{}},{"id":"notes","kind":"markdown","config":{"text":"Plan"}}]}`,
			fragment: `widgets[1]: is not allowed; page "tags" holds exactly one tag_list widget`,
		},
		{
			name:     "divider on a list page",
			id:       "tags",
			body:     `{"id":"tags","title":"Tags","primary_widget":"list","widgets":[{"id":"rule","kind":"divider","config":{}},{"id":"list","kind":"tag_list","config":{}}]}`,
			fragment: `widgets[0]: is not allowed; page "tags" holds exactly one tag_list widget`,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			id := testCase.id
			if id == "" {
				id = "custom_notes"
			}
			rejected, err := client.REST().PutPageWithBodyWithResponse(ctx, id, "application/json", strings.NewReader(testCase.body))
			requireClientResponse(t, "reject "+testCase.name, err, rejected.StatusCode(), http.StatusBadRequest, rejected.Body)
			if rejected.JSON400 == nil || rejected.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest || !strings.Contains(rejected.JSON400.Error.Message, testCase.fragment) {
				t.Fatalf("rejection = %s, want invalid_request naming %q", rejected.Body, testCase.fragment)
			}
		})
	}
	missing, err := client.REST().GetPageWithResponse(ctx, "custom_notes", nil)
	requireClientResponse(t, "read custom page after rejected writes", err, missing.StatusCode(), http.StatusNotFound, missing.Body)
}
