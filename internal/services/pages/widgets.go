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
	decode     func(config object, scope *Scope, now time.Time) (widgetConfig, error)
	takes      []string // optional envelope fields
	editor     bool
	create     bool // offers the create command to header actions
	needsScope bool
	readOnly   bool   // takes config.read_only, which must be true unless the widget follows its page
	label      string // form-specific name for messages, otherwise the kind name
	// inherits lists the entity kinds the kind takes only when it follows the page, beside binds.
	inherits []string
	// binds lists the entity kinds the kind takes from any binding: the shell, a fixed entity or a URL input.
	binds []string
	// fixedHint says how the kind fixes a selection when it rejects a fixed scope.
	fixedHint string
}

// controlsKind is where a table that names it draws its search and filter row; it holds no state of its own.
const controlsKind = "controls"

// widgetConfig is a decoded configuration; references lists the stored entities it names.
type widgetConfig interface {
	references() []reference
}

var (
	headingFields = []string{"title", "show_header"}
	tableFields   = slices.Concat(headingFields, []string{"show_add", "fill", "controls"})
)

// widgetKinds lists every supported kind and is the only statement of what each takes.
var widgetKinds = map[string]*widgetKind{
	"account_list":   {decode: decodeAccountListConfig, takes: tableFields, editor: true, create: true},
	"category_list":  {decode: decodeCategoryListConfig, takes: tableFields, editor: true, create: true},
	"member_list":    {decode: decodeVisibleListConfig, takes: tableFields, editor: true, create: true},
	"recurring_list": {decode: decodeSearchListConfig, takes: tableFields, editor: true, create: true},
	"tag_list":       {decode: decodeVisibleListConfig, takes: tableFields, editor: true, create: true},
	"template_list":  {decode: decodeSearchListConfig, takes: tableFields, editor: true, create: true},
	"transactions": {
		forms: map[string]*widgetKind{
			"full": {
				decode: decodeTransactionsFullConfig, takes: tableFields, label: "a full transactions browser",
				editor: true, binds: []string{entityMember},
			},
			"preview": {
				decode: decodeTransactionsPreviewConfig, takes: headingFields, label: "a transactions preview",
				binds: []string{entityAccount, entityCategory, entityTag, entityMember},
			},
		},
	},
	"account_register": {
		decode: decodeAccountWidgetConfig, takes: slices.Concat(headingFields, []string{"fill"}),
		binds: []string{entityAccount}, needsScope: true, readOnly: true,
	},
	"account_summary": {
		decode: decodeAccountWidgetConfig, takes: headingFields,
		binds: []string{entityAccount}, needsScope: true, readOnly: true,
	},
	controlsKind: {decode: decodeEmptyConfig, takes: slices.Concat(headingFields, []string{"area"})},
	"divider":    {decode: decodeEmptyConfig},
	"flow_report": {
		decode: decodeFlowReportConfig, takes: headingFields,
		inherits:  []string{entityCategory, entityTag},
		fixedHint: "fix its selection with its include and exclude Category and Tag selectors",
	},
	"balances":    {decode: decodeEmptyConfig, takes: headingFields},
	"markdown":    {decode: decodeMarkdownConfig, takes: headingFields},
	"month_pulse": {decode: decodeEmptyConfig, takes: headingFields},
	"sql":         {decode: decodeSQLConfig, takes: headingFields},
}

type emptyConfig struct{}

func (emptyConfig) references() []reference { return nil }

func decodeEmptyConfig(config object, _ *Scope, _ time.Time) (widgetConfig, error) {
	return emptyConfig{}, config.only()
}

// accountWidgetConfig is an account summary or register's configuration; read_only hides every write it offers.
type accountWidgetConfig struct {
	readOnly bool
}

func (accountWidgetConfig) references() []reference { return nil }

func decodeAccountWidgetConfig(config object, _ *Scope, _ time.Time) (widgetConfig, error) {
	if err := config.only("read_only"); err != nil {
		return nil, err
	}
	readOnly, err := config.boolean("read_only")
	if err != nil {
		return nil, err
	}
	return accountWidgetConfig{readOnly: readOnly != nil && *readOnly}, nil
}

// decodeMarkdownConfig keeps the household's Markdown text exactly as written; the browser owns rendering it safely.
func decodeMarkdownConfig(config object, _ *Scope, _ time.Time) (widgetConfig, error) {
	if err := config.only("text"); err != nil {
		return nil, err
	}
	text, err := config.text("text", true)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(*text) == "" {
		return nil, invalid(config.field("text"), "must be nonblank Markdown text")
	}
	return emptyConfig{}, nil
}

// flowReportConfig is a stored flow report request for the household or, when inherited, the page scope's entity.
type flowReportConfig struct {
	anchor *values.CivilDate
	refs   []reference
}

func decodeFlowReportConfig(config object, scope *Scope, _ time.Time) (widgetConfig, error) {
	keys := []string{"breakdown", "grain", "period_count", "anchor_date", "named_series_count",
		"excluded_contributor_id", "trend", "inflation_adjustment", "inflation_base_period"}
	var input dataaggregates.ReportConfigurationInput
	decoded := flowReportConfig{}
	if scope == nil {
		keys = append(keys, "economic_intent", "include_category_id", "include_category_path", "exclude_category_id", "exclude_category_path", "include_tag_id", "include_tag_path", "exclude_tag_id", "exclude_tag_path")
		if err := decoded.decodeSelection(config, &input.Selection); err != nil {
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
	if scope != nil {
		reportScope = dataaggregates.Scope{EntityKind: dataaggregates.EntityKind(scope.EntityKind), ScopeKind: dataaggregates.ScopeKind(scope.ScopeKind)}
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
	childPaths := kind == referenceCategory && scope != nil && scope.EntityKind == entityCategory && scope.ScopeKind == scopeGroup
	for index, identity := range input.ExcludedContributorIDs {
		if identity == "other" {
			continue
		}
		field := fmt.Sprintf("excluded_contributor_id[%d]", index)
		text, ok := strings.CutPrefix(identity, string(kind)+":")
		if parent := input.Selection.CategoryParent(); ok && kind == referenceCategory && parent != "" && services.SearchFQNInScope(text, &parent) && services.ValidateFQN(text) == nil {
			decoded.refs = append(decoded.refs, reference{field: field, kind: kind, name: text, scoped: true})
			continue
		}
		if childPaths {
			if !ok || !strings.Contains(text, ":") || slices.Contains(strings.Split(text, ":"), "") {
				return nil, invalid(config.field(field), "must be other or a category:<group path>:<child> contributor identity")
			}
			decoded.refs = append(decoded.refs, reference{field: field, kind: kind, name: text, scoped: true})
			continue
		}
		id, err := strconv.ParseInt(text, 10, 64)
		if !ok || err != nil || id < 1 || strconv.FormatInt(id, 10) != text {
			return nil, invalid(config.field(field), fmt.Sprintf("must be other or a %s contributor identity", kind))
		}
		decoded.refs = append(decoded.refs, reference{field: field, kind: kind, id: id})
	}
	return decoded, nil
}

func (c *flowReportConfig) decodeSelection(config object, input *dataaggregates.SelectionInput) error {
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
				ref := reference{field: field, kind: group.kind}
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

// transactionsPreviewConfig is a read-only list of the newest matching lines: compact, its own read narrowed by an
// optional filter, or table, the shared transaction table of its Category or Tag overview read.
type transactionsPreviewConfig struct {
	expression transactions.FilterExpression
}

func decodeTransactionsPreviewConfig(config object, scope *Scope, now time.Time) (widgetConfig, error) {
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
	table := style != nil && *style == "table"
	switch {
	case style != nil && *style != "compact" && !table:
		return nil, invalid(config.field("style"), "must be compact or table")
	case table && (scope == nil || (scope.EntityKind != entityCategory && scope.EntityKind != entityTag)):
		return nil, invalid(config.field("style"), "table needs a scope binding that resolves to a Category or Tag")
	}
	filter, err := config.text("filter", false)
	if err != nil || filter == nil {
		return transactionsPreviewConfig{}, err
	}
	if table {
		return nil, invalid(config.field("filter"), "is not supported by a table preview")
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

func decodeAccountListConfig(config object, _ *Scope, _ time.Time) (widgetConfig, error) {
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

func decodeCategoryListConfig(config object, _ *Scope, _ time.Time) (widgetConfig, error) {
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
func decodeVisibleListConfig(config object, _ *Scope, _ time.Time) (widgetConfig, error) {
	if err := config.only("q", "include_hidden"); err != nil {
		return nil, err
	}
	return emptyConfig{}, config.flagsAndSearch("include_hidden")
}

// decodeSearchListConfig decodes the Templates and Recurring lists.
func decodeSearchListConfig(config object, _ *Scope, _ time.Time) (widgetConfig, error) {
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

// transactionsFullConfig is the full browser's default filter, classes, search and sort. An empty search is kept as
// written and means no search.
type transactionsFullConfig struct {
	expression transactions.FilterExpression
}

func decodeTransactionsFullConfig(config object, scope *Scope, now time.Time) (widgetConfig, error) {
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
	filter, err := config.text("filter", false)
	if err != nil || filter == nil {
		return transactionsFullConfig{}, err
	}
	expression, err := transactions.ParseFilter(*filter, now)
	if err != nil {
		return nil, invalid(config.field("filter"), err.Error())
	}
	decoded := transactionsFullConfig{expression: expression}
	if scope != nil {
		for _, ref := range decoded.references() {
			if ref.kind == referenceMember {
				return nil, invalid(config.field("filter"), "must not name a member when the browser is bound to a member")
			}
		}
	}
	return decoded, nil
}

func (c transactionsFullConfig) references() []reference {
	if c.expression == nil {
		return nil
	}
	return filterReferences("filter", c.expression, false)
}
