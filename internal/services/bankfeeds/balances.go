package bankfeeds

import (
	"context"

	"github.com/mishamsk/mina/internal/services/accounts"
	"github.com/mishamsk/mina/internal/services/values"
)

// compareBalances sets the bank's balance of every mapped bank account beside the Mina account's. A connection that its last load
// skipped is not compared, because a balance can be read although the lines behind it were not.
func (s *Service) compareBalances(ctx context.Context, connections []Connection) error {
	compared := map[int64]*BankAccount{}
	opts := accounts.BalanceListOptions{IncludeHidden: true}
	for _, connection := range connections {
		skipped := connection.LastLoad != nil && connection.LastLoad.Skipped != ""
		for index := range connection.BankAccounts {
			listed := &connection.BankAccounts[index]
			mapped := listed.Mapping.Account
			if mapped == nil {
				continue
			}
			listed.Comparison = &BalanceComparison{State: ComparisonNotCompared}
			if mapped.Waiting == "" && listed.Balance != nil && !skipped {
				compared[mapped.ID] = listed
				opts.AccountIDs = append(opts.AccountIDs, mapped.ID)
			}
		}
	}
	if len(compared) == 0 {
		return nil
	}
	balances, err := s.accounts.ListBalances(ctx, opts)
	if err != nil {
		return err
	}
	for _, mina := range balances {
		listed := compared[mina.AccountID]
		if mina.Currency != listed.Balance.Currency {
			continue
		}
		if listed.Comparison, err = compare(listed.Balance.Amount, mina); err != nil {
			return err
		}
	}

	return nil
}

func compare(bank values.Decimal, mina accounts.AccountBalance) (*BalanceComparison, error) {
	comparison := &BalanceComparison{State: ComparisonMatches, Mina: &MinaBalances{Posted: mina.PostedBalance, WithPending: mina.CurrentBalance}}
	if bank.Cmp(mina.PostedBalance) == 0 || bank.Cmp(mina.CurrentBalance) == 0 {
		return comparison, nil
	}
	difference, err := bank.Add(mina.PostedBalance.Neg())
	if err != nil {
		return nil, err
	}
	comparison.State, comparison.Mina.Difference = ComparisonDiffers, difference

	return comparison, nil
}
