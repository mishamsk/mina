package plaid

import (
	"context"
	"crypto/rand"
	"slices"
	"time"

	sdk "github.com/plaid/plaid-go/v52"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/bankfeeds"
)

const (
	// clientUserID is the same for every sign-in, because one set of keys serves one household.
	clientUserID = "mina-household"
	// historyDays is the most Plaid gives, and it is fixed once a connection exists.
	historyDays           = 730
	signInLifetimeSeconds = 30 * 60
)

// signIn is one sign-in of this process. It is never stored. One that names a connection before it is over repairs it.
type signIn struct {
	view      bankfeeds.SignIn
	linkToken string
	// finished tells that the person has completed the sign-in at Plaid.
	finished bool
	// result is what the person's sign-in carried, kept while it waits to be accepted or declined.
	result signInResult
	// failure ended the sign-in after Plaid may have made a connection. Every later check repeats it.
	failure error
}

// signInResult is a finished sign-in that is not exchanged yet.
type signInResult struct {
	publicToken     string
	institutionID   string
	institutionName string
	accounts        []bankAccount
}

// inProgress tells whether a person can still do something about the sign-in.
func (s signIn) inProgress(now time.Time) bool {
	switch s.view.State {
	case bankfeeds.SignInPending:
		return s.failure == nil && now.Before(s.view.ExpiresAt)
	case bankfeeds.SignInLooksLikeExisting:
		return s.failure == nil
	default:
		return false
	}
}

// StartSignIn asks Plaid for a hosted sign-in page. A Mina that could not keep the result refuses before that.
func (p *Provider) StartSignIn(ctx context.Context, connectionHandle string) (bankfeeds.StartedSignIn, error) {
	lifetime := sdk.HostedLinkURLLifetimeSeconds(signInLifetimeSeconds)
	request := &sdk.LinkTokenCreateRequest{
		ClientName: "Mina", Language: "en", CountryCodes: []sdk.CountryCode{sdk.CountryCodeUs},
		User:       &sdk.LinkTokenCreateRequestUser{ClientUserID: clientUserID},
		HostedLink: &sdk.LinkTokenCreateHostedLink{URLLifetimeSeconds: &lifetime},
	}
	if connectionHandle == "" {
		days := historyDays
		request.Products, request.Transactions = []sdk.Products{sdk.ProductsTransactions}, &sdk.LinkTokenTransactions{DaysRequested: &days}
	} else {
		repaired, err := p.connection(connectionHandle)
		if err != nil {
			return bankfeeds.StartedSignIn{}, err
		}
		chooseAccounts := true
		request.AccessToken, request.Update = &repaired.AccessToken, &sdk.LinkTokenCreateRequestUpdate{AccountSelectionEnabled: &chooseAccounts}
	}
	if err := p.requireWritable(); err != nil {
		return bankfeeds.StartedSignIn{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	response, err := p.client.Link.CreateToken(ctx, request)
	if err != nil {
		return bankfeeds.StartedSignIn{}, refused(plaidAnswer(err))
	}
	started := signIn{
		view: bankfeeds.SignIn{
			Handle: rand.Text(), State: bankfeeds.SignInPending, ExpiresAt: response.GetExpiration(), ConnectionHandle: connectionHandle,
		},
		linkToken: response.GetLinkToken(),
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.signIns = append(p.signIns, started)

	return bankfeeds.StartedSignIn{SignIn: started.view, Address: text(response.GetHostedLinkURL())}, nil
}

// CheckSignIn asks Plaid once about a pending sign-in, and makes or repairs the connection of a finished one.
func (p *Provider) CheckSignIn(ctx context.Context, handle string) (bankfeeds.SignIn, error) {
	p.completing.Lock()
	defer p.completing.Unlock()
	checked, err := p.signIn(handle)
	if err != nil || checked.view.State != bankfeeds.SignInPending {
		return checked.view, err
	}

	if !checked.finished {
		if err := p.readSignIn(ctx, &checked); err != nil {
			return bankfeeds.SignIn{}, err
		}
	}
	switch {
	case checked.view.State != bankfeeds.SignInPending:
		return p.keepSignIn(checked), nil
	case !checked.finished:
		return checked.view, nil
	case checked.view.ConnectionHandle != "":
		return p.repair(ctx, checked)
	}
	checked.view.Matches = p.existingMatches(checked.result)
	if len(checked.view.Matches) > 0 {
		checked.view.State = bankfeeds.SignInLooksLikeExisting
		return p.keepSignIn(checked), nil
	}

	return p.connect(ctx, checked)
}

// DecideSignIn answers for a sign-in that looks like an existing connection. Declining exchanges nothing.
func (p *Provider) DecideSignIn(ctx context.Context, handle string, accept bool) (bankfeeds.SignIn, error) {
	p.completing.Lock()
	defer p.completing.Unlock()
	decided, err := p.signIn(handle)
	if err != nil {
		return bankfeeds.SignIn{}, err
	}
	if decided.view.State != bankfeeds.SignInLooksLikeExisting {
		return bankfeeds.SignIn{}, services.Conflict("this sign-in does not wait to be accepted or declined")
	}
	if accept {
		return p.connect(ctx, decided)
	}
	decided.view.State, decided.view.Matches = bankfeeds.SignInDeclined, nil
	p.keepSignIn(decided)
	p.refreshBank(ctx, decided.result.institutionID)

	return decided.view, nil
}

// readSignIn asks Plaid once and leaves in read either that it is finished, or the state that ended it, or neither while it goes on.
func (p *Provider) readSignIn(ctx context.Context, read *signIn) error {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	response, err := p.client.Link.GetToken(ctx, &sdk.LinkTokenGetRequest{LinkToken: read.linkToken})
	if answer := plaidAnswer(err); answer.GetErrorCode() == "INVALID_LINK_TOKEN" {
		read.view.State = bankfeeds.SignInExpired
		return nil
	} else if err != nil {
		return refused(answer)
	}
	left := len(response.GetLinkSessions()) > 0
	for _, session := range response.GetLinkSessions() {
		added := session.GetResults().GetItemAddResults()
		if len(added) > 0 {
			read.result = resultOf(added[0])
		}
		// Plaid documents no result of a repair, only that every other end of a session carries an exit.
		if len(added) > 0 || read.view.ConnectionHandle != "" && session.GetFinishedAt() != nil && session.GetExit() == nil {
			read.finished = true
			return nil
		}
		left = left && session.GetFinishedAt() != nil
	}
	if !p.clock.Now().Before(read.view.ExpiresAt) {
		read.view.State = bankfeeds.SignInExpired
	} else if left {
		read.view.State = bankfeeds.SignInExited
	}

	return nil
}

func resultOf(added *sdk.LinkSessionItemAddResult) signInResult {
	result := signInResult{
		publicToken:   added.GetPublicToken(),
		institutionID: text(added.GetInstitution().GetInstitutionID()), institutionName: text(added.GetInstitution().GetName()),
	}
	for _, account := range added.GetAccounts() {
		result.accounts = append(result.accounts, bankAccount{
			Handle: rand.Text(), AccountID: text(account.GetID()), Name: text(account.GetName()), LastDigits: text(account.GetMask()),
			Type: text(account.GetType()), Subtype: text(account.GetSubtype()),
		})
	}
	return result
}

func text[T ~string](value *T) string {
	if value == nil {
		return ""
	}
	return string(*value)
}

// existingMatches lists the saved accounts of the same bank that share their name and last digits with one in result.
func (p *Provider) existingMatches(result signInResult) []bankfeeds.SignInMatch {
	var matches []bankfeeds.SignInMatch
	for _, stored := range p.connections() {
		if stored.InstitutionID != result.institutionID {
			continue
		}
		for _, account := range stored.BankAccounts {
			if slices.ContainsFunc(result.accounts, func(found bankAccount) bool {
				return found.Name == account.Name && found.LastDigits == account.LastDigits
			}) {
				matches = append(matches, bankfeeds.SignInMatch{
					ConnectionHandle: stored.Handle, BankName: stored.InstitutionName, AccountName: account.Name, LastDigits: account.LastDigits,
				})
			}
		}
	}
	return matches
}

// connect exchanges a finished sign-in's public token and saves the connection before anything else is read.
func (p *Provider) connect(ctx context.Context, finished signIn) (bankfeeds.SignIn, error) {
	if err := p.requireWritable(); err != nil {
		return bankfeeds.SignIn{}, err
	}
	// A client that stops waiting must not lose the token of a connection that Plaid makes.
	ctx = context.WithoutCancel(ctx)
	token, err := p.exchange(ctx, finished.result.publicToken)
	if err != nil {
		switch answer := plaidAnswer(err); {
		case answer == nil:
			return p.failSignIn(finished, "Plaid did not answer the last step of the sign-in, so Mina cannot know whether a connection was made; Plaid's dashboard shows it")
		case answer.GetErrorCode() == "INVALID_PUBLIC_TOKEN":
			finished.view.State, finished.view.Matches = bankfeeds.SignInExpired, nil
			return p.keepSignIn(finished), nil
		default:
			return bankfeeds.SignIn{}, refused(answer)
		}
	}

	made := connection{
		Handle: rand.Text(), AccessToken: token.GetAccessToken(), ItemID: token.GetItemID(),
		InstitutionID: finished.result.institutionID, InstitutionName: finished.result.institutionName,
		Environment: p.environment, BankAccounts: finished.result.accounts,
	}
	if err := p.save(func(connections []connection) []connection { return append(connections, made) }); err != nil {
		return p.failSignIn(finished, "Plaid made a connection that Mina could not save: "+err.Error()+"; Plaid's dashboard shows it")
	}
	finished.view.State, finished.view.ConnectionHandle, finished.view.Matches = bankfeeds.SignInConnected, made.Handle, nil
	p.keepSignIn(finished)
	p.refreshBank(ctx, made.InstitutionID)

	return finished.view, nil
}

// repair reads the bank accounts of a repaired connection and saves them. Until both worked, the next check tries them again.
func (p *Provider) repair(ctx context.Context, finished signIn) (bankfeeds.SignIn, error) {
	repaired, err := p.connection(finished.view.ConnectionHandle)
	if err != nil {
		return bankfeeds.SignIn{}, err
	}
	p.keepSignIn(finished)
	listed, err := p.readAccounts(ctx, repaired.AccessToken)
	if err != nil {
		return bankfeeds.SignIn{}, refused(plaidAnswer(err))
	}
	if err := p.save(func(connections []connection) []connection {
		for index, stored := range connections {
			if stored.Handle == repaired.Handle {
				connections[index].BankAccounts = withListedAccounts(stored.BankAccounts, listed)
			}
		}
		return connections
	}); err != nil {
		return bankfeeds.SignIn{}, services.Conflict("the bank accounts of the repaired connection are not saved, because provider configuration cannot be written: " + err.Error())
	}
	finished.view.State = bankfeeds.SignInRepaired
	p.keepSignIn(finished)
	p.refreshBank(ctx, repaired.InstitutionID)

	return finished.view, nil
}

// withListedAccounts adds each account that is not stored yet, undecided. Every stored one stays, even when Plaid lists it no longer.
func withListedAccounts(stored []bankAccount, listed []*sdk.AccountBase) []bankAccount {
	accounts := slices.Clone(stored)
	for _, account := range listed {
		if slices.ContainsFunc(stored, func(known bankAccount) bool { return known.AccountID == account.GetAccountID() }) {
			continue
		}
		accounts = append(accounts, bankAccount{
			Handle: rand.Text(), AccountID: account.GetAccountID(), Name: account.GetName(), LastDigits: text(account.GetMask()),
			Type: string(account.GetType()), Subtype: text(account.GetSubtype()),
		})
	}
	return accounts
}

func (p *Provider) exchange(ctx context.Context, publicToken string) (*sdk.ItemPublicTokenExchangeResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	return p.client.Item.ExchangePublicToken(ctx, &sdk.ItemPublicTokenExchangeRequest{PublicToken: publicToken})
}

// refreshBank refreshes every connection at a bank after a sign-in there, because some banks cancel an older sign-in.
func (p *Provider) refreshBank(ctx context.Context, institutionID string) {
	for _, stored := range p.connections() {
		if stored.InstitutionID == institutionID {
			// The status holds the failure of a connection.
			_ = p.refresh(ctx, stored)
		}
	}
}

func (p *Provider) requireWritable() error {
	if err := p.configuration.CheckWritable(); err != nil {
		return services.Conflict("a sign-in could not be saved, because provider configuration cannot be written: " + err.Error())
	}
	return nil
}

func (p *Provider) signIn(handle string) (signIn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, started := range p.signIns {
		if started.view.Handle == handle {
			return started, started.failure
		}
	}
	return signIn{}, services.NotFound("this sign-in is not known; a restart of Mina forgets sign-ins")
}

func (p *Provider) keepSignIn(changed signIn) bankfeeds.SignIn {
	p.mu.Lock()
	defer p.mu.Unlock()
	for index := range p.signIns {
		if p.signIns[index].view.Handle == changed.view.Handle {
			p.signIns[index] = changed
		}
	}
	return changed.view
}

func (p *Provider) failSignIn(failed signIn, message string) (bankfeeds.SignIn, error) {
	failed.failure = services.Internal(message)
	p.keepSignIn(failed)
	return bankfeeds.SignIn{}, failed.failure
}
