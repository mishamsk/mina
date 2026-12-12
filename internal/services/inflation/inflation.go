package inflation

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/householdconfig"
	"github.com/mishamsk/mina/internal/services/values"
)

// MaxEstimateMonths bounds every estimate by calendar-month distance from a published month: Mina interpolates only
// between published months at most 6 months apart and carries a value up to 6 months after the last published month.
const MaxEstimateMonths = 6

// ErrInvalidObservations identifies a load batch that breaks the observation write rules.
var ErrInvalidObservations = errors.New("invalid inflation index observations")

// Readiness describes whether the chosen index can serve adjusted reports.
type Readiness string

const (
	// ReadinessNotConfigured means the household chose no index.
	ReadinessNotConfigured Readiness = "not_configured"
	// ReadinessNoData means the chosen series has no stored observation.
	ReadinessNoData Readiness = "no_data"
	// ReadinessStale means the current month is more than six months after the latest published month.
	ReadinessStale Readiness = "stale"
	// ReadinessReady means the chosen index covers the current month.
	ReadinessReady Readiness = "ready"
)

// MonthKind tells how a dense index month got its value.
type MonthKind string

const (
	// MonthPublished is a stored published observation.
	MonthPublished MonthKind = "published"
	// MonthInterpolated lies between two published months inside coverage.
	MonthInterpolated MonthKind = "interpolated"
	// MonthCarried follows the latest published month and repeats its value.
	MonthCarried MonthKind = "carried"
)

// Observation is one published monthly index value; Month is the first day of its month.
type Observation struct {
	Month values.CivilDate
	Value values.Decimal
}

// SeriesObservation is one published value attributed to a provider series.
type SeriesObservation struct {
	Series string
	Month  values.CivilDate
	Value  values.Decimal
}

// Batch is one load of a series over a requested window of whole months.
type Batch struct {
	Source       string
	Series       string
	FirstMonth   values.CivilDate
	LastMonth    values.CivilDate
	Observations []SeriesObservation
}

// IndexMonth is one month of the dense index.
type IndexMonth struct {
	Month values.CivilDate
	Value values.Decimal
	Kind  MonthKind
}

// Coverage is the latest unbroken run of published months of one series.
type Coverage struct {
	First       values.CivilDate
	Last        values.CivilDate
	RetrievedAt time.Time
}

// Index is the chosen index, its readiness, and its dense months.
type Index struct {
	Readiness Readiness
	Choice    Choice
	Area      *Area
	Series    string
	Notice    string
	Coverage  *Coverage
	Months    []IndexMonth
}

// MonthRange optionally bounds a dense index read; both bounds are first days of months.
type MonthRange struct {
	From *values.CivilDate
	To   *values.CivilDate
}

// Repository persists observations and reads the dense index.
type Repository interface {
	UpsertObservations(ctx context.Context, source string, series string, observations []Observation, loadedAt time.Time) error
	Coverage(ctx context.Context, source string, series string) (Coverage, bool, error)
	DenseIndex(ctx context.Context, source string, series string, months MonthRange) ([]IndexMonth, error)
}

// ConfigReader reads one household config section.
type ConfigReader interface {
	Get(context.Context, string) (householdconfig.Record, error)
}

// Clock returns the current process time.
type Clock interface {
	Now() time.Time
}

// Service owns inflation index use cases.
type Service struct {
	config   ConfigReader
	repo     Repository
	clock    Clock
	snapshot Snapshot
}

// Snapshot runs fn with a service whose section and observation reads share one read transaction.
type Snapshot func(context.Context, func(context.Context, *Service) error) error

// NewService creates the inflation index service. A nil snapshot means the service is already bound to one transaction.
func NewService(config ConfigReader, repo Repository, clock Clock, snapshot Snapshot) *Service {
	return &Service{config: config, repo: repo, clock: clock, snapshot: snapshot}
}

// Choice reads the household's current index choice.
func (s *Service) Choice(ctx context.Context) (Choice, error) {
	record, err := s.config.Get(ctx, SectionName)
	if err != nil {
		return Choice{}, err
	}
	choice, err := ParseChoice(record.Value)
	if err != nil {
		return Choice{}, fmt.Errorf("read %s: %w", SectionName, err)
	}
	return choice, nil
}

// StoreObservations validates one series batch against what was requested and upserts it in one transaction.
func (s *Service) StoreObservations(ctx context.Context, batch Batch) error {
	if err := validateBatch(batch); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidObservations, err)
	}
	observations := make([]Observation, 0, len(batch.Observations))
	for _, observation := range batch.Observations {
		observations = append(observations, Observation{Month: observation.Month, Value: observation.Value})
	}
	return s.repo.UpsertObservations(ctx, batch.Source, batch.Series, observations, s.clock.Now().UTC())
}

func validateBatch(batch Batch) error {
	if batch.Source != SourceBLSCPIU {
		return fmt.Errorf("source %q is not supported", batch.Source)
	}
	if batch.Series == "" {
		return fmt.Errorf("series is required")
	}
	if !IsMonthStart(batch.FirstMonth) || !IsMonthStart(batch.LastMonth) || batch.LastMonth.Time().Before(batch.FirstMonth.Time()) {
		return fmt.Errorf("window %s..%s is not a range of whole months", batch.FirstMonth, batch.LastMonth)
	}
	seen := make(map[string]struct{}, len(batch.Observations))
	for _, observation := range batch.Observations {
		if observation.Series != batch.Series {
			return fmt.Errorf("observation series %q differs from requested series %q", observation.Series, batch.Series)
		}
		if !IsMonthStart(observation.Month) {
			return fmt.Errorf("observation date %s is not the first day of a month", observation.Month)
		}
		if observation.Month.Time().Before(batch.FirstMonth.Time()) || observation.Month.Time().After(batch.LastMonth.Time()) {
			return fmt.Errorf("observation month %s is outside the requested window %s..%s", observation.Month, batch.FirstMonth, batch.LastMonth)
		}
		if observation.Value.Sign() <= 0 {
			return fmt.Errorf("observation for %s is not positive", observation.Month)
		}
		if _, repeated := seen[observation.Month.String()]; repeated {
			return fmt.Errorf("observation month %s is repeated", observation.Month)
		}
		seen[observation.Month.String()] = struct{}{}
	}
	return nil
}

// Index reads the chosen index, its readiness and coverage, and the dense months inside an optional range.
func (s *Service) Index(ctx context.Context, months MonthRange) (Index, error) {
	if err := validateRange(months); err != nil {
		return Index{}, err
	}
	if s.snapshot == nil {
		return s.index(ctx, months)
	}
	var index Index
	err := s.snapshot(ctx, func(ctx context.Context, snapshot *Service) error {
		var err error
		index, err = snapshot.index(ctx, months)
		return err
	})
	return index, err
}

// index reads the choice, coverage, and dense months; callers bind it to one transaction.
func (s *Service) index(ctx context.Context, months MonthRange) (Index, error) {
	index, err := s.Resolve(ctx)
	if err != nil || index.Coverage == nil {
		return index, err
	}
	index.Months, err = s.repo.DenseIndex(ctx, index.Choice.Source, index.Series, months)
	if err != nil {
		return Index{}, err
	}
	return index, nil
}

// Resolve reads the chosen index, its readiness, and its coverage without the dense months.
// It reads the section and then the observations, so callers bind the service to one transaction.
func (s *Service) Resolve(ctx context.Context) (Index, error) {
	choice, err := s.Choice(ctx)
	if err != nil {
		return Index{}, err
	}
	if !choice.Configured() {
		return Index{Readiness: ReadinessNotConfigured, Months: []IndexMonth{}}, nil
	}
	area, _ := LookupArea(choice.Area)
	index := Index{Choice: choice, Area: &area, Series: SeriesID(choice.Area), Notice: SourceNotice, Months: []IndexMonth{}}
	coverage, found, err := s.repo.Coverage(ctx, choice.Source, index.Series)
	if err != nil {
		return Index{}, err
	}
	if !found {
		index.Readiness = ReadinessNoData
		return index, nil
	}
	index.Coverage = &coverage
	index.Readiness = ReadinessReady
	if MonthsBetween(coverage.Last, MonthStart(values.LocalCivilDateFromTime(s.clock.Now()))) > MaxEstimateMonths {
		index.Readiness = ReadinessStale
	}
	return index, nil
}

func validateRange(months MonthRange) error {
	for _, bound := range []*values.CivilDate{months.From, months.To} {
		if bound != nil && !IsMonthStart(*bound) {
			return services.InvalidRequest("month range bounds must be months in YYYY-MM form")
		}
	}
	if months.From != nil && months.To != nil && months.To.Time().Before(months.From.Time()) {
		return services.InvalidRequest("from must not be after to")
	}
	return nil
}

// IsMonthStart reports whether date is the first day of its month.
func IsMonthStart(date values.CivilDate) bool {
	return !date.Time().IsZero() && date.Time().Day() == 1
}

// MonthStart returns the first day of date's month.
func MonthStart(date values.CivilDate) values.CivilDate {
	value := date.Time()
	return values.CivilDateFromTime(time.Date(value.Year(), value.Month(), 1, 0, 0, 0, 0, time.UTC))
}

// MonthsBetween returns the calendar-month distance from one month to a later one.
func MonthsBetween(from values.CivilDate, to values.CivilDate) int {
	return (to.Time().Year()-from.Time().Year())*12 + int(to.Time().Month()) - int(from.Time().Month())
}
