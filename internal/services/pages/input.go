package pages

import "fmt"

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
	if _, written := config.values["choices"]; !written {
		if named.Type == ValueText {
			return nil, invalid(config.field("choices"), "is required for a text variable")
		}
		return inputConfig{variable: *id}, nil
	}
	choices, err := config.array("choices")
	if err != nil {
		return nil, err
	}
	for index, choice := range choices {
		if _, err := named.Type.decode(fmt.Sprintf("%s[%d]", config.field("choices"), index), choice); err != nil {
			return nil, err
		}
	}
	return inputConfig{variable: *id}, nil
}
