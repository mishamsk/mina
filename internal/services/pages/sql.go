package pages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/values"
)

// SQLRunner parses without binding on save and rechecks before read-only execution. Page SQL reads the names it is given
// as bound parameters and tables. CheckSQL returns the names a query uses, tables included. ReadSQL lets read run any
// number of queries in one snapshot.
type SQLRunner interface {
	CheckSQL(context.Context, string, SQLNames) (map[string]bool, error)
	ReadSQL(ctx context.Context, read func(SQLRun) error) error
}

// SQLRun checks and runs one query.
type SQLRun func(context.Context, string, SQLNames) (SQLResult, error)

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
}

func (SQLConfig) references() []reference { return nil }

func decodeSQLConfig(o object, _ *Scope, _ time.Time) (widgetConfig, error) {
	if err := o.only("query", "display", "formats"); err != nil {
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
	c := SQLConfig{Query: *q, Display: *d, Formats: formats}
	return c, c.validate(o)
}

func (c SQLConfig) validate(o object) error {
	if err := checkQueryText(o.field("query"), c.Query); err != nil {
		return err
	}
	if c.Display != "table" && c.Display != "trend" {
		return invalid(o.field("display"), "expected table or trend")
	}
	return nil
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
// values.Decimal, values.CivilDate or, for an instant, a time.Time. Today is the date the read used and TodayEndsAt the
// instant the server's date next changes.
type SQLResult struct {
	Display     string
	Columns     []SQLColumn
	Rows        [][]any
	Today       values.CivilDate
	TodayEndsAt time.Time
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
				return s.read(ctx, now, sql, page.variables, inputs)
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
	if err := s.checkVariables(ctx, variables, now); err != nil {
		return SQLResult{}, err
	}
	if err := s.checkReferences(ctx, decodedPage{variables: variables}); err != nil {
		return SQLResult{}, err
	}
	return s.read(ctx, now, preview.SQLConfig, variables, preview.Inputs)
}

// read runs one block's SQL in one snapshot with one date throughout. Before it, in order, each query variable it needs
// runs and each filter variable takes the values its names hold by then.
func (s *Service) read(ctx context.Context, now time.Time, c SQLConfig, variables []variable, inputs []string) (SQLResult, error) {
	today := values.LocalCivilDateFromTime(now)
	names := sqlNames(variables, today)
	if err := names.apply(inputs); err != nil {
		return SQLResult{}, err
	}
	needed, err := s.queryNeeds(ctx, "query", c.Query, variables, names)
	if err != nil {
		return SQLResult{}, err
	}
	select {
	case s.slot <- struct{}{}:
		defer func() { <-s.slot }()
	case <-ctx.Done():
		return SQLResult{}, requestError(ctx)
	}
	var result SQLResult
	err = s.repo.ReadSQL(ctx, func(run SQLRun) error {
		for _, index := range needed {
			declared := variables[index]
			field := variableField(index, declared.textField())
			switch declared.kind {
			case variableFilter:
				if names[declared.id], err = names.parseFilter(declared, now); err != nil {
					return invalid(field, err.Error())
				}
			case variableQuery:
				returned, err := s.run(ctx, run, field, declared.text, names)
				if err != nil {
					return err
				}
				if names[declared.id], err = declared.name.filled(returned); err != nil {
					return sqlError(field, err)
				}
			}
		}
		result, err = s.run(ctx, run, "query", c.Query, names)
		return err
	})
	if failed := (VariableError{}); errors.As(err, &failed) {
		index := slices.IndexFunc(variables, func(declared variable) bool { return declared.id == failed.ID })
		return SQLResult{}, invalid(variableField(index, variables[index].textField()), failed.Message)
	}
	if err != nil {
		return SQLResult{}, err
	}
	if err := result.display(c.Display); err != nil {
		return SQLResult{}, err
	}
	if err := checkFormats(c.Formats, result.Columns); err != nil {
		return SQLResult{}, err
	}
	year, month, day := now.Date()
	ends := time.Date(year, month, day+1, 0, 0, 0, 0, now.Location())
	if ends.Day() == day { // The clocks skip midnight, so the date ends when they change.
		_, ends = ends.ZoneBounds()
	}
	result.Today, result.TodayEndsAt = today, ends
	return result, nil
}

func requestError(ctx context.Context) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return invalid("query", "request timed out")
	}
	return ctx.Err()
}

// run gives one query its own two seconds.
func (s *Service) run(ctx context.Context, run SQLRun, field string, query string, names SQLNames) (SQLResult, error) {
	deadline := s.clock.Now().Add(2 * time.Second)
	limited, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		if s.clock.WaitUntil(limited, deadline) {
			cancel()
		}
	}()
	result, err := run(limited, query, names)
	if ctx.Err() != nil {
		return SQLResult{}, requestError(ctx)
	}
	if limited.Err() != nil {
		return SQLResult{}, invalid(field, "execution exceeded two seconds")
	}
	return result, sqlError(field, err)
}

// display checks that a result fits its display.
func (r *SQLResult) display(display string) error {
	r.Display = display
	if display != "trend" {
		return nil
	}
	if len(r.Columns) < 2 || r.Columns[0].Type != "date" {
		return invalid("display", "trend needs a DATE first and at least one numeric series")
	}
	for i, col := range r.Columns[1:] {
		if col.Type != "integer" && col.Type != "decimal" {
			return invalid("display", fmt.Sprintf("trend column %d must be integer or decimal", i+2))
		}
	}
	var last time.Time
	for index, row := range r.Rows {
		date, ok := row[0].(values.CivilDate)
		if !ok || index > 0 && !date.Time().After(last) {
			return invalid("display", "trend dates must be non-null and strictly increasing")
		}
		last = date.Time()
	}
	return nil
}
