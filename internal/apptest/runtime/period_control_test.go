package runtime_test

import (
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
)

func TestFlowReportsFollowPeriodControls(t *testing.T) {
	client := apptest.New(t)
	client.Scenario().Category("Food:Dining")
	const (
		review = `{"id":"review","kind":"period_control","area":"header","title":"Review","config":{"grain":"month","period_count":12}}`
		flow   = `{"id":"flow","kind":"flow_report","reads":{"period":"review"},"config":{}}`
		food   = `{"id":"food","kind":"flow_report","reads":{"period":"review"},"config":{"include_category_path":["Food"],"economic_intent":"expense"}}`
		years  = `{"id":"years","kind":"period_control","title":"Long run","show_header":false,"width":"wide","config":{"grain":"year","period_count":3,"anchor_date":"2020-06-01"}}`
	)
	for _, page := range []struct{ id, definition string }{
		{"custom_review", `{"id":"custom_review","title":"Spending review","widgets":[` + flow + "," + review + "," + food + `]}`},
		{"custom_pair", `{"id":"custom_pair","title":"Comparison","primary_widget":"years","widgets":[` + review + "," + flow + "," + years + "," + strings.Replace(food, "review", "years", 1) + `]}`},
		{"tag", `{"id":"tag","title":"Tag","scope":{"source":"url","entity_kind":"tag","scope_kind":"leaf"},"widgets":[
			{"id":"period","kind":"period_control","config":{}},
			{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"reads":{"period":"period"},"config":{"trend":"rolling_sum"}}]}`},
	} {
		putPage(t, client, page.id, page.definition)
		got := getPage(t, client, page.id, nil)
		requireDefinition(t, page.id, got.Definition, page.definition)
		if len(got.Notices) != 0 {
			t.Fatalf("%s notices = %+v", page.id, got.Notices)
		}
	}
}

func TestBrowseTableFollowsPeriodControl(t *testing.T) {
	client := apptest.New(t)
	client.Scenario().Category("Food:Dining")
	const page = `{"id":"custom_review","title":"Review","primary_widget":"lines","widgets":[
		{"id":"review","kind":"period_control","config":{}},
		{"id":"row","kind":"controls","config":{}},
		{"id":"lines","kind":"transactions","controls":"row","reads":{"period":"review"},
		 "scope":{"source":"fixed","entity_kind":"category","scope_kind":"group","path":"Food"},
		 "config":{"form":"browse","filter":"initiated<=+0d"}}]}`
	putPage(t, client, "custom_review", page)
	got := getPage(t, client, "custom_review", nil)
	requireDefinition(t, "custom_review", got.Definition, page)
}

func TestPeriodControlRejections(t *testing.T) {
	client := apptest.New(t)
	const control = `{"id":"period","kind":"period_control","config":{}}`
	const report = `{"id":"flow","kind":"flow_report","reads":{"period":"period"},"config":{}}`
	const pair = control + "," + report
	const second = `,{"id":"years","kind":"period_control","title":"Years","config":{}},{"id":"long","kind":"flow_report","reads":{"period":"years"},"config":{}}`
	var cases []rejection
	reject := func(name, widgets, field string) {
		body := `{"id":"custom_review","title":"Review","widgets":[` + widgets + `]}`
		cases = append(cases, rejection{name: name, body: body, fragment: field + ":"})
	}
	for _, test := range []struct{ field, value string }{
		{"grain", `"day"`}, {"period_count", "25"}, {"period_count", "5"},
		{"anchor_date", `"2025-02-30"`}, {"anchor_date", `"2999-01-01"`}, {"trend", `"rolling_sum"`},
	} {
		entry := `"` + test.field + `":` + test.value
		reject(entry, strings.Replace(pair, "{}", "{"+entry+"}", 1), "widgets[0].config."+test.field)
	}
	reject("short year", strings.Replace(pair, "{}", `{"grain":"year","period_count":2}`, 1), "widgets[0].config.period_count")
	reject("untitled", pair+second, "widgets[0].title")
	reject("duplicate title", strings.Replace(pair, `"config"`, `"title":"Years","config"`, 1)+second, "widgets[2].title")
	reject("unused", control, "widgets[0]")
	for _, test := range []struct{ field, value string }{
		{"scope", `{"source":"fixed","entity_kind":"tag","scope_kind":"leaf","id":1}`},
		{"reads", `{"period":"other"}`}, {"show_add", "false"}, {"fill", "false"},
	} {
		reject(test.field, strings.Replace(pair, `"config"`, `"`+test.field+`":`+test.value+`,"config"`, 1), "widgets[0]."+test.field)
	}
	reject("controls", strings.Replace(pair, `"config"`, `"controls":"row","config"`, 1)+`,{"id":"row","kind":"controls","config":{}}`, "widgets[0].controls")
	for _, config := range []string{`"grain":"month"`, `"period_count":12`, `"anchor_date":"2020-01-01"`} {
		field, _, _ := strings.Cut(config, ":")
		reject("supplied "+field, control+","+strings.Replace(report, "{}", "{"+config+"}", 1), "widgets[1].config."+strings.Trim(field, `"`))
	}
	reject("empty", strings.Replace(pair, `{"period":"period"}`, "{}", 1), "widgets[1].reads")
	reject("extra", strings.Replace(pair, `{"period":"period"}`, `{"period":"period","other":"period"}`, 1), "widgets[1].reads")
	reject("missing", report, "widgets[0].reads.period")
	reject("wrong target", strings.Replace(pair, "period_control", "balances", 1), "widgets[1].reads.period")
	reject("balances", strings.Replace(pair, "flow_report", "balances", 1), "widgets[1].reads")
	reject("preview", `{"id":"list","kind":"transactions","reads":{"period":"period"},"config":{"form":"preview","limit":1}}`, "widgets[0].reads")
	reject("full", `{"id":"list","kind":"transactions","reads":{"period":"period"},"config":{"form":"full"}}`, "widgets[0].reads")
	reject("report area", strings.Replace(report, `"reads"`, `"area":"header","reads"`, 1), "widgets[0].area")
	requireRejections(t, client, "custom_review", cases)
}
