package pages

import (
	"context"
	"time"

	"github.com/mishamsk/mina/internal/services/transactions"
)

// ParsePageFilter parses a transaction list's filter with what the names of the page it reads hold. A variable that
// cannot be worked out ends the read with its field, as in a SQL read.
func (s *Service) ParsePageFilter(ctx context.Context, page transactions.PageRead, text string) (transactions.FilterExpression, error) {
	now := s.clock.Now()
	variables, names, err := s.pageNames(ctx, page, now)
	if err != nil {
		return nil, err
	}
	expression, err := names.parseFilter(text, now)
	if err != nil {
		return nil, err
	}
	needs, err := s.dependencies(ctx, variables, names, filterVariables(expression))
	if err != nil {
		return nil, err
	}
	err = s.resolve(ctx, now, variables, names, needs, false, func(_ SQLSnapshot, read resolved) error {
		expression, err = read.names.parseFilter(text, now)
		return err
	})
	return expression, err
}

// PageFilter works out a filter variable of a page, with the IDs of the entities it names. A variable that cannot be
// worked out, this one included, ends the read with its field, as in a SQL read.
func (s *Service) PageFilter(ctx context.Context, page transactions.PageRead, id string) (transactions.PageFilter, error) {
	now := s.clock.Now()
	variables, names, err := s.pageNames(ctx, page, now)
	if err != nil {
		return transactions.PageFilter{}, err
	}
	if err := checkFilterVariable("filter", id, names); err != nil {
		return transactions.PageFilter{}, err
	}
	needs, err := s.dependencies(ctx, variables, names, map[string]bool{id: true})
	if err != nil {
		return transactions.PageFilter{}, err
	}
	var filter transactions.PageFilter
	err = s.resolve(ctx, now, variables, names, needs, false, func(snapshot SQLSnapshot, read resolved) error {
		filter = *read.names[id].Filter
		return snapshot.ResolveFilter(ctx, id, read.names)
	})
	return filter, err
}

// pageNames gives one read at now a page's variables and what their names hold. A page Mina ships has no variables.
func (s *Service) pageNames(ctx context.Context, page transactions.PageRead, now time.Time) ([]variable, SQLNames, error) {
	stored, err := s.loadStored(ctx, page.ID, now)
	if err != nil {
		return nil, nil, err
	}
	var variables []variable
	if stored != nil {
		variables = stored.variables
	}
	names, err := readNames(variables, now, page.Inputs)
	return variables, names, err
}
