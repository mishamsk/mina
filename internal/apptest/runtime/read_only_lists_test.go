package runtime_test

import (
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
)

func TestReadOnlyListsRoundTripWithAndWithoutAnEditor(t *testing.T) {
	client := apptest.New(t)
	const lists = `{"id":"custom_lists","title":"Lists","primary_widget":"trips","widgets":[
		{"id":"trips","kind":"tag_list","controls":"search","config":{"read_only":true,"q":"Trip"}},
		{"id":"all","kind":"tag_list","config":{"read_only":true,"include_hidden":true}},
		{"id":"accounts","kind":"account_list","fill":true,"config":{"read_only":true,"account_type":["owned"]}},
		{"id":"categories","kind":"category_list","config":{"read_only":true}},
		{"id":"members","kind":"member_list","config":{"read_only":true}},
		{"id":"templates","kind":"template_list","config":{"read_only":true}},
		{"id":"recurring","kind":"recurring_list","config":{"read_only":true}},
		{"id":"search","kind":"controls","config":{}}
	]}`

	const transactions = `{"id":"transactions","title":"Transactions","primary_widget":"list","widgets":[` + controlsWidget + `,
		{"id":"list","kind":"transactions",` + nativeTableKeys + `,"config":{"form":"full"}},
		{"id":"trips","kind":"tag_list","config":{"read_only":true,"q":"Trip"}}
	]}`
	const recurring = `{"id":"recurring","title":"Recurring","primary_widget":"list","widgets":[` + controlsWidget + `,
		{"id":"list","kind":"recurring_list",` + nativeTableKeys + `,"config":{}},
		{"id":"copy","kind":"recurring_list","config":{"read_only":true}}
	]}`

	for id, definition := range map[string]string{
		"custom_lists": lists,
		"transactions": transactions,
		"recurring":    recurring,
	} {
		putPage(t, client, id, definition)
		stored := getPage(t, client, id, nil)
		requireDefinition(t, id, stored.Definition, definition)
		if len(stored.Notices) != 0 {
			t.Fatalf("%s notices = %+v, want none", id, stored.Notices)
		}
	}
}

func TestReadOnlyListsCannotEditOrCreate(t *testing.T) {
	client := apptest.New(t)
	const list = `{"id":"list","kind":"tag_list","config":{"read_only":true}}`
	requireRejections(t, client, "custom_lists", []rejection{
		{
			name:     "editable list away from home",
			body:     `{"id":"custom_lists","title":"Lists","widgets":[{"id":"list","kind":"tag_list","config":{"read_only":false}}]}`,
			fragment: `widgets[0].config.read_only: must be true on page "custom_lists"`,
		}, {
			name:     "add switch",
			body:     `{"id":"custom_lists","title":"Lists","widgets":[{"id":"list","kind":"tag_list","show_add":false,"config":{"read_only":true}}]}`,
			fragment: "widgets[0].show_add: is not supported by a read-only tag_list",
		}, {
			name:     "create target",
			body:     `{"id":"custom_lists","title":"Lists","header":{"action":{"label":"Add","target":{"widget":"list","command":"create"}}},"widgets":[` + list + `]}`,
			fragment: "header.action.target.widget: a read-only tag_list has no create command",
		},
	})
	requireRejections(t, client, "tags", []rejection{{
		name:     "home without an editor",
		body:     `{"id":"tags","title":"Tags","primary_widget":"list","widgets":[` + list + `]}`,
		fragment: `widgets: must hold exactly one editable tag_list widget on page "tags"`,
	}})
}
