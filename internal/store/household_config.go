package store

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/householdconfig"
	"github.com/mishamsk/mina/internal/services/initialization"
)

// HouseholdConfigStore persists household config section documents in the accounting schema.
type HouseholdConfigStore struct{ db *AppDB }

var _ householdconfig.Repository = (*HouseholdConfigStore)(nil)

// NewHouseholdConfigStore binds configuration persistence to an accounting database.
func NewHouseholdConfigStore(db *AppDB) *HouseholdConfigStore {
	return &HouseholdConfigStore{db: db}
}

// EnsureDefaults inserts absent registered sections without changing existing documents.
func (s *HouseholdConfigStore) EnsureDefaults(ctx context.Context, defaults []householdconfig.Record) error {
	if len(defaults) == 0 {
		return nil
	}
	return s.db.WithTx(ctx, nil, func(tx *AppDB) error {
		for _, record := range defaults {
			if _, err := tx.query().ExecContext(ctx,
				`INSERT INTO `+tx.accountingName("household_config")+` (section, value, revision)
VALUES (?, ?, 1) ON CONFLICT (section) DO NOTHING`, record.Section, string(record.Value)); err != nil {
				return fmt.Errorf("initialize household config %q: %w", record.Section, err)
			}
		}
		return nil
	})
}

// Get reads one stored section document.
func (s *HouseholdConfigStore) Get(ctx context.Context, section string) (householdconfig.Record, error) {
	return readHouseholdConfig(ctx, s.db, section)
}

func readHouseholdConfig(ctx context.Context, db *AppDB, section string) (householdconfig.Record, error) {
	var record householdconfig.Record
	var value string
	err := db.query().QueryRowContext(ctx,
		`SELECT section, CAST(value AS VARCHAR), revision FROM `+db.accountingName("household_config")+` WHERE section = ?`, section,
	).Scan(&record.Section, &value, &record.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		return householdconfig.Record{}, services.ErrNotFound
	}
	if err != nil {
		return householdconfig.Record{}, fmt.Errorf("read household config %q: %w", section, err)
	}
	record.Value = json.RawMessage(value)
	return record, nil
}

// Snapshot reads all persisted sections from one database snapshot.
func (s *HouseholdConfigStore) Snapshot(ctx context.Context) ([]householdconfig.Record, error) {
	rows, err := s.db.query().QueryContext(ctx,
		`SELECT section, CAST(value AS VARCHAR), revision FROM `+s.db.accountingName("household_config")+` ORDER BY section`)
	if err != nil {
		return nil, fmt.Errorf("list household config: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var result []householdconfig.Record
	for rows.Next() {
		var record householdconfig.Record
		var value string
		if err := rows.Scan(&record.Section, &value, &record.Revision); err != nil {
			return nil, fmt.Errorf("scan household config: %w", err)
		}
		record.Value = json.RawMessage(value)
		result = append(result, record)
	}
	return result, rows.Err()
}

// Replace conditionally advances one section revision and preserves exact no-ops.
func (s *HouseholdConfigStore) Replace(ctx context.Context, section string, revision int64, value json.RawMessage) (householdconfig.Record, error) {
	var updated householdconfig.Record
	err := s.db.WithTx(ctx, nil, func(tx *AppDB) error {
		current, err := readHouseholdConfig(ctx, tx, section)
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
		_, err = tx.query().ExecContext(ctx,
			`UPDATE `+tx.accountingName("household_config")+`
SET value = ?, revision = revision + 1
WHERE section = ?`, string(value), section)
		if err != nil {
			return err
		}
		updated, err = readHouseholdConfig(ctx, tx, section)
		return err
	})
	if isDuckDBTransactionConflictError(err) {
		return householdconfig.Record{}, services.ErrPreconditionFailed
	}
	if err != nil {
		return householdconfig.Record{}, fmt.Errorf("replace household config %q: %w", section, err)
	}
	return updated, nil
}

// InsertSetup creates both immutable sections in one statement.
func (s *HouseholdConfigStore) InsertSetup(ctx context.Context, c initialization.Codes) error {
	_, err := s.db.query().ExecContext(ctx, `INSERT INTO `+s.db.accountingName("household_config")+`(section,value,revision) VALUES
('base-currency',json_object('currency',?),1),('inflation-country',json_object('country',?),1)`, c.BaseCurrency, c.InflationCountry)
	return err
}
