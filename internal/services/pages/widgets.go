package pages

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mishamsk/mina/internal/services/dataaggregates"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

const maxPreviewLimit = 8

// widgetKind decodes one kind's closed configuration on a page.
type widgetKind struct {
	decode func(config object, pageID string, now time.Time) (widgetConfig, error)
}

// widgetConfig is a decoded configuration; references lists the stored entities it names.
type widgetConfig interface {
	references() []reference
}

// widgetKinds is every supported kind. Adding a kind extends it, the placement rules and the REST schema; stored
// layouts and the table stay unchanged.
var widgetKinds = map[string]widgetKind{
	"sql":          {decode: decodeSQLConfig},
	"balances":     {decode: decodeEmptyConfig},
	"flow_report":  {decode: decodeFlowReportConfig},
	"month_pulse":  {decode: decodeEmptyConfig},
	"transactions": {decode: decodeTransactionsConfig},
}

type emptyConfig struct{}

func (emptyConfig) references() []reference { return nil }

func decodeEmptyConfig(config object, _ string, _ time.Time) (widgetConfig, error) {
	return emptyConfig{}, config.only()
}

// flowReportConfig is a stored Household flow report request.
type flowReportConfig struct {
	anchor       *values.CivilDate
	contributors []reference
}

func decodeFlowReportConfig(config object, _ string, _ time.Time) (widgetConfig, error) {
	if err := config.only("breakdown", "grain", "period_count", "anchor_date", "named_series_count",
		"excluded_contributor_id", "trend", "inflation_adjustment", "inflation_base_period"); err != nil {
		return nil, err
	}
	var input dataaggregates.ReportConfigurationInput
	breakdown, err := config.text("breakdown", false)
	if err != nil {
		return nil, err
	}
	if breakdown != nil {
		input.BreakdownDimension = new(dataaggregates.BreakdownDimension(*breakdown))
	}
	grain, err := config.text("grain", false)
	if err != nil {
		return nil, err
	}
	if grain != nil {
		input.Grain = new(dataaggregates.Grain(*grain))
	}
	if input.PeriodCount, err = config.integer("period_count", false); err != nil {
		return nil, err
	}
	anchor, err := config.text("anchor_date", false)
	if err != nil {
		return nil, err
	}
	if anchor != nil {
		date, err := values.ParseCivilDate(*anchor)
		if err != nil {
			return nil, invalid(config.field("anchor_date"), "must be a date in YYYY-MM-DD form")
		}
		input.AnchorDate = &date
	}
	if input.NamedSeriesCount, err = config.integer("named_series_count", false); err != nil {
		return nil, err
	}
	if input.ExcludedContributorIDs, _, err = config.texts("excluded_contributor_id"); err != nil {
		return nil, err
	}
	trend, err := config.text("trend", false)
	if err != nil {
		return nil, err
	}
	if trend != nil {
		input.Trend = new(dataaggregates.Trend(*trend))
	}
	adjustment, err := config.text("inflation_adjustment", false)
	if err != nil {
		return nil, err
	}
	if adjustment != nil {
		input.InflationAdjustment = new(dataaggregates.InflationAdjustment(*adjustment))
	}
	if input.InflationBasePeriod, err = config.text("inflation_base_period", false); err != nil {
		return nil, err
	}
	resolved, err := dataaggregates.CheckConfiguration(dataaggregates.Scope{EntityKind: dataaggregates.EntityKindHousehold}, input)
	var fieldErr *dataaggregates.FieldError
	if errors.As(err, &fieldErr) {
		return nil, invalid(config.field(fieldErr.Field), fieldErr.Err.Message)
	}
	if err != nil {
		return nil, err
	}
	decoded := flowReportConfig{anchor: input.AnchorDate}
	kind := referenceCategory
	if resolved.BreakdownDimension == dataaggregates.BreakdownDimensionAccounts {
		kind = referenceAccount
	}
	for index, identity := range input.ExcludedContributorIDs {
		if identity == "other" {
			continue
		}
		field := fmt.Sprintf("excluded_contributor_id[%d]", index)
		text, ok := strings.CutPrefix(identity, string(kind)+":")
		id, err := strconv.ParseInt(text, 10, 64)
		if !ok || err != nil || id < 1 || strconv.FormatInt(id, 10) != text {
			return nil, invalid(config.field(field), fmt.Sprintf("must be other or a %s contributor identity", kind))
		}
		decoded.contributors = append(decoded.contributors, reference{field: field, kind: kind, id: id})
	}
	return decoded, nil
}

func (c flowReportConfig) references() []reference {
	return c.contributors
}

// checkSavedAnchor rejects a future anchor when the configuration is saved.
func (c flowReportConfig) checkSavedAnchor(today values.CivilDate) error {
	if c.anchor == nil {
		return nil
	}
	return dataaggregates.CheckAnchorDate(*c.anchor, today)
}

// transactionsPreviewConfig is the compact read-only list of the newest matching lines.
type transactionsPreviewConfig struct {
	expression transactions.FilterExpression
}

func decodeTransactionsConfig(config object, _ string, now time.Time) (widgetConfig, error) {
	form, err := config.text("form", true)
	if err != nil {
		return nil, err
	}
	if *form != "preview" {
		return nil, invalid(config.field("form"), "must be preview")
	}
	if err := config.only("form", "limit", "filter"); err != nil {
		return nil, err
	}
	limit, err := config.integer("limit", true)
	if err != nil {
		return nil, err
	}
	if *limit < 1 || *limit > maxPreviewLimit {
		return nil, invalid(config.field("limit"), fmt.Sprintf("must be between 1 and %d", maxPreviewLimit))
	}
	filter, err := config.text("filter", false)
	if err != nil || filter == nil {
		return transactionsPreviewConfig{}, err
	}
	expression, err := transactions.ParseFilter(*filter, now)
	if err != nil {
		return nil, invalid(config.field("filter"), err.Error())
	}
	return transactionsPreviewConfig{expression: expression}, nil
}

func (c transactionsPreviewConfig) references() []reference {
	if c.expression == nil {
		return nil
	}
	return filterReferences("filter", c.expression, false)
}

// dashboardKinds may appear in any combination on Overview and custom pages.
var dashboardKinds = []string{"balances", "flow_report", "month_pulse", "transactions", "sql"}

// checkPlacement applies the page's composition rule. Overview and custom pages take any combination of the
// dashboard kinds; transactions there are compact previews, which their configuration already requires.
func checkPlacement(page decodedPage) error {
	for index, widget := range page.Widgets {
		if !slices.Contains(dashboardKinds, widget.Kind) {
			return invalid(fmt.Sprintf("widgets[%d].kind", index), fmt.Sprintf("%s is not allowed on page %q", widget.Kind, page.ID))
		}
	}
	return nil
}
