package bankfeeds

import (
	"context"
	"errors"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/accounts"
	"github.com/mishamsk/mina/internal/services/values"
)

// historyYears is how far back the first day of an account without records is suggested.
const historyYears = 2

// MappingInput is a person's choice for one bank account. AccountID and FirstDay count only with the mapped state, which needs the
// account and takes the suggested first day when it is given none.
type MappingInput struct {
	ConnectionHandle  string
	BankAccountHandle string
	State             MappingState
	AccountID         *int64
	FirstDay          *values.CivilDate
}

// MappingResult is the bank account as it is mapped now, and the one that lost its Mina account to it.
type MappingResult struct {
	BankAccount BankAccount
	Unlinked    *UnlinkedAccount
}

// PostedDays are the newest posted days on an account; a nil day means that there is no such record.
type PostedDays struct {
	BankLine *values.CivilDate
	Record   *values.CivilDate
}

// FirstDayBasis says what a suggested first day rests on.
type FirstDayBasis string

const (
	// BasisBankLine is the day after the account's newest posted bank line.
	BasisBankLine FirstDayBasis = "newest_bank_line"
	// BasisRecord is the day after the account's newest posted record.
	BasisRecord FirstDayBasis = "newest_posted_record"
	// BasisNoRecords is two years before today.
	BasisNoRecords FirstDayBasis = "no_posted_records"
)

// SuggestedFirstDay is the first day of a mapping that names none.
type SuggestedFirstDay struct {
	FirstDay values.CivilDate
	Basis    FirstDayBasis
}

// SetMapping stores a person's choice for a bank account. Setting the same mapping again confirms one that waits.
func (s *Service) SetMapping(ctx context.Context, input MappingInput) (MappingResult, error) {
	if err := s.requireConfiguration("mapping"); err != nil {
		return MappingResult{}, err
	}
	mapping := Mapping{State: input.State}
	if input.State == MappingMapped {
		if input.AccountID == nil {
			return MappingResult{}, services.InvalidRequest("a mapped bank account needs account_id")
		}
		account, err := s.mappableAccount(ctx, *input.AccountID)
		if err != nil {
			return MappingResult{}, err
		}
		mapping.Account = &MappedAccount{MinaAccount: MinaAccount{ID: account.ID, CreatedAt: account.CreatedAt, Name: account.FQN}}
		if input.FirstDay != nil {
			mapping.Account.FirstDay = *input.FirstDay
		} else if suggested, err := s.SuggestFirstDay(ctx, account.ID); err != nil {
			return MappingResult{}, err
		} else {
			mapping.Account.FirstDay = suggested.FirstDay
		}
	}
	unlinked, err := s.provider.SetMapping(input.ConnectionHandle, input.BankAccountHandle, mapping)
	if err != nil {
		return MappingResult{}, err
	}
	view, err := s.Get(ctx)
	if err != nil {
		return MappingResult{}, err
	}
	result := MappingResult{Unlinked: unlinked}
	for _, connection := range view.Connections {
		for _, account := range connection.BankAccounts {
			if connection.Handle == input.ConnectionHandle && account.Handle == input.BankAccountHandle {
				result.BankAccount = account
			}
		}
	}

	return result, nil
}

// SuggestFirstDay proposes the first bank day to import for a Mina account, so that lines already in the books do not come twice.
func (s *Service) SuggestFirstDay(ctx context.Context, accountID int64) (SuggestedFirstDay, error) {
	if _, err := s.mappableAccount(ctx, accountID); err != nil {
		return SuggestedFirstDay{}, err
	}
	newest, err := s.repo.NewestPostedDays(ctx, accountID)
	if err != nil {
		return SuggestedFirstDay{}, err
	}
	switch {
	case newest.BankLine != nil:
		return SuggestedFirstDay{FirstDay: dayAfter(*newest.BankLine), Basis: BasisBankLine}, nil
	case newest.Record != nil:
		return SuggestedFirstDay{FirstDay: dayAfter(*newest.Record), Basis: BasisRecord}, nil
	default:
		today := values.LocalCivilDateFromTime(s.clock.Now())
		return SuggestedFirstDay{FirstDay: values.CivilDateFromTime(today.Time().AddDate(-historyYears, 0, 0)), Basis: BasisNoRecords}, nil
	}
}

func dayAfter(day values.CivilDate) values.CivilDate {
	return values.CivilDateFromTime(day.Time().AddDate(0, 0, 1))
}

func (s *Service) mappableAccount(ctx context.Context, accountID int64) (accounts.Account, error) {
	account, err := s.accounts.Get(ctx, accountID, false)
	if err != nil {
		return accounts.Account{}, err
	}
	if account.AccountType != accounts.AccountTypeOwned && account.AccountType != accounts.AccountTypeParty {
		return accounts.Account{}, services.InvalidRequest("a bank account maps to an owned or party account only")
	}

	return account, nil
}

// resolveAccounts says whether a mapping waits, shows the account's current name, and drops a suggestion that no longer holds.
func resolveAccounts(ctx context.Context, books Accounts, listed *BankAccount) error {
	if mapped := listed.Mapping.Account; mapped != nil {
		waiting, _, err := resolveAccount(ctx, books, &mapped.MinaAccount)
		if err != nil {
			return err
		}
		mapped.Waiting = waiting
	}
	if listed.Suggested != nil {
		waiting, _, err := resolveAccount(ctx, books, listed.Suggested)
		if err != nil {
			return err
		}
		if waiting != "" {
			listed.Suggested = nil
		}
	}

	return nil
}

// resolveAccount returns the account that provider configuration remembers, or why it is not there.
func resolveAccount(ctx context.Context, books Accounts, remembered *MinaAccount) (WaitingReason, accounts.Account, error) {
	account, err := books.Get(ctx, remembered.ID, false)
	var failure *services.Error
	switch {
	case errors.As(err, &failure) && failure.Code == services.ErrorCodeNotFound:
		return WaitingAccountGone, accounts.Account{}, nil
	case err != nil:
		return "", accounts.Account{}, err
	case !account.CreatedAt.Equal(remembered.CreatedAt):
		return WaitingOtherAccount, accounts.Account{}, nil
	}
	remembered.Name = account.FQN

	return "", account, nil
}
