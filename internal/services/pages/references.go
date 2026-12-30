package pages

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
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
	referenceAccount     referenceKind = "account"
	referenceCategory    referenceKind = "category"
	referenceTag         referenceKind = "tag"
	referenceMember      referenceKind = "member"
	referenceRecurring   referenceKind = "recurring definition"
	referenceTransaction referenceKind = "transaction"
	referenceRecord      referenceKind = "record"
)

// inLedger reports a kind whose rows have no name and are named by ID only.
func (k referenceKind) inLedger() bool { return k == referenceTransaction || k == referenceRecord }

// place is a field of the page itself, or of one item of its widgets or variables array, such as scope.path,
// config.filter or values[2].
type place struct {
	array string
	index int
	field string
}

const (
	inWidgets   = "widgets"
	inVariables = "variables"
)

// path is the place's indexed field in the page document.
func (p place) path() string {
	if p.array == "" {
		return p.field
	}
	return fmt.Sprintf("%s[%d].%s", p.array, p.index, p.field)
}

// reference is one entity a scope, a filter or widget configuration names: by ID, by exact name or FQN, or by an FQN
// path matched at or under. Negated references sit under the not of a filter that picks rows of one kind. A reference
// placed in the page's variables comes from the filter variable at index filter, wherever it is written.
type reference struct {
	place
	filter  int
	kind    referenceKind
	id      int64
	name    string
	scoped  bool
	negated bool
	picks   string
}

// problem is one reference that does not resolve, with every filter variable it comes from.
type problem struct {
	place
	message   string
	reference string
	filters   []int
}

var filterReferenceKinds = map[transactions.FilterField]referenceKind{
	transactions.FilterFieldAccount:             referenceAccount,
	transactions.FilterFieldCategory:            referenceCategory,
	transactions.FilterFieldTag:                 referenceTag,
	transactions.FilterFieldRecurringDefinition: referenceRecurring,
	transactions.FilterFieldTransaction:         referenceTransaction,
	transactions.FilterFieldRecord:              referenceRecord,
}

// filterReferences lists a parsed filter's entity terms under AND, OR and NOT, each placed where its entity is written:
// in the filter itself, at from, or in the page variable the term reads by name. Wildcards without a target name nothing.
func filterReferences(from place, expression transactions.FilterExpression, picks string, variables []variable) []reference {
	var result []reference
	for term, negated := range transactions.FilterTerms(expression) {
		ref := reference{place: from, filter: from.index, negated: negated, picks: picks}
		var parameter *transactions.FilterParameter
		switch node := term.(type) {
		case *transactions.FilterEntityTerm:
			if node.Scoped && node.FQN == "" {
				continue
			}
			parameter = node.Parameter
			ref.kind, ref.id, ref.name = filterReferenceKinds[node.Field], node.EntityID, node.FQN
			ref.scoped = node.Scoped || parameter != nil && !ref.kind.inLedger()
		case *transactions.FilterMemberTerm:
			parameter, ref.kind = node.Parameter, referenceMember
			switch {
			case parameter != nil:
			case node.Names != nil:
				ref.name = node.Names[0]
			default:
				ref.id = node.MemberIDs[0]
			}
		default:
			continue
		}
		if parameter != nil {
			result = append(result, variableReferences(ref, parameter.Name, variables)...)
		} else {
			result = append(result, ref)
		}
	}
	return result
}

// variableReferences lists what the page writes in the value or list variable a filter term reads as ref.
func variableReferences(ref reference, name string, variables []variable) []reference {
	index := slices.IndexFunc(variables, func(declared variable) bool { return declared.id == name })
	if index < 0 || variables[index].name.Value == nil {
		return nil // today, or what a query returns when it runs
	}
	written := func(field string, value any) reference {
		ref.place = place{array: inVariables, index: index, field: field}
		switch value := value.(type) {
		case int64:
			ref.id = value
		case string:
			ref.name = value
		}
		return ref
	}
	var result []reference
	switch value := variables[index].name.Value.(type) {
	case []int64:
		// One missing element makes a negated term match everything only when it is the whole list.
		ref.negated = ref.negated && len(value) == 1
		for element, id := range value {
			result = append(result, written(fmt.Sprintf("values[%d]", element), id))
		}
	case []string:
		ref.negated = ref.negated && len(value) == 1
		for element, name := range value {
			result = append(result, written(fmt.Sprintf("values[%d]", element), name))
		}
	default:
		result = append(result, written("value", value))
	}
	return result
}

// scopeReference is the entity a fixed scope names under field: a leaf by ID or a group path matched at or under.
func scopeReference(scope *Scope, field string) *reference {
	switch {
	case scope == nil || scope.Source != scopeSourceFixed:
		return nil
	case scope.ID != nil:
		return &reference{place: place{field: field + ".id"}, kind: referenceKind(scope.EntityKind), id: *scope.ID}
	default:
		return &reference{place: place{field: field + ".path"}, kind: referenceKind(scope.EntityKind), name: *scope.Path, scoped: true}
	}
}

func (ref reference) canMatchAll() bool {
	return ref.negated && (ref.scoped || ref.byID())
}

func (ref reference) byID() bool { return ref.id != 0 }

// describe is the reference as a person reads it, without its ID.
func (ref reference) describe() string {
	var entity string
	switch {
	case ref.byID():
		entity = fmt.Sprintf("a missing %s.", ref.kind)
	case ref.scoped:
		entity = fmt.Sprintf("the missing %s group “%s”.", ref.kind, ref.name)
	default:
		entity = fmt.Sprintf("the missing %s “%s”.", ref.kind, ref.name)
	}
	if ref.canMatchAll() {
		entity += " This condition can match every " + ref.picks + "."
	}
	return entity
}

// references lists the page scope, the filter variables, then each widget's binding and configuration.
func (p decodedPage) references() []reference {
	var result []reference
	if ref := scopeReference(p.Scope, "scope"); ref != nil {
		result = append(result, *ref)
	}
	for index, declared := range p.variables {
		if filter := declared.name.Filter; filter != nil {
			from := place{array: inVariables, index: index, field: "expression"}
			result = append(result, filterReferences(from, filter.Expression, filter.picks(), p.variables)...)
		}
	}
	for index, config := range p.configs {
		if ref := scopeReference(p.Widgets[index].Scope, "scope"); ref != nil {
			ref.array, ref.index = inWidgets, index
			result = append(result, *ref)
		}
		for _, ref := range config.references() {
			ref.place = place{array: inWidgets, index: index, field: "config." + ref.field}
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
	for _, ref := range named {
		message, ok := r.check(ref)
		if ok {
			continue
		}
		issue := problem{place: ref.place, message: message, reference: ref.describe(), filters: []int{ref.filter}}
		same := slices.IndexFunc(result, func(known problem) bool {
			return known.place == issue.place && known.message == issue.message && known.reference == issue.reference
		})
		if same >= 0 {
			result[same].filters = append(result[same].filters, ref.filter)
			continue
		}
		result = append(result, issue)
	}
	return result
}

// notices reports each problem on the widgets it affects: a widget's own problem on that widget, a page scope problem on
// every widget that inherits the shell, and a variable's problem on every widget that needs a filter it comes from, as
// needs lists by widget. Configuration fields drop their config prefix.
func (p decodedPage) notices(problems []problem, needs [][]int) []Notice {
	notices := []Notice{}
	for _, issue := range problems {
		for index, widget := range p.Widgets {
			field := issue.path()
			switch issue.array {
			case inWidgets:
				if index != issue.index {
					continue
				}
				field = strings.TrimPrefix(issue.field, "config.")
			case inVariables:
				if !slices.ContainsFunc(issue.filters, func(filter int) bool { return slices.Contains(needs[index], filter) }) {
					continue
				}
			default:
				if widget.Scope == nil || widget.Scope.Source != scopeSourceShell {
					continue
				}
				field = "scope"
			}
			notices = append(notices, Notice{WidgetID: widget.ID, Field: field, Message: issue.message, Reference: issue.reference})
		}
	}
	return notices
}

// findingField names a problem's field for full validation, by ID when it lies in a widget or a variable.
func (p decodedPage) findingField(issue problem) string {
	switch issue.array {
	case inWidgets:
		return fmt.Sprintf("widget %q %s", p.Widgets[issue.index].ID, issue.field)
	case inVariables:
		return fmt.Sprintf("variable %q %s", p.variables[issue.index].id, issue.field)
	default:
		return issue.field
	}
}

// widgetNeeds lists the variables each widget needs by index. A widget whose SQL the check now refuses needs none; it
// already fails.
func (s *Service) widgetNeeds(ctx context.Context, page decodedPage) ([][]int, error) {
	names := sqlNames(page.variables, values.LocalCivilDateFromTime(s.clock.Now()))
	needs := make([][]int, len(page.configs))
	for index, config := range page.configs {
		sql, ok := config.(SQLConfig)
		if !ok {
			continue
		}
		var err error
		needs[index], err = s.queryNeeds(ctx, "config.query", sql.Query, page.variables, names)
		if refused := (*services.Error)(nil); err != nil && !errors.As(err, &refused) {
			return nil, err
		}
	}
	return needs, nil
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
	switch ids, whole := stored[ref.kind]; {
	case whole && ref.byID():
		if slices.Contains(ids, ref.id) {
			return "", true
		}
		message = fmt.Sprintf("%s #%d does not exist", ref.kind, ref.id)
	case ref.byID():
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
