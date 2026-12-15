package transactions

import (
	"context"
	"time"
)

const (
	maxFilterLength            = 4096
	maxFilterTerms             = 100
	maxFilterDepth             = 10
	maxFilterRelativeMagnitude = 100000
)

func (s *Service) resolveTransactionFilter(ctx context.Context, text string) (*ResolvedFilter, error) {
	expression, err := parseFilterExpression(text, s.clock.Now().UTC())
	if err != nil {
		return nil, err
	}
	if err := s.resolveFilterReferences(ctx, expression); err != nil {
		return nil, err
	}
	return &ResolvedFilter{Expression: expression}, nil
}

// ParseFilter parses one transaction filter expression without resolving entity references.
// Relative offsets resolve against now in UTC; syntax and limit failures are invalid requests.
func ParseFilter(text string, now time.Time) (FilterExpression, error) {
	return parseFilterExpression(text, now.UTC())
}
