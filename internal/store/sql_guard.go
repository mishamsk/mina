package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"strings"

	"github.com/mishamsk/mina/internal/services/pages"
)

var reportTables = strings.Fields("account category tag member transaction journal_record record_link budget credit_limit_history exchange_rate inflation_index_observation transaction_template transaction_template_record recurring_definition recurring_definition_record")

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

// CheckSQL checks syntax and source permissions without binding to live data.
func (s *PageStore) CheckSQL(ctx context.Context, q string) error {
	_, err := s.checkedReport(ctx, s.db.query(), q)
	return err
}

func (s *PageStore) checkedReport(ctx context.Context, db sqlQueryer, q string) (string, error) {
	tree, err := parseReport(ctx, db, q)
	if err != nil {
		return "", err
	}
	scope := map[string]bool{}
	for _, name := range reportTables {
		scope[name] = true
	}
	if err := checkTree(tree, scope, false); err != nil {
		return "", err
	}
	return s.wrapReport(ctx, db, q, tree)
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

// Walk every child, including expressions inside unused CTEs and table functions.
// DuckDB's JSON stores WITH entries in declaration order.
func checkTree(value any, scope map[string]bool, tableFunction bool) error {
	switch n := value.(type) {
	case []any:
		for _, item := range n {
			if err := checkTree(item, scope, false); err != nil {
				return err
			}
		}
	case sqlNode:
		if ctes, ok := n["cte_map"].(sqlNode); ok {
			entries := ctes["map"].([]any)
			if len(entries) > 0 {
				scope = maps.Clone(scope)
			}
			for _, item := range entries {
				entry := item.(sqlNode)
				if err := checkTree(entry["value"], scope, false); err != nil {
					return err
				}
				name := entry["key"].(string)
				scope[reportName(name)] = true
			}
		}
		kind, _ := n["type"].(string)
		if err := checkConstruct(n, kind, scope, tableFunction); err != nil {
			return err
		}
		for key, child := range n {
			if key == "cte_map" {
				continue
			}
			if err := checkTree(child, scope, kind == "TABLE_FUNCTION" && key == "function"); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkConstruct(n sqlNode, kind string, scope map[string]bool, tableFunction bool) error {
	if n["sample"] != nil || n["qualify"] != nil || n["export_state"] == true || n["columns"] == true {
		return refused("SELECT modifier", kind)
	}
	if name, ok := n["function_name"].(string); ok {
		// DuckDB lowers EXTRACT, TRIM and escaped pattern matches to main-qualified builtins.
		builtin := n["schema"] == "main" && (name == "date_part" || name == "trim" || name == "like_escape" || name == "ilike_escape")
		if n["schema"] != "" && !builtin || n["catalog"] != "" {
			return refused("qualified function", name)
		}
		if tableFunction {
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
			"abs", "round", "count", "count_star", "sum", "avg", "min", "max", "row_number", "rank", "dense_rank", "lag", "lead":
			return nil
		}
		return refused("function", name)
	}
	switch kind {
	case "BASE_TABLE":
		name := n["table_name"].(string)
		if n["catalog_name"] != "" || n["schema_name"] != "" || n["at_clause"] != nil || !scope[reportName(name)] {
			return refused("source", name)
		}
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

// Compare against a store-only template with the checked subtree substituted.
// Byte offsets are the only parser metadata changed by embedding.
func (s *PageStore) wrapReport(ctx context.Context, db sqlQueryer, q string, inner sqlNode) (string, error) {
	sources := make([]string, len(reportTables))
	for i, name := range reportTables {
		sources[i] = fmt.Sprintf(`"%s" AS (SELECT * FROM %s)`, name, s.db.accountingName(name))
	}
	prefix := "WITH " + strings.Join(sources, ",") + " SELECT * FROM (\n"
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
	clearOffsets(expected)
	clearOffsets(actual)
	if !reflect.DeepEqual(actual, expected) {
		return "", pages.QueryError("expected one complete SELECT")
	}
	return final, nil
}

func clearOffsets(value any) {
	switch n := value.(type) {
	case sqlNode:
		delete(n, "query_location")
		for _, v := range n {
			clearOffsets(v)
		}
	case []any:
		for _, v := range n {
			clearOffsets(v)
		}
	}
}
