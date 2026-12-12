package inflation

// Service owns inflation index use cases.
type Service struct{}

// NewService creates the inflation index service.
func NewService() *Service {
	return &Service{}
}

// Areas returns the built-in CPI area catalog.
func (s *Service) Areas() []Area {
	return Areas()
}
