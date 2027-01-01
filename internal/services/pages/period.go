package pages

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/mishamsk/mina/internal/services/dataaggregates"
	"github.com/mishamsk/mina/internal/services/values"
)

// periodFields are a flow report's own window, which a period variable holds under the same names.
var periodFields = []string{"grain", "period_count", "anchor_date"}

// window is a run of calendar months or years that the flow report's rules admit. Without an anchor its last period is
// the one that holds today.
type window struct {
	grain  dataaggregates.Grain
	count  int
	anchor *values.CivilDate
}

// decodeWindow reads the window fields of a report request.
func decodeWindow(fields object, input *dataaggregates.ReportConfigurationInput) error {
	grain, err := fields.text("grain", false)
	if err != nil {
		return err
	}
	if grain != nil {
		input.Grain = new(dataaggregates.Grain(*grain))
	}
	if input.PeriodCount, err = fields.integer("period_count", false); err != nil {
		return err
	}
	anchor, err := fields.text("anchor_date", false)
	if err != nil || anchor == nil {
		return err
	}
	date, err := values.ParseCivilDate(*anchor)
	if err != nil {
		return invalid(fields.field("anchor_date"), "must be a date in YYYY-MM-DD form")
	}
	input.AnchorDate = &date
	return nil
}

// checkWindow fills in what a window leaves out. Whether its anchor date is in the future depends on the day, so
// checkAnchor tells.
func checkWindow(input dataaggregates.ReportConfigurationInput) (window, error) {
	resolved, err := dataaggregates.CheckConfiguration(dataaggregates.Scope{EntityKind: dataaggregates.EntityKindHousehold}, input)
	return window{grain: resolved.Grain, count: resolved.PeriodCount, anchor: input.AnchorDate}, err
}

// checkAnchor refuses an anchor date after today.
func checkAnchor(anchor *values.CivilDate, today values.CivilDate) error {
	if anchor == nil {
		return nil
	}
	return dataaggregates.CheckAnchorDate(*anchor, today)
}

// checkSavedPeriods refuses a period whose anchor date is in the future. A stored page is read without this check.
func checkSavedPeriods(variables []variable, today values.CivilDate) error {
	for index, declared := range variables {
		if err := checkAnchor(declared.window.anchor, today); err != nil {
			return invalid(variableField(index, "anchor_date"), err.Error())
		}
	}
	return nil
}

func decodePeriodVariable(fields object) (variable, error) {
	var input dataaggregates.ReportConfigurationInput
	if err := decodeWindow(fields, &input); err != nil {
		return variable{}, err
	}
	decoded, err := checkWindow(input)
	return variable{window: decoded}, atField(fields, err)
}

// atField puts what the flow report's rules refuse on its field.
func atField(fields object, err error) error {
	if refused := (*dataaggregates.FieldError)(nil); errors.As(err, &refused) {
		return invalid(fields.field(refused.Field), refused.Err.Message)
	}
	return err
}

// parseWindow reads the window a session input gives.
func parseWindow(text string, today values.CivilDate) (window, error) {
	malformed := errors.New("must be written <grain>:<period_count> or <grain>:<period_count>:<anchor_date>")
	parts := strings.Split(text, ":")
	if len(parts) != 2 && len(parts) != 3 {
		return window{}, malformed
	}
	count, err := strconv.Atoi(parts[1])
	if err != nil {
		return window{}, malformed
	}
	input := dataaggregates.ReportConfigurationInput{Grain: new(dataaggregates.Grain(parts[0])), PeriodCount: &count}
	if len(parts) == 3 {
		date, err := values.ParseCivilDate(parts[2])
		if err != nil {
			return window{}, malformed
		}
		input.AnchorDate = &date
	}
	parsed, err := checkWindow(input)
	if err == nil {
		err = checkAnchor(parsed.anchor, today)
	}
	if err != nil {
		err = fmt.Errorf("cannot take this window: %w", err)
	}
	return parsed, err
}

// name is what a period's name holds on one day.
func (w window) name(today values.CivilDate) SQLName {
	end := today
	if w.anchor != nil {
		end = *w.anchor
	}
	first, last := dataaggregates.WindowDays(w.grain, w.count, end)
	return SQLName{Period: true, Row: []SQLFigure{
		{Name: "first_day", Type: ValueDate, Value: first},
		{Name: "grain", Type: ValueText, Value: string(w.grain)},
		{Name: "last_day", Type: ValueDate, Value: last},
	}}
}
