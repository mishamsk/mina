package inflation

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/mishamsk/mina/internal/services/householdconfig"
)

// SectionName is the household config section that holds the CPI area choice.
const SectionName = "inflation-index"

// Choice is the household's index choice; the zero value means no index is chosen.
type Choice struct {
	Source string
	Area   string
}

// Configured reports whether the household chose an index.
func (c Choice) Configured() bool {
	return c.Source != ""
}

// SectionDefinition registers the inflation-index section; its validator needs only the catalog.
func SectionDefinition() householdconfig.Definition {
	return householdconfig.Definition{
		Section: SectionName,
		Default: json.RawMessage(`{}`),
		Normalize: func(raw json.RawMessage) (json.RawMessage, error) {
			choice, err := ParseChoice(raw)
			if err != nil {
				return nil, err
			}
			if !choice.Configured() {
				return json.RawMessage(`{}`), nil
			}
			return json.Marshal(map[string]string{"source": choice.Source, "area": choice.Area})
		},
	}
}

// ParseChoice reads a section value that is exactly {} or exactly {"source": "bls-cpi-u", "area": "<catalog code>"}.
func ParseChoice(raw json.RawMessage) (Choice, error) {
	var fields map[string]json.RawMessage
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if err := decoder.Decode(&fields); err != nil || fields == nil {
		return Choice{}, fmt.Errorf("inflation-index must be a JSON object")
	}
	if len(fields) == 0 {
		return Choice{}, nil
	}
	for name := range fields {
		if name != "source" && name != "area" {
			return Choice{}, fmt.Errorf("inflation-index field %q is not supported; use {} or source and area", name)
		}
	}
	sourceRaw, hasSource := fields["source"]
	areaRaw, hasArea := fields["area"]
	if !hasSource || !hasArea {
		return Choice{}, fmt.Errorf("inflation-index needs both source and area, or neither")
	}
	var choice Choice
	if err := json.Unmarshal(sourceRaw, &choice.Source); err != nil || choice.Source != SourceBLSCPIU {
		return Choice{}, fmt.Errorf("inflation-index source must be %q", SourceBLSCPIU)
	}
	if err := json.Unmarshal(areaRaw, &choice.Area); err != nil {
		return Choice{}, fmt.Errorf("inflation-index area must be a catalog area code")
	}
	if _, ok := LookupArea(choice.Area); !ok {
		return Choice{}, fmt.Errorf("inflation-index area %q is not in the catalog", choice.Area)
	}
	return choice, nil
}
