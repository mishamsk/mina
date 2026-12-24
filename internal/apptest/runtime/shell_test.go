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
	c := apptest.New(t)
	api, ctx := c.REST(), context.Background()
	read := func() httpclient.ShellResponse {
		r, err := api.GetShellWithResponse(ctx)
		requireClientResponse(t, "read shell", err, r.StatusCode(), 200, r.Body)
		return *r.JSON200
	}
	stock := read()
	n := stock.Navigation
	if len(stock.Pages) != 8 || n.Revision != 1 || n.Value != nil || len(n.Effective.Order) != 9 || !n.Effective.ShowFeaturedBalances || *n.Effective.Order[4].Label != "Reference" || stock.DefaultPage.Effective.Target != "overview" {
		t.Fatal(stock)
	}
	for _, section := range []string{"navigation", "default-page"} {
		r, err := api.ReplaceHouseholdConfigWithResponse(ctx, section, httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: []byte(`{"use_default":true}`)})
		requireClientResponse(t, "reject generic write", err, r.StatusCode(), 400, r.Body)
		if !strings.Contains(string(r.Body), "shell") {
			t.Fatal(string(r.Body))
		}
	}
	for body, field := range map[string]string{
		`{"expected_revision":1,"value":{"hidden":[],"show_featured_balances":true,"order":[]}}`: `value.order: page \"transactions\" serves the transactions role`,
		`{} {}`:                                "invalid JSON request body",
		`{}`:                                   "expected_revision",
		`{"expected_revision":1,"value":null}`: "value",
		`{"expected_revision":1,"value":{"use_default":true}}`: "value",
		`{"expected_revision":1,"value":{"hidden":[],"show_featured_balances":true,"order":[{"kind":"page","page_id":"transactions"},{"kind":"separator","label":" "}]}}`:   "value.order[1].label",
		`{"expected_revision":1,"value":{"hidden":[],"show_featured_balances":true,"order":[{"kind":"page","page_id":"transactions"},{"kind":"page","page_id":"status"}]}}`: "value.order[1].page_id",
	} {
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
	layout := httpclient.Navigation{Order: []httpclient.NavigationItem{n.Effective.Order[1]}, Hidden: []string{"templates", "overview"}}
	nav := func(rev int64, status int) {
		r, err := api.ReplaceNavigationWithResponse(ctx, httpclient.NavigationReplacement{ExpectedRevision: rev, Value: layout})
		requireClientResponse(t, "replace layout", err, r.StatusCode(), status, r.Body)
	}
	land := func(rev int64, id string, status int) {
		r, err := api.ReplaceDefaultPageWithResponse(ctx, httpclient.DefaultPageReplacement{ExpectedRevision: rev, Value: httpclient.DefaultPage{Target: id}})
		requireClientResponse(t, "choose landing", err, r.StatusCode(), status, r.Body)
	}
	nav(1, 400)
	land(1, "last", 200)
	nav(1, 200)
	layout.Hidden = []string{"overview", "templates"}
	nav(2, 200)
	nav(1, 412)
	land(2, "templates", 400)
	reset := func(rev int64, status int) {
		r, err := api.DeleteDefaultPageWithResponse(ctx, &httpclient.DeleteDefaultPageParams{ExpectedRevision: rev})
		requireClientResponse(t, "reset landing", err, r.StatusCode(), status, r.Body)
	}
	reset(1, 412)
	reset(2, 400)
	const review = `{"id":"custom_review","title":"Review","widgets":[{"id":"funds","kind":"balances","config":{}}]}`
	putPage(t, c, "custom_review", review)
	land(2, "custom_review", 200)
	layout.Order = append(layout.Order, httpclient.NavigationItem{Kind: "page", PageId: new("custom_review")})
	nav(2, 200)
	removeReview := func() {
		deleted, err := api.DeletePageWithResponse(ctx, "custom_review")
		requireClientResponse(t, "remove page", err, deleted.StatusCode(), 204, deleted.Body)
	}
	removeReview()
	broken := read()
	if len(broken.Navigation.Notices) != 1 || len(broken.DefaultPage.Notices) != 1 || broken.DefaultPage.Effective.Target != "transactions" || broken.Navigation.Revision != 3 {
		t.Fatal(broken)
	}
	putPage(t, c, "custom_review", review)
	restored := read()
	if len(restored.Navigation.Notices) != 0 || restored.Navigation.Revision != 3 || !reflect.DeepEqual(restored.Navigation.Effective, layout) {
		t.Fatal(restored)
	}
	removeReview()
	cleared, err := api.DeleteNavigationWithResponse(ctx, &httpclient.DeleteNavigationParams{ExpectedRevision: 3})
	requireClientResponse(t, "restore links", err, cleared.StatusCode(), 200, cleared.Body)
	if state := read(); state.Navigation.Value != nil || state.DefaultPage.Effective.Target != "overview" || state.DefaultPage.Value.Target != "custom_review" {
		t.Fatal(state)
	}
	putPage(t, c, "custom_review", review)
	if state := read(); state.DefaultPage.Effective.Target != "custom_review" || len(state.DefaultPage.Notices) != 0 {
		t.Fatal(state)
	}
	layout.Hidden = []string{"templates"}
	nav(4, 200)
	before := read().Navigation
	if before.Value == nil || before.Revision != 5 {
		t.Fatal(before)
	}
	reset(3, 200)
	reset(4, 200)
	if state := read(); !reflect.DeepEqual(state.Navigation, before) || state.DefaultPage.Revision != 4 || state.DefaultPage.Value != nil {
		t.Fatal(state)
	}
	for operation, want := range map[string]map[int]int{
		"replaceNavigation":  {200: 4, 400: 8, 412: 1},
		"replaceDefaultPage": {200: 2, 400: 1},
		"deleteDefaultPage":  {200: 2, 400: 1, 412: 1},
	} {
		entries := listAPIAuditEntries(t, c, &httpclient.ListAPIAuditEntriesParams{OperationId: &operation})
		counts := map[int]int{}
		for _, entry := range entries.Entries {
			counts[entry.ResponseStatus]++
			accepted := entry.ResponseStatus == 200
			if entry.RequestJsonPresent != (accepted && operation != "deleteDefaultPage") || entry.ResponseJsonPresent != accepted {
				t.Fatal(operation, entry)
			}
		}
		if !reflect.DeepEqual(counts, want) {
			t.Fatalf("%s audit counts = %v, want %v", operation, counts, want)
		}
	}
}
