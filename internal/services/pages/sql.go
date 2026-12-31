package pages

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/values"
)

// SQLRunner parses without binding on save and rechecks before read-only execution. Page SQL reads the names it is given
// as bound parameters and tables. CheckSQL returns the names a query uses, tables included. ReadSQL gives read one
// snapshot of the ledger.
type SQLRunner interface {
	CheckSQL(context.Context, string, SQLNames) (map[string]bool, error)
	ReadSQL(ctx context.Context, read func(SQLSnapshot) error) error
}

// SQLSnapshot answers any number of reads from one state of the ledger.
type SQLSnapshot interface {
	// Run checks and runs one query.
	Run(context.Context, string, SQLNames) (SQLResult, error)
	// Measure adds up or counts what a filter picks in a window.
	Measure(context.Context, MeasureQuery) (MeasureTotals, error)
	// ResolveFilter gives the terms of a filter variable the IDs of the entities they name.
	ResolveFilter(ctx context.Context, id string, names SQLNames) error
}

// QueryError contains only safe, author-facing feedback from the runner.
type QueryError string

func (e QueryError) Error() string { return string(e) }

func sqlError(path string, err error) error {
	var issue QueryError
	if errors.As(err, &issue) {
		return invalid(path, issue.Error())
	}
	return err
}

// SQLConfig is shared by preview and stored report widgets.
type SQLConfig struct {
	Query   string `json:"query"`
	Display string `json:"display"`
	// Formats says how result columns read, by column name.
	Formats map[string]Format `json:"formats"`
	Chart   *ChartSettings    `json:"chart"`
}

func (SQLConfig) references() []reference { return nil }

// variables is empty: what a query reads is in its SQL.
func (SQLConfig) variables() map[string]bool { return nil }

func decodeSQLConfig(o object, _ surroundings) (widgetConfig, error) {
	if err := o.only("query", "display", "formats", "chart"); err != nil {
		return nil, err
	}
	q, err := o.text("query", true)
	if err != nil {
		return nil, err
	}
	d, err := o.text("display", true)
	if err != nil {
		return nil, err
	}
	formats, err := decodeFormats(o)
	if err != nil {
		return nil, err
	}
	chart, err := decodeChart(o)
	if err != nil {
		return nil, err
	}
	c := SQLConfig{Query: *q, Display: *d, Formats: formats, Chart: chart}
	return c, c.validate(o)
}

func (c SQLConfig) validate(o object) error {
	if err := checkQueryText(o.field("query"), c.Query); err != nil {
		return err
	}
	if !slices.Contains(displays, c.Display) {
		return invalid(o.field("display"), "must be "+alternatives(displays))
	}
	return c.Chart.validate(object{path: o.field("chart")}, c.Display)
}

func checkQueryText(field, query string) error {
	if strings.TrimSpace(query) == "" || strings.ContainsRune(query, 0) {
		return invalid(field, "expected nonblank SQL without NUL")
	}
	return nil
}

// SQLColumn describes an ordered report column even for an empty result.
type SQLColumn struct{ Name, Type string }

// SQLResult preserves exact cells in query order. A cell is nil for NULL, or by its column's type a string, bool, int64,
// values.Decimal, values.CivilDate or, for an instant, a time.Time. Version is the stored page's, empty for a preview.
type SQLResult struct {
	Day
	Version Version
	Display string
	Columns []SQLColumn
	Rows    [][]any
	Chart   *ChartFigures
}

// SQLData runs only the selected widget from the current stored definition. Each input, written id=value, replaces a
// value variable for this read.
func (s *Service) SQLData(ctx context.Context, pageID, widgetID string, inputs []string) (SQLResult, error) {
	now := s.clock.Now()
	page, err := s.loadStored(ctx, pageID, now)
	if err != nil {
		return SQLResult{}, err
	}
	if page != nil {
		for index, config := range page.configs {
			if sql, ok := config.(SQLConfig); ok && page.Widgets[index].ID == widgetID {
				result, err := s.read(ctx, now, sql, page.variables, inputs)
				result.Version = page.version
				return result, err
			}
		}
	}
	return SQLResult{}, services.NotFound("SQL widget not found")
}

// SQLPreview is an unsaved SQL widget with the variables array of its unsaved page, nil for none, and session inputs.
type SQLPreview struct {
	SQLConfig
	Variables json.RawMessage
	Inputs    []string
}

// PreviewSQL validates an unsaved widget and its page's variables as a save does, and runs it in the shared report slot.
func (s *Service) PreviewSQL(ctx context.Context, preview SQLPreview) (SQLResult, error) {
	if err := preview.validate(object{}); err != nil {
		return SQLResult{}, err
	}
	now := s.clock.Now()
	variables, err := parseVariables(preview.Variables, now)
	if err != nil {
		return SQLResult{}, err
	}
	if _, err := s.checkVariables(ctx, variables, sqlNames(variables, values.LocalCivilDateFromTime(now))); err != nil {
		return SQLResult{}, err
	}
	if err := s.checkReferences(ctx, decodedPage{variables: variables}); err != nil {
		return SQLResult{}, err
	}
	return s.read(ctx, now, preview.SQLConfig, variables, preview.Inputs)
}

// read runs one block's SQL with what the names it reads hold.
func (s *Service) read(ctx context.Context, now time.Time, c SQLConfig, variables []variable, inputs []string) (SQLResult, error) {
	names, err := readNames(variables, now, inputs)
	if err != nil {
		return SQLResult{}, err
	}
	needs, err := s.needs(ctx, "query", c, variables, names)
	if err != nil {
		return SQLResult{}, err
	}
	var result SQLResult
	err = s.resolve(ctx, now, variables, names, needs, false, func(snapshot SQLSnapshot, read resolved) error {
		result, err = s.run(ctx, snapshot, "query", c.Query, read.names)
		return err
	})
	if err != nil {
		return SQLResult{}, err
	}
	if err := result.arrange(c); err != nil {
		return SQLResult{}, err
	}
	if err := checkFormats(c.Formats, result.Columns); err != nil {
		return SQLResult{}, err
	}
	result.Day = dayOf(now)
	return result, nil
}

// Day is the server's date a read used and the instant it ends, when a new read may differ.
type Day struct {
	Today       values.CivilDate
	TodayEndsAt time.Time
}

func dayOf(now time.Time) Day {
	year, month, day := now.Date()
	ends := time.Date(year, month, day+1, 0, 0, 0, 0, now.Location())
	if ends.Day() == day { // The clocks skip midnight, so the date ends when they change.
		_, ends = ends.ZoneBounds()
	}
	return Day{Today: values.LocalCivilDateFromTime(now), TodayEndsAt: ends}
}

func requestError(ctx context.Context) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return invalid("query", "request timed out")
	}
	return ctx.Err()
}

// run gives one query its own two seconds.
func (s *Service) run(ctx context.Context, snapshot SQLSnapshot, field string, query string, names SQLNames) (SQLResult, error) {
	deadline := s.clock.Now().Add(2 * time.Second)
	limited, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		if s.clock.WaitUntil(limited, deadline) {
			cancel()
		}
	}()
	result, err := snapshot.Run(limited, query, names)
	if ctx.Err() != nil {
		return SQLResult{}, requestError(ctx)
	}
	if limited.Err() != nil {
		return SQLResult{}, invalid(field, "execution exceeded two seconds")
	}
	return result, sqlError(field, err)
}
