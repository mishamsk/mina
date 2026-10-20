// Package accountingconfig owns portable, feature-defined accounting configuration.
package accountingconfig

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/dbvalidation"
)

// Definition registers one stable feature-owned section and its payload semantics.
// Default must remain the section's introduction value; change existing values with a migration.
type Definition struct {
	Section   string
	Label     string
	Default   json.RawMessage
	Normalize func(json.RawMessage) (json.RawMessage, error)
}

// Record is one effective, portable configuration document.
type Record struct {
	Section  string
	Label    string
	Value    json.RawMessage
	Revision int64
}

// Snapshot is a coherent, detached view of registered sections for one operation.
type Snapshot struct {
	records map[string]Record
}

// Get returns a copy of a section in this operation's snapshot.
func (s Snapshot) Get(section string) (Record, bool) {
	record, ok := s.records[section]
	record.Value = bytes.Clone(record.Value)
	return record, ok
}

// Repository persists section documents and reads a coherent multi-section snapshot.
type Repository interface {
	EnsureDefaults(context.Context, []Record) error
	Get(context.Context, string) (Record, error)
	Snapshot(context.Context) ([]Record, error)
	Replace(context.Context, string, int64, json.RawMessage) (Record, error)
}

// Service owns discovery, validation, guarded replacement, and operation snapshots.
type Service struct {
	repo        Repository
	definitions map[string]Definition
	sections    []string
}

// NewService checks the composition-owned registry and canonicalizes introduction defaults.
func NewService(repo Repository, definitions []Definition) (*Service, error) {
	s := &Service{repo: repo, definitions: make(map[string]Definition, len(definitions))}
	for _, definition := range definitions {
		if definition.Section == "" || strings.Trim(definition.Section, "abcdefghijklmnopqrstuvwxyz0123456789_-") != "" || definition.Label == "" || definition.Normalize == nil {
			return nil, fmt.Errorf("invalid accounting configuration definition %q", definition.Section)
		}
		if _, exists := s.definitions[definition.Section]; exists {
			return nil, fmt.Errorf("duplicate accounting configuration section %q", definition.Section)
		}
		value, err := normalize(definition, definition.Default)
		if err != nil {
			return nil, fmt.Errorf("invalid default for accounting configuration %q: %w", definition.Section, err)
		}
		definition.Default = value
		s.definitions[definition.Section] = definition
		s.sections = append(s.sections, definition.Section)
	}
	sort.Strings(s.sections)
	return s, nil
}

// Initialize persists only missing registered defaults before the app serves requests.
func (s *Service) Initialize(ctx context.Context) error {
	defaults := make([]Record, 0, len(s.sections))
	for _, section := range s.sections {
		definition := s.definitions[section]
		defaults = append(defaults, Record{Section: section, Value: bytes.Clone(definition.Default), Revision: 1})
	}
	return s.repo.EnsureDefaults(ctx, defaults)
}

// List returns registered sections and their current effective values.
func (s *Service) List(ctx context.Context) ([]Record, error) {
	all, err := s.repo.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	bySection := make(map[string]Record, len(all))
	for _, record := range all {
		bySection[record.Section] = record
	}
	result := make([]Record, 0, len(s.sections))
	for _, section := range s.sections {
		record, ok := bySection[section]
		if !ok {
			return nil, fmt.Errorf("registered accounting configuration %q is missing", section)
		}
		record.Label = s.definitions[section].Label
		result = append(result, record)
	}
	return result, nil
}

// Get reads one registered section without mutating accounting state.
func (s *Service) Get(ctx context.Context, section string) (Record, error) {
	definition, ok := s.definitions[section]
	if !ok {
		return Record{}, services.NotFound("unknown accounting configuration section")
	}
	record, err := s.repo.Get(ctx, section)
	if errors.Is(err, services.ErrNotFound) {
		return Record{}, fmt.Errorf("registered accounting configuration %q is missing: %w", section, err)
	}
	if err != nil {
		return Record{}, err
	}
	record.Label = definition.Label
	return record, nil
}

// Replace validates a complete document and compares its expected revision atomically.
func (s *Service) Replace(ctx context.Context, section string, revision int64, value json.RawMessage) (Record, error) {
	definition, ok := s.definitions[section]
	if !ok {
		return Record{}, services.NotFound("unknown accounting configuration section")
	}
	if revision < 1 {
		return Record{}, services.InvalidRequest("expected revision must be positive")
	}
	canonical, err := normalize(definition, value)
	if err != nil {
		return Record{}, services.InvalidRequest(err.Error())
	}
	record, err := s.repo.Replace(ctx, section, revision, canonical)
	if errors.Is(err, services.ErrPreconditionFailed) {
		return Record{}, services.PreconditionFailed("accounting configuration revision has changed")
	}
	if err != nil {
		return Record{}, err
	}
	record.Label = definition.Label
	return record, nil
}

// Snapshot reads all registered sections under one database read transaction.
func (s *Service) Snapshot(ctx context.Context) (Snapshot, error) {
	records, err := s.List(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	snapshot := Snapshot{records: make(map[string]Record, len(records))}
	for _, record := range records {
		snapshot.records[record.Section] = record
	}
	return snapshot, nil
}

// ValidationFindings checks persisted documents against currently registered feature semantics.
// Unregistered rows remain opaque for binaries that do not know their feature.
func (s *Service) ValidationFindings(ctx context.Context) ([]dbvalidation.Finding, error) {
	records, err := s.repo.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	findings := []dbvalidation.Finding{}
	for _, record := range records {
		definition, known := s.definitions[record.Section]
		if !known {
			continue
		}
		canonical, err := normalize(definition, record.Value)
		if err == nil && !bytes.Equal(canonical, record.Value) {
			err = fmt.Errorf("value is not canonical")
		}
		if err != nil {
			findings = append(findings, dbvalidation.Finding{
				Severity: dbvalidation.SeverityError,
				Layer:    "invariant",
				Message:  fmt.Sprintf("accounting_config section %q: %s", record.Section, err),
			})
		}
	}
	return findings, nil
}

func normalize(definition Definition, raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 || !json.Valid(raw) {
		return nil, fmt.Errorf("configuration value must be valid JSON")
	}
	canonical, err := definition.Normalize(bytes.Clone(raw))
	if err != nil {
		return nil, err
	}
	if len(canonical) == 0 || !json.Valid(canonical) {
		return nil, fmt.Errorf("configuration validator returned invalid JSON")
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(canonical, &object); err != nil || object == nil {
		return nil, fmt.Errorf("configuration value must be a JSON object")
	}
	decoder := json.NewDecoder(bytes.NewReader(canonical))
	decoder.UseNumber()
	var normalized any
	if err := decoder.Decode(&normalized); err != nil {
		return nil, err
	}
	return json.Marshal(normalized)
}
