package pages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mishamsk/mina/internal/services"
)

// SQLRunner parses without binding on save and rechecks before read-only execution.
type SQLRunner interface {
	CheckSQL(context.Context, string) error
	RunSQL(context.Context, string) (SQLResult, error)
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

func decodeSQLConfig(o object, _ *PageScope, _ time.Time) (widgetConfig, error) {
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

// SQLResult preserves exact rendered cells and nulls in query order.
type SQLResult struct {
	Display string
	Columns []SQLColumn
	Rows    [][]*string
}

// SQLData runs only the selected widget from the current stored definition.
func (s *Service) SQLData(ctx context.Context, pageID, widgetID string) (SQLResult, error) {
	record, err := s.Get(ctx, pageID, false)
	if err != nil {
		return SQLResult{}, err
	}
	if record.Source != SourceDefault {
		for _, w := range record.Definition.Widgets {
			if w.ID == widgetID && w.Kind == "sql" {
				var c SQLConfig
				if err := json.Unmarshal(w.Config, &c); err != nil {
					return SQLResult{}, err
				}
				return s.run(ctx, c)
			}
		}
	}
	return SQLResult{}, services.NotFound("SQL widget not found")
}

// PreviewSQL validates and runs an unsaved widget in the shared report slot.
func (s *Service) PreviewSQL(ctx context.Context, c SQLConfig) (SQLResult, error) {
	if err := c.validate(object{}); err != nil {
		return SQLResult{}, err
	}
	return s.run(ctx, c)
}

func requestError(ctx context.Context) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return invalid("query", "request timed out")
	}
	return ctx.Err()
}

func (s *Service) run(ctx context.Context, c SQLConfig) (SQLResult, error) {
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
	result, err := s.repo.RunSQL(run, c.Query)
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
