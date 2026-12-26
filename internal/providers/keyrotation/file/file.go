// Package file owns local file discovery and replacement for offline key rotation.
package file

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mishamsk/mina/internal/services/keyrotation"
)

// Provider tracks file identities for one rotation batch.
type Provider struct {
	original map[string]os.FileInfo
	done     []os.FileInfo
}

// Candidates returns encrypted DuckDB paths and snapshots their file identities.
func (p *Provider) Candidates(paths []string, report func(path, status string)) ([]string, error) {
	files, err := rotationFiles(paths, report)
	if err != nil {
		return nil, err
	}
	p.original = make(map[string]os.FileInfo)
	var candidates []string
	for _, path := range files {
		skip, err := p.inspect(path)
		if err != nil {
			return nil, fmt.Errorf("preflight %q: %w (no files replaced)", path, err)
		}
		if skip != "" {
			report(path, "skipped: "+skip)
			continue
		}
		candidates = append(candidates, path)
	}
	return candidates, nil
}

func rotationFiles(paths []string, report func(string, string)) ([]string, error) {
	var files []string
	seen := make(map[string]bool)
	add := func(path string) {
		if !seen[path] {
			files = append(files, path)
			seen[path] = true
		}
	}
	for _, path := range paths {
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		// Resolve parent symlinks before cleaning ".." in a user path.
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			return nil, err
		}
		abs, err := filepath.Abs(resolved)
		if err != nil {
			return nil, err
		}
		if info.Mode().IsRegular() {
			add(abs)
			continue
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%q: expected a regular file or directory", path)
		}
		entries, err := os.ReadDir(abs)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			name := filepath.Join(abs, entry.Name())
			if entry.Type().IsRegular() {
				add(name)
			} else {
				report(name, "skipped: not a regular file")
			}
		}
	}
	return files, nil
}

func (p *Provider) inspect(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("not a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	// DuckDB MainHeader: checksum, magic, storage version, then flags[0].
	var header [21]byte
	_, err = io.ReadFull(f, header[:])
	_ = f.Close()
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", err
	}
	if string(header[8:12]) != "DUCK" {
		return "not DuckDB", nil
	}
	if err != nil {
		return "", errors.New("truncated DuckDB header")
	}
	if header[20]&1 == 0 {
		return "plaintext", nil
	}
	// DuckDB inserts WAL suffixes before query strings in paths.
	if strings.Contains(path, "?") {
		return "", errors.New("unsupported '?' in database path")
	}
	if err := checkNoWAL(path); err != nil {
		return "", err
	}

	p.original[path] = info
	return "", nil
}

func checkNoWAL(path string) error {
	for _, suffix := range []string{".wal", ".wal.checkpoint", ".wal.recovery"} {
		if _, err := os.Lstat(path + suffix); !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("possible write-ahead log %q: recover the database with its current key and stop Mina cleanly, or select completed backups explicitly", path+suffix)
		}
	}
	return nil
}

// Replaced checks identity after the swap. Aliases now name the new file,
// while a separate hard link still needs its own replacement.
func (p *Provider) Replaced(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && slices.ContainsFunc(p.done, func(previous os.FileInfo) bool { return os.SameFile(previous, info) })
}

// Replace installs a verified encrypted copy on the same filesystem.
func (p *Provider) Replace(ctx context.Context, path string, source keyrotation.Source) error {
	if err := p.checkUnchanged(path); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	stage, err := os.MkdirTemp(dir, ".mina-rotate-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	target := filepath.Join(stage, "copy.duckdb")
	if err := source.CopyTo(ctx, target); err != nil {
		return err
	}
	if err := checkNoWAL(target); err != nil {
		return err
	}
	if err := os.Chmod(target, p.original[path].Mode().Perm()); err != nil {
		return err
	}
	if err := syncPath(target); err != nil {
		return err
	}
	if err := p.checkUnchanged(path); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(target, path); err != nil {
		return err
	}
	if info, err := os.Lstat(path); err == nil {
		p.done = append(p.done, info)
	}
	if err := syncPath(dir); err != nil {
		return fmt.Errorf("key rotated but directory sync failed: %w", err)
	}
	return nil
}

func (p *Provider) checkUnchanged(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	original := p.original[path]
	if !os.SameFile(info, original) || info.Size() != original.Size() || !info.ModTime().Equal(original.ModTime()) || info.Mode() != original.Mode() {
		return errors.New("source changed since preflight")
	}
	return checkNoWAL(path)
}

func syncPath(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return f.Sync()
}
