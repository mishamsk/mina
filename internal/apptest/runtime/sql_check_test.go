package runtime_test

import (
	"context"
	"fmt"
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

func TestSQLCheckAdmitsEachFunction(t *testing.T) {
	client := newSharedClient(t)
	for _, tc := range []struct{ query, want string }{
		{"SELECT 7 + 2, 7 - 2, 7 * 2, CAST(7 / 2 AS DECIMAL(18,8)), 7 // 2, 7 % 2, -7", "9 5 14 3.50000000 3 1 -7"},
		{"SELECT 'a' || 'b', lower('Ab'), upper('Ab'), trim(' ab '), trim(BOTH 'x' FROM 'xabx'), length('abc')", "ab ab AB ab ab 3"},
		{"SELECT substr('abcd', 2, 2), starts_with('abc', 'ab'), split_part('a:b:c', ':', 2)", "bc true b"},
		{"SELECT 'ab' LIKE 'a%', 'ab' NOT LIKE 'a%', 'AB' ILIKE 'a%', 'AB' NOT ILIKE 'a%'", "true false true false"},
		{"SELECT 'a_b' LIKE 'a!_b' ESCAPE '!', 'A_b' ILIKE 'a!_b' ESCAPE '!'", "true true"},
		{"SELECT coalesce(NULL, 2), nullif(2, 2)", "2 NULL"},
		{"SELECT abs(-2), round(2.345, 2), trunc(2.9)", "2 2.35000000 2.00000000"},
		{"SELECT current_date = current_date", "true"},
		{"SELECT CAST(date_trunc('year', DATE '2026-05-31') AS DATE), date_part('month', DATE '2026-05-31'), extract(day FROM DATE '2026-05-31')", "2026-01-01 5 31"},
		{"SELECT year(DATE '2026-05-31'), month(DATE '2026-05-31'), day(DATE '2026-05-31'), strftime(DATE '2026-05-31', '%Y-%m')", "2026 5 31 2026-05"},
		{"SELECT CAST(DATE '2026-01-31' + to_years(1) + to_quarters(1) + to_months(1) + to_weeks(1) + to_days(1) AS DATE)", "2027-06-07"},
		{"SELECT CAST(DATE '2026-01-31' + to_hours(1) + to_minutes(60) + to_seconds(3600) + to_milliseconds(1000) + to_microseconds(1000000) AS DATE)", "2026-01-31"},
		{"SELECT count(*), count(x), sum(x), CAST(avg(x) AS DECIMAL(18,8)), min(x), max(x) FROM (SELECT nullif(i, 0) AS x FROM range(3) r(i))", "3 2 3 1.50000000 1 2"},
		{"SELECT x, row_number() OVER w, rank() OVER w, dense_rank() OVER w, lag(x) OVER w, lead(x) OVER w FROM (SELECT 1 AS x UNION ALL SELECT 1 UNION ALL SELECT 3) WINDOW w AS (ORDER BY x) ORDER BY 1, 2", "1 1 1 1 NULL 1 / 1 2 1 1 1 3 / 3 3 3 2 1 NULL"},
		{"SELECT list_contains(tag_ids, 1) FROM journal_record", ""},
		{"SELECT x FROM range(3) t(x) ORDER BY x", "0 / 1 / 2"},
		{"SELECT CAST(d AS DATE) FROM generate_series(DATE '2026-01-31', DATE '2026-03-01', INTERVAL 1 MONTH) t(d) ORDER BY d", "2026-01-31 / 2026-02-28"},
		{"SELECT count(*) FROM journal_record, unnest(tag_ids) t(tag_id)", "0"},
	} {
		requireSQLRows(t, client, tc.query, tc.want)
	}
}

func TestSQLCheckAdmitsEachConstruct(t *testing.T) {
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
	// Every accounting table is readable by its bare name.
	for _, table := range strings.Fields(`account category tag member "transaction" journal_record record_link budget credit_limit_history exchange_rate inflation_index_observation transaction_template transaction_template_record recurring_definition recurring_definition_record`) {
		requireSQLRows(t, client, fmt.Sprintf("SELECT count(*) >= 0 FROM %s", table), "true")
	}
}

func TestSQLCheckScopesCTEs(t *testing.T) {
	client := newSharedClient(t)
	client.Scenario().Category("Food:Groceries")
	for _, tc := range []struct{ query, want string }{
		{"WITH a AS (SELECT 1 AS x), b AS (SELECT x + 1 AS x FROM a) SELECT a.x, b.x FROM a, b", "1 2"},
		{"WITH a AS (SELECT 1 AS x) SELECT (WITH a AS (SELECT 2 AS x) SELECT x FROM a), x FROM a", "2 1"},
		{"WITH Totals AS (SELECT 3 AS x) SELECT x FROM totals", "3"},
		{"SELECT x FROM (WITH a AS (SELECT 4 AS x) SELECT x FROM a)", "4"},
		{"WITH a(renamed) AS (SELECT 5) SELECT renamed FROM a", "5"},
		{"WITH a AS MATERIALIZED (SELECT 6 AS x) SELECT x FROM a", "6"},
		// A CTE may take an accounting table's name and still read that table in its own body.
		{"WITH category AS (SELECT 'Mine' AS fqn) SELECT fqn FROM category", "Mine"},
		{"WITH category AS (SELECT fqn || '!' AS fqn FROM category) SELECT fqn FROM category", "Food:Groceries!"},
		{"SELECT fqn, (WITH category AS (SELECT 7 AS x) SELECT x FROM category) FROM category", "Food:Groceries 7"},
	} {
		requireSQLRows(t, client, tc.query, tc.want)
	}
	for _, tc := range []struct{ query, want string }{
		{"SELECT * FROM (WITH a AS (SELECT 1) SELECT * FROM a), a", "unsupported source a"},
		{"WITH b AS (SELECT * FROM a), a AS (SELECT 1) SELECT * FROM b", "unsupported source a"},
		{"WITH a AS (SELECT * FROM page) SELECT 1", "unsupported source page"},
		{"WITH a AS (SELECT version()) SELECT 1", "unsupported function version"},
		{"WITH a AS (SELECT * FROM read_csv('file.csv')) SELECT 1", "unsupported table function read_csv"},
		{"SELECT (WITH a AS (SELECT * FROM page) SELECT 1)", "unsupported source page"},
		{"WITH RECURSIVE a AS (SELECT 1 AS x UNION ALL SELECT x + 1 FROM a WHERE x < 3) SELECT x FROM a", "unsupported"},
	} {
		requireSQLRefusal(t, client, tc.query, tc.want)
	}
}

func TestSQLCheckRefusals(t *testing.T) {
	client := newSharedClient(t)
	for _, tc := range []struct{ query, want string }{
		// Statements.
		{"DELETE FROM category", "expected one SELECT statement"},
		{"INSERT INTO tag (fqn) VALUES ('Mine')", "expected one SELECT statement"},
		{"CREATE TABLE mine AS SELECT 1", "expected one SELECT statement"},
		{"ATTACH 'other.duckdb'", "expected one SELECT statement"},
		{"SET threads = 1", "expected one SELECT statement"},
		{"SELECT 1; SELECT 2", "expected one SELECT statement"},
		{"SELECT 1;;", "query"},
		{"SELECT 1; -- note", "final semicolon"},
		{"SELECT 1 FROM", "syntax error at position"},
		{"SELECT 1) UNION ALL (SELECT 2", "query"},
		{"SELECT 1e400", "overflow"},
		// Sources.
		{"SELECT * FROM page", "unsupported source page"},
		{"SELECT * FROM api_audit_entry", "unsupported source api_audit_entry"},
		{"SELECT * FROM information_schema.tables", "unsupported source tables"},
		{"SELECT * FROM main.account", "unsupported source account"},
		{"SELECT * FROM 'file.csv'", "unsupported source"},
		{"SELECT * FROM account AT (VERSION => 1)", "unsupported"},
		// Functions.
		{"SELECT version()", "unsupported function version"},
		{"SELECT random()", "unsupported function random"},
		{"SELECT nextval('mine')", "unsupported function nextval"},
		{"SELECT main.lower('A')", "unsupported qualified function lower"},
		{"SELECT regexp_matches('a', 'a')", "unsupported function regexp_matches"},
		{"SELECT sum(getenv('HOME')::INTEGER)", "unsupported function getenv"},
		{"SELECT * FROM read_csv('file.csv')", "unsupported table function read_csv"},
		{"SELECT * FROM duckdb_settings()", "unsupported table function duckdb_settings"},
		{"SELECT * FROM range(current_setting('threads')::INTEGER)", "unsupported function current_setting"},
		{"SELECT range(3)", "unsupported function range"},
		{"SELECT first_value(x) OVER (ORDER BY x) FROM range(3) t(x)", "unsupported"},
		{"SELECT * FROM lower('A')", "unsupported table function lower"},
		// Session state.
		{"SELECT current_user", "unsupported"},
		{"SELECT current_timestamp", "unsupported"},
		{"SELECT current_schema", "unsupported"},
		// Parameters.
		{"SELECT ?", "query"},
		{"SELECT $1", "query"},
		{"SELECT $missing", "query"},
		{"SELECT * FROM range($missing)", "query"},
		{"WITH unused AS (SELECT $missing) SELECT 1", "query"},
		{"SELECT ?, $missing", "query"},
		// Constructs.
		{"SELECT * FROM account USING SAMPLE 1", "unsupported SELECT modifier"},
		{"SELECT x FROM range(3) t(x) QUALIFY row_number() OVER () = 1", "unsupported SELECT modifier"},
		{"SELECT COLUMNS(*) FROM account", "unsupported SELECT modifier"},
		{"SELECT [1, 2]", "unsupported"},
		{"SELECT {'a': 1}", "unsupported"},
		{"SELECT x -> x + 1", "unsupported"},
		{"SELECT tag_ids[1] FROM journal_record", "unsupported"},
		{"SELECT '{}'::JSON", "unsupported cast"},
		{"SELECT 'a'::BLOB", "unsupported cast"},
		{"SELECT CAST([1] AS INTEGER[])", "unsupported"},
		{"SELECT * FROM (PIVOT account ON account_type USING count(*))", "expected one SELECT statement"},
		{"SELECT x FROM (VALUES (1), (2)) t(x)", "unsupported SQL construct EXPRESSION_LIST"},
		{"SELECT fqn FROM category ORDER BY ALL", "unsupported SELECT modifier"},
		// Results.
		{"SELECT 1.0 / 2", "column 1 has unsupported type"},
		{"SELECT 1, tag_ids FROM journal_record", "column 2 has unsupported type"},
		{"SELECT 9223372036854775808::HUGEINT", "column 1 is outside the supported range"},
		{"SELECT nothing FROM account", "Check column nothing"},
		{"SELECT CAST('x' AS INTEGER)", "query"},
	} {
		requireSQLRefusal(t, client, tc.query, tc.want)
	}
}
