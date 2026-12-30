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
// as bound parameters and tables. CheckSQL returns the names a query uses, tables included.
type SQLRunner interface {
	CheckSQL(context.Context, string, SQLNames) (map[string]bool, error)
	RunSQL(context.Context, string, SQLNames) (SQLResult, error)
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
}

func (SQLConfig) references() []reference { return nil }

func decodeSQLConfig(o object, _ *Scope, _ time.Time) (widgetConfig, error) {
	if err := o.only("query", "display"); err != nil {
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
	c := SQLConfig{Query: *q, Display: *d}
	return c, c.validate(o)
}

func (c SQLConfig) validate(o object) error {
	if strings.TrimSpace(c.Query) == "" || strings.ContainsRune(c.Query, 0) {
		return invalid(o.field("query"), "expected nonblank SQL without NUL")
	}
	if c.Display != "table" && c.Display != "trend" {
		return invalid(o.field("display"), "expected table or trend")
	}
	return nil
}

// SQLColumn describes an ordered report column even for an empty result.
type SQLColumn struct{ Name, Type string }

// SQLResult preserves exact rendered cells and nulls in query order. Today is the date the read used and TodayEndsAt the
// instant the server's date next changes.
type SQLResult struct {
	Display     string
	Columns     []SQLColumn
	Rows        [][]*string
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
	if err := s.checkReferences(ctx, decodedPage{variables: variables}); err != nil {
		return SQLResult{}, err
	}
	return s.read(ctx, now, preview.SQLConfig, variables, preview.Inputs)
}

// read runs one block's SQL with one date throughout.
func (s *Service) read(ctx context.Context, now time.Time, c SQLConfig, variables []variable, inputs []string) (SQLResult, error) {
	today := values.LocalCivilDateFromTime(now)
	names := sqlNames(variables, today)
	if err := names.apply(inputs); err != nil {
		return SQLResult{}, err
	}
	result, err := s.run(ctx, c, names)
	if failed := (VariableError{}); errors.As(err, &failed) {
		index := slices.IndexFunc(variables, func(declared variable) bool { return declared.id == failed.ID })
		return SQLResult{}, invalid(fmt.Sprintf("variables[%d].%s", index, failed.Field), failed.Message)
	}
	if err != nil {
		return SQLResult{}, err
	}
	year, month, day := now.Date()
	result.Today, result.TodayEndsAt = today, time.Date(year, month, day+1, 0, 0, 0, 0, now.Location())
	return result, nil
}

func requestError(ctx context.Context) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return invalid("query", "request timed out")
	}
	return ctx.Err()
}

func (s *Service) run(ctx context.Context, c SQLConfig, names SQLNames) (SQLResult, error) {
	select {
	case s.slot <- struct{}{}:
		defer func() { <-s.slot }()
	case <-ctx.Done():
		return SQLResult{}, requestError(ctx)
	}
	deadline := s.clock.Now().Add(2 * time.Second)
	run, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		if s.clock.WaitUntil(run, deadline) {
			cancel()
		}
	}()
	result, err := s.repo.RunSQL(run, c.Query, names)
	if ctx.Err() != nil {
		return SQLResult{}, requestError(ctx)
	}
	if run.Err() != nil {
		return SQLResult{}, invalid("query", "execution exceeded two seconds")
	}
	if err != nil {
		return SQLResult{}, sqlError("query", err)
	}
	result.Display = c.Display
	if c.Display == "trend" {
		if len(result.Columns) < 2 || result.Columns[0].Type != "date" {
			return SQLResult{}, invalid("display", "trend needs a DATE first and at least one numeric series")
		}
		for i, col := range result.Columns[1:] {
			if col.Type != "integer" && col.Type != "decimal" {
				return SQLResult{}, invalid("display", fmt.Sprintf("trend column %d must be integer or decimal", i+2))
			}
		}
		last := ""
		for _, row := range result.Rows {
			if row[0] == nil || *row[0] <= last {
				return SQLResult{}, invalid("display", "trend dates must be non-null and strictly increasing")
			}
			last = *row[0]
		}
	}
	return result, nil
}
