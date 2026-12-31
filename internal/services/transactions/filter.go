package transactions

import "context"

const (
	maxFilterLength            = 4096
	maxFilterTerms             = 100
	maxFilterDepth             = 10
	maxFilterRelativeMagnitude = 100000
)

// parseListFilter parses a list's filter, with the names of its page when it has one.
func (s *Service) parseListFilter(ctx context.Context, text string, page PageRead) (FilterExpression, error) {
	if page.ID != "" {
		return s.pages.ParsePageFilter(ctx, page, text)
	}
	return ParseFilter(text, s.clock.Now(), nil)
}
