package dataaggregates

import (
	"context"
	"fmt"
	"strings"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/categories"
	"github.com/mishamsk/mina/internal/services/transactions"
)

// Terms combines alternative leaf IDs and literal paths in one dimension.
type Terms struct {
	IDs   []int64
	Paths []string
}

func (t Terms) count() int { return len(t.IDs) + len(t.Paths) }

// SelectionInput holds the authored selectors of a general flow report. Filter is the ID of a filter variable of Page
// that narrows the report beside them.
type SelectionInput struct {
	EconomicIntent                       *categories.CategoryEconomicIntent
	IncludeCategories, ExcludeCategories Terms
	IncludeTags, ExcludeTags             Terms
	Page                                 transactions.PageRead
	Filter                               string
}

func (i SelectionInput) empty() bool {
	return i.Filter == "" && i.EconomicIntent == nil && i.IncludeCategories.count()+i.ExcludeCategories.count()+i.IncludeTags.count()+i.ExcludeTags.count() == 0
}

func (i SelectionInput) categoriesAvailable() bool {
	return i.IncludeCategories.count() != 1 || len(i.IncludeCategories.IDs) == 0
}

// CategoryParent returns the sole included path for immediate-child breakdowns.
func (i SelectionInput) CategoryParent() string {
	if i.IncludeCategories.count() == 1 && len(i.IncludeCategories.Paths) == 1 {
		return i.IncludeCategories.Paths[0]
	}
	return ""
}

// Selector names a literal path or the current leaf of a stable ID.
type Selector struct {
	ID  *int64
	FQN string
}

// Selection echoes the authored terms in input order, IDs before paths, and the ID of the page filter.
type Selection struct {
	EconomicIntent                       *categories.CategoryEconomicIntent
	IncludeCategories, ExcludeCategories []Selector
	IncludeTags, ExcludeTags             []Selector
	Filter                               string
	CategoriesAvailable                  bool
}

// FlowFilter restricts records by eligible categories, and transactions by tag inclusion and veto and by a page's filter.
// A nil category slice or page filter is unrestricted. A non-nil empty slice matches nothing.
type FlowFilter struct {
	CategoryIDs                  []int64
	IncludeTagIDs, ExcludeTagIDs []int64
	CategoryParent               string
	Page                         *transactions.PageFilter
}

type resolvedSelection struct {
	entity Scope
	metric CoreMetric
	echo   *Selection
	filter FlowFilter
}

func (r resolvedSelection) accountsOnly() bool {
	return r.entity.EntityKind == EntityKindCategory && r.entity.ScopeKind == ScopeKindLeaf || r.echo != nil && !r.echo.CategoriesAvailable
}

// pageFilter works out the filter variable a selection names, nil without one.
func (s *Service) pageFilter(ctx context.Context, input SelectionInput) (*transactions.PageFilter, error) {
	switch {
	case input.Filter == "" && (input.Page.ID != "" || len(input.Page.Inputs) > 0):
		return nil, fieldError("filter", "page_id and input need filter, the page's filter variable that narrows the report")
	case input.Filter == "":
		return nil, nil
	case input.Page.ID == "":
		return nil, fieldError("page_id", "filter needs page_id, the page that declares it")
	}
	filter, err := s.pages.PageFilter(ctx, input.Page, input.Filter)
	if err == nil && filter.Records {
		err = fieldError("filter", "filter must be a filter over transactions")
	}
	return &filter, err
}

// Detail reads use the same expansion, but require a real group and preserve entity errors and identity.
func (s *Service) resolveSelection(ctx context.Context, entity Scope, input SelectionInput) (resolvedSelection, error) {
	result := resolvedSelection{entity: entity, metric: CoreMetricNetFlow}
	detail := entity.EntityKind != EntityKindHousehold
	if detail {
		var terms Terms
		if entity.EntityID != nil {
			if *entity.EntityID <= 0 {
				return result, services.InvalidRequest(string(entity.EntityKind) + "_id must be positive")
			}
			terms.IDs = []int64{*entity.EntityID}
		} else {
			if err := services.ValidateFQN(entity.FQN); err != nil {
				return result, err
			}
			terms.Paths = []string{entity.FQN}
		}
		input = SelectionInput{}
		if entity.EntityKind == EntityKindCategory {
			input.IncludeCategories = terms
		} else {
			input.IncludeTags = terms
		}
	}
	if input.empty() {
		return result, nil
	}
	echo := Selection{EconomicIntent: input.EconomicIntent, Filter: input.Filter, CategoriesAvailable: input.categoriesAvailable()}
	if !detail {
		result.echo = &echo
	}
	if input.EconomicIntent != nil || input.IncludeCategories.count()+input.ExcludeCategories.count() > 0 {
		refs, err := s.categories.ActiveReferences(ctx)
		if err != nil {
			return result, err
		}
		names := make(map[int64]string, len(refs))
		for _, ref := range refs {
			names[ref.ID] = ref.FQN
		}
		included, terms, err := resolveTerms(names, input.IncludeCategories, "include_category", detail)
		if err != nil {
			return result, err
		}
		echo.IncludeCategories = terms
		excluded, terms, err := resolveTerms(names, input.ExcludeCategories, "exclude_category", false)
		if err != nil {
			return result, err
		}
		echo.ExcludeCategories = terms
		result.filter.CategoryIDs = []int64{}
		parent := input.CategoryParent()
		expense, income := false, false
		for _, ref := range refs {
			if ref.FQN == parent {
				parent = ""
			}
			if included != nil && !included[ref.ID] || excluded[ref.ID] || input.EconomicIntent != nil && ref.EconomicIntent != *input.EconomicIntent {
				continue
			}
			result.filter.CategoryIDs = append(result.filter.CategoryIDs, ref.ID)
			expense = expense || ref.EconomicIntent == categories.CategoryEconomicIntentExpense
			income = income || ref.EconomicIntent == categories.CategoryEconomicIntentIncome
		}
		result.filter.CategoryParent = parent
		if len(result.filter.CategoryIDs) == 0 && input.EconomicIntent != nil {
			expense = *input.EconomicIntent == categories.CategoryEconomicIntentExpense
			income = *input.EconomicIntent == categories.CategoryEconomicIntentIncome
		}
		if expense && !income {
			result.metric = CoreMetricNetSpend
		}
		if income && !expense {
			result.metric = CoreMetricNetIncome
		}
		if detail {
			result.entity.FQN = echo.IncludeCategories[0].FQN
		}
	}
	if input.IncludeTags.count()+input.ExcludeTags.count() > 0 {
		refs, err := s.tags.ActiveReferences(ctx)
		if err != nil {
			return result, err
		}
		names := make(map[int64]string, len(refs))
		for _, ref := range refs {
			names[ref.ID] = ref.FQN
		}
		included, terms, err := resolveTerms(names, input.IncludeTags, "include_tag", detail)
		if err != nil {
			return result, err
		}
		echo.IncludeTags = terms
		excluded, terms, err := resolveTerms(names, input.ExcludeTags, "exclude_tag", false)
		if err != nil {
			return result, err
		}
		echo.ExcludeTags = terms
		for _, ref := range refs {
			if included[ref.ID] {
				result.filter.IncludeTagIDs = append(result.filter.IncludeTagIDs, ref.ID)
			}
			if excluded[ref.ID] {
				result.filter.ExcludeTagIDs = append(result.filter.ExcludeTagIDs, ref.ID)
			}
		}
		if detail {
			result.entity.FQN = echo.IncludeTags[0].FQN
		}
	}
	return result, nil
}

func resolveTerms(names map[int64]string, terms Terms, prefix string, detail bool) (map[int64]bool, []Selector, error) {
	if terms.count() == 0 {
		return nil, nil, nil
	}
	ids := map[int64]bool{}
	selectors := make([]Selector, 0, terms.count())
	for i, id := range terms.IDs {
		fqn, ok := names[id]
		if !ok {
			if detail {
				return nil, nil, services.NotFound(strings.TrimPrefix(prefix, "include_") + " not found")
			}
			field := fmt.Sprintf("%s_id[%d]", prefix, i)
			return nil, nil, fieldError(field, field+" does not name an active leaf")
		}
		ids[id] = true
		selectors = append(selectors, Selector{ID: &id, FQN: fqn})
	}
	for i, path := range terms.Paths {
		field := fmt.Sprintf("%s_path[%d]", prefix, i)
		if !detail && services.ValidateFQN(path) != nil {
			return nil, nil, fieldError(field, field+" must be a valid path")
		}
		found := false
		for id, name := range names {
			if services.FQNAtOrUnder(name, path) && (!detail || name != path) {
				found = true
				ids[id] = true
			}
		}
		if !found {
			if detail {
				return nil, nil, services.NotFound(strings.TrimPrefix(prefix, "include_") + " group not found")
			}
			return nil, nil, fieldError(field, field+" has no active leaf at or below the path")
		}
		selectors = append(selectors, Selector{FQN: path})
	}
	return ids, selectors, nil
}
