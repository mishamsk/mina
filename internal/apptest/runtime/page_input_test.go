package runtime_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
)

func TestInputControls(t *testing.T) {
	client := apptest.New(t)
	variables := strings.Join([]string{
		`{"id":"as_of","kind":"value","label":"As of","type":"date","value":"2026-06-30"}`,
		`{"id":"rate","kind":"value","label":"Rate","type":"decimal","value":"2.40"}`,
		`{"id":"year","kind":"value","label":"Year","type":"integer","value":2026}`,
		`{"id":"trip","kind":"value","label":"Trip","type":"text","value":"Trips:Lisbon"}`,
		`{"id":"trips","kind":"list","label":"Trips","type":"text","values":["Trips:Lisbon"]}`,
	}, ",")
	input := func(config string) string {
		return fmt.Sprintf(`{"id":"control","kind":"input","config":{%s}}`, config)
	}
	for _, config := range []string{
		`"variable":"as_of"`,
		`"variable":"rate","choices":["1","2.4"]`,
		`"variable":"year","choices":[2025,2026]`,
		`"variable":"trip","choices":["Trips:Kyoto","Trips:Lisbon"]`,
	} {
		putPage(t, client, "custom_figures", figuresPage(variables, input(config)))
	}

	var rejections []rejection
	for _, tc := range []struct{ config, want string }{
		{`"variable":"trips"`, `variable: "trips" is not a value variable`},
		{`"variable":"today"`, `variable: "today" is not a variable of the page`},
		{`"variable":"trip"`, "choices: is required for a text variable"},
		{`"variable":"year","choices":["2026"]`, "choices[0]: must be an integer within 64 bits"},
		{`"variable":"as_of","choices":["2026-05-31"]`, "choices: must hold the variable's own value"},
		{`"variable":"rate","choices":["2.4","2.400"]`, "choices[1]: must be unique"},
	} {
		rejections = append(rejections, rejection{name: tc.config, body: figuresPage(variables, input(tc.config)), fragment: "widgets[0].config." + tc.want})
	}
	requireRejections(t, client, "custom_figures", rejections)
}
