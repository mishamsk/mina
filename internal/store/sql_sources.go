package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/inflation"
	"github.com/mishamsk/mina/internal/services/pages"
	"github.com/mishamsk/mina/internal/services/transactions"
)

// ownArg starts every name Mina itself binds into page SQL. database/sql wants a letter first and DuckDB ignores ASCII
// case, so only a letter outside ASCII stays clear of every page variable ID.
const (
	ownArg       = "ø"
	cpiSourceArg = ownArg + "cpi_source"
	cpiSeriesArg = ownArg + "cpi_series"
)

// reportSources renders the WITH entries that give page SQL its tables, every accounting table and those reserved tables,
// filters and rows of figures the query uses, with the arguments the whole statement binds.
func (s *PageStore) reportSources(ctx context.Context, conn sqlQueryer, names pages.SQLNames, used map[string]bool) (string, []any, error) {
	args := &filterArgs{named: true}
	sources := make([]string, 0, len(pages.SQLTables)+len(used))
	for _, name := range pages.SQLTables {
		sources = append(sources, fmt.Sprintf(`"%s" AS (SELECT * FROM %s)`, name, s.db.accountingName(name)))
	}
	if used[pages.RecordsTable] {
		sources = append(sources, pages.RecordsTable+` AS (`+recordsTable(s.db)+`)`)
	}
	if used[pages.CPITable] {
		sources = append(sources, pages.CPITable+` AS (WITH `+inflationIndexCTE(s.db, "$"+cpiSourceArg, "$"+cpiSeriesArg)+`
SELECT month, index_value, kind FROM inflation_index)`)
		index, err := s.cpiArgs(ctx, conn)
		if err != nil {
			return "", nil, err
		}
		args.values = append(args.values, index...)
	}
	for _, id := range slices.Sorted(maps.Keys(names)) {
		name := names[id]
		switch {
		case !used[id]:
		case name.Row != nil:
			sources = append(sources, `"`+id+`" AS (`+figureTable(name.Row, args)+`)`)
		case name.Filter == nil:
			args.values = append(args.values, sql.Named(id, reportArg(name.Value)))
		default:
			table, err := s.filterTable(ctx, conn, *name.Filter, args)
			if issue := (*services.Error)(nil); errors.As(err, &issue) {
				return "", nil, pages.VariableError{ID: id, Field: "expression", Message: issue.Message}
			}
			if err != nil {
				return "", nil, err
			}
			sources = append(sources, `"`+id+`" AS (`+table+`)`)
		}
	}
	return "WITH " + strings.Join(sources, ",\n") + " ", args.values, nil
}

var figureTypes = map[pages.ValueType]string{
	pages.ValueDate: "DATE", pages.ValueInteger: "BIGINT", pages.ValueDecimal: "DECIMAL(18,8)", pages.ValueText: "VARCHAR",
}

// figureTable is exactly one row of typed figures, NULL where one is missing.
func figureTable(row []pages.SQLFigure, args *filterArgs) string {
	columns := make([]string, len(row))
	for index, figure := range row {
		columns[index] = "CAST(" + args.bind(reportArg(figure.Value)) + " AS " + figureTypes[figure.Type] + `) AS "` + figure.Name + `"`
	}
	return "SELECT " + strings.Join(columns, ", ")
}

// filterTable selects what a filter picks among stored rows in any lifecycle: transaction_id, or record_id and
// transaction_id over records.
func (s *PageStore) filterTable(ctx context.Context, conn sqlQueryer, filter pages.SQLFilter, args *filterArgs) (string, error) {
	if err := transactions.ResolveFilterEntities(filter.Expression, activeFilterEntity(ctx, conn, s.db)); err != nil {
		return "", err
	}
	condition := filterCompiler{db: s.db, records: filter.Records, args: args}.condition(filter.Expression)
	if !filter.Records {
		return `SELECT tx.transaction_id FROM ` + s.db.accountingName("transaction") + ` tx WHERE tx.tombstoned_at IS NULL AND ` + condition, nil
	}
	return `SELECT jr.record_id, jr.transaction_id
FROM ` + s.db.accountingName("journal_record") + ` jr
JOIN ` + s.db.accountingName("transaction") + ` tx ON tx.transaction_id = jr.transaction_id
JOIN ` + s.db.accountingName("account") + ` a ON a.account_id = jr.account_id
LEFT JOIN ` + s.db.accountingName("category") + ` c ON c.category_id = jr.category_id
WHERE jr.tombstoned_at IS NULL AND tx.tombstoned_at IS NULL AND ` + condition, nil
}

// recordsTable is every active record of every active transaction with its names, role and contributions.
func recordsTable(db *AppDB) string {
	return `WITH classified AS (
	SELECT
		jr.*, tx.initiated_date, a.fqn AS account, c.fqn AS category, m.name AS member,
		` + recordRoleExpression(db) + ` AS role,
		` + contributionUSD + ` AS contribution
	FROM ` + db.accountingName("journal_record") + ` jr
	JOIN ` + db.accountingName("transaction") + ` tx ON tx.transaction_id = jr.transaction_id
	JOIN ` + db.accountingName("account") + ` a ON a.account_id = jr.account_id
	LEFT JOIN ` + db.accountingName("category") + ` c ON c.category_id = jr.category_id
	LEFT JOIN ` + db.accountingName("member") + ` m ON m.member_id = jr.member_id
	WHERE jr.tombstoned_at IS NULL
	  AND tx.tombstoned_at IS NULL
	  AND tx.lifecycle_status = CAST('ACTIVE' AS ` + db.accountingName("transaction_lifecycle_status") + `)
), tagged AS (
	SELECT record_id, unnest(tag_ids) AS tag_id, generate_subscripts(tag_ids, 1) AS ordinal FROM classified
), tag_names AS (
	SELECT tagged.record_id, list(tag.fqn ORDER BY tagged.ordinal) AS tags
	FROM tagged JOIN ` + db.accountingName("tag") + ` tag ON tag.tag_id = tagged.tag_id
	GROUP BY tagged.record_id
)
SELECT
	record_id, transaction_id, initiated_date AS date, role, account_id, account, category_id, category,
	member_id, member, tag_ids, COALESCE(tag_names.tags, CAST([] AS VARCHAR[])) AS tags, memo, currency, amount, amount_usd,
	CASE WHEN role IN ('expense', 'refund') THEN CAST(contribution AS DECIMAL(18,8)) END AS net_spend,
	CASE WHEN role IN ('income', 'clawback') THEN CAST(-contribution AS DECIMAL(18,8)) END AS net_income
FROM classified LEFT JOIN tag_names USING (record_id)`
}

// cpiArgs binds the household's chosen index; without one the series matches nothing and cpi is empty.
func (s *PageStore) cpiArgs(ctx context.Context, db sqlQueryer) ([]any, error) {
	record, err := readHouseholdConfig(ctx, s.db, db, inflation.SectionName)
	if err != nil {
		return nil, err
	}
	choice, err := inflation.ParseChoice(record.Value)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", inflation.SectionName, err)
	}
	return []any{sql.Named(cpiSourceArg, choice.Source), sql.Named(cpiSeriesArg, inflation.SeriesID(choice.Area))}, nil
}

const quantileFraction = "quantile_cont takes a fraction from 0 to 1 with at most 8 decimals; round it with CAST(x AS DECIMAL(9,8))"

// quantileMacros replace DuckDB's median and quantile_cont, which interpolate in floating point and truncate, for one
// transaction: rolling it back drops them. Values and positions are integers scaled by 10^8, so the interpolation is
// exact until its one half-even rounding, and a fraction that this scale would shift is an error.
const quantileMacros = `
CREATE TEMP MACRO _sorted(v) AS list_sort(list(CAST(CAST(v AS DECIMAL(18,8)) * 100000000::HUGEINT AS HUGEINT)) FILTER (WHERE v IS NOT NULL));
CREATE TEMP MACRO _place(q, items) AS
	CASE WHEN TRY_CAST(q AS DOUBLE) BETWEEN 0 AND 1 AND TRY_CAST(q AS DECIMAL(9,8)) = TRY_CAST(q AS DOUBLE) THEN CAST(CAST(q AS DECIMAL(9,8)) * 100000000 AS BIGINT) * (items - 1)
	ELSE error('` + quantileFraction + `') END;
CREATE TEMP MACRO _interpolate(items, place) AS
	items[place // 100000000 + 1] * (100000000 - place % 100000000)
	+ COALESCE(items[place // 100000000 + 2] * (place % 100000000), 0);
CREATE TEMP MACRO _half_even(numerator) AS CAST((numerator // 100000000 + CASE
	WHEN abs(numerator % 100000000) * 2 > 100000000
		OR (abs(numerator % 100000000) * 2 = 100000000 AND abs(numerator // 100000000) % 2 = 1) THEN sign(numerator)
	ELSE 0 END) * CAST(0.00000001 AS DECIMAL(9,8)) AS DECIMAL(18,8));
CREATE TEMP MACRO quantile_cont(v, q) AS _half_even(_interpolate(_sorted(v), _place(q, len(_sorted(v)))));
CREATE TEMP MACRO median(v) AS quantile_cont(v, 0.5);`
