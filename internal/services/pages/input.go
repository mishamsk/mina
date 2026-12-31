package pages

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mishamsk/mina/internal/services/values"
)

// inputConfig is a control that sets one value variable for a session.
type inputConfig struct {
	emptyConfig
	variable string
}

func (c inputConfig) variables() map[string]bool { return map[string]bool{c.variable: true} }

// decodeInputConfig reads the variable a control sets and, for a choice, the values it offers.
func decodeInputConfig(config object, at surroundings) (widgetConfig, error) {
	if err := config.only("variable", "choices"); err != nil {
		return nil, err
	}
	id, err := config.text("variable", true)
	if err != nil {
		return nil, err
	}
	named, ok := at.names[*id]
	switch {
	case !ok || *id == TodayName:
		return nil, invalid(config.field("variable"), fmt.Sprintf("%q is not a variable of the page", *id))
	case named.List || named.Table():
		return nil, invalid(config.field("variable"), fmt.Sprintf("%q is not a value variable", *id))
	}
	if _, written := config.values["choices"]; written {
		return inputConfig{variable: *id}, checkChoices(config, named)
	}
	if named.Type == ValueText {
		return nil, invalid(config.field("choices"), "is required for a text variable")
	}
	return inputConfig{variable: *id}, nil
}

// checkChoices checks that the choices are different values of the variable's type, its own value among them.
func checkChoices(config object, named SQLName) error {
	items, err := config.array("choices")
	if err != nil {
		return err
	}
	var choices []any
	for index, item := range items {
		field := fmt.Sprintf("%s[%d]", config.field("choices"), index)
		choice, err := named.Type.decode(field, item)
		if err != nil {
			return err
		}
		if text, ok := choice.(string); ok && strings.TrimSpace(text) == "" {
			return invalid(field, "must not be blank")
		}
		if slices.ContainsFunc(choices, sameAs(choice)) {
			return invalid(field, "must be unique")
		}
		choices = append(choices, choice)
	}
	if !slices.ContainsFunc(choices, sameAs(named.Value)) {
		return invalid(config.field("choices"), "must hold the variable's own value")
	}
	return nil
}

// sameAs reports the values of one type equal to value; decimals of different scale are equal.
func sameAs(value any) func(any) bool {
	return func(other any) bool {
		if number, ok := value.(values.Decimal); ok {
			return number.Cmp(other.(values.Decimal)) == 0
		}
		return value == other
	}
}
