package pages

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

// The tables Mina adds to page SQL: records with their contributions, and the household's price index.
const (
	RecordsTable = "records"
	CPITable     = "cpi"
)

const (
	variableValue  = "value"
	variableList   = "list"
	variablePeriod = "period"
	variableQuery  = "query"
	variableFilter = "filter"

	// What a filter variable picks.
	overTransactions = "transactions"
	overRecords      = "records"

	// TodayName is the built-in date page SQL reads as $today.
	TodayName = "today"
)

var reservedVariableIDs = []string{TodayName, RecordsTable, CPITable}

// ValueType is the declared type of a value or of a list's elements.
type ValueType string

// The types a page declares. A list holds text or integers.
const (
	ValueDate    ValueType = "date"
	ValueInteger ValueType = "integer"
	ValueDecimal ValueType = "decimal"
	ValueText    ValueType = "text"
)

var (
	scalarTypes = []ValueType{ValueDate, ValueInteger, ValueDecimal, ValueText}
	listTypes   = []ValueType{ValueText, ValueInteger}
)

// parse reads a value from its text form.
func (t ValueType) parse(text string) (any, error) {
	switch t {
	case ValueDate:
		return values.ParseCivilDate(text)
	case ValueInteger:
		return strconv.ParseInt(text, 10, 64)
	case ValueDecimal:
		return values.ParseDecimal(text)
	default:
		if !utf8.ValidString(text) {
			return nil, errors.New("invalid UTF-8")
		}
		return text, nil
	}
}

func (t ValueType) expected() string {
	switch t {
	case ValueDate:
		return "must be a YYYY-MM-DD date"
	case ValueInteger:
		return "must be an integer within 64 bits"
	case ValueDecimal:
		return "must be a decimal string within DECIMAL(18,8)"
	default:
		return "must be a string of valid UTF-8"
	}
}

// decode reads a value from page JSON, where an integer is a number and every other type a string.
func (t ValueType) decode(field string, value any) (any, error) {
	text, ok := value.(string)
	if t == ValueInteger {
		var number json.Number
		number, ok = value.(json.Number)
		text = number.String()
	}
	if ok {
		if parsed, err := t.parse(text); err == nil {
			return parsed, nil
		}
	}
	return nil, invalid(field, t.expected())
}

// SQLName is what one name means in page SQL. A value or a list is read as $name: Value holds a values.CivilDate, int64,
// values.Decimal or string by Type, or an []int64 or []string for a list. A Filter, or the Row of figures that a query
// returned or a Period holds, sorted by name, is read as the table name instead. What a query returns is filled in as a
// read reaches it.
type SQLName struct {
	List   bool
	Type   ValueType
	Value  any
	Filter *transactions.PageFilter
	Row    []SQLFigure
	Period bool
}

// SQLFigure is one column of a one-row table. Value is nil when the figure is missing: NULL, or no row at all.
type SQLFigure struct {
	Name  string
	Type  ValueType
	Value any
}

// Table reports a name that page SQL reads as a table.
func (n SQLName) Table() bool { return n.Filter != nil || n.Row != nil }

// picks names one row a filter picks.
func picks(filter transactions.PageFilter) string {
	if filter.Records {
		return "record"
	}
	return "transaction"
}

// SQLNames maps the names one page's SQL may use to their meaning, `today` included.
type SQLNames map[string]SQLName

// VariableError is a variable whose text stopped a read, with the reason for the page's author.
type VariableError struct {
	ID      string
	Message string
}

func (e VariableError) Error() string { return e.Message }

// variable is one decoded page variable. label is its name for people. text is a filter's expression, parsed once every name is known and again by a
// read that reaches it, or a query's SQL, checked and run through the repository. window is a period's, whose name
// sqlNames fills in from the day.
type variable struct {
	id     string
	kind   string
	label  string
	name   SQLName
	text   string
	window window
}

// textField is the field that holds a filter's or a query's text.
func (v variable) textField() string {
	if v.kind == variableQuery {
		return "sql"
	}
	return "expression"
}

// sqlNames gives page SQL the page's variables and today.
func sqlNames(variables []variable, today values.CivilDate) SQLNames {
	names := SQLNames{TodayName: {Type: ValueDate, Value: today}}
	for _, declared := range variables {
		names[declared.id] = declared.name
		if declared.kind == variablePeriod {
			names[declared.id] = declared.window.name(today)
		}
	}
	return names
}

// readNames gives one read at now the page's names, its session inputs in place of the values they replace.
func readNames(variables []variable, now time.Time, inputs []string) (SQLNames, error) {
	names := sqlNames(variables, values.LocalCivilDateFromTime(now))
	return names, names.apply(inputs)
}

// apply replaces values and periods for one read with its session inputs, each written id=value.
func (names SQLNames) apply(inputs []string) error {
	for _, input := range inputs {
		id, text, ok := strings.Cut(input, "=")
		name, declared := names[id]
		switch {
		case !ok:
			return invalid("input", "must be written id=value")
		case !declared || id == TodayName:
			return invalid("input", fmt.Sprintf("%q is not a variable of the page", id))
		case name.Period:
			today := names[TodayName].Value.(values.CivilDate)
			window, err := parseWindow(text, today)
			if err != nil {
				return invalid("input", fmt.Sprintf("%q %s", id, err))
			}
			names[id] = window.name(today)
			continue
		case name.List || name.Table():
			return invalid("input", fmt.Sprintf("%q is not a value variable", id))
		}
		value, err := name.Type.parse(text)
		if err != nil {
			return invalid("input", fmt.Sprintf("%q %s", id, name.Type.expected()))
		}
		name.Value = value
		names[id] = name
	}
	return nil
}

// lookup is what a name written in the page holds: a value, a list, a filter or, written query.figure, one figure of a
// query's or a period's row. spell writes a name the way its place does.
func (names SQLNames) lookup(name string, spell func(string) string) (SQLName, error) {
	id, figure, dotted := strings.Cut(name, ".")
	declared, ok := names[id]
	switch {
	case !ok:
		return SQLName{}, fmt.Errorf("names %s, which is not a variable of the page", spell(name))
	case !dotted && declared.Row != nil:
		return SQLName{}, fmt.Errorf("names %s, which holds figures, so write one as %s", spell(name), spell(id+"."+declared.Row[0].Name))
	case !dotted:
		return declared, nil
	}
	for _, column := range declared.Row {
		if column.Name == figure {
			return SQLName{Type: column.Type, Value: column.Value}, nil
		}
	}
	return SQLName{}, fmt.Errorf("names %s, and %s has no figure %s", spell(name), id, figure)
}

func spellReference(name string) string { return "$(" + name + ")" }

// writtenName is how a page writes a name: a variable, one figure of a query or a period, or today.
const writtenName = `[a-z][a-z0-9_]*(?:\.[a-z][a-z0-9_]*)?`

var referencePattern = regexp.MustCompile(`^\$\((` + writtenName + `)\)$`)

// referenceName is the name a setting that otherwise holds a literal writes as $(name) alone, empty for a literal.
func referenceName(text string) string {
	if match := referencePattern.FindStringSubmatch(text); match != nil {
		return match[1]
	}
	return ""
}

// parseFilter parses a filter with what the names it reads hold now, so one parser applies the rules of the filter
// language to literals, saved values, session inputs and query results alike.
func (names SQLNames) parseFilter(text string, now time.Time) (transactions.FilterExpression, error) {
	return transactions.ParseFilter(text, now, func(name string) (transactions.FilterParameter, error) {
		read, err := names.lookup(name, spellReference)
		if err == nil && read.Filter != nil {
			err = fmt.Errorf("names %s, another filter", spellReference(name))
		}
		if err != nil {
			err = fmt.Errorf("%w,", err) // the parser goes on to say where
		}
		return transactions.FilterParameter{Name: name, List: read.List, Type: transactions.FilterValueType(read.Type), Value: read.Value}, err
	})
}

// parseVariable is a filter variable with what the names its expression reads hold now.
func (names SQLNames) parseVariable(declared variable, now time.Time) (SQLName, error) {
	expression, err := names.parseFilter(declared.text, now)
	return SQLName{Filter: &transactions.PageFilter{Records: declared.name.Filter.Records, Expression: expression}}, err
}

// CheckVariables decodes the variables array of an unsaved page as a save does.
func CheckVariables(array json.RawMessage, now time.Time) error {
	_, err := parseVariables(array, now)
	return err
}

func parseVariables(array json.RawMessage, now time.Time) ([]variable, error) {
	if array == nil {
		return nil, nil
	}
	parsed, err := parseJSON(array)
	if err != nil {
		return nil, invalid("variables", "must be an array")
	}
	variables, err := decodeVariables(object{values: map[string]any{"variables": parsed}}, now)
	if err != nil {
		return nil, err
	}
	return variables, checkSavedPeriods(variables, values.LocalCivilDateFromTime(now))
}

// decodeVariables reads the optional variables array of a page document. Relative dates in a filter resolve against now.
func decodeVariables(root object, now time.Time) ([]variable, error) {
	if _, ok, err := root.present("variables", false); err != nil || !ok {
		return nil, err
	}
	items, err := root.array("variables")
	if err != nil {
		return nil, err
	}
	variables := make([]variable, 0, len(items))
	for index, item := range items {
		fields, err := asObject(fmt.Sprintf("variables[%d]", index), item)
		if err != nil {
			return nil, err
		}
		decoded, err := decodeVariable(fields)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(variables, func(earlier variable) bool { return earlier.id == decoded.id }) {
			return nil, invalid(fields.field("id"), "must be unique within the page")
		}
		variables = append(variables, decoded)
	}
	names := sqlNames(variables, values.LocalCivilDateFromTime(now))
	for index, declared := range variables {
		if declared.kind != variableFilter {
			continue
		}
		if variables[index].name, err = names.parseVariable(declared, now); err != nil {
			return nil, invalid(variableField(index, declared.textField()), err.Error())
		}
	}
	return variables, nil
}

var variableKinds = map[string]struct {
	fields []string
	decode func(object) (variable, error)
}{
	variableValue:  {fields: []string{"type", "value"}, decode: decodeValueVariable},
	variableList:   {fields: []string{"type", "values"}, decode: decodeListVariable},
	variablePeriod: {fields: periodFields, decode: decodePeriodVariable},
	variableQuery:  {fields: []string{"sql", "columns", "list"}, decode: decodeQueryVariable},
	variableFilter: {fields: []string{"expression", "over"}, decode: decodeFilterVariable},
}

func decodeVariable(fields object) (variable, error) {
	kind, err := fields.text("kind", true)
	if err != nil {
		return variable{}, err
	}
	spec, ok := variableKinds[*kind]
	if !ok {
		return variable{}, invalid(fields.field("kind"), "must be "+alternatives(slices.Sorted(maps.Keys(variableKinds))))
	}
	if err := fields.only(slices.Concat([]string{"id", "kind", "label"}, spec.fields)...); err != nil {
		return variable{}, err
	}
	id, err := fields.text("id", true)
	if err != nil {
		return variable{}, err
	}
	if !widgetIDPattern.MatchString(*id) {
		return variable{}, invalid(fields.field("id"), "must match ^[a-z][a-z0-9_]*$")
	}
	if slices.Contains(reservedVariableIDs, *id) {
		return variable{}, invalid(fields.field("id"), fmt.Sprintf("%q is reserved in page SQL", *id))
	}
	label, err := fields.plainText("label")
	if err != nil {
		return variable{}, err
	}
	decoded, err := spec.decode(fields)
	decoded.id, decoded.kind, decoded.label = *id, *kind, label
	return decoded, err
}

func variableField(index int, field string) string {
	return fmt.Sprintf("variables[%d].%s", index, field)
}

func decodeValueType(fields object, key string, types []ValueType) (ValueType, error) {
	text, err := fields.text(key, true)
	if err != nil {
		return "", err
	}
	if !slices.Contains(types, ValueType(*text)) {
		return "", invalid(fields.field(key), "must be "+alternatives(types))
	}
	return ValueType(*text), nil
}

func decodeValueVariable(fields object) (variable, error) {
	typ, err := decodeValueType(fields, "type", scalarTypes)
	if err != nil {
		return variable{}, err
	}
	raw, _, err := fields.present("value", true)
	if err != nil {
		return variable{}, err
	}
	value, err := typ.decode(fields.field("value"), raw)
	return variable{name: SQLName{Type: typ, Value: value}}, err
}

func decodeListVariable(fields object) (variable, error) {
	typ, err := decodeValueType(fields, "type", listTypes)
	if err != nil {
		return variable{}, err
	}
	items, err := fields.array("values")
	if err != nil {
		return variable{}, err
	}
	elements := make([]any, len(items))
	for index, item := range items {
		if elements[index], err = typ.decode(fmt.Sprintf("%s[%d]", fields.field("values"), index), item); err != nil {
			return variable{}, err
		}
	}
	return variable{name: SQLName{List: true, Type: typ, Value: typ.list(elements)}}, nil
}

func decodeFilterVariable(fields object) (variable, error) {
	expression, err := fields.text("expression", true)
	if err != nil {
		return variable{}, err
	}
	over, err := fields.text("over", false)
	if err != nil {
		return variable{}, err
	}
	if over != nil && *over != overTransactions && *over != overRecords {
		return variable{}, invalid(fields.field("over"), "must be "+overTransactions+" or "+overRecords)
	}
	return variable{name: SQLName{Filter: &transactions.PageFilter{Records: over != nil && *over == overRecords}}, text: *expression}, nil
}

func decodeQueryVariable(fields object) (variable, error) {
	query, err := fields.text("sql", true)
	if err != nil {
		return variable{}, err
	}
	if err := checkQueryText(fields.field("sql"), *query); err != nil {
		return variable{}, err
	}
	_, list := fields.values["list"]
	if _, row := fields.values["columns"]; row == list {
		return variable{}, invalid(fields.field("columns"), "give either columns or list")
	}
	decoded := variable{text: *query, name: SQLName{List: list}}
	if list {
		decoded.name.Type, err = decodeValueType(fields, "list", listTypes)
		return decoded, err
	}
	columns, err := fields.object("columns")
	if err != nil {
		return variable{}, err
	}
	for _, name := range slices.Sorted(maps.Keys(columns.values)) {
		if !widgetIDPattern.MatchString(name) {
			return variable{}, invalid(fields.field("columns"), fmt.Sprintf("figure name %q must match ^[a-z][a-z0-9_]*$", name))
		}
		typ, err := decodeValueType(columns, name, scalarTypes)
		if err != nil {
			return variable{}, err
		}
		decoded.name.Row = append(decoded.name.Row, SQLFigure{Name: name, Type: typ})
	}
	if decoded.name.Row == nil {
		return variable{}, invalid(fields.field("columns"), "must declare at least one figure")
	}
	return decoded, nil
}

// filled holds what a query variable's SQL returned: the elements of its list, or its one row of figures. The declared
// type is checked on each value, because a column without one can come back as any type.
func (n SQLName) filled(result SQLResult) (SQLName, error) {
	returned := make([]string, len(result.Columns))
	for index, column := range result.Columns {
		returned[index] = column.Name + " " + column.Type
	}
	if n.List {
		mismatch := QueryError(fmt.Sprintf("must return one column of type %s for its list; it returned %s", n.Type, strings.Join(returned, ", ")))
		if len(result.Columns) != 1 {
			return n, mismatch
		}
		var elements []any
		for _, row := range result.Rows {
			if row[0] == nil {
				continue
			}
			if result.Columns[0].Type != string(n.Type) {
				return n, mismatch
			}
			elements = append(elements, row[0])
		}
		n.Value = n.Type.list(elements)
		return n, nil
	}
	declared := make([]string, len(n.Row))
	for index, figure := range n.Row {
		declared[index] = figure.Name + " " + string(figure.Type)
	}
	mismatch := QueryError(fmt.Sprintf("must return exactly the declared columns %s; it returned %s", strings.Join(declared, ", "), strings.Join(returned, ", ")))
	byName := slices.SortedFunc(slices.Values(result.Columns), func(a, b SQLColumn) int { return strings.Compare(a.Name, b.Name) })
	if !slices.EqualFunc(n.Row, byName, func(figure SQLFigure, column SQLColumn) bool { return figure.Name == column.Name }) {
		return n, mismatch
	}
	if len(result.Rows) > 1 {
		return n, QueryError(fmt.Sprintf("returned %d rows; a query with columns returns at most one", len(result.Rows)))
	}
	n.Row = slices.Clone(n.Row)
	for _, row := range result.Rows {
		for index, column := range result.Columns {
			figure := &n.Row[slices.IndexFunc(n.Row, func(figure SQLFigure) bool { return figure.Name == column.Name })]
			whole := column.Type == string(ValueInteger) && figure.Type == ValueDecimal
			if row[index] != nil && column.Type != string(figure.Type) && !whole {
				return n, mismatch
			}
			figure.Value = row[index]
		}
	}
	return n, nil
}

// list gives parsed elements the slice type their list binds as.
func (t ValueType) list(elements []any) any {
	if t == ValueInteger {
		return typedList[int64](elements)
	}
	return typedList[string](elements)
}

func typedList[T any](elements []any) []T {
	list := make([]T, len(elements))
	for index, element := range elements {
		list[index] = element.(T)
	}
	return list
}

func alternatives[T ~string](options []T) string {
	last := len(options) - 1
	head := make([]string, last)
	for index, option := range options[:last] {
		head[index] = string(option)
	}
	return strings.Join(head, ", ") + " or " + string(options[last])
}
