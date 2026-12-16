// Package initialization owns household readiness and one-time setup.
package initialization

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/householdconfig"
	"github.com/mishamsk/mina/internal/services/values"
	"golang.org/x/text/language"
)

// Codes are fixed for the lifetime of an initialized accounting schema.
type Codes struct{ BaseCurrency, InflationCountry string }

// Defaults returns the choices applied when both inputs are omitted.
func Defaults() Codes { return Codes{"USD", "US"} }

// Definitions registers the two setup-only sections.
func Definitions() []householdconfig.Definition {
	return []householdconfig.Definition{
		{Section: "base-currency", SetupOnly: true, Default: json.RawMessage(`{"currency":"USD"}`), Normalize: func(raw json.RawMessage) (json.RawMessage, error) {
			var fields map[string]string
			if json.Unmarshal(raw, &fields) != nil || len(fields) != 1 || !validCurrency(fields["currency"]) {
				return nil, fmt.Errorf("invalid household base currency")
			}
			return json.Marshal(fields)
		}},
		{Section: "inflation-country", SetupOnly: true, Default: json.RawMessage(`{"country":"US"}`), Normalize: func(raw json.RawMessage) (json.RawMessage, error) {
			var fields map[string]string
			if json.Unmarshal(raw, &fields) != nil || len(fields) != 1 || !validCountry(fields["country"]) {
				return nil, fmt.Errorf("invalid inflation country")
			}
			return json.Marshal(fields)
		}},
	}
}

func validCurrency(code string) bool { return len(code) == 3 && values.ValidCurrencyCode(code) }
func validCountry(code string) bool {
	region, err := language.ParseRegion(code)
	return err == nil && len(code) == 2 && region.Canonicalize().String() == code && region.IsCountry() && region.M49() != 0 && !region.IsPrivateUse()
}

// Repository reads one snapshot and inserts both choices atomically.
type Repository interface {
	Snapshot(context.Context) ([]householdconfig.Record, error)
	InsertSetup(context.Context, Codes) error
}

// Service publishes the immutable household choices only after commit.
type Service struct {
	repo    Repository
	mu      sync.Mutex
	codes   atomic.Pointer[Codes]
	onReady func()
}

// NewService loads the selected schema's choices before dispatch starts.
func NewService(ctx context.Context, repo Repository) (*Service, error) {
	rows, err := repo.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	s := &Service{repo: repo}
	var codes Codes
	for _, row := range rows {
		switch row.Section {
		case "base-currency":
			var value struct{ Currency string }
			if json.Unmarshal(row.Value, &value) != nil || !validCurrency(value.Currency) {
				return nil, fmt.Errorf("invalid stored base currency")
			}
			codes.BaseCurrency = value.Currency
		case "inflation-country":
			var value struct{ Country string }
			if json.Unmarshal(row.Value, &value) != nil || !validCountry(value.Country) {
				return nil, fmt.Errorf("invalid stored inflation country")
			}
			codes.InflationCountry = value.Country
		}
	}
	if (codes.BaseCurrency == "") != (codes.InflationCountry == "") {
		return nil, fmt.Errorf("incomplete household setup")
	}
	if codes.BaseCurrency != "" {
		s.codes.Store(&codes)
	}
	return s, nil
}

// Status returns empty codes before setup.
func (s *Service) Status() Codes {
	if c := s.codes.Load(); c != nil {
		return *c
	}
	return Codes{}
}

// BaseCurrency returns the stored unit or the empty string before setup.
func (s *Service) BaseCurrency() string { return s.Status().BaseCurrency }

// OnReady registers runtime startup before serving or runs it immediately for an initialized schema.
func (s *Service) OnReady(fn func()) {
	if s.BaseCurrency() != "" {
		fn()
		return
	}
	s.onReady = fn
}

// Initialize commits both settings once.
func (s *Service) Initialize(ctx context.Context, c Codes) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.BaseCurrency() != "" {
		return services.Conflict("household is already initialized")
	}
	if !validCurrency(c.BaseCurrency) {
		return services.InvalidRequest("base_currency must be an ISO 4217 currency code")
	}
	if !validCountry(c.InflationCountry) {
		return services.InvalidRequest("inflation_country must be an ISO 3166-1 alpha-2 country code")
	}
	if err := s.repo.InsertSetup(ctx, c); err != nil {
		return err
	}
	s.codes.Store(&c)
	if s.onReady != nil {
		s.onReady()
	}
	return nil
}
