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

// builtinDefinitions holds Mina's default definition of each catalogued built-in page. A reserved ID without a
// default is not served or stored yet.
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
