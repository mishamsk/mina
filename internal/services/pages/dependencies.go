package pages

import (
	"context"
	"errors"
	"fmt"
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

// VariableReads is which variables of a page each of its variables and widgets reads, directly or through others, by ID
// and in the page's order. What reads none is left out.
type VariableReads struct {
	Variables map[string][]string
	Widgets   map[string][]string
}

func noReads() VariableReads {
	return VariableReads{Variables: map[string][]string{}, Widgets: map[string][]string{}}
}

// pageReads works out what the page's variables and widgets read, whether or not a block reads a variable. A problem
// its author can mend, such as a query the check does not admit, comes back beside the rest; a refused query reads none.
func (s *Service) pageReads(ctx context.Context, page decodedPage, now time.Time) (VariableReads, error) {
	names := sqlNames(page.variables, values.LocalCivilDateFromTime(now))
	needs, problem := s.checkVariables(ctx, page.variables, names)
	if problem != nil && !isRefusal(problem) {
		return VariableReads{}, problem
	}
	reads := noReads()
	add := func(to map[string][]string, reader string, used map[string]bool) {
		all := map[string]bool{}
		for id := range used {
			all[id] = true
			for _, further := range reads.Variables[id] {
				all[further] = true
			}
		}
		for _, declared := range page.variables {
			if all[declared.id] {
				to[reader] = append(to[reader], declared.id)
			}
		}
	}
	for _, needed := range needs {
		add(reads.Variables, page.variables[needed.index].id, needed.reads)
	}
	for index, config := range page.configs {
		used, err := s.used(ctx, fmt.Sprintf("widgets[%d].config.query", index), config, names)
		if err != nil && !isRefusal(err) {
			return VariableReads{}, err
		}
		if problem == nil {
			problem = err
		}
		if follows := page.Widgets[index].Reads; follows != nil {
			used[follows.Period] = true
		}
		add(reads.Widgets, page.Widgets[index].ID, used)
	}
	return reads, problem
}

// checkVariables lists what every variable reads, each after what it reads, and checks each query variable's SQL and
// that no variable needs itself.
func (s *Service) checkVariables(ctx context.Context, variables []variable, names SQLNames) ([]need, error) {
	all := make(map[string]bool, len(variables))
	for _, declared := range variables {
		all[declared.id] = true
	}
	needs, err := s.dependencies(ctx, variables, names, all)
	for _, needed := range needs {
		if needed.refused != nil {
			return needs, needed.refused
		}
	}
	return needs, err
}

// used lists the names a widget's configuration reads itself. Problems of a SQL widget's own query are reported at field.
func (s *Service) used(ctx context.Context, field string, config widgetConfig, names SQLNames) (map[string]bool, error) {
	report, ok := config.(SQLConfig)
	if !ok {
		return config.variables(), nil
	}
	used, err := s.repo.CheckSQL(ctx, report.Query, names)
	if err != nil {
		return nil, sqlError(field, err)
	}
	return used, nil
}

// needs lists the variables a widget's configuration needs. Problems of a SQL widget's own query are reported at field.
func (s *Service) needs(ctx context.Context, field string, config widgetConfig, variables []variable, names SQLNames) ([]need, error) {
	used, err := s.used(ctx, field, config, names)
	if err != nil {
		return nil, err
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

// variableID is the variable a written name reads: the query or period before a dot, or the name itself.
func variableID(name string) string {
	id, _, _ := strings.Cut(name, ".")
	return id
}

// isRefusal tells an error for the page's author from one of the server.
func isRefusal(err error) bool {
	refused := (*services.Error)(nil)
	return errors.As(err, &refused) && refused.Code == services.ErrorCodeInvalidRequest
}
