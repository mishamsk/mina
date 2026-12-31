package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/pages"
)

// PageStore persists one page definition document per page ID in the accounting schema.
type PageStore struct{ db *AppDB }

var _ pages.Repository = (*PageStore)(nil)

// NewPageStore binds page persistence to an accounting database.
func NewPageStore(db *AppDB) *PageStore {
	return &PageStore{db: db}
}

// Get reads the stored document for one page ID.
func (s *PageStore) Get(ctx context.Context, id string) (json.RawMessage, error) {
	var definition string
	err := s.db.query().QueryRowContext(ctx,
		`SELECT CAST(definition AS VARCHAR) FROM `+s.db.accountingName("page")+` WHERE page_id = ?`, id,
	).Scan(&definition)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, services.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read page %q: %w", id, err)
	}
	return json.RawMessage(definition), nil
}

// List reads every stored document ordered by page ID.
func (s *PageStore) List(ctx context.Context) ([]pages.StoredPage, error) {
	rows, err := s.db.query().QueryContext(ctx,
		`SELECT page_id, CAST(definition AS VARCHAR) FROM `+s.db.accountingName("page")+` ORDER BY page_id`)
	if err != nil {
		return nil, fmt.Errorf("list pages: %w", err)
	}
	defer func() { _ = rows.Close() }()
	result := []pages.StoredPage{}
	for rows.Next() {
		var page pages.StoredPage
		var definition string
		if err := rows.Scan(&page.ID, &definition); err != nil {
			return nil, fmt.Errorf("scan page: %w", err)
		}
		page.Definition = json.RawMessage(definition)
		result = append(result, page)
	}
	return result, rows.Err()
}

// Put creates or replaces the document for one page ID in one upsert.
func (s *PageStore) Put(ctx context.Context, id string, definition json.RawMessage) error {
	_, err := s.db.query().ExecContext(ctx,
		`INSERT INTO `+s.db.accountingName("page")+` (page_id, definition) VALUES (?, ?)
ON CONFLICT (page_id) DO UPDATE SET definition = excluded.definition`, id, string(definition))
	if err != nil {
		return fmt.Errorf("store page %q: %w", id, err)
	}
	return nil
}

// Delete removes the document for one page ID.
func (s *PageStore) Delete(ctx context.Context, id string) error {
	result, err := s.db.query().ExecContext(ctx, `DELETE FROM `+s.db.accountingName("page")+` WHERE page_id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete page %q: %w", id, err)
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete page %q: %w", id, err)
	}
	if deleted == 0 {
		return services.ErrNotFound
	}
	return nil
}

// References reads the active accounts, categories, tags, members and recurring definitions, hidden rows included, and
// every stored recurring definition ID, from one snapshot, with those of the given ledger IDs that are not deleted.
func (s *PageStore) References(ctx context.Context, ledger pages.LedgerIDs) (pages.References, error) {
	var refs pages.References
	err := s.db.WithTx(ctx, nil, func(tx *AppDB) error {
		reads := []struct {
			table, id, name string
			target          *[]pages.Entity
		}{
			{"account", "account_id", "fqn", &refs.Accounts},
			{"category", "category_id", "fqn", &refs.Categories},
			{"tag", "tag_id", "fqn", &refs.Tags},
			{"member", "member_id", "name", &refs.Members},
			{"recurring_definition", "recurring_definition_id", "fqn", &refs.RecurringDefinitions},
		}
		for _, read := range reads {
			entities, err := readPageReferenceEntities(ctx, tx, read.table, read.id, read.name)
			if err != nil {
				return err
			}
			*read.target = entities
		}
		var err error
		if refs.RecurringDefinitionIDs, err = readIDs(ctx, tx, `SELECT recurring_definition_id FROM `+tx.accountingName("recurring_definition")); err != nil {
			return fmt.Errorf("read recurring definition IDs: %w", err)
		}
		if len(ledger.Transactions) > 0 {
			query := `SELECT transaction_id FROM ` + tx.accountingName("transaction") + ` WHERE tombstoned_at IS NULL AND transaction_id IN (` + placeholders(len(ledger.Transactions)) + `)`
			if refs.Transactions, err = readIDs(ctx, tx, query, int64Args(ledger.Transactions)...); err != nil {
				return fmt.Errorf("read named transactions: %w", err)
			}
		}
		if len(ledger.Records) > 0 {
			query := `SELECT jr.record_id FROM ` + tx.accountingName("journal_record") + ` jr JOIN ` + tx.accountingName("transaction") + ` tx ON tx.transaction_id = jr.transaction_id
WHERE jr.tombstoned_at IS NULL AND tx.tombstoned_at IS NULL AND jr.record_id IN (` + placeholders(len(ledger.Records)) + `)`
			if refs.Records, err = readIDs(ctx, tx, query, int64Args(ledger.Records)...); err != nil {
				return fmt.Errorf("read named records: %w", err)
			}
		}
		return nil
	})
	return refs, err
}

func readIDs(ctx context.Context, db *AppDB, query string, args ...any) ([]int64, error) {
	rows, err := db.query().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func readPageReferenceEntities(ctx context.Context, db *AppDB, table string, idColumn string, nameColumn string) ([]pages.Entity, error) {
	rows, err := db.query().QueryContext(ctx,
		`SELECT `+idColumn+`, "`+nameColumn+`" FROM `+db.accountingName(table)+` WHERE tombstoned_at IS NULL`)
	if err != nil {
		return nil, fmt.Errorf("read active %s references: %w", table, err)
	}
	defer func() { _ = rows.Close() }()
	result := []pages.Entity{}
	for rows.Next() {
		var entity pages.Entity
		if err := rows.Scan(&entity.ID, &entity.Name); err != nil {
			return nil, fmt.Errorf("scan %s reference: %w", table, err)
		}
		result = append(result, entity)
	}
	return result, rows.Err()
}
