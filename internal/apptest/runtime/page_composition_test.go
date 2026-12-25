package runtime_test

import (
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestIndependentWidgetsRoundTripOnCustomAndAccountsPages(t *testing.T) {
	client := apptest.New(t)
	checking := client.Scenario().AccountWithType("Bank:Checking", httpclient.WritableAccountTypeOwned).AccountId
	client.Scenario().AccountWithType("Bank:Savings", httpclient.WritableAccountTypeOwned)

	const readOnly = `{"read_only":true}`
	const bank = `"scope":{"source":"fixed","entity_kind":"account","scope_kind":"group","path":"Bank"},"config":` + readOnly
	summary := accountWidget("checking", "account_summary", checking, readOnly)
	registers := accountWidget("checking_register", "account_register", checking, readOnly) + `,` +
		`{"id":"bank_register","kind":"account_register",` + bank + `}`

	for _, page := range []struct{ id, definition string }{
		{"custom_bank", `{"id":"custom_bank","title":"Bank","widgets":[` +
			`{"id":"goals","kind":"sql","config":{"display":"table","query":"SELECT 500 AS savings_goal, 250 AS reserve"}},` +
			`{"id":"flow","kind":"flow_report","config":{}},` + summary + `,` + registers + `]}`},
		{"accounts", `{"id":"accounts","title":"Accounts","primary_widget":"list","widgets":[` +
			accountList + `,` + summary + `,{"id":"bank","kind":"account_summary",` + bank + `},` + registers + `]}`},
	} {
		putPage(t, client, page.id, page.definition)
		stored := getPage(t, client, page.id, nil)
		requireDefinition(t, page.id, stored.Definition, page.definition)
		if len(stored.Notices) != 0 {
			t.Fatalf("%s notices = %+v, want none", page.id, stored.Notices)
		}
	}
}
