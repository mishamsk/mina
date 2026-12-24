package runtime_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

var pageRoleNames = []string{"transactions", "recurring", "account", "account_group", "category", "category_group", "tag", "tag_group", "member"}

func readPageRoles(t *testing.T, client *apptest.Client) httpclient.PageRolesSetting {
	t.Helper()
	response, err := client.REST().GetShellWithResponse(context.Background())
	requireClientResponse(t, "read shell", err, response.StatusCode(), http.StatusOK, response.Body)
	return response.JSON200.PageRoles
}

// requireEffectiveRoles checks every role's page read; a role absent from remapped reads its built-in page.
func requireEffectiveRoles(t *testing.T, roles httpclient.PageRolesSetting, remapped map[string]string) {
	t.Helper()
	if len(roles.Effective) != len(pageRoleNames) {
		t.Fatalf("effective roles = %+v", roles.Effective)
	}
	for _, name := range pageRoleNames {
		want := name
		if id, ok := remapped[name]; ok {
			want = id
		}
		if got := roles.Effective[name]; got.PageId != want || got.View != nil {
			t.Fatalf("effective %s = %+v, want page %s", name, got, want)
		}
	}
}

func TestPageRolesStockState(t *testing.T) {
	client := apptest.New(t)
	ctx := context.Background()
	roles := readPageRoles(t, client)
	if roles.Revision != 1 || roles.Value != nil || len(roles.Notices) != 0 {
		t.Fatalf("stock page roles = %+v", roles)
	}
	requireEffectiveRoles(t, roles, nil)

	listed, err := client.REST().ListHouseholdConfigWithResponse(ctx)
	requireClientResponse(t, "discover household config", err, listed.StatusCode(), http.StatusOK, listed.Body)
	index := slices.IndexFunc(listed.JSON200.Sections, func(record httpclient.HouseholdConfigRecord) bool { return record.Section == "page-roles" })
	if index < 0 || string(listed.JSON200.Sections[index].Value) != `{}` || listed.JSON200.Sections[index].Revision != 1 {
		t.Fatalf("discovered sections = %+v", listed.JSON200.Sections)
	}
	generic, err := client.REST().ReplaceHouseholdConfigWithResponse(ctx, "page-roles", httpclient.HouseholdConfigReplaceRequest{ExpectedRevision: 1, Value: json.RawMessage(`{"account":"overview"}`)})
	requireClientResponse(t, "reject generic page roles write", err, generic.StatusCode(), http.StatusBadRequest, generic.Body)
	if !strings.Contains(string(generic.Body), "shell page-roles") {
		t.Fatal(string(generic.Body))
	}
}
