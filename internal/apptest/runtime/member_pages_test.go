package runtime_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
)

const (
	fundsWidget     = `{"id":"funds","kind":"balances","config":{}}`
	notesWidget     = `{"id":"notes","kind":"markdown","config":{"text":"Plan"}}`
	controlsWidget  = `{"id":"controls","kind":"controls","area":"header","show_header":false,"config":{}}`
	memberBrowser   = `{"id":"list","kind":"transactions","show_header":false,"show_add":false,"fill":true,"controls":"controls","scope":{"source":"shell"},"config":{"form":"full"}}`
	memberPreview   = `{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":5}}`
	unboundBrowser  = `{"id":"list","kind":"transactions","config":{"form":"full"}}`
	nativeTableKeys = `"show_header":false,"show_add":false,"fill":true,"controls":"controls"`
)

// memberPage is a Member template holding the given widgets around its browser.
func memberPage(widgets ...string) string {
	return `{"id":"member","title":"Member","scope":{"source":"url","entity_kind":"member","scope_kind":"leaf"},"primary_widget":"list","widgets":[` + strings.Join(widgets, ",") + `]}`
}

func TestEveryBuiltInPageKeepsItsEditorAndWidgetsAroundIt(t *testing.T) {
	client := apptest.New(t)
	avery := client.Scenario().Member("Avery").MemberId
	type page struct{ id, definition string }
	pages := []page{
		{"member", memberPage(notesWidget, controlsWidget, memberBrowser, memberPreview)},
		{"member", memberPage(unboundBrowser)},
		{"member", memberPage(fmt.Sprintf(`{"id":"list","kind":"transactions","scope":{"source":"fixed","entity_kind":"member","scope_kind":"leaf","id":%d},"config":{"form":"full"}}`, avery))},
	}
	for id, table := range map[string]string{
		"transactions": `"kind":"transactions","config":{"form":"full"}`,
		"recurring":    `"kind":"recurring_list","config":{}`,
		"categories":   `"kind":"category_list","config":{}`,
		"tags":         `"kind":"tag_list","config":{}`,
		"members":      `"kind":"member_list","config":{}`,
		"templates":    `"kind":"template_list","config":{}`,
	} {
		pages = append(pages, page{id, fmt.Sprintf(`{"id":%q,"title":"Page","primary_widget":"list","widgets":[%s,%s,{"id":"list",%s,%s},%s]}`, id, fundsWidget, controlsWidget, nativeTableKeys, table, notesWidget)})
	}
	for _, page := range pages {
		putPage(t, client, page.id, page.definition)
		stored := getPage(t, client, page.id, nil)
		requireDefinition(t, page.id, stored.Definition, page.definition)
		if len(stored.Notices) != 0 {
			t.Fatalf("%s notices = %+v, want none", page.id, stored.Notices)
		}
	}
}

func TestPagesRejectASecondEditor(t *testing.T) {
	client := apptest.New(t)
	requireRejections(t, client, "transactions", []rejection{
		{name: "list beside the browser", body: `{"id":"transactions","title":"Transactions","primary_widget":"list","widgets":[` + unboundBrowser + `,{"id":"tags","kind":"tag_list","config":{}}]}`, fragment: "widgets[1]: is a second editable widget"},
	})
}
