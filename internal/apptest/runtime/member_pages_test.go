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

func TestEveryBuiltInPageTakesReadOnlyWidgetsAroundItsOwn(t *testing.T) {
	client := apptest.New(t)
	pages := map[string]string{"member": memberPage(notesWidget, controlsWidget, memberBrowser, memberPreview)}
	for id, table := range map[string]string{
		"transactions": `"kind":"transactions","config":{"form":"full"}`,
		"recurring":    `"kind":"recurring_list","config":{}`,
		"categories":   `"kind":"category_list","config":{}`,
		"tags":         `"kind":"tag_list","config":{}`,
		"members":      `"kind":"member_list","config":{}`,
		"templates":    `"kind":"template_list","config":{}`,
	} {
		pages[id] = fmt.Sprintf(`{"id":%q,"title":"Page","primary_widget":"list","widgets":[%s,%s,{"id":"list",%s,%s},%s]}`, id, fundsWidget, controlsWidget, nativeTableKeys, table, notesWidget)
	}
	for id, definition := range pages {
		putPage(t, client, id, definition)
		stored := getPage(t, client, id, nil)
		requireDefinition(t, id, stored.Definition, definition)
		if len(stored.Notices) != 0 {
			t.Fatalf("%s notices = %+v, want none", id, stored.Notices)
		}
	}
}

func TestBuiltInPagesKeepTheirEditorAndTheMemberBrowserItsShell(t *testing.T) {
	client := apptest.New(t)
	avery := client.Scenario().Member("Avery").MemberId
	requireRejections(t, client, "members", []rejection{
		{name: "full browser for the list", body: `{"id":"members","title":"Members","primary_widget":"list","widgets":[` + unboundBrowser + `]}`, fragment: `widgets[0]: is not allowed; page "members" holds exactly one editable member_list widget as its editor`},
	})
	requireRejections(t, client, "transactions", []rejection{
		{name: "list beside the browser", body: `{"id":"transactions","title":"Transactions","primary_widget":"list","widgets":[` + unboundBrowser + `,{"id":"tags","kind":"tag_list","config":{}}]}`, fragment: "widgets[1]: is a second editable widget"},
	})
	requireRejections(t, client, "member", []rejection{
		{name: "unbound browser", body: memberPage(unboundBrowser), fragment: `widgets[0]: is not allowed; page "member" holds exactly one full transactions widget bound to the shell`},
		{name: "browser fixed to a member", body: memberPage(fmt.Sprintf(`{"id":"list","kind":"transactions","scope":{"source":"fixed","entity_kind":"member","scope_kind":"leaf","id":%d},"config":{"form":"full"}}`, avery)), fragment: `widgets[0]: is not allowed; page "member" holds exactly one full transactions widget bound to the shell as its editor`},
	})
}
