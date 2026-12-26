package runtime_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
)

// requireStoredPage saves a page and checks that it reads back identical with no notices.
func requireStoredPage(t *testing.T, client *apptest.Client, id, definition string) {
	t.Helper()
	putPage(t, client, id, definition)
	stored := getPage(t, client, id, nil)
	requireDefinition(t, id, stored.Definition, definition)
	if len(stored.Notices) != 0 {
		t.Fatalf("%s notices = %+v, want none", id, stored.Notices)
	}
}

func TestOverviewWithTheFullBrowserServesTheTransactionsRole(t *testing.T) {
	client := apptest.New(t)
	requireStoredPage(t, client, "overview", `{"id":"overview","title":"Overview","primary_widget":"list","widgets":[`+fundsWidget+`,`+unboundBrowser+`]}`)
	setPageRoles(t, client, 1, map[string]string{"transactions": "overview"}, http.StatusOK)
	requireEffectiveRoles(t, readPageRoles(t, client), map[string]string{"transactions": "overview"})
}

func TestCustomPagesHoldAFullBrowserBoundToAnyEntity(t *testing.T) {
	client := apptest.New(t)
	client.Scenario().Account("Bank:Checking")
	client.Scenario().Tag("Trips:Summer")
	requireStoredPage(t, client, "custom_account", `{"id":"custom_account","title":"Account","primary_widget":"list","widgets":[`+
		`{"id":"list","kind":"transactions","scope":{"source":"url","entity_kind":"account","scope_kind":"leaf"},"config":{"form":"full","filter":"account:\"Bank:Checking\""}}]}`)
	requireStoredPage(t, client, "custom_trips", `{"id":"custom_trips","title":"Trips","primary_widget":"list","widgets":[`+
		`{"id":"list","kind":"transactions","scope":{"source":"fixed","entity_kind":"tag","scope_kind":"group","path":"Trips"},"config":{"form":"full"}}]}`)

	rejected := setPageRoles(t, client, 1, map[string]string{"transactions": "custom_trips"}, http.StatusBadRequest)
	if want := `value.transactions: page \"custom_trips\" needs an unscoped transactions editor`; !strings.Contains(string(rejected.Body), want) {
		t.Fatalf("map a bound browser = %s, want %s", rejected.Body, want)
	}
}
