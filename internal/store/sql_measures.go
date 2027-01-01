package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/duckdb/duckdb-go/v2"
	"github.com/mishamsk/mina/internal/services/pages"
)

// measureTerms says, for one row of records, whether a measure counts it and what it adds: NULL without a stored USD
// amount.
var measureTerms = map[pages.Measure]struct{ counts, adds string }{
	pages.MeasureNetSpend:  {counts: spendRoles, adds: "net_spend"},
	pages.MeasureNetIncome: {counts: incomeRoles, adds: "net_income"},
	pages.MeasureNetFlow:   {counts: spendRoles + " OR " + incomeRoles, adds: "COALESCE(net_income, -net_spend)"},
	pages.MeasureAmount:    {counts: "TRUE", adds: "amount_usd"},
	pages.MeasureCount:     {counts: "FALSE", adds: "NULL"},
}

func (s sqlSnapshot) ResolveFilter(ctx context.Context, id string, names pages.SQLNames) error {
	return s.store.resolveFilter(ctx, s.conn, id, names)
}

func (s sqlSnapshot) Measure(ctx context.Context, query pages.MeasureQuery) (pages.MeasureTotals, error) {
	used := map[string]bool{pages.RecordsTable: true, query.Filter: true}
	if _, err := s.store.addNames(ctx, s.conn, query.Names, used); err != nil {
		return pages.MeasureTotals{}, err
	}
	picked := "transaction_id"
	if query.Names[query.Filter].Filter.Records {
		picked = "record_id"
	}
	terms := measureTerms[query.Measure]
	statement := `SELECT
	COUNT(DISTINCT ` + picked + `),
	COUNT(*) FILTER (WHERE counts AND adds IS NULL),
	CAST(CASE WHEN COUNT(*) FILTER (WHERE counts) = 0 THEN 0 ELSE SUM(adds) FILTER (WHERE counts) END AS DECIMAL(18,8))
FROM (
	SELECT ` + picked + `, ` + terms.counts + ` AS counts, CAST(` + terms.adds + ` AS DECIMAL(18,8)) AS adds
	FROM ` + pages.RecordsTable + `
	WHERE ` + picked + ` IN (SELECT ` + picked + ` FROM ` + QuoteIdentifier(query.Filter) + `)
	  AND date BETWEEN ? AND ?
)`
	var totals pages.MeasureTotals
	var sum sql.Null[duckdb.Decimal]
	if err := s.conn.QueryRowContext(ctx, statement, reportArg(query.From), reportArg(query.To)).Scan(&totals.Matched, &totals.Unconverted, &sum); err != nil {
		return pages.MeasureTotals{}, fmt.Errorf("query measure: %w", err)
	}
	value, err := flowAmount(sum)
	if err != nil {
		return pages.MeasureTotals{}, fmt.Errorf("scan measure: %w", err)
	}
	totals.Value = value
	return totals, nil
}
