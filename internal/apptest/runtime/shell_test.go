package runtime_test

import (
	"context"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestShellChoices(t *testing.T) {
	c := apptest.NewWithUnreadablePage(t, "custom_review")
	api, ctx := c.REST(), context.Background()
	read := func() httpclient.ShellResponse {
		r, err := api.GetShellWithResponse(ctx)
		requireClientResponse(t, "read shell", err, r.StatusCode(), 200, r.Body)
		return *r.JSON200
	}
	stock := read()
	n := stock.Navigation
	overview := httpclient.DefaultPage{Kind: "role", Role: new("overview")}
	transactions := httpclient.DefaultPage{Kind: "role", Role: new("transactions")}
	if len(stock.Pages) != 16 || n.Revision != 1 || n.Value != nil || len(n.Effective.Order) != 10 || len(n.Effective.Hidden) != 0 || !n.Effective.ShowFeaturedBalances || *n.Effective.Order[5].Label != "Reference" || stock.DefaultPage.Value != nil || !reflect.DeepEqual(stock.DefaultPage.Effective, overview) {
		t.Fatal(stock)
	}
	for i, name := range pageRoleNames[:9] {
		if i >= 5 {
			i++
		}
		if !reflect.DeepEqual(n.Effective.Order[i], httpclient.NavigationItem{Kind: "role", Role: &name}) {
			t.Fatal(n.Effective.Order)
		}
	}
	for _, page := range stock.Pages {
		want := []httpclient.AddressInput{}
		for _, role := range pageRoleNames[9:] {
			if page.Id == role {
				key, kind, entity := role, "leaf", strings.TrimSuffix(role, "_group")
				if role != entity {
					key, kind = "prefix", "group"
				}
				want = append(want, httpclient.AddressInput{Key: key, EntityKind: httpclient.PageScopeEntityKind(entity), ScopeKind: httpclient.HouseholdFlowScopeKind(kind), Required: true})
			}
		}
		if page.Source != "default" || !reflect.DeepEqual(page.AddressInputs, want) {
			t.Fatal(page)
		}
	}
	for _, section := range []string{"navigation", "default-page"} {
		r, err := api.ReplaceHouseholdConfigWithResponse(ctx, section, httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: []byte(`{"use_default":true}`)})
		requireClientResponse(t, "reject generic write", err, r.StatusCode(), 400, r.Body)
		if !strings.Contains(string(r.Body), "shell") {
			t.Fatal(string(r.Body))
		}
	}
	invalid := map[string]string{
		`{} {}`:                                "invalid JSON request body",
		`{}`:                                   "expected_revision",
		`{"expected_revision":1,"value":null}`: "value",
		`{"expected_revision":1,"value":{"use_default":true}}`:                                                                                                             "value",
		`{"expected_revision":1,"value":{"hidden":[],"show_featured_balances":true,"order":[]}}`:                                                                           "value.order",
		`{"expected_revision":1,"value":{"hidden":[],"show_featured_balances":true,"order":[{"kind":"role","role":"transactions","inputs":{"prefix":"Bank"}}]}}`:           "value.order",
		`{"expected_revision":1,"value":{"hidden":[{"kind":"role","role":"transactions"}],"show_featured_balances":true,"order":[{"kind":"role","role":"transactions"}]}}`: "value.hidden[0]",
	}
	for item, field := range map[string]string{
		`{"kind":"separator","label":" "}`:                                      "label",
		`{"kind":"page","page_id":"status"}`:                                    "page_id",
		`{"kind":"last"}`:                                                       "kind",
		`{"kind":"role","role":"overview","label":"Home"}`:                      "label",
		`{"kind":"role","role":"unknown"}`:                                      "role",
		`{"kind":"role","role":"account"}`:                                      "entity",
		`{"kind":"role","role":"account_group"}`:                                "inputs.prefix",
		`{"kind":"page","page_id":"member"}`:                                    "inputs.member",
		`{"kind":"role","role":"accounts","entity":7}`:                          "entity",
		`{"kind":"role","role":"account","entity":999999}`:                      "entity",
		`{"kind":"role","role":"overview","inputs":{"tag":999999}}`:             "inputs.tag",
		`{"kind":"role","role":"category_group","inputs":{"prefix":"Missing"}}`: "inputs.prefix",
	} {
		invalid[`{"expected_revision":1,"value":{"hidden":[],"show_featured_balances":true,"order":[{"kind":"role","role":"transactions"},`+item+`]}}`] = "value.order[1]." + field
	}
	for body, field := range invalid {
		r, err := api.ReplaceNavigationWithBodyWithResponse(ctx, "application/json", strings.NewReader(body))
		requireClientResponse(t, "invalid layout", err, r.StatusCode(), 400, r.Body)
		if !strings.Contains(string(r.Body), field) {
			t.Fatalf("%s missing %s", r.Body, field)
		}
	}
	for body, field := range map[string]string{
		`{} {}`:                                "invalid JSON request body",
		`{}`:                                   "expected_revision",
		`{"expected_revision":1,"value":null}`: "value",
		`{"expected_revision":1,"value":{"account":7}}`: "value.account",
	} {
		r, err := api.ReplacePageRolesWithBodyWithResponse(ctx, "application/json", strings.NewReader(body))
		requireClientResponse(t, "invalid page roles", err, r.StatusCode(), 400, r.Body)
		if !strings.Contains(string(r.Body), field) {
			t.Fatalf("%s missing %s", r.Body, field)
		}
	}
	withBody := func(_ context.Context, request *http.Request) error {
		request.Body, request.ContentLength = io.NopCloser(strings.NewReader("{}")), 2
		return nil
	}
	bodied, err := api.DeletePageRolesWithResponse(ctx, &httpclient.DeletePageRolesParams{ExpectedRevision: 1}, withBody)
	requireClientResponse(t, "reset page roles with a body", err, bodied.StatusCode(), 400, bodied.Body)
	layout := httpclient.Navigation{Order: []httpclient.NavigationItem{n.Effective.Order[1]}, Hidden: []httpclient.Destination{{Kind: "role", Role: new("templates")}, {Kind: "role", Role: new("overview")}}}
	nav := func(rev int64, status int) string {
		r, err := api.ReplaceNavigationWithResponse(ctx, httpclient.NavigationReplacement{ExpectedRevision: rev, Value: layout})
		requireClientResponse(t, "replace layout", err, r.StatusCode(), status, r.Body)
		return string(r.Body)
	}
	land := func(rev int64, value httpclient.DefaultPage, status int) string {
		r, err := api.ReplaceDefaultPageWithResponse(ctx, httpclient.DefaultPageReplacement{ExpectedRevision: rev, Value: value})
		requireClientResponse(t, "choose landing", err, r.StatusCode(), status, r.Body)
		return string(r.Body)
	}
	if body := nav(1, 400); !strings.Contains(body, "value.hidden[1]") {
		t.Fatal(body)
	}
	land(1, httpclient.DefaultPage{Kind: "last"}, 200)
	nav(1, 200)
	layout.Hidden[0], layout.Hidden[1] = layout.Hidden[1], layout.Hidden[0]
	nav(2, 200)
	nav(1, 412)
	if body := land(2, httpclient.DefaultPage{Kind: "role", Role: new("templates")}, 400); !strings.Contains(body, "value.role") {
		t.Fatal(body)
	}
	reviewPage := httpclient.DefaultPage{Kind: "page", PageId: new("custom_review")}
	prior := read().DefaultPage
	if body := land(2, reviewPage, 400); !strings.Contains(body, "value.page_id") || !reflect.DeepEqual(prior, read().DefaultPage) {
		t.Fatal(body)
	}
	reset := func(rev int64, status int) string {
		r, err := api.DeleteDefaultPageWithResponse(ctx, &httpclient.DeleteDefaultPageParams{ExpectedRevision: rev})
		requireClientResponse(t, "reset landing", err, r.StatusCode(), status, r.Body)
		return string(r.Body)
	}
	reset(1, 412)
	if body := reset(2, 400); !strings.Contains(body, "value.role") {
		t.Fatal(body)
	}
	const review = `{"id":"custom_review","title":"Review","widgets":[{"id":"funds","kind":"balances","config":{}}]}`
	putPage(t, c, "custom_review", review)
	land(2, reviewPage, 200)
	checking := c.Scenario().Account("Bank:Checking").AccountId
	layout.Hidden = layout.Hidden[1:]
	savings := c.Scenario().Account("Bank:Savings").AccountId
	layout.Order = append(layout.Order, httpclient.NavigationItem{Kind: "role", Role: new("account"), Entity: &checking})
	layout.Order = append(layout.Order, httpclient.NavigationItem{Kind: "role", Role: new("account"), Entity: &savings})
	layout.Order = append(layout.Order, httpclient.NavigationItem{Kind: "page", PageId: new("custom_review")})
	nav(2, 200)
	chosen := read()
	if !reflect.DeepEqual(chosen.Navigation.Value, &layout) || !reflect.DeepEqual(chosen.DefaultPage.Value, &reviewPage) {
		t.Fatal(chosen)
	}
	putPage(t, c, "custom_review", strings.NewReplacer("custom_bank", "custom_review", "account", "tag").Replace(accountPage))
	changed := read()
	if !reflect.DeepEqual(changed.Navigation.Value, chosen.Navigation.Value) || changed.Navigation.Revision != 3 ||
		!reflect.DeepEqual(changed.DefaultPage.Value, chosen.DefaultPage.Value) || changed.DefaultPage.Revision != 3 ||
		len(changed.Navigation.Notices) != 1 || changed.Navigation.Notices[0].Field != "value.order[3].inputs.tag" ||
		len(changed.DefaultPage.Notices) != 1 || changed.DefaultPage.Notices[0].Field != "value.inputs.tag" || !reflect.DeepEqual(changed.DefaultPage.Effective, overview) {
		t.Fatal(changed)
	}
	putPage(t, c, "custom_review", review)
	if restored := read(); !reflect.DeepEqual(restored.Navigation, chosen.Navigation) || !reflect.DeepEqual(restored.DefaultPage, chosen.DefaultPage) {
		t.Fatal(restored)
	}
	putPage(t, c, "custom_notes", notesPage)
	setPageRoles(t, c, 1, map[string]string{"overview": "custom_notes"}, 200)
	deleted, err := api.DeletePageWithResponse(ctx, "custom_review")
	requireClientResponse(t, "remove page", err, deleted.StatusCode(), 204, deleted.Body)
	if broken := read(); len(broken.Navigation.Notices) != 1 || len(broken.DefaultPage.Notices) != 1 || !reflect.DeepEqual(broken.DefaultPage.Effective, overview) || broken.Navigation.Revision != 3 {
		t.Fatal(broken)
	}
	layout.Order = layout.Order[:2]
	layout.Hidden = append(layout.Hidden, httpclient.Destination{Kind: "role", Role: new("overview")})
	nav(3, 200)
	hidden := read()
	if !reflect.DeepEqual(hidden.DefaultPage.Effective, transactions) || len(hidden.DefaultPage.Notices) != 1 {
		t.Fatal(hidden)
	}
	stale, err := api.DeleteNavigationWithResponse(ctx, &httpclient.DeleteNavigationParams{ExpectedRevision: 3})
	requireClientResponse(t, "stale navigation reset", err, stale.StatusCode(), 412, stale.Body)
	if !reflect.DeepEqual(read().Navigation, hidden.Navigation) {
		t.Fatal(hidden)
	}
	cleared, err := api.DeleteNavigationWithResponse(ctx, &httpclient.DeleteNavigationParams{ExpectedRevision: 4})
	requireClientResponse(t, "restore links", err, cleared.StatusCode(), 200, cleared.Body)
	if state := read(); state.Navigation.Value != nil || state.Navigation.Revision != 5 || !reflect.DeepEqual(state.DefaultPage.Effective, overview) || !reflect.DeepEqual(state.DefaultPage.Value, &reviewPage) {
		t.Fatal(state)
	}
	putPage(t, c, "custom_review", review)
	if state := read(); !reflect.DeepEqual(state.DefaultPage.Effective, reviewPage) || len(state.DefaultPage.Notices) != 0 {
		t.Fatal(state)
	}
	before := read().Navigation
	reset(3, 200)
	reset(4, 200)
	if state := read(); !reflect.DeepEqual(state.Navigation, before) || state.DefaultPage.Revision != 4 || state.DefaultPage.Value != nil {
		t.Fatal(state)
	}
	setPageRoles(t, c, 2, map[string]string{"overview": "transactions"}, 200)
	shared := httpclient.DefaultPage{Kind: "page", PageId: new("transactions")}
	layout = httpclient.Navigation{Order: []httpclient.NavigationItem{n.Effective.Order[1], {Kind: "page", PageId: shared.PageId}}, Hidden: []httpclient.Destination{}}
	nav(5, 200)
	land(4, shared, 200)
	layout.ShowFeaturedBalances = true
	nav(6, 200)
	if state := read(); !reflect.DeepEqual(state.Navigation.Value, &layout) || !reflect.DeepEqual(state.DefaultPage.Value, &shared) || !reflect.DeepEqual(state.DefaultPage.Effective, overview) ||
		len(state.Navigation.Notices) != 1 || state.Navigation.Notices[0].Field != "value.order[1].page_id" ||
		len(state.DefaultPage.Notices) != 1 || state.DefaultPage.Notices[0].Field != "value.page_id" {
		t.Fatal(state)
	}
	for operation, want := range map[string]map[int]int{
		"replaceNavigation":  {200: 6, 400: len(invalid) + 1, 412: 1},
		"deleteNavigation":   {200: 1, 412: 1},
		"replaceDefaultPage": {200: 3, 400: 2},
		"deleteDefaultPage":  {200: 2, 400: 1, 412: 1},
	} {
		entries := listAPIAuditEntries(t, c, &httpclient.ListAPIAuditEntriesParams{OperationId: &operation})
		counts := map[int]int{}
		for _, entry := range entries.Entries {
			counts[entry.ResponseStatus]++
			accepted := entry.ResponseStatus == 200
			if entry.RequestJsonPresent != (accepted && strings.HasPrefix(operation, "replace")) || entry.ResponseJsonPresent != accepted {
				t.Fatal(operation, entry)
			}
		}
		if !reflect.DeepEqual(counts, want) {
			t.Fatalf("%s audit counts = %v, want %v", operation, counts, want)
		}
	}
}
