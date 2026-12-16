package pages

import (
	"fmt"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/transactions"
)

// Entity is one stored row a page configuration may name: a stable ID and its FQN or member name.
type Entity struct {
	ID   int64
	Name string
}

// References is one read of every entity page configuration may name, hidden rows included. Active slices hold
// non-tombstoned rows; RecurringDefinitionIDs holds every stored definition, cancelled ones included.
type References struct {
	Accounts               []Entity
	Categories             []Entity
	Tags                   []Entity
	Members                []Entity
	RecurringDefinitions   []Entity
	RecurringDefinitionIDs []int64
}

type referenceKind string

const (
	referenceAccount   referenceKind = "account"
	referenceCategory  referenceKind = "category"
	referenceTag       referenceKind = "tag"
	referenceMember    referenceKind = "member"
	referenceRecurring referenceKind = "recurring definition"
)

// reference is one entity a widget configuration names: by ID, by exact name or FQN, or by an FQN path matched at or
// under. Negated references sit under a filter's not.
type reference struct {
	field   string
	kind    referenceKind
	id      int64
	name    string
	scoped  bool
	negated bool
}

// problem is one configuration reference that does not resolve.
type problem struct {
	widget  int
	field   string
	message string
}

var filterReferenceKinds = map[transactions.FilterField]referenceKind{
	transactions.FilterFieldAccount:             referenceAccount,
	transactions.FilterFieldCategory:            referenceCategory,
	transactions.FilterFieldTag:                 referenceTag,
	transactions.FilterFieldRecurringDefinition: referenceRecurring,
}

// filterReferences lists a parsed filter's entity terms under AND, OR and NOT. Wildcards without a target name nothing.
func filterReferences(field string, expression transactions.FilterExpression, negated bool) []reference {
	switch node := expression.(type) {
	case *transactions.FilterAnd:
		return termReferences(field, node.Terms, negated)
	case *transactions.FilterOr:
		return termReferences(field, node.Terms, negated)
	case *transactions.FilterNot:
		return filterReferences(field, node.Term, !negated)
	case *transactions.FilterEntityTerm:
		if node.Scoped && node.FQN == "" {
			return nil
		}
		return []reference{{field: field, kind: filterReferenceKinds[node.Field], id: node.EntityID, name: node.FQN, scoped: node.Scoped, negated: negated}}
	case *transactions.FilterMemberTerm:
		return []reference{{field: field, kind: referenceMember, id: node.MemberID, name: node.Name, negated: negated}}
	}
	return nil
}

func termReferences(field string, terms []transactions.FilterExpression, negated bool) []reference {
	result := []reference{}
	for _, term := range terms {
		result = append(result, filterReferences(field, term, negated)...)
	}
	return result
}

// problems checks every widget's references against one read of stored entities, in widget then field order.
func (p decodedPage) problems(refs References) []problem {
	result := []problem{}
	seen := make(map[problem]bool)
	for index, config := range p.configs {
		for _, ref := range config.references() {
			if message, ok := refs.check(ref); !ok {
				issue := problem{widget: index, field: ref.field, message: message}
				if !seen[issue] {
					seen[issue] = true
					result = append(result, issue)
				}
			}
		}
	}
	return result
}

func (r References) entities(kind referenceKind) []Entity {
	switch kind {
	case referenceAccount:
		return r.Accounts
	case referenceCategory:
		return r.Categories
	case referenceTag:
		return r.Tags
	case referenceMember:
		return r.Members
	default:
		return r.RecurringDefinitions
	}
}

// check resolves one reference. IDs follow renames; exact names must match an active row; a path stays valid while
// an active row lies at or under it. Existing cancelled recurring definitions remain valid by ID.
func (r References) check(ref reference) (string, bool) {
	entities := r.entities(ref.kind)
	var message string
	switch {
	case ref.id > 0 && ref.kind == referenceRecurring:
		for _, id := range r.RecurringDefinitionIDs {
			if id == ref.id {
				return "", true
			}
		}
		message = fmt.Sprintf("%s #%d does not exist", ref.kind, ref.id)
	case ref.id > 0:
		for _, entity := range entities {
			if entity.ID == ref.id {
				return "", true
			}
		}
		message = fmt.Sprintf("%s #%d is not active", ref.kind, ref.id)
	case ref.scoped:
		for _, entity := range entities {
			if services.FQNAtOrUnder(entity.Name, ref.name) {
				return "", true
			}
		}
		message = fmt.Sprintf("%s path %q has no active %s at or under it", ref.kind, ref.name, ref.kind)
	default:
		for _, entity := range entities {
			if entity.Name == ref.name {
				return "", true
			}
		}
		message = fmt.Sprintf("%s %q is not active", ref.kind, ref.name)
	}
	if ref.negated && (ref.scoped || ref.id > 0) {
		message += "; under not, the filter can match every row"
	}
	return message, false
}
