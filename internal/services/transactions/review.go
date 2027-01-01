package transactions

import (
	"context"
	"maps"
	"slices"

	"github.com/mishamsk/mina/internal/services/accounts"
	"github.com/mishamsk/mina/internal/services/values"
)

// CategorySuggestion is where the latest reconciled bank line of the same merchant went. It is computed on read and stored nowhere.
type CategorySuggestion struct {
	AccountID  int64
	CategoryID int64
	// TransactionID is the transaction that the suggestion is based on, and InitiatedDate its day.
	TransactionID int64
	InitiatedDate values.CivilDate
}

// plainImport returns the bank record and the system:suspense record of an active transaction that holds nothing else.
func plainImport(transaction Transaction) (bank *JournalRecord, suspense *JournalRecord, isPlain bool) {
	if transaction.LifecycleStatus != LifecycleStatusActive || len(transaction.Records) != 2 {
		return nil, nil, false
	}
	for index := range transaction.Records {
		switch record := &transaction.Records[index]; {
		case record.Import != nil:
			bank = record
		case record.AccountFQN == SuspenseFQN:
			suspense = record
		}
	}

	return bank, suspense, bank != nil && suspense != nil
}

// onlyBankLine returns the one bank record of a transaction, or nil when it holds none or several.
func onlyBankLine(transaction Transaction) *JournalRecord {
	var bank *JournalRecord
	for index := range transaction.Records {
		if transaction.Records[index].Import == nil {
			continue
		}
		if bank != nil {
			return nil
		}
		bank = &transaction.Records[index]
	}

	return bank
}

// suggestCategories sets the suggestion of each plain import that has one.
func (s *Service) suggestCategories(ctx context.Context, listed []Transaction) error {
	var imports []int64
	for _, transaction := range listed {
		if _, _, isPlain := plainImport(transaction); isPlain {
			imports = append(imports, transaction.ID)
		}
	}
	if len(imports) == 0 {
		return nil
	}
	latest, err := s.repo.LatestReconciledAlike(ctx, imports)
	if err != nil || len(latest) == 0 {
		return err
	}
	earlier, err := s.repo.TransactionsByIDs(ctx, slices.Compact(slices.Sorted(maps.Values(latest))))
	if err != nil {
		return err
	}
	suggestions := make(map[int64]*CategorySuggestion, len(earlier))
	for _, transaction := range earlier {
		suggestions[transaction.ID] = suggestionFrom(transaction)
	}
	for index := range listed {
		if basis, ok := latest[listed[index].ID]; ok {
			listed[index].CategorySuggestion = suggestions[basis]
		}
	}

	return nil
}

// suggestionFrom is nil unless one flow record is all that the transaction holds beside its bank line, because a split has no one answer.
func suggestionFrom(transaction Transaction) *CategorySuggestion {
	if len(transaction.Records) != 2 {
		return nil
	}
	for _, record := range transaction.Records {
		if record.AccountType == accounts.AccountTypeFlow {
			return &CategorySuggestion{
				AccountID: record.AccountID, CategoryID: *record.CategoryID, TransactionID: transaction.ID, InitiatedDate: transaction.InitiatedDate,
			}
		}
	}

	return nil
}
