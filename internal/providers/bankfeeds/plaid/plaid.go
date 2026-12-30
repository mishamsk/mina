package plaid

import (
	"strings"

	"github.com/mishamsk/mina/internal/services/bankfeeds"
	"github.com/mishamsk/mina/internal/services/providerconfig"
)

// Key is one Plaid key with the environment variable it comes from.
type Key struct {
	Variable string
	Value    string
}

// Options configures the provider outside demo.
type Options struct {
	ClientID Key
	Secret   Key
	// Environment is "sandbox" or "production".
	Environment string
	// Configuration holds the provider-configuration document. It is read once, and only with both keys present.
	Configuration providerconfig.Store
}

// Provider is Plaid as a source of bank connections.
type Provider struct {
	state       bankfeeds.State
	reason      string
	keys        []bankfeeds.Key
	connections []connection
}

var _ bankfeeds.Provider = (*Provider)(nil)

// NewDemo creates a provider that has neither keys nor provider configuration and never contacts Plaid.
func NewDemo() *Provider {
	return &Provider{state: bankfeeds.StateDemo, reason: "Plaid is not contacted in demo"}
}

// New creates the provider. Missing keys and unreadable provider configuration become its state, never a failure.
func New(opts Options) *Provider {
	provider := &Provider{}
	var missing []string
	for _, key := range []Key{opts.ClientID, opts.Secret} {
		provider.keys = append(provider.keys, bankfeeds.Key{Name: key.Variable, IsSet: key.Value != ""})
		if key.Value == "" {
			missing = append(missing, key.Variable)
		}
	}
	if len(missing) > 0 {
		provider.state = bankfeeds.StateNotConfigured
		provider.reason = "not set in the environment of the Mina process: " + strings.Join(missing, ", ")
		return provider
	}

	stored, _, err := providerconfig.Load[document](opts.Configuration, Configuration)
	if err == nil {
		err = stored.check()
	}
	if err != nil {
		provider.state = bankfeeds.StateConfigurationUnreadable
		provider.reason = err.Error()
		return provider
	}
	provider.state = bankfeeds.StateReady
	digest := clientIDDigest(opts.ClientID.Value)
	for _, candidate := range stored.Connections {
		if candidate.Environment == opts.Environment && candidate.ClientIDDigest == digest {
			provider.connections = append(provider.connections, candidate)
		}
	}

	return provider
}

// Status reports the provider and the connections made for the running environment and client id.
func (p *Provider) Status() bankfeeds.Status {
	status := bankfeeds.Status{State: p.state, Reason: p.reason, Keys: p.keys}
	for _, stored := range p.connections {
		view := bankfeeds.Connection{Handle: stored.Handle, BankName: stored.InstitutionName, Health: bankfeeds.HealthNotChecked}
		for _, account := range stored.BankAccounts {
			view.BankAccounts = append(view.BankAccounts, bankfeeds.BankAccount{
				Name: account.Name, LastDigits: account.LastDigits, Type: account.Type, Subtype: account.Subtype,
				Mapping: account.Mapping.view(),
			})
		}
		status.Connections = append(status.Connections, view)
	}

	return status
}
