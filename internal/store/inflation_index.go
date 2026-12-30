package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	duckdb "github.com/duckdb/duckdb-go/v2"
	"github.com/mishamsk/mina/internal/services/inflation"
	"github.com/mishamsk/mina/internal/services/values"
)

// InflationIndexStore persists price-index observations and reads the dense index.
type InflationIndexStore struct {
	db *AppDB
}

var _ inflation.Repository = (*InflationIndexStore)(nil)

// NewInflationIndexStore binds index persistence to an accounting database.
func NewInflationIndexStore(db *AppDB) *InflationIndexStore {
	return &InflationIndexStore{db: db}
}

// UpsertObservations writes one series batch in one transaction; a republished month replaces the stored value.
func (s *InflationIndexStore) UpsertObservations(
	ctx context.Context,
	source string,
	observations []inflation.SeriesObservation,
	loadedAt time.Time,
) error {
	if len(observations) == 0 {
		return nil
	}
	rows := make([]string, 0, len(observations))
	args := make([]any, 0, len(observations)*5)
	for _, observation := range observations {
		rows = append(rows, "(?, ?, ?, ?, ?)")
		args = append(args, source, observation.Series, civilDateArg(observation.Month), observation.Value.LibraryDecimal(), timestampArg(loadedAt))
	}
	err := s.db.WithTx(ctx, nil, func(tx *AppDB) error {
		_, err := tx.query().ExecContext(ctx, `INSERT INTO `+tx.accountingName("inflation_index_observation")+`
(source, series, month, index_value, loaded_at)
VALUES `+strings.Join(rows, ", ")+`
ON CONFLICT (source, series, month) DO UPDATE SET index_value = excluded.index_value, loaded_at = excluded.loaded_at`, args...)
		return err
	})
	if err != nil {
		return fmt.Errorf("upsert inflation index observations: %w", err)
	}
	return nil
}

// Coverage reads the latest unbroken run of published months and the series retrieval time.
func (s *InflationIndexStore) Coverage(ctx context.Context, source string, series string) (inflation.Coverage, bool, error) {
	var first, last, retrieved sql.NullTime
	err := s.db.query().QueryRowContext(ctx, `WITH `+inflationIndexCTE(s.db, "?", "?")+`
SELECT coverage.first_month, coverage.last_month, (
	SELECT MAX(loaded_at) FROM `+s.db.accountingName("inflation_index_observation")+` WHERE source = ? AND series = ?
)
FROM inflation_coverage AS coverage`, source, series, source, series).Scan(&first, &last, &retrieved)
	if err != nil {
		return inflation.Coverage{}, false, fmt.Errorf("read inflation index coverage: %w", err)
	}
	if !last.Valid {
		return inflation.Coverage{}, false, nil
	}
	return inflation.Coverage{
		First:       values.CivilDateFromTime(first.Time),
		Last:        values.CivilDateFromTime(last.Time),
		RetrievedAt: retrieved.Time.UTC(),
	}, true, nil
}

// DenseIndex reads the published, interpolated, and carried months of one series inside an optional range.
func (s *InflationIndexStore) DenseIndex(ctx context.Context, source string, series string, months inflation.MonthRange) ([]inflation.IndexMonth, error) {
	query := `WITH ` + inflationIndexCTE(s.db, "?", "?") + `
SELECT month, index_value, kind FROM inflation_index WHERE 1 = 1`
	args := []any{source, series}
	if months.From != nil {
		query += " AND month >= ?"
		args = append(args, civilDateArg(*months.From))
	}
	if months.To != nil {
		query += " AND month <= ?"
		args = append(args, civilDateArg(*months.To))
	}
	rows, err := s.db.query().QueryContext(ctx, query+" ORDER BY month", args...)
	if err != nil {
		return nil, fmt.Errorf("read dense inflation index: %w", err)
	}
	defer func() { _ = rows.Close() }()
	result := []inflation.IndexMonth{}
	for rows.Next() {
		var month time.Time
		var value duckdb.Decimal
		var kind string
		if err := rows.Scan(&month, &value, &kind); err != nil {
			return nil, fmt.Errorf("scan dense inflation index: %w", err)
		}
		parsed, err := decimalFromDuckDB(value)
		if err != nil {
			return nil, fmt.Errorf("scan dense inflation index value: %w", err)
		}
		result = append(result, inflation.IndexMonth{Month: values.CivilDateFromTime(month), Value: parsed, Kind: inflation.MonthKind(kind)})
	}
	return result, rows.Err()
}

// inflationIndexCTE is the one dense-index definition shared by index reads, flow reports and page SQL.
// It reads the series through two placeholders and defines inflation_coverage(first_month, last_month)
// and inflation_index(month, index_value, kind).
func inflationIndexCTE(db *AppDB, source, series string) string {
	maxUnpublished := fmt.Sprint(inflation.MaxEstimateMonths)
	return `inflation_published AS (
	SELECT month, index_value, CAST(index_value * 100000000::HUGEINT AS HUGEINT) AS scaled
	FROM ` + db.accountingName("inflation_index_observation") + `
	WHERE source = ` + source + ` AND series = ` + series + `
),
inflation_gap AS (
	SELECT month, date_diff('month', LAG(month) OVER (ORDER BY month), month) AS gap_months
	FROM inflation_published
),
inflation_coverage AS (
	SELECT
		COALESCE(MAX(month) FILTER (WHERE gap_months > ` + maxUnpublished + `), MIN(month)) AS first_month,
		MAX(month) AS last_month
	FROM inflation_gap
),
inflation_run AS (
	SELECT
		published.month,
		published.index_value,
		published.scaled,
		LEAD(published.month) OVER (ORDER BY published.month) AS next_month,
		LEAD(published.scaled) OVER (ORDER BY published.month) AS next_scaled
	FROM inflation_published AS published
	CROSS JOIN inflation_coverage AS coverage
	WHERE published.month >= coverage.first_month
),
inflation_interpolation AS (
	SELECT
		CAST(gap.month AS DATE) AS month,
		run.scaled * date_diff('month', run.month, run.next_month)::HUGEINT
			+ (run.next_scaled - run.scaled) * date_diff('month', run.month, CAST(gap.month AS DATE))::HUGEINT AS numerator,
		date_diff('month', run.month, run.next_month)::HUGEINT AS denominator
	FROM inflation_run AS run
	CROSS JOIN LATERAL generate_series(run.month + INTERVAL 1 MONTH, run.next_month - INTERVAL 1 MONTH, INTERVAL 1 MONTH) AS gap(month)
	WHERE run.next_month IS NOT NULL
),
inflation_index AS (
	SELECT month, index_value, CAST('published' AS VARCHAR) AS kind
	FROM inflation_run
	UNION ALL
	SELECT
		month,
		CAST((numerator // denominator + CASE
			WHEN (numerator % denominator) * 2 > denominator
				OR ((numerator % denominator) * 2 = denominator AND (numerator // denominator) % 2 = 1) THEN 1
			ELSE 0
		END) * CAST(0.00000001 AS DECIMAL(9,8)) AS DECIMAL(18,8)) AS index_value,
		CAST('interpolated' AS VARCHAR) AS kind
	FROM inflation_interpolation
	UNION ALL
	SELECT CAST(carry.month AS DATE) AS month, run.index_value, CAST('carried' AS VARCHAR) AS kind
	FROM inflation_coverage AS coverage
	JOIN inflation_run AS run ON run.month = coverage.last_month
	CROSS JOIN LATERAL generate_series(
		coverage.last_month + INTERVAL 1 MONTH,
		coverage.last_month + INTERVAL ` + maxUnpublished + ` MONTH,
		INTERVAL 1 MONTH
	) AS carry(month)
)`
}
