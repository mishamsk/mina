package bankfeeds

import (
	"context"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/settings"
)

// View is a provider's status together with the host settings that concern it.
type View struct {
	Status
	Settings []settings.Field
}

// Service owns the use cases over one provider.
type Service struct {
	provider Provider
	settings []settings.Field
}

// NewService creates the service over the provider and its host settings.
func NewService(provider Provider, hostSettings []settings.Field) *Service {
	return &Service{provider: provider, settings: hostSettings}
}

// Get returns the provider's current status.
func (s *Service) Get() View {
	return View{Status: s.provider.Status(), Settings: s.settings}
}

// Refresh asks the provider's source about every connection and returns the status that results.
// It is a conflict while the provider cannot contact its source.
func (s *Service) Refresh(ctx context.Context) (View, error) {
	switch status := s.provider.Status(); status.State {
	case StateReady:
		s.provider.Refresh(ctx)
		return s.Get(), nil
	case StateDemo:
		return View{}, services.Conflict("refresh is unavailable in demo")
	default:
		return View{}, services.Conflict("refresh is unavailable: " + status.Reason)
	}
}
