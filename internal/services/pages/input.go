package pages

import "fmt"

// controlConfig is a control that sets one variable of its page for a session.
type controlConfig struct {
	emptyConfig
	variable string
}

func (c controlConfig) variables() map[string]bool { return map[string]bool{c.variable: true} }

// controlledVariable reads the bare ID of the variable a control sets.
func controlledVariable(config object, names SQLNames) (string, SQLName, error) {
	id, err := config.text("variable", true)
	if err != nil {
		return "", SQLName{}, err
	}
	named, ok := names[*id]
	if !ok || *id == TodayName {
		return "", SQLName{}, invalid(config.field("variable"), fmt.Sprintf("%q is not a variable of the page", *id))
	}
	return *id, named, nil
}

// decodePeriodControlConfig reads the period a control sets.
func decodePeriodControlConfig(config object, at surroundings) (widgetConfig, error) {
	if err := config.only("variable"); err != nil {
		return nil, err
	}
	id, named, err := controlledVariable(config, at.names)
	if err != nil {
		return nil, err
	}
	if !named.Period {
		return nil, invalid(config.field("variable"), fmt.Sprintf("%q is not a period variable", id))
	}
	return controlConfig{variable: id}, nil
}

// decodeInputConfig reads the variable a control sets and, for a choice, the values it offers.
func decodeInputConfig(config object, at surroundings) (widgetConfig, error) {
	if err := config.only("variable", "choices"); err != nil {
		return nil, err
	}
	id, named, err := controlledVariable(config, at.names)
	if err != nil {
		return nil, err
	}
	if named.List || named.Table() {
		return nil, invalid(config.field("variable"), fmt.Sprintf("%q is not a value variable", id))
	}
	if _, written := config.values["choices"]; !written {
		if named.Type == ValueText {
			return nil, invalid(config.field("choices"), "is required for a text variable")
		}
		return controlConfig{variable: id}, nil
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
	return controlConfig{variable: id}, nil
}
