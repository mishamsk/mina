package pages

import (
	"encoding/json"
	"slices"
)

// builtinPageIDs reserves every built-in page ID, in catalog order: sidebar pages, then detail templates.
var builtinPageIDs = []string{
	"overview", "transactions", "recurring", "accounts", "categories", "tags", "members", "templates",
	"account", "account_group", "category", "category_group", "tag", "tag_group", "member",
}

// Scope vocabulary: a detail page's shell takes one entity from the URL and an Overview or custom page's shell may fix
// one; widgets inherit the shell or fix their own. A member is always a single entity, so its scope kind is leaf.
const (
	scopeSourceURL   = "url"
	scopeSourceShell = "shell"
	scopeSourceFixed = "fixed"
	entityAccount    = "account"
	entityCategory   = "category"
	entityTag        = "tag"
	entityMember     = "member"
	scopeLeaf        = "leaf"
	scopeGroup       = "group"
)

var shellScope = Scope{Source: scopeSourceShell}

func urlScope(entityKind, scopeKind string) *Scope {
	return &Scope{Source: scopeSourceURL, EntityKind: entityKind, ScopeKind: scopeKind}
}

// builtinDefinitions holds Mina's default definition of each catalogued built-in page. Detail templates declare the
// URL scope their route supplies, and every widget on them inherits it from the shell.
var builtinDefinitions = map[string]Definition{
	"overview": {
		ID:    "overview",
		Title: "Overview",
		Widgets: []Widget{
			{ID: "flow", Kind: "flow_report", Config: json.RawMessage(`{}`)},
			{ID: "balances", Kind: "balances", Config: json.RawMessage(`{}`)},
			{ID: "month_pulse", Kind: "month_pulse", Width: new("narrow"), Config: json.RawMessage(`{}`)},
			{ID: "recent_activity", Kind: "transactions", Width: new("wide"), Config: json.RawMessage(`{"form":"preview","limit":8}`)},
		},
	},
	"transactions": {
		ID: "transactions", Title: "Transactions", PrimaryWidget: new("list"),
		Header:  &Header{Action: &HeaderAction{Label: "New transaction", Target: ActionTarget{Editor: new("transaction")}}},
		Widgets: []Widget{{ID: "list", Kind: "transactions", ShowHeader: new(false), ShowAdd: new(false), Fill: new(true), Config: json.RawMessage(`{"form":"full"}`)}},
	},
	"recurring":  managementList("recurring", "Recurring", "recurring_list", "New definition"),
	"accounts":   managementList("accounts", "Accounts", "account_list", "New account"),
	"categories": managementList("categories", "Categories", "category_list", "New category"),
	"tags":       managementList("tags", "Tags", "tag_list", "New tag"),
	"members":    managementList("members", "Members", "member_list", "New member"),
	"templates":  managementList("templates", "Templates", "template_list", "New template"),
	"account": {
		ID: "account", Title: "Account", Scope: urlScope(entityAccount, scopeLeaf), PrimaryWidget: new("register"),
		Widgets: []Widget{
			{ID: "summary", Kind: "account_summary", Scope: new(shellScope), Config: json.RawMessage(`{}`)},
			{ID: "register", Kind: "account_register", ShowHeader: new(false), Fill: new(true), Scope: new(shellScope), Config: json.RawMessage(`{}`)},
		},
	},
	"account_group": {
		ID: "account_group", Title: "Account group", Scope: urlScope(entityAccount, scopeGroup), PrimaryWidget: new("register"),
		Widgets: []Widget{
			{ID: "summary", Kind: "account_summary", ShowHeader: new(false), Scope: new(shellScope), Config: json.RawMessage(`{}`)},
			{ID: "register", Kind: "account_register", ShowHeader: new(false), Fill: new(true), Scope: new(shellScope), Config: json.RawMessage(`{}`)},
		},
	},
	"category":       entityReport("category", "Category", urlScope(entityCategory, scopeLeaf)),
	"category_group": entityReport("category_group", "Category group", urlScope(entityCategory, scopeGroup)),
	"tag":            entityReport("tag", "Tag", urlScope(entityTag, scopeLeaf)),
	"tag_group":      entityReport("tag_group", "Tag group", urlScope(entityTag, scopeGroup)),
	"member": {
		ID: "member", Title: "Member", Scope: urlScope(entityMember, scopeLeaf), PrimaryWidget: new("list"),
		Widgets: []Widget{{ID: "list", Kind: "transactions", ShowHeader: new(false), ShowAdd: new(false), Fill: new(true), Scope: new(shellScope), Config: json.RawMessage(`{"form":"full"}`)}},
	},
}

// managementList is a native list page: its list fills the page without its own heading or add button, and the page
// header's button presses the list's create command.
func managementList(id, title, kind, label string) Definition {
	return Definition{
		ID: id, Title: title, PrimaryWidget: new("list"),
		Header:  &Header{Action: &HeaderAction{Label: label, Target: ActionTarget{Widget: new("list"), Command: new("create")}}},
		Widgets: []Widget{{ID: "list", Kind: kind, ShowHeader: new(false), ShowAdd: new(false), Fill: new(true), Config: json.RawMessage(`{}`)}},
	}
}

// entityReport is a Category or Tag detail template: its report and preview both inherit the shell scope, the report
// leaves naming the entity to the page title, and the preview is primary so a bare transaction parameter opens its detail.
func entityReport(id, title string, scope *Scope) Definition {
	return Definition{
		ID: id, Title: title, Scope: scope, PrimaryWidget: new("recent"),
		Widgets: []Widget{
			{ID: "flow", Kind: "flow_report", ShowHeader: new(false), Scope: new(shellScope), Config: json.RawMessage(`{}`)},
			{ID: "recent", Kind: "transactions", Scope: new(shellScope), Config: json.RawMessage(`{"form":"preview","limit":8}`)},
		},
	}
}

// detailTemplate reports whether id is a built-in detail page, whose shell takes its route's entity.
func detailTemplate(id string) bool {
	return builtinDefinitions[id].Scope != nil
}

// dashboard reports whether id is Overview or a custom page, which compose dashboard widgets and may fix a scope.
func dashboard(id string) bool {
	return id == "overview" || customPageIDPattern.MatchString(id)
}

// catalogued reports whether id is a built-in page with a default.
func catalogued(id string) bool {
	_, ok := builtinDefinitions[id]
	return ok
}

// catalog lists the catalogued built-in page IDs in catalog order.
func catalog() []string {
	return slices.DeleteFunc(slices.Clone(builtinPageIDs), func(id string) bool { return !catalogued(id) })
}
