package transactions

import (
	"context"

	"github.com/mishamsk/mina/internal/services"
)

const (
	maxFilterLength            = 4096
	maxFilterTerms             = 100
	maxFilterDepth             = 10
	maxFilterRelativeMagnitude = 100000
)

// parseListFilter parses a list's filter, with the names of its page when it has one.
func (s *Service) parseListFilter(ctx context.Context, text string, page PageRead) (FilterExpression, error) {
	switch {
	case page.ID != "":
		return s.pages.ParsePageFilter(ctx, page, text)
	case len(page.Inputs) > 0:
		return nil, services.InvalidRequest("input needs page_id, the page whose value it replaces")
	default:
		return ParseFilter(text, s.clock.Now(), nil)
	}
}
