// Package pages owns page definitions: Mina's built-in defaults, stored overrides and custom pages, and their validation.
package pages

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"golang.org/x/text/cases"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/dbvalidation"
	"github.com/mishamsk/mina/internal/services/values"
)

// Definition is one page document: an identity, a plain-text title, an optional header, an optional shell scope, an
// optional primary widget and ordered widgets. Header and Scope are nil on pages without one.
type Definition struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Header        *Header  `json:"header,omitempty"`
	Scope         *Scope   `json:"scope,omitempty"`
	PrimaryWidget *string  `json:"primary_widget,omitempty"`
	Widgets       []Widget `json:"widgets"`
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
// omitted; Width is nil when omitted, which renders full; Area places a controls widget, nil in the page; the switches
// are nil when omitted, which shows the heading and add button and does not fill; Controls names the controls widget
// that draws a table's row, nil for none; Scope is nil when the widget takes its domain default.
type Widget struct {
	ID         string          `json:"id"`
	Kind       string          `json:"kind"`
	Width      *string         `json:"width,omitempty"`
	Area       *string         `json:"area,omitempty"`
	ShowHeader *bool           `json:"show_header,omitempty"`
	ShowAdd    *bool           `json:"show_add,omitempty"`
	Fill       *bool           `json:"fill,omitempty"`
	Controls   *string         `json:"controls,omitempty"`
	Scope      *Scope          `json:"scope,omitempty"`
	Config     json.RawMessage `json:"config"`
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

// Notice is a stored reference that no longer resolves, by widget and configuration field.
type Notice struct {
	WidgetID string
	Field    string
	Message  string
}

// Record is one served page definition with its source and reference notices.
type Record struct {
	Definition Definition
	Source     Source
	Notices    []Notice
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
	References(context.Context) (References, error)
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

// List returns each catalogued built-in once in catalog order, then custom pages by case-folded title and ID.
func (s *Service) List(ctx context.Context) ([]Summary, error) {
	stored, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	titles := map[string]string{}
	for _, page := range stored {
		definition, err := page.decode(s.clock.Now())
		if err != nil {
			return nil, fmt.Errorf("decode stored page %q: %w", page.ID, err)
		}
		titles[page.ID] = definition.Title
	}
	result := []Summary{}
	for _, id := range catalog() {
		summary := Summary{ID: id, Title: builtinDefinitions[id].Title, Source: SourceDefault}
		if title, ok := titles[id]; ok {
			summary.Title, summary.Source = title, SourceOverride
		}
		result = append(result, summary)
	}
	custom := []Summary{}
	for _, page := range stored {
		if !catalogued(page.ID) {
			custom = append(custom, Summary{ID: page.ID, Title: titles[page.ID], Source: SourceCustom})
		}
	}
	fold := cases.Fold()
	slices.SortFunc(custom, func(a, b Summary) int {
		if order := strings.Compare(fold.String(a.Title), fold.String(b.Title)); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})
	return append(result, custom...), nil
}

// Get returns the current definition of id: the stored one when present, Mina's default otherwise. defaultView reads
// a built-in page's default even under an override; custom pages have none.
func (s *Service) Get(ctx context.Context, id string, defaultView bool) (Record, error) {
	builtin, isBuiltin := builtinDefinitions[id]
	if defaultView && isBuiltin {
		return Record{Definition: builtin, Source: SourceDefault, Notices: []Notice{}}, nil
	}
	if defaultView || (!isBuiltin && !customPageIDPattern.MatchString(id)) {
		return Record{}, services.NotFound("page not found")
	}
	document, err := s.repo.Get(ctx, id)
	if errors.Is(err, services.ErrNotFound) {
		if isBuiltin {
			return Record{Definition: builtin, Source: SourceDefault, Notices: []Notice{}}, nil
		}
		return Record{}, services.NotFound("page not found")
	}
	if err != nil {
		return Record{}, err
	}
	page, err := (StoredPage{ID: id, Definition: document}).decode(s.clock.Now())
	if err != nil {
		return Record{}, fmt.Errorf("decode stored page %q: %w", id, err)
	}
	refs, err := s.repo.References(ctx)
	if err != nil {
		return Record{}, err
	}
	return Record{Definition: page.Definition, Source: source(id), Notices: page.notices(page.problems(refs))}, nil
}

// Put validates a complete definition for id and creates or replaces its stored document. The last successful write
// wins. Every reference must resolve while the shared reference lease is held through commit.
func (s *Service) Put(ctx context.Context, id string, document json.RawMessage) (Record, error) {
	now := s.clock.Now()
	page, err := decode(document, now)
	if err != nil {
		return Record{}, err
	}
	if page.ID != id {
		return Record{}, invalid("id", "must match the page ID in the path")
	}
	today := values.LocalCivilDateFromTime(now)
	for index, config := range page.configs {
		if sql, ok := config.(SQLConfig); ok {
			if err := s.repo.CheckSQL(ctx, sql.Query); err != nil {
				return Record{}, sqlError(fmt.Sprintf("widgets[%d].config.query", index), err)
			}
		}
		if report, ok := config.(flowReportConfig); ok {
			if err := report.checkSavedAnchor(today); err != nil {
				return Record{}, invalid(fmt.Sprintf("widgets[%d].config.anchor_date", index), err.Error())
			}
		}
	}
	stored, err := encode(page.Definition)
	if err != nil {
		return Record{}, err
	}
	err = s.refs.WithSharedLease(ctx, func(ctx context.Context) error {
		refs, err := s.repo.References(ctx)
		if err != nil {
			return err
		}
		if problems := page.problems(refs); len(problems) > 0 {
			return invalid(problems[0].path(), problems[0].message)
		}
		return s.repo.Put(ctx, id, stored)
	})
	if err != nil {
		return Record{}, err
	}
	return Record{Definition: page.Definition, Source: source(id), Notices: []Notice{}}, nil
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
	refs, err := s.repo.References(ctx)
	if err != nil {
		return nil, err
	}
	findings := []dbvalidation.Finding{}
	for _, row := range stored {
		page, err := row.decode(s.clock.Now())
		if err != nil {
			findings = append(findings, dbvalidation.Finding{Severity: dbvalidation.SeverityError, Layer: "invariant", Message: fmt.Sprintf("page %q: %s", row.ID, err)})
			continue
		}
		for _, problem := range page.problems(refs) {
			findings = append(findings, dbvalidation.Finding{
				Severity: dbvalidation.SeverityWarning,
				Layer:    "referential",
				Message:  fmt.Sprintf("page %q %s: %s", row.ID, page.findingField(problem), problem.message),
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
