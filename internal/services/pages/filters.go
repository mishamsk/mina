package pages

import (
	"context"

	"github.com/mishamsk/mina/internal/services/transactions"
)

// ParsePageFilter parses a transaction list's filter with what the names of the page it reads hold. A variable that
// cannot be worked out ends the read with its field, as in a SQL read.
func (s *Service) ParsePageFilter(ctx context.Context, page transactions.PageRead, text string) (transactions.FilterExpression, error) {
	now := s.clock.Now()
	stored, err := s.loadStored(ctx, page.ID, now)
	if err != nil {
		return nil, err
	}
	var variables []variable // a page Mina ships has none
	if stored != nil {
		variables = stored.variables
	}
	names, err := readNames(variables, now, page.Inputs)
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
