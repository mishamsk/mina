package bankfeeds

import (
	"context"
	"sync"
	"time"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/accounts"
	"github.com/mishamsk/mina/internal/services/settings"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

// Repository is what the use cases need of the accounting database.
type Repository interface {
	// ReadingPosition returns how far a connection's changes were read, or nil.
	ReadingPosition(ctx context.Context, providerID string, connectionHandle string) (*ReadingPosition, error)
	SaveReadingPosition(ctx context.Context, providerID string, connectionHandle string, position ReadingPosition) error
	// DeleteReadingPosition forgets how far a connection's changes were read, if that is stored.
	DeleteReadingPosition(ctx context.Context, providerID string, connectionHandle string) error
	// NewestPostedDays reads the newest bank day of a posted bank line and the newest posted day of any record on an account.
	NewestPostedDays(ctx context.Context, accountID int64) (PostedDays, error)
	// NoteListed records that a read listed bank lines, which are named by the source's ids.
	NoteListed(ctx context.Context, providerID string, listed []string) error
	// NoteLeftOut records that the bank's complete history came without the other bank lines that the accounts have in its period.
	NoteLeftOut(ctx context.Context, providerID string, accountIDs []int64, period Period, listed []string) error
}

// Accounts reads Mina's accounts.
type Accounts interface {
	Get(ctx context.Context, id int64, includeTombstoned bool) (accounts.Account, error)
	ListBalances(ctx context.Context, opts accounts.BalanceListOptions) ([]accounts.AccountBalance, error)
}

// BankLines writes bank lines through the transaction service. Every method but BankLines changes the books.
type BankLines interface {
	BankLines(ctx context.Context, provider string, ids []string) ([]transactions.BankLine, error)
	AddBankLine(ctx context.Context, line transactions.NewBankLine) error
	FollowBankLine(ctx context.Context, line transactions.BankLine, facts transactions.BankFacts) error
	MoveBankLine(ctx context.Context, line transactions.BankLine, id string) error
	DeleteBankLine(ctx context.Context, line transactions.BankLine) error
	RestoreBankLine(ctx context.Context, line transactions.BankLine) error
	ForgetBankLinesWithoutAccount(ctx context.Context) error
}

// Books is what one batch works with, all of it inside the batch's database transaction.
type Books struct {
	Transactions BankLines
	Accounts     Accounts
	Repository   Repository
}

// Atomically runs a batch in one database transaction that nothing else in the process can see half done.
type Atomically func(ctx context.Context, batch func(ctx context.Context, books Books) error) error

// Recurring materializes due recurring transactions.
type Recurring interface {
	CatchUp(ctx context.Context, today values.CivilDate) error
}

// MatchLinks proposes match links for what a load brought and returns how many are new.
type MatchLinks interface {
	Propose(ctx context.Context) (int, error)
}

// Clock supplies today and the time of loads.
type Clock interface {
	Now() time.Time
}

// View is a provider's status together with the host settings that concern it.
type View struct {
	Status
	Settings []settings.Field
}

// Options composes the service.
type Options struct {
	Provider Provider
	// Settings are the host settings that concern the provider.
	Settings   []settings.Field
	Repository Repository
	Accounts   Accounts
	Atomically Atomically
	Recurring  Recurring
	MatchLinks MatchLinks
	Clock      Clock
	// OneShot is a session that ends with its request, before a person could complete a sign-in.
	OneShot bool
}

// Service owns the use cases over one provider.
type Service struct {
	provider   Provider
	settings   []settings.Field
	repo       Repository
	accounts   Accounts
	atomically Atomically
	recurring  Recurring
	matchLinks MatchLinks
	clock      Clock
	oneShot    bool

	// mu guards loads, which is keyed by the connection's handle.
	mu    sync.Mutex
	loads map[string]loaded
}

// NewService creates the service over one provider.
func NewService(opts Options) *Service {
	return &Service{
		provider: opts.Provider, settings: opts.Settings, repo: opts.Repository, accounts: opts.Accounts, atomically: opts.Atomically,
		recurring: opts.Recurring, matchLinks: opts.MatchLinks, clock: opts.Clock, oneShot: opts.OneShot, loads: map[string]loaded{},
	}
}

// Get returns the provider's current status with the last loads, and with each mapping and each balance measured against Mina's
// accounts as they are now.
func (s *Service) Get(ctx context.Context) (View, error) {
	status := s.provider.Status()
	for index := range status.Connections {
		connection := &status.Connections[index]
		for position := range connection.BankAccounts {
			if err := resolveAccounts(ctx, s.accounts, &connection.BankAccounts[position]); err != nil {
				return View{}, err
			}
		}
		s.mu.Lock()
		last := s.loads[connection.Handle]
		s.mu.Unlock()
		connection.LastLoad, connection.Period = last.load, last.period
	}
	if err := s.compareBalances(ctx, status.Connections); err != nil {
		return View{}, err
	}
	return View{Status: status, Settings: s.settings}, nil
}

// Refresh asks the provider's source about every connection and returns the status that results.
// It is a conflict while the provider cannot contact its source, as every operation below is.
func (s *Service) Refresh(ctx context.Context) (View, error) {
	if err := s.requireReady("refresh"); err != nil {
		return View{}, err
	}
	for _, feed := range s.provider.Feeds() {
		// The status holds the failure of a connection, and the next one is asked all the same.
		_ = s.provider.Refresh(ctx, feed.ConnectionHandle)
		if err := ctx.Err(); err != nil {
			return View{}, err
		}
	}
	return s.Get(ctx)
}

// StartSignIn prepares a sign-in that repairs a connection, or connects a bank when connectionHandle is empty. Its address is
// returned here and nowhere else.
func (s *Service) StartSignIn(ctx context.Context, connectionHandle string) (StartedSignIn, error) {
	if err := s.requireSignIns(); err != nil {
		return StartedSignIn{}, err
	}
	return s.provider.StartSignIn(ctx, connectionHandle)
}

// CheckSignIn asks the provider's source once what became of a sign-in.
func (s *Service) CheckSignIn(ctx context.Context, handle string) (SignIn, error) {
	if err := s.requireSignIns(); err != nil {
		return SignIn{}, err
	}
	return s.provider.CheckSignIn(ctx, handle)
}

// DecideSignIn accepts or declines a sign-in that looks like an existing connection.
func (s *Service) DecideSignIn(ctx context.Context, handle string, accept bool) (SignIn, error) {
	if err := s.requireSignIns(); err != nil {
		return SignIn{}, err
	}
	return s.provider.DecideSignIn(ctx, handle, accept)
}

// Disconnect ends a connection and returns the status that results. Imported transactions stay.
func (s *Service) Disconnect(ctx context.Context, connectionHandle string) (View, error) {
	if err := s.requireReady("disconnect"); err != nil {
		return View{}, err
	}
	if err := s.provider.Disconnect(ctx, connectionHandle); err != nil {
		return View{}, err
	}
	if err := s.repo.DeleteReadingPosition(ctx, s.provider.ID(), connectionHandle); err != nil {
		return View{}, err
	}
	return s.Get(ctx)
}

func (s *Service) requireSignIns() error {
	if err := s.requireReady("sign-in"); err != nil {
		return err
	}
	if s.oneShot {
		return services.Conflict("sign-in is unavailable: it needs the running Mina server, which keeps it until the person has finished")
	}
	return nil
}

func (s *Service) requireReady(operation string) error {
	if s.provider.Status().State == StateDemo {
		return services.Conflict(operation + " is unavailable in demo")
	}
	return s.requireConfiguration(operation)
}

// requireConfiguration lets demo through, which has connections of its own.
func (s *Service) requireConfiguration(operation string) error {
	switch status := s.provider.Status(); status.State {
	case StateReady, StateDemo:
		return nil
	default:
		return services.Conflict(operation + " is unavailable: " + status.Reason)
	}
}
