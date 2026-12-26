package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
)

// RotationSource identifies a verified encrypted Mina file at preflight.
type RotationSource struct {
	path string
	info os.FileInfo
}

// Path returns the original file to report in batch results.
func (s *RotationSource) Path() string { return s.path }

// InspectRotationSource checks an absolute local path without opening an app.
// A nil source with no error carries a reason to skip this file.
func InspectRotationSource(ctx context.Context, path, current, next string) (*RotationSource, string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, "", err
	}
	if !info.Mode().IsRegular() {
		return nil, "", errors.New("not a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	// DuckDB MainHeader: checksum, magic, storage version, then flags[0].
	var header [21]byte
	_, err = io.ReadFull(f, header[:])
	_ = f.Close()
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, "", err
	}
	if string(header[8:12]) != "DUCK" {
		return nil, "not DuckDB", nil
	}
	if err != nil {
		return nil, "", errors.New("truncated DuckDB header")
	}
	if header[20]&1 == 0 {
		return nil, "plaintext", nil
	}
	// DuckDB inserts WAL suffixes before query strings in paths.
	if strings.Contains(path, "?") {
		return nil, "", errors.New("unsupported '?' in database path")
	}
	if err := checkNoWAL(path); err != nil {
		return nil, "", err
	}

	db, err := OpenInMemory(ctx)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = db.Close() }()
	already := false
	if !attachRotationSource(ctx, db, path, current) {
		if next == "" || !attachRotationSource(ctx, db, path, next) {
			return nil, "", errors.New("cannot open encrypted database: check the key and stop any writers")
		}
		already = true
	}
	ok, err := hasMinaSchema(ctx, db)
	if err != nil {
		return nil, "", errors.New("cannot inspect database catalog")
	}
	if !ok {
		return nil, "not Mina", nil
	}
	if already {
		return nil, "already rotated", nil
	}
	return &RotationSource{path: path, info: info}, "", nil
}

func checkNoWAL(path string) error {
	for _, suffix := range []string{".wal", ".wal.checkpoint", ".wal.recovery"} {
		if _, err := os.Lstat(path + suffix); !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("possible write-ahead log %q: recover the database with its current key and stop Mina cleanly, or select completed backups explicitly", path+suffix)
		}
	}
	return nil
}

// DuckDB diagnostics can include the ATTACH statement and its key.
func attachRotationSource(ctx context.Context, db *sql.DB, path, key string) bool {
	_, err := db.ExecContext(ctx, "ATTACH "+quoteStringLiteral(path)+" AS rotation_src"+attachOptions(true, key))
	return err == nil
}

func hasMinaSchema(ctx context.Context, db *sql.DB) (bool, error) {
	rows, err := db.QueryContext(ctx, `
SELECT schema_name FROM duckdb_tables()
WHERE database_name = 'rotation_src'
  AND table_name IN ('schema_version', 'account', 'transaction', 'journal_record')
  AND schema_name IN (SELECT schema_name FROM duckdb_sequences()
                      WHERE database_name = 'rotation_src' AND sequence_name = 'primary_key_gen_seq')
GROUP BY schema_name HAVING count(*) = 4`)
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	var schemas []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return false, err
		}
		schemas = append(schemas, name)
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	for _, schema := range schemas {
		shape, err := versionTableShape(ctx, db, "rotation_src", schema)
		if err != nil {
			return false, err
		}
		if shape != schemaVersionTableUnknown {
			return true, nil
		}
	}
	return false, nil
}

// Rotate holds DuckDB's read lock until the verified copy replaces the original.
func (s *RotationSource) Rotate(ctx context.Context, current, next, extension string) error {
	if err := s.checkUnchanged(); err != nil {
		return err
	}
	db, err := OpenInMemory(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	request := AppDBOpenRequest{Path: s.path, EncryptionKey: next, HTTPFSExtensionPath: extension}
	if err := prepareEncryptedDatabaseSupport(ctx, db, request); err != nil {
		return errors.New("cannot load httpfs for encrypted writes")
	}
	if !attachRotationSource(ctx, db, s.path, current) {
		return errors.New("cannot reopen source read-only")
	}
	dir := filepath.Dir(s.path)
	stage, err := os.MkdirTemp(dir, ".mina-rotate-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	target := filepath.Join(stage, "copy.duckdb")
	if err := copyForRotation(ctx, db, target, next); err != nil {
		return err
	}
	if err := os.Chmod(target, s.info.Mode().Perm()); err != nil {
		return err
	}
	if err := syncPath(target); err != nil {
		return err
	}
	if err := s.checkUnchanged(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(target, s.path); err != nil {
		return err
	}
	if err := syncPath(dir); err != nil {
		return fmt.Errorf("key rotated but directory sync failed: %w", err)
	}
	return nil
}

func (s *RotationSource) checkUnchanged() error {
	info, err := os.Lstat(s.path)
	if err != nil {
		return err
	}
	if !os.SameFile(info, s.info) || info.Size() != s.info.Size() || !info.ModTime().Equal(s.info.ModTime()) || info.Mode() != s.info.Mode() {
		return errors.New("source changed since preflight")
	}
	return checkNoWAL(s.path)
}

func syncPath(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return f.Sync()
}

func copyForRotation(ctx context.Context, db *sql.DB, path, key string) error {
	attach := "ATTACH " + quoteStringLiteral(path) + " AS rotation_dst"
	if _, err := db.ExecContext(ctx, attach+attachOptions(false, key)); err != nil {
		return errors.New("cannot create encrypted copy")
	}
	for _, statement := range []string{
		"COPY FROM DATABASE rotation_src TO rotation_dst",
		"CHECKPOINT rotation_dst",
		"DETACH rotation_dst",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("writing encrypted copy: %w", err)
		}
	}
	if err := checkNoWAL(path); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, attach+attachOptions(true, key)); err != nil {
		return errors.New("cannot reopen copy with replacement key")
	}
	source, err := tableCounts(ctx, db, "rotation_src")
	if err != nil {
		return errors.New("cannot verify source tables")
	}
	target, err := tableCounts(ctx, db, "rotation_dst")
	if err != nil || !maps.Equal(source, target) {
		return errors.New("cannot verify copied tables and row counts")
	}
	if _, err := db.ExecContext(ctx, "DETACH rotation_dst"); err != nil {
		return errors.New("cannot detach verified copy")
	}
	return nil
}

func tableCounts(ctx context.Context, db *sql.DB, catalog string) (map[string]int64, error) {
	rows, err := db.QueryContext(ctx, "SELECT schema_name, table_name FROM duckdb_tables() WHERE database_name = ?", catalog)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	counts := map[string]int64{}
	for rows.Next() {
		var schema, table string
		if err := rows.Scan(&schema, &table); err != nil {
			return nil, err
		}
		counts[QuoteIdentifier(schema)+"."+QuoteIdentifier(table)] = 0
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for name := range counts {
		var count int64
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM "+catalog+"."+name).Scan(&count); err != nil {
			return nil, err
		}
		counts[name] = count
	}
	return counts, nil
}
