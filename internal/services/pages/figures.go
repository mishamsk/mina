package pages

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/values"
)

// Figure is one page figure quoted in live text. Text is what stands between its braces, Format is empty when none is
// written, Value is set in state value only, and Variable is the one that failed in state failed only.
type Figure struct {
	Text     string
	Type     ValueType
	Format   Format
	State    FigureState
	Value    any
	Variable string
	name     string
}

// FigureState says whether a figure could be worked out.
type FigureState string

// A missing figure is worked out and has no value: its query returned NULL or no row.
const (
	FigureHasValue FigureState = "value"
	FigureMissing  FigureState = "missing"
	FigureFailed   FigureState = "failed"
)

// Figures is one read of what a widget's text quotes: every figure in order of first appearance, and every variable the
// widget needs that failed by itself. Measure is the big number's own when it has one.
type Figures struct {
	Day
	Figures  []Figure
	Measure  *MeasureFigures
	Failures []Failure
}

// figure is a value, a figure of a query's row or today, written with an optional format after a bar.
var figurePattern = regexp.MustCompile(`^\s*(` + writtenName + `)\s*(?:\|\s*(\S+)\s*)?$`)

// figures reads the {{name}} and {{name | format}} of one live text. It has no escape for {{.
func (names SQLNames) figures(field string, text string) ([]Figure, error) {
	var quoted []Figure
	for {
		_, rest, found := strings.Cut(text, "{{")
		if !found {
			return quoted, nil
		}
		written, after, _ := strings.Cut(rest, "}}")
		match := figurePattern.FindStringSubmatch(written)
		if match == nil || len(written) == len(rest) {
			return nil, invalid(field, "every {{ starts a figure, written {{name}} or {{name | format}}")
		}
		figure := Figure{Text: written, Format: Format(match[2]), name: match[1]}
		held, err := names.lookup(figure.name, spellFigure)
		switch {
		case err != nil:
			return nil, invalid(field, err.Error())
		case held.List || held.Table():
			return nil, invalid(field, fmt.Sprintf("names %s, a list or a filter, where one value goes", spellFigure(figure.name)))
		}
		figure.Type = held.Type
		if figure.Format != "" {
			if err := figure.Format.check(figure.Type); err != nil {
				return nil, invalid(field, fmt.Sprintf("figure %s: %s", spellFigure(figure.name), err))
			}
		}
		quoted, text = append(quoted, figure), after
	}
}

func spellFigure(name string) string { return "{{" + name + "}}" }

// textConfig is a widget whose live texts quote figures, each kept once by what stands between its braces. A big
// number may take its value from a measure instead of a text.
type textConfig struct {
	emptyConfig
	figures []Figure
	measure *measure
}

func (c textConfig) variables() map[string]bool {
	read := map[string]bool{}
	for _, figure := range c.figures {
		read[variableID(figure.name)] = true
	}
	if c.measure != nil {
		for _, name := range c.measure.names() {
			read[variableID(name)] = true
		}
	}
	return read
}

func (c *textConfig) quote(names SQLNames, field string, text string) error {
	quoted, err := names.figures(field, text)
	for _, figure := range quoted {
		if !slices.ContainsFunc(c.figures, func(known Figure) bool { return known.Text == figure.Text }) {
			c.figures = append(c.figures, figure)
		}
	}
	return err
}

const maxCaptions = 3

// decodeStatConfig reads a big number, whose label, value and captions are live text. A measure may give the value
// instead.
func decodeStatConfig(config object, at surroundings) (widgetConfig, error) {
	_, measured := config.values["measure"]
	if _, written := config.values["value"]; written == measured {
		return nil, invalid(config.field("value"), "give either value or measure")
	}
	decoded, texts, fields := textConfig{}, []string{"label", "value"}, []string{"value"}
	if measured {
		texts, fields = texts[:1], measureFields
	}
	if err := config.only(slices.Concat([]string{"label", "captions", "align"}, fields)...); err != nil {
		return nil, err
	}
	if measured {
		measure, err := decodeMeasure(config, at.names)
		if err != nil {
			return nil, err
		}
		decoded.measure = &measure
	}
	for _, key := range texts {
		text, err := config.plainText(key)
		if err != nil {
			return nil, err
		}
		if err := decoded.quote(at.names, config.field(key), text); err != nil {
			return nil, err
		}
	}
	captions, written, err := config.texts("captions")
	if err != nil {
		return nil, err
	}
	if written && (len(captions) == 0 || len(captions) > maxCaptions) {
		return nil, invalid(config.field("captions"), fmt.Sprintf("must hold one to %d lines", maxCaptions))
	}
	for index, caption := range captions {
		field := fmt.Sprintf("%s[%d]", config.field("captions"), index)
		if !isPlainText(caption) {
			return nil, invalid(field, notPlainText)
		}
		if err := decoded.quote(at.names, field, caption); err != nil {
			return nil, err
		}
	}
	align, err := config.text("align", false)
	if err != nil {
		return nil, err
	}
	if align != nil && *align != "left" && *align != "center" {
		return nil, invalid(config.field("align"), "must be left or center")
	}
	return decoded, nil
}

// WidgetFigures reads what the live text of one widget of the stored page quotes. A variable that cannot be worked out
// fails only the figures that need it. Each input, written id=value, replaces a value variable for this read.
func (s *Service) WidgetFigures(ctx context.Context, pageID, widgetID string, inputs []string) (Figures, error) {
	now := s.clock.Now()
	page, err := s.loadStored(ctx, pageID, now)
	if err != nil {
		return Figures{}, err
	}
	if page != nil {
		for index, config := range page.configs {
			if text, ok := config.(textConfig); ok && page.Widgets[index].ID == widgetID {
				return s.readFigures(ctx, now, text, page.variables, inputs)
			}
		}
	}
	return Figures{}, services.NotFound("big number or live text widget not found")
}

func (s *Service) readFigures(ctx context.Context, now time.Time, c textConfig, variables []variable, inputs []string) (Figures, error) {
	names := sqlNames(variables, values.LocalCivilDateFromTime(now))
	if err := names.apply(inputs); err != nil {
		return Figures{}, err
	}
	needs, err := s.needs(ctx, "", c, variables, names)
	if err != nil {
		return Figures{}, err
	}
	result := Figures{Day: dayOf(now), Figures: slices.Clone(c.figures)}
	err = s.resolve(ctx, now, variables, names, needs, true, func(snapshot SQLSnapshot, read resolved) error {
		result.Failures = read.failures
		if c.measure != nil {
			measured, err := c.measure.work(ctx, snapshot, read)
			if err != nil {
				return err
			}
			result.Measure = &measured
		}
		for index := range result.Figures {
			if err := result.Figures[index].fill(read); err != nil {
				return err
			}
		}
		return nil
	})
	return result, err
}

func (f *Figure) fill(read resolved) error {
	if f.Variable = read.causes[variableID(f.name)]; f.Variable != "" {
		f.State = FigureFailed
		return nil
	}
	held, err := read.names.lookup(f.name, spellFigure)
	f.State, f.Value = FigureHasValue, held.Value
	if held.Value == nil {
		f.State = FigureMissing
	}
	return err
}
