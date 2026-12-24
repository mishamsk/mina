package runtime_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

// accountWidget is an account kind fixed to one account by ID, with its configuration.
func accountWidget(id, kind string, account int64, config string) string {
	return fmt.Sprintf(`{"id":%q,"kind":%q,"scope":{"source":"fixed","entity_kind":"account","scope_kind":"leaf","id":%d},"config":%s}`, id, kind, account, config)
}

// accountTemplate is an Account page whose own summary and primary register sit among the given widgets.
func accountTemplate(widgets ...string) string {
	return `{"id":"account","title":"Account","scope":{"source":"url","entity_kind":"account","scope_kind":"leaf"},"primary_widget":"register","widgets":[` + strings.Join(widgets, ",") + `]}`
}

const (
	ownSummary  = `{"id":"summary","kind":"account_summary","scope":{"source":"shell"},"config":{}}`
	ownRegister = `{"id":"register","kind":"account_register","show_header":false,"fill":true,"scope":{"source":"shell"},"config":{}}`
	accountList = `{"id":"controls","kind":"controls","area":"header","show_header":false,"config":{}},` +
		`{"id":"list","kind":"account_list","show_header":false,"show_add":false,"fill":true,"controls":"controls","config":{}}`
)

func TestReadOnlyAccountWidgetsSitBesideEachPagesOwn(t *testing.T) {
	client := apptest.New(t)
	checking := client.Scenario().AccountWithType("Bank:Checking", httpclient.WritableAccountTypeOwned).AccountId
	savings := client.Scenario().AccountWithType("Bank:Savings", httpclient.WritableAccountTypeOwned).AccountId

	for _, page := range []struct {
		id, definition string
	}{
		{"custom_bank", `{"id":"custom_bank","title":"Bank","widgets":[` +
			accountWidget("checking", "account_summary", checking, `{"read_only":true}`) + `,` +
			accountWidget("checking_register", "account_register", checking, `{"read_only":true}`) + `,` +
			`{"id":"bank_register","kind":"account_register","scope":{"source":"fixed","entity_kind":"account","scope_kind":"group","path":"Bank"},"config":{"read_only":true}}]}`},
		{"accounts", `{"id":"accounts","title":"Accounts","primary_widget":"list","widgets":[` +
			`{"id":"flow","kind":"flow_report","config":{}},` + accountList + `,` +
			accountWidget("checking", "account_summary", checking, `{"read_only":true}`) + `,` +
			accountWidget("checking_register", "account_register", checking, `{"read_only":true}`) + `]}`},
		{"account", accountTemplate(
			`{"id":"totals","kind":"sql","config":{"display":"table","query":"SELECT 1 AS one"}}`, ownSummary,
			`{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":5}}`, ownRegister,
			accountWidget("savings", "account_register", savings, `{"read_only":true}`))},
	} {
		putPage(t, client, page.id, page.definition)
		stored := getPage(t, client, page.id, nil)
		requireDefinition(t, page.id, stored.Definition, page.definition)
		if len(stored.Notices) != 0 {
			t.Fatalf("%s notices = %+v, want none", page.id, stored.Notices)
		}
	}
}

func TestPagePutRejectsAccountWidgetsOutsideTheirRules(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()
	checking := client.Scenario().AccountWithType("Bank:Checking", httpclient.WritableAccountTypeOwned).AccountId
	savings := client.Scenario().AccountWithType("Bank:Savings", httpclient.WritableAccountTypeOwned).AccountId
	valid := `{"id":"custom_bank","title":"Bank","widgets":[` + accountWidget("checking", "account_summary", checking, `{"read_only":true}`) + `]}`
	putPage(t, client, "custom_bank", valid)
	custom := func(widget string) string {
		return `{"id":"custom_bank","title":"Bank","widgets":[` + widget + `]}`
	}
	accounts := func(primary string, widget string) string {
		return `{"id":"accounts","title":"Accounts","primary_widget":"` + primary + `","widgets":[` + accountList + `,` + widget + `]}`
	}

	for _, testCase := range []struct {
		name, id, body, fragment string
	}{
		{name: "read_only omitted on a custom page", id: "custom_bank", body: custom(accountWidget("checking", "account_summary", checking, `{}`)), fragment: "widgets[0].config.read_only: must be true"},
		{name: "read_only false beside a template's own", id: "account", body: accountTemplate(ownSummary, ownRegister, accountWidget("savings", "account_register", savings, `{"read_only":false}`)), fragment: "widgets[2].config.read_only: must be true"},
		{name: "account widget without a binding", id: "custom_bank", body: custom(`{"id":"checking","kind":"account_register","config":{"read_only":true}}`), fragment: "widgets[0].scope: is required"},
		{name: "template register fixes its account", id: "account", body: accountTemplate(ownSummary, accountWidget("register", "account_register", checking, `{"read_only":true}`)), fragment: `widgets: must hold exactly one account_summary and one account_register bound to the shell on page "account"`},
		{name: "editor off its home page", id: "account", body: accountTemplate(ownSummary, ownRegister, `{"id":"list","kind":"account_list","config":{}}`), fragment: "widgets[2]: is not allowed"},
		{name: "editor that is not primary", id: "accounts", body: accounts("flow", `{"id":"flow","kind":"flow_report","config":{}}`), fragment: `primary_widget: must be "list" on page "accounts"`},
		{name: "URL binding on Accounts", id: "accounts", body: accounts("list", `{"id":"checking","kind":"account_summary","scope":{"source":"url","entity_kind":"account","scope_kind":"leaf"},"config":{"read_only":true}}`), fragment: "widgets[2].scope.source: must be shell or fixed"},
		{name: "read-only widget beside a list not yet enabled", id: "tags", body: `{"id":"tags","title":"Tags","primary_widget":"list","widgets":[{"id":"list","kind":"tag_list","config":{}},{"id":"funds","kind":"balances","config":{}}]}`, fragment: `widgets[1]: is not allowed; page "tags" holds exactly one tag_list widget`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			before := getPage(t, client, testCase.id, nil)
			rejected, err := client.REST().PutPageWithBodyWithResponse(ctx, testCase.id, "application/json", strings.NewReader(testCase.body))
			requireClientResponse(t, "reject "+testCase.name, err, rejected.StatusCode(), http.StatusBadRequest, rejected.Body)
			if rejected.JSON400 == nil || rejected.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest || !strings.Contains(rejected.JSON400.Error.Message, testCase.fragment) {
				t.Fatalf("rejection = %s, want invalid_request naming %q", rejected.Body, testCase.fragment)
			}
			after := getPage(t, client, testCase.id, nil)
			if after.Source != before.Source {
				t.Fatalf("source after rejection = %s, want %s", after.Source, before.Source)
			}
			requireDefinition(t, testCase.id+" after rejection", after.Definition, string(before.Definition))
		})
	}
}
