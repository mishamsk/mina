// Package keyrotation coordinates offline key changes across Mina files.
package keyrotation

import (
	"context"
	"fmt"
)

// Databases inspects encrypted catalogs and opens read-only sources.
type Databases interface {
	Inspect(ctx context.Context, path, next string) (skip string, err error)
	Open(ctx context.Context, path, next string) (Source, error)
}

// Source holds the database read lock until Close, including during replacement.
type Source interface {
	CopyTo(ctx context.Context, target string) error
	Close() error
}

// Files owns the candidate paths and atomic replacements for one batch.
type Files interface {
	Candidates(paths []string, report func(path, status string)) ([]string, error)
	Replaced(path string) bool
	Replace(ctx context.Context, path string, source Source) error
}

// Service rotates offline databases without starting the application.
type Service struct {
	Files     Files
	Databases Databases
}

// Rotate checks the entire batch before requesting a generated key or writing
// any files. A supplied key is never published.
func (s Service) Rotate(ctx context.Context, paths []string, next string, generate func() (string, error), report func(path, status string)) error {
	files, err := s.Files.Candidates(paths, report)
	if err != nil {
		return err
	}
	var ready []string
	for _, path := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		skip, err := s.Databases.Inspect(ctx, path, next)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return fmt.Errorf("preflight %q: %w (no files replaced)", path, err)
		}
		if skip != "" {
			report(path, "skipped: "+skip)
			continue
		}
		ready = append(ready, path)
	}
	if len(ready) == 0 {
		return nil
	}
	if next == "" {
		next, err = generate()
		if err != nil {
			return fmt.Errorf("cannot write generated key (no files replaced): %w", err)
		}
	}
	for i, path := range ready {
		if s.Files.Replaced(path) {
			continue
		}
		if err := s.rotateOne(ctx, path, next); err != nil {
			for _, pending := range ready[i+1:] {
				if !s.Files.Replaced(pending) {
					report(pending, "not attempted")
				}
			}
			return fmt.Errorf("rotate %q: %w. Keep both keys. To resume, supply the same replacement using --new-key-env", path, err)
		}
		report(path, "rotated")
	}
	return nil
}

func (s Service) rotateOne(ctx context.Context, path, next string) error {
	source, err := s.Databases.Open(ctx, path, next)
	if err != nil {
		return err
	}
	defer func() { _ = source.Close() }()
	return s.Files.Replace(ctx, path, source)
}
