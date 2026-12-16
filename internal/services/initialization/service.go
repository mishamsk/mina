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
		{Section: "base-currency", SetupOnly: true, Default: json.RawMessage(`{"currency":"USD"}`), Normalize: normalizeCode("currency", validCurrency)},
		{Section: "inflation-country", SetupOnly: true, Default: json.RawMessage(`{"country":"US"}`), Normalize: normalizeCode("country", validCountry)},
	}
}

func decodeCode(raw json.RawMessage, field string, valid func(string) bool) (string, error) {
	var fields map[string]string
	if json.Unmarshal(raw, &fields) != nil || len(fields) != 1 || !valid(fields[field]) {
		return "", fmt.Errorf("invalid household %s", field)
	}
	return fields[field], nil
}

func normalizeCode(field string, valid func(string) bool) func(json.RawMessage) (json.RawMessage, error) {
	return func(raw json.RawMessage) (json.RawMessage, error) {
		code, err := decodeCode(raw, field, valid)
		if err != nil {
			return nil, err
		}
		return json.Marshal(map[string]string{field: code})
	}
}

func validCurrency(code string) bool { return len(code) == 3 && values.ValidCurrencyCode(code) }

func validCountry(code string) bool {
	// x/text preserves these reserved codes for former regions with an M49
	// number and no single canonical successor.
	switch code {
	case "AN", "CS", "NT", "SU", "YU":
		return false
	}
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
			codes.BaseCurrency, err = decodeCode(row.Value, "currency", validCurrency)
		case "inflation-country":
			codes.InflationCountry, err = decodeCode(row.Value, "country", validCountry)
		}
		if err != nil {
			return nil, err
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

// Validate checks both household choices without writing them.
func (c Codes) Validate() error {
	if !validCurrency(c.BaseCurrency) {
		return services.InvalidRequest("base_currency must be an ISO 4217 currency code")
	}
	if !validCountry(c.InflationCountry) {
		return services.InvalidRequest("inflation_country must be an ISO 3166-1 alpha-2 country code")
	}
	return nil
}

// Initialize commits both settings once.
func (s *Service) Initialize(ctx context.Context, c Codes) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.BaseCurrency() != "" {
		return services.Conflict("household is already initialized")
	}
	if err := c.Validate(); err != nil {
		return err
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
