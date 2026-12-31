package pages

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/mishamsk/mina/internal/services/values"
)

// Measure is what a big number adds up or counts over one filter.
type Measure string

// The measures. Net spend, net income and net flow follow the contribution rule, an amount adds stored USD amounts
// with their stored signs, and a count adds nothing.
const (
	MeasureNetSpend  Measure = "net_spend"
	MeasureNetIncome Measure = "net_income"
	MeasureNetFlow   Measure = "net_flow"
	MeasureCount     Measure = "count"
	MeasureAmount    Measure = "amount"
)

var measures = []Measure{MeasureNetSpend, MeasureNetIncome, MeasureNetFlow, MeasureCount, MeasureAmount}

// MeasureQuery asks one measure of the active records from the first to the last initiated date. Filter is the filter
// variable among Names that picks them, or picks their whole transactions.
type MeasureQuery struct {
	Measure  Measure
	Filter   string
	Names    SQLNames
	From, To values.CivilDate
}

// MeasureTotals is what a measure found. Matched is how many transactions or records the filter picks in the window,
// and Unconverted how many records the measure left out for lack of a stored USD amount. Value is nil for a count and
// when the measure left out all it would have added up.
type MeasureTotals struct {
	Matched     int64
	Unconverted int64
	Value       *values.Decimal
}

// MeasureWindow is a measure's totals with the first and last date they cover.
type MeasureWindow struct {
	From, To values.CivilDate
	MeasureTotals
}

// MeasureFigures is a big number's measure as one read found it. Counts is what its filter picks, transactions or
// records. The window is set in state value only, Baseline is the same window a year earlier when the widget compares,
// and ChangePercent is nil when there is nothing to compare or to compare with.
type MeasureFigures struct {
	Measure       Measure
	Counts        string
	State         FigureState
	Window        *MeasureWindow
	Baseline      *MeasureWindow
	ChangePercent *values.Decimal
}

// measure is a big number's decoded measure over one filter variable.
type measure struct {
	measure  Measure
	filter   string
	from, to measureDate
	compare  bool
}

// measureDate is one end of a window: a date, or the name it is read from.
type measureDate struct {
	name string
	date values.CivilDate
}

var measureFields = []string{"measure", "filter", "from", "to", "compare"}

const comparePreviousYear = "previous_year"

func decodeMeasure(config object, names SQLNames) (measure, error) {
	kind, err := config.text("measure", true)
	if err != nil {
		return measure{}, err
	}
	decoded := measure{measure: Measure(*kind)}
	if !slices.Contains(measures, decoded.measure) {
		return measure{}, invalid(config.field("measure"), "must be "+alternatives(measures))
	}
	filter, err := filterVariable(config, names, true)
	if err != nil {
		return measure{}, err
	}
	decoded.filter = *filter
	if decoded.measure == MeasureAmount && !names[decoded.filter].Filter.Records {
		return measure{}, invalid(config.field("measure"), "amount takes a filter over records")
	}
	if decoded.from, err = decodeMeasureDate(config, "from", names); err != nil {
		return measure{}, err
	}
	if decoded.to, err = decodeMeasureDate(config, "to", names); err != nil {
		return measure{}, err
	}
	compare, err := config.text("compare", false)
	if err != nil {
		return measure{}, err
	}
	if decoded.compare = compare != nil; decoded.compare && *compare != comparePreviousYear {
		return measure{}, invalid(config.field("compare"), "must be "+comparePreviousYear)
	}
	return decoded, nil
}

// filterVariable reads the setting that holds the bare ID of a filter variable.
func filterVariable(config object, names SQLNames, required bool) (*string, error) {
	id, err := config.text("filter", required)
	if err != nil || id == nil {
		return nil, err
	}
	return id, checkFilterVariable(config.field("filter"), *id, names)
}

func checkFilterVariable(field string, id string, names SQLNames) error {
	if names[id].Filter == nil {
		return invalid(field, "must be the ID of a filter variable of the page")
	}
	return nil
}

func decodeMeasureDate(config object, key string, names SQLNames) (measureDate, error) {
	text, err := config.text(key, true)
	if err != nil {
		return measureDate{}, err
	}
	if name := referenceName(*text); name != "" {
		held, err := names.lookup(name, spellReference)
		if err != nil {
			return measureDate{}, invalid(config.field(key), err.Error())
		}
		if held.List || held.Type != ValueDate {
			return measureDate{}, invalid(config.field(key), fmt.Sprintf("names %s, which holds no date", spellReference(name)))
		}
		return measureDate{name: name}, nil
	}
	date, err := values.ParseCivilDate(*text)
	if err != nil {
		return measureDate{}, invalid(config.field(key), "must be a YYYY-MM-DD date or $(name) for one")
	}
	return measureDate{date: date}, nil
}

// names lists the names the measure reads.
func (m measure) names() []string {
	names := []string{m.filter}
	for _, end := range []measureDate{m.from, m.to} {
		if end.name != "" {
			names = append(names, end.name)
		}
	}
	return names
}

// work asks the snapshot for the measure once its names are worked out.
func (m measure) work(ctx context.Context, snapshot SQLSnapshot, read resolved) (MeasureFigures, error) {
	figures := MeasureFigures{Measure: m.measure, Counts: overTransactions, State: FigureFailed}
	if read.names[m.filter].Filter.Records {
		figures.Counts = overRecords
	}
	for _, name := range m.names() {
		if read.causes[variableID(name)] != "" {
			return figures, nil
		}
	}
	from, to := m.from.in(read.names), m.to.in(read.names)
	if from == nil || to == nil {
		figures.State = FigureMissing
		return figures, nil
	}
	figures.State = FigureHasValue
	var err error
	if figures.Window, err = m.window(ctx, snapshot, read.names, *from, *to); err != nil || !m.compare {
		return figures, err
	}
	if figures.Baseline, err = m.window(ctx, snapshot, read.names, yearEarlier(*from), yearEarlier(*to)); err != nil {
		return figures, err
	}
	current, baseline := m.compared(*figures.Window), m.compared(*figures.Baseline)
	if current != nil && baseline != nil && !baseline.IsZero() {
		var change values.Decimal
		if change, err = current.Sub(*baseline); err == nil {
			change, err = change.PercentOf(baseline.Abs())
			figures.ChangePercent = &change
		}
	}
	return figures, err
}

// in is the date an end holds, nil when the figure it reads is missing.
func (d measureDate) in(names SQLNames) *values.CivilDate {
	if d.name == "" {
		return &d.date
	}
	held, _ := names.lookup(d.name, spellReference) // the save checked the name
	if date, ok := held.Value.(values.CivilDate); ok {
		return &date
	}
	return nil
}

func (m measure) window(ctx context.Context, snapshot SQLSnapshot, names SQLNames, from, to values.CivilDate) (*MeasureWindow, error) {
	totals, err := snapshot.Measure(ctx, MeasureQuery{Measure: m.measure, Filter: m.filter, Names: names, From: from, To: to})
	if ctx.Err() != nil {
		return nil, requestError(ctx)
	}
	if m.measure == MeasureCount {
		totals.Value = nil // a count adds nothing up
	}
	return &MeasureWindow{From: from, To: to, MeasureTotals: totals}, err
}

// compared is the figure a comparison sets against another window's.
func (m measure) compared(window MeasureWindow) *values.Decimal {
	if m.measure != MeasureCount {
		return window.Value
	}
	count, err := values.DecimalFromInt64(window.Matched)
	if err != nil {
		return nil
	}
	return &count
}

// yearEarlier is the same day of the year before, and February 28 for February 29.
func yearEarlier(date values.CivilDate) values.CivilDate {
	year, month, day := date.Time().Date()
	if month == time.February && day == 29 {
		day = 28
	}
	return values.CivilDateFromTime(time.Date(year-1, month, day, 0, 0, 0, 0, time.UTC))
}
