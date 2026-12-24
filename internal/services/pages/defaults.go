package pages

import (
	"encoding/json"
	"slices"
	"strings"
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
			{ID: "controls", Kind: controlsKind, ShowHeader: new(false), Config: json.RawMessage(`{}`)},
			{ID: "list", Kind: "transactions", ShowHeader: new(false), ShowAdd: new(false), Fill: new(true), Controls: new("controls"), Scope: new(shellScope), Config: json.RawMessage(`{"form":"full"}`)},
		},
	},
}

// headerControls draws its table's search and filter row in the header band, without a heading of its own.
var headerControls = Widget{ID: "controls", Kind: controlsKind, Area: new("header"), ShowHeader: new(false), Config: json.RawMessage(`{}`)}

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
			{ID: "recent", Kind: "transactions", Scope: new(shellScope), Config: json.RawMessage(`{"form":"preview","limit":8,"style":"table"}`)},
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
