package plaid

import (
	"cmp"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/plaid/plaid-go/v52/client"

	"github.com/mishamsk/mina/internal/services"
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
	state         bankfeeds.State
	reason        string
	keys          []bankfeeds.Key
	environment   string
	configuration providerconfig.Store
	client        *client.Client
	// httpClient carries every request of client.
	httpClient *http.Client
	clock      Clock

	// completing is held while a sign-in is checked or decided, so that its public token is exchanged once.
	completing sync.Mutex

	// mu guards the fields below.
	mu sync.Mutex
	// document is everything the file holds, connections of the other environment included. Its connections are handed out
	// without a copy of their bank accounts, so a change replaces that list.
	document document
	signIns  []signIn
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
	provider.environment = opts.Environment
	provider.configuration = opts.Configuration
	provider.client = newClient(opts)
	provider.httpClient = cmp.Or(opts.HTTPClient, http.DefaultClient)
	provider.clock = opts.Clock
	provider.document = stored
	provider.observed = map[string]observation{}

	return provider
}

// ID returns Plaid's provider id.
func (p *Provider) ID() string {
	return Configuration.ProviderID
}

// Status reports the provider, its sign-ins in progress, and the running environment's connections as last refreshed.
func (p *Provider) Status() bankfeeds.Status {
	status := bankfeeds.Status{State: p.state, Reason: p.reason, Keys: p.keys}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, started := range p.signIns {
		if started.inProgress(p.clock.Now()) {
			status.SignIns = append(status.SignIns, started.view)
		}
	}
	running := p.running()
	for _, stored := range running {
		seen := p.observed[stored.Handle]
		view := bankfeeds.Connection{
			Handle: stored.Handle, BankName: stored.InstitutionName,
			Health: cmp.Or(seen.health, bankfeeds.HealthNotChecked), RepairReason: seen.repairReason,
			ConsentExpiresAt: seen.consentExpiresAt, LastError: seen.lastError,
		}
		if seen.consentExpiresAt != nil {
			view.ConsentExpiring = !seen.consentExpiresAt.After(p.clock.Now().AddDate(0, 0, consentNoticeDays))
		}
		for _, account := range stored.BankAccounts {
			listed := bankfeeds.BankAccount{
				Handle: account.Handle, Name: account.Name, LastDigits: account.LastDigits, Type: account.Type, Subtype: account.Subtype,
				Mapping: account.Mapping.view(),
			}
			if listed.Mapping.State == bankfeeds.MappingUndecided {
				listed.Suggested = suggestion(running, stored.InstitutionID, account)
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

// connections returns the connections made in the running environment.
func (p *Provider) connections() []connection {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.running()
}

// connection returns one of the running environment's connections.
func (p *Provider) connection(handle string) (connection, error) {
	for _, stored := range p.connections() {
		if stored.Handle == handle {
			return stored, nil
		}
	}
	return connection{}, services.NotFound("connection not found")
}

// running is connections for a caller that holds mu.
func (p *Provider) running() []connection {
	var running []connection
	for _, stored := range p.document.Connections {
		if stored.Environment == p.environment {
			running = append(running, stored)
		}
	}
	return running
}

// save writes what change makes of a copy of every stored connection. Memory follows only after the file.
func (p *Provider) save(change func(connections []connection) []connection) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	next := document{Connections: change(slices.Clone(p.document.Connections))}
	if err := providerconfig.Save(p.configuration, Configuration, next); err != nil {
		return err
	}
	p.document = next
	return nil
}
