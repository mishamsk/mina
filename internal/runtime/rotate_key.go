package runtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/mishamsk/mina/internal/appconfig"
	"github.com/mishamsk/mina/internal/store"
)

// RotateDatabaseKeys preflights a batch before publishing a generated key or
// replacing any files. Each successful replacement survives a later failure.
func RotateDatabaseKeys(ctx context.Context, paths []string, newKeyEnv string, publish func(string) error, report func(string, string)) error {
	current, err := appconfig.DatabaseEncryptionKeyFromEnvironment()
	if err != nil {
		return err
	}
	if current == "" {
		return fmt.Errorf("%s is required", appconfig.DatabaseEncryptionKeyEnvironment)
	}
	var next string
	if newKeyEnv != "" {
		next = os.Getenv(newKeyEnv)
		if next == "" || next == current {
			return errors.New("the replacement key must be set, non-empty and different from the current key")
		}
	}

	files, err := rotationFiles(paths, report)
	if err != nil {
		return err
	}
	var sources []*store.RotationSource
	for _, path := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		source, skip, err := store.InspectRotationSource(ctx, path, current, next)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return fmt.Errorf("preflight %q: %w (no files replaced)", path, err)
		}
		if source == nil {
			report(path, "skipped: "+skip)
			continue
		}
		sources = append(sources, source)
	}
	if len(sources) == 0 {
		return nil
	}
	if next == "" {
		var key [32]byte
		rand.Read(key[:])
		next = hex.EncodeToString(key[:])
		if err := publish(next); err != nil {
			return fmt.Errorf("cannot write generated key (no files replaced): %w", err)
		}
	}
	// Check identity after each replacement. An alias now names the new
	// file, while a separate hard link still needs its own replacement.
	var done []os.FileInfo
	rotated := func(path string) bool {
		info, err := os.Lstat(path)
		return err == nil && slices.ContainsFunc(done, func(previous os.FileInfo) bool {
			return os.SameFile(previous, info)
		})
	}
	for i, source := range sources {
		if rotated(source.Path()) {
			continue
		}
		if err := source.Rotate(ctx, current, next, bundledHTTPFSExtensionPath); err != nil {
			for _, pending := range sources[i+1:] {
				if !rotated(pending.Path()) {
					report(pending.Path(), "not attempted")
				}
			}
			return fmt.Errorf("rotate %q: %w. Keep both keys. To resume, supply the same replacement using --new-key-env", source.Path(), err)
		}
		if info, err := os.Lstat(source.Path()); err == nil {
			done = append(done, info)
		}
		report(source.Path(), "rotated")
	}
	return nil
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
