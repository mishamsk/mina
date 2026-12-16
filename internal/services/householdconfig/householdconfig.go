// Package householdconfig owns feature-defined household config.
package householdconfig

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/dbvalidation"
)

// SectionNamePattern is the lowercase kebab-case form of every section name; the registry and stored-row checks both full-match it.
const SectionNamePattern = `[a-z0-9]+(-[a-z0-9]+)*`

var sectionName = regexp.MustCompile(`^(?:` + SectionNamePattern + `)$`)

// Definition registers one stable feature-owned section and its payload semantics.
// Default means the behavior Mina had before the section existed, in the section's current format; stored values change only through a migration.
type Definition struct {
	FeatureWrite string
	Section      string
	Default      json.RawMessage
	Normalize    func(json.RawMessage) (json.RawMessage, error)
}

// Record is one effective household config section.
type Record struct {
	Section  string
	Value    json.RawMessage
	Revision int64
}

// Repository persists section documents and reads a coherent multi-section snapshot.
type Repository interface {
	EnsureDefaults(context.Context, []Record) error
	Get(context.Context, string) (Record, error)
	Snapshot(context.Context) ([]Record, error)
	Replace(context.Context, string, int64, json.RawMessage) (Record, error)
}

// Service owns discovery, validation, and guarded replacement.
type Service struct {
	repo        Repository
	definitions map[string]Definition
	sections    []string
}

// NewService checks the composition-owned registry and normalizes section defaults.
func NewService(repo Repository, definitions []Definition) (*Service, error) {
	s := &Service{repo: repo, definitions: make(map[string]Definition, len(definitions))}
	for _, definition := range definitions {
		if !sectionName.MatchString(definition.Section) || definition.Normalize == nil {
			return nil, fmt.Errorf("invalid household config definition %q", definition.Section)
		}
		if _, exists := s.definitions[definition.Section]; exists {
			return nil, fmt.Errorf("duplicate household config section %q", definition.Section)
		}
		value, err := normalize(definition, definition.Default)
		if err != nil {
			return nil, fmt.Errorf("invalid default for household config %q: %w", definition.Section, err)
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
		defaults = append(defaults, Record{Section: section, Value: bytes.Clone(definition.Default)})
	}
	return s.repo.EnsureDefaults(ctx, defaults)
}

// List returns a coherent, detached view of registered sections and their current effective values.
func (s *Service) List(ctx context.Context) ([]Record, error) {
	return s.snapshot(ctx, false)
}

// SnapshotWithDefaults supplies absent defaults before startup initialization.
func (s *Service) SnapshotWithDefaults(ctx context.Context) ([]Record, error) {
	return s.snapshot(ctx, true)
}
func (s *Service) snapshot(ctx context.Context, defaults bool) ([]Record, error) {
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
		if !ok && defaults {
			record = Record{Section: section, Revision: 1, Value: bytes.Clone(s.definitions[section].Default)}
			ok = true
		}
		if !ok {
			return nil, fmt.Errorf("registered household config %q is missing", section)
		}
		result = append(result, record)
	}
	return result, nil
}

// Get reads one registered section without mutating accounting state.
func (s *Service) Get(ctx context.Context, section string) (Record, error) {
	if _, ok := s.definitions[section]; !ok {
		return Record{}, services.NotFound("unknown household config section")
	}
	record, err := s.repo.Get(ctx, section)
	if errors.Is(err, services.ErrNotFound) {
		return Record{}, fmt.Errorf("registered household config %q is missing: %w", section, err)
	}
	return record, err
}

// Replace validates a complete document and compares its expected revision atomically.
func (s *Service) Replace(ctx context.Context, section string, revision int64, value json.RawMessage) (Record, error) {
	if op := s.definitions[section].FeatureWrite; op != "" {
		return Record{}, services.InvalidRequest("use " + op + " operations")
	}
	return s.ReplaceFeature(ctx, section, revision, value)
}

// ReplaceFeature commits after feature-owned cross-section checks.
func (s *Service) ReplaceFeature(ctx context.Context, section string, revision int64, value json.RawMessage) (Record, error) {
	definition, ok := s.definitions[section]
	if !ok {
		return Record{}, services.NotFound("unknown household config section")
	}
	canonical, err := normalize(definition, value)
	if err != nil {
		return Record{}, services.InvalidRequest(err.Error())
	}
	record, err := s.repo.Replace(ctx, section, revision, canonical)
	if errors.Is(err, services.ErrPreconditionFailed) {
		return Record{}, services.PreconditionFailed("household config revision has changed")
	}
	if err != nil {
		return Record{}, err
	}
	return record, nil
}

// ValidationFindings reports stored values that the current validator of their registered section rejects.
// Stored bytes need not equal the validator's normalized output; unregistered rows remain opaque.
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
		if _, err := normalize(definition, record.Value); err != nil {
			findings = append(findings, dbvalidation.Finding{
				Severity: dbvalidation.SeverityError,
				Layer:    "invariant",
				Message:  fmt.Sprintf("household_config section %q: %s", record.Section, err),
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
	decoder := json.NewDecoder(bytes.NewReader(canonical))
	decoder.UseNumber()
	var normalized any
	if err := decoder.Decode(&normalized); err != nil {
		return nil, err
	}
	if _, ok := normalized.(map[string]any); !ok {
		return nil, fmt.Errorf("configuration value must be a JSON object")
	}
	return json.Marshal(normalized)
}
