package store

import (
	"context"
	"database/sql"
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

func civilDateFromNullTime(value sql.NullTime) *values.CivilDate {
	if !value.Valid {
		return nil
	}
	day := values.CivilDateFromTime(value.Time)

	return &day
}
