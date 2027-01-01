package runtime_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
)

func periodPage(id, fields, variables string, widgets ...string) string {
	return fmt.Sprintf(`{"id":%q,"title":"Review",%s"variables":[%s],"widgets":[%s]}`, id, fields, variables, strings.Join(widgets, ","))
}

func TestPeriodControlsAndReadersNameAPeriod(t *testing.T) {
	client := apptest.New(t)
	client.Scenario().Category("Food:Dining")
	const (
		review  = `{"id":"review","kind":"period_control","area":"header","title":"Review window","config":{"variable":"review"}}`
		flow    = `{"id":"flow","kind":"flow_report","title":"Household flow","reads":{"period":"review"},"config":{}}`
		food    = `{"id":"food","kind":"flow_report","reads":{"period":"review"},"config":{"include_category_path":["Food"],"economic_intent":"expense"}}`
		row     = `{"id":"row","kind":"controls","config":{}}`
		lines   = `{"id":"lines","kind":"transactions","controls":"row","reads":{"period":"review"},"scope":{"source":"fixed","entity_kind":"category","scope_kind":"group","path":"Food"},"config":{"form":"browse","filter":"initiated<=$(today)"}}`
		history = `{"id":"history","kind":"period","label":"Long run","grain":"year","period_count":3,"anchor_date":"2020-06-01"}`
		years   = `{"id":"years","kind":"period_control","title":"Long run","show_header":false,"width":"wide","config":{"variable":"history"}}`
		trend   = `{"id":"trend","kind":"flow_report","reads":{"period":"history"},"config":{}}`
	)
	months := periodVariable(`,"grain":"month","period_count":12`)
	one := []string{"review"}
	for _, page := range []struct {
		id, definition string
		reads          map[string][]string
	}{
		{"custom_review", periodPage("custom_review", `"primary_widget":"lines",`, months, flow, review, food, row, lines),
			map[string][]string{"review": one, "flow": one, "food": one, "lines": one}},
		{"custom_pair", periodPage("custom_pair", "", months+","+history, review, flow, years, trend),
			map[string][]string{"review": one, "flow": one, "years": {"history"}, "trend": {"history"}}},
		{"tag", periodPage("tag", `"scope":{"source":"url","entity_kind":"tag","scope_kind":"leaf"},`, periodVariable(""),
			`{"id":"window","kind":"period_control","config":{"variable":"review"}}`,
			`{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"reads":{"period":"review"},"config":{"trend":"rolling_sum"}}`),
			map[string][]string{"window": one, "flow": one}},
		{"custom_readers", periodPage("custom_readers", "", months, flow, row, lines), map[string][]string{"flow": one, "lines": one}},
		{"custom_control", periodPage("custom_control", "", months, review), map[string][]string{"review": one}},
	} {
		putPage(t, client, page.id, page.definition)
		got := getPage(t, client, page.id, nil)
		requireDefinition(t, page.id, got.Definition, page.definition)
		if len(got.Notices) != 0 {
			t.Errorf("%s notices = %+v", page.id, got.Notices)
		}
		if !reflect.DeepEqual(got.Reads.Widgets, page.reads) {
			t.Errorf("%s reads = %v, want %v", page.id, got.Reads.Widgets, page.reads)
		}
	}
}

func TestPeriodControlsAndReadersAreRejectedByField(t *testing.T) {
	client := apptest.New(t)
	const (
		control = `{"id":"set","kind":"period_control","config":{"variable":"review"}}`
		report  = `{"id":"flow","kind":"flow_report","reads":{"period":"review"},"config":{}}`
		titled  = `{"id":"other","kind":"period_control","title":"Window","config":{"variable":"review"}}`
	)
	with := func(widget, field string) string {
		return strings.Replace(widget, `"config"`, field+`,"config"`, 1)
	}
	configured := func(widget, config string) string {
		before, _, _ := strings.Cut(widget, `"config"`)
		return before + `"config":{` + config + `}}`
	}
	var cases []rejection
	for _, tc := range []struct{ widgets, want string }{
		{configured(control, ""), "widgets[0].config.variable: is required"},
		{configured(control, `"variable":"set"`), `widgets[0].config.variable: "set" is not a variable of the page`},
		{configured(control, `"variable":"as_of"`), `widgets[0].config.variable: "as_of" is not a period variable`},
		{configured(control, `"variable":"review","grain":"month"`), "widgets[0].config.grain: is not a supported property"},
		{control + "," + titled, "widgets[0].title: each period control needs a distinct title"},
		{with(control, `"title":"Window"`) + "," + titled, "widgets[1].title: each period control needs a distinct title"},
		{with(control, `"scope":{"source":"fixed","entity_kind":"tag","scope_kind":"leaf","id":1}`), "widgets[0].scope:"},
		{with(control, `"controls":"row"`) + `,{"id":"row","kind":"controls","config":{}}`, "widgets[0].controls:"},
		{with(control, `"reads":{"period":"review"}`), "widgets[0].reads:"},
		{with(control, `"group":"card"`) + `,{"id":"card","kind":"group","config":{}}`, "widgets[0].group:"},
		{with(control, `"show_add":false`), "widgets[0].show_add:"},
		{with(control, `"fill":false`), "widgets[0].fill:"},
		{`{"id":"list","kind":"balances","reads":{"period":"review"},"config":{}}`, "widgets[0].reads:"},
		{`{"id":"list","kind":"transactions","reads":{"period":"review"},"config":{"form":"preview","limit":1}}`, "widgets[0].reads:"},
		{`{"id":"list","kind":"transactions","reads":{"period":"review"},"config":{"form":"full"}}`, "widgets[0].reads:"},
		{strings.Replace(report, `{"period":"review"}`, "{}", 1), "widgets[0].reads:"},
		{strings.Replace(report, `"review"`, `"review","other":"review"`, 1), "widgets[0].reads:"},
		{control + "," + strings.Replace(report, `"review"`, `"set"`, 1), "widgets[1].reads.period: must name a period variable of the page"},
		{strings.Replace(report, `"review"`, `"as_of"`, 1), "widgets[0].reads.period: must name a period variable of the page"},
		{configured(report, `"grain":"month"`), "widgets[0].config.grain: is supplied by reads.period"},
		{configured(report, `"period_count":12`), "widgets[0].config.period_count: is supplied by reads.period"},
		{configured(report, `"anchor_date":"2020-01-01"`), "widgets[0].config.anchor_date: is supplied by reads.period"},
	} {
		variables := periodVariable("") + `,{"id":"as_of","kind":"value","label":"As of","type":"date","value":"2026-05-31"}`
		cases = append(cases, rejection{name: tc.want, body: periodPage("custom_review", "", variables, tc.widgets), fragment: tc.want})
	}
	requireRejections(t, client, "custom_review", cases)
}
