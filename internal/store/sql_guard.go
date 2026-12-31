package store

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/mishamsk/mina/internal/services/pages"
)

type sqlNode = map[string]any

// printedSchema is the accounting schema's name in the DDL Mina prints. A database may hold it under another name.
const printedSchema = "mina"

// refusedFunctions read or list files, run SQL given as text, change DuckDB's own state, or return secrets, which the
// settings may hold: httpfs copies cloud credentials from the environment into them. DuckDB's function categories do not
// tell these apart.
var refusedFunctions = regexp.MustCompile(`(?i)^(read_.+|parquet_.+|arrow_.+|seq_scan|glob|sniff_csv|sql_auto_complete` +
	`|query|query_table|histogram_values|json_execute_serialized_sql|json_serialize_plan` +
	`|duckdb_secrets|which_secret|duckdb_settings|current_setting` +
	`|(force_)?checkpoint|(enable|disable)_.+|truncate_duckdb_logs|write_log|setseed)$`)

// CheckSQL checks a query without binding it to live data and returns the page's names it uses.
func (s *PageStore) CheckSQL(ctx context.Context, q string, names pages.SQLNames) (map[string]bool, error) {
	_, used, err := s.checkReport(ctx, s.db.query(), q, names)
	return used, err
}

// checkReport parses q as data, because even preparing a text of several statements runs all but the last. It returns
// the one SELECT, ready to run, and the names it uses, records and cpi included.
func (s *PageStore) checkReport(ctx context.Context, db sqlQueryer, q string, names pages.SQLNames) (sqlNode, map[string]bool, error) {
	var raw string
	if err := db.QueryRowContext(ctx, "SELECT CAST(json_serialize_sql(CAST(? AS VARCHAR)) AS VARCHAR)", q).Scan(&raw); err != nil {
		return nil, nil, err
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var tree sqlNode
	if err := decoder.Decode(&tree); err != nil {
		// DuckDB emits bare Infinity for overflowing numeric literals.
		return nil, nil, pages.QueryError("cannot parse SQL; check numeric literals for overflow")
	}
	if statements, _ := tree["statements"].([]any); len(statements) != 1 {
		message := "expected one SELECT statement"
		if position, ok := tree["position"].(string); ok {
			message += "; syntax error at position " + position
		}
		return nil, nil, pages.QueryError(message)
	}
	check := reportCheck{location: s.db.location, names: names, used: map[string]bool{}}
	return tree, check.used, check.walk(tree, nil)
}

type reportCheck struct {
	location AccountingLocation
	names    pages.SQLNames
	used     map[string]bool
}

// walk checks every node, gives each $name its declared type and points the printed schema at the real one. ctes are the
// WITH names in scope, which must be the ones DuckDB sees: it opens a dotted name it does not know as a file.
func (c reportCheck) walk(value any, ctes []string) error {
	switch n := value.(type) {
	case []any:
		for index, item := range n {
			if err := c.walk(item, ctes); err != nil {
				return err
			}
			n[index] = c.typed(item)
		}
	case sqlNode:
		if with, ok := n["cte_map"].(sqlNode); ok {
			// Entries come in the order they are declared, and each sees those before it.
			for _, item := range with["map"].([]any) {
				entry := item.(sqlNode)
				if err := c.walk(entry["value"], ctes); err != nil {
					return err
				}
				ctes = append(ctes[:len(ctes):len(ctes)], foldName(entry["key"].(string)))
			}
		}
		if err := c.node(n, ctes); err != nil {
			return err
		}
		for key, child := range n {
			if key == "cte_map" {
				continue
			}
			scope := ctes
			if key == "right" && n["type"] == "RECURSIVE_CTE_NODE" {
				// Only the recursive half reads its own name.
				scope = append(ctes[:len(ctes):len(ctes)], foldName(n["cte_name"].(string)))
			}
			if err := c.walk(child, scope); err != nil {
				return err
			}
			n[key] = c.typed(child)
		}
	}
	return nil
}

func (c reportCheck) node(n sqlNode, ctes []string) error {
	name, called := n["function_name"].(string)
	if from, ok := n["function"].(sqlNode); ok && from["function_name"] == "histogram" {
		// Only FROM histogram(...) names its table as text; the aggregate is harmless.
		name, called = "histogram_values", true
	}
	if called && refusedFunctions.MatchString(name) {
		return pages.QueryError("function " + name + " is not available: page SQL reads no files or settings, runs no other SQL and changes no state")
	}
	switch n["type"] {
	case "BASE_TABLE":
		// A bare name is a WITH name, else one of the page's tables, else a table of the schema.
		table := foldName(n["table_name"].(string))
		bare := n["schema_name"] == "" && n["catalog_name"] == ""
		name, declared := c.names[table]
		switch {
		case bare && slices.Contains(ctes, table):
		case strings.EqualFold(n["schema_name"].(string), printedSchema) && n["catalog_name"] == "":
			n["catalog_name"], n["schema_name"] = c.location.database, c.location.schema
		case !bare || strings.Contains(table, ".") || table == "pg_settings":
			return pages.QueryError("page SQL reads the tables of the accounting schema and the page, never files, settings or other databases")
		case !declared || name.Table():
			c.used[table] = true
		}
	case "UNBOUND_TYPE_INFO":
		if schema, _ := n["schema"].(string); strings.EqualFold(schema, printedSchema) {
			n["catalog"], n["schema"] = c.location.database, c.location.schema
		}
	case "COLUMN_REF":
		if path := n["column_names"].([]any); len(path) > 2 && strings.EqualFold(path[0].(string), printedSchema) {
			path[0] = c.location.schema
		}
	case "VALUE_PARAMETER":
		// The driver binds a name it does not know by position, so it would read another value.
		id := n["identifier"].(string)
		if name, ok := c.names[id]; !ok || name.Table() {
			return pages.QueryError(fmt.Sprintf("%q is not a value or list of the page", "$"+id))
		}
		c.used[id] = true
	}
	return nil
}

// typed casts a $name to its declared type, without which DuckDB would guess one, and leaves any other node alone.
func (c reportCheck) typed(value any) any {
	n, _ := value.(sqlNode)
	if n["type"] != "VALUE_PARAMETER" {
		return value
	}
	name := c.names[n["identifier"].(string)]
	target := sqlNode{"id": valueTypes[name.Type], "type_info": nil}
	if name.Type == pages.ValueDecimal {
		target = sqlNode{"id": "DECIMAL", "type_info": sqlNode{"type": "DECIMAL_TYPE_INFO", "width": 38, "scale": 8}}
	}
	if name.List {
		target = sqlNode{"id": "LIST", "type_info": sqlNode{"type": "LIST_TYPE_INFO", "child_type": target}}
	}
	return sqlNode{"class": "CAST", "type": "OPERATOR_CAST", "alias": n["alias"], "child": n, "cast_type": target, "try_cast": false}
}

// foldName gives names that DuckDB takes for the same one the same text. It ignores the case of ASCII letters only.
func foldName(name string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, name)
}
