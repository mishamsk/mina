package pages

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/accounts"
	"github.com/mishamsk/mina/internal/services/categories"
	"github.com/mishamsk/mina/internal/services/dataaggregates"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

const maxPreviewLimit = 8

// widgetKind describes a kind or one of its forms. A kind with forms delegates to the row named by config.form.
type widgetKind struct {
	forms      map[string]*widgetKind
	decode     func(config object, at surroundings) (widgetConfig, error)
	takes      []string // optional envelope fields
	editor     bool
	create     bool // offers the create command to header actions
	needsScope bool
	readOnly   bool   // takes config.read_only
	label      string // form-specific name for messages, otherwise the kind name
	// inherits lists the entity kinds the kind takes only when it follows the page, beside binds.
	inherits []string
	// binds lists the entity kinds the kind takes from any binding: the shell, a fixed entity or a URL input.
	binds []string
	// fixedHint says how the kind fixes a selection when it rejects a fixed scope.
	fixedHint string
	// providesPeriod marks a window that reads.period may name.
	providesPeriod bool
}

// controlsKind is where a table that names it draws its search and filter row; it holds no state of its own.
const controlsKind = "controls"

// groupKind is a card that holds the widgets naming it in their group field.
const groupKind = "group"

// surroundings is what a widget's configuration may depend on: the scope its binding resolves to, the page's names and
// the time relative filter dates resolve against.
type surroundings struct {
	scope *Scope
	names SQLNames
	now   time.Time
}

// widgetConfig is a decoded configuration; references lists the stored entities it names and variables the page
// variables, by ID.
type widgetConfig interface {
	references() []reference
	variables() map[string]bool
}

var (
	transactionBindings = []string{entityAccount, entityCategory, entityTag, entityMember}
	headingFields       = []string{"title", "show_header"}
	groupedFields       = slices.Concat(headingFields, []string{"group"})
	tableFields         = slices.Concat(headingFields, []string{"fill", "controls"})
)

// widgetKinds lists every supported kind and is the only statement of what each takes.
var widgetKinds = map[string]*widgetKind{
	"account_list":   {decode: decodeAccountListConfig, takes: tableFields, editor: true, create: true, readOnly: true},
	"category_list":  {decode: decodeCategoryListConfig, takes: tableFields, editor: true, create: true, readOnly: true},
	"member_list":    {decode: decodeVisibleListConfig, takes: tableFields, editor: true, create: true, readOnly: true},
	"recurring_list": {decode: decodeSearchListConfig, takes: tableFields, editor: true, create: true, readOnly: true},
	"tag_list":       {decode: decodeVisibleListConfig, takes: tableFields, editor: true, create: true, readOnly: true},
	"template_list":  {decode: decodeSearchListConfig, takes: tableFields, editor: true, create: true, readOnly: true},
	"transactions": {
		forms: map[string]*widgetKind{
			"full": {
				decode: decodePagedTransactionsConfig, takes: tableFields, label: "a full transactions browser",
				editor: true, binds: transactionBindings,
			},
			"browse": {
				decode: decodePagedTransactionsConfig, takes: slices.Concat(tableFields, []string{"reads"}), label: "a transactions browse table",
				binds: transactionBindings,
			},
			"preview": {
				decode: decodeTransactionsPreviewConfig, takes: headingFields, label: "a transactions preview",
				binds: transactionBindings,
			},
		},
	},
	"account_register": {
		decode: decodeEmptyConfig, takes: slices.Concat(headingFields, []string{"fill"}),
		binds: []string{entityAccount}, needsScope: true, readOnly: true,
	},
	"account_summary": {
		decode: decodeEmptyConfig, takes: headingFields,
		binds: []string{entityAccount}, needsScope: true, readOnly: true,
	},
	controlsKind:     {decode: decodeEmptyConfig, takes: slices.Concat(headingFields, []string{"area"})},
	"period_control": {decode: decodePeriodConfig, takes: slices.Concat(headingFields, []string{"area"}), providesPeriod: true},
	"divider":        {decode: decodeEmptyConfig},
	groupKind:        {decode: decodeGroupConfig, takes: headingFields},
	"flow_report": {
		decode: decodeFlowReportConfig, takes: slices.Concat(headingFields, []string{"reads"}),
		inherits:  []string{entityCategory, entityTag},
		fixedHint: "fix its selection with its include and exclude Category and Tag selectors",
	},
	"balances":    {decode: decodeEmptyConfig, takes: headingFields},
	"markdown":    {decode: decodeMarkdownConfig, takes: groupedFields},
	"month_pulse": {decode: decodeEmptyConfig, takes: headingFields},
	"sql":         {decode: decodeSQLConfig, takes: groupedFields},
	"stat":        {decode: decodeStatConfig, takes: groupedFields},
}

type emptyConfig struct{}

func (emptyConfig) references() []reference { return nil }

func (emptyConfig) variables() map[string]bool { return nil }

func decodeEmptyConfig(config object, _ surroundings) (widgetConfig, error) {
	return emptyConfig{}, config.only()
}

// decodeGroupConfig reads split, the shares of a group's columns.
func decodeGroupConfig(config object, _ surroundings) (widgetConfig, error) {
	if err := config.only("split"); err != nil {
		return nil, err
	}
	if _, written := config.values["split"]; !written {
		return emptyConfig{}, nil
	}
	columns, err := config.array("split")
	if err != nil {
		return nil, err
	}
	if len(columns) < 2 || len(columns) > 4 {
		return nil, invalid(config.field("split"), "must hold two to four columns")
	}
	for index, column := range columns {
		number, _ := column.(json.Number)
		if share, err := number.Int64(); err != nil || share < 1 {
			return nil, invalid(config.field(fmt.Sprintf("split[%d]", index)), "must be a positive integer")
		}
	}
	return emptyConfig{}, nil
}

// decodeMarkdownConfig keeps the household's Markdown text exactly as written; the browser owns rendering it safely.
// Only live text quotes figures: without live, {{ is written text.
func decodeMarkdownConfig(config object, at surroundings) (widgetConfig, error) {
	if err := config.only("text", "live"); err != nil {
		return nil, err
	}
	text, err := config.text("text", true)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(*text) == "" {
		return nil, invalid(config.field("text"), "must be nonblank Markdown text")
	}
	live, err := config.boolean("live")
	if err != nil {
		return nil, err
	}
	if live == nil || !*live {
		return emptyConfig{}, nil
	}
	decoded := textConfig{}
	err = decoded.quote(at.names, config.field("text"), *text)
	return decoded, err
}

var periodFields = []string{"grain", "period_count", "anchor_date"}

// A control stores just the window of a report request, including its save-only anchor check.
func decodePeriodConfig(config object, at surroundings) (widgetConfig, error) {
	if err := config.only(periodFields...); err != nil {
		return nil, err
	}
	return decodeFlowReportConfig(config, at)
}

// flowReportConfig is a stored flow report request for the household, narrowed by a filter variable when it names one,
// or, when inherited, for the page scope's entity.
type flowReportConfig struct {
	anchor *values.CivilDate
	refs   []reference
	filter string
}

func (c flowReportConfig) variables() map[string]bool { return map[string]bool{c.filter: true} }

func decodeFlowReportConfig(config object, at surroundings) (widgetConfig, error) {
	keys := slices.Concat(periodFields, []string{"breakdown", "named_series_count",
		"excluded_contributor_id", "trend", "inflation_adjustment", "inflation_base_period"})
	var input dataaggregates.ReportConfigurationInput
	decoded := flowReportConfig{}
	if at.scope == nil {
		keys = append(keys, "economic_intent", "include_category_id", "include_category_path", "exclude_category_id", "exclude_category_path", "include_tag_id", "include_tag_path", "exclude_tag_id", "exclude_tag_path", "filter")
		if err := decoded.decodeSelection(config, at.names, &input.Selection); err != nil {
			return nil, err
		}
	}
	if err := config.only(keys...); err != nil {
		return nil, err
	}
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
	reportScope := dataaggregates.Scope{EntityKind: dataaggregates.EntityKindHousehold}
	if at.scope != nil {
		reportScope = dataaggregates.Scope{EntityKind: dataaggregates.EntityKind(at.scope.EntityKind), ScopeKind: dataaggregates.ScopeKind(at.scope.ScopeKind)}
	}
	resolved, err := dataaggregates.CheckConfiguration(reportScope, input)
	var fieldErr *dataaggregates.FieldError
	if errors.As(err, &fieldErr) {
		return nil, invalid(config.field(fieldErr.Field), fieldErr.Err.Message)
	}
	if err != nil {
		return nil, err
	}
	decoded.anchor = input.AnchorDate
	kind := referenceCategory
	if resolved.BreakdownDimension == dataaggregates.BreakdownDimensionAccounts {
		kind = referenceAccount
	}
	// A Category group report names each child category by its full path, a group path plus at least one child segment;
	// the shared template is valid while any active category lies at or under that path.
	childPaths := kind == referenceCategory && at.scope != nil && at.scope.EntityKind == entityCategory && at.scope.ScopeKind == scopeGroup
	for index, identity := range input.ExcludedContributorIDs {
		if identity == "other" {
			continue
		}
		field := fmt.Sprintf("excluded_contributor_id[%d]", index)
		text, ok := strings.CutPrefix(identity, string(kind)+":")
		if parent := input.Selection.CategoryParent(); ok && kind == referenceCategory && parent != "" && services.SearchFQNInScope(text, &parent) && services.ValidateFQN(text) == nil {
			decoded.refs = append(decoded.refs, reference{place: place{field: field}, kind: kind, name: text, scoped: true})
			continue
		}
		if childPaths {
			if !ok || !strings.Contains(text, ":") || slices.Contains(strings.Split(text, ":"), "") {
				return nil, invalid(config.field(field), "must be other or a category:<group path>:<child> contributor identity")
			}
			decoded.refs = append(decoded.refs, reference{place: place{field: field}, kind: kind, name: text, scoped: true})
			continue
		}
		id, err := strconv.ParseInt(text, 10, 64)
		if !ok || err != nil || id < 1 || strconv.FormatInt(id, 10) != text {
			return nil, invalid(config.field(field), fmt.Sprintf("must be other or a %s contributor identity", kind))
		}
		decoded.refs = append(decoded.refs, reference{place: place{field: field}, kind: kind, id: id})
	}
	return decoded, nil
}

func (c *flowReportConfig) decodeSelection(config object, names SQLNames, input *dataaggregates.SelectionInput) error {
	filter, err := filterVariable(config, names, false)
	if err != nil {
		return err
	}
	if filter != nil {
		if names[*filter].Filter.Records {
			return invalid(config.field("filter"), "must be a filter over transactions")
		}
		c.filter, input.Filter = *filter, *filter
	}
	intent, err := config.text("economic_intent", false)
	if err != nil {
		return err
	}
	if intent != nil {
		input.EconomicIntent = new(categories.CategoryEconomicIntent(*intent))
		if !categories.ValidCategoryEconomicIntent(*input.EconomicIntent) {
			return invalid(config.field("economic_intent"), "must be expense or income")
		}
	}
	for _, group := range []struct {
		prefix string
		kind   referenceKind
		terms  *dataaggregates.Terms
	}{
		{"include_category", referenceCategory, &input.IncludeCategories},
		{"exclude_category", referenceCategory, &input.ExcludeCategories},
		{"include_tag", referenceTag, &input.IncludeTags},
		{"exclude_tag", referenceTag, &input.ExcludeTags},
	} {
		for _, suffix := range []string{"_id", "_path"} {
			key := group.prefix + suffix
			if _, ok := config.values[key]; !ok {
				continue
			}
			items, err := config.array(key)
			if err != nil {
				return err
			}
			if len(items) == 0 {
				return invalid(config.field(key), "must not be empty")
			}
			for i, item := range items {
				field := fmt.Sprintf("%s[%d]", key, i)
				ref := reference{place: place{field: field}, kind: group.kind}
				if suffix == "_id" {
					number, ok := item.(json.Number)
					id, err := number.Int64()
					if !ok || err != nil || id <= 0 {
						return invalid(config.field(field), "must be a positive integer")
					}
					if slices.Contains(group.terms.IDs, id) {
						return invalid(config.field(field), "must be unique")
					}
					group.terms.IDs = append(group.terms.IDs, id)
					ref.id = id
				} else {
					path, ok := item.(string)
					if !ok || services.ValidateFQN(path) != nil {
						return invalid(config.field(field), "must be a valid path")
					}
					if slices.Contains(group.terms.Paths, path) {
						return invalid(config.field(field), "must be unique")
					}
					group.terms.Paths = append(group.terms.Paths, path)
					ref.name, ref.scoped = path, true
				}
				c.refs = append(c.refs, ref)
			}
		}
	}
	return nil
}

func (c flowReportConfig) references() []reference {
	return c.refs
}

// checkSavedAnchor rejects a future anchor when the configuration is saved.
func (c flowReportConfig) checkSavedAnchor(today values.CivilDate) error {
	if c.anchor == nil {
		return nil
	}
	return dataaggregates.CheckAnchorDate(*c.anchor, today)
}

// transactionFilterConfig is a list whose filter is an expression, or the ID of a filter variable.
type transactionFilterConfig struct {
	emptyConfig
	expression transactions.FilterExpression
	variable   string
}

func (c transactionFilterConfig) variables() map[string]bool {
	if c.variable != "" {
		return map[string]bool{c.variable: true}
	}
	return filterVariables(c.expression)
}

func decodeTransactionsPreviewConfig(config object, at surroundings) (widgetConfig, error) {
	if err := config.only("form", "limit", "filter", "style"); err != nil {
		return nil, err
	}
	limit, err := config.integer("limit", true)
	if err != nil {
		return nil, err
	}
	if *limit < 1 || *limit > maxPreviewLimit {
		return nil, invalid(config.field("limit"), fmt.Sprintf("must be between 1 and %d", maxPreviewLimit))
	}
	style, err := config.text("style", false)
	if err != nil {
		return nil, err
	}
	if style != nil && *style != "compact" && *style != "table" {
		return nil, invalid(config.field("style"), "must be compact or table")
	}
	return decodeTransactionFilter(config, at)
}

// decodeTransactionFilter reads a list's filter: a filter variable over transactions written $(id) alone, or an
// expression that may read the page's names.
func decodeTransactionFilter(config object, at surroundings) (widgetConfig, error) {
	filter, err := config.text("filter", false)
	if err != nil || filter == nil {
		return transactionFilterConfig{}, err
	}
	id := referenceName(*filter)
	if id == "" {
		expression, err := at.names.parseFilter(*filter, at.now)
		if err != nil {
			return nil, invalid(config.field("filter"), err.Error())
		}
		return transactionFilterConfig{expression: expression}, nil
	}
	held, err := at.names.lookup(id, spellReference)
	switch {
	case err != nil:
		return nil, invalid(config.field("filter"), err.Error())
	case held.Filter == nil:
		return nil, invalid(config.field("filter"), fmt.Sprintf("names %s, which is not a filter", *filter))
	case held.Filter.Records:
		return nil, invalid(config.field("filter"), fmt.Sprintf("names %s, a filter over records; a list takes one over transactions", *filter))
	}
	return transactionFilterConfig{variable: id}, nil
}

func decodeAccountListConfig(config object, _ surroundings) (widgetConfig, error) {
	if err := config.only("account_type", "include_hidden", "hide_zero_balances", "q"); err != nil {
		return nil, err
	}
	types, _, err := config.texts("account_type")
	if err != nil {
		return nil, err
	}
	for index, accountType := range types {
		if !accounts.ValidAccountType(accounts.AccountType(accountType)) {
			return nil, invalid(fmt.Sprintf("%s[%d]", config.field("account_type"), index), "must be owned, party, flow or system")
		}
	}
	return emptyConfig{}, config.flagsAndSearch("include_hidden", "hide_zero_balances")
}

func decodeCategoryListConfig(config object, _ surroundings) (widgetConfig, error) {
	if err := config.only("q", "include_hidden", "economic_intent"); err != nil {
		return nil, err
	}
	intent, err := config.text("economic_intent", false)
	if err != nil {
		return nil, err
	}
	if intent != nil && !categories.ValidCategoryEconomicIntent(categories.CategoryEconomicIntent(*intent)) {
		return nil, invalid(config.field("economic_intent"), "must be expense or income")
	}
	return emptyConfig{}, config.flagsAndSearch("include_hidden")
}

// decodeVisibleListConfig decodes the Tags and Members lists.
func decodeVisibleListConfig(config object, _ surroundings) (widgetConfig, error) {
	if err := config.only("q", "include_hidden"); err != nil {
		return nil, err
	}
	return emptyConfig{}, config.flagsAndSearch("include_hidden")
}

// decodeSearchListConfig decodes the Templates and Recurring lists.
func decodeSearchListConfig(config object, _ surroundings) (widgetConfig, error) {
	if err := config.only("q"); err != nil {
		return nil, err
	}
	return emptyConfig{}, config.flagsAndSearch()
}

// flagsAndSearch checks the optional boolean properties named and the optional q search text.
func (o object) flagsAndSearch(flags ...string) error {
	for _, key := range flags {
		if _, err := o.boolean(key); err != nil {
			return err
		}
	}
	_, err := o.text("q", false)
	return err
}

func decodePagedTransactionsConfig(config object, at surroundings) (widgetConfig, error) {
	if err := config.only("form", "filter", "transaction_class", "search", "sort", "sort_dir"); err != nil {
		return nil, err
	}
	classes, _, err := config.texts("transaction_class")
	if err != nil {
		return nil, err
	}
	for index, class := range classes {
		if !transactions.ValidTransactionClass(transactions.TransactionClass(class)) {
			return nil, invalid(fmt.Sprintf("%s[%d]", config.field("transaction_class"), index),
				"must be spend, income, refund, clawback, transfer, currency_exchange, adjustment or mixed")
		}
	}
	if _, err := config.text("search", false); err != nil {
		return nil, err
	}
	sort, err := config.text("sort", false)
	if err != nil {
		return nil, err
	}
	if sort != nil {
		switch services.SortKey(*sort) {
		case services.SortKeyInitiatedDate, services.SortKeyCreatedAt, services.SortKeyUpdatedAt:
		default:
			return nil, invalid(config.field("sort"), "must be initiated_date, created_at or updated_at")
		}
	}
	direction, err := config.text("sort_dir", false)
	if err != nil {
		return nil, err
	}
	if direction != nil && *direction != string(services.SortDirectionAsc) && *direction != string(services.SortDirectionDesc) {
		return nil, invalid(config.field("sort_dir"), "must be asc or desc")
	}
	return decodeTransactionFilter(config, at)
}
