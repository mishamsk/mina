package runtime_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func figuresPage(variables string, widgets ...string) string {
	return fmt.Sprintf(`{"id":"custom_figures","title":"Figures","variables":[%s],"widgets":[%s]}`, variables, strings.Join(widgets, ","))
}

func liveWidget(text string) string {
	return fmt.Sprintf(`{"id":"note","kind":"markdown","config":{"text":%s,"live":true}}`, jsonText(text))
}

// readFigures renders each figure as text=value, text? when it is missing or text!variable when it failed, and each
// failure as label: message.
func readFigures(t *testing.T, client *apptest.Client, widget string, inputs ...string) string {
	t.Helper()
	params := &httpclient.GetWidgetFiguresParams{}
	if len(inputs) > 0 {
		params.Input = &inputs
	}
	response, err := client.REST().GetWidgetFiguresWithResponse(t.Context(), "custom_figures", widget, params)
	requireClientResponse(t, "read figures of "+widget, err, response.StatusCode(), http.StatusOK, response.Body)
	var lines []string
	for _, figure := range response.JSON200.Figures {
		switch figure.State {
		case httpclient.FigureHasValue:
			lines = append(lines, figure.Text+"="+*figure.Value)
		case httpclient.FigureMissing:
			lines = append(lines, figure.Text+"?")
		case httpclient.FigureFailed:
			lines = append(lines, figure.Text+"!"+*figure.Variable)
		}
	}
	for _, failure := range response.JSON200.Failures {
		lines = append(lines, failure.Label+": "+failure.Message)
	}
	return strings.Join(lines, "\n")
}

func requireFigures(t *testing.T, got string, want ...string) {
	t.Helper()
	if got != strings.Join(want, "\n") {
		t.Errorf("figures =\n%s\nwant\n%s", got, strings.Join(want, "\n"))
	}
}

func TestWidgetFigures(t *testing.T) {
	l := newFilterLedger(t)
	labelled := func(variable, label string) string {
		return strings.Replace(variable, `"label":"Q"`, `"label":"`+label+`"`, 1)
	}
	variables := strings.Join([]string{
		`{"id":"as_of","kind":"value","label":"As of","type":"date","value":"2026-06-30"}`,
		`{"id":"goal","kind":"value","label":"Goal","type":"decimal","value":"1200.5"}`,
		`{"id":"who","kind":"value","label":"Who","type":"text","value":"**Avery** | Co"}`,
		labelled(queryVariable("meals_total", `"columns":{"spent":"decimal","dinners":"integer","last":"date"}`, "SELECT sum(net_spend) AS spent, count(DISTINCT transaction_id) AS dinners, CAST(NULL AS DATE) AS last FROM records WHERE transaction_id IN (SELECT transaction_id FROM meals)"), "Meals"),
		`{"id":"meals","kind":"filter","label":"Meals","expression":"category:\"Food:Restaurants\""}`,
		labelled(queryVariable("broken", `"columns":{"day":"date"}`, "SELECT CAST(account AS DATE) AS day FROM records LIMIT 1"), "Trip dates"),
		`{"id":"later","kind":"filter","label":"Later","expression":"initiated>$(broken.day)"}`,
		labelled(queryVariable("later_total", `"columns":{"spent":"decimal"}`, "SELECT sum(net_spend) AS spent FROM records WHERE transaction_id IN (SELECT transaction_id FROM later)"), "Later total"),
		labelled(queryVariable("wide", `"columns":{"n":"integer"}`, "SELECT record_id AS n FROM records"), "Widest"),
	}, ",")
	putPage(t, l.client, "custom_figures", figuresPage(variables,
		`{"id":"big","kind":"stat","width":"narrow","group":"card","config":{"label":"Meals to {{as_of}}","value":"{{ meals_total.spent | usd_compact }}","captions":["{{meals_total.dinners}} dinners","last on {{meals_total.last | month}}, {{as_of}}"],"align":"center"}}`,
		`{"id":"card","kind":"group","config":{}}`,
		liveWidget("{{who}} spent {{later_total.spent}} of {{goal}} by {{broken.day}}, {{wide.n}} on {{today}}"),
		`{"id":"plain","kind":"markdown","config":{"text":"{{anything}}"}}`,
		`{"id":"table","kind":"sql","config":{"query":"SELECT 1 AS n","display":"table"}}`,
	))

	requireFigures(t, readFigures(t, l.client, "big"),
		"as_of=2026-06-30", " meals_total.spent | usd_compact =54.00000000", "meals_total.dinners=1", "meals_total.last | month?")
	requireFigures(t, readFigures(t, l.client, "note", "goal=7", "who=Blake"),
		"who=Blake", "later_total.spent!broken", "goal=7.00000000", "broken.day!broken", "wide.n!wide", "today=2026-08-15",
		"Trip dates: variables[5].sql: could not execute SELECT; check identifiers, arithmetic and casts",
		"Widest: variables[8].sql: returned 10 rows; a query with columns returns at most one")

	for _, widget := range []string{"plain", "table", "card", "gone"} {
		response, err := l.client.REST().GetWidgetFiguresWithResponse(t.Context(), "custom_figures", widget, nil)
		requireNoTransportError(t, "figures of "+widget, err)
		requireRequestError(t, "figures of "+widget, response.StatusCode(), response.Body, http.StatusNotFound, "not_found", "big number or live text widget not found")
	}
	response, err := l.client.REST().GetWidgetFiguresWithResponse(t.Context(), "custom_figures", "note", &httpclient.GetWidgetFiguresParams{Input: &[]string{"goal=soon"}})
	requireNoTransportError(t, "bad input", err)
	requireRequestError(t, "bad input", response.StatusCode(), response.Body, http.StatusBadRequest, "invalid_request", `input: \"goal\" must be a decimal string`)
}

// A filter whose exact name is gone fails by itself, and every widget that needs it carries its notice.
func TestWidgetFiguresNameTheFilterThatFailed(t *testing.T) {
	l := newFilterLedger(t)
	putPage(t, l.client, "custom_figures", figuresPage(
		`{"id":"hers","kind":"filter","label":"Avery","expression":"member:Avery"},`+queryVariable("total", `"columns":{"n":"integer"}`, "SELECT count(*) AS n FROM hers"),
		liveWidget("{{total.n}}"), `{"id":"day","kind":"stat","config":{"label":"Day","value":"{{today}}"}}`))
	renamed, err := l.client.REST().UpdateMemberWithResponse(t.Context(), *l.transactions["shop"].Records[1].MemberId, httpclient.UpdateMemberRequest{Name: "Robin"})
	requireClientResponse(t, "rename", err, renamed.StatusCode(), http.StatusOK, renamed.Body)
	requireFigures(t, readFigures(t, l.client, "note"), "total.n!hers", "Avery: variables[0].expression: transaction filters reference missing or inactive resource")
	requireFigures(t, readFigures(t, l.client, "day"), "today=2026-08-15")
	notices := getPage(t, l.client, "custom_figures", nil).Notices
	if len(notices) != 1 || notices[0].WidgetId != "note" || notices[0].Field != "variables[0].expression" {
		t.Errorf("notices = %+v, want one on note for variables[0].expression", notices)
	}
}

func TestLiveTextIsRejectedByField(t *testing.T) {
	client := newSharedClient(t)
	const variables = `{"id":"n","kind":"value","label":"N","type":"integer","value":1},{"id":"word","kind":"value","label":"Word","type":"text","value":"x"},
		{"id":"day","kind":"value","label":"Day","type":"date","value":"2026-01-01"},{"id":"texts","kind":"list","label":"Texts","type":"text","values":[]},
		{"id":"spend","kind":"filter","label":"Spend","expression":"class:spend"},
		{"id":"sums","kind":"query","label":"Sums","columns":{"total":"decimal"},"sql":"SELECT CAST(1 AS DECIMAL(18,8)) AS total"}`
	const numbers = "takes the format usd, usd_compact, usd_compact_signed, pct, pct_signed or number, not "
	var rejections []rejection
	for _, tc := range []struct{ text, want string }{
		{"{{missing}}", "names {{missing}}, which is not a variable of the page"},
		{"{{texts}}", "names {{texts}}, a list or a filter, where one value goes"},
		{"{{spend}}", "names {{spend}}, a list or a filter, where one value goes"},
		{"{{sums}}", "names {{sums}}, which holds figures, so write one as {{sums.total}}"},
		{"{{sums.net}}", "names {{sums.net}}, and sums has no figure net"},
		{"{{n | money}}", "figure {{n}}: integer " + numbers + `"money"`},
		{"{{sums.total | month}}", "figure {{sums.total}}: decimal " + numbers + `"month"`},
		{"{{day | usd}}", `figure {{day}}: date takes the format date, month or month_name, not "usd"`},
		{"{{word | number}}", "figure {{word}}: text takes no format"},
		{"{{n}} and {{n", "every {{ starts a figure, written {{name}} or {{name | format}}"},
		{"{{ }}", "every {{ starts a figure"},
		{"{{n|}}", "every {{ starts a figure"},
	} {
		rejections = append(rejections, rejection{name: tc.text, body: figuresPage(variables, liveWidget(tc.text)), fragment: "widgets[0].config.text: " + tc.want})
	}
	for _, tc := range []struct{ config, want string }{
		{`{"value":"{{n}}"}`, "widgets[0].config.label: is required"},
		{`{"label":"N"}`, "widgets[0].config.value: give either value or measure"},
		{`{"label":"{{gone}}","value":"{{n}}"}`, "widgets[0].config.label: names {{gone}}"},
		{`{"label":"N","value":" "}`, "widgets[0].config.value: must be nonblank plain text"},
		{`{"label":"N","value":"{{n}}","captions":["fine","{{gone}}"]}`, "widgets[0].config.captions[1]: names {{gone}}"},
		{`{"label":"N","value":"{{n}}","captions":["1","2","3","4"]}`, "widgets[0].config.captions: must hold one to 3 lines"},
		{`{"label":"N","value":"{{n}}","align":"right"}`, "widgets[0].config.align: must be left or center"},
	} {
		rejections = append(rejections, rejection{name: tc.config, body: figuresPage(variables, `{"id":"big","kind":"stat","config":`+tc.config+`}`), fragment: tc.want})
	}
	requireRejections(t, client, "custom_figures", rejections)
}
