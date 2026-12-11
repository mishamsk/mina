package apptest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/mishamsk/mina/internal/services/householdconfig"
)

// HouseholdConfigFixture selects the test sections' definitions as one build of Mina would register them.
type HouseholdConfigFixture struct {
	// ReportingDefault is the reporting-policy introduction threshold.
	ReportingDefault int64
	// ReportingMaximum, when positive, limits the reporting threshold.
	ReportingMaximum int64
	// ReportingRounding registers the later reporting-policy validator that gained an optional rounding field.
	ReportingRounding bool
	// ReportingSection, when set, replaces the reporting-policy section name.
	ReportingSection string
}

// WithHouseholdConfigFixture registers provider-related and independent feature definitions for app scenarios.
func WithHouseholdConfigFixture(fixture HouseholdConfigFixture) Option {
	return WithHouseholdConfigDefinitions(householdConfigFixtureDefinitions(fixture)...)
}

func householdConfigFixtureDefinitions(fixture HouseholdConfigFixture) []householdconfig.Definition {
	reportingSection := "reporting-policy"
	if fixture.ReportingSection != "" {
		reportingSection = fixture.ReportingSection
	}
	return []householdconfig.Definition{
		{
			Section: reportingSection,
			Default: json.RawMessage(fmt.Sprintf(`{"threshold":%d}`, fixture.ReportingDefault)),
			Normalize: func(raw json.RawMessage) (json.RawMessage, error) {
				if fixture.ReportingRounding {
					// The later format spells out an absent rounding choice as null.
					var value struct {
						Threshold int64   `json:"threshold"`
						Rounding  *string `json:"rounding"`
					}
					if err := decodeHouseholdConfigObject(raw, &value); err != nil {
						return nil, err
					}
					if value.Threshold < 1 {
						return nil, fmt.Errorf("threshold must be positive")
					}
					if value.Rounding != nil && *value.Rounding != "whole" {
						return nil, fmt.Errorf("unsupported rounding")
					}
					return json.Marshal(value)
				}
				var value struct {
					Threshold int64 `json:"threshold"`
				}
				if err := decodeHouseholdConfigObject(raw, &value); err != nil {
					return nil, err
				}
				if value.Threshold < 1 {
					return nil, fmt.Errorf("threshold must be positive")
				}
				if fixture.ReportingMaximum > 0 && value.Threshold > fixture.ReportingMaximum {
					return nil, fmt.Errorf("threshold exceeds supported maximum")
				}
				return json.Marshal(value)
			},
		},
		{
			Section: "exchange-rate-source",
			Default: json.RawMessage(`{"mode":"cached"}`),
			Normalize: func(raw json.RawMessage) (json.RawMessage, error) {
				var value struct {
					Mode string `json:"mode"`
				}
				if err := decodeHouseholdConfigObject(raw, &value); err != nil {
					return nil, err
				}
				if value.Mode != "cached" && value.Mode != "manual" {
					return nil, fmt.Errorf("unsupported exchange-rate mode")
				}
				return json.Marshal(value)
			},
		},
	}
}

func decodeHouseholdConfigObject(raw json.RawMessage, dest any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("trailing JSON value")
	}
	return nil
}

// AssertHouseholdConfigValue checks one effective section through the generated REST client.
func (c *Client) AssertHouseholdConfigValue(section, value string, revision int64) {
	c.t.Helper()
	response, err := c.REST().GetHouseholdConfigWithResponse(context.Background(), section)
	if err != nil {
		c.t.Fatalf("read household config %q: %v", section, err)
	}
	if response.StatusCode() != http.StatusOK || response.JSON200 == nil {
		c.t.Fatalf("read household config %q: status %d body %s", section, response.StatusCode(), response.Body)
	}
	if string(response.JSON200.Value) != value || response.JSON200.Revision != revision {
		c.t.Fatalf("%s = value %s revision %d, want %s/%d", section, response.JSON200.Value, response.JSON200.Revision, value, revision)
	}
}
