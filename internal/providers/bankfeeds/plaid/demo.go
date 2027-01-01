package plaid

import (
	"context"

	"github.com/mishamsk/mina/internal/services/bankfeeds"
)

// Demo is a provider whose banks are made up. Everything it knows is in memory, and it never contacts Plaid.
type Demo struct {
	*Provider
	// answers is what a refresh of each connection finds, and reads what its coming reads of changes return, by the connection's handle.
	answers map[string]observation
	reads   map[string][]bankfeeds.Changes
}

var _ bankfeeds.Provider = (*Demo)(nil)

// NewDemo creates a provider that has neither keys nor provider configuration, and no connection until Open.
func NewDemo(clock Clock) *Demo {
	return &Demo{
		Provider: &Provider{
			state: bankfeeds.StateDemo, reason: "Plaid is not contacted in demo",
			configuration: unsaved{}, clock: clock, observed: map[string]observation{},
		},
		answers: map[string]observation{},
		reads:   map[string][]bankfeeds.Changes{},
	}
}

// Open adds a made-up connection with its mapping. Refresh then finds the health, consent, and balances it has here, and each read
// of changes takes the next one of reads. The source id of a demo bank account is its handle.
func (d *Demo) Open(opened bankfeeds.Connection, reads []bankfeeds.Changes) {
	stored := connection{Handle: opened.Handle, InstitutionID: opened.BankName, InstitutionName: opened.BankName}
	answer := observation{
		health: opened.Health, repairReason: opened.RepairReason, consentExpiresAt: opened.ConsentExpiresAt, balances: map[string]bankfeeds.Balance{},
	}
	for _, account := range opened.BankAccounts {
		stored.BankAccounts = append(stored.BankAccounts, bankAccount{
			Handle: account.Handle, AccountID: account.Handle, Name: account.Name, LastDigits: account.LastDigits,
			Type: account.Type, Subtype: account.Subtype, Mapping: mappingOf(account.Mapping),
		})
		if account.Balance != nil {
			answer.balances[account.Handle] = *account.Balance
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.document.Connections = append(d.document.Connections, stored)
	d.answers[opened.Handle], d.reads[opened.Handle] = answer, reads
}

// Refresh finds what Open gave the connection.
func (d *Demo) Refresh(_ context.Context, connectionHandle string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	answer := d.answers[connectionHandle]
	d.observed[connectionHandle] = answer
	if answer.health == bankfeeds.HealthNeedsRepair {
		return bankfeeds.SourceError{Kind: bankfeeds.ErrorNeedsRepair}
	}

	return nil
}

// ReadChanges returns the connection's next prepared read, whatever the position.
func (d *Demo) ReadChanges(_ context.Context, connectionHandle string, _ string) (bankfeeds.Changes, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	next := d.reads[connectionHandle][0]
	d.reads[connectionHandle] = d.reads[connectionHandle][1:]

	return next, nil
}

// unsaved is a provider-configuration store that keeps nothing, because the provider's memory is all that demo needs.
type unsaved struct{}

func (unsaved) Read() ([]byte, bool, error) { return nil, false, nil }

func (unsaved) Write([]byte) error { return nil }

func (unsaved) CheckWritable() error { return nil }
