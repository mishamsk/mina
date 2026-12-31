// Package pages owns page definitions: Mina's built-in defaults, stored overrides and custom pages, and their validation.
package pages

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/dbvalidation"
	"github.com/mishamsk/mina/internal/services/values"
)

// Definition is one page document: an identity, a plain-text title, an optional header, an optional shell scope, an
// optional primary widget, optional variables and ordered widgets. Header and Scope are nil on pages without one.
// Variables is the stored array text, kept as written and nil when omitted.
type Definition struct {
	ID            string          `json:"id"`
	Title         string          `json:"title"`
	Header        *Header         `json:"header,omitempty"`
	Scope         *Scope          `json:"scope,omitempty"`
	PrimaryWidget *string         `json:"primary_widget,omitempty"`
	Variables     json.RawMessage `json:"variables,omitempty"`
	Widgets       []Widget        `json:"widgets"`
}

// Header is the page header's configuration beside its title: plain-text eyebrow and help, whether the title shows the
// page scope's entity, and one button. Each is nil when omitted.
type Header struct {
	Eyebrow     *string       `json:"eyebrow,omitempty"`
	Help        *string       `json:"help,omitempty"`
	EntityTitle *bool         `json:"entity_title,omitempty"`
	Action      *HeaderAction `json:"action,omitempty"`
}

// HeaderAction is the page header's one button: a label and what pressing it does.
type HeaderAction struct {
	Label  string       `json:"label"`
	Target ActionTarget `json:"target"`
}

// ActionTarget names exactly one target: an app editor to open for a new item, a widget command to press, or a link.
type ActionTarget struct {
	Editor  *string `json:"editor,omitempty"`
	Widget  *string `json:"widget,omitempty"`
	Command *string `json:"command,omitempty"`
	Link    *string `json:"link,omitempty"`
}

// Scope is where one entity input comes from. A shell takes its detail route's entity (url) or one fixed entity; a
// widget inherits the shell (shell) or fixes its own. A fixed scope names a leaf by ID or a group by path.
type Scope struct {
	Source     string  `json:"source"`
	EntityKind string  `json:"entity_kind,omitempty"`
	ScopeKind  string  `json:"scope_kind,omitempty"`
	ID         *int64  `json:"id,omitempty"`
	Path       *string `json:"path,omitempty"`
}

// Widget is one placed widget. Config is the stored configuration text, kept as written so omitted fields stay
// omitted; Width is nil when omitted, which renders full; Area places a widget, nil in the page; Title replaces
// the kind's own heading, nil for that heading or none; the switches are nil when omitted, which shows the heading and
// add button and does not fill; Controls names the controls widget that draws a table's row, nil for none; Scope is nil
// when the widget takes its domain default.
type Widget struct {
	ID         string          `json:"id"`
	Kind       string          `json:"kind"`
	Width      *string         `json:"width,omitempty"`
	Area       *string         `json:"area,omitempty"`
	Title      *string         `json:"title,omitempty"`
	ShowHeader *bool           `json:"show_header,omitempty"`
	ShowAdd    *bool           `json:"show_add,omitempty"`
	Fill       *bool           `json:"fill,omitempty"`
	Controls   *string         `json:"controls,omitempty"`
	Group      *string         `json:"group,omitempty"`
	Reads      *Reads          `json:"reads,omitempty"`
	Scope      *Scope          `json:"scope,omitempty"`
	Config     json.RawMessage `json:"config"`
}

// Reads names the controls a widget follows by widget ID on the same page.
type Reads struct {
	Period string `json:"period"`
}

// Source says where a served definition comes from.
type Source string

const (
	// SourceDefault is Mina's built-in definition.
	SourceDefault Source = "default"
	// SourceOverride is a stored definition replacing a built-in page.
	SourceOverride Source = "override"
	// SourceCustom is a stored custom page.
	SourceCustom Source = "custom"
)

// Summary identifies one listed page.
type Summary struct {
	ID     string
	Title  string
	Source Source
}

// Notice is a stored reference that no longer resolves, by widget and configuration field. Message is the diagnostic
// naming it as configured, ID included; Reference completes "refers to" for a person and never holds an ID.
type Notice struct {
	WidgetID  string
	Field     string
	Message   string
	Reference string
}

// Record is one served page definition with its source, version and reference notices.
type Record struct {
	Definition Definition
	Version    Version
	Source     Source
	Notices    []Notice
	Reads      VariableReads
}

// Version tells one stored document from another: equal documents share it, and it is empty where none is stored.
type Version string

func versionOf(document json.RawMessage) Version {
	digest := sha256.Sum256(document)
	return Version(hex.EncodeToString(digest[:8]))
}

// StoredPage is one stored definition document under its page ID.
type StoredPage struct {
	ID         string
	Definition json.RawMessage
}

// Repository persists one definition document per page ID and reads the entities page configuration may name.
type Repository interface {
	SQLRunner
	// Get returns the stored document for id or services.ErrNotFound.
	Get(context.Context, string) (json.RawMessage, error)
	List(context.Context) ([]StoredPage, error)
	// Put creates or replaces the document for id.
	Put(context.Context, string, json.RawMessage) error
	// Delete removes the document for id or returns services.ErrNotFound.
	Delete(context.Context, string) error
	// References reads the entities a configuration may name and looks up only the given transactions and records.
	References(context.Context, LedgerIDs) (References, error)
}

// ReferenceCoordinator holds the shared reference lease around reference validation and commit.
type ReferenceCoordinator interface {
	WithSharedLease(context.Context, func(context.Context) error) error
}

// Clock supplies filter and anchor dates and cancelable SQL deadline waits.
type Clock interface {
	WaitUntil(context.Context, time.Time) bool
	Now() time.Time
}

// Service serves, stores and validates page definitions.
type Service struct {
	slot  chan struct{}
	repo  Repository
	refs  ReferenceCoordinator
	clock Clock
}

// NewService creates the pages service. refs may be nil for validation-only use.
func NewService(repo Repository, refs ReferenceCoordinator, clock Clock) *Service {
	return &Service{slot: make(chan struct{}, 1), repo: repo, refs: refs, clock: clock}
}

// List returns readable built-ins in catalog order, then readable custom pages by case-folded title and ID.
func (s *Service) List(ctx context.Context) ([]Summary, error) {
	profiles, err := s.Profiles(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]Summary, len(profiles))
	for index, profile := range profiles {
		result[index] = profile.Summary
	}
	return result, nil
}

// Get returns the current definition of id: the stored one when present, Mina's default otherwise. defaultView reads
// a built-in page's default even under an override; custom pages have none.
func (s *Service) Get(ctx context.Context, id string, defaultView bool) (Record, error) {
	var page *decodedPage
	now := s.clock.Now()
	if !defaultView {
		var err error
		page, err = s.loadStored(ctx, id, now)
		if err != nil {
			return Record{}, err
		}
	}
	if page == nil {
		builtin, ok := builtinDefinitions[id]
		if !ok {
			return Record{}, services.NotFound("page not found")
		}
		return Record{Definition: builtin, Source: SourceDefault, Notices: []Notice{}, Reads: noReads()}, nil
	}
	problems, err := s.referenceProblems(ctx, *page)
	if err != nil {
		return Record{}, err
	}
	reads, err := s.pageReads(ctx, *page, now)
	if err != nil && !isRefusal(err) {
		return Record{}, err
	}
	return Record{Definition: page.Definition, Version: page.version, Source: source(id), Notices: page.notices(problems, reads), Reads: reads}, nil
}

// loadStored returns nil without an error only for a built-in page without an override. Relative filter dates resolve
// against now.
func (s *Service) loadStored(ctx context.Context, id string, now time.Time) (*decodedPage, error) {
	isBuiltin := catalogued(id)
	if !isBuiltin && !customPageIDPattern.MatchString(id) {
		return nil, services.NotFound("page not found")
	}
	document, err := s.repo.Get(ctx, id)
	if errors.Is(err, services.ErrNotFound) {
		if isBuiltin {
			return nil, nil
		}
		return nil, services.NotFound("page not found")
	}
	if err != nil {
		return nil, err
	}
	page, err := (StoredPage{ID: id, Definition: document}).decode(now)
	if err != nil {
		return nil, services.Internal("Cannot read stored page definition: " + err.Error())
	}
	return &page, nil
}

func (s *Service) referenceProblems(ctx context.Context, page decodedPage) ([]problem, error) {
	named := page.references()
	if len(named) == 0 {
		return nil, nil
	}
	refs, err := s.repo.References(ctx, ledgerIDs(named))
	if err != nil {
		return nil, err
	}
	return refs.problems(named), nil
}

// checkReferences rejects the first reference that does not resolve by its field.
func (s *Service) checkReferences(ctx context.Context, page decodedPage) error {
	problems, err := s.referenceProblems(ctx, page)
	if err == nil && len(problems) > 0 {
		err = invalid(problems[0].path(), problems[0].message)
	}
	return err
}

// Candidate is a complete definition that passed every check but its references, ready to store.
type Candidate struct {
	page   decodedPage
	reads  VariableReads
	stored json.RawMessage
}

// Prepare checks a complete definition for id without consulting stored entities: the document, SQL syntax and
// permissions, and saved anchor dates.
func (s *Service) Prepare(ctx context.Context, id string, document json.RawMessage) (Candidate, error) {
	now := s.clock.Now()
	page, err := decode(document, now)
	if err != nil {
		return Candidate{}, err
	}
	if page.ID != id {
		return Candidate{}, invalid("id", "must match the page ID in the path")
	}
	reads, err := s.pageReads(ctx, page, now)
	if err != nil {
		return Candidate{}, err
	}
	for index, config := range page.configs {
		if report, ok := config.(flowReportConfig); ok {
			if err := report.checkSavedAnchor(values.LocalCivilDateFromTime(now)); err != nil {
				return Candidate{}, invalid(fmt.Sprintf("widgets[%d].config.anchor_date", index), err.Error())
			}
		}
	}
	stored, err := encode(page.Definition)
	if err != nil {
		return Candidate{}, err
	}
	return Candidate{page: page, reads: reads, stored: stored}, nil
}

// Store creates or replaces the candidate's stored document. The last successful write wins. Every reference must
// resolve while the shared reference lease is held through commit.
func (s *Service) Store(ctx context.Context, candidate Candidate) (Record, error) {
	page := candidate.page
	err := s.refs.WithSharedLease(ctx, func(ctx context.Context) error {
		if err := s.checkReferences(ctx, page); err != nil {
			return err
		}
		return s.repo.Put(ctx, page.ID, candidate.stored)
	})
	if err != nil {
		return Record{}, err
	}
	return Record{Definition: page.Definition, Version: versionOf(candidate.stored), Source: source(page.ID), Notices: []Notice{}, Reads: candidate.reads}, nil
}

// Delete removes only the stored document for id; the next read serves the built-in default or no custom page.
func (s *Service) Delete(ctx context.Context, id string) error {
	err := s.repo.Delete(ctx, id)
	if errors.Is(err, services.ErrNotFound) {
		return services.NotFound("page has no stored definition")
	}
	return err
}

// ValidationFindings reports stored documents the decoder rejects or stored under another ID as errors, and
// references that no longer resolve as warnings by page, widget and field.
func (s *Service) ValidationFindings(ctx context.Context) ([]dbvalidation.Finding, error) {
	stored, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	pages := make([]decodedPage, 0, len(stored))
	var named []reference
	findings := []dbvalidation.Finding{}
	for _, row := range stored {
		page, err := row.decode(s.clock.Now())
		if err != nil {
			findings = append(findings, dbvalidation.Finding{Severity: dbvalidation.SeverityError, Layer: "invariant", Message: fmt.Sprintf("page %q: %s", row.ID, err)})
			continue
		}
		pages = append(pages, page)
		named = append(named, page.references()...)
	}
	if len(named) == 0 {
		return findings, nil
	}
	refs, err := s.repo.References(ctx, ledgerIDs(named))
	if err != nil {
		return nil, err
	}
	for _, page := range pages {
		for _, problem := range refs.problems(page.references()) {
			findings = append(findings, dbvalidation.Finding{
				Severity: dbvalidation.SeverityWarning,
				Layer:    "referential",
				Message:  fmt.Sprintf("page %q %s: %s", page.ID, page.findingField(problem), problem.message),
			})
		}
	}
	return findings, nil
}

func source(id string) Source {
	if catalogued(id) {
		return SourceOverride
	}
	return SourceCustom
}

// encode renders a definition without HTML escaping so stored text stays as written.
func encode(definition Definition) (json.RawMessage, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(definition); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buffer.Bytes(), "\n"), nil
}
