package runtime_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
)

func TestRotateDatabaseKeys(t *testing.T) {
	old, next := apptest.RotationKeys(t)
	primary := filepath.Join(t.TempDir(), "primary")
	backups := t.TempDir()
	client := apptest.New(t, apptest.WithDatabasePath(primary), apptest.WithDatabaseEncryptionKey(old), apptest.WithAccountingSchema("books"))
	tag := client.Scenario().Tag("Preserved")
	client.Close()
	apptest.New(t, apptest.WithDatabasePath(primary), apptest.WithDatabaseEncryptionKey(old), apptest.WithAccountingSchema("extra_books")).Close()
	backup := filepath.Join(backups, "duplicate")
	if err := os.Link(primary, backup); err != nil {
		t.Fatal(err)
	}
	alias := backup
	if upper := filepath.Join(backups, "DUPLICATE"); exists(upper) {
		alias = upper
	}
	if err := os.Chmod(primary, 0o600); err != nil {
		t.Fatal(err)
	}

	generated, _, err := apptest.RotateDatabaseKeys(t, old, next, primary, backups, alias)
	if err != nil || generated != "" {
		t.Fatalf("supplied-key rotation failed: %v", err)
	}
	for _, path := range []string{primary, backup} {
		if exists(path + ".wal") {
			t.Fatal("rotation left a write-ahead log")
		}
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("unexpected replacement permissions: %v", err)
		}
		if _, err := apptest.NewResult(t, apptest.WithDatabasePath(path), apptest.WithDatabaseEncryptionKey(old)); err == nil {
			t.Fatal("old key still accepted")
		}
		for _, schema := range []string{"books", "extra_books"} {
			restored := apptest.New(t, apptest.WithDatabasePath(path), apptest.WithDatabaseEncryptionKey(next),
				apptest.WithAccountingSchema(schema), apptest.WithStartupValidation("full"), apptest.WithExpectedMigrationState(false))
			if schema == "books" {
				assertTagFQN(t, restored, tag.TagId, "Preserved")
				restored.Scenario().Tag("After")
			}
			restored.Close()
		}
	}
	unchanged := snapshotFiles(t, primary, backup)
	_, status, err := apptest.RotateDatabaseKeys(t, old, next, primary, backups)
	if err != nil || status["primary"] != "skipped: already rotated" || status["duplicate"] != "skipped: already rotated" {
		t.Fatalf("retry: %v, %v", status, err)
	}
	unchanged()
}

func TestRotationPreservesOlderSchemas(t *testing.T) {
	old, _ := apptest.RotationKeys(t)
	for _, version := range []int{13, 21} {
		t.Run(fmt.Sprint(version), func(t *testing.T) {
			dir := t.TempDir()
			archive, plain, foreign := apptest.EncryptedRotationFixtures(t, dir, version, old)
			note := filepath.Join(dir, "note")
			if err := os.WriteFile(note, []byte("unrelated"), 0o600); err != nil {
				t.Fatal(err)
			}
			unchanged := snapshotFiles(t, note, plain, foreign)
			alias := archive
			if decomposed := filepath.Join(dir, "cafe\u0301"); exists(decomposed) {
				alias = decomposed
			}
			key, status, err := apptest.RotateDatabaseKeys(t, old, "", dir, alias)
			if err != nil || key == "" || status["foreign.duckdb"] != "skipped: not Mina" ||
				status[filepath.Base(plain)] != "skipped: plaintext" || status["note"] != "skipped: not DuckDB" {
				t.Fatalf("mixed batch: %v, %v", status, err)
			}
			unchanged()
			apptest.New(t, apptest.WithDatabasePath(archive), apptest.WithDatabaseEncryptionKey(key),
				apptest.WithAccountingSchema("main"), apptest.WithExpectedMigrationState(true), apptest.WithStartupValidation("full")).Close()
		})
	}
}

func TestRotationPreflightProtectsBatch(t *testing.T) {
	old, other := apptest.RotationKeys(t)
	first, second := filepath.Join(t.TempDir(), "first"), filepath.Join(t.TempDir(), "second")
	apptest.New(t, apptest.WithDatabasePath(first), apptest.WithDatabaseEncryptionKey(old)).Close()
	apptest.New(t, apptest.WithDatabasePath(second), apptest.WithDatabaseEncryptionKey(other)).Close()
	unchanged := snapshotFiles(t, first, second)
	if key, _, err := apptest.RotateDatabaseKeys(t, old, "", first, second); err == nil || key != "" {
		t.Fatal("wrong key did not stop preflight")
	}
	if _, _, err := apptest.RotateDatabaseKeys(t, old, old, first); err == nil {
		t.Fatal("accepted unchanged key")
	}
	if err := os.WriteFile(first+".wal", []byte("pending"), 0o600); err != nil {
		t.Fatal(err)
	}
	if key, _, err := apptest.RotateDatabaseKeys(t, old, "", first); err == nil || !strings.Contains(err.Error(), "write-ahead log") || key != "" {
		t.Fatal("pending log did not stop preflight")
	}
	unchanged()
}

func TestResumePartialKeyRotation(t *testing.T) {
	if os.Geteuid() <= 0 {
		t.Skip("requires Unix directory permissions")
	}
	old, _ := apptest.RotationKeys(t)
	locked := t.TempDir()
	paths := []string{filepath.Join(t.TempDir(), "first"), filepath.Join(locked, "second"), filepath.Join(t.TempDir(), "last")}
	for _, path := range paths {
		apptest.New(t, apptest.WithDatabasePath(path), apptest.WithDatabaseEncryptionKey(old)).Close()
	}
	if err := os.Chmod(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	untouched := snapshotFiles(t, paths[1:]...)
	key, status, err := apptest.RotateDatabaseKeys(t, old, "", paths...)
	if err == nil || key == "" || status["first"] != "rotated" || status["last"] != "not attempted" {
		t.Fatalf("unexpected partial outcome: %v", status)
	}
	untouched()
	if err := os.Chmod(locked, 0o700); err != nil {
		t.Fatal(err)
	}
	_, status, err = apptest.RotateDatabaseKeys(t, old, key, paths...)
	if err != nil || status["first"] != "skipped: already rotated" {
		t.Fatalf("resume: %v, %v", status, err)
	}
	for _, path := range paths {
		apptest.New(t, apptest.WithDatabasePath(path), apptest.WithDatabaseEncryptionKey(key), apptest.WithExpectedMigrationState(false)).Close()
		if matches, err := filepath.Glob(filepath.Join(filepath.Dir(path), ".mina-rotate-*")); err != nil || len(matches) != 0 {
			t.Fatal("rotation left staging files")
		}
	}
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func snapshotFiles(t *testing.T, paths ...string) func() {
	t.Helper()
	before := map[string][]byte{}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		before[path] = data
	}
	return func() {
		t.Helper()
		for path, data := range before {
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(data, after) {
				t.Fatalf("%s changed unexpectedly", path)
			}
		}
	}
}
