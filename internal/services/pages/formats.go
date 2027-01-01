package pages

import (
	"fmt"
	"maps"
	"slices"
)

// Format is how one figure reads. The browser renders it, and ignores one that does not take the figure's type.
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

var formats = []Format{
	FormatUSD, FormatUSDCompact, FormatUSDCompactSigned, FormatPct, FormatPctSigned, FormatNumber,
	FormatDate, FormatMonth, FormatMonthName,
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

// checkFormats refuses a format on a column the query did not return.
func checkFormats(formats map[string]Format, columns []SQLColumn) error {
	for _, name := range slices.Sorted(maps.Keys(formats)) {
		if !slices.ContainsFunc(columns, func(column SQLColumn) bool { return column.Name == name }) {
			return invalid("formats", fmt.Sprintf("the query returned no column %q", name))
		}
	}
	return nil
}
