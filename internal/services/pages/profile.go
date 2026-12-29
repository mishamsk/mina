package pages

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"golang.org/x/text/cases"
)

// AddressInput describes a URL key read by the page itself (required) or a widget.
type AddressInput struct {
	Key, EntityKind, ScopeKind string
	Required                   bool
}

// Profile describes the page to the shell without exposing individual widgets.
type Profile struct {
	Summary
	AddressInputs []AddressInput
	// Scope is the page's declared shell scope, nil when it declares none.
	Scope *Scope
	// Editor is the page's one editable widget, nil when it holds none.
	Editor *Editor
}

// Editor is a page's editable widget: a management list's kind or transactions for the full browser, and whether the
// widget binds a scope.
type Editor struct {
	Kind   string
	Scoped bool
}

// Profiles returns every current page in List order: each catalogued built-in as stored or by Mina's default, then
// custom pages by case-folded title and ID.
func (s *Service) Profiles(ctx context.Context) ([]Profile, error) {
	stored, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	overrides := map[string]Profile{}
	custom := []Profile{}
	for _, row := range stored {
		page, err := row.decode(s.clock.Now())
		if err != nil {
			return nil, fmt.Errorf("decode stored page %q: %w", row.ID, err)
		}
		if catalogued(row.ID) {
			overrides[row.ID] = page.profile(SourceOverride)
		} else {
			custom = append(custom, page.profile(SourceCustom))
		}
	}
	result := []Profile{}
	for _, id := range builtinPageIDs {
		profile, ok := overrides[id]
		if !ok {
			if profile, _, err = s.DefaultProfile(id); err != nil {
				return nil, err
			}
		}
		result = append(result, profile)
	}
	fold := cases.Fold()
	slices.SortFunc(custom, func(a, b Profile) int {
		if order := strings.Compare(fold.String(a.Title), fold.String(b.Title)); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})
	return append(result, custom...), nil
}

// DefaultProfile returns the profile of Mina's default definition of a built-in page; ok is false for any other ID.
func (s *Service) DefaultProfile(id string) (Profile, bool, error) {
	if !catalogued(id) {
		return Profile{}, false, nil
	}
	document, err := encode(builtinDefinitions[id])
	if err != nil {
		return Profile{}, false, err
	}
	page, err := decode(document, s.clock.Now())
	if err != nil {
		return Profile{}, false, fmt.Errorf("decode default page %q: %w", id, err)
	}
	return page.profile(SourceDefault), true, nil
}

// Profile is the candidate's profile once stored.
func (c Candidate) Profile() Profile {
	return c.page.profile(source(c.page.ID))
}

func (page decodedPage) profile(source Source) Profile {
	profile := Profile{Summary: Summary{ID: page.ID, Title: page.Title, Source: source}, Scope: page.Scope}
	addInput := func(scope *Scope, required bool) {
		if scope == nil || scope.Source != scopeSourceURL {
			return
		}
		key := scope.EntityKind
		if scope.ScopeKind == scopeGroup {
			key = "prefix"
		}
		if !slices.ContainsFunc(profile.AddressInputs, func(input AddressInput) bool { return input.Key == key }) {
			profile.AddressInputs = append(profile.AddressInputs, AddressInput{key, scope.EntityKind, scope.ScopeKind, required})
		}
	}
	addInput(page.Scope, true)
	for index, widget := range page.Widgets {
		addInput(widget.Scope, false)
		if page.kinds[index].editor {
			profile.Editor = &Editor{Kind: widget.Kind, Scoped: widget.Scope != nil}
		}
	}
	return profile
}
