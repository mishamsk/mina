package runtime_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func previewSQL(t *testing.T, client *apptest.Client, query string) *httpclient.PreviewSQLWidgetResponse {
	t.Helper()
	response, err := client.REST().PreviewSQLWidgetWithResponse(context.Background(), httpclient.SQLWidgetPreview{Query: query, Display: "table"})
	requireNoTransportError(t, "preview "+query, err)
	return response
}

// sqlRows renders a result as cells joined by a space and rows joined by a slash, with NULL for a missing cell.
func sqlRows(rows [][]*string) string {
	rendered := make([]string, len(rows))
	for i, row := range rows {
		cells := make([]string, len(row))
		for j, cell := range row {
			cells[j] = "NULL"
			if cell != nil {
				cells[j] = *cell
			}
		}
		rendered[i] = strings.Join(cells, " ")
	}
	return strings.Join(rendered, " / ")
}

func requireSQLRows(t *testing.T, client *apptest.Client, query string, want string) {
	t.Helper()
	response := previewSQL(t, client, query)
	if response.StatusCode() != http.StatusOK {
		t.Errorf("%s: %s", query, response.Body)
		return
	}
	if got := sqlRows(response.JSON200.Rows); got != want {
		t.Errorf("%s = %q, want %q", query, got, want)
	}
}

func requireSQLRefusal(t *testing.T, client *apptest.Client, query string, want string) {
	t.Helper()
	response := previewSQL(t, client, query)
	if response.StatusCode() != http.StatusBadRequest || response.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest ||
		!strings.HasPrefix(response.JSON400.Error.Message, "query: ") || !strings.Contains(response.JSON400.Error.Message, want) {
		t.Errorf("%s: status %d %s, want refusal %q", query, response.StatusCode(), response.Body, want)
	}
}

// DuckDB writes a checked query out again before it runs, so each construct must come through unchanged.
func TestPageSQLRunsEachConstruct(t *testing.T) {
	client := newSharedClient(t)
	client.Scenario().Category("Food:Groceries")
	client.Scenario().Category("Food:Restaurants")
	for _, tc := range []struct{ query, want string }{
		{"SELECT DISTINCT split_part(fqn, ':', 1) FROM category", "Food"},
		{"SELECT DISTINCT ON (x % 2) x % 2, x FROM range(4) t(x) ORDER BY x % 2, x DESC", "0 2 / 1 3"},
		{"FROM category SELECT fqn ORDER BY fqn LIMIT 1 OFFSET 1", "Food:Restaurants"},
		{"SELECT nullif(x, 0) AS y FROM range(3) t(x) ORDER BY y ASC NULLS LAST", "1 / 2 / NULL"},
		{"SELECT CASE WHEN x > 1 THEN 'more' ELSE 'one' END, CASE x WHEN 1 THEN 'yes' END FROM range(1, 3) t(x) ORDER BY x", "one yes / more NULL"},
		{"SELECT x FROM range(6) t(x) WHERE x BETWEEN 1 AND 4 AND x NOT BETWEEN 2 AND 3 OR NOT x < 5 ORDER BY x", "1 / 4 / 5"},
		{"SELECT 1 IN (1, 2), 3 NOT IN (1, 2), 1 = 1, 1 <> 1, 1 < 2, 1 <= 1, 2 > 1, 2 >= 3", "true true true false true true true false"},
		{"SELECT NULL IS NULL, 1 IS NOT NULL, NULL IS DISTINCT FROM 1, NULL IS NOT DISTINCT FROM NULL", "true true true true"},
		{"SELECT sum(x) FILTER (WHERE x > 1), count(DISTINCT x % 2) FROM range(4) t(x)", "5 2"},
		{"SELECT x % 2, count(*) FROM range(3) t(x) GROUP BY 1 HAVING count(*) > 1", "0 2"},
		{"SELECT x, sum(x) OVER (ORDER BY x ROWS BETWEEN 1 PRECEDING AND CURRENT ROW) FROM range(3) t(x) ORDER BY x", "0 0 / 1 1 / 2 3"},
		{"SELECT a.x, b.x FROM range(2) a(x) LEFT JOIN range(1) b(x) ON a.x = b.x ORDER BY 1", "0 0 / 1 NULL"},
		{"SELECT x FROM range(2) a(x) JOIN range(1, 3) b(x) USING (x)", "1"},
		{"SELECT count(*) FROM range(2) a CROSS JOIN range(3) b", "6"},
		{"SELECT x FROM range(2) a(x) FULL JOIN range(1, 3) b(x) USING (x) ORDER BY x", "0 / 1 / 2"},
		{"SELECT 1 UNION SELECT 1", "1"},
		{"SELECT x FROM (SELECT 1 AS x UNION ALL SELECT 1) ORDER BY x", "1 / 1"},
		{"SELECT x FROM range(3) t(x) EXCEPT SELECT 1 EXCEPT SELECT 2", "0"},
		{"SELECT x FROM range(3) t(x) INTERSECT SELECT 2", "2"},
		{"SELECT (SELECT max(x) FROM range(3) t(x)), EXISTS (SELECT 1 FROM range(0)), 1 IN (SELECT x FROM range(2) t(x))", "2 false true"},
		{"SELECT x FROM range(3) t(x) WHERE EXISTS (SELECT 1 FROM range(2, 9) u(y) WHERE y = x)", "2"},
		{"SELECT CAST(1 AS VARCHAR), CAST('true' AS BOOLEAN), 1::TINYINT, 1::SMALLINT, 1::INTEGER, 1::BIGINT, 1::HUGEINT, '1.5'::DECIMAL(4,2), '2026-05-31'::DATE", "1 true 1 1 1 1 1 1.50000000 2026-05-31"},
		{"SELECT CAST(1.5::DOUBLE + 1.5::FLOAT AS DECIMAL(18,8)), CAST(TIMESTAMP '2026-05-31 01:00:00' + INTERVAL '1' DAY AS DATE), '2026-05-31 00:00:00+00'::TIMESTAMPTZ", "3.00000000 2026-06-01 2026-05-31T00:00:00Z"},
		{"SELECT category.* FROM category WHERE false", ""},
		{"SELECT \"fqn\" FROM \"category\" ORDER BY 1; ", "Food:Groceries / Food:Restaurants"},
		{"SELECT /* inner */ 1 -- note", "1"},
	} {
		requireSQLRows(t, client, tc.query, tc.want)
	}
}

func TestPageSQLReadsTheWholeSchema(t *testing.T) {
	client := newSharedClient(t)
	client.Scenario().Category("Food:Groceries")
	for _, tc := range []struct{ query, want string }{
		{"SELECT json_extract_string(value, '$.currency') FROM household_config WHERE section = 'missing'", ""},
		{"SELECT operation_id, count(*) FROM api_audit_entry WHERE regexp_matches(operation_id, '^create') GROUP BY ALL", "createCategory 1"},
		{"SELECT mina.category.fqn, economic_intent = 'EXPENSE'::mina.category_economic_intent FROM mina.category", "Food:Groceries true"},
		{"WITH category AS (SELECT 'Mine' AS fqn) SELECT m.fqn, c.fqn FROM mina.category m, category c", "Food:Groceries Mine"},
		{"SELECT count(*) FROM (DESCRIBE page)", "2"},
	} {
		requireSQLRows(t, client, tc.query, tc.want)
	}
}

func TestPageSQLShowsEveryResultType(t *testing.T) {
	client := newSharedClient(t)
	for _, tc := range []struct{ query, types, want string }{
		{"SELECT 2 / 3, avg(x), quantile_cont(x, 1.0 / 3), sum(x) * 0.123456789, sum(x) FROM range(1, 5) t(x)", "decimal decimal decimal decimal integer", "0.66666667 2.50000000 2.00000000 1.23456789 10"},
		{"SELECT date_trunc('month', DATE '2026-05-31'), DATE '2026-05-31' + INTERVAL 1 DAY, DATE '2026-05-31' + INTERVAL 90 MINUTE", "date date text", "2026-05-01 2026-06-01 2026-05-31 01:30:00"},
		{"SELECT '2026-05-31'::TIMESTAMP_S, '2026-05-31'::TIMESTAMP_MS, '2026-05-31 01:30:00'::TIMESTAMP_NS", "date date text", "2026-05-31 2026-05-31 2026-05-31 01:30:00"},
		{"SELECT 1 / 0, 0 / 0, CAST(10000000000 AS DECIMAL(38,8)), 9223372036854775808::HUGEINT", "decimal decimal decimal integer", "NULL NULL NULL NULL"},
		{"SELECT ['Rent', 'Power'], '{\"b\": 1}'::JSON, INTERVAL 1 MONTH, 7::UTINYINT", "text text text integer", `[Rent, Power] {"b": 1} 1 month 7`},
	} {
		response := previewSQL(t, client, tc.query)
		requireClientResponse(t, tc.query, nil, response.StatusCode(), http.StatusOK, response.Body)
		types := make([]string, len(response.JSON200.Columns))
		for index, column := range response.JSON200.Columns {
			types[index] = string(column.Type)
		}
		if got := sqlRows(response.JSON200.Rows); got != tc.want || strings.Join(types, " ") != tc.types {
			t.Errorf("%s = %q of types %v, want %q of %s", tc.query, got, types, tc.want, tc.types)
		}
	}
}

func TestPageSQLScopesCTEs(t *testing.T) {
	client := newSharedClient(t)
	client.Scenario().Category("Food:Groceries")
	for _, tc := range []struct{ query, want string }{
		{"WITH a AS (SELECT 1 AS x), b AS (SELECT x + 1 AS x FROM a) SELECT a.x, b.x FROM a, b", "1 2"},
		{"WITH a AS (SELECT 1 AS x) SELECT (WITH a AS (SELECT 2 AS x) SELECT x FROM a), x FROM a", "2 1"},
		{"WITH RECURSIVE a AS (SELECT 1 AS x UNION ALL SELECT x + 1 FROM a WHERE x < 3) SELECT x FROM a", "1 / 2 / 3"},
		{"WITH category AS (SELECT fqn || '!' AS fqn FROM category) SELECT fqn FROM category", "Food:Groceries!"},
		{"SELECT fqn, (WITH category AS (SELECT 7 AS x) SELECT x FROM category) FROM category", "Food:Groceries 7"},
		{"WITH Records AS (SELECT 1 AS n) SELECT n, (WITH records AS (SELECT 2 AS n) SELECT n FROM records) FROM records", "1 2"},
		{"WITH cpi AS (SELECT count(*) AS n FROM cpi) SELECT n FROM cpi", "0"},
		{`WITH "U.S. spending" AS (SELECT 7 AS n) SELECT n FROM "u.s. spending"`, "7"},
	} {
		requireSQLRows(t, client, tc.query, tc.want)
	}
}

func TestPageSQLRefusals(t *testing.T) {
	client := newSharedClient(t)
	for _, tc := range []struct{ query, want string }{
		{"DELETE FROM category", "expected one SELECT statement"},
		{"ATTACH 'other.duckdb'", "expected one SELECT statement"},
		{"SELECT 1; SELECT 2", "expected one SELECT statement"},
		{"SELECT 1 FROM", "syntax error at position"},
		{"SELECT 1e400", "overflow"},
		{"SELECT * FROM 'file.csv'", "never files"},
		{"SELECT * FROM (SUMMARIZE file.csv)", "never files"},
		{`WITH RECURSIVE "file.csv" AS (SELECT a FROM "file.csv" UNION ALL SELECT a FROM "file.csv") SELECT 1`, "never files"},
		{"SELECT * FROM other.main.account", "never files"},
		{"SELECT * FROM pg_settings", "never files, settings"},
		{"WITH a AS (SELECT * FROM read_csv('file.csv')) SELECT 1", "function read_csv is not available"},
		{"SELECT * FROM query('SELECT 1')", "function query is not available"},
		{"SELECT * FROM histogram('file.csv', a)", "function histogram_values is not available"},
		{"SELECT nextval('primary_key_gen_seq')", "query"},
		{"SELECT $missing", `"$missing" is not a value or list of the page`},
		{"SELECT ?", `"$1" is not a value or list of the page`},
		{"SELECT nothing FROM account", "Check column nothing"},
		{"SELECT date_format(created_at) FROM account", "DuckDB has no function date_format"},
		{"SELECT * FROM transactions", "Check table transactions"},
	} {
		requireSQLRefusal(t, client, tc.query, tc.want)
	}
}
