package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/duckdb/duckdb-go/v2"
	"github.com/mishamsk/mina/internal/services/pages"
	"github.com/mishamsk/mina/internal/services/values"
)

// ReadSQL pins the live database through rollback, which also drops the tables a read adds. The driver does not support
// sql.TxOptions.ReadOnly, so every statement must use this connection.
func (s *PageStore) ReadSQL(ctx context.Context, read func(pages.SQLSnapshot) error) (err error) {
	conn, err := s.db.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	defer func() {
		if _, cleanup := conn.ExecContext(context.WithoutCancel(ctx), "ROLLBACK; USE memory.main"); cleanup != nil {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
			if err == nil {
				err = cleanup
			}
		}
	}()
	if _, err = conn.ExecContext(ctx, "BEGIN TRANSACTION READ ONLY; USE "+s.db.accountingSchemaName()); err != nil {
		return err
	}
	return read(sqlSnapshot{store: s, conn: conn})
}

// sqlSnapshot reads the state one transaction on conn sees.
type sqlSnapshot struct {
	store *PageStore
	conn  sqlQueryer
}

func (s sqlSnapshot) Run(ctx context.Context, q string, names pages.SQLNames) (pages.SQLResult, error) {
	tree, used, err := s.store.checkReport(ctx, s.conn, q, names)
	if err != nil {
		return pages.SQLResult{}, err
	}
	args, err := s.store.addNames(ctx, s.conn, names, used)
	if err != nil {
		return pages.SQLResult{}, err
	}
	checked, err := json.Marshal(tree)
	if err != nil {
		return pages.SQLResult{}, err
	}
	var query string
	if err := s.conn.QueryRowContext(ctx, "SELECT json_deserialize_sql(CAST(? AS JSON))", string(checked)).Scan(&query); err != nil {
		return pages.SQLResult{}, err
	}
	columns, selected, err := reportColumns(ctx, s.conn, query, args)
	if err != nil {
		return pages.SQLResult{}, reportError(q, err)
	}
	rows, err := s.conn.QueryContext(ctx, "SELECT "+selected+" FROM ("+query+")", args...)
	if err != nil {
		return pages.SQLResult{}, reportError(q, err)
	}
	defer func() { _ = rows.Close() }()
	return scanReport(ctx, rows, columns)
}

// reportArg gives the driver a value for a statement that casts it.
func reportArg(value any) any {
	switch v := value.(type) {
	case values.CivilDate:
		return civilDateArg(v)
	case values.Decimal:
		return v.String()
	}
	return value
}

var missingFunction = regexp.MustCompile(`Function with name (\w+)`)
var missingTable = regexp.MustCompile(`(?:Referenced table "|Table with name )([a-zA-Z_][a-zA-Z0-9_]*)`)
var missingColumn = regexp.MustCompile(`(?:Column |Referenced column |does not have a column named |Ambiguous reference to column name )"([^"\p{Cc}]+)"`)
var simpleName = regexp.MustCompile("^[a-zA-Z_][a-zA-Z_0-9]*$")

func reportError(q string, err error) error {
	var dbErr *duckdb.Error
	if errors.As(err, &dbErr) {
		switch dbErr.Type {
		case duckdb.ErrorTypeIO, duckdb.ErrorTypeInternal, duckdb.ErrorTypeFatal, duckdb.ErrorTypeConnection, duckdb.ErrorTypeOutOfMemory:
			return err
		}
	}
	if match := missingFunction.FindStringSubmatch(err.Error()); match != nil {
		return pages.QueryError("DuckDB has no function " + match[1])
	}
	if match := missingTable.FindStringSubmatch(err.Error()); match != nil && strings.Contains(q, match[1]) {
		return pages.QueryError("Check table " + match[1] + " in the query")
	}
	if match := missingColumn.FindStringSubmatch(err.Error()); match != nil {
		name := match[1]
		if strings.Contains(q, `"`+name+`"`) || simpleName.MatchString(name) && strings.Contains(q, name) {
			return pages.QueryError("Check column " + name + " in the accounting schema")
		}
	}
	return pages.QueryError("could not execute SELECT; check identifiers, arithmetic and casts")
}

var (
	integerType = regexp.MustCompile(`^U?(TINYINT|SMALLINT|INTEGER|BIGINT|HUGEINT)$`)
	decimalType = regexp.MustCompile(`^(DECIMAL\(\d+,\d+\)|DOUBLE|FLOAT)$`)
	dateType    = regexp.MustCompile(`^(DATE|TIMESTAMP(_S|_MS|_NS)?)$`)
)

// reportColumns names a query's columns and lists them as a SELECT of the types a result carries: averages and long
// decimals rounded to 8 places, and whatever has no type of its own as DuckDB's text. A number that its type cannot hold,
// such as the infinity of a division by zero, is NULL.
func reportColumns(ctx context.Context, conn sqlQueryer, query string, args []any) ([]pages.SQLColumn, string, error) {
	rows, err := conn.QueryContext(ctx, "SELECT column_name, column_type FROM (DESCRIBE "+query+")", args...)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = rows.Close() }()
	var columns []pages.SQLColumn
	var selected []string
	for rows.Next() {
		var name, typ string
		if err := rows.Scan(&name, &typ); err != nil {
			return nil, "", err
		}
		kind, target := "text", "VARCHAR"
		switch {
		case typ == "BOOLEAN":
			kind, target = "boolean", typ
		case integerType.MatchString(typ):
			kind, target = "integer", "BIGINT"
		case decimalType.MatchString(typ):
			kind, target = "decimal", "DECIMAL(18,8)"
		case dateType.MatchString(typ):
			kind, target = "date", typ
		case typ == "TIMESTAMP WITH TIME ZONE":
			kind, target = "instant", typ
		}
		columns = append(columns, pages.SQLColumn{Name: name, Type: kind})
		selected = append(selected, fmt.Sprintf("TRY_CAST(#%d AS %s)", len(columns), target))
	}
	return columns, strings.Join(selected, ", "), rows.Err()
}

func scanReport(ctx context.Context, rows *sql.Rows, columns []pages.SQLColumn) (pages.SQLResult, error) {
	result := pages.SQLResult{Columns: columns, Rows: [][]any{}}
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return pages.SQLResult{}, err
		}
		row := make([]any, len(columns))
		dest := make([]any, len(columns))
		for index := range row {
			dest[index] = &row[index]
		}
		if err := rows.Scan(dest...); err != nil {
			return pages.SQLResult{}, pages.QueryError("cannot read result; check casts")
		}
		result.Rows = append(result.Rows, row)
	}
	if rows.Err() != nil {
		return pages.SQLResult{}, pages.QueryError("cannot read result; check casts")
	}
	for index := range columns {
		if err := convertColumn(&result, index); err != nil {
			return pages.SQLResult{}, err
		}
	}
	return result, nil
}

// convertColumn gives one column's cells their Go types. Timestamps without a zone, as date_trunc returns, are dates
// unless one has a time of day; then the column is text.
func convertColumn(result *pages.SQLResult, index int) error {
	column := &result.Columns[index]
	for _, row := range result.Rows {
		if at, ok := row[index].(time.Time); ok && column.Type == "date" && !at.Equal(at.Truncate(24*time.Hour)) {
			column.Type = "text"
		}
	}
	for _, row := range result.Rows {
		switch v := row[index].(type) {
		case duckdb.Decimal:
			amount, err := values.ParseDecimal(v.String())
			if err != nil {
				return err
			}
			row[index] = amount
		case time.Time:
			v = v.UTC()
			if v.Year() < 0 || v.Year() > 9999 {
				return pages.QueryError(fmt.Sprintf("column %d is outside the supported range; check casts", index+1))
			}
			switch column.Type {
			case "date":
				row[index] = values.CivilDateFromTime(v)
			case "text":
				row[index] = v.Format("2006-01-02 15:04:05.999999999")
			default:
				row[index] = v
			}
		}
	}
	return nil
}
