package store

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/mishamsk/mina/internal/services/pages"
)

type sqlNode = map[string]any

// Parse as data. Even preparing a multi-statement string can execute earlier statements.
func parseReport(ctx context.Context, db sqlQueryer, q string) (sqlNode, error) {
	var raw string
	if err := db.QueryRowContext(ctx, "SELECT json_serialize_sql(CAST(? AS VARCHAR))::VARCHAR", q).Scan(&raw); err != nil {
		return nil, err
	}
	var parsed struct {
		Error      bool
		Position   string
		Statements []sqlNode
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&parsed); err != nil {
		// DuckDB emits bare Infinity for overflowing numeric literals.
		return nil, pages.QueryError("cannot parse SQL; check numeric literals for overflow")
	}
	if parsed.Error || len(parsed.Statements) != 1 {
		msg := "expected one SELECT statement"
		if parsed.Position != "" {
			msg += "; syntax error at position " + parsed.Position
		}
		return nil, pages.QueryError(msg)
	}
	return parsed.Statements[0], nil
}

// CheckSQL checks syntax, source permissions and the page's names without binding to live data.
func (s *PageStore) CheckSQL(ctx context.Context, q string, names pages.SQLNames) (map[string]bool, error) {
	tree, used, err := checkReport(ctx, s.db.query(), q, names)
	if err != nil {
		return nil, err
	}
	_, err = wrapReport(ctx, s.db.query(), "", q, tree)
	return used, err
}

// checkReport returns the query's checked tree and the names it uses.
func checkReport(ctx context.Context, db sqlQueryer, q string, names pages.SQLNames) (sqlNode, map[string]bool, error) {
	tree, err := parseReport(ctx, db, q)
	if err != nil {
		return nil, nil, err
	}
	scope := reportScope{tables: map[string]bool{}, names: names, used: map[string]bool{}}
	for _, name := range slices.Concat(pages.SQLTables, pages.ReservedTables) {
		scope.tables[name] = true
	}
	for id, name := range names {
		if name.Table() {
			scope.tables[id] = true
		}
	}
	return tree, scope.used, checkTree(tree, scope, nil)
}

var simpleName = regexp.MustCompile("^[a-zA-Z_][a-zA-Z_0-9]*$")

func refused(kind, name string) error {
	if simpleName.MatchString(name) {
		kind += " " + name
	}
	return pages.QueryError("unsupported " + kind)
}

// DuckDB folds ASCII letters in identifiers and preserves non-ASCII characters.
func reportName(name string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, name)
}

// reportScope is what one level of a query may read: tables and enclosing CTEs by folded name, and the page's names.
// used collects the tables and $ names of the whole query.
type reportScope struct {
	tables map[string]bool
	names  pages.SQLNames
	used   map[string]bool
}

// Walk every child, including expressions inside unused CTEs and table functions. parent is the enclosing node.
// DuckDB's JSON stores WITH entries in declaration order.
func checkTree(value any, scope reportScope, parent sqlNode) error {
	switch n := value.(type) {
	case []any:
		for _, item := range n {
			if err := checkTree(item, scope, parent); err != nil {
				return err
			}
		}
	case sqlNode:
		if ctes, ok := n["cte_map"].(sqlNode); ok {
			entries := ctes["map"].([]any)
			if len(entries) > 0 {
				scope.tables = maps.Clone(scope.tables)
			}
			for _, item := range entries {
				entry := item.(sqlNode)
				if err := checkTree(entry["value"], scope, nil); err != nil {
					return err
				}
				name := reportName(entry["key"].(string))
				if slices.Contains(pages.ReservedTables, name) {
					return pages.QueryError("CTE " + name + " has the name of a reserved table; rename the CTE")
				}
				if _, declared := scope.names[name]; declared && name != pages.TodayName {
					return pages.QueryError("CTE " + name + " has the name of a page variable; rename the CTE")
				}
				scope.tables[name] = true
			}
		}
		kind, _ := n["type"].(string)
		if err := checkConstruct(n, kind, scope, parent); err != nil {
			return err
		}
		for key, child := range n {
			if key == "cte_map" {
				continue
			}
			if err := checkTree(child, scope, n); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkConstruct(n sqlNode, kind string, scope reportScope, parent sqlNode) error {
	if n["sample"] != nil || n["qualify"] != nil || n["export_state"] == true || n["columns"] == true {
		return refused("SELECT modifier", kind)
	}
	if name, ok := n["function_name"].(string); ok {
		// DuckDB lowers EXTRACT, TRIM and escaped pattern matches to main-qualified builtins.
		builtin := n["schema"] == "main" && (name == "date_part" || name == "trim" || name == "like_escape" || name == "ilike_escape")
		if n["schema"] != "" && !builtin || n["catalog"] != "" {
			return refused("qualified function", name)
		}
		if parent["type"] == "TABLE_FUNCTION" {
			switch name {
			case "generate_series", "range", "unnest":
				return nil
			}
			return refused("table function", name)
		}
		switch name {
		case "+", "-", "*", "/", "//", "%", "~~", "!~~", "~~*", "!~~*", "like_escape", "ilike_escape", "||",
			"coalesce", "nullif", "lower", "upper", "trim", "length", "substr", "starts_with", "split_part",
			"current_date", "date_trunc", "date_part", "year", "month", "day", "strftime", "list_contains",
			"to_years", "to_quarters", "to_months", "to_weeks", "to_days", "to_hours", "to_minutes", "to_seconds", "to_milliseconds", "to_microseconds", "trunc",
			"abs", "round", "count", "count_star", "sum", "avg", "min", "max", "row_number", "rank", "dense_rank", "lag", "lead",
			"string_agg", "greatest", "least", "date_diff":
			return nil
		case "median", "quantile_cont":
			orders, _ := n["order_bys"].(sqlNode)
			if sorted, _ := orders["orders"].([]any); n["class"] != "FUNCTION" || n["filter"] != nil || n["distinct"] == true || len(sorted) > 0 {
				return pages.QueryError(name + " takes no OVER, FILTER, DISTINCT or ORDER BY; pick its rows in a subquery")
			}
			return nil
		}
		return refused("function", name)
	}
	switch kind {
	case "BASE_TABLE":
		name := n["table_name"].(string)
		if n["catalog_name"] != "" || n["schema_name"] != "" || n["at_clause"] != nil {
			return refused("source", name)
		}
		folded := reportName(name)
		if !scope.tables[folded] {
			if _, declared := scope.names[folded]; declared {
				return pages.QueryError(folded + " is not a table; read it as $" + folded)
			}
			return refused("source", name)
		}
		scope.used[folded] = true
	case "VALUE_PARAMETER":
		id := n["identifier"].(string)
		scope.used[id] = true
		return checkParameter(id, scope.names, parent)
	case "STRUCT_EXTRACT", "ARRAY_EXTRACT":
		if child, ok := n["children"].([]any)[0].(sqlNode); ok && child["type"] == "VALUE_PARAMETER" {
			return pages.QueryError("a $ name has no fields or elements; read a figure from the table of its variable and a list with list_contains or unnest")
		}
		return refused("SQL construct", kind)
	case "COLUMN_REF":
		names := n["column_names"].([]any)
		if len(names) == 1 {
			switch strings.ToLower(names[0].(string)) {
			case "current_user", "current_role", "session_user", "current_catalog", "current_schema", "user", "current_time", "current_timestamp", "localtime", "localtimestamp":
				return refused("session expression", names[0].(string))
			}
		}
	case "OPERATOR_CAST":
		target := n["cast_type"].(sqlNode)["id"].(string)
		switch target {
		case "VARCHAR", "BOOLEAN", "TINYINT", "SMALLINT", "INTEGER", "BIGINT", "HUGEINT", "DECIMAL", "DOUBLE", "FLOAT", "DATE", "TIMESTAMP", "TIMESTAMP WITH TIME ZONE", "INTERVAL":
		default:
			return refused("cast", target)
		}
	case "", "SELECT_NODE", "SET_OPERATION_NODE", "JOIN", "EMPTY", "TABLE_FUNCTION", "SUBQUERY", "STAR", "VALUE_CONSTANT",
		"ORDER_DEFAULT", "ASCENDING", "DESCENDING", "DECIMAL_TYPE_INFO", "DISTINCT_MODIFIER", "ORDER_MODIFIER", "LIMIT_MODIFIER", "CASE_EXPR", "COMPARE_BETWEEN", "COMPARE_NOT_BETWEEN",
		"CONJUNCTION_AND", "CONJUNCTION_OR", "OPERATOR_NOT", "OPERATOR_COALESCE", "OPERATOR_IS_NULL", "OPERATOR_IS_NOT_NULL", "COMPARE_IN", "COMPARE_NOT_IN",
		"COMPARE_EQUAL", "COMPARE_NOTEQUAL", "COMPARE_LESSTHAN", "COMPARE_GREATERTHAN", "COMPARE_LESSTHANOREQUALTO", "COMPARE_GREATERTHANOREQUALTO", "COMPARE_DISTINCT_FROM", "COMPARE_NOT_DISTINCT_FROM":
	default:
		return refused("SQL construct", kind)
	}
	return nil
}

var positional = regexp.MustCompile("^[0-9]+$")

// checkParameter admits today and the page's values and lists by their exact name. The driver would bind any other name
// by position, and an uncast decimal, which it carries as text, would compute wrong numbers. One value never stands where
// a list is read.
func checkParameter(id string, names pages.SQLNames, parent sqlNode) error {
	name, ok := names[id]
	switch {
	case positional.MatchString(id):
		return pages.QueryError("unsupported positional parameter; name a page variable as $name")
	case !ok && simpleName.MatchString(id):
		return pages.QueryError("$" + id + " is not a variable of the page")
	case !ok:
		return pages.QueryError("unknown $ name; page SQL reads $today and the page's variables")
	case name.Table():
		return pages.QueryError("$" + id + " is a table; read it by its name, " + id)
	case !name.List && readsList(parent, id):
		return pages.QueryError("$" + id + " is one value; unnest and list_contains read a list")
	case name.Type == pages.ValueDecimal && !castsToDecimal(parent):
		return pages.QueryError("$" + id + " is a decimal; write it as CAST($" + id + " AS DECIMAL(18,8))")
	}
	return nil
}

// readsList reports a call that takes the parameter id as its list.
func readsList(call sqlNode, id string) bool {
	arguments, _ := call["children"].([]any)
	return (call["function_name"] == "unnest" || call["function_name"] == "list_contains") &&
		len(arguments) > 0 && arguments[0].(sqlNode)["identifier"] == id
}

func castsToDecimal(n sqlNode) bool {
	if n["type"] != "OPERATOR_CAST" {
		return false
	}
	target := n["cast_type"].(sqlNode)
	info, ok := target["type_info"].(sqlNode)
	return ok && target["id"] == "DECIMAL" && info["width"] == json.Number("18") && info["scale"] == json.Number("8")
}

// wrapReport embeds a checked query after its WITH entries, none when it will not run. It compares the result against a
// store-only template with the checked subtree substituted. Byte offsets and the statement's parameter list are the only
// parser metadata changed by embedding.
func wrapReport(ctx context.Context, db sqlQueryer, sources string, q string, inner sqlNode) (string, error) {
	prefix := sources + "SELECT * FROM (\n"
	suffix := "\n) AS report"
	expected, err := parseReport(ctx, db, prefix+"SELECT 1"+suffix)
	if err != nil {
		return "", err
	}
	expected["node"].(sqlNode)["from_table"].(sqlNode)["subquery"] = inner
	final := prefix + strings.TrimSuffix(strings.TrimSpace(q), ";") + suffix
	actual, err := parseReport(ctx, db, final)
	if err != nil {
		// Only the original parse has positions in the authored text.
		var issue pages.QueryError
		if errors.As(err, &issue) {
			return "", pages.QueryError("expected one SELECT with at most one final semicolon followed only by whitespace")
		}
		return "", err
	}
	clearPlacement(expected)
	clearPlacement(actual)
	if !reflect.DeepEqual(actual, expected) {
		return "", pages.QueryError("expected one complete SELECT")
	}
	return final, nil
}

func clearPlacement(value any) {
	switch n := value.(type) {
	case sqlNode:
		delete(n, "query_location")
		delete(n, "named_param_map")
		for _, v := range n {
			clearPlacement(v)
		}
	case []any:
		for _, v := range n {
			clearPlacement(v)
		}
	}
}
