package pages

import (
	"fmt"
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

const (
	orientationUpright  = "upright"
	orientationSideways = "sideways"
)

// ChartSettings says how a display draws, which reads only its own settings. Column names are those the query returns.
type ChartSettings struct {
	// Orientation is upright when empty.
	Orientation string
	Stack       bool
	// Shares stacks the bars too and draws each as shares of 100%.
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
// row holds no value, and a share also when its row sums to zero. Shares show parts of a whole, so no negative amount
// has one or counts in the sum they are of.
type ChartFigures struct {
	// Totals holds the sum of each row of a stack.
	Totals []*values.Decimal
	// Total is the sum of a donut.
	Total *values.Decimal
	// Shares holds for each row the percent each series has of the row, or a donut's slice of the total.
	Shares [][]*values.Decimal
	// NotDrawn counts the negative amounts that a chart of shares leaves out.
	NotDrawn int
}

func decodeChart(config object) (*ChartSettings, error) {
	chart, ok, err := config.optionalObject("chart")
	if err != nil || !ok {
		return nil, err
	}
	if err := chart.only("orientation", "stack", "shares", "light", "lines", "x", "y", "size", "series", "name"); err != nil {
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
	if c == nil {
		c = &ChartSettings{}
	}
	switch {
	case display == displayCombo && len(c.Lines) > maxLines:
		return invalid(chart.field("lines"), fmt.Sprintf("combo draws at most %d series as lines", maxLines))
	case display == displayScatter && (c.X == "" || c.Y == ""):
		return invalid(chart.path, "scatter needs the columns for x and y")
	case c.Orientation != "" && c.Orientation != orientationUpright && c.Orientation != orientationSideways:
		return invalid(chart.field("orientation"), "must be upright or sideways")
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
		if err = r.checkSeries(r.Columns); err == nil && r.Columns[0].Type == "date" {
			slices.SortStableFunc(r.Rows, func(a, b []any) int { return dateOf(a[0]).Compare(dateOf(b[0])) })
		}
	case displayBar:
		if err = r.checkBars(nil, settings.Light); err == nil && (settings.Stack || settings.Shares) {
			r.Chart, err = r.stackFigures(settings.Shares)
		}
	case displayCombo:
		err = r.checkBars(settings.Lines, settings.Light)
	case displayScatter:
		err = r.checkScatter(settings.ScatterColumns)
	case displayDonut:
		if err = r.checkSeries(r.Columns[:min(2, len(r.Columns))]); err == nil {
			r.Chart, err = r.donutFigures()
		}
	}
	return err
}

// dateOf is the date a cell holds. A NULL comes before every date.
func dateOf(cell any) time.Time {
	date, _ := cell.(values.CivilDate)
	return date.Time()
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

// checkSeries checks the columns that a display draws: numeric series over the first one.
func (r *SQLResult) checkSeries(columns []SQLColumn) error {
	if len(columns) < 2 {
		return displayError("%s needs a numeric series after its first column", r.Display)
	}
	for index, column := range columns[1:] {
		if !isNumeric(column) {
			return displayError("%s column %d must be integer or decimal", r.Display, index+2)
		}
	}
	return nil
}

// checkBars checks the series and those named as lines or lighter bars.
func (r *SQLResult) checkBars(lines, light []string) error {
	if err := r.checkSeries(r.Columns); err != nil {
		return err
	}
	for _, setting := range []struct {
		field string
		names []string
	}{{"lines", lines}, {"light", light}} {
		for _, name := range setting.names {
			if !slices.ContainsFunc(r.Columns[1:], func(column SQLColumn) bool { return column.Name == name }) {
				return displayError("%s names no series %q", setting.field, name)
			}
		}
	}
	return nil
}

// stackFigures works out the totals of a stack and, for a bar of shares, the shares.
func (r *SQLResult) stackFigures(asShares bool) (*ChartFigures, error) {
	figures := &ChartFigures{Totals: make([]*values.Decimal, len(r.Rows))}
	if asShares {
		figures.Shares = make([][]*values.Decimal, len(r.Rows))
	}
	for index, row := range r.Rows {
		amounts := make([]*values.Decimal, len(row)-1)
		for series, cell := range row[1:] {
			amount, err := cellDecimal(cell)
			if err != nil {
				return nil, err
			}
			if asShares && isNegative(amount) {
				figures.NotDrawn++
				continue
			}
			amounts[series] = amount
		}
		total, err := sum(amounts)
		if err != nil {
			return nil, err
		}
		figures.Totals[index] = total
		if asShares {
			if figures.Shares[index], err = shares(amounts, total); err != nil {
				return nil, err
			}
		}
	}
	return figures, nil
}

// donutFigures folds the rows past the largest slices and works out the total and the share of each slice. Rows with a
// negative amount are no slices and come last.
func (r *SQLResult) donutFigures() (*ChartFigures, error) {
	drawn, negative := [][]any{}, [][]any{}
	var amounts []*values.Decimal
	for _, row := range r.Rows {
		amount, err := cellDecimal(row[1])
		if err != nil {
			return nil, err
		}
		if isNegative(amount) {
			negative = append(negative, row)
			continue
		}
		drawn, amounts = append(drawn, row), append(amounts, amount)
	}
	r.Rows = drawn
	total, err := sum(amounts)
	if err != nil {
		return nil, err
	}
	if len(r.Rows) > maxSlices {
		if amounts, err = r.foldSlices(amounts); err != nil {
			return nil, err
		}
	}
	r.Rows = append(r.Rows, negative...)
	percents, err := shares(append(amounts, make([]*values.Decimal, len(negative))...), total)
	if err != nil {
		return nil, err
	}
	figures := &ChartFigures{Total: total, Shares: make([][]*values.Decimal, len(percents)), NotDrawn: len(negative)}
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
		return nil, err
	}
	other := make([]any, len(r.Columns))
	other[0] = foldedSlice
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

func isNegative(amount *values.Decimal) bool { return amount != nil && amount.Sign() < 0 }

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
