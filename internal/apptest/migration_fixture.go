package apptest

import (
	"compress/gzip"
	"embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/mishamsk/mina/internal/runtime"
)

//go:embed testdata/migrations/*.duckdb.gz
var migrationFixtures embed.FS

// NewFromMigrationFixture creates an in-process client after upgrading and fully validating an archived database from schemaVersion.
func NewFromMigrationFixture(t *testing.T, schemaVersion int, options ...Option) *Client {
	t.Helper()
	if schemaVersion < 1 {
		t.Fatalf("migration fixture schema version must be positive, got %d", schemaVersion)
	}
	defaults := []Option{WithFreshHousehold(), WithAccountingSchema(runtime.AttachedAccountingSchema), WithDuckDBTimeZone("America/New_York")}
	options = append(defaults, options...)
	return New(t, append(options, func(opts *clientOptions) {
		databasePath, err := extractMigrationFixture(t.TempDir(), schemaVersion, opts.migrationFixtureSuffix)
		if err != nil {
			t.Fatalf("extract migration fixture for schema version %d: %v", schemaVersion, err)
		}
		opts.config.DatabasePath = databasePath
		opts.config.StartupValidation = "full"
		opts.runtimeOptions.ExecutionProfile = runtime.ExecutionProfileMigration
	})...)
}

// WithEmptyMigrationFixture selects the archived predecessor without household writes.
func WithEmptyMigrationFixture() Option {
	return func(opts *clientOptions) { opts.migrationFixtureSuffix = "-empty" }
}

func extractMigrationFixture(directory string, schemaVersion int, suffix string) (string, error) {
	fixtureName := fmt.Sprintf("v%05d%s.duckdb", schemaVersion, suffix)
	archive, err := migrationFixtures.Open(filepath.Join("testdata", "migrations", fixtureName+".gz"))
	if err != nil {
		return "", err
	}
	defer func() {
		_ = archive.Close()
	}()

	reader, err := gzip.NewReader(archive)
	if err != nil {
		return "", fmt.Errorf("open gzip archive: %w", err)
	}
	defer func() {
		_ = reader.Close()
	}()

	databasePath := filepath.Join(directory, fixtureName)
	database, err := os.OpenFile(databasePath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", fmt.Errorf("create database copy: %w", err)
	}
	if _, err := io.Copy(database, reader); err != nil {
		_ = database.Close()
		return "", fmt.Errorf("extract database copy: %w", err)
	}
	if err := database.Close(); err != nil {
		return "", fmt.Errorf("close database copy: %w", err)
	}

	return databasePath, nil
}
