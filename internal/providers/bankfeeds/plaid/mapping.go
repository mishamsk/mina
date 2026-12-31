package plaid

import (
	"slices"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/bankfeeds"
)

// SetMapping saves the choice for one bank account. A Mina account is fed once, so whichever other bank account fed it is unlinked.
func (p *Provider) SetMapping(connectionHandle string, bankAccountHandle string, choice bankfeeds.Mapping) (*bankfeeds.UnlinkedAccount, error) {
	if !slices.ContainsFunc(p.connections(), func(stored connection) bool {
		return stored.Handle == connectionHandle && slices.ContainsFunc(stored.BankAccounts, func(account bankAccount) bool { return account.Handle == bankAccountHandle })
	}) {
		return nil, services.NotFound("bank account not found")
	}
	var unlinked *bankfeeds.UnlinkedAccount
	err := p.save(func(connections []connection) []connection {
		for index, stored := range connections {
			if stored.Environment != p.environment {
				continue
			}
			accounts := slices.Clone(stored.BankAccounts)
			for position, account := range accounts {
				switch {
				case stored.Handle == connectionHandle && account.Handle == bankAccountHandle:
					accounts[position].Mapping = mappingOf(choice)
				case choice.Account != nil && account.Mapping.Account != nil && account.Mapping.Account.ID == choice.Account.ID:
					accounts[position].Mapping = mapping{}
					unlinked = &bankfeeds.UnlinkedAccount{
						ConnectionHandle: stored.Handle, BankAccountHandle: account.Handle, BankName: stored.InstitutionName, Name: account.Name,
					}
				}
			}
			connections[index].BankAccounts = accounts
		}
		return connections
	})
	if err != nil {
		return nil, services.Conflict("the mapping is unchanged, because provider configuration cannot be written: " + err.Error())
	}

	return unlinked, nil
}

// Feeds returns every connection with its mapped bank accounts.
func (p *Provider) Feeds() []bankfeeds.Feed {
	var feeds []bankfeeds.Feed
	for _, stored := range p.connections() {
		feed := bankfeeds.Feed{ConnectionHandle: stored.Handle, BankName: stored.InstitutionName}
		for _, account := range stored.BankAccounts {
			if mapped := account.Mapping.view().Account; mapped != nil {
				feed.Accounts = append(feed.Accounts, bankfeeds.FeedAccount{SourceID: account.AccountID, Account: *mapped})
			}
		}
		feeds = append(feeds, feed)
	}
	return feeds
}

// suggestion returns the Mina account that another copy of the same bank account feeds. Plaid gives an account a new id when the
// bank is connected again, so the bank, the name, the type, and the last digits are what can tell.
func suggestion(connections []connection, institutionID string, undecided bankAccount) *bankfeeds.MinaAccount {
	for _, stored := range connections {
		if stored.InstitutionID != institutionID {
			continue
		}
		for _, account := range stored.BankAccounts {
			if account.Mapping.Account != nil && account.Name == undecided.Name && account.Type == undecided.Type && account.LastDigits == undecided.LastDigits {
				return &account.Mapping.view().Account.MinaAccount
			}
		}
	}
	return nil
}
