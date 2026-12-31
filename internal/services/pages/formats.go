package pages

import (
	"fmt"
	"maps"
	"slices"
)

// Format is how one figure reads. The browser renders it; the service only checks that it takes the figure's type.
type Format string

// The formats of the API contract. A percent format takes a value already in percent.
const (
	FormatUSD              Format = "usd"
	FormatUSDCompact       Format = "usd_compact"
	FormatUSDCompactSigned Format = "usd_compact_signed"
	FormatPct              Format = "pct"
	FormatPctSigned        Format = "pct_signed"
	FormatNumber           Format = "number"
	FormatDate             Format = "date"
	FormatMonth            Format = "month"
	FormatMonthName        Format = "month_name"
)

var (
	numberFormats = []Format{FormatUSD, FormatUSDCompact, FormatUSDCompactSigned, FormatPct, FormatPctSigned, FormatNumber}
	dateFormats   = []Format{FormatDate, FormatMonth, FormatMonthName}
	formats       = slices.Concat(numberFormats, dateFormats)
)

// check says why a figure of a type cannot read as the format, or nothing when it can.
func (f Format) check(typ ValueType) error {
	var taken []Format
	switch typ {
	case ValueInteger, ValueDecimal:
		taken = numberFormats
	case ValueDate:
		taken = dateFormats
	}
	if slices.Contains(taken, f) {
		return nil
	}
	if taken == nil {
		return fmt.Errorf("%s takes no format", typ)
	}
	return fmt.Errorf("%s takes the format %s, not %q", typ, alternatives(taken), f)
}

// decodeFormats reads the optional formats of a SQL widget's columns.
func decodeFormats(config object) (map[string]Format, error) {
	written, ok, err := config.optionalObject("formats")
	if err != nil || !ok {
		return nil, err
	}
	decoded := make(map[string]Format, len(written.values))
	for _, column := range slices.Sorted(maps.Keys(written.values)) {
		text, err := written.text(column, true)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(formats, Format(*text)) {
			return nil, invalid(written.field(column), "must be "+alternatives(formats))
		}
		decoded[column] = Format(*text)
	}
	return decoded, nil
}

// checkFormats refuses a format on a column the query did not return or whose type it does not take.
func checkFormats(formats map[string]Format, columns []SQLColumn) error {
	for _, name := range slices.Sorted(maps.Keys(formats)) {
		index := slices.IndexFunc(columns, func(column SQLColumn) bool { return column.Name == name })
		if index < 0 {
			return invalid("formats", fmt.Sprintf("the query returned no column %q", name))
		}
		if err := formats[name].check(ValueType(columns[index].Type)); err != nil {
			return invalid("formats", fmt.Sprintf("column %q: %s", name, err))
		}
	}
	return nil
}
