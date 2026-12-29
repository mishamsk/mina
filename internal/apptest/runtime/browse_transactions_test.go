package runtime_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
)

func TestBrowseTransactionsOnAnyPage(t *testing.T) {
	client := apptest.New(t)
	trip := client.Scenario().Tag("Trip").TagId
	client.Scenario().Tag("Dinner")

	withDefaults := func(id string, extra ...string) string {
		var page map[string]any
		if err := json.Unmarshal(getPage(t, client, id, nil).Definition, &page); err != nil {
			t.Fatal(err)
		}
		for _, widget := range extra {
			page["widgets"] = append(page["widgets"].([]any), json.RawMessage(widget))
		}
		body, err := json.Marshal(page)
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	for id, body := range map[string]string{
		"transactions": withDefaults("transactions",
			`{"id":"tags","kind":"tag_list","config":{"read_only":true,"q":"Trip"}}`,
			`{"id":"filters","kind":"controls","config":{}}`,
			`{"id":"trip","kind":"transactions","controls":"filters","config":{"form":"browse","filter":"tag:Trip","transaction_class":["spend","refund"],"search":"food","sort":"created_at","sort_dir":"asc"}}`),
		"custom_trip": fmt.Sprintf(`{"id":"custom_trip","title":"Trip","scope":{"source":"url","entity_kind":"account","scope_kind":"leaf"},"primary_widget":"activity","widgets":[
			{"id":"activity","kind":"transactions","fill":true,"scope":{"source":"shell"},"config":{"form":"browse"}},
			{"id":"meals","kind":"transactions","scope":{"source":"fixed","entity_kind":"tag","scope_kind":"leaf","id":%d},"config":{"form":"browse","filter":"tag:Dinner"}}
		]}`, trip),
		"tag": withDefaults("tag", `{"id":"activity","kind":"transactions","scope":{"source":"shell"},"config":{"form":"browse"}}`),
	} {
		putPage(t, client, id, body)
		stored := getPage(t, client, id, nil)
		requireDefinition(t, id, stored.Definition, body)
		if len(stored.Notices) != 0 {
			t.Fatalf("%s notices = %+v, want none", id, stored.Notices)
		}
	}

	page := func(fields, config string) string {
		return `{"id":"custom_trip","title":"Trip","widgets":[{"id":"table","kind":"transactions",` + fields + `"config":{"form":"browse"` + config + `}}]}`
	}
	requireRejections(t, client, "custom_trip", []rejection{
		{name: "preview limit", body: page("", `,"limit":5`), fragment: "widgets[0].config.limit"},
		{name: "add button", body: page(`"show_add":false,`, ""), fragment: "widgets[0].show_add"},
		{name: "invalid sort", body: page("", `,"sort":"amount"`), fragment: "widgets[0].config.sort"},
		{name: "no page scope", body: page(`"scope":{"source":"shell"},`, ""), fragment: "widgets[0].scope"},
	})
}
