package transactions

import (
	"context"
	"errors"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/accounts"
	"github.com/mishamsk/mina/internal/services/categories"
	"github.com/mishamsk/mina/internal/services/members"
	"github.com/mishamsk/mina/internal/services/tags"
)

// FilterEntityLookup finds the active entity of one kind with an exact name, or returns services.ErrInvalidReference.
type FilterEntityLookup func(field FilterField, name string) (int64, error)

// ResolveFilterEntities gives every term that names one entity exactly that entity's ID. A name without an active
// entity is an invalid request.
func ResolveFilterEntities(expression FilterExpression, lookup FilterEntityLookup) error {
	for term := range FilterTerms(expression) {
		var (
			id    *int64
			field FilterField
			name  string
		)
		switch node := term.(type) {
		case *FilterEntityTerm:
			if !node.Scoped {
				id, field, name = &node.EntityID, node.Field, node.FQN
			}
		case *FilterMemberTerm:
			id, field, name = &node.MemberID, FilterFieldMember, node.Name
		}
		if id == nil || *id > 0 || TermParameter(term) != nil {
			continue
		}
		found, err := lookup(field, name)
		if errors.Is(err, services.ErrInvalidReference) {
			return invalidTransactionFilterReferenceError()
		}
		if err != nil {
			return err
		}
		*id = found
	}
	return nil
}

// activeFilterEntity looks an entity up through its owning service, hidden ones included.
func (s *Service) activeFilterEntity(ctx context.Context) FilterEntityLookup {
	return func(field FilterField, name string) (int64, error) {
		switch field {
		case FilterFieldRecurringDefinition:
			return s.recurring.ActiveReferenceIDByFQN(ctx, name)
		case FilterFieldAccount:
			reference, err := s.accounts.ActiveReferenceByFQN(ctx, name, accounts.ReferenceOptions{AllowHidden: true})
			return reference.ID, err
		case FilterFieldCategory:
			reference, err := s.categories.ActiveReferenceByFQN(ctx, name, categories.ReferenceOptions{AllowHidden: true})
			return reference.ID, err
		case FilterFieldTag:
			reference, err := s.tags.ActiveReferenceByFQN(ctx, name, tags.ReferenceOptions{AllowHidden: true})
			return reference.ID, err
		case FilterFieldMember:
			reference, err := s.members.ActiveReferenceByName(ctx, name, members.ReferenceOptions{AllowHidden: true})
			return reference.ID, err
		default:
			panic("unsupported transaction filter entity field")
		}
	}
}
