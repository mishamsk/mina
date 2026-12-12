package inflationloading

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/mishamsk/mina/internal/services/dataaggregates"
	"github.com/mishamsk/mina/internal/services/inflation"
	"github.com/mishamsk/mina/internal/services/values"
)

// historyYears is how many calendar years, including the current one, every load covers at least.
const historyYears = 10

var (
	// ErrProviderUnavailable identifies a provider outage or retryable server-side failure.
	ErrProviderUnavailable = errors.New("inflation index provider unavailable")
	// ErrProviderTimeout identifies a provider timeout or canceled provider request.
	ErrProviderTimeout = errors.New("inflation index provider timeout")
	// ErrQuotaExhausted identifies a spent provider request quota; retrying before it resets cannot succeed.
	ErrQuotaExhausted = errors.New("inflation index provider quota exhausted")
	// ErrProviderAuth identifies a rejected provider credential.
	ErrProviderAuth = errors.New("inflation index provider authentication failed")
	// ErrProviderRejected identifies a request the provider refused to process.
	ErrProviderRejected = errors.New("inflation index provider rejected the request")
	// ErrMalformedProviderResponse identifies malformed provider data.
	ErrMalformedProviderResponse = errors.New("inflation index provider response malformed")
	// ErrInvalidProviderConfig identifies invalid provider configuration.
	ErrInvalidProviderConfig = errors.New("inflation index provider configuration invalid")
)

// Observation is one provider-published monthly value; Month is the first day of its month.
type Observation struct {
	Series string
	Month  values.CivilDate
	Value  values.Decimal
}

// Provider loads published monthly observations for one series.
type Provider interface {
	// YearsPerRequest is the largest calendar-year span one request may ask for.
	YearsPerRequest() int
	// Observations returns the published months of series in the inclusive year range; months without a published value are omitted.
	Observations(ctx context.Context, series string, startYear int, endYear int) ([]Observation, error)
}

// Index reads the household's choice and owns the observation write boundary.
type Index interface {
	Choice(context.Context) (inflation.Choice, error)
	StoreObservations(context.Context, inflation.Batch) error
}

// AccountingHistory reads the earliest active accounting date.
type AccountingHistory interface {
	AccountingHistoryRange(context.Context) (dataaggregates.AccountingHistoryRange, error)
}

// Clock returns the current process time.
type Clock interface {
	Now() time.Time
}

// Service owns one price-index load.
type Service struct {
	index    Index
	history  AccountingHistory
	provider Provider
	clock    Clock
}

// NewService creates the price-index loading service.
func NewService(index Index, history AccountingHistory, provider Provider, clock Clock) *Service {
	return &Service{index: index, history: history, provider: provider, clock: clock}
}

// Load requests the chosen series over the whole window and stores all of it in one batch, or nothing.
func (s *Service) Load(ctx context.Context) error {
	choice, err := s.index.Choice(ctx)
	if err != nil {
		return err
	}
	if !choice.Configured() {
		return nil
	}
	if choice.Source != inflation.SourceBLSCPIU {
		return fmt.Errorf("%w: source %q has no provider", ErrInvalidProviderConfig, choice.Source)
	}
	history, err := s.history.AccountingHistoryRange(ctx)
	if err != nil {
		return err
	}
	currentYear := values.LocalCivilDateFromTime(s.clock.Now()).Time().Year()
	startYear := min(history.StartDate.Time().Year()-1, currentYear-(historyYears-1))
	limit := s.provider.YearsPerRequest()
	if limit < 1 {
		return fmt.Errorf("%w: provider allows no years per request", ErrInvalidProviderConfig)
	}
	series := inflation.SeriesID(choice.Area)
	observations := []inflation.SeriesObservation{}
	for year := startYear; year <= currentYear; year += limit {
		endYear := min(year+limit-1, currentYear)
		loaded, err := s.provider.Observations(ctx, series, year, endYear)
		if err != nil {
			return err
		}
		for _, observation := range loaded {
			observations = append(observations, inflation.SeriesObservation(observation))
		}
	}
	return s.index.StoreObservations(ctx, inflation.Batch{
		Source:       choice.Source,
		Series:       series,
		FirstMonth:   values.CivilDateFromTime(time.Date(startYear, time.January, 1, 0, 0, 0, 0, time.UTC)),
		LastMonth:    values.CivilDateFromTime(time.Date(currentYear, time.December, 1, 0, 0, 0, 0, time.UTC)),
		Observations: observations,
	})
}
