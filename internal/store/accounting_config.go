package store

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/accountingconfig"
)

// AccountingConfigStore persists portable section documents in the accounting schema.
type AccountingConfigStore struct{ db *AppDB }

var _ accountingconfig.Repository = (*AccountingConfigStore)(nil)

// NewAccountingConfigStore binds configuration persistence to an accounting database.
func NewAccountingConfigStore(db *AppDB) *AccountingConfigStore {
	return &AccountingConfigStore{db: db}
}

// EnsureDefaults inserts absent registered sections without changing existing documents.
func (s *AccountingConfigStore) EnsureDefaults(ctx context.Context, defaults []accountingconfig.Record) error {
	if len(defaults) == 0 {
		return nil
	}
	return s.db.WithTx(ctx, nil, func(tx *AppDB) error {
		for _, record := range defaults {
			if _, err := tx.query().ExecContext(ctx,
				`INSERT INTO `+tx.accountingName("accounting_config")+` (section, value, revision)
VALUES (?, ?, 1) ON CONFLICT (section) DO NOTHING`, record.Section, string(record.Value)); err != nil {
				return fmt.Errorf("initialize accounting configuration %q: %w", record.Section, err)
			}
		}
		return nil
	})
}

// Get reads one stored section document.
func (s *AccountingConfigStore) Get(ctx context.Context, section string) (accountingconfig.Record, error) {
	return readAccountingConfig(ctx, s.db, section)
}

func readAccountingConfig(ctx context.Context, db *AppDB, section string) (accountingconfig.Record, error) {
	var record accountingconfig.Record
	var value string
	err := db.query().QueryRowContext(ctx,
		`SELECT section, CAST(value AS VARCHAR), revision FROM `+db.accountingName("accounting_config")+` WHERE section = ?`, section,
	).Scan(&record.Section, &value, &record.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		return accountingconfig.Record{}, services.ErrNotFound
	}
	if err != nil {
		return accountingconfig.Record{}, fmt.Errorf("read accounting configuration %q: %w", section, err)
	}
	record.Value = json.RawMessage(value)
	return record, nil
}

// Snapshot reads all persisted sections from one database snapshot.
func (s *AccountingConfigStore) Snapshot(ctx context.Context) ([]accountingconfig.Record, error) {
	var result []accountingconfig.Record
	err := s.db.WithTx(ctx, nil, func(tx *AppDB) error {
		rows, err := tx.query().QueryContext(ctx,
			`SELECT section, CAST(value AS VARCHAR), revision FROM `+tx.accountingName("accounting_config")+` ORDER BY section`)
		if err != nil {
			return fmt.Errorf("list accounting configuration: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var record accountingconfig.Record
			var value string
			if err := rows.Scan(&record.Section, &value, &record.Revision); err != nil {
				return fmt.Errorf("scan accounting configuration: %w", err)
			}
			record.Value = json.RawMessage(value)
			result = append(result, record)
		}
		return rows.Err()
	})
	return result, err
}

// Replace conditionally advances one section revision and preserves exact no-ops.
func (s *AccountingConfigStore) Replace(ctx context.Context, section string, revision int64, value json.RawMessage) (accountingconfig.Record, error) {
	var updated accountingconfig.Record
	err := s.db.WithTx(ctx, nil, func(tx *AppDB) error {
		current, err := readAccountingConfig(ctx, tx, section)
		if err != nil {
			return err
		}
		if current.Revision != revision {
			return services.ErrPreconditionFailed
		}
		if bytes.Equal(current.Value, value) {
			updated = current
			return nil
		}
		result, err := tx.query().ExecContext(ctx,
			`UPDATE `+tx.accountingName("accounting_config")+`
SET value = ?, revision = revision + 1
WHERE section = ? AND revision = ?`, string(value), section, revision)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected != 1 {
			return services.ErrPreconditionFailed
		}
		updated, err = readAccountingConfig(ctx, tx, section)
		return err
	})
	if isDuckDBTransactionConflictError(err) {
		return accountingconfig.Record{}, services.ErrPreconditionFailed
	}
	if err != nil {
		return accountingconfig.Record{}, fmt.Errorf("replace accounting configuration %q: %w", section, err)
	}
	return updated, nil
}
