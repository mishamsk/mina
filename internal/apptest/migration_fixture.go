package apptest

import (
	"compress/gzip"
	"embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/runtime"
)

//go:embed testdata/migrations/*.duckdb.gz
var migrationFixtures embed.FS

// NewWithUnreadablePage opens an encrypted fixture containing a stored document that page PUT rejects.
func NewWithUnreadablePage(t *testing.T, id string) *Client {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pages.duckdb")
	options := alteredFixtureOptions(path)
	New(t, options...).Close()
	alterFixture(t, path, `INSERT INTO fixture.main.page VALUES (?, '{}')`, id)
	return New(t, options...)
}

const alteredFixtureKey = "altered-fixture-key"

func alteredFixtureOptions(path string) []Option {
	return []Option{WithDatabasePath(path), WithAccountingSchema("main"), WithDatabaseEncryptionKey(alteredFixtureKey)}
}

// alterFixture changes the closed database of alteredFixtureOptions, which the statement names fixture.main.
func alterFixture(t *testing.T, path string, statement string, args ...any) {
	t.Helper()
	process, err := OpenProcessDB(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = process.Close() }()
	attach := "ATTACH '" + strings.ReplaceAll(path, "'", "''") + "' AS fixture (ENCRYPTION_KEY '" + alteredFixtureKey + "')"
	if _, err := process.db.ExecContext(t.Context(), attach); err != nil {
		t.Fatal("cannot attach encrypted fixture")
	}
	if _, err := process.db.ExecContext(t.Context(), statement, args...); err != nil {
		t.Fatal(err)
	}
	if _, err := process.db.ExecContext(t.Context(), "DETACH fixture"); err != nil {
		t.Fatal(err)
	}
}

// NewFromMigrationFixture creates an in-process client after upgrading and fully validating an archived database from schemaVersion.
func NewFromMigrationFixture(t *testing.T, schemaVersion int) *Client {
	t.Helper()
	if schemaVersion < 1 {
		t.Fatalf("migration fixture schema version must be positive, got %d", schemaVersion)
	}
	databasePath, err := extractMigrationFixture(t.TempDir(), schemaVersion)
	if err != nil {
		t.Fatalf("extract migration fixture for schema version %d: %v", schemaVersion, err)
	}

	return New(t, func(opts *clientOptions) {
		opts.config.DatabasePath = databasePath
		opts.config.AccountingSchema = runtime.AttachedAccountingSchema
		opts.config.StartupValidation = "full"
		opts.runtimeOptions.ExecutionProfile = runtime.ExecutionProfileMigration
	}, WithDuckDBTimeZone("America/New_York"))
}

func extractMigrationFixture(directory string, schemaVersion int) (string, error) {
	fixtureName := fmt.Sprintf("v%05d.duckdb", schemaVersion)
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
