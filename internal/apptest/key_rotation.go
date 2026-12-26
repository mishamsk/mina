package apptest

import (
	"context"
	"crypto/rand"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/appconfig"
	"github.com/mishamsk/mina/internal/runtime"
)

// RotationKeys isolates DuckDB's extension directory and returns disposable credentials.
func RotationKeys(t *testing.T) (current, next string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	return rand.Text(), rand.Text()
}

// RotateDatabaseKeys runs offline administration on test-owned paths. An empty
// replacement requests generation, including when a later replacement fails.
func RotateDatabaseKeys(t *testing.T, current, next string, paths ...string) (string, map[string]string, error) {
	t.Helper()
	t.Setenv(appconfig.DatabaseEncryptionKeyEnvironment, current)
	var variable, generated string
	if next != "" {
		variable = "TEST_REPLACEMENT_KEY"
		t.Setenv(variable, next)
	}
	results := make(map[string]string)
	err := runtime.RotateDatabaseKeys(t.Context(), paths, variable, func(key string) error {
		if next != "" || generated != "" {
			t.Fatal("unexpected key publication")
		}
		generated = key
		return nil
	}, func(path, status string) { results[filepath.Base(path)] = status })
	return generated, results, err
}

// EncryptedRotationFixtures wraps an archived database without starting Mina
// and creates an unrelated encrypted database using the same key.
func EncryptedRotationFixtures(t *testing.T, directory string, version int, key string) (archive, plain, foreign string) {
	t.Helper()
	plain, err := extractMigrationFixture(directory, version)
	if err != nil {
		t.Fatal(err)
	}
	archive = filepath.Join(directory, "café")
	foreign = filepath.Join(directory, "foreign.duckdb")
	process, err := OpenProcessDB(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = process.Close() }()
	literal := func(value string) string { return "'" + strings.ReplaceAll(value, "'", "''") + "'" }
	options := " (ENCRYPTION_KEY " + literal(key) + ")"
	for _, statement := range []string{
		"INSTALL httpfs", "LOAD httpfs",
		"ATTACH " + literal(plain) + " AS fixture (READ_ONLY)",
		"ATTACH " + literal(archive) + " AS older" + options,
		"COPY FROM DATABASE fixture TO older",
		"DETACH older",
		"ATTACH " + literal(foreign) + " AS otherdb" + options,
		"CREATE TABLE otherdb.schema_version(id INTEGER, version_id BIGINT, is_applied BOOLEAN, tstamp TIMESTAMP)",
		"DETACH otherdb",
	} {
		if _, err := process.db.ExecContext(t.Context(), statement); err != nil {
			t.Fatal("cannot prepare encrypted rotation fixtures")
		}
	}
	return archive, plain, foreign
}

// WithExpectedMigrationState checks the existing schema before startup can upgrade it.
func WithExpectedMigrationState(pending bool) Option {
	return func(opts *clientOptions) {
		opts.runtimeOptions.BeforeMigrate = func(_ context.Context, state runtime.DatabaseState) error {
			if !state.ExistingFile || !state.SchemaExists || state.PendingMigrations != pending {
				return errors.New("unexpected schema state before migration")
			}
			return nil
		}
	}
}
