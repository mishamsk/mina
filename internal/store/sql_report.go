package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/duckdb/duckdb-go/v2"
	"github.com/mishamsk/mina/internal/services/pages"
	"github.com/mishamsk/mina/internal/services/values"
)

// ReadSQL pins the live database through rollback. The driver does not support
// sql.TxOptions.ReadOnly, so both transaction statements must use this connection.
func (s *PageStore) ReadSQL(ctx context.Context, read func(pages.SQLRun) error) (err error) {
	conn, err := s.db.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	defer func() {
		if _, cleanup := conn.ExecContext(context.WithoutCancel(ctx), "ROLLBACK"); cleanup != nil {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
			if err == nil {
				err = cleanup
			}
		}
	}()
	if _, err = conn.ExecContext(ctx, "BEGIN TRANSACTION READ ONLY"); err != nil {
		return err
	}
	if _, err = conn.ExecContext(ctx, quantileMacros); err != nil {
		return err
	}
	return read(func(ctx context.Context, q string, names pages.SQLNames) (pages.SQLResult, error) {
		return s.runReport(ctx, conn, q, names)
	})
}

func (s *PageStore) runReport(ctx context.Context, conn sqlQueryer, q string, names pages.SQLNames) (pages.SQLResult, error) {
	tree, used, err := checkReport(ctx, conn, q, names)
	if err != nil {
		return pages.SQLResult{}, err
	}
	sources, args, err := s.reportSources(ctx, conn, names, used)
	if err != nil {
		return pages.SQLResult{}, err
	}
	final, err := wrapReport(ctx, conn, sources, q, tree)
	if err != nil {
		return pages.SQLResult{}, err
	}
	rows, err := conn.QueryContext(ctx, final, args...)
	if err != nil {
		return pages.SQLResult{}, reportError(q, err)
	}
	defer func() { _ = rows.Close() }()
	return scanReport(ctx, rows)
}

// reportArg binds a value with its type, NULL for nil. A decimal travels as text, which the statement casts.
func reportArg(value any) any {
	switch v := value.(type) {
	case nil:
		return nil
	case values.CivilDate:
		return civilDateArg(v)
	case int64:
		return duckdb.Typed(v, duckdb.TYPE_BIGINT)
	case values.Decimal:
		return duckdb.Typed(v.String(), duckdb.TYPE_VARCHAR)
	case []int64:
		return listArg[int64](v)
	case []string:
		return listArg[string](v)
	default:
		return duckdb.Typed(v, duckdb.TYPE_VARCHAR)
	}
}

// listArg binds a list by its Go element type. The driver panics on a plain slice whose element type differs from the
// one the statement infers, such as BIGINT elements beside an INTEGER literal.
type listArg[T any] []T

func (l listArg[T]) Value() (driver.Value, error) { return []T(l), nil }

var missingAlias = regexp.MustCompile(`Referenced table "([a-zA-Z_][a-zA-Z0-9_]*)" not found`)
var missingColumn = regexp.MustCompile(`(?:Column |Referenced column |does not have a column named |Ambiguous reference to column name )"([^"\p{Cc}]+)"`)

func reportError(q string, err error) error {
	var dbErr *duckdb.Error
	if errors.As(err, &dbErr) {
		switch dbErr.Type {
		case duckdb.ErrorTypeIO, duckdb.ErrorTypeInternal, duckdb.ErrorTypeFatal, duckdb.ErrorTypeConnection, duckdb.ErrorTypeOutOfMemory:
			return err
		}
	}
	if strings.Contains(err.Error(), quantileFraction) {
		return pages.QueryError(quantileFraction)
	}
	if match := missingAlias.FindStringSubmatch(err.Error()); match != nil && strings.Contains(q, match[1]) {
		return pages.QueryError("Check table alias " + match[1] + " in the query")
	}
	if match := missingColumn.FindStringSubmatch(err.Error()); match != nil {
		name := match[1]
		if strings.Contains(q, `"`+name+`"`) || simpleName.MatchString(name) && strings.Contains(q, name) {
			return pages.QueryError("Check column " + name + " in the accounting schema")
		}
	}
	return pages.QueryError("could not execute SELECT; check identifiers, arithmetic and casts")
}

func scanReport(ctx context.Context, rows *sql.Rows) (pages.SQLResult, error) {
	types, err := rows.ColumnTypes()
	if err != nil {
		return pages.SQLResult{}, err
	}
	result := pages.SQLResult{Rows: [][]any{}}
	cells := make([]any, len(types))
	dest := make([]any, len(types))
	for i, t := range types {
		kind := reportType(t.DatabaseTypeName())
		if kind == "" {
			return pages.SQLResult{}, pages.QueryError(fmt.Sprintf("column %d has unsupported type; use CAST(x AS DECIMAL(18,8)) for division or averages, CAST(x AS DATE) for period starts", i+1))
		}
		result.Columns = append(result.Columns, pages.SQLColumn{Name: t.Name(), Type: kind})
		dest[i] = &cells[i]
	}
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return pages.SQLResult{}, err
		}
		if err := rows.Scan(dest...); err != nil {
			return pages.SQLResult{}, pages.QueryError("cannot read result; check casts")
		}
		row := make([]any, len(types))
		for i, value := range cells {
			if value == nil {
				continue
			}
			var ok bool
			if row[i], ok = reportCell(value, result.Columns[i].Type); !ok {
				return pages.SQLResult{}, pages.QueryError(fmt.Sprintf("column %d is outside the supported range; check casts", i+1))
			}
		}
		result.Rows = append(result.Rows, row)
	}
	if rows.Err() != nil {
		return pages.SQLResult{}, pages.QueryError("cannot read result; check casts")
	}
	return result, nil
}

var scalarDecimal = regexp.MustCompile(`^DECIMAL\([0-9]+,[0-8]\)$`)

func reportType(name string) string {
	switch name {
	case "VARCHAR", "ENUM":
		return "text"
	case "BOOLEAN":
		return "boolean"
	case "TINYINT", "SMALLINT", "INTEGER", "BIGINT", "HUGEINT":
		return "integer"
	case "DATE":
		return "date"
	case "TIMESTAMPTZ":
		return "instant"
	}
	if scalarDecimal.MatchString(name) {
		return "decimal"
	}
	return ""
}

func reportCell(value any, kind string) (any, bool) {
	switch v := value.(type) {
	case *big.Int:
		return v.Int64(), v.IsInt64()
	case duckdb.Decimal:
		d, err := values.ParseDecimal(v.String())
		return d, err == nil
	case time.Time:
		v = v.UTC()
		if kind == "date" {
			return values.CivilDateFromTime(v), v.Year() >= 0 && v.Year() <= 9999
		}
		return v, v.Year() >= 0 && v.Year() <= 9999
	case int8:
		return int64(v), true
	case int16:
		return int64(v), true
	case int32:
		return int64(v), true
	case string, bool, int64:
		return v, true
	}
	return nil, false
}
