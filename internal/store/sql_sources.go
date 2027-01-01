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

// addNames gives the connection the tables a query uses beyond the accounting schema, each once per read, and returns
// what its $ names hold.
func (s *PageStore) addNames(ctx context.Context, conn sqlQueryer, names pages.SQLNames, used map[string]bool) ([]any, error) {
	var held []any
	for _, id := range slices.Sorted(maps.Keys(used)) {
		name, declared := names[id]
		args := &filterArgs{}
		var table string
		var err error
		switch {
		case name.Row != nil:
			table = figureTable(name.Row, args)
		case name.Filter != nil:
			if err = s.resolveFilter(ctx, conn, id, names); err == nil {
				table = filterTable(s.db, *name.Filter, args)
			}
		case declared:
			held = append(held, sql.Named(id, reportArg(name.Value)))
		case id == pages.RecordsTable:
			_, err = conn.ExecContext(ctx, "CREATE TEMP VIEW IF NOT EXISTS "+id+" AS "+recordsTable(s.db))
		case id == pages.CPITable:
			table, err = s.cpiTable(ctx, conn, args)
		}
		if err == nil && table != "" {
			_, err = conn.ExecContext(ctx, "CREATE TEMP TABLE IF NOT EXISTS "+QuoteIdentifier(id)+" AS "+table, args.values...)
		}
		if err != nil {
			return nil, err
		}
	}
	return held, nil
}

// valueTypes are the types page SQL reads declared values and figures as. A decimal is wide, because DuckDB lets the
// product of two narrow ones overflow at 100.
var valueTypes = map[pages.ValueType]string{
	pages.ValueDate: "DATE", pages.ValueInteger: "BIGINT", pages.ValueDecimal: "DECIMAL(38,8)", pages.ValueText: "VARCHAR",
}

// figureTable is exactly one row of typed figures, NULL where one is missing.
func figureTable(row []pages.SQLFigure, args *filterArgs) string {
	columns := make([]string, len(row))
	for index, figure := range row {
		columns[index] = "CAST(" + args.bind(reportArg(figure.Value)) + " AS " + valueTypes[figure.Type] + ") AS " + QuoteIdentifier(figure.Name)
	}
	return "SELECT " + strings.Join(columns, ", ")
}

// resolveFilter finds the entities a filter variable names on the connection that runs the filter.
func (s *PageStore) resolveFilter(ctx context.Context, conn sqlQueryer, id string, names pages.SQLNames) error {
	err := transactions.ResolveFilterEntities(names[id].Filter.Expression, activeFilterEntity(ctx, conn, s.db))
	if issue := (*services.Error)(nil); errors.As(err, &issue) {
		return pages.VariableError{ID: id, Message: issue.Message}
	}
	return err
}

// filterTable selects what a resolved filter picks among stored rows in any lifecycle: transaction_id, or record_id and
// transaction_id over records.
func filterTable(db *AppDB, filter transactions.PageFilter, args *filterArgs) string {
	condition := filterCompiler{db: db, records: filter.Records, args: args}.condition(filter.Expression)
	if !filter.Records {
		return `SELECT tx.transaction_id FROM ` + db.accountingName("transaction") + ` tx WHERE tx.tombstoned_at IS NULL AND ` + condition
	}
	return `SELECT jr.record_id, jr.transaction_id
FROM ` + db.accountingName("journal_record") + ` jr
JOIN ` + db.accountingName("transaction") + ` tx ON tx.transaction_id = jr.transaction_id
JOIN ` + db.accountingName("account") + ` a ON a.account_id = jr.account_id
LEFT JOIN ` + db.accountingName("category") + ` c ON c.category_id = jr.category_id
WHERE jr.tombstoned_at IS NULL AND tx.tombstoned_at IS NULL AND ` + condition
}

// The records of net spend and of net income, by role.
const (
	spendRoles  = "role IN ('expense', 'refund')"
	incomeRoles = "role IN ('income', 'clawback')"
)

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
	CASE WHEN ` + spendRoles + ` THEN CAST(contribution AS DECIMAL(18,8)) END AS net_spend,
	CASE WHEN ` + incomeRoles + ` THEN CAST(-contribution AS DECIMAL(18,8)) END AS net_income
FROM classified LEFT JOIN tag_names USING (record_id)`
}

// cpiTable is the household's chosen index; without one the series matches nothing and the table is empty.
func (s *PageStore) cpiTable(ctx context.Context, conn sqlQueryer, args *filterArgs) (string, error) {
	record, err := readHouseholdConfig(ctx, s.db, conn, inflation.SectionName)
	if err != nil {
		return "", err
	}
	choice, err := inflation.ParseChoice(record.Value)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", inflation.SectionName, err)
	}
	args.values = append(args.values, choice.Source, inflation.SeriesID(choice.Area))
	return "WITH " + inflationIndexCTE(s.db) + `
SELECT month, CAST(index_value AS ` + valueTypes[pages.ValueDecimal] + `) AS index_value, kind FROM inflation_index`, nil
}
