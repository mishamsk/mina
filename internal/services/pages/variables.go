package pages

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/mishamsk/mina/internal/services/values"
)

// SQLTables are the accounting tables page SQL reads by bare name.
var SQLTables = strings.Fields("account category tag member transaction journal_record record_link budget credit_limit_history exchange_rate inflation_index_observation transaction_template transaction_template_record recurring_definition recurring_definition_record")

// The tables Mina adds to page SQL: records with their contributions, and the household's price index.
const (
	RecordsTable = "records"
	CPITable     = "cpi"
)

// ReservedTables are Mina's own page SQL tables, which no CTE may replace.
var ReservedTables = []string{RecordsTable, CPITable}

const (
	variableValue = "value"
	variableList  = "list"

	// TodayName is the built-in date page SQL reads as $today.
	TodayName = "today"
)

var reservedVariableIDs = slices.Concat([]string{TodayName}, ReservedTables, SQLTables)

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
		return "must be a string"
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

// SQLName is what one name means in page SQL, read as $name. Value holds a values.CivilDate, int64, values.Decimal or
// string by Type, or an []int64 or []string for a list.
type SQLName struct {
	List  bool
	Type  ValueType
	Value any
}

// SQLNames maps the names one page's SQL may use to their meaning, `today` included.
type SQLNames map[string]SQLName

// variable is one decoded page variable.
type variable struct {
	id   string
	name SQLName
}

// sqlNames gives page SQL the page's variables and today.
func sqlNames(variables []variable, today values.CivilDate) SQLNames {
	names := SQLNames{TodayName: {Type: ValueDate, Value: today}}
	for _, declared := range variables {
		names[declared.id] = declared.name
	}
	return names
}

// apply replaces the values of value variables for one read with its session inputs, each written id=value.
func (names SQLNames) apply(inputs []string) error {
	given := map[string]bool{}
	for _, input := range inputs {
		id, text, ok := strings.Cut(input, "=")
		name, declared := names[id]
		switch {
		case !ok:
			return invalid("input", "must be written id=value")
		case !declared || id == TodayName:
			return invalid("input", fmt.Sprintf("%q is not a variable of the page", id))
		case name.List:
			return invalid("input", fmt.Sprintf("%q is not a value variable", id))
		case given[id]:
			return invalid("input", fmt.Sprintf("%q is given more than once", id))
		}
		value, err := name.Type.parse(text)
		if err != nil {
			return invalid("input", fmt.Sprintf("%q %s", id, name.Type.expected()))
		}
		given[id], name.Value = true, value
		names[id] = name
	}
	return nil
}

// CheckVariables decodes the variables array of an unsaved page as a save does.
func CheckVariables(array json.RawMessage) error {
	_, err := parseVariables(array)
	return err
}

func parseVariables(array json.RawMessage) ([]variable, error) {
	if array == nil {
		return nil, nil
	}
	parsed, err := parseJSON(array)
	if err != nil {
		return nil, invalid("variables", "must be an array")
	}
	return decodeVariables(object{values: map[string]any{"variables": parsed}})
}

// decodeVariables reads the optional variables array of a page document.
func decodeVariables(root object) ([]variable, error) {
	if _, ok, err := root.present("variables", false); err != nil || !ok {
		return nil, err
	}
	items, err := root.array("variables")
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, invalid("variables", "must hold at least one variable")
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
	return variables, nil
}

var variableKinds = map[string]struct {
	fields []string
	decode func(object) (SQLName, error)
}{
	variableValue: {fields: []string{"type", "value"}, decode: decodeValueVariable},
	variableList:  {fields: []string{"type", "values"}, decode: decodeListVariable},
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
	if _, err := fields.plainText("label"); err != nil {
		return variable{}, err
	}
	name, err := spec.decode(fields)
	return variable{id: *id, name: name}, err
}

func decodeValueType(fields object, types []ValueType) (ValueType, error) {
	text, err := fields.text("type", true)
	if err != nil {
		return "", err
	}
	if !slices.Contains(types, ValueType(*text)) {
		return "", invalid(fields.field("type"), "must be "+alternatives(types))
	}
	return ValueType(*text), nil
}

func decodeValueVariable(fields object) (SQLName, error) {
	typ, err := decodeValueType(fields, scalarTypes)
	if err != nil {
		return SQLName{}, err
	}
	raw, _, err := fields.present("value", true)
	if err != nil {
		return SQLName{}, err
	}
	value, err := typ.decode(fields.field("value"), raw)
	return SQLName{Type: typ, Value: value}, err
}

func decodeListVariable(fields object) (SQLName, error) {
	typ, err := decodeValueType(fields, listTypes)
	if err != nil {
		return SQLName{}, err
	}
	items, err := fields.array("values")
	if err != nil {
		return SQLName{}, err
	}
	elements := make([]any, len(items))
	for index, item := range items {
		if elements[index], err = typ.decode(fmt.Sprintf("%s[%d]", fields.field("values"), index), item); err != nil {
			return SQLName{}, err
		}
	}
	return SQLName{List: true, Type: typ, Value: typ.list(elements)}, nil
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
