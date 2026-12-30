package bankfeeds

import "github.com/mishamsk/mina/internal/services/settings"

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
