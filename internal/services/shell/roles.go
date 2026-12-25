package shell

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/mishamsk/mina/internal/services/pages"
)

const pageRoles = "page-roles"

// role is one system link and the built-in page that serves it by default.
// An entity role needs its URL scope. Other roles open without an entity from
// the address and require an unbound editor when they name one.
type role struct {
	name   string
	page   string
	scope  *pages.Scope
	editor string
	// listed requires navigation to list the page and not hide it.
	listed bool
}

var roles = []role{
	{name: "overview", page: "overview"},
	{name: "transactions", page: "transactions", editor: "transactions", listed: true},
	{name: "recurring", page: "recurring", editor: "recurring_list"},
	{name: "accounts", page: "accounts", editor: "account_list"},
	{name: "categories", page: "categories", editor: "category_list"},
	{name: "tags", page: "tags", editor: "tag_list"},
	{name: "members", page: "members", editor: "member_list"},
	{name: "templates", page: "templates", editor: "template_list"},
	{name: "account", page: "account", scope: urlScope("account", "leaf")},
	{name: "account_group", page: "account_group", scope: urlScope("account", "group")},
	{name: "category", page: "category", scope: urlScope("category", "leaf")},
	{name: "category_group", page: "category_group", scope: urlScope("category", "group")},
	{name: "tag", page: "tag", scope: urlScope("tag", "leaf")},
	{name: "tag_group", page: "tag_group", scope: urlScope("tag", "group")},
	{name: "member", page: "member", scope: urlScope("member", "leaf")},
}

func urlScope(entityKind, scopeKind string) *pages.Scope {
	return &pages.Scope{Source: "url", EntityKind: entityKind, ScopeKind: scopeKind}
}

// Roles is the stored role map, role to page ID, and the page read each role performs.
type Roles struct {
	Revision int64
	// Value holds only remapped roles and is nil when none is.
	Value     map[string]string
	Effective map[string]Target
	Notices   []Notice
}

// Target is the page read a role performs; Default reads Mina's default definition of the role's built-in page.
type Target struct {
	PageID  string
	Default bool
}

// normalizeRoles accepts roles with nonblank page IDs and drops a role mapped to its own built-in page, which says what
// omission says.
func normalizeRoles(raw json.RawMessage) (json.RawMessage, error) {
	var input map[string]any
	if err := json.Unmarshal(raw, &input); err != nil || input == nil {
		return nil, fmt.Errorf("value must map roles to page IDs")
	}
	value := map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(input)) {
		i := slices.IndexFunc(roles, func(r role) bool { return r.name == name })
		if i < 0 {
			return nil, fmt.Errorf("value.%s is not a role; use %s", name, roleNames())
		}
		id, ok := input[name].(string)
		if !ok || strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("value.%s must be a nonblank page ID", name)
		}
		if id != roles[i].page {
			value[name] = id
		}
	}
	return json.Marshal(value)
}

func roleNames() string {
	names := make([]string, len(roles))
	for i, r := range roles {
		names[i] = r.name
	}
	return strings.Join(names, ", ")
}

// lacks says why page cannot serve r, or "" when it can; page is nil when missing.
func (r role) lacks(page *pages.Profile, nav Navigation) string {
	switch {
	case page == nil:
		return "is missing"
	case r.scope != nil && (page.Scope == nil || *page.Scope != *r.scope):
		return "needs scope " + scopeText(r.scope)
	case r.scope != nil:
		return ""
	case page.Scope != nil && page.Scope.Source != "fixed":
		return "must open without an entity from its address"
	case r.editor != "" && (page.Editor == nil || page.Editor.Kind != r.editor || page.Editor.Scoped):
		return "needs an unscoped " + r.editor + " editor"
	case r.listed && (!slices.ContainsFunc(nav.Order, func(item Item) bool { return item.PageID != nil && *item.PageID == page.ID }) || slices.Contains(nav.Hidden, page.ID)):
		return "must be listed in navigation and not hidden"
	}
	return ""
}

// needs describes every page that serves r.
func (r role) needs() string {
	if r.scope != nil {
		return "scope " + scopeText(r.scope)
	}
	text := "a page that opens without an entity from its address"
	if r.editor != "" {
		text += " and holds an unscoped " + r.editor + " editor"
	}
	if r.listed {
		text += ", listed in navigation and not hidden"
	}
	return text
}

func scopeText(scope *pages.Scope) string {
	text, _ := json.Marshal(scope)
	return string(text)
}

// problem is a role whose page cannot serve it.
type problem struct {
	role role
	page string
	lack string
}

func (r role) pageID(mapping map[string]string) string {
	if id, ok := mapping[r.name]; ok {
		return id
	}
	return r.page
}

// problems lists, in role order, each role whose selected page cannot serve it.
func (st State) problems() []problem {
	var found []problem
	for _, r := range roles {
		id := r.pageID(st.Roles.Value)
		var page *pages.Profile
		if profile, ok := st.profiles[id]; ok {
			page = &profile
		}
		if lack := r.lacks(page, st.Navigation.Effective); lack != "" {
			found = append(found, problem{role: r, page: id, lack: lack})
		}
	}
	return found
}

// stranded returns the first role a write would leave without a page that serves it: sound before and not after.
func stranded(before, after State) (problem, bool) {
	broken := before.problems()
	for _, p := range after.problems() {
		if !slices.ContainsFunc(broken, func(b problem) bool { return b.role.name == p.role.name }) {
			return p, true
		}
	}
	return problem{}, false
}

// resolveRoles serves a broken role from Mina's default definition of its built-in page, whatever navigation says,
// without rewriting the stored map.
func (st *State) resolveRoles() {
	broken := st.problems()
	st.Roles.Effective = map[string]Target{}
	st.Roles.Notices = []Notice{}
	for _, r := range roles {
		target := Target{PageID: r.pageID(st.Roles.Value)}
		if i := slices.IndexFunc(broken, func(p problem) bool { return p.role.name == r.name }); i >= 0 {
			p := broken[i]
			target = Target{PageID: r.page, Default: true}
			st.Roles.Notices = append(st.Roles.Notices, Notice{"value." + r.name, fmt.Sprintf("page %q %s; the %s role uses Mina's default %q page", p.page, p.lack, r.name, r.page)})
		}
		st.Roles.Effective[r.name] = target
	}
}
