package pages

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/mishamsk/mina/internal/services/values"
)

const (
	displayTable   = "table"
	displayTrend   = "trend"
	displayBar     = "bar"
	displayCombo   = "combo"
	displayScatter = "scatter"
	displayDonut   = "donut"
)

var displays = []string{displayTable, displayTrend, displayBar, displayCombo, displayScatter, displayDonut}

// displaySettings names the settings each display takes. A display without any takes no chart.
var displaySettings = map[string][]string{
	displayBar:     {"orientation", "stack", "shares", "light"},
	displayCombo:   {"lines", "light"},
	displayScatter: {"x", "y", "size", "series", "name"},
}

const (
	orientationUpright  = "upright"
	orientationSideways = "sideways"
)

// ChartSettings says how a display draws. Column names are those the query returns.
type ChartSettings struct {
	// Orientation is upright when empty.
	Orientation string
	Stack       bool
	// Shares draws each bar of a stack as shares of 100%.
	Shares bool
	// Light names the series that restate the series before them.
	Light []string
	// Lines names the series of a combined display drawn as lines over its bars.
	Lines []string
	// ScatterColumns are the columns a scatter reads.
	ScatterColumns
}

// ScatterColumns says which column of a scatter's row is what. X and Y place its mark and Size scales it; Series gives
// it a color and shape, and Name heads its tooltip. All but X and Y may be empty.
type ScatterColumns struct {
	X, Y, Size, Series, Name string
}

const maxLines = 2

// A donut shows its largest slices and folds the rest into one named foldedSlice.
const (
	maxSlices   = 5
	foldedSlice = "Other"
)

// ChartFigures is what a display adds to its rows so that the browser never sums or divides. A figure is nil when its
// row holds no value, and a share also when its row sums to zero.
type ChartFigures struct {
	// Totals holds the sum of each row of a stack.
	Totals []*values.Decimal
	// Total is the sum of a donut.
	Total *values.Decimal
	// Shares holds for each row the percent each series has of the row, or a donut's slice of the total.
	Shares [][]*values.Decimal
}

func decodeChart(config object) (*ChartSettings, error) {
	chart, ok, err := config.optionalObject("chart")
	if err != nil || !ok {
		return nil, err
	}
	if err := chart.only(slices.Concat(slices.Collect(maps.Values(displaySettings))...)...); err != nil {
		return nil, err
	}
	decoded := &ChartSettings{}
	for _, setting := range []struct {
		key   string
		value *string
	}{
		{"orientation", &decoded.Orientation},
		{"x", &decoded.X}, {"y", &decoded.Y}, {"size", &decoded.Size}, {"series", &decoded.Series}, {"name", &decoded.Name},
	} {
		written, err := chart.text(setting.key, false)
		if err != nil {
			return nil, err
		}
		if written != nil {
			*setting.value = *written
		}
	}
	for _, flag := range []struct {
		key   string
		value *bool
	}{{"stack", &decoded.Stack}, {"shares", &decoded.Shares}} {
		written, err := chart.boolean(flag.key)
		if err != nil {
			return nil, err
		}
		*flag.value = written != nil && *written
	}
	if decoded.Light, _, err = chart.texts("light"); err != nil {
		return nil, err
	}
	if decoded.Lines, _, err = chart.texts("lines"); err != nil {
		return nil, err
	}
	return decoded, nil
}

// validate checks the settings of one display. Whether the names it holds are columns is known only once the query ran.
func (c *ChartSettings) validate(chart object, display string) error {
	taken := displaySettings[display]
	if c != nil && taken == nil {
		return invalid(chart.path, "is not supported by the display "+display)
	}
	if c == nil {
		c = &ChartSettings{}
	}
	for _, setting := range []struct {
		field   string
		written bool
	}{
		{"orientation", c.Orientation != ""}, {"stack", c.Stack}, {"shares", c.Shares},
		{"light", c.Light != nil}, {"lines", c.Lines != nil},
		{"x", c.X != ""}, {"y", c.Y != ""}, {"size", c.Size != ""}, {"series", c.Series != ""}, {"name", c.Name != ""},
	} {
		if setting.written && !slices.Contains(taken, setting.field) {
			return invalid(chart.field(setting.field), "is not supported by the display "+display)
		}
	}
	if display == displayCombo && (len(c.Lines) == 0 || len(c.Lines) > maxLines) {
		return invalid(chart.field("lines"), fmt.Sprintf("combo needs one to %d series to draw as lines", maxLines))
	}
	if display == displayScatter && (c.X == "" || c.Y == "") {
		return invalid(chart.path, "scatter needs the columns for x and y")
	}
	if c.Orientation != "" && c.Orientation != orientationUpright && c.Orientation != orientationSideways {
		return invalid(chart.field("orientation"), "must be upright or sideways")
	}
	if c.Shares && !c.Stack {
		return invalid(chart.field("shares"), "needs stack")
	}
	named := map[string]bool{}
	for _, group := range []struct {
		field string
		names []string
	}{{"lines", c.Lines}, {"light", c.Light}} {
		for index, name := range group.names {
			if named[name] {
				return invalid(fmt.Sprintf("%s[%d]", chart.field(group.field), index), "repeats a series")
			}
			named[name] = true
		}
	}
	return nil
}

func isNumeric(column SQLColumn) bool { return column.Type == "integer" || column.Type == "decimal" }

// arrange checks that the result fits its display and works out the figures the display adds.
func (r *SQLResult) arrange(config SQLConfig) error {
	r.Display = config.Display
	settings := ChartSettings{}
	if config.Chart != nil {
		settings = *config.Chart
	}
	var err error
	switch config.Display {
	case displayTrend:
		return r.checkTrend()
	case displayBar, displayCombo:
		if err := r.checkBars(settings); err != nil {
			return err
		}
		r.Chart, err = r.stackFigures(settings)
	case displayScatter:
		return r.checkScatter(settings.ScatterColumns)
	case displayDonut:
		r.Chart, err = r.donutFigures()
	}
	return err
}

func (r *SQLResult) checkScatter(named ScatterColumns) error {
	for _, setting := range []struct {
		field, name string
		numeric     bool
	}{
		{"x", named.X, true}, {"y", named.Y, true}, {"size", named.Size, true},
		{"series", named.Series, false}, {"name", named.Name, false},
	} {
		if setting.name == "" {
			continue
		}
		index := slices.IndexFunc(r.Columns, func(column SQLColumn) bool { return column.Name == setting.name })
		if index < 0 {
			return displayError("%s names no column %q", setting.field, setting.name)
		}
		if setting.numeric && !isNumeric(r.Columns[index]) {
			return displayError("%s must be integer or decimal, and %q is %s", setting.field, setting.name, r.Columns[index].Type)
		}
	}
	return nil
}

// checkBars checks the axis, the series, the lines and the lighter bars of a display with bars. The database keeps
// column names unique.
func (r *SQLResult) checkBars(settings ChartSettings) error {
	if len(r.Columns) < 2 || r.Columns[0].Type != "text" && r.Columns[0].Type != "integer" {
		return displayError("%s needs a text or integer axis first and at least one numeric series", r.Display)
	}
	for index, column := range r.Columns {
		if index > 0 && !isNumeric(column) {
			return displayError("%s column %d must be integer or decimal", r.Display, index+1)
		}
	}
	var bars []string
	for _, column := range r.Columns[1:] {
		bars = append(bars, column.Name)
	}
	for _, name := range settings.Lines {
		index := slices.Index(bars, name)
		if index < 0 {
			return displayError("lines names no series %q", name)
		}
		bars = slices.Delete(bars, index, index+1)
	}
	if len(bars) == 0 {
		return displayError("%s needs a series left to draw as bars", r.Display)
	}
	for _, name := range settings.Light {
		switch slices.Index(bars, name) {
		case -1:
			return displayError("light names no series %q", name)
		case 0:
			return displayError("light names the first series %q, which has none before it", name)
		}
	}
	return nil
}

// stackFigures works out the totals of a stack and the shares of a bar of shares.
func (r *SQLResult) stackFigures(settings ChartSettings) (*ChartFigures, error) {
	if !settings.Stack {
		return nil, nil
	}
	figures := &ChartFigures{Totals: make([]*values.Decimal, len(r.Rows))}
	if settings.Shares {
		figures.Shares = make([][]*values.Decimal, len(r.Rows))
	}
	for index, row := range r.Rows {
		amounts := make([]*values.Decimal, len(row)-1)
		for series, cell := range row[1:] {
			amount, err := cellDecimal(cell)
			if err != nil {
				return nil, displayError("%s is out of range", r.Columns[series+1].Name)
			}
			if settings.Shares && amount != nil && amount.Sign() < 0 {
				return nil, displayError("shares take no negative value; %q has one", r.Columns[series+1].Name)
			}
			amounts[series] = amount
		}
		total, err := sum(amounts)
		if err != nil {
			return nil, displayError("the total of row %d is out of range", index+1)
		}
		figures.Totals[index] = total
		if settings.Shares {
			if figures.Shares[index], err = shares(amounts, total); err != nil {
				return nil, err
			}
		}
	}
	return figures, nil
}

// donutFigures folds the rows past the largest slices and works out the total and the share of each slice.
func (r *SQLResult) donutFigures() (*ChartFigures, error) {
	if len(r.Columns) != 2 || r.Columns[0].Type != "text" || !isNumeric(r.Columns[1]) {
		return nil, displayError("donut needs a text name and then one numeric amount")
	}
	amounts := make([]*values.Decimal, len(r.Rows))
	for index, row := range r.Rows {
		amount, err := cellDecimal(row[1])
		if err != nil {
			return nil, displayError("%s is out of range", r.Columns[1].Name)
		}
		if amount != nil && amount.Sign() < 0 {
			return nil, displayError("donut takes no negative amount; %q has one", r.Columns[1].Name)
		}
		amounts[index] = amount
	}
	total, err := sum(amounts)
	if err != nil {
		return nil, displayError("the total is out of range")
	}
	if len(r.Rows) > maxSlices {
		if amounts, err = r.foldSlices(amounts); err != nil {
			return nil, err
		}
	}
	percents, err := shares(amounts, total)
	if err != nil {
		return nil, err
	}
	figures := &ChartFigures{Total: total, Shares: make([][]*values.Decimal, len(percents))}
	for index, percent := range percents {
		figures.Shares[index] = []*values.Decimal{percent}
	}
	return figures, nil
}

// foldSlices keeps the largest slices in row order and adds up the others in one last row, together with a row that the
// query already named so. It returns the amounts of the rows it leaves.
func (r *SQLResult) foldSlices(amounts []*values.Decimal) ([]*values.Decimal, error) {
	var kept []int
	for index, row := range r.Rows {
		if row[0] != foldedSlice {
			kept = append(kept, index)
		}
	}
	orZero := func(amount *values.Decimal) values.Decimal {
		if amount == nil {
			return values.Decimal{}
		}
		return *amount
	}
	slices.SortStableFunc(kept, func(a, b int) int { return orZero(amounts[b]).Cmp(orZero(amounts[a])) })
	kept = kept[:min(maxSlices, len(kept))]
	var rows [][]any
	var left, folded []*values.Decimal
	for index, row := range r.Rows {
		if slices.Contains(kept, index) {
			rows, left = append(rows, row), append(left, amounts[index])
		} else {
			folded = append(folded, amounts[index])
		}
	}
	rest, err := sum(folded)
	if err != nil {
		return nil, displayError("the total is out of range")
	}
	other := []any{foldedSlice, nil}
	if rest != nil {
		other[1] = *rest
		if r.Columns[1].Type == "integer" {
			other[1], _, _ = rest.LibraryDecimal().Int64(0)
		}
	}
	r.Rows = append(rows, other)
	return append(left, rest), nil
}

func displayError(message string, args ...any) error {
	return invalid("display", fmt.Sprintf(message, args...))
}

// cellDecimal reads one numeric cell; a NULL is nil.
func cellDecimal(cell any) (*values.Decimal, error) {
	switch cell := cell.(type) {
	case values.Decimal:
		return &cell, nil
	case int64:
		amount, err := values.DecimalFromInt64(cell)
		return &amount, err
	default:
		return nil, nil
	}
}

// sum adds the amounts that are there, or returns nil when none is.
func sum(amounts []*values.Decimal) (*values.Decimal, error) {
	var total *values.Decimal
	for _, amount := range amounts {
		switch {
		case amount == nil:
		case total == nil:
			total = amount
		default:
			added, err := total.Add(*amount)
			if err != nil {
				return nil, err
			}
			total = &added
		}
	}
	return total, nil
}

// shares is each amount's percent of the total.
func shares(amounts []*values.Decimal, total *values.Decimal) ([]*values.Decimal, error) {
	result := make([]*values.Decimal, len(amounts))
	if total == nil || total.IsZero() {
		return result, nil
	}
	for index, amount := range amounts {
		if amount == nil {
			continue
		}
		share, err := amount.PercentOf(*total)
		if err != nil {
			return nil, err
		}
		result[index] = &share
	}
	return result, nil
}

// checkTrend checks that the periods come first and only move forward.
func (r *SQLResult) checkTrend() error {
	if len(r.Columns) < 2 || r.Columns[0].Type != "date" {
		return invalid("display", "trend needs a DATE first and at least one numeric series")
	}
	for i, col := range r.Columns[1:] {
		if !isNumeric(col) {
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
