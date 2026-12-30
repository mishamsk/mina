package pages

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

// checkVariables checks every query variable's SQL and that no variable needs itself, whether or not a block reads it.
func (s *Service) checkVariables(ctx context.Context, variables []variable, now time.Time) error {
	all := make(map[string]bool, len(variables))
	for _, declared := range variables {
		all[declared.id] = true
	}
	_, err := s.dependencies(ctx, variables, sqlNames(variables, values.LocalCivilDateFromTime(now)), all)
	return err
}

// queryNeeds checks a block's SQL, reporting its problems at field, and lists by index the variables it needs.
func (s *Service) queryNeeds(ctx context.Context, field string, query string, variables []variable, names SQLNames) ([]int, error) {
	used, err := s.repo.CheckSQL(ctx, query, names)
	if err != nil {
		return nil, sqlError(field, err)
	}
	return s.dependencies(ctx, variables, names, used)
}

// dependencies lists the variables in used and all they need, each after what it needs. A variable that needs itself
// is rejected by its field.
func (s *Service) dependencies(ctx context.Context, variables []variable, names SQLNames, used map[string]bool) ([]int, error) {
	var order []int
	var add func(used map[string]bool, path []string) error
	add = func(used map[string]bool, path []string) error {
		for index, declared := range variables {
			if !used[declared.id] || slices.Contains(order, index) {
				continue
			}
			field := variableField(index, declared.textField())
			if start := slices.Index(path, declared.id); start >= 0 {
				return invalid(field, "needs itself: "+strings.Join(append(path[start:], declared.id), " → "))
			}
			needs := map[string]bool{}
			switch declared.kind {
			case variableQuery:
				var err error
				if needs, err = s.repo.CheckSQL(ctx, declared.text, names); err != nil {
					return sqlError(field, err)
				}
			case variableFilter:
				for term := range transactions.FilterTerms(declared.name.Filter.Expression) {
					if parameter := transactions.TermParameter(term); parameter != nil {
						id, _, _ := strings.Cut(parameter.Name, ".")
						needs[id] = true
					}
				}
			}
			if err := add(needs, append(path, declared.id)); err != nil {
				return err
			}
			order = append(order, index)
		}
		return nil
	}
	return order, add(used, nil)
}
