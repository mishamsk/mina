// Package shell resolves household navigation, the root destination and the household pages that serve system links.
package shell

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/dbvalidation"
	"github.com/mishamsk/mina/internal/services/householdconfig"
	"github.com/mishamsk/mina/internal/services/pages"
	"github.com/mishamsk/mina/internal/x/lease"
)

const (
	navigation = "navigation"
	landing    = "default-page"
	marker     = `{"use_default":true}`
)

// Inputs fixes query values independently of the entity in the path.
type Inputs struct {
	Account  *int64  `json:"account,omitempty"`
	Category *int64  `json:"category,omitempty"`
	Member   *int64  `json:"member,omitempty"`
	Prefix   *string `json:"prefix,omitempty"`
	Tag      *int64  `json:"tag,omitempty"`
}

func (in Inputs) ids() map[string]*int64 {
	return map[string]*int64{"account": in.Account, "category": in.Category, "member": in.Member, "tag": in.Tag}
}

// Item is a role or page destination, a navigation separator or the last-visit choice.
type Item struct {
	Kind   string  `json:"kind"`
	Role   *string `json:"role,omitempty"`
	PageID *string `json:"page_id,omitempty"`
	Entity *int64  `json:"entity,omitempty"`
	Inputs *Inputs `json:"inputs,omitempty"`
	Label  *string `json:"label,omitempty"`
}

func plain(name string) Item { return Item{Kind: "role", Role: &name} }

func (item Item) key() string {
	if item.Inputs != nil && *item.Inputs == (Inputs{}) {
		item.Inputs = nil
	}
	return string(choice(&item))
}

// Navigation is the complete household layout.
type Navigation struct {
	Order                []Item `json:"order"`
	Hidden               []Item `json:"hidden"`
	ShowFeaturedBalances bool   `json:"show_featured_balances"`
}

// Notice identifies a destination problem by authored field.
type Notice struct{ Field, Message string }

// Setting separates authored choices from resolution.
type Setting[T any] struct {
	Revision  int64
	Value     *T
	Effective T
	Notices   []Notice
}

// State pairs the household's shell choices with the complete page catalog.
type State struct {
	Pages       []pages.Profile
	Navigation  Setting[Navigation]
	DefaultPage Setting[Item]
	Roles       Roles
	// profiles holds every current page, detail templates included, by ID.
	profiles map[string]pages.Profile
}

// ReferenceCoordinator keeps entity references stable during shell reads and writes.
type ReferenceCoordinator interface {
	WithSharedLease(context.Context, func(context.Context) error) error
}

// ShellCoordinator serializes shell reads and writes across service instances.
type ShellCoordinator interface {
	WithExclusiveLease(context.Context, func(context.Context) error) error
}

// Service serializes cross-section visibility checks through commit.
type Service struct {
	config *householdconfig.Service
	pages  *pages.Service
	refs   ReferenceCoordinator
	shell  ShellCoordinator
}

// NewService shares the application's registered config and page catalog.
// Both coordinators may be nil for validation-only use.
func NewService(config *householdconfig.Service, catalog *pages.Service, refs ReferenceCoordinator, shell ShellCoordinator) *Service {
	return &Service{config: config, pages: catalog, refs: refs, shell: shell}
}

func (s *Service) withLeases(ctx context.Context, fn func(context.Context) error) error {
	return lease.Combine(ctx, []lease.Func{s.refs.WithSharedLease, s.shell.WithExclusiveLease}, fn)
}

// Definitions registers the shell sections with their structural checks.
func Definitions() []householdconfig.Definition {
	return []householdconfig.Definition{
		{Section: navigation, Default: json.RawMessage(marker), FeatureWrite: "shell navigation", Normalize: normalize[Navigation]},
		{Section: landing, Default: json.RawMessage(marker), FeatureWrite: "shell default-page", Normalize: normalize[Item]},
		{Section: pageRoles, Default: json.RawMessage(`{}`), FeatureWrite: "shell page-roles", Normalize: normalizeRoles},
	}
}

func normalize[T Navigation | Item](raw json.RawMessage) (json.RawMessage, error) {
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
	switch choice := any(&v).(type) {
	case *Navigation:
		if err := choice.check(); err != nil {
			return nil, err
		}
		slices.SortFunc(choice.Hidden, func(a, b Item) int { return strings.Compare(a.key(), b.key()) })
	case *Item:
		if err := choice.check("value", "last"); err != nil {
			return nil, err
		}
	}
	return json.Marshal(v)
}

func (item Item) role() *role {
	if item.Role != nil {
		for i := range roles {
			if roles[i].name == *item.Role {
				return &roles[i]
			}
		}
	}
	return nil
}

func (item *Item) check(field, extra string) error {
	if item.Kind != "separator" && item.Label != nil {
		return fmt.Errorf("%s.label is only for separators", field)
	}
	if (item.Kind == "role") != (item.Role != nil) {
		return fmt.Errorf("%s.role belongs only on role destinations and is required there", field)
	}
	if (item.Kind == "page") != (item.PageID != nil) || item.PageID != nil && strings.TrimSpace(*item.PageID) == "" {
		return fmt.Errorf("%s.page_id must name a page on page destinations only", field)
	}
	var scope *pages.Scope
	switch item.Kind {
	case "role":
		r := item.role()
		if r == nil {
			return fmt.Errorf("%s.role must be one of %s", field, roleNames())
		}
		scope = r.scope
	case "page":
	default:
		if extra == "" || item.Kind != extra {
			return fmt.Errorf("%s.kind is invalid here", field)
		}
		if item.Inputs != nil {
			return fmt.Errorf("%s.inputs requires a destination", field)
		}
		if item.Label != nil && strings.TrimSpace(*item.Label) == "" {
			return fmt.Errorf("%s.label must not be blank", field)
		}
	}
	if (scope != nil && scope.ScopeKind == "leaf") != (item.Entity != nil) || item.Entity != nil && *item.Entity <= 0 {
		return fmt.Errorf("%s.entity must be a positive ID on leaf roles only", field)
	}
	if scope != nil && scope.ScopeKind == "group" && (item.Inputs == nil || item.Inputs.Prefix == nil) {
		return fmt.Errorf("%s.inputs.prefix is required", field)
	}
	if in := item.Inputs; in != nil {
		for key, id := range in.ids() {
			if id != nil && *id <= 0 {
				return fmt.Errorf("%s.inputs.%s must be a positive ID", field, key)
			}
		}
		if in.Prefix != nil && services.ValidateFQN(*in.Prefix) != nil {
			return fmt.Errorf("%s.inputs.prefix must be a group path", field)
		}
		if *in == (Inputs{}) {
			item.Inputs = nil
		}
	}
	return nil
}

func (n Navigation) check() error {
	if n.Hidden == nil || n.Order == nil {
		return fmt.Errorf("value.hidden and value.order must be arrays")
	}
	seen := map[string]bool{}
	for _, list := range []struct {
		name, extra string
		items       []Item
	}{{"order", "separator", n.Order}, {"hidden", "", n.Hidden}} {
		for i := range list.items {
			item := &list.items[i]
			field := fmt.Sprintf("value.%s[%d]", list.name, i)
			if err := item.check(field, list.extra); err != nil {
				return err
			}
			if item.Kind == "separator" {
				continue
			}
			if seen[item.key()] {
				return fmt.Errorf("%s repeats a destination", field)
			}
			seen[item.key()] = true
		}
		if list.name == "order" && !seen[plain("transactions").key()] {
			return fmt.Errorf("value.order must list the plain transactions role")
		}
	}
	return nil
}

func defaults(catalog []pages.Profile) State {
	order := []Item{
		plain("overview"), plain("transactions"), plain("review"), plain("recurring"), plain("accounts"),
		{Kind: "separator", Label: new("Reference")},
		plain("categories"), plain("tags"), plain("members"), plain("templates"),
	}
	return State{
		Pages: catalog, profiles: map[string]pages.Profile{},
		Navigation:  Setting[Navigation]{Revision: 1, Effective: Navigation{Order: order, Hidden: []Item{}, ShowFeaturedBalances: true}},
		DefaultPage: Setting[Item]{Revision: 1, Effective: plain("overview")},
		Roles:       Roles{Revision: 1},
	}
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
	var st State
	err := s.withLeases(ctx, func(ctx context.Context) (err error) {
		st, err = s.load(ctx)
		if err != nil {
			return err
		}
		return s.resolve(ctx, &st, "", nil)
	})
	return st, err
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
	state := defaults(profiles)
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

func (n Navigation) hiddenIndex(item Item) int {
	key := item.key()
	return slices.IndexFunc(n.Hidden, func(hidden Item) bool { return hidden.key() == key })
}

func (st State) visibility(section string) error {
	target := st.DefaultPage.Effective
	if st.DefaultPage.Value != nil {
		target = *st.DefaultPage.Value
	}
	i := st.Navigation.Effective.hiddenIndex(target)
	if i < 0 {
		return nil
	}
	if section != landing {
		return fmt.Errorf("value.hidden[%d] hides the landing destination. Remove it from hidden or choose another landing destination first", i)
	}
	if st.DefaultPage.Value == nil {
		return fmt.Errorf("reset would set value.role to overview. Unhide Overview in navigation.value.hidden[%d] first", i)
	}
	field := "value.role"
	if target.PageID != nil {
		field = "value.page_id"
	}
	return fmt.Errorf("%s selects a hidden destination. Unhide it in navigation first or choose another landing destination", field)
}

// ambiguous reports a page item whose page serves several roles, so no one address opens it. Only reads ask: the item is
// valid to store, and role writes change the answer without touching it.
func (st State) ambiguous(item Item, field string) *Notice {
	if item.PageID == nil {
		return nil
	}
	count := 0
	for _, target := range st.Roles.Effective {
		if !target.Default && target.PageID == *item.PageID {
			count++
		}
	}
	if count < 2 {
		return nil
	}
	return &Notice{field + ".page_id", "page serves several roles; name a role"}
}

// problem checks live references only. The section validator owns the item's shape.
func (st State) problem(item Item, field string, check func(pages.Scope) string) *Notice {
	var scope *pages.Scope
	var inputs Inputs
	if item.Inputs != nil {
		inputs = *item.Inputs
	}
	ids := inputs.ids()
	if item.PageID != nil {
		page, ok := st.profiles[*item.PageID]
		if !ok {
			return &Notice{field + ".page_id", fmt.Sprintf("page %q is missing", *item.PageID)}
		}
		for _, input := range page.AddressInputs {
			if input.Required {
				scope = page.Scope
				if input.Key == "prefix" && inputs.Prefix == nil || input.Key != "prefix" && ids[input.Key] == nil {
					return &Notice{field + ".inputs." + input.Key, "required by the page scope"}
				}
			}
		}
	} else if r := item.role(); r != nil {
		scope = r.scope
		if item.Entity != nil && scope != nil {
			if msg := check(pages.Scope{Source: "fixed", EntityKind: scope.EntityKind, ID: item.Entity}); msg != "" {
				return &Notice{field + ".entity", msg}
			}
		}
	}
	if scope != nil && scope.ScopeKind == "group" && inputs.Prefix != nil {
		if msg := check(pages.Scope{Source: "fixed", EntityKind: scope.EntityKind, Path: inputs.Prefix}); msg != "" {
			return &Notice{field + ".inputs.prefix", msg}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(ids)) {
		if ids[key] != nil {
			if msg := check(pages.Scope{Source: "fixed", EntityKind: key, ID: ids[key]}); msg != "" {
				return &Notice{field + ".inputs." + key, msg}
			}
		}
	}
	return nil
}

// resolve checks both choices on read or just the submitted section through commit.
func (s *Service) resolve(ctx context.Context, st *State, section string, write func(context.Context) error) error {
	st.resolveRoles()
	nav, land := &st.Navigation, &st.DefaultPage
	needsRefs := func(item Item) bool { return item.Entity != nil || item.Inputs != nil && *item.Inputs != (Inputs{}) }
	run := func(ctx context.Context, check func(pages.Scope) string) error {
		inspect := func(item Item, field string) *Notice {
			if write == nil {
				if n := st.ambiguous(item, field); n != nil {
					return n
				}
			}
			return st.problem(item, field, check)
		}
		if section != landing {
			collect := func(name string, items []Item) {
				for i, item := range items {
					if n := inspect(item, fmt.Sprintf("value.%s[%d]", name, i)); n != nil {
						nav.Notices = append(nav.Notices, *n)
					}
				}
			}
			collect("order", nav.Effective.Order)
			collect("hidden", nav.Effective.Hidden)
		}
		if section != navigation {
			if n := inspect(land.Effective, "value"); n != nil {
				land.Notices = []Notice{*n}
				land.Effective = plain("overview")
				if nav.Effective.hiddenIndex(land.Effective) >= 0 {
					land.Effective = plain("transactions")
				}
			}
		}
		if write == nil {
			return nil
		}
		if notices := slices.Concat(nav.Notices, land.Notices); len(notices) != 0 {
			return services.InvalidRequest(notices[0].Field + ": " + notices[0].Message)
		}
		if err := st.visibility(section); err != nil {
			return services.InvalidRequest(err.Error())
		}
		return write(ctx)
	}
	if section != navigation && needsRefs(land.Effective) || section != landing && (slices.ContainsFunc(nav.Effective.Order, needsRefs) || slices.ContainsFunc(nav.Effective.Hidden, needsRefs)) {
		return s.pages.WithScopeCheck(ctx, run)
	}
	return run(ctx, nil)
}

// SetNavigation replaces the complete layout or resets it when nil.
func (s *Service) SetNavigation(ctx context.Context, rev int64, v *Navigation) (int64, error) {
	return s.replace(ctx, navigation, rev, choice(v), func(_ State, after *State) error {
		after.Navigation = defaults(nil).Navigation
		if v != nil {
			after.Navigation.Effective = *v
		}
		return nil
	})
}

// SetDefaultPage replaces the destination or resets it when nil.
func (s *Service) SetDefaultPage(ctx context.Context, rev int64, v *Item) (int64, error) {
	return s.replace(ctx, landing, rev, choice(v), func(_ State, after *State) error {
		after.DefaultPage = defaults(nil).DefaultPage
		if v != nil {
			after.DefaultPage.Value, after.DefaultPage.Effective = v, *v
		}
		return nil
	})
}

// SetPageRoles replaces the complete role map or resets it when nil; a role left out returns to its built-in page.
func (s *Service) SetPageRoles(ctx context.Context, rev int64, v map[string]string) (int64, error) {
	if v == nil {
		v = map[string]string{}
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return 0, err
	}
	return s.replace(ctx, pageRoles, rev, raw, func(before State, after *State) error {
		after.Roles.Value = v
		if p, ok := stranded(before, *after); ok {
			return services.InvalidRequest(fmt.Sprintf("value.%s: page %q %s", p.role.name, p.page, p.lack))
		}
		return nil
	})
}

// PutPage stores a page definition through the pages service unless a role the page serves could no longer use it.
func (s *Service) PutPage(ctx context.Context, id string, document json.RawMessage) (pages.Record, error) {
	candidate, err := s.pages.Prepare(ctx, id, document)
	if err != nil {
		return pages.Record{}, err
	}
	profile := candidate.Profile()
	var record pages.Record
	err = s.writePage(ctx, id, &profile, func(ctx context.Context) (err error) {
		record, err = s.pages.Store(ctx, candidate)
		return err
	})
	return record, err
}

// DeletePage removes a page's stored definition unless a role the page serves cannot use what remains: Mina's default of
// a built-in page, or nothing for a custom page.
func (s *Service) DeletePage(ctx context.Context, id string) error {
	builtin, ok, err := s.pages.DefaultProfile(id)
	if err != nil {
		return err
	}
	var remaining *pages.Profile
	if ok {
		remaining = &builtin
	}
	return s.writePage(ctx, id, remaining, func(ctx context.Context) error { return s.pages.Delete(ctx, id) })
}

// choice is a setting's stored document: the default marker when v is nil.
func choice[T any](v *T) json.RawMessage {
	if v == nil {
		return json.RawMessage(marker)
	}
	raw, _ := json.Marshal(v)
	return raw
}

// replace stores a section document at the observed revision once propose accepts the state it leaves.
func (s *Service) replace(ctx context.Context, section string, rev int64, raw json.RawMessage, propose func(before State, after *State) error) (int64, error) {
	var record householdconfig.Record
	var proposed *State
	write := func(ctx context.Context) (err error) {
		record, err = s.config.ReplaceFeature(ctx, section, rev, raw)
		return err
	}
	err := s.commit(ctx, func(before State, after *State) error {
		current := map[string]int64{navigation: before.Navigation.Revision, landing: before.DefaultPage.Revision, pageRoles: before.Roles.Revision}[section]
		if rev != current {
			return services.PreconditionFailed("household config revision has changed")
		}
		proposed = after
		return propose(before, after)
	}, func(ctx context.Context) error {
		if section == pageRoles {
			return write(ctx)
		}
		return s.resolve(ctx, proposed, section, write)
	})
	return record.Revision, err
}

// writePage runs write once the page left under id, nil for none, strands no role.
func (s *Service) writePage(ctx context.Context, id string, page *pages.Profile, write func(context.Context) error) error {
	return s.commit(ctx, func(before State, after *State) error {
		delete(after.profiles, id)
		if page != nil {
			after.profiles[id] = *page
		}
		if p, ok := stranded(before, *after); ok {
			return services.Conflict(fmt.Sprintf("page %q serves the %s role, which needs %s; remap the role first", p.page, p.role.name, p.role.needs()))
		}
		return nil
	}, write)
}

// commit holds both leases while propose checks a write against the state it would leave and write applies it.
func (s *Service) commit(ctx context.Context, propose func(before State, after *State) error, write func(context.Context) error) error {
	return s.withLeases(ctx, func(ctx context.Context) error {
		before, err := s.load(ctx)
		if err != nil {
			return err
		}
		after := before
		after.profiles = maps.Clone(before.profiles)
		if err := propose(before, &after); err != nil {
			return err
		}
		return write(ctx)
	})
}

// ValidationFindings checks references after document validation, including before initialization.
func (s *Service) ValidationFindings(ctx context.Context, records []householdconfig.Record) ([]dbvalidation.Finding, error) {
	st, err := s.fromRecords(ctx, records)
	if err != nil {
		return nil, err
	}
	if err := s.resolve(ctx, &st, "", nil); err != nil {
		return nil, err
	}
	var findings []dbvalidation.Finding
	if err := st.visibility(navigation); err != nil {
		findings = append(findings, dbvalidation.Finding{Severity: dbvalidation.SeverityError, Layer: "invariant", Message: err.Error()})
	}
	for _, n := range slices.Concat(st.Navigation.Notices, st.DefaultPage.Notices, st.Roles.Notices) {
		findings = append(findings, dbvalidation.Finding{Severity: dbvalidation.SeverityWarning, Layer: "referential", ShellField: n.Field, Message: "shell " + n.Field + ": " + n.Message})
	}
	return findings, nil
}
