package plaid

import (
	"context"
	"errors"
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

// Refresh asks Plaid about each connection in turn. A failure stays with its connection and does not stop the others.
// Once ctx is done it stops, and the connections it has no answer for keep what they had.
func (p *Provider) Refresh(ctx context.Context) {
	for _, stored := range p.connections {
		p.mu.Lock()
		seen := p.observed[stored.Handle]
		p.mu.Unlock()

		p.observe(ctx, stored.AccessToken, &seen)
		if ctx.Err() != nil {
			return
		}

		p.mu.Lock()
		p.observed[stored.Handle] = seen
		p.mu.Unlock()
	}
}

func (p *Provider) observe(ctx context.Context, accessToken string, seen *observation) {
	item, err := p.readItem(ctx, accessToken)
	if err != nil {
		seen.fail(plaidAnswer(err), p.clock.Now())
		return
	}
	seen.consentExpiresAt = item.GetConsentExpirationTime()
	if item.GetError() != nil {
		seen.fail(item.GetError(), p.clock.Now())
		return
	}
	seen.health, seen.repairReason = bankfeeds.HealthHealthy, ""

	accounts, err := p.readAccounts(ctx, accessToken)
	if err != nil {
		seen.fail(plaidAnswer(err), p.clock.Now())
		return
	}
	seen.balances = balances(accounts, p.clock.Now())
	seen.lastError = nil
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

// plaidAnswer returns the error body Plaid answered with, or nil when no such answer came.
func plaidAnswer(err error) *sdk.PlaidError {
	var answered interface{ GetBody() *sdk.PlaidError }
	if errors.As(err, &answered) {
		return answered.GetBody()
	}
	return nil
}

// fail keeps only the meaning of Plaid's error; answer is nil when Plaid gave none.
func (o *observation) fail(answer *sdk.PlaidError, now time.Time) {
	switch answer.GetErrorCode() {
	case "ITEM_LOGIN_REQUIRED", "ITEM_LOCKED", "PASSWORD_RESET_REQUIRED", "USER_SETUP_REQUIRED", "ACCESS_NOT_GRANTED", "USER_PERMISSION_REVOKED":
		o.needsRepair(bankfeeds.RepairSignInRequired)
	case "ITEM_NOT_FOUND", "ITEM_CONCURRENTLY_DELETED", "INVALID_ACCESS_TOKEN":
		o.needsRepair(bankfeeds.RepairConnectionGone)
	case "INVALID_API_KEYS", "UNAUTHORIZED_ENVIRONMENT":
		o.lastError = &bankfeeds.ConnectionError{Kind: bankfeeds.ErrorNotConfigured, OccurredAt: now}
	default:
		kind := bankfeeds.ErrorTryLater
		if answer.GetErrorType() == sdk.PlaidErrorTypeInstitutionError {
			kind = bankfeeds.ErrorBankUnavailable
		}
		o.lastError = &bankfeeds.ConnectionError{Kind: kind, OccurredAt: now}
	}
}

func (o *observation) needsRepair(reason bankfeeds.RepairReason) {
	o.health, o.repairReason, o.lastError = bankfeeds.HealthNeedsRepair, reason, nil
}

// balances turns Plaid's figures into Mina's sign convention. An account without a usable figure is left out.
func balances(accounts []*sdk.AccountBase, now time.Time) map[string]bankfeeds.Balance {
	read := make(map[string]bankfeeds.Balance, len(accounts))
	for _, account := range accounts {
		current, currency := account.GetBalances().GetCurrent(), account.GetBalances().GetIsoCurrencyCode()
		if current == nil || currency == nil {
			continue
		}
		amount, err := values.ParseDecimal(strconv.FormatFloat(*current, 'f', 8, 64))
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
