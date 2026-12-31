package runtime_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

// pageVariables holds one variable of each shape page SQL reads as a parameter.
const pageVariables = `[
	{"id":"as_of","kind":"value","label":"As of","type":"date","value":"2024-02-29"},
	{"id":"big","kind":"value","label":"Big","type":"integer","value":9007199254740993},
	{"id":"rate","kind":"value","label":"Rate","type":"decimal","value":"0.03"},
	{"id":"note","kind":"value","label":"Note","type":"text","value":"it's <b>"},
	{"id":"paths","kind":"list","label":"Paths","type":"text","values":["Home:Rent","Home:Power"]},
	{"id":"picks","kind":"list","label":"Picks","type":"integer","values":[2,9007199254740993]},
	{"id":"no_paths","kind":"list","label":"No paths","type":"text","values":[]},
	{"id":"no_picks","kind":"list","label":"No picks","type":"integer","values":[]}]`

func previewVariables(t *testing.T, client *apptest.Client, variables string, query string, inputs ...string) *httpclient.PreviewSQLWidgetResponse {
	t.Helper()
	body := httpclient.SQLWidgetPreview{Query: query, Display: "table", Variables: new(json.RawMessage(variables))}
	if len(inputs) > 0 {
		body.Inputs = &inputs
	}
	response, err := client.REST().PreviewSQLWidgetWithResponse(t.Context(), body)
	requireNoTransportError(t, "preview "+query, err)
	return response
}

func reportPage(variables string, query string) string {
	return fmt.Sprintf(`{"id":"custom_report","title":"Report","variables":%s,"widgets":[{"id":"sums","kind":"sql","config":{"query":%s,"display":"table"}}]}`, variables, jsonText(query))
}

func jsonText(value string) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}

func readReport(t *testing.T, client *apptest.Client, inputs ...string) *httpclient.GetSQLWidgetDataResponse {
	t.Helper()
	params := &httpclient.GetSQLWidgetDataParams{}
	if len(inputs) > 0 {
		params.Input = &inputs
	}
	response, err := client.REST().GetSQLWidgetDataWithResponse(t.Context(), "custom_report", "sums", params)
	requireNoTransportError(t, "read report", err)
	return response
}

func TestPageSQLReadsTodayFromTheServerClock(t *testing.T) {
	zone := time.FixedZone("server", 2*60*60)
	clock := apptest.NewFakeClock(time.Date(2024, 3, 13, 0, 30, 0, 0, zone))
	client := apptest.New(t, apptest.WithClock(clock))
	const query = "WITH opened AS (SELECT $today AS d) SELECT d, $today, CAST(date_trunc('year', $today) AS DATE), $today = current_date, (SELECT count(*) FROM range(3) WHERE d = $today) FROM opened"
	putPage(t, client, "custom_report", strings.Replace(reportPage("[]", query), `"variables":[],`, "", 1))
	for _, want := range []struct{ rows, today, ends string }{
		{"2024-03-13 2024-03-13 2024-01-01 false 3", "2024-03-13", "2024-03-13T22:00:00Z"},
		{"2024-03-14 2024-03-14 2024-01-01 false 3", "2024-03-14", "2024-03-14T22:00:00Z"},
	} {
		preview := previewSQL(t, client, query)
		requireClientResponse(t, "preview", nil, preview.StatusCode(), http.StatusOK, preview.Body)
		stored := readReport(t, client)
		requireClientResponse(t, "stored", nil, stored.StatusCode(), http.StatusOK, stored.Body)
		for label, result := range map[string]*httpclient.SQLWidgetResult{"preview": preview.JSON200, "stored": stored.JSON200} {
			if got := sqlRows(result.Rows); got != want.rows || result.Today.String() != want.today || result.TodayEndsAt.Format(time.RFC3339) != want.ends {
				t.Errorf("%s = %q on %s until %s, want %+v", label, got, result.Today, result.TodayEndsAt, want)
			}
		}
		clock.Set(time.Date(2024, 3, 14, 0, 0, 0, 0, zone))
	}
}

func TestPageSQLReadsValuesAndLists(t *testing.T) {
	client := newSharedClient(t)
	for _, tc := range []struct{ query, want string }{
		{"SELECT $as_of, $as_of + 1, year($as_of), CAST($as_of - to_months(1) AS DATE)", "2024-02-29 2024-03-01 2024 2024-01-29"},
		{"SELECT $big, $big + 1, $big - 9007199254740992", "9007199254740993 9007199254740994 1"},
		{"SELECT CAST($rate AS DECIMAL(18,8)) * 100, $rate::DECIMAL(18,8) + 0.00000001, round(12.5 * CAST($rate AS DECIMAL(18,8)), 2)", "3.00000000 0.03000001 0.38000000"},
		{"SELECT $note, upper($note), $note || '!'", "it's <b> IT'S <B> it's <b>!"},
		{"SELECT list_contains($paths, 'Home:Rent'), list_contains($paths, 'Home'), list_contains($picks, 2), list_contains($picks, $big), NOT list_contains($picks, 3)", "true false true true true"},
		{"SELECT count(*), max(length(p)) FROM unnest($paths) AS t(p)", "2 10"},
		{"SELECT i, i + 1 FROM unnest($picks) AS t(i) ORDER BY i", "2 3 / 9007199254740993 9007199254740994"},
		{"SELECT r.i FROM range(4) AS r(i) JOIN unnest($picks) AS t(pick) ON r.i = t.pick", "2"},
		{"SELECT i FROM range(4) AS r(i) WHERE i IN (SELECT pick FROM unnest($picks) AS t(pick))", "2"},
		{"SELECT list_contains($no_paths, 'Home'), NOT list_contains($no_paths, 'Home'), list_contains($no_picks, 1), NOT list_contains($no_picks, 1)", "false true false true"},
		{"SELECT count(*), max(lower(CAST(p AS VARCHAR))) FROM unnest($no_paths) AS t(p)", "0 NULL"},
		{"SELECT count(*), sum(i) FROM unnest($no_picks) AS t(i)", "0 NULL"},
		{"SELECT r.i, t.pick FROM range(1) AS r(i) LEFT JOIN unnest($no_picks) AS t(pick) ON r.i = t.pick", "0 NULL"},
		{"SELECT i FROM range(4) AS r(i) ORDER BY i LIMIT $big - 9007199254740991 OFFSET 1", "1 / 2"},
		{"SELECT i FROM range(3) AS r(i) WHERE CASE WHEN $as_of < $today THEN i = 1 END AND $note <> '' AND list_contains($paths, 'Home:Power')", "1"},
	} {
		response := previewVariables(t, client, pageVariables, tc.query)
		requireClientResponse(t, tc.query, nil, response.StatusCode(), http.StatusOK, response.Body)
		if got := sqlRows(response.JSON200.Rows); got != tc.want {
			t.Errorf("%s = %q, want %q", tc.query, got, tc.want)
		}
	}
}

func TestPageSQLRefusesOtherUsesOfNames(t *testing.T) {
	client := newSharedClient(t)
	put := func(query string) *httpclient.PutPageResponse {
		response, err := client.REST().PutPageWithBodyWithResponse(t.Context(), "custom_report", "application/json", strings.NewReader(reportPage(pageVariables, query)))
		requireNoTransportError(t, "put "+query, err)
		return response
	}
	for _, tc := range []struct{ query, want string }{
		{"SELECT $missing", "$missing is not a variable of the page"},
		{"SELECT $Today", "$Today is not a variable of the page"},
		{"SELECT 1 FROM range(1) WHERE false AND $missing = 1", "$missing is not a variable of the page"},
		{"WITH unused AS (SELECT $missing) SELECT 1", "$missing is not a variable of the page"},
		{"SELECT ?", "positional parameter"},
		{"SELECT $1", "positional parameter"},
		{"SELECT $today, ?", "expected one SELECT statement"},
		{"SELECT * FROM as_of", "as_of is not a table; read it as $as_of"},
		{"SELECT * FROM Paths", "paths is not a table; read it as $paths"},
		{"SELECT * FROM today", "today is not a table; read it as $today"},
		{"SELECT $rate", "write it as CAST($rate AS DECIMAL(18,8))"},
		{"SELECT 100 * $rate", "write it as CAST($rate AS DECIMAL(18,8))"},
		{"SELECT CAST($rate AS DECIMAL(10,2))", "write it as CAST($rate AS DECIMAL(18,8))"},
		{"SELECT CAST($rate AS DOUBLE)", "write it as CAST($rate AS DECIMAL(18,8))"},
		{"SELECT CAST($rate * 100 AS DECIMAL(18,8))", "write it as CAST($rate AS DECIMAL(18,8))"},
		{"SELECT count(*) FROM unnest($note)", "$note is one value; unnest and list_contains read a list"},
		{"SELECT 1 WHERE LIST_CONTAINS($big, 2)", "$big is one value; unnest and list_contains read a list"},
		{"SELECT $as_of.day", "a $ name has no fields or elements"},
		{"SELECT $picks[1]", "a $ name has no fields or elements"},
		{"WITH as_of AS (SELECT 1 AS n) SELECT n FROM as_of", "CTE as_of has the name of a page variable; rename the CTE"},
		{"WITH unused AS (WITH Paths AS (SELECT 1) SELECT 1) SELECT 1", "CTE paths has the name of a page variable; rename the CTE"},
	} {
		message := func(field string) string { return `"message":` + strings.TrimSuffix(jsonText(field), `"`) }
		preview := previewVariables(t, client, pageVariables, tc.query)
		requireRequestError(t, "preview "+tc.query, preview.StatusCode(), preview.Body, http.StatusBadRequest, "invalid_request", message("query: "))
		requireRequestError(t, "preview "+tc.query, preview.StatusCode(), preview.Body, http.StatusBadRequest, "invalid_request", tc.want)
		saved := put(tc.query)
		requireRequestError(t, "save "+tc.query, saved.StatusCode(), saved.Body, http.StatusBadRequest, "invalid_request", message("widgets[0].config.query: "))
		requireRequestError(t, "save "+tc.query, saved.StatusCode(), saved.Body, http.StatusBadRequest, "invalid_request", tc.want)
	}
	requireSQLRows(t, client, "WITH as_of AS (SELECT 1 AS n), today AS (SELECT 2 AS n) SELECT a.n, t.n FROM as_of a, today t", "1 2")
	requireSQLRefusal(t, client, "SELECT $as_of", "$as_of is not a variable of the page")
}

func TestPageVariablesRoundTripAndTakeInputs(t *testing.T) {
	client := newSharedClient(t)
	const query = "SELECT $as_of, $big, CAST($rate AS DECIMAL(18,8)), $note, list_contains($paths, 'Home:Rent')"
	saved := reportPage(pageVariables, query)
	putPage(t, client, "custom_report", saved)
	requireDefinition(t, "variables", getPage(t, client, "custom_report", nil).Definition, saved)

	for _, tc := range []struct {
		inputs []string
		want   string
	}{
		{nil, "2024-02-29 9007199254740993 0.03000000 it's <b> true"},
		{[]string{"as_of=2025-01-31", "big=-7", "rate=1.5", "note=a=b, c"}, "2025-01-31 -7 1.50000000 a=b, c true"},
		{[]string{"note="}, "2024-02-29 9007199254740993 0.03000000  true"},
		{nil, "2024-02-29 9007199254740993 0.03000000 it's <b> true"},
	} {
		stored := readReport(t, client, tc.inputs...)
		requireClientResponse(t, "stored", nil, stored.StatusCode(), http.StatusOK, stored.Body)
		preview := previewVariables(t, client, pageVariables, query, tc.inputs...)
		requireClientResponse(t, "preview", nil, preview.StatusCode(), http.StatusOK, preview.Body)
		if got, unsaved := sqlRows(stored.JSON200.Rows), sqlRows(preview.JSON200.Rows); got != tc.want || unsaved != tc.want {
			t.Errorf("inputs %q = %q stored and %q previewed, want %q", tc.inputs, got, unsaved, tc.want)
		}
	}
	for _, tc := range []struct {
		inputs []string
		want   string
	}{
		{[]string{"as_of"}, "input: must be written id=value"},
		{[]string{"missing=1"}, `input: \"missing\" is not a variable of the page`},
		{[]string{"today=2024-01-01"}, `input: \"today\" is not a variable of the page`},
		{[]string{"paths=Home"}, `input: \"paths\" is not a value variable`},
		{[]string{"big=1", "big=2"}, `input: \"big\" is given more than once`},
		{[]string{"as_of=2024-02-30"}, `input: \"as_of\" must be a YYYY-MM-DD date`},
		{[]string{"big=1.5"}, `input: \"big\" must be an integer within 64 bits`},
		{[]string{"rate=1.123456789"}, `input: \"rate\" must be a decimal string within DECIMAL(18,8)`},
	} {
		stored := readReport(t, client, tc.inputs...)
		requireRequestError(t, "stored input", stored.StatusCode(), stored.Body, http.StatusBadRequest, "invalid_request", tc.want)
		preview := previewVariables(t, client, pageVariables, query, tc.inputs...)
		requireRequestError(t, "preview input", preview.StatusCode(), preview.Body, http.StatusBadRequest, "invalid_request", tc.want)
	}
	// Only an address can carry bytes that are not UTF-8.
	stored := readReport(t, client, "note=caf\xe9")
	requireRequestError(t, "malformed UTF-8 input", stored.StatusCode(), stored.Body, http.StatusBadRequest, "invalid_request", `input: \"note\" must be a string of valid UTF-8`)
}

func TestPageVariablesAreRejectedByField(t *testing.T) {
	client := newSharedClient(t)
	value := func(fields string) string { return `[{"id":"a","kind":"value","label":"A",` + fields + `}]` }
	list := func(fields string) string { return `[{"id":"a","kind":"list","label":"A",` + fields + `}]` }
	named := func(id string) string {
		return `[{"id":"` + id + `","kind":"value","label":"A","type":"text","value":"x"}]`
	}
	for _, tc := range []struct{ variables, want string }{
		{`[]`, "variables: "},
		{`{}`, "variables: "},
		{`null`, "variables: "},
		{`[null]`, "variables[0]: "},
		{`[{"id":"a","kind":"formula","label":"A"}]`, "variables[0].kind: must be filter, list, query or value"},
		{named("2nd"), "variables[0].id: must match"},
		{named("Total"), "variables[0].id: must match"},
		{named("today"), `variables[0].id: \"today\" is reserved in page SQL`},
		{named("records"), `variables[0].id: \"records\" is reserved in page SQL`},
		{named("cpi"), `variables[0].id: \"cpi\" is reserved in page SQL`},
		{named("journal_record"), `variables[0].id: \"journal_record\" is reserved in page SQL`},
		{strings.TrimSuffix(named("a"), "]") + "," + strings.TrimPrefix(named("a"), "["), "variables[1].id: must be unique within the page"},
		{`[{"id":"a","kind":"value","label":" ","type":"text","value":"x"}]`, "variables[0].label: must be nonblank plain text"},
		{`[{"id":"a","kind":"value","type":"text","value":"x"}]`, "variables[0].label: is required"},
		{value(`"type":"money","value":"1"`), "variables[0].type: must be date, integer, decimal or text"},
		{value(`"type":"text"`), "variables[0].value: is required"},
		{value(`"type":"text","value":"x","values":[]`), "variables[0].values: is not a supported property"},
		{value(`"type":"text","value":null`), "variables[0].value: must not be null"},
		{value(`"type":"text","value":5`), "variables[0].value: must be a string"},
		{value(`"type":"date","value":"2024-02-30"`), "variables[0].value: must be a YYYY-MM-DD date"},
		{value(`"type":"integer","value":"5"`), "variables[0].value: must be an integer within 64 bits"},
		{value(`"type":"integer","value":5.5`), "variables[0].value: must be an integer within 64 bits"},
		{value(`"type":"decimal","value":0.03`), "variables[0].value: must be a decimal string within DECIMAL(18,8)"},
		{value(`"type":"decimal","value":"0.123456789"`), "variables[0].value: must be a decimal string within DECIMAL(18,8)"},
		{value(`"type":"decimal","value":"10000000000"`), "variables[0].value: must be a decimal string within DECIMAL(18,8)"},
		{list(`"type":"date","values":[]`), "variables[0].type: must be text or integer"},
		{list(`"type":"text"`), "variables[0].values: is required"},
		{list(`"type":"text","values":["x",5]`), "variables[0].values[1]: must be a string"},
		{list(`"type":"integer","values":["x"]`), "variables[0].values[0]: must be an integer within 64 bits"},
	} {
		want := `"message":"` + tc.want
		saved, err := client.REST().PutPageWithBodyWithResponse(t.Context(), "custom_report", "application/json", strings.NewReader(reportPage(tc.variables, "SELECT 1")))
		requireNoTransportError(t, "put "+tc.variables, err)
		requireRequestError(t, "save "+tc.variables, saved.StatusCode(), saved.Body, http.StatusBadRequest, "invalid_request", want)
		preview, err := client.REST().PreviewSQLWidgetWithBodyWithResponse(t.Context(), "application/json", strings.NewReader(`{"query":"SELECT 1","display":"table","variables":`+tc.variables+`}`))
		requireNoTransportError(t, "preview "+tc.variables, err)
		requireRequestError(t, "preview "+tc.variables, preview.StatusCode(), preview.Body, http.StatusBadRequest, "invalid_request", want)
	}
}
