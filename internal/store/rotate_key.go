package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"

	"github.com/mishamsk/mina/internal/services/keyrotation"
)

// RotationDatabases opens encrypted DuckDB files without application startup or migrations.
type RotationDatabases struct {
	CurrentKey          string
	HTTPFSExtensionPath string
}

// Inspect returns a skip reason for foreign or already rotated databases.
func (d RotationDatabases) Inspect(ctx context.Context, path, next string) (string, error) {
	db, err := OpenInMemory(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = db.Close() }()
	already := false
	if !attachRotationSource(ctx, db, path, d.CurrentKey) {
		if next == "" || !attachRotationSource(ctx, db, path, next) {
			return "", errors.New("cannot open encrypted database: check the key and stop any writers")
		}
		already = true
	}
	ok, err := hasMinaSchema(ctx, db)
	if err != nil {
		return "", errors.New("cannot inspect database catalog")
	}
	if !ok {
		return "not Mina", nil
	}
	if already {
		return "already rotated", nil
	}
	return "", nil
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

// Open holds a read-only attachment through the caller's file replacement.
func (d RotationDatabases) Open(ctx context.Context, path, next string) (keyrotation.Source, error) {
	db, err := OpenInMemory(ctx)
	if err != nil {
		return nil, err
	}
	request := AppDBOpenRequest{Path: path, EncryptionKey: next, HTTPFSExtensionPath: d.HTTPFSExtensionPath}
	if err := prepareEncryptedDatabaseSupport(ctx, db, request); err != nil {
		_ = db.Close()
		return nil, errors.New("cannot load httpfs for encrypted writes")
	}
	if !attachRotationSource(ctx, db, path, d.CurrentKey) {
		_ = db.Close()
		return nil, errors.New("cannot reopen source read-only")
	}
	return &rotationSource{db: db, next: next}, nil
}

type rotationSource struct {
	db   *sql.DB
	next string
}

func (s *rotationSource) Close() error { return s.db.Close() }

func (s *rotationSource) CopyTo(ctx context.Context, path string) error {
	db, key := s.db, s.next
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
