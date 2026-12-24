// Package shell resolves household navigation, the root destination and the household pages that serve system links.
package shell

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/dbvalidation"
	"github.com/mishamsk/mina/internal/services/householdconfig"
	"github.com/mishamsk/mina/internal/services/pages"
)

const (
	navigation = "navigation"
	landing    = "default-page"
	marker     = `{"use_default":true}`
)

// Item is a page link or an optionally labeled separator.
type Item struct {
	Kind   string  `json:"kind"`
	PageID *string `json:"page_id,omitempty"`
	Label  *string `json:"label,omitempty"`
}

// Navigation is the complete household layout.
type Navigation struct {
	Order                []Item   `json:"order"`
	Hidden               []string `json:"hidden"`
	ShowFeaturedBalances bool     `json:"show_featured_balances"`
}

// DefaultPage selects a page ID or last.
type DefaultPage struct {
	Target string `json:"target"`
}

// Notice identifies a missing page by authored field.
type Notice struct{ Field, Message string }

// Setting separates authored choices from resolution.
type Setting[T any] struct {
	Revision  int64
	Value     *T
	Effective T
	Notices   []Notice
}

// State includes every eligible page, even hidden ones.
type State struct {
	Pages       []pages.Summary
	Navigation  Setting[Navigation]
	DefaultPage Setting[DefaultPage]
	Roles       Roles
	// profiles holds every current page, detail templates included, by ID.
	profiles map[string]pages.Profile
}

// Service serializes cross-section visibility checks through commit.
type Service struct {
	mu     sync.Mutex
	config *householdconfig.Service
	pages  *pages.Service
}

// NewService shares the application's registered config and page catalog.
func NewService(config *householdconfig.Service, catalog *pages.Service) *Service {
	return &Service{config: config, pages: catalog}
}

// Definitions registers the shell sections with their structural checks.
func Definitions() []householdconfig.Definition {
	return []householdconfig.Definition{
		{Section: navigation, Default: json.RawMessage(marker), FeatureWrite: "shell navigation", Normalize: normalize[Navigation]},
		{Section: landing, Default: json.RawMessage(marker), FeatureWrite: "shell default-page", Normalize: normalize[DefaultPage]},
		{Section: pageRoles, Default: json.RawMessage(`{}`), FeatureWrite: "shell page-roles", Normalize: normalizeRoles},
	}
}

func normalize[T Navigation | DefaultPage](raw json.RawMessage) (json.RawMessage, error) {
	var input any
	if err := json.Unmarshal(raw, &input); err != nil {
		return nil, err
	}
	if reflect.DeepEqual(input, map[string]any{"use_default": true}) {
		return json.RawMessage(marker), nil
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	// Round-trip to detect missing required keys, explicit nulls and extra fields.
	encoded, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var shape any
	if err = json.Unmarshal(encoded, &shape); err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(shape, input) {
		return nil, fmt.Errorf("expected a complete %T document", v)
	}
	switch choice := any(v).(type) {
	case Navigation:
		if err := choice.check(); err != nil {
			return nil, err
		}
		slices.Sort(choice.Hidden)
	case DefaultPage:
		if strings.TrimSpace(choice.Target) == "" {
			return nil, fmt.Errorf("value.target is required")
		}
	}
	return json.Marshal(v)
}

func (n Navigation) check() error {
	if n.Hidden == nil || n.Order == nil {
		return fmt.Errorf("value.hidden and value.order must be arrays")
	}
	seen := map[string]bool{}
	for i, item := range n.Order {
		switch item.Kind {
		case "page":
			if item.PageID == nil || *item.PageID == "" || seen[*item.PageID] {
				return fmt.Errorf("value.order[%d].page_id must be present and unique", i)
			}
			if item.Label != nil {
				return fmt.Errorf("value.order[%d].label is only for separators", i)
			}
			seen[*item.PageID] = true
		case "separator":
			if item.PageID != nil {
				return fmt.Errorf("value.order[%d].page_id is only for links", i)
			}
			if item.Label != nil && strings.TrimSpace(*item.Label) == "" {
				return fmt.Errorf("value.order[%d].label must not be blank", i)
			}
		default:
			return fmt.Errorf("value.order[%d].kind must be page or separator", i)
		}
	}
	if !seen["transactions"] {
		return fmt.Errorf("value.order must include Transactions")
	}
	for i, id := range n.Hidden {
		if id == "" || seen[id] {
			return fmt.Errorf("value.hidden[%d] must be unique and absent from order", i)
		}
		seen[id] = true
	}
	return nil
}

func defaults(catalog []pages.Summary) State {
	state := State{Navigation: Setting[Navigation]{Revision: 1, Effective: Navigation{Hidden: []string{}, ShowFeaturedBalances: true}}, DefaultPage: Setting[DefaultPage]{Revision: 1, Effective: DefaultPage{"overview"}}, Roles: Roles{Revision: 1}}
	nav := &state.Navigation.Effective
	for _, title := range []string{"Overview", "Transactions", "Recurring", "Accounts", "Categories", "Tags", "Members", "Templates"} {
		id := strings.ToLower(title)
		if id == "categories" {
			nav.Order = append(nav.Order, Item{Kind: "separator", Label: new("Reference")})
		}
		nav.Order = append(nav.Order, Item{Kind: "page", PageID: &id})
		state.Pages = append(state.Pages, pages.Summary{ID: id, Title: title, Source: pages.SourceDefault})
	}
	for _, p := range catalog {
		if i := slices.IndexFunc(state.Pages, func(b pages.Summary) bool { return b.ID == p.ID }); i >= 0 {
			state.Pages[i] = p
		} else if p.Source == pages.SourceCustom {
			state.Pages = append(state.Pages, p)
		}
	}
	return state
}

func load[T any](setting *Setting[T], record householdconfig.Record) error {
	setting.Revision = record.Revision
	var flag struct {
		UseDefault bool `json:"use_default"`
	}
	if err := json.Unmarshal(record.Value, &flag); err != nil {
		return err
	}
	if flag.UseDefault {
		return nil
	}
	var v T
	if err := json.Unmarshal(record.Value, &v); err != nil {
		return err
	}
	setting.Value = &v
	setting.Effective = v
	return nil
}

// Get resolves notices without changing saved choices.
func (s *Service) Get(ctx context.Context) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.load(ctx)
	if err != nil {
		return State{}, err
	}
	st.resolve()
	return st, nil
}

func (s *Service) load(ctx context.Context) (State, error) {
	records, err := s.config.List(ctx)
	if err != nil {
		return State{}, err
	}
	return s.fromRecords(ctx, records)
}

func (s *Service) fromRecords(ctx context.Context, records []householdconfig.Record) (State, error) {
	profiles, err := s.pages.Profiles(ctx)
	if err != nil {
		return State{}, err
	}
	catalog := make([]pages.Summary, len(profiles))
	for i, p := range profiles {
		catalog[i] = p.Summary
	}
	state := defaults(catalog)
	state.profiles = map[string]pages.Profile{}
	for _, p := range profiles {
		state.profiles[p.ID] = p
	}
	for _, r := range records {
		switch r.Section {
		case navigation:
			err = load(&state.Navigation, r)
		case landing:
			err = load(&state.DefaultPage, r)
		case pageRoles:
			state.Roles.Revision = r.Revision
			err = json.Unmarshal(r.Value, &state.Roles.Value)
			if len(state.Roles.Value) == 0 {
				state.Roles.Value = nil
			}
		}
		if err != nil {
			return State{}, err
		}
	}
	return state, nil
}

func (st *State) resolve() {
	known := map[string]bool{}
	for _, p := range st.Pages {
		known[p.ID] = true
	}
	nav, land := &st.Navigation, &st.DefaultPage
	nav.Notices = []Notice{}
	land.Notices = []Notice{}
	missing := func(id, field string) Notice { return Notice{field, fmt.Sprintf("page %q is missing", id)} }
	for i, item := range nav.Effective.Order {
		if item.PageID != nil && !known[*item.PageID] {
			nav.Notices = append(nav.Notices, missing(*item.PageID, fmt.Sprintf("value.order[%d].page_id", i)))
		}
	}
	for i, id := range nav.Effective.Hidden {
		if !known[id] {
			nav.Notices = append(nav.Notices, missing(id, fmt.Sprintf("value.hidden[%d]", i)))
		}
	}
	st.resolveRoles()
	if id := land.Effective.Target; id != "last" && !known[id] {
		land.Notices = append(land.Notices, missing(id, "value.target"))
		land.Effective.Target = "overview"
		if slices.Contains(nav.Effective.Hidden, "overview") {
			land.Effective.Target = st.Roles.Effective["transactions"].PageID
		}
	}
}

func (st State) visibility() error {
	target := st.DefaultPage.Effective.Target
	if st.DefaultPage.Value != nil {
		target = st.DefaultPage.Value.Target
	}
	if target != "last" && slices.Contains(st.Navigation.Effective.Hidden, target) {
		return fmt.Errorf("value.target %q conflicts with value.hidden: unhide the page first or choose another landing page", target)
	}
	return nil
}

// SetNavigation replaces the complete layout or resets it when nil.
func (s *Service) SetNavigation(ctx context.Context, rev int64, v *Navigation) (int64, error) {
	return s.write(ctx, navigation, rev, v, nil)
}

// SetDefaultPage replaces the destination or resets it when nil.
func (s *Service) SetDefaultPage(ctx context.Context, rev int64, v *DefaultPage) (int64, error) {
	return s.write(ctx, landing, rev, nil, v)
}
func (s *Service) write(ctx context.Context, key string, rev int64, n *Navigation, d *DefaultPage) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.load(ctx)
	if err != nil {
		return 0, err
	}
	current := st.Navigation.Revision
	if key == landing {
		current = st.DefaultPage.Revision
	}
	if rev != current {
		return 0, services.PreconditionFailed("household config revision has changed")
	}
	raw := json.RawMessage(marker)
	var notices []Notice
	if key == navigation {
		st.Navigation = defaults(nil).Navigation
		if n != nil {
			st.Navigation.Effective = *n
			raw, err = json.Marshal(n)
		}
		st.resolve()
		notices = st.Navigation.Notices
	} else {
		st.DefaultPage = defaults(nil).DefaultPage
		if d != nil {
			st.DefaultPage.Value = d
			st.DefaultPage.Effective = *d
			raw, err = json.Marshal(d)
		}
		st.resolve()
		notices = st.DefaultPage.Notices
	}
	if err != nil {
		return 0, err
	}
	if len(notices) > 0 {
		return 0, services.InvalidRequest(notices[0].Field + ": " + notices[0].Message)
	}
	if err := st.visibility(); err != nil {
		return 0, services.InvalidRequest(err.Error())
	}
	record, err := s.config.ReplaceFeature(ctx, key, rev, raw)
	return record.Revision, err
}

// ValidationFindings checks references after document validation, including before initialization.
func (s *Service) ValidationFindings(ctx context.Context, records []householdconfig.Record) ([]dbvalidation.Finding, error) {
	st, err := s.fromRecords(ctx, records)
	if err != nil {
		return nil, err
	}
	st.resolve()
	var findings []dbvalidation.Finding
	if err := st.visibility(); err != nil {
		findings = append(findings, dbvalidation.Finding{Severity: dbvalidation.SeverityError, Layer: "invariant", Message: err.Error()})
	}
	for _, n := range slices.Concat(st.Navigation.Notices, st.DefaultPage.Notices, st.Roles.Notices) {
		findings = append(findings, dbvalidation.Finding{Severity: dbvalidation.SeverityWarning, Layer: "referential", ShellField: n.Field, Message: "shell " + n.Field + ": " + n.Message})
	}
	return findings, nil
}
