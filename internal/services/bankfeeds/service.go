package bankfeeds

import (
	"context"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/settings"
)

// ReadingPositions stores how far each connection's changes were read.
type ReadingPositions interface {
	// Delete forgets the position of a connection, if it has one.
	Delete(ctx context.Context, providerID string, connectionHandle string) error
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
	Settings  []settings.Field
	Positions ReadingPositions
	// OneShot is a session that ends with its request, before a person could complete a sign-in.
	OneShot bool
}

// Service owns the use cases over one provider.
type Service struct {
	provider  Provider
	settings  []settings.Field
	positions ReadingPositions
	oneShot   bool
}

// NewService creates the service over one provider.
func NewService(opts Options) *Service {
	return &Service{provider: opts.Provider, settings: opts.Settings, positions: opts.Positions, oneShot: opts.OneShot}
}

// Get returns the provider's current status.
func (s *Service) Get() View {
	return View{Status: s.provider.Status(), Settings: s.settings}
}

// Refresh asks the provider's source about every connection and returns the status that results.
// It is a conflict while the provider cannot contact its source, as every operation below is.
func (s *Service) Refresh(ctx context.Context) (View, error) {
	if err := s.requireReady("refresh"); err != nil {
		return View{}, err
	}
	s.provider.Refresh(ctx)
	return s.Get(), nil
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
	if err := s.positions.Delete(ctx, s.provider.ID(), connectionHandle); err != nil {
		return View{}, err
	}
	return s.Get(), nil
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
	switch status := s.provider.Status(); status.State {
	case StateReady:
		return nil
	case StateDemo:
		return services.Conflict(operation + " is unavailable in demo")
	default:
		return services.Conflict(operation + " is unavailable: " + status.Reason)
	}
}
