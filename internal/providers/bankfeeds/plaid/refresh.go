package plaid

import (
	"context"
	"strconv"
	"time"

	sdk "github.com/plaid/plaid-go/v52"
	"github.com/plaid/plaid-go/v52/client"
	"github.com/plaid/plaid-go/v52/option"

	"github.com/mishamsk/mina/internal/services/bankfeeds"
	"github.com/mishamsk/mina/internal/services/values"
)

const (
	apiVersion = "2020-09-14"
	// callTimeout is short so that a call without an answer leaves time in the request for the connections after it.
	callTimeout       = 5 * time.Second
	consentNoticeDays = 30
)

// observation is what this process last learned about one connection. It is never stored.
type observation struct {
	health           bankfeeds.Health
	repairReason     bankfeeds.RepairReason
	consentExpiresAt *time.Time
	lastError        *bankfeeds.ConnectionError
	// balances is keyed by Plaid's account id.
	balances map[string]bankfeeds.Balance
}

// newClient passes everything the SDK would otherwise read from the process environment or default to Production.
func newClient(opts Options) *client.Client {
	version := apiVersion
	baseURL := sdk.Environments.Sandbox
	if opts.Environment == "production" {
		baseURL = sdk.Environments.Production
	}
	options := []option.RequestOption{
		option.WithBaseURL(baseURL),
		option.WithClientID(&opts.ClientID.Value),
		option.WithSecret(opts.Secret.Value),
		option.WithVersion(&version),
	}
	if opts.HTTPClient != nil {
		options = append(options, option.WithHTTPClient(opts.HTTPClient))
	}
	return client.NewClient(options...)
}

// Refresh asks Plaid about one connection.
func (p *Provider) Refresh(ctx context.Context, connectionHandle string) error {
	stored, err := p.connection(connectionHandle)
	if err != nil {
		return err
	}
	return p.refresh(ctx, stored)
}

func (p *Provider) refresh(ctx context.Context, stored connection) error {
	return p.observe(ctx, stored.Handle, func(seen *observation) error {
		item, err := p.readItem(ctx, stored.AccessToken)
		if err != nil {
			return seen.fail(plaidAnswer(err), p.clock.Now())
		}
		seen.consentExpiresAt = item.GetConsentExpirationTime()
		if item.GetError() != nil {
			return seen.fail(item.GetError(), p.clock.Now())
		}
		seen.health, seen.repairReason = bankfeeds.HealthHealthy, ""

		accounts, err := p.readAccounts(ctx, stored.AccessToken)
		if err != nil {
			return seen.fail(plaidAnswer(err), p.clock.Now())
		}
		seen.balances = balances(accounts, p.clock.Now())
		seen.lastError = nil

		return nil
	})
}

// observe lets read change what is known about a connection, without holding the lock while it asks Plaid. Once ctx is done it
// keeps what was known, because a read that its caller cut short says nothing about the connection.
func (p *Provider) observe(ctx context.Context, connectionHandle string, read func(seen *observation) error) error {
	p.mu.Lock()
	seen := p.observed[connectionHandle]
	p.mu.Unlock()

	err := read(&seen)
	if ctx.Err() != nil {
		return ctx.Err()
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	p.observed[connectionHandle] = seen

	return err
}

func (p *Provider) readItem(ctx context.Context, accessToken string) (*sdk.ItemWithConsentFields, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	response, err := p.client.Item.Get(ctx, &sdk.ItemGetRequest{AccessToken: accessToken})
	return response.GetItem(), err
}

func (p *Provider) readAccounts(ctx context.Context, accessToken string) ([]*sdk.AccountBase, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	response, err := p.client.Accounts.Get(ctx, &sdk.AccountsGetRequest{AccessToken: accessToken})
	return response.GetAccounts(), err
}

// fail keeps only the meaning of Plaid's error and returns it; answer is nil when Plaid gave none.
func (o *observation) fail(answer *sdk.PlaidError, now time.Time) error {
	switch {
	case itemGone(answer):
		return o.needsRepair(bankfeeds.RepairConnectionGone)
	case signInRequired(answer):
		return o.needsRepair(bankfeeds.RepairSignInRequired)
	default:
		o.lastError = &bankfeeds.ConnectionError{Kind: errorKind(answer), OccurredAt: now}
		return bankfeeds.SourceError{Kind: o.lastError.Kind}
	}
}

func (o *observation) needsRepair(reason bankfeeds.RepairReason) error {
	o.health, o.repairReason, o.lastError = bankfeeds.HealthNeedsRepair, reason, nil
	return bankfeeds.SourceError{Kind: bankfeeds.ErrorNeedsRepair}
}

// decimal reads a figure that Plaid sends as a JSON number.
func decimal(figure float64) (values.Decimal, error) {
	return values.ParseDecimal(strconv.FormatFloat(figure, 'f', 8, 64))
}

// balances turns Plaid's figures into Mina's sign convention. An account without a usable figure is left out.
func balances(accounts []*sdk.AccountBase, now time.Time) map[string]bankfeeds.Balance {
	read := make(map[string]bankfeeds.Balance, len(accounts))
	for _, account := range accounts {
		current, currency := account.GetBalances().GetCurrent(), account.GetBalances().GetIsoCurrencyCode()
		if current == nil || currency == nil {
			continue
		}
		amount, err := decimal(*current)
		if err != nil {
			continue
		}
		if account.GetType() == sdk.AccountTypeCredit || account.GetType() == sdk.AccountTypeLoan {
			amount = amount.Neg()
		}
		read[account.GetAccountID()] = bankfeeds.Balance{Amount: amount, Currency: *currency, ReadAt: now}
	}
	return read
}
