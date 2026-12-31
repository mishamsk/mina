package bankfeeds

import (
	"context"
	"time"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/accounts"
	"github.com/mishamsk/mina/internal/services/settings"
)

// Repository is what the use cases need of the accounting database.
type Repository interface {
	// DeleteReadingPosition forgets how far a connection's changes were read, if that is stored.
	DeleteReadingPosition(ctx context.Context, providerID string, connectionHandle string) error
	// NewestPostedDays reads the newest bank day of a posted bank line and the newest posted day of any record on an account.
	NewestPostedDays(ctx context.Context, accountID int64) (PostedDays, error)
}

// Accounts reads Mina's accounts.
type Accounts interface {
	Get(ctx context.Context, id int64, includeTombstoned bool) (accounts.Account, error)
}

// Clock supplies the day a suggestion counts from.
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
	Clock      Clock
	// OneShot is a session that ends with its request, before a person could complete a sign-in.
	OneShot bool
}

// Service owns the use cases over one provider.
type Service struct {
	provider Provider
	settings []settings.Field
	repo     Repository
	accounts Accounts
	clock    Clock
	oneShot  bool
}

// NewService creates the service over one provider.
func NewService(opts Options) *Service {
	return &Service{
		provider: opts.Provider, settings: opts.Settings, repo: opts.Repository, accounts: opts.Accounts, clock: opts.Clock, oneShot: opts.OneShot,
	}
}

// Get returns the provider's current status, with each mapping measured against Mina's accounts as they are now.
func (s *Service) Get(ctx context.Context) (View, error) {
	status := s.provider.Status()
	for _, connection := range status.Connections {
		for index := range connection.BankAccounts {
			if err := s.resolveAccounts(ctx, &connection.BankAccounts[index]); err != nil {
				return View{}, err
			}
		}
	}
	return View{Status: status, Settings: s.settings}, nil
}

// Refresh asks the provider's source about every connection and returns the status that results.
// It is a conflict while the provider cannot contact its source, as every operation below is.
func (s *Service) Refresh(ctx context.Context) (View, error) {
	if err := s.requireReady("refresh"); err != nil {
		return View{}, err
	}
	s.provider.Refresh(ctx)
	return s.Get(ctx)
}

// StartSignIn prepares a sign-in to connect a bank. Its address is returned here and nowhere else.
func (s *Service) StartSignIn(ctx context.Context) (StartedSignIn, error) {
	if err := s.requireSignIns(); err != nil {
		return StartedSignIn{}, err
	}
	return s.provider.StartSignIn(ctx)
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
