package runtime_test

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestFixedPageScopesRoundTripBesideInheritedAndHouseholdWidgets(t *testing.T) {
	client := apptest.New(t)
	dining := client.Scenario().CategoryWithIntent("Food:Dining", httpclient.CategoryEconomicIntentExpense).CategoryId
	client.Scenario().Tag("Trips:Summer")
	avery := client.Scenario().Member("Avery").MemberId
	client.Scenario().Account("Bank:Checking")
	definition := fmt.Sprintf(`{"id":"custom_trips","title":"Trips",`+
		`"scope":{"source":"fixed","entity_kind":"tag","scope_kind":"group","path":"Trips"},"widgets":[`+
		`{"id":"trips","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":5}},`+
		`{"id":"dining","kind":"transactions","width":"narrow","scope":{"source":"fixed","entity_kind":"category","scope_kind":"leaf","id":%d},"config":{"form":"preview","limit":3,"filter":"tag:\"Trips:*\""}},`+
		`{"id":"avery","kind":"transactions","width":"wide","scope":{"source":"fixed","entity_kind":"member","scope_kind":"leaf","id":%d},"config":{"form":"preview","limit":3}},`+
		`{"id":"bank","kind":"transactions","scope":{"source":"fixed","entity_kind":"account","scope_kind":"group","path":"Bank"},"config":{"form":"preview","limit":3}},`+
		`{"id":"flow","kind":"flow_report","config":{}},`+
		`{"id":"balances","kind":"balances","config":{}}]}`, dining, avery)
	putPage(t, client, "custom_trips", definition)
	stored := getPage(t, client, "custom_trips", nil)
	requireDefinition(t, "custom page with fixed scopes", stored.Definition, definition)
	if len(stored.Notices) != 0 {
		t.Fatalf("notices = %+v, want none", stored.Notices)
	}

	overview := fmt.Sprintf(`{"id":"overview","title":"Overview",`+
		`"scope":{"source":"fixed","entity_kind":"category","scope_kind":"leaf","id":%d},"widgets":[`+
		`{"id":"flow","kind":"flow_report","config":{}},`+
		`{"id":"dining","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`, dining)
	putPage(t, client, "overview", overview)
	requireDefinition(t, "overview with a fixed shell", getPage(t, client, "overview", nil).Definition, overview)
}

func TestURLPageScopesRoundTripWithoutStoredTargets(t *testing.T) {
	client := apptest.New(t)
	definition := `{"id":"custom_trip","title":"Trip",` +
		`"scope":{"source":"url","entity_kind":"tag","scope_kind":"group"},"widgets":[` +
		`{"id":"trip","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":5}},` +
		`{"id":"meals","kind":"transactions","width":"narrow","scope":{"source":"url","entity_kind":"category","scope_kind":"leaf"},"config":{"form":"preview","limit":3,"filter":"class:spend"}},` +
		`{"id":"companion","kind":"transactions","width":"wide","scope":{"source":"url","entity_kind":"member","scope_kind":"leaf"},"config":{"form":"preview","limit":3}},` +
		`{"id":"balances","kind":"balances","config":{}}]}`
	putPage(t, client, "custom_trip", definition)
	stored := getPage(t, client, "custom_trip", nil)
	requireDefinition(t, "custom page with URL scopes", stored.Definition, definition)
	if len(stored.Notices) != 0 {
		t.Fatalf("notices = %+v, want none: URL inputs name no stored entity", stored.Notices)
	}
}

func TestPageScopesRejectIncompatibleAndUnresolvedBindings(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()
	groceries := client.Scenario().Category("Food:Groceries").CategoryId
	client.Scenario().Tag("Trips:Summer")
	const valid = `{"id":"custom_scoped","title":"Scoped","widgets":[{"id":"w","kind":"balances","config":{}}]}`
	putPage(t, client, "custom_scoped", valid)
	fixedFood := `{"source":"fixed","entity_kind":"category","scope_kind":"group","path":"Food"}`
	page := func(scope string, widgets ...string) string {
		if scope != "" {
			scope = `"scope":` + scope + ","
		}
		return `{"id":"custom_scoped","title":"Scoped",` + scope + `"widgets":[` + strings.Join(widgets, ",") + `]}`
	}
	preview := func(scope string) string {
		return `{"id":"w","kind":"transactions","scope":` + scope + `,"config":{"form":"preview","limit":3}}`
	}
	for _, testCase := range []struct {
		name     string
		id       string
		body     string
		fragment string
	}{
		{name: "group URL inputs of two kinds", body: page(`{"source":"url","entity_kind":"tag","scope_kind":"group"}`, preview(`{"source":"url","entity_kind":"category","scope_kind":"group"}`)), fragment: "widgets[0].scope.entity_kind: must be tag; every group URL input on the page reads prefix"},
		{name: "URL flow report", body: page("", `{"id":"w","kind":"flow_report","scope":{"source":"url","entity_kind":"tag","scope_kind":"leaf"},"config":{}}`), fragment: "widgets[0].scope: flow_report cannot take a url tag scope"},
		{name: "member group", body: page(`{"source":"fixed","entity_kind":"member","scope_kind":"group","path":"Avery"}`, preview(`{"source":"shell"}`)), fragment: "scope.scope_kind: must be leaf for a member"},
		{name: "leaf by path", body: page(`{"source":"fixed","entity_kind":"category","scope_kind":"leaf","path":"Food:Groceries"}`, preview(`{"source":"shell"}`)), fragment: "scope.path: is not supported on a leaf scope; use id"},
		{name: "group by ID", body: page(`{"source":"fixed","entity_kind":"tag","scope_kind":"group","id":1}`, preview(`{"source":"shell"}`)), fragment: "scope.id: is not supported on a group scope; use path"},
		{name: "leaf without ID", body: page(`{"source":"fixed","entity_kind":"category","scope_kind":"leaf"}`, preview(`{"source":"shell"}`)), fragment: "scope.id: is required"},
		{name: "malformed path", body: page(`{"source":"fixed","entity_kind":"category","scope_kind":"group","path":"Food::Groceries"}`, preview(`{"source":"shell"}`)), fragment: "scope.path: must be a colon-separated path"},
		{name: "unknown scope property", body: page(`{"source":"fixed","entity_kind":"tag","scope_kind":"group","path":"Trips","label":"Trips"}`, preview(`{"source":"shell"}`)), fragment: "scope.label: is not a supported property"},
		{name: "inherit without a page scope", body: page("", preview(`{"source":"shell"}`)), fragment: `widgets[0].scope: inherits nothing; page "custom_scoped" declares no scope`},
		{name: "fixed flow report", body: page("", `{"id":"w","kind":"flow_report","scope":`+fixedFood+`,"config":{}}`), fragment: "widgets[0].scope: flow_report cannot take a fixed category scope; fix its selection with its include and exclude Category and Tag selectors"},
		{name: "flow report inheriting a fixed shell", body: page(fixedFood, `{"id":"w","kind":"flow_report","scope":{"source":"shell"},"config":{}}`), fragment: "widgets[0].scope: flow_report cannot take a fixed category scope; fix its selection with its include and exclude Category and Tag selectors"},
		{name: "fixed SQL", body: page(fixedFood, `{"id":"w","kind":"sql","scope":{"source":"shell"},"config":{"display":"table","query":"SELECT 1"}}`), fragment: "widgets[0].scope: sql cannot take a fixed category scope"},
		{name: "fixed balances", body: page("", `{"id":"w","kind":"balances","scope":`+fixedFood+`,"config":{}}`), fragment: "widgets[0].scope: balances cannot take a fixed category scope"},
		{name: "unresolved page scope ID", body: page(`{"source":"fixed","entity_kind":"category","scope_kind":"leaf","id":999}`, preview(`{"source":"shell"}`)), fragment: "scope.id: category #999 is not active"},
		{name: "unpopulated widget scope path", body: page("", preview(`{"source":"fixed","entity_kind":"tag","scope_kind":"group","path":"Errands"}`)), fragment: `widgets[0].scope.path: tag path "Errands" has no active tag at or under it`},
		{name: "fixed shell on a list page", id: "transactions", body: `{"id":"transactions","title":"Transactions","scope":` + fixedFood + `,"primary_widget":"list","widgets":[{"id":"list","kind":"transactions","config":{"form":"full"}}]}`, fragment: `scope: is not supported on page "transactions"`},
		{name: "binding on a list page", id: "transactions", body: `{"id":"transactions","title":"Transactions","primary_widget":"list","widgets":[{"id":"list","kind":"transactions","scope":` + fixedFood + `,"config":{"form":"full"}}]}`, fragment: `widgets[0].scope: is not supported on page "transactions"`},
		{name: "fixed shell on a detail page", id: "tag", body: `{"id":"tag","title":"Tag","scope":{"source":"fixed","entity_kind":"tag","scope_kind":"group","path":"Trips"},"widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{}},{"id":"recent","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":8}}]}`, fragment: "scope.source: must be url"},
		{name: "fixed preview on a detail page", id: "category", body: fmt.Sprintf(`{"id":"category","title":"Category","scope":{"source":"url","entity_kind":"category","scope_kind":"leaf"},"widgets":[{"id":"flow","kind":"flow_report","scope":{"source":"shell"},"config":{"breakdown":"accounts"}},{"id":"recent","kind":"transactions","scope":{"source":"fixed","entity_kind":"category","scope_kind":"leaf","id":%d},"config":{"form":"preview","limit":8}}]}`, groceries), fragment: "widgets[1].scope.source: must be shell"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			id := testCase.id
			if id == "" {
				id = "custom_scoped"
			}
			rejected, err := client.REST().PutPageWithBodyWithResponse(ctx, id, "application/json", strings.NewReader(testCase.body))
			requireClientResponse(t, "reject "+testCase.name, err, rejected.StatusCode(), http.StatusBadRequest, rejected.Body)
			if rejected.JSON400 == nil || rejected.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest || !strings.Contains(rejected.JSON400.Error.Message, testCase.fragment) {
				t.Fatalf("rejection = %s, want invalid_request naming %q", rejected.Body, testCase.fragment)
			}
		})
	}
	requireDefinition(t, "custom page after rejected writes", getPage(t, client, "custom_scoped", nil).Definition, valid)
}

func TestPageScopesFollowIDsAndNoticeOnAffectedWidgetsWhenTargetsVanish(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()
	client.Scenario().Category("Food:Groceries")
	errands := client.Scenario().Tag("Errands").TagId
	avery := client.Scenario().Member("Avery").MemberId
	definition := fmt.Sprintf(`{"id":"custom_food","title":"Food",`+
		`"scope":{"source":"fixed","entity_kind":"category","scope_kind":"group","path":"Food"},"widgets":[`+
		`{"id":"food","kind":"transactions","scope":{"source":"shell"},"config":{"form":"preview","limit":5}},`+
		`{"id":"errands","kind":"transactions","scope":{"source":"fixed","entity_kind":"tag","scope_kind":"leaf","id":%d},"config":{"form":"preview","limit":3}},`+
		`{"id":"avery","kind":"transactions","scope":{"source":"fixed","entity_kind":"member","scope_kind":"leaf","id":%d},"config":{"form":"preview","limit":3}},`+
		`{"id":"household","kind":"transactions","config":{"form":"preview","limit":3}}]}`, errands, avery)
	putPage(t, client, "custom_food", definition)

	restructureTags(t, client, "Errands", "Chores:Errands")
	renamed, err := client.REST().UpdateMemberWithResponse(ctx, avery, httpclient.UpdateMemberRequest{Name: "Blair"})
	requireClientResponse(t, "rename the fixed member", err, renamed.StatusCode(), http.StatusOK, renamed.Body)
	if notices := getPage(t, client, "custom_food", nil).Notices; len(notices) != 0 {
		t.Fatalf("notices after renames = %+v, want IDs to follow", notices)
	}

	restructureCategories(t, client, "Food", "Meals")
	deleted, err := client.REST().DeleteTagWithResponse(ctx, errands)
	requireClientResponse(t, "delete the fixed tag", err, deleted.StatusCode(), http.StatusNoContent, deleted.Body)
	stale := getPage(t, client, "custom_food", nil)
	requireDefinition(t, "definition keeps authored scopes", stale.Definition, definition)
	want := []httpclient.PageNotice{
		{WidgetId: "food", Field: "scope", Message: `category path "Food" has no active category at or under it`},
		{WidgetId: "errands", Field: "scope.id", Message: fmt.Sprintf("tag #%d is not active", errands)},
	}
	if !reflect.DeepEqual(stale.Notices, want) {
		t.Fatalf("notices after targets vanish = %+v, want %+v", stale.Notices, want)
	}

	client.Scenario().Category("Food:Snacks")
	if notices := getPage(t, client, "custom_food", nil).Notices; !reflect.DeepEqual(notices, want[1:]) {
		t.Fatalf("notices after path reuse = %+v, want %+v", notices, want[1:])
	}
}
