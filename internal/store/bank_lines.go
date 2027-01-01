package store

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/duckdb/duckdb-go/v2"

	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

// importDetailsColumns reads a joined import_details row under the alias details into scannedImportDetails.
const importDetailsColumns = `details.record_id, details.description, details.merchant_name, details.bank_category, CAST(details.status AS VARCHAR),
	details.authorized_date, details.authorized_at, details.bank_date, details.bank_date_at, details.amount, details.currency, details.bank_deleted_at`

// scannedImportDetails is a joined import_details row; every value is null for a record that is not a bank line.
type scannedImportDetails struct {
	recordID       sql.NullInt64
	description    sql.NullString
	merchant       sql.NullString
	category       sql.NullString
	status         sql.NullString
	authorizedDate sql.NullTime
	authorizedAt   sql.NullTime
	bankDate       sql.NullTime
	bankDateAt     sql.NullTime
	amount         sql.Null[duckdb.Decimal]
	currency       sql.NullString
	bankDeletedAt  sql.NullTime
}

func (d *scannedImportDetails) destinations() []any {
	return []any{
		&d.recordID, &d.description, &d.merchant, &d.category, &d.status, &d.authorizedDate, &d.authorizedAt, &d.bankDate, &d.bankDateAt,
		&d.amount, &d.currency, &d.bankDeletedAt,
	}
}

func (d *scannedImportDetails) importDetails() (transactions.ImportDetails, error) {
	amount, err := decimalFromDuckDB(d.amount.V)
	if err != nil {
		return transactions.ImportDetails{}, fmt.Errorf("scan import details amount: %w", err)
	}
	return transactions.ImportDetails{
		BankFacts: transactions.BankFacts{
			Description: d.description.String, Merchant: d.merchant.String, Category: d.category.String,
			Status:        transactions.SettlementStatus(strings.ToLower(d.status.String)),
			AuthorizedDay: civilDateFromNullTime(d.authorizedDate), AuthorizedAt: nullableTimeFromSQL(d.authorizedAt),
			Day: values.CivilDateFromTime(d.bankDate.Time), At: nullableTimeFromSQL(d.bankDateAt),
			Amount: amount, Currency: d.currency.String,
		},
		BankDeletedAt: nullableTimeFromSQL(d.bankDeletedAt),
	}, nil
}

// importDetailsAssignments pairs with bankFactArgs.
const importDetailsAssignments = `description = ?, merchant_name = ?, bank_category = ?, status = CAST(? AS %s), authorized_date = ?, authorized_at = ?,
	bank_date = ?, bank_date_at = ?, amount = ?, currency = ?`

func bankFactArgs(facts transactions.BankFacts) []any {
	var authorizedDay any
	if facts.AuthorizedDay != nil {
		authorizedDay = civilDateArg(*facts.AuthorizedDay)
	}
	return []any{
		nullableTextArg(facts.Description), nullableTextArg(facts.Merchant), nullableTextArg(facts.Category), enumValue(facts.Status),
		authorizedDay, nullableTimestampArg(facts.AuthorizedAt), civilDateArg(facts.Day), nullableTimestampArg(facts.At),
		facts.Amount.LibraryDecimal(), facts.Currency,
	}
}

func nullableTextArg(value string) any {
	if value == "" {
		return nil
	}

	return value
}

// BankLines reads the bank lines that carry one of the ids, deleted and cancelled ones included.
func (s *TransactionStore) BankLines(ctx context.Context, provider string, ids []string) ([]transactions.BankLine, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return s.bankLines(ctx, `jr.external_system = ? AND jr.external_id IN (`+placeholders(len(ids))+`)`, bankLineIDArgs(provider, ids))
}

// BankLinesByRecord reads the bank lines that the records are, deleted and cancelled ones included.
func (s *TransactionStore) BankLinesByRecord(ctx context.Context, recordIDs []int64) (map[int64]transactions.BankLine, error) {
	lines, err := s.bankLines(ctx, `jr.record_id IN (`+placeholders(len(recordIDs))+`)`, int64Args(recordIDs))
	if err != nil {
		return nil, err
	}
	byRecord := make(map[int64]transactions.BankLine, len(lines))
	for _, line := range lines {
		byRecord[line.RecordID] = line
	}

	return byRecord, nil
}

// isBankDeleted tells, over the aliases details and tx, whether the bank's deletion is why a marked line is out of the books. The bank's
// deletion of a transaction marks a line at the same moment; one that a person or an approval deleted later has no such line.
func (s *AppDB) isBankDeleted() string {
	return `(details.bank_deleted_at IS NOT NULL AND tx.lifecycle_status = CAST('ACTIVE' AS ` + s.accountingName("transaction_lifecycle_status") + `)
		AND (tx.tombstoned_at IS NULL OR tx.tombstoned_at IN (SELECT bank_deleted_at FROM ` + s.accountingName("import_details") + ` WHERE bank_deleted_at IS NOT NULL)))`
}

func (s *TransactionStore) bankLines(ctx context.Context, condition string, args []any) (lines []transactions.BankLine, err error) {
	rows, err := s.db.query().QueryContext(ctx, `SELECT jr.external_id, jr.transaction_id, jr.tombstoned_at IS NULL, CAST(tx.lifecycle_status AS VARCHAR),
	`+s.db.isBankDeleted()+`,
	`+importDetailsColumns+`
FROM `+s.db.accountingName("import_details")+` details
JOIN `+s.db.accountingName("journal_record")+` jr ON jr.record_id = details.record_id
JOIN `+s.db.accountingName("transaction")+` tx ON tx.transaction_id = jr.transaction_id
WHERE `+condition, args...)
	if err != nil {
		return nil, fmt.Errorf("list bank lines: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); err == nil && closeErr != nil {
			lines, err = nil, fmt.Errorf("close bank line rows: %w", closeErr)
		}
	}()
	for rows.Next() {
		var line transactions.BankLine
		var active, bankDeleted bool
		var lifecycle string
		var details scannedImportDetails
		if err := rows.Scan(append([]any{&line.ID, &line.TransactionID, &active, &lifecycle, &bankDeleted}, details.destinations()...)...); err != nil {
			return nil, fmt.Errorf("scan bank line: %w", err)
		}
		if line.Details, err = details.importDetails(); err != nil {
			return nil, err
		}
		line.RecordID = details.recordID.Int64
		switch {
		case bankDeleted:
			line.State = transactions.BankLineBankDeleted
		case active && lifecycle == enumValue(transactions.LifecycleStatusActive):
			line.State = transactions.BankLineInBooks
		default:
			line.State = transactions.BankLineClosed
		}
		lines = append(lines, line)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bank lines: %w", err)
	}

	return lines, nil
}

// AddImportDetails stores what the bank says about a new bank line.
func (s *TransactionStore) AddImportDetails(ctx context.Context, recordID int64, facts transactions.BankFacts) error {
	if _, err := s.db.query().ExecContext(ctx, `INSERT INTO `+s.db.accountingName("import_details")+` (
	record_id, description, merchant_name, bank_category, status, authorized_date, authorized_at, bank_date, bank_date_at, amount, currency
) VALUES (?, ?, ?, ?, CAST(? AS `+s.db.accountingName("bank_line_status")+`), ?, ?, ?, ?, ?, ?)`, append([]any{recordID}, bankFactArgs(facts)...)...); err != nil {
		return fmt.Errorf("insert import details: %w", err)
	}

	return nil
}

// SetImportDetails replaces what the bank says about a bank line. Its transaction counts as changed, because a read of it shows these.
func (s *TransactionStore) SetImportDetails(ctx context.Context, recordID int64, facts transactions.BankFacts) error {
	return s.updateBankLine(ctx, recordID, "import_details",
		fmt.Sprintf(importDetailsAssignments, s.db.accountingName("bank_line_status")), bankFactArgs(facts)...)
}

// SetBankLineID changes the provider's id on a bank line.
func (s *TransactionStore) SetBankLineID(ctx context.Context, recordID int64, id string) error {
	return s.updateBankLine(ctx, recordID, "journal_record", "external_id = ?", id)
}

// MarkBankDeleted notes that the bank took the line back.
func (s *TransactionStore) MarkBankDeleted(ctx context.Context, recordID int64) error {
	return s.updateBankLine(ctx, recordID, "import_details", "bank_deleted_at = CURRENT_TIMESTAMP")
}

// ForgetBankDeleted takes the id and the import details from the lines that the bank took back from a transaction.
func (s *TransactionStore) ForgetBankDeleted(ctx context.Context, transactionID int64) error {
	return s.forgetBankLines(ctx, `details.bank_deleted_at IS NOT NULL AND jr.transaction_id = ?`, transactionID)
}

// ForgetBankDeletedWithoutAccount does the same for the lines that the bank took back from an account that was deleted since.
func (s *TransactionStore) ForgetBankDeletedWithoutAccount(ctx context.Context) error {
	return s.forgetBankLines(ctx, s.db.isBankDeleted()+` AND jr.account_id IN (`+s.db.deletedIDs("account")+`)`)
}

// forgetBankLines selects by the aliases that isBankDeleted names.
func (s *TransactionStore) forgetBankLines(ctx context.Context, condition string, args ...any) error {
	forgotten := `record_id IN (
	SELECT details.record_id FROM ` + s.db.accountingName("import_details") + ` details
	JOIN ` + s.db.accountingName("journal_record") + ` jr ON jr.record_id = details.record_id
	JOIN ` + s.db.accountingName("transaction") + ` tx ON tx.transaction_id = jr.transaction_id
	WHERE ` + condition + `)`

	return s.db.withTx(ctx, nil, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE `+s.db.accountingName("journal_record")+`
SET external_system = NULL, external_id = NULL, updated_at = CURRENT_TIMESTAMP WHERE `+forgotten, args...); err != nil {
			return fmt.Errorf("free the ids of bank-deleted lines: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+s.db.accountingName("import_details")+` WHERE `+forgotten, args...); err != nil {
			return fmt.Errorf("delete the import details of bank-deleted lines: %w", err)
		}
		return nil
	})
}

func (s *TransactionStore) updateBankLine(ctx context.Context, recordID int64, table string, assignments string, args ...any) error {
	return s.db.withTx(ctx, nil, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE `+s.db.accountingName(table)+` SET `+assignments+`, updated_at = CURRENT_TIMESTAMP WHERE record_id = ?`,
			append(args, recordID)...); err != nil {
			return fmt.Errorf("update the %s of a bank line: %w", table, err)
		}
		return touchTransactionsByRecordIDs(ctx, tx, s.db, []int64{recordID})
	})
}

// MoveBankLines moves the ids and the import details of bank lines between records.
func (s *TransactionStore) MoveBankLines(ctx context.Context, toByFrom map[int64]int64) error {
	from := slices.Sorted(maps.Keys(toByFrom))
	moves := make([]string, 0, len(from))
	var moved []any
	for _, recordID := range from {
		moves = append(moves, "(CAST(? AS INTEGER), CAST(? AS INTEGER))")
		moved = append(moved, recordID, toByFrom[recordID])
	}
	return s.db.withTx(ctx, nil, func(tx *sql.Tx) error {
		// A record on either side of a move takes what is moved to it, which is nothing when it only gives a line away.
		if _, err := tx.ExecContext(ctx, `WITH moves(from_id, to_id) AS (VALUES `+strings.Join(moves, ", ")+`)
UPDATE `+s.db.accountingName("journal_record")+` AS target
SET external_system = taken.external_system, external_id = taken.external_id, updated_at = CURRENT_TIMESTAMP
FROM (
	SELECT touched.record_id, giver.external_system, giver.external_id
	FROM (SELECT from_id AS record_id FROM moves UNION SELECT to_id FROM moves) AS touched
	LEFT JOIN moves ON moves.to_id = touched.record_id
	LEFT JOIN `+s.db.accountingName("journal_record")+` AS giver ON giver.record_id = moves.from_id
) AS taken
WHERE target.record_id = taken.record_id`, moved...); err != nil {
			return fmt.Errorf("move bank line ids: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE `+s.db.accountingName("import_details")+` AS details
SET record_id = moves.to_id, updated_at = CURRENT_TIMESTAMP
FROM (VALUES `+strings.Join(moves, ", ")+`) AS moves(from_id, to_id)
WHERE details.record_id = moves.from_id`, moved...); err != nil {
			return fmt.Errorf("move import details: %w", err)
		}
		return touchTransactionsByRecordIDs(ctx, tx, s.db, append(from, slices.Collect(maps.Values(toByFrom))...))
	})
}

// SetRecordSource changes where a record says it came from.
func (s *TransactionStore) SetRecordSource(ctx context.Context, recordID int64, source transactions.Source) error {
	return s.updateBankLine(ctx, recordID, "journal_record", "source = CAST(? AS "+s.db.accountingName("source")+")", enumValue(source))
}

// TombstoneRecord deletes one record of a transaction that stays.
func (s *TransactionStore) TombstoneRecord(ctx context.Context, recordID int64) error {
	return s.updateBankLine(ctx, recordID, "journal_record", "tombstoned_at = CURRENT_TIMESTAMP")
}

// ReactivateRecord brings back a deleted transaction with one of its records.
func (s *TransactionStore) ReactivateRecord(ctx context.Context, transactionID int64, recordID int64) error {
	if err := s.updateBankLine(ctx, recordID, "journal_record", "tombstoned_at = NULL"); err != nil {
		return err
	}
	if _, err := s.db.query().ExecContext(ctx, `UPDATE `+s.db.accountingName("transaction")+` SET tombstoned_at = NULL WHERE transaction_id = ?`, transactionID); err != nil {
		return fmt.Errorf("reactivate the transaction of a bank line: %w", err)
	}

	return nil
}

// deletedIDs selects the ids of an entity that a person deleted.
func (s *AppDB) deletedIDs(entity string) string {
	return `SELECT ` + entity + `_id FROM ` + s.accountingName(entity) + ` WHERE tombstoned_at IS NOT NULL`
}

// RestoreBankDeleted undoes the deletion of a bank line, and of its transaction when that was deleted too.
func (s *TransactionStore) RestoreBankDeleted(ctx context.Context, transactionID int64, recordID int64) error {
	refersToDeleted := `COALESCE(account_id IN (` + s.db.deletedIDs("account") + `) OR category_id IN (` + s.db.deletedIDs("category") + `)
	OR member_id IN (` + s.db.deletedIDs("member") + `) OR list_has_any(tag_ids, ARRAY(` + s.db.deletedIDs("tag") + `)), FALSE)`

	return s.db.withTx(ctx, nil, func(tx *sql.Tx) error {
		var deletedAt sql.NullTime
		if err := tx.QueryRowContext(ctx, `SELECT tombstoned_at FROM `+s.db.accountingName("transaction")+` WHERE transaction_id = ?`, transactionID).Scan(&deletedAt); err != nil {
			return fmt.Errorf("read when a bank line was deleted: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE `+s.db.accountingName("journal_record")+`
SET tombstoned_at = NULL, updated_at = CURRENT_TIMESTAMP
WHERE transaction_id = ? AND (record_id = ? OR tombstoned_at = ? AND record_id NOT IN (
	SELECT record_id FROM `+s.db.accountingName("import_details")+` WHERE bank_deleted_at IS NOT NULL
) AND NOT `+refersToDeleted+`)`, transactionID, recordID, nullableTimestampArg(nullableTimeFromSQL(deletedAt))); err != nil {
			return fmt.Errorf("restore the records of a bank line: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE `+s.db.accountingName("journal_record")+` SET member_id = NULL, tag_ids = [] WHERE record_id = ? AND `+refersToDeleted, recordID); err != nil {
			return fmt.Errorf("clear the deleted tags and member of a bank line: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE `+s.db.accountingName("transaction")+` SET tombstoned_at = NULL WHERE transaction_id = ?`, transactionID); err != nil {
			return fmt.Errorf("restore the transaction of a bank line: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE `+s.db.accountingName("import_details")+` SET bank_deleted_at = NULL, updated_at = CURRENT_TIMESTAMP WHERE record_id = ?`, recordID); err != nil {
			return fmt.Errorf("clear the bank-deleted mark: %w", err)
		}
		return touchTransactionsByIDs(ctx, tx, s.db, []int64{transactionID})
	})
}

// LatestReconciledAlike finds the newest other transaction with a reconciled bank line that looks like each transaction's own.
func (s *TransactionStore) LatestReconciledAlike(ctx context.Context, transactionIDs []int64) (latest map[int64]int64, err error) {
	rows, err := s.db.query().QueryContext(ctx, `SELECT own.transaction_id, last(tx.transaction_id ORDER BY tx.initiated_date, tx.transaction_id)
FROM `+s.db.accountingName("journal_record")+` own
JOIN `+s.db.accountingName("import_details")+` said ON said.record_id = own.record_id
JOIN `+s.db.accountingName("import_details")+` details
  ON CASE WHEN said.merchant_name IS NULL THEN details.description = said.description ELSE details.merchant_name = said.merchant_name END
JOIN `+s.db.accountingName("journal_record")+` jr ON jr.record_id = details.record_id
JOIN `+s.db.accountingName("transaction")+` tx ON tx.transaction_id = jr.transaction_id
WHERE own.transaction_id IN (`+placeholders(len(transactionIDs))+`)
  AND own.tombstoned_at IS NULL
  AND jr.tombstoned_at IS NULL
  AND jr.transaction_id <> own.transaction_id
  AND jr.reconciliation_status = CAST('RECONCILED' AS `+s.db.accountingName("reconciliation_status")+`)
  AND tx.lifecycle_status = CAST('ACTIVE' AS `+s.db.accountingName("transaction_lifecycle_status")+`)
GROUP BY own.transaction_id`, int64Args(transactionIDs)...)
	if err != nil {
		return nil, fmt.Errorf("find bank lines alike: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); err == nil && closeErr != nil {
			latest, err = nil, fmt.Errorf("close rows of bank lines alike: %w", closeErr)
		}
	}()
	latest = map[int64]int64{}
	for rows.Next() {
		var transactionID, alikeID int64
		if err := rows.Scan(&transactionID, &alikeID); err != nil {
			return nil, fmt.Errorf("scan bank line alike: %w", err)
		}
		latest[transactionID] = alikeID
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bank lines alike: %w", err)
	}

	return latest, nil
}
