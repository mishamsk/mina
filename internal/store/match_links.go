package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/duckdb/duckdb-go/v2"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/matchlinks"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

// MatchLinkStore persists match links and reads the records they can join.
type MatchLinkStore struct {
	db *AppDB
}

var _ matchlinks.Repository = (*MatchLinkStore)(nil)

// NewMatchLinkStore binds match-link persistence to an accounting database.
func NewMatchLinkStore(db *AppDB) *MatchLinkStore {
	return &MatchLinkStore{db: db}
}

// Ledger reads the bank lines and the entries beside them.
func (s *MatchLinkStore) Ledger(ctx context.Context) (matchlinks.Ledger, error) {
	lines, err := s.lines(ctx)
	if err != nil {
		return matchlinks.Ledger{}, err
	}
	entries, err := s.entries(ctx)

	return matchlinks.Ledger{Lines: lines, Entries: entries}, err
}

// lines reads the bank lines in the books and those that the bank deleted. A deleted one whose transaction a person or an approval
// deleted later is neither.
func (s *MatchLinkStore) lines(ctx context.Context) ([]matchlinks.Line, error) {
	rows, err := s.db.query().QueryContext(ctx, `WITH parents AS (
	SELECT jr.transaction_id, COUNT(*) AS records, COUNT(details.record_id) AS bank_lines,
		COUNT(*) FILTER (WHERE a.fqn = '`+transactions.SuspenseFQN+`') AS placeholders,
		BOOL_OR(jr.category_id IS NOT NULL OR len(jr.tag_ids) > 0 OR jr.memo IS NOT NULL OR jr.member_id IS NOT NULL) AS is_marked
	FROM `+s.db.accountingName("journal_record")+` jr
	JOIN `+s.db.accountingName("transaction")+` tx ON tx.transaction_id = jr.transaction_id
	JOIN `+s.db.accountingName("account")+` a ON a.account_id = jr.account_id
	LEFT JOIN `+s.db.accountingName("import_details")+` details ON details.record_id = jr.record_id
	WHERE jr.tombstoned_at IS NOT DISTINCT FROM tx.tombstoned_at
	GROUP BY jr.transaction_id
), approved AS (
	SELECT record_id, other_record_id FROM `+s.db.accountingName("match_link")+`
	WHERE state = CAST('APPROVED' AS `+s.db.accountingName("match_link_state")+`)
)
SELECT jr.record_id, jr.transaction_id, jr.account_id, details.currency, details.amount, jr.amount, details.bank_date,
	COALESCE(details.authorized_date, details.bank_date), details.import_details_id, details.bank_deleted_at IS NULL,
	parents.is_marked OR parents.records - parents.placeholders > IF(jr.tombstoned_at IS NOT DISTINCT FROM tx.tombstoned_at, 1, 0)
		OR jr.record_id IN (SELECT record_id FROM approved UNION ALL SELECT other_record_id FROM approved),
	details.status = CAST('POSTED' AS `+s.db.accountingName("bank_line_status")+`), details.left_out_at IS NOT NULL,
	details.bank_deleted_at IS NULL AND parents.records = 2 AND parents.bank_lines = 1 AND parents.placeholders = 1,
	parents.bank_lines = 1
FROM `+s.db.accountingName("import_details")+` details
JOIN `+s.db.accountingName("journal_record")+` jr ON jr.record_id = details.record_id
JOIN `+s.db.accountingName("transaction")+` tx ON tx.transaction_id = jr.transaction_id
JOIN parents ON parents.transaction_id = jr.transaction_id
WHERE tx.lifecycle_status = CAST('ACTIVE' AS `+s.db.accountingName("transaction_lifecycle_status")+`) AND (
	jr.tombstoned_at IS NULL
	OR details.bank_deleted_at IS NOT NULL AND (tx.tombstoned_at IS NULL OR tx.tombstoned_at = details.bank_deleted_at)
)
ORDER BY jr.record_id`)
	if err != nil {
		return nil, fmt.Errorf("read bank lines to match: %w", err)
	}

	return collectRows(rows, func(rows *sql.Rows) (matchlinks.Line, error) {
		var line matchlinks.Line
		var amount, booked duckdb.Decimal
		var day, initiatedDay time.Time
		if err := rows.Scan(&line.RecordID, &line.TransactionID, &line.AccountID, &line.Currency, &amount, &booked, &day, &initiatedDay, &line.Order,
			&line.InBooks, &line.CarriesWork, &line.IsPosted, &line.IsLeftOut, &line.IsPlain, &line.IsAlone); err != nil {
			return line, err
		}
		line.Day, line.InitiatedDay = values.CivilDateFromTime(day), values.CivilDateFromTime(initiatedDay)
		var amountErr, bookedErr error
		line.Amount, amountErr = decimalFromDuckDB(amount)
		line.Booked, bookedErr = decimalFromDuckDB(booked)

		return line, errors.Join(amountErr, bookedErr)
	})
}

func (s *MatchLinkStore) entries(ctx context.Context) ([]matchlinks.Entry, error) {
	rows, err := s.db.query().QueryContext(ctx, `SELECT jr.record_id, jr.transaction_id, jr.account_id, jr.currency, jr.amount, tx.initiated_date,
	tx.lifecycle_status = CAST('EXPECTED' AS `+s.db.accountingName("transaction_lifecycle_status")+`), jr.external_id IS NOT NULL
FROM `+s.db.accountingName("journal_record")+` jr
JOIN `+s.db.accountingName("transaction")+` tx ON tx.transaction_id = jr.transaction_id
WHERE jr.tombstoned_at IS NULL AND tx.tombstoned_at IS NULL
	AND tx.lifecycle_status <> CAST('CANCELLED' AS `+s.db.accountingName("transaction_lifecycle_status")+`)
	AND jr.record_id NOT IN (SELECT record_id FROM `+s.db.accountingName("import_details")+`)
	AND jr.account_id IN (
		SELECT line.account_id FROM `+s.db.accountingName("import_details")+` details
		JOIN `+s.db.accountingName("journal_record")+` line ON line.record_id = details.record_id
	)
ORDER BY jr.record_id`)
	if err != nil {
		return nil, fmt.Errorf("read entries to match: %w", err)
	}

	return collectRows(rows, func(rows *sql.Rows) (matchlinks.Entry, error) {
		var entry matchlinks.Entry
		var amount duckdb.Decimal
		var day time.Time
		if err := rows.Scan(&entry.RecordID, &entry.TransactionID, &entry.AccountID, &entry.Currency, &amount, &day, &entry.IsExpected, &entry.HasOutsideID); err != nil {
			return entry, err
		}
		entry.Day = values.CivilDateFromTime(day)
		var err error
		entry.Amount, err = decimalFromDuckDB(amount)

		return entry, err
	})
}

const matchLinkColumns = `link.match_link_id, CAST(link.kind AS VARCHAR), CAST(link.state AS VARCHAR), CAST(link.basis AS VARCHAR), link.is_exact,
	link.record_id, jr.transaction_id, link.other_record_id, other.transaction_id, link.absorbed_record_id, absorbed.transaction_id,
	link.created_at, link.updated_at`

func (s *MatchLinkStore) from() string {
	return `
FROM ` + s.db.accountingName("match_link") + ` link
JOIN ` + s.db.accountingName("journal_record") + ` jr ON jr.record_id = link.record_id
JOIN ` + s.db.accountingName("journal_record") + ` other ON other.record_id = link.other_record_id
LEFT JOIN ` + s.db.accountingName("journal_record") + ` absorbed ON absorbed.record_id = link.absorbed_record_id`
}

func scanMatchLink(row interface{ Scan(...any) error }) (matchlinks.Link, error) {
	var link matchlinks.Link
	var kind, state, basis string
	var absorbedID, absorbedTransactionID sql.NullInt64
	err := row.Scan(&link.ID, &kind, &state, &basis, &link.IsExact, &link.Record.RecordID, &link.Record.TransactionID,
		&link.Other.RecordID, &link.Other.TransactionID, &absorbedID, &absorbedTransactionID, &link.CreatedAt, &link.UpdatedAt)
	link.Kind, link.State = matchlinks.Kind(strings.ToLower(kind)), matchlinks.State(strings.ToLower(state))
	link.Basis = matchlinks.Basis(strings.ToLower(basis))
	if absorbedID.Valid {
		link.Absorbed = &transactions.RecordRef{RecordID: absorbedID.Int64, TransactionID: absorbedTransactionID.Int64}
	}

	return link, err
}

// List reads a page of match links, newest first.
func (s *MatchLinkStore) List(ctx context.Context, opts matchlinks.ListOptions) (services.PaginatedList[matchlinks.Link], error) {
	var conditions []string
	var args []any
	if opts.State != nil {
		conditions = append(conditions, `link.state = CAST(? AS `+s.db.accountingName("match_link_state")+`)`)
		args = append(args, enumValue(*opts.State))
	}
	if opts.Kind != nil {
		conditions = append(conditions, `link.kind = CAST(? AS `+s.db.accountingName("match_link_kind")+`)`)
		args = append(args, enumValue(*opts.Kind))
	}
	if opts.AccountID != nil {
		conditions = append(conditions, `? IN (jr.account_id, other.account_id)`)
		args = append(args, *opts.AccountID)
	}
	if opts.TransactionID != nil {
		conditions = append(conditions, `? IN (jr.transaction_id, other.transaction_id)`)
		args = append(args, *opts.TransactionID)
	}
	from := s.from()
	if len(conditions) > 0 {
		from += "\nWHERE " + strings.Join(conditions, " AND ")
	}
	var page services.PaginatedList[matchlinks.Link]
	if err := s.db.query().QueryRowContext(ctx, `SELECT COUNT(*)`+from, args...).Scan(&page.TotalCount); err != nil {
		return page, fmt.Errorf("count match links: %w", err)
	}
	query, args := appendLimitOffset(`SELECT `+matchLinkColumns+from+"\nORDER BY link.match_link_id DESC", args, opts.Limit, opts.Offset)
	var err error
	page.Items, err = s.read(ctx, query, args)

	return page, err
}

// All reads every match link.
func (s *MatchLinkStore) All(ctx context.Context) ([]matchlinks.Link, error) {
	return s.read(ctx, `SELECT `+matchLinkColumns+s.from()+"\nORDER BY link.match_link_id", nil)
}

func (s *MatchLinkStore) read(ctx context.Context, query string, args []any) ([]matchlinks.Link, error) {
	rows, err := s.db.query().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("read match links: %w", err)
	}

	return collectRows(rows, func(rows *sql.Rows) (matchlinks.Link, error) { return scanMatchLink(rows) })
}

// Get reads one match link.
func (s *MatchLinkStore) Get(ctx context.Context, id int64) (matchlinks.Link, error) {
	link, err := scanMatchLink(s.db.query().QueryRowContext(ctx, `SELECT `+matchLinkColumns+s.from()+"\nWHERE link.match_link_id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return matchlinks.Link{}, services.ErrNotFound
	}
	if err != nil {
		return matchlinks.Link{}, fmt.Errorf("read match link: %w", err)
	}

	return link, nil
}

// Propose stores new proposals.
func (s *MatchLinkStore) Propose(ctx context.Context, pairs []matchlinks.Pair) ([]int64, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	rowSQL := `(CAST(? AS INTEGER), CAST(? AS INTEGER), CAST(? AS ` + s.db.accountingName("match_link_kind") + `), CAST('PROPOSED' AS ` +
		s.db.accountingName("match_link_state") + `), CAST(? AS BOOLEAN), CAST(? AS ` + s.db.accountingName("match_link_basis") + `))`
	proposals := make([]string, 0, len(pairs))
	var args []any
	for _, pair := range pairs {
		proposals = append(proposals, rowSQL)
		args = append(args, pair.Record.RecordID, pair.Other.RecordID, enumValue(pair.Kind), pair.IsExact, enumValue(pair.Basis))
	}
	rows, err := s.db.query().QueryContext(ctx, `INSERT INTO `+s.db.accountingName("match_link")+` (record_id, other_record_id, kind, state, is_exact, basis)
VALUES `+strings.Join(proposals, ", ")+`
RETURNING match_link_id`, args...)
	if err != nil {
		return nil, fmt.Errorf("propose match links: %w", err)
	}

	return collectRows(rows, func(rows *sql.Rows) (int64, error) {
		var id int64
		return id, rows.Scan(&id)
	})
}

// Repropose makes a match link a proposal with another basis and exactness.
func (s *MatchLinkStore) Repropose(ctx context.Context, id int64, pair matchlinks.Pair) error {
	return s.update(ctx, `state = CAST('PROPOSED' AS `+s.db.accountingName("match_link_state")+`), is_exact = ?, basis = CAST(? AS `+
		s.db.accountingName("match_link_basis")+`)`, pair.IsExact, enumValue(pair.Basis), id)
}

// Settle stores the decision on a match link with the records it names from then on.
func (s *MatchLinkStore) Settle(ctx context.Context, link matchlinks.Link) error {
	var absorbed any
	if link.Absorbed != nil {
		absorbed = link.Absorbed.RecordID
	}

	return s.update(ctx, `state = CAST(? AS `+s.db.accountingName("match_link_state")+`), other_record_id = ?, absorbed_record_id = ?`,
		enumValue(link.State), link.Other.RecordID, absorbed, link.ID)
}

func (s *MatchLinkStore) update(ctx context.Context, assignments string, args ...any) error {
	if _, err := s.db.query().ExecContext(ctx, `UPDATE `+s.db.accountingName("match_link")+`
SET `+assignments+`, updated_at = CURRENT_TIMESTAMP
WHERE match_link_id = ?`, args...); err != nil {
		return fmt.Errorf("update match link: %w", err)
	}

	return nil
}

// Withdraw removes proposals.
func (s *MatchLinkStore) Withdraw(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	if _, err := s.db.query().ExecContext(ctx, `DELETE FROM `+s.db.accountingName("match_link")+`
WHERE match_link_id IN (`+placeholders(len(ids))+`)`, int64Args(ids)...); err != nil {
		return fmt.Errorf("withdraw match links: %w", err)
	}

	return nil
}

// collectRows reads every row and closes the result.
func collectRows[T any](rows *sql.Rows, scan func(*sql.Rows) (T, error)) (collected []T, err error) {
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		row, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		collected = append(collected, row)
	}

	return collected, rows.Err()
}
