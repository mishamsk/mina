package store

import (
	"context"
	"fmt"

	"github.com/mishamsk/mina/internal/services/bankfeeds"
)

// ReadingPositionStore persists how far each connection's changes were read.
type ReadingPositionStore struct {
	db *AppDB
}

var _ bankfeeds.ReadingPositions = (*ReadingPositionStore)(nil)

// NewReadingPositionStore binds reading-position persistence to an accounting database.
func NewReadingPositionStore(db *AppDB) *ReadingPositionStore {
	return &ReadingPositionStore{db: db}
}

// Delete removes the position of a connection, if it has one.
func (s *ReadingPositionStore) Delete(ctx context.Context, providerID string, connectionHandle string) error {
	if _, err := s.db.query().ExecContext(ctx, `DELETE FROM `+s.db.accountingName("reading_position")+`
WHERE provider = ? AND connection_handle = ?`, providerID, connectionHandle); err != nil {
		return fmt.Errorf("delete reading position: %w", err)
	}

	return nil
}
