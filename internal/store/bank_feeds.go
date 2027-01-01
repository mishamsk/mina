package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mishamsk/mina/internal/services/bankfeeds"
	"github.com/mishamsk/mina/internal/services/values"
)

// BankFeedStore persists what bank feeds keep beside the journal.
type BankFeedStore struct {
	db *AppDB
}

var _ bankfeeds.Repository = (*BankFeedStore)(nil)

// NewBankFeedStore binds bank-feed persistence to an accounting database.
func NewBankFeedStore(db *AppDB) *BankFeedStore {
	return &BankFeedStore{db: db}
}

// ReadingPosition reads the position of a connection, or nil when it has none.
func (s *BankFeedStore) ReadingPosition(ctx context.Context, providerID string, connectionHandle string) (*bankfeeds.ReadingPosition, error) {
	var position bankfeeds.ReadingPosition
	err := s.db.query().QueryRowContext(ctx, `SELECT position, mapping_digest FROM `+s.db.accountingName("reading_position")+`
WHERE provider = ? AND connection_handle = ?`, providerID, connectionHandle).Scan(&position.Position, &position.MappingDigest)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read reading position: %w", err)
	}

	return &position, nil
}

// SaveReadingPosition stores the position of a connection in place of the one it had.
func (s *BankFeedStore) SaveReadingPosition(ctx context.Context, providerID string, connectionHandle string, position bankfeeds.ReadingPosition) error {
	if _, err := s.db.query().ExecContext(ctx, `INSERT INTO `+s.db.accountingName("reading_position")+` (provider, connection_handle, position, mapping_digest)
VALUES (?, ?, ?, ?)
ON CONFLICT (provider, connection_handle) DO UPDATE SET
	position = excluded.position, mapping_digest = excluded.mapping_digest, updated_at = excluded.updated_at`,
		providerID, connectionHandle, position.Position, position.MappingDigest); err != nil {
		return fmt.Errorf("save reading position: %w", err)
	}

	return nil
}

// DeleteReadingPosition removes the position of a connection, if it has one.
func (s *BankFeedStore) DeleteReadingPosition(ctx context.Context, providerID string, connectionHandle string) error {
	if _, err := s.db.query().ExecContext(ctx, `DELETE FROM `+s.db.accountingName("reading_position")+`
WHERE provider = ? AND connection_handle = ?`, providerID, connectionHandle); err != nil {
		return fmt.Errorf("delete reading position: %w", err)
	}

	return nil
}

// NewestPostedDays reads the newest posted days on an account, over active transactions.
func (s *BankFeedStore) NewestPostedDays(ctx context.Context, accountID int64) (bankfeeds.PostedDays, error) {
	var bankLine, record sql.NullTime
	if err := s.db.query().QueryRowContext(ctx, `SELECT
	MAX(details.bank_date) FILTER (WHERE details.status = CAST('POSTED' AS `+s.db.accountingName("bank_line_status")+`)),
	MAX(CAST(jr.posted_date AT TIME ZONE 'UTC' AS DATE))
FROM `+s.db.accountingName("journal_record")+` AS jr
JOIN `+s.db.accountingName("transaction")+` AS t ON t.transaction_id = jr.transaction_id
LEFT JOIN `+s.db.accountingName("import_details")+` AS details ON details.record_id = jr.record_id
WHERE jr.account_id = ?
  AND jr.tombstoned_at IS NULL
  AND t.tombstoned_at IS NULL
  AND t.lifecycle_status = CAST('ACTIVE' AS `+s.db.accountingName("transaction_lifecycle_status")+`)`, accountID).Scan(&bankLine, &record); err != nil {
		return bankfeeds.PostedDays{}, fmt.Errorf("read newest posted days: %w", err)
	}

	return bankfeeds.PostedDays{BankLine: civilDateFromNullTime(bankLine), Record: civilDateFromNullTime(record)}, nil
}

// NoteListed clears the left-out mark of bank lines.
func (s *BankFeedStore) NoteListed(ctx context.Context, providerID string, listed []string) error {
	if len(listed) == 0 {
		return nil
	}
	if _, err := s.db.query().ExecContext(ctx, `UPDATE `+s.db.accountingName("import_details")+` AS details
SET left_out_at = NULL, updated_at = CURRENT_TIMESTAMP
FROM `+s.db.accountingName("journal_record")+` AS jr
WHERE jr.record_id = details.record_id AND details.left_out_at IS NOT NULL
  AND jr.external_system = ? AND jr.external_id IN (`+placeholders(len(listed))+`)`, bankLineIDArgs(providerID, listed)...); err != nil {
		return fmt.Errorf("note listed bank lines: %w", err)
	}

	return nil
}

// NoteLeftOut marks the bank lines in the books that a complete history of their accounts did not list.
func (s *BankFeedStore) NoteLeftOut(ctx context.Context, providerID string, accountIDs []int64, period bankfeeds.Period, listed []string) error {
	if len(accountIDs) == 0 {
		return nil
	}
	args := append([]any{civilDateArg(period.From), civilDateArg(period.Through)}, int64Args(accountIDs)...)
	args = append(args, bankLineIDArgs(providerID, listed)...)
	if _, err := s.db.query().ExecContext(ctx, `UPDATE `+s.db.accountingName("import_details")+` AS details
SET left_out_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
FROM `+s.db.accountingName("journal_record")+` AS jr
WHERE jr.record_id = details.record_id AND jr.tombstoned_at IS NULL AND details.bank_date BETWEEN ? AND ?
  AND jr.account_id IN (`+placeholders(len(accountIDs))+`)
  AND jr.external_system = ? AND jr.external_id NOT IN (`+placeholders(len(listed))+`)`, args...); err != nil {
		return fmt.Errorf("note left-out bank lines: %w", err)
	}

	return nil
}

func bankLineIDArgs(providerID string, ids []string) []any {
	args := make([]any, 0, 1+len(ids))
	args = append(args, providerID)
	for _, id := range ids {
		args = append(args, id)
	}

	return args
}

func civilDateFromNullTime(value sql.NullTime) *values.CivilDate {
	if !value.Valid {
		return nil
	}
	day := values.CivilDateFromTime(value.Time)

	return &day
}
