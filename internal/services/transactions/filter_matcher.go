package transactions

import (
	"regexp"
	"slices"
	"strings"

	"github.com/mishamsk/mina/internal/services"
)

// FilterMatchesTransaction applies one resolved filter to an already
// classified non-persisted transaction.
func FilterMatchesTransaction(transaction Transaction, filter *ResolvedFilter, referenceFQN FilterReferenceFQN) bool {
	if filter == nil {
		return true
	}
	return filterExpressionMatchesTransaction(transaction, filter.Expression, referenceFQN)
}

func filterExpressionMatchesTransaction(transaction Transaction, expression FilterExpression, referenceFQN FilterReferenceFQN) bool {
	switch node := expression.(type) {
	case *FilterAnd:
		return !slices.ContainsFunc(node.Terms, func(term FilterExpression) bool {
			return !filterExpressionMatchesTransaction(transaction, term, referenceFQN)
		})
	case *FilterOr:
		return slices.ContainsFunc(node.Terms, func(term FilterExpression) bool {
			return filterExpressionMatchesTransaction(transaction, term, referenceFQN)
		})
	case *FilterNot:
		return !filterExpressionMatchesTransaction(transaction, node.Term, referenceFQN)
	case *FilterEntityTerm:
		switch node.Field {
		case FilterFieldTransaction:
			return transaction.ID == node.EntityID
		case FilterFieldRecurringDefinition:
			if !node.Scoped {
				return transaction.RecurringDefinitionID != nil && *transaction.RecurringDefinitionID == node.EntityID
			}
			return transaction.RecurringDefinitionActive != nil && *transaction.RecurringDefinitionActive && transaction.RecurringDefinitionFQN != nil && (node.FQN == "" || services.FQNAtOrUnder(*transaction.RecurringDefinitionFQN, node.FQN))
		}
		return slices.ContainsFunc(transaction.Records, func(record JournalRecord) bool {
			return filterEntityMatchesRecord(record, node, referenceFQN)
		})
	case *FilterMemoTerm:
		memo := ilike(node.Pattern)
		return slices.ContainsFunc(transaction.Records, func(record JournalRecord) bool {
			return record.Memo != nil && memo.MatchString(*record.Memo)
		})
	case *FilterMemberTerm:
		return slices.ContainsFunc(transaction.Records, func(record JournalRecord) bool {
			return record.MemberID != nil && slices.Contains(node.MemberIDs, *record.MemberID)
		})
	case *FilterCurrencyTerm:
		return slices.ContainsFunc(transaction.Records, func(record JournalRecord) bool {
			return record.Currency == node.Currency
		})
	case *FilterEnumTerm:
		return filterEnumMatchesTransaction(transaction, node)
	case *FilterDecimalTerm:
		for _, shape := range transaction.Shapes {
			for _, candidate := range shape.Amounts {
				if node.Currency != "" && candidate.Currency != node.Currency {
					continue
				}
				amount := candidate.Amount
				if node.Field == FilterFieldAmountUSD {
					if candidate.AmountUSD == nil {
						continue
					}
					amount = *candidate.AmountUSD
				}
				amount = amount.Abs()
				if node.Upper != nil {
					if amount.Cmp(node.Value) >= 0 && amount.Cmp(*node.Upper) <= 0 {
						return true
					}
				} else if filterComparisonMatches(amount.Cmp(node.Value), node.Op) {
					return true
				}
			}
		}
		return false
	case *FilterDateTerm:
		return filterComparisonMatches(transaction.InitiatedDate.Time().Compare(node.Date.Time()), node.Op)
	case *FilterTimestampTerm:
		return slices.ContainsFunc(transaction.Records, func(record JournalRecord) bool {
			value := record.PendingDate
			if node.Field == FilterFieldPosted {
				value = record.PostedDate
			}
			return value != nil && filterComparisonMatches(value.Compare(node.Time), node.Op)
		})
	default:
		return false
	}
}

func filterEntityMatchesRecord(record JournalRecord, term *FilterEntityTerm, referenceFQN FilterReferenceFQN) bool {
	if !term.Scoped {
		switch term.Field {
		case FilterFieldAccount:
			return record.AccountID == term.EntityID
		case FilterFieldCategory:
			return record.CategoryID != nil && *record.CategoryID == term.EntityID
		case FilterFieldTag:
			return slices.Contains(record.TagIDs, term.EntityID)
		case FilterFieldRecord:
			return record.ID == term.EntityID
		default:
			return false
		}
	}
	matches := func(fqn string) bool {
		if term.FQN == "" {
			return true
		}
		return services.FQNAtOrUnder(fqn, term.FQN)
	}
	switch term.Field {
	case FilterFieldAccount:
		return matches(record.AccountFQN)
	case FilterFieldCategory:
		return record.CategoryID != nil && matches(referenceFQN(term.Field, *record.CategoryID))
	case FilterFieldTag:
		return slices.ContainsFunc(record.TagIDs, func(id int64) bool {
			return matches(referenceFQN(term.Field, id))
		})
	default:
		return false
	}
}

func filterEnumMatchesTransaction(transaction Transaction, term *FilterEnumTerm) bool {
	switch term.Field {
	case FilterFieldLifecycle:
		return transaction.LifecycleStatus == LifecycleStatus(term.Value)
	case FilterFieldSettlement:
		return transaction.Settlement == SettlementSummary(term.Value)
	case FilterFieldClass:
		return transaction.Class == TransactionClass(term.Value)
	case FilterFieldShape:
		return slices.ContainsFunc(transaction.Shapes, func(shape TransactionShape) bool {
			return shape.Shape == TransactionShapeType(term.Value)
		})
	default:
		return slices.ContainsFunc(transaction.Records, func(record JournalRecord) bool {
			return record.Role == RecordRole(term.Value)
		})
	}
}

func filterComparisonMatches(comparison int, operator FilterCompareOp) bool {
	switch operator {
	case FilterCompareEqual:
		return comparison == 0
	case FilterCompareGreater:
		return comparison > 0
	case FilterCompareAtLeast:
		return comparison >= 0
	case FilterCompareLess:
		return comparison < 0
	case FilterCompareAtMost:
		return comparison <= 0
	default:
		return false
	}
}

// ilike is an ILIKE pattern as a regular expression: % is any text, _ any one character, and the whole value must match.
func ilike(pattern string) *regexp.Regexp {
	return regexp.MustCompile("(?is)^" + strings.NewReplacer("%", ".*", "_", ".").Replace(regexp.QuoteMeta(pattern)) + "$")
}
