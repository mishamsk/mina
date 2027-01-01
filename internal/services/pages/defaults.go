package pages

import (
	"encoding/json"
	"strings"
)

// builtinPageIDs lists the built-in pages in catalog order, sidebar pages first, then detail templates.
var builtinPageIDs = []string{
	"overview", "transactions", "review", "recurring", "accounts", "categories", "tags", "members", "templates",
	"account", "account_group", "category", "category_group", "tag", "tag_group", "member",
}

// Scope vocabulary: a page's shell declares no entity, one fixed entity or one read from the URL; a widget binds the
// shell, a fixed entity or a URL input. A member is always a single entity, so its scope kind is leaf.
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
		ID: "overview", Title: "Overview",
		Header: header("Household pulse", "Current balance-account standing and the newest ledger activity."),
		Widgets: []Widget{
			{ID: "flow", Kind: "flow_report", Config: json.RawMessage(`{}`)},
			{ID: "balances", Kind: "balances", Config: json.RawMessage(`{}`)},
			{ID: "month_pulse", Kind: "month_pulse", Width: new("narrow"), Config: json.RawMessage(`{}`)},
			{ID: "recent_activity", Kind: "transactions", Width: new("wide"), Config: json.RawMessage(`{"form":"preview","limit":8}`)},
		},
	},
	"transactions": {
		ID: "transactions", Title: "Transactions", PrimaryWidget: new("list"),
		Header: header("Ledger", "Read-only transaction lines open full detail on click, Enter, or Space. Edit mode adds quick changes and eligible amount inputs.").
			with(HeaderAction{Label: "New transaction", Target: ActionTarget{Editor: new("transaction")}}),
		Widgets: []Widget{headerControls, {ID: "list", Kind: "transactions", ShowHeader: new(false), ShowAdd: new(false), Fill: new(true), Controls: new("controls"), Config: json.RawMessage(`{"form":"full"}`)}},
	},
	"review": {
		ID: "review", Title: "Review", PrimaryWidget: new("lines"),
		Header: header("Bank import", "Match links join two records that may be one event. Bank lines wait below until you reconcile them."),
		Widgets: []Widget{
			{ID: "links", Kind: "match_links", Config: json.RawMessage(`{}`)},
			{ID: "controls", Kind: controlsKind, ShowHeader: new(false), Config: json.RawMessage(`{}`)},
			{ID: "lines", Kind: "transactions", Title: new("Bank lines"), ShowAdd: new(false), Controls: new("controls"), Config: json.RawMessage(`{"form":"full","filter":"bank_line:unreconciled and lifecycle:active","suggest_categories":true}`)},
		},
	},
	"recurring": managementList("recurring", "Recurring", "recurring_list", "New definition",
		header("Ledger", "Manage recurring transaction definitions. Expected transactions appear inline in Transactions.")),
	"accounts": managementList("accounts", "Accounts", "account_list", "New account",
		header("Chart of accounts", "Hierarchical account paths, types, currencies, balances, and hidden state.")),
	"categories": managementList("categories", "Categories", "category_list", "New category",
		header("Reference data", "Category paths classify journal records by economic intent for transaction display and reporting.")),
	"tags": managementList("tags", "Tags", "tag_list", "New tag",
		header("Reference data", "Tag paths group journal records for flexible slices like trips, projects, and tax markers.")),
	"members": managementList("members", "Members", "member_list", "New member",
		header("Reference data", "Members attribute journal records to a person or leave them as whole-household activity.")),
	"templates": managementList("templates", "Templates", "template_list", "New template",
		header("Reference data", "Reusable, date-free record defaults for starting transaction entry.")),
	"account": {
		ID: "account", Title: "Account", Scope: urlScope(entityAccount, scopeLeaf), PrimaryWidget: new("register"),
		Header: entityHeader("Register", "Account registers show the account's records with signed amounts, running balances, and the containing transaction one action away.").
			with(HeaderAction{Label: "Transactions", Target: ActionTarget{Link: new("/transactions?filter=account%3A%23{id}&page=1")}}),
		Widgets: []Widget{
			{ID: "summary", Kind: "account_summary", Scope: new(shellScope), Config: json.RawMessage(`{}`)},
			{ID: "register", Kind: "account_register", ShowHeader: new(false), Fill: new(true), Scope: new(shellScope), Config: json.RawMessage(`{}`)},
		},
	},
	"account_group": {
		ID: "account_group", Title: "Account group", Scope: urlScope(entityAccount, scopeGroup), PrimaryWidget: new("register"),
		Header: entityHeader("Group register", "Group registers show records for every account under this FQN prefix, including balance and flow accounts. Subtotals show each account separately."),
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
		Header: entityHeader("Reference drill-down", "Member pages show transactions attributed to that household member."),
		Widgets: []Widget{
			{ID: "controls", Kind: controlsKind, Config: json.RawMessage(`{}`)},
			{ID: "list", Kind: "transactions", ShowHeader: new(false), ShowAdd: new(false), Fill: new(true), Controls: new("controls"), Scope: new(shellScope), Config: json.RawMessage(`{"form":"full"}`)},
		},
	},
}

// headerControls draws its table's search and filter row in the header band.
var headerControls = Widget{ID: "controls", Kind: controlsKind, Area: new("header"), Config: json.RawMessage(`{}`)}

// managementList is a native list page: its list fills the page without its own heading or add button, and the page
// header's button presses the list's create command.
func managementList(id, title, kind, label string, header *Header) Definition {
	return Definition{
		ID: id, Title: title, PrimaryWidget: new("list"),
		Header:  header.with(HeaderAction{Label: label, Target: ActionTarget{Widget: new("list"), Command: new("create")}}),
		Widgets: []Widget{headerControls, {ID: "list", Kind: kind, ShowHeader: new(false), ShowAdd: new(false), Fill: new(true), Controls: new("controls"), Config: json.RawMessage(`{}`)}},
	}
}

// entityReport is a Category or Tag detail template: its report and preview both inherit the shell scope, the report
// leaves naming the entity to the page title, and the preview is a primary table so a bare transaction parameter opens
// its detail in place.
func entityReport(id, title string, scope *Scope) Definition {
	label := map[string]string{entityCategory: "Category", entityTag: "Tag"}[scope.EntityKind]
	return Definition{
		ID: id, Title: title, Scope: scope, PrimaryWidget: new("recent"),
		Header: entityHeader(label+" overview", "This overview summarizes flow activity across the selected report range and recent transactions for the selected "+strings.ToLower(label)+" scope."),
		Widgets: []Widget{
			{ID: "flow", Kind: "flow_report", ShowHeader: new(false), Scope: new(shellScope), Config: json.RawMessage(`{}`)},
			{ID: "recent", Kind: "transactions", Title: new("Recent transactions"), Scope: new(shellScope), Config: json.RawMessage(`{"form":"preview","limit":8,"style":"table","filter":"lifecycle:active and initiated<=+0d"}`)},
		},
	}
}

// header is a built-in page's eyebrow and help.
func header(eyebrow, help string) *Header {
	return &Header{Eyebrow: &eyebrow, Help: &help}
}

// entityHeader is a detail template's eyebrow and help, titled by its route's entity.
func entityHeader(eyebrow, help string) *Header {
	return &Header{Eyebrow: &eyebrow, Help: &help, EntityTitle: new(true)}
}

// with gives the header its one button.
func (h *Header) with(action HeaderAction) *Header {
	h.Action = &action
	return h
}

// catalogued reports whether id is a built-in page with a default.
func catalogued(id string) bool {
	_, ok := builtinDefinitions[id]
	return ok
}
