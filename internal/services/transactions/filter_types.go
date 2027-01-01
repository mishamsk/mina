package transactions

import (
	"iter"
	"slices"
	"time"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/values"
)

// FilterField names one filterable transaction dimension.
type FilterField string

const (
	FilterFieldRecurringDefinition FilterField = "recurring_definition"
	FilterFieldAccount             FilterField = "account"
	FilterFieldCategory            FilterField = "category"
	FilterFieldTag                 FilterField = "tag"
	FilterFieldMember              FilterField = "member"
	FilterFieldCurrency            FilterField = "currency"
	FilterFieldRole                FilterField = "role"
	FilterFieldClass               FilterField = "class"
	FilterFieldLifecycle           FilterField = "lifecycle"
	FilterFieldSettlement          FilterField = "settlement"
	FilterFieldShape               FilterField = "shape"
	FilterFieldBankLine            FilterField = "bank_line"
	FilterFieldAmount              FilterField = "amount"
	FilterFieldAmountUSD           FilterField = "amount_usd"
	FilterFieldInitiated           FilterField = "initiated"
	FilterFieldPending             FilterField = "pending"
	FilterFieldPosted              FilterField = "posted"
	FilterFieldMemo                FilterField = "memo"
	FilterFieldTransaction         FilterField = "transaction"
	FilterFieldRecord              FilterField = "record"
)

// FilterCompareOp is a comparison-term operator.
type FilterCompareOp string

const (
	// FilterCompareEqual matches values exactly.
	FilterCompareEqual FilterCompareOp = "="
	// FilterCompareGreater matches values above the term value.
	FilterCompareGreater FilterCompareOp = ">"
	// FilterCompareAtLeast matches values at or above the term value.
	FilterCompareAtLeast FilterCompareOp = ">="
	// FilterCompareLess matches values below the term value.
	FilterCompareLess FilterCompareOp = "<"
	// FilterCompareAtMost matches values at or below the term value.
	FilterCompareAtMost FilterCompareOp = "<="
)

// FilterValueType is the declared type of a value a filter reads by name.
type FilterValueType string

// The types a named value may have.
const (
	FilterValueDate    FilterValueType = "date"
	FilterValueInteger FilterValueType = "integer"
	FilterValueDecimal FilterValueType = "decimal"
	FilterValueText    FilterValueType = "text"
)

// FilterParameter is the name a term reads its value from, written $(name) in place of a literal, and what that name
// holds: one value, or a list any element of which may match. Value is a values.CivilDate, int64, values.Decimal or
// string by Type, an []int64 or []string for a list, and nil while it is missing.
type FilterParameter struct {
	Name  string
	List  bool
	Type  FilterValueType
	Value any
}

// Missing reports a term that reads a name without a value. Such a term matches nothing.
func (p *FilterParameter) Missing() bool { return p != nil && p.Value == nil }

// IDs lists the integers a name holds: a list's own, one alone, or none when it is missing.
func (p *FilterParameter) IDs() []int64 { return parameterElements[int64](p.Value) }

// Texts lists the texts a name holds: a list's own, one alone, or none when it is missing.
func (p *FilterParameter) Texts() []string { return parameterElements[string](p.Value) }

func parameterElements[T any](value any) []T {
	switch value := value.(type) {
	case []T:
		return value
	case T:
		return []T{value}
	default:
		return []T{}
	}
}

// FilterParameterResolver says what a name holds. Its error completes a sentence that starts with "filter".
type FilterParameterResolver func(name string) (FilterParameter, error)

// ResolvedFilter carries a validated filter expression.
type ResolvedFilter struct {
	Expression FilterExpression
}

// FilterExpression is one resolved node of a transaction filter tree.
type FilterExpression interface {
	filterExpression()
}

// FilterAnd conjoins its child expressions.
type FilterAnd struct {
	Terms []FilterExpression
}

// FilterOr disjoins its child expressions.
type FilterOr struct {
	Terms []FilterExpression
}

// FilterNot negates its child expression.
type FilterNot struct {
	Term FilterExpression
}

// FilterEntityTerm matches journal-record entities, direct recurring-definition
// provenance, or a transaction or journal record itself. Transactions and records
// match by ID only, other kinds by ID or FQN scope. An empty FQN with Scoped true
// matches any active entity of the kind. A Parameter holds IDs for transactions and
// records, and for other kinds paths that each match as a scope.
type FilterEntityTerm struct {
	Field     FilterField
	FQN       string
	EntityID  int64
	Scoped    bool
	Parameter *FilterParameter
}

// ids lists the entities a term names by ID.
func (t *FilterEntityTerm) ids() []int64 {
	if t.Parameter != nil {
		return t.Parameter.IDs()
	}
	return []int64{t.EntityID}
}

// scoped reports a term that matches by path, at or under each path it names.
func (t *FilterEntityTerm) scoped() bool {
	return t.Scoped || t.Parameter != nil
}

// covers reports an FQN at or under a path a scoped term names.
func (t *FilterEntityTerm) covers(fqn string) bool {
	if t.Parameter == nil {
		return t.FQN == "" || services.FQNAtOrUnder(fqn, t.FQN)
	}
	return slices.ContainsFunc(t.Parameter.Texts(), func(path string) bool { return services.FQNAtOrUnder(fqn, path) })
}

// FilterMemberTerm matches active journal records attributed to any of its members.
// Names are exact, and resolving the filter gives MemberIDs one ID for each. Names
// is nil for an ID literal.
type FilterMemberTerm struct {
	Names     []string
	MemberIDs []int64
	Parameter *FilterParameter
}

// FilterCurrencyTerm matches active records in one currency code.
type FilterCurrencyTerm struct {
	Currency string
}

// FilterMemoTerm matches active records whose whole memo fits an ILIKE pattern.
type FilterMemoTerm struct {
	Pattern   string
	Parameter *FilterParameter
}

// FilterEnumTerm matches one server-derived categorical value.
type FilterEnumTerm struct {
	Field FilterField
	Value string
}

// FilterDecimalTerm tests the magnitude of one semantic shape/currency amount.
// Upper makes equality an inclusive atomic interval. An optional Currency limits
// native amount candidates to the currency explicitly supplied in the operand.
type FilterDecimalTerm struct {
	Field     FilterField
	Op        FilterCompareOp
	Value     values.Decimal
	Upper     *values.Decimal
	Currency  string
	Parameter *FilterParameter
}

// FilterDateTerm compares the transaction initiated civil date.
type FilterDateTerm struct {
	Op        FilterCompareOp
	Date      values.CivilDate
	Parameter *FilterParameter
}

// FilterTimestampTerm compares one journal-record settlement timestamp. A Parameter
// holds a date, compared as its UTC midnight.
type FilterTimestampTerm struct {
	Field     FilterField
	Op        FilterCompareOp
	Time      time.Time
	Parameter *FilterParameter
}

// FilterTerms yields each leaf term of an expression, nil for none, and whether nots negate it.
func FilterTerms(expression FilterExpression) iter.Seq2[FilterExpression, bool] {
	return func(yield func(FilterExpression, bool) bool) { yieldFilterTerms(expression, false, yield) }
}

func yieldFilterTerms(expression FilterExpression, negated bool, yield func(FilterExpression, bool) bool) bool {
	var terms []FilterExpression
	switch node := expression.(type) {
	case nil:
	case *FilterAnd:
		terms = node.Terms
	case *FilterOr:
		terms = node.Terms
	case *FilterNot:
		return yieldFilterTerms(node.Term, !negated, yield)
	default:
		return yield(expression, negated)
	}
	for _, term := range terms {
		if !yieldFilterTerms(term, negated, yield) {
			return false
		}
	}
	return true
}

// TermParameter is the name a leaf term reads its value from, nil for a literal.
func TermParameter(term FilterExpression) *FilterParameter {
	switch node := term.(type) {
	case *FilterEntityTerm:
		return node.Parameter
	case *FilterMemberTerm:
		return node.Parameter
	case *FilterMemoTerm:
		return node.Parameter
	case *FilterDecimalTerm:
		return node.Parameter
	case *FilterDateTerm:
		return node.Parameter
	case *FilterTimestampTerm:
		return node.Parameter
	default:
		return nil
	}
}

func (*FilterAnd) filterExpression()           {}
func (*FilterOr) filterExpression()            {}
func (*FilterNot) filterExpression()           {}
func (*FilterEntityTerm) filterExpression()    {}
func (*FilterMemberTerm) filterExpression()    {}
func (*FilterCurrencyTerm) filterExpression()  {}
func (*FilterMemoTerm) filterExpression()      {}
func (*FilterEnumTerm) filterExpression()      {}
func (*FilterDecimalTerm) filterExpression()   {}
func (*FilterDateTerm) filterExpression()      {}
func (*FilterTimestampTerm) filterExpression() {}

var membershipFilterFields = map[FilterField]bool{
	FilterFieldRecurringDefinition: true,
	FilterFieldAccount:             true,
	FilterFieldCategory:            true,
	FilterFieldTag:                 true,
	FilterFieldMember:              true,
	FilterFieldCurrency:            true,
	FilterFieldMemo:                true,
	FilterFieldRole:                true,
	FilterFieldClass:               true,
	FilterFieldLifecycle:           true,
	FilterFieldSettlement:          true,
	FilterFieldShape:               true,
	FilterFieldTransaction:         true,
	FilterFieldRecord:              true,
	FilterFieldBankLine:            true,
}

// namedFilterFields are the membership fields whose quoted values are entity names.
var namedFilterFields = map[FilterField]bool{
	FilterFieldRecurringDefinition: true,
	FilterFieldAccount:             true,
	FilterFieldCategory:            true,
	FilterFieldTag:                 true,
	FilterFieldMember:              true,
}

var comparisonFilterFields = map[FilterField]bool{
	FilterFieldAmount:    true,
	FilterFieldAmountUSD: true,
	FilterFieldInitiated: true,
	FilterFieldPending:   true,
	FilterFieldPosted:    true,
}

type filterParameterPosition struct {
	types []FilterValueType
	lists bool
	needs string
}

var (
	filterNamesPosition  = filterParameterPosition{[]FilterValueType{FilterValueText}, true, "a text or a text list"}
	filterIDsPosition    = filterParameterPosition{[]FilterValueType{FilterValueInteger}, true, "an integer or an integer list"}
	filterTextPosition   = filterParameterPosition{[]FilterValueType{FilterValueText}, false, "a text"}
	filterDatePosition   = filterParameterPosition{[]FilterValueType{FilterValueDate}, false, "a date"}
	filterAmountPosition = filterParameterPosition{[]FilterValueType{FilterValueDecimal, FilterValueInteger}, false, "a decimal or an integer"}
)

// filterParameterPositions lists the fields that take a named value and what it may hold.
var filterParameterPositions = map[FilterField]filterParameterPosition{
	FilterFieldAccount:             filterNamesPosition,
	FilterFieldCategory:            filterNamesPosition,
	FilterFieldTag:                 filterNamesPosition,
	FilterFieldRecurringDefinition: filterNamesPosition,
	FilterFieldMember:              filterNamesPosition,
	FilterFieldTransaction:         filterIDsPosition,
	FilterFieldRecord:              filterIDsPosition,
	FilterFieldMemo:                filterTextPosition,
	FilterFieldInitiated:           filterDatePosition,
	FilterFieldPending:             filterDatePosition,
	FilterFieldPosted:              filterDatePosition,
	FilterFieldAmount:              filterAmountPosition,
	FilterFieldAmountUSD:           filterAmountPosition,
}

// FilterReferenceFQN resolves the active FQN for a category or tag ID while
// matching a non-persisted transaction.
type FilterReferenceFQN func(FilterField, int64) string
