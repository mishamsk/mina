package pages

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/transactions"
)

// Entity is one stored row a page configuration may name: a stable ID and its FQN or member name.
type Entity struct {
	ID   int64
	Name string
}

// LedgerIDs are the transactions and journal records page configuration names by ID.
type LedgerIDs struct {
	Transactions []int64
	Records      []int64
}

// References is one read of every entity page configuration may name, hidden rows included. Active slices hold
// non-tombstoned rows; RecurringDefinitionIDs holds every stored definition, cancelled ones included. LedgerIDs holds
// those of the asked IDs that are not deleted.
type References struct {
	LedgerIDs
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
	// Ledger rows are named by ID only.
	referenceTransaction referenceKind = "transaction"
	referenceRecord      referenceKind = "record"
)

// reference is one entity a scope or widget configuration names: by ID, by exact name or FQN, or by an FQN path
// matched at or under. Negated references sit under a filter's not.
type reference struct {
	widget  int
	field   string
	kind    referenceKind
	id      int64
	name    string
	scoped  bool
	negated bool
}

// problem is one reference that does not resolve, in the page scope (widget -1) or in a widget's binding or
// configuration; field is relative to the page or widget, such as scope.path or config.filter.
type problem struct {
	widget    int
	field     string
	message   string
	reference string
}

// path is the problem's indexed field in the page document.
func (p problem) path() string {
	if p.widget < 0 {
		return p.field
	}
	return fmt.Sprintf("widgets[%d].%s", p.widget, p.field)
}

var filterReferenceKinds = map[transactions.FilterField]referenceKind{
	transactions.FilterFieldAccount:             referenceAccount,
	transactions.FilterFieldCategory:            referenceCategory,
	transactions.FilterFieldTag:                 referenceTag,
	transactions.FilterFieldRecurringDefinition: referenceRecurring,
	transactions.FilterFieldTransaction:         referenceTransaction,
	transactions.FilterFieldRecord:              referenceRecord,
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

// scopeReference is the entity a fixed scope names under field: a leaf by ID or a group path matched at or under.
func scopeReference(scope *Scope, field string) *reference {
	switch {
	case scope == nil || scope.Source != scopeSourceFixed:
		return nil
	case scope.ID != nil:
		return &reference{field: field + ".id", kind: referenceKind(scope.EntityKind), id: *scope.ID}
	default:
		return &reference{field: field + ".path", kind: referenceKind(scope.EntityKind), name: *scope.Path, scoped: true}
	}
}

func (ref reference) canMatchAll() bool {
	return ref.negated && (ref.scoped || ref.id > 0)
}

// describe is the reference as a person reads it, without its ID.
func (ref reference) describe() string {
	var entity string
	switch {
	case ref.id > 0:
		entity = fmt.Sprintf("a missing %s.", ref.kind)
	case ref.scoped:
		entity = fmt.Sprintf("the missing %s group “%s”.", ref.kind, ref.name)
	default:
		entity = fmt.Sprintf("the missing %s “%s”.", ref.kind, ref.name)
	}
	if ref.canMatchAll() {
		entity += " This condition can match every transaction."
	}
	return entity
}

// references lists the page scope (widget -1), then each widget's binding and configuration in validation order.
func (p decodedPage) references() []reference {
	var result []reference
	if ref := scopeReference(p.Scope, "scope"); ref != nil {
		ref.widget = -1
		result = append(result, *ref)
	}
	for index, config := range p.configs {
		if ref := scopeReference(p.Widgets[index].Scope, "scope"); ref != nil {
			ref.widget = index
			result = append(result, *ref)
		}
		for _, ref := range config.references() {
			ref.widget = index
			ref.field = "config." + ref.field
			result = append(result, ref)
		}
	}
	return result
}

func ledgerIDs(named []reference) LedgerIDs {
	var ids LedgerIDs
	for _, ref := range named {
		switch ref.kind {
		case referenceTransaction:
			ids.Transactions = append(ids.Transactions, ref.id)
		case referenceRecord:
			ids.Records = append(ids.Records, ref.id)
		}
	}
	return ids
}

func (r References) problems(named []reference) []problem {
	var result []problem
	seen := make(map[problem]bool)
	for _, ref := range named {
		message, ok := r.check(ref)
		if ok {
			continue
		}
		issue := problem{widget: ref.widget, field: ref.field, message: message, reference: ref.describe()}
		if !seen[issue] {
			seen[issue] = true
			result = append(result, issue)
		}
	}
	return result
}

// notices reports each problem on the widgets it stops: a widget's own problem on that widget, and a page scope
// problem on every widget that inherits the shell. Configuration fields drop their config prefix.
func (p decodedPage) notices(problems []problem) []Notice {
	notices := []Notice{}
	for _, issue := range problems {
		if issue.widget >= 0 {
			field := strings.TrimPrefix(issue.field, "config.")
			notices = append(notices, Notice{WidgetID: p.Widgets[issue.widget].ID, Field: field, Message: issue.message, Reference: issue.reference})
			continue
		}
		for _, widget := range p.Widgets {
			if widget.Scope != nil && widget.Scope.Source == scopeSourceShell {
				notices = append(notices, Notice{WidgetID: widget.ID, Field: "scope", Message: issue.message, Reference: issue.reference})
			}
		}
	}
	return notices
}

// findingField names a problem's field for full validation, by widget ID when it lies in a widget.
func (p decodedPage) findingField(issue problem) string {
	if issue.widget < 0 {
		return issue.field
	}
	return fmt.Sprintf("widget %q %s", p.Widgets[issue.widget].ID, issue.field)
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
	stored := map[referenceKind][]int64{
		referenceRecurring: r.RecurringDefinitionIDs, referenceTransaction: r.Transactions, referenceRecord: r.Records,
	}
	var message string
	switch ids, byID := stored[ref.kind]; {
	case ref.id > 0 && byID:
		if slices.Contains(ids, ref.id) {
			return "", true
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
	if ref.canMatchAll() {
		message += "; under not, the filter can match every row"
	}
	return message, false
}

// WithScopeCheck supplies one snapshot for checking fixed scopes and holds the shared reference lease through use.
// The check returns an empty message for a live leaf or path.
func (s *Service) WithScopeCheck(ctx context.Context, use func(context.Context, func(Scope) string) error) error {
	read := func(ctx context.Context) error {
		refs, err := s.repo.References(ctx, LedgerIDs{})
		if err != nil {
			return err
		}
		return use(ctx, func(scope Scope) string {
			message, _ := refs.check(*scopeReference(&scope, ""))
			return message
		})
	}
	if s.refs == nil {
		return read(ctx)
	}
	return s.refs.WithSharedLease(ctx, read)
}
