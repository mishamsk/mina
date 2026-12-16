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

// builtinDefinitions holds Mina's default definition of each catalogued built-in page. Detail templates take their
// entity from the route.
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
		Widgets: []Widget{{ID: "list", Kind: "transactions", Config: json.RawMessage(`{"form":"full"}`)}},
	},
	"recurring": {
		ID: "recurring", Title: "Recurring", PrimaryWidget: new("list"),
		Widgets: []Widget{{ID: "list", Kind: "recurring_list", Config: json.RawMessage(`{}`)}},
	},
	"accounts": {
		ID: "accounts", Title: "Accounts", PrimaryWidget: new("list"),
		Widgets: []Widget{{ID: "list", Kind: "account_list", Config: json.RawMessage(`{}`)}},
	},
	"categories": {
		ID: "categories", Title: "Categories", PrimaryWidget: new("list"),
		Widgets: []Widget{{ID: "list", Kind: "category_list", Config: json.RawMessage(`{}`)}},
	},
	"tags": {
		ID: "tags", Title: "Tags", PrimaryWidget: new("list"),
		Widgets: []Widget{{ID: "list", Kind: "tag_list", Config: json.RawMessage(`{}`)}},
	},
	"members": {
		ID: "members", Title: "Members", PrimaryWidget: new("list"),
		Widgets: []Widget{{ID: "list", Kind: "member_list", Config: json.RawMessage(`{}`)}},
	},
	"templates": {
		ID: "templates", Title: "Templates", PrimaryWidget: new("list"),
		Widgets: []Widget{{ID: "list", Kind: "template_list", Config: json.RawMessage(`{}`)}},
	},
	"account": {
		ID: "account", Title: "Account", PrimaryWidget: new("register"),
		Widgets: []Widget{
			{ID: "summary", Kind: "account_summary", Config: json.RawMessage(`{}`)},
			{ID: "register", Kind: "account_register", Config: json.RawMessage(`{}`)},
		},
	},
	"account_group": {
		ID: "account_group", Title: "Account group", PrimaryWidget: new("register"),
		Widgets: []Widget{
			{ID: "summary", Kind: "account_summary", Config: json.RawMessage(`{}`)},
			{ID: "register", Kind: "account_register", Config: json.RawMessage(`{}`)},
		},
	},
	"category": {
		ID: "category", Title: "Category",
		Widgets: []Widget{
			{ID: "flow", Kind: "flow_report", Config: json.RawMessage(`{}`)},
			{ID: "recent", Kind: "transactions", Config: json.RawMessage(`{"form":"preview","limit":8}`)},
		},
	},
	"category_group": {
		ID: "category_group", Title: "Category group",
		Widgets: []Widget{
			{ID: "flow", Kind: "flow_report", Config: json.RawMessage(`{}`)},
			{ID: "recent", Kind: "transactions", Config: json.RawMessage(`{"form":"preview","limit":8}`)},
		},
	},
	"tag": {
		ID: "tag", Title: "Tag",
		Widgets: []Widget{
			{ID: "flow", Kind: "flow_report", Config: json.RawMessage(`{}`)},
			{ID: "recent", Kind: "transactions", Config: json.RawMessage(`{"form":"preview","limit":8}`)},
		},
	},
	"tag_group": {
		ID: "tag_group", Title: "Tag group",
		Widgets: []Widget{
			{ID: "flow", Kind: "flow_report", Config: json.RawMessage(`{}`)},
			{ID: "recent", Kind: "transactions", Config: json.RawMessage(`{"form":"preview","limit":8}`)},
		},
	},
	"member": {
		ID: "member", Title: "Member", PrimaryWidget: new("list"),
		Widgets: []Widget{{ID: "list", Kind: "transactions", Config: json.RawMessage(`{"form":"full"}`)}},
	},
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
