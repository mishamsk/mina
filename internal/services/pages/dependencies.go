package pages

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

// need is one variable a block needs, by index, and the variables it reads itself. refused is why the check does not
// admit its query.
type need struct {
	index   int
	reads   map[string]bool
	refused error
}

// checkVariables checks every query variable's SQL and that no variable needs itself, whether or not a block reads it.
func (s *Service) checkVariables(ctx context.Context, variables []variable, now time.Time) error {
	all := make(map[string]bool, len(variables))
	for _, declared := range variables {
		all[declared.id] = true
	}
	needs, err := s.dependencies(ctx, variables, sqlNames(variables, values.LocalCivilDateFromTime(now)), all)
	for _, needed := range needs {
		if needed.refused != nil {
			return needed.refused
		}
	}
	return err
}

// needs lists the variables a widget's configuration needs. Problems of a SQL widget's own query are reported at field.
func (s *Service) needs(ctx context.Context, field string, config widgetConfig, variables []variable, names SQLNames) ([]need, error) {
	used := config.variables()
	if report, ok := config.(SQLConfig); ok {
		var err error
		if used, err = s.repo.CheckSQL(ctx, report.Query, names); err != nil {
			return nil, sqlError(field, err)
		}
	}
	return s.dependencies(ctx, variables, names, used)
}

// dependencies lists the variables in used and all they need, each after what it needs. A variable that needs itself
// is rejected by its field.
func (s *Service) dependencies(ctx context.Context, variables []variable, names SQLNames, used map[string]bool) ([]need, error) {
	var order []need
	var add func(used map[string]bool, path []string) error
	add = func(used map[string]bool, path []string) error {
		for index, declared := range variables {
			if !used[declared.id] || slices.ContainsFunc(order, func(known need) bool { return known.index == index }) {
				continue
			}
			field := variableField(index, declared.textField())
			if start := slices.Index(path, declared.id); start >= 0 {
				return invalid(field, "needs itself: "+strings.Join(append(path[start:], declared.id), " → "))
			}
			needed := need{index: index}
			switch declared.kind {
			case variableQuery:
				var err error
				if needed.reads, err = s.repo.CheckSQL(ctx, declared.text, names); err != nil {
					if needed.refused = sqlError(field, err); !isRefusal(needed.refused) {
						return err
					}
				}
			case variableFilter:
				needed.reads = filterVariables(declared.name.Filter.Expression)
			}
			if err := add(needed.reads, append(path, declared.id)); err != nil {
				return err
			}
			order = append(order, needed)
		}
		return nil
	}
	err := add(used, nil)
	return order, err
}

// filterVariables lists the page variables a filter's terms read.
func filterVariables(expression transactions.FilterExpression) map[string]bool {
	read := map[string]bool{}
	for term := range transactions.FilterTerms(expression) {
		if parameter := transactions.TermParameter(term); parameter != nil {
			read[variableID(parameter.Name)] = true
		}
	}
	return read
}

// variableID is the variable a written name reads: the query of query.figure, or the name itself.
func variableID(name string) string {
	id, _, _ := strings.Cut(name, ".")
	return id
}

// isRefusal tells an error for the page's author from one of the server.
func isRefusal(err error) bool {
	refused := (*services.Error)(nil)
	return errors.As(err, &refused) && refused.Code == services.ErrorCodeInvalidRequest
}
