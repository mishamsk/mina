package plaid

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/plaid/plaid-go/v52/client"

	"github.com/mishamsk/mina/internal/services/bankfeeds"
	"github.com/mishamsk/mina/internal/services/providerconfig"
)

// Key is one Plaid key with the environment variable it comes from.
type Key struct {
	Variable string
	Value    string
}

// Clock supplies the time of reads and the day consent is measured against.
type Clock interface {
	Now() time.Time
}

// Options configures the provider outside demo.
type Options struct {
	ClientID Key
	Secret   Key
	// Environment is "sandbox" or "production".
	Environment string
	// Configuration holds the provider-configuration document. It is read once, and only with both keys present.
	Configuration providerconfig.Store
	Clock         Clock
	// HTTPClient, when set, carries every request to Plaid.
	HTTPClient *http.Client
}

// Provider is Plaid as a source of bank connections.
type Provider struct {
	state       bankfeeds.State
	reason      string
	keys        []bankfeeds.Key
	connections []connection
	client      *client.Client
	clock       Clock

	mu sync.Mutex
	// observed is keyed by the connection's handle.
	observed map[string]observation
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
	provider.client = newClient(opts)
	provider.clock = opts.Clock
	provider.observed = map[string]observation{}
	digest := clientIDDigest(opts.ClientID.Value)
	for _, candidate := range stored.Connections {
		if candidate.Environment == opts.Environment && candidate.ClientIDDigest == digest {
			provider.connections = append(provider.connections, candidate)
			provider.observed[candidate.Handle] = observation{health: bankfeeds.HealthNotChecked}
		}
	}

	return provider
}

// Status reports the provider and the connections made for the running environment and client id, as last refreshed.
func (p *Provider) Status() bankfeeds.Status {
	status := bankfeeds.Status{State: p.state, Reason: p.reason, Keys: p.keys}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, stored := range p.connections {
		seen := p.observed[stored.Handle]
		view := bankfeeds.Connection{
			Handle: stored.Handle, BankName: stored.InstitutionName, Health: seen.health, RepairReason: seen.repairReason,
			ConsentExpiresAt: seen.consentExpiresAt, LastError: seen.lastError,
		}
		if seen.consentExpiresAt != nil {
			view.ConsentExpiring = !seen.consentExpiresAt.After(p.clock.Now().AddDate(0, 0, consentNoticeDays))
		}
		for _, account := range stored.BankAccounts {
			listed := bankfeeds.BankAccount{
				Name: account.Name, LastDigits: account.LastDigits, Type: account.Type, Subtype: account.Subtype,
				Mapping: account.Mapping.view(),
			}
			if balance, read := seen.balances[account.AccountID]; read {
				listed.Balance = &balance
			}
			view.BankAccounts = append(view.BankAccounts, listed)
		}
		status.Connections = append(status.Connections, view)
	}

	return status
}
