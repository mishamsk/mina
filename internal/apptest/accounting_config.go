package apptest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/mishamsk/mina/internal/services/accountingconfig"
)

// WithAccountingConfigFixture registers provider-related and independent feature definitions for app scenarios.
func WithAccountingConfigFixture(reportingDefault int64) Option {
	return WithAccountingConfigDefinitions(accountingConfigFixtureDefinitions(reportingDefault)...)
}

// WithAccountingConfigFixtureMaxThreshold simulates a registered feature whose current payload rules are stricter.
func WithAccountingConfigFixtureMaxThreshold(reportingDefault, maximum int64) Option {
	definitions := accountingConfigFixtureDefinitions(reportingDefault)
	normalize := definitions[0].Normalize
	definitions[0].Normalize = func(raw json.RawMessage) (json.RawMessage, error) {
		canonical, err := normalize(raw)
		if err != nil {
			return nil, err
		}
		var value struct {
			Threshold int64 `json:"threshold"`
		}
		if err := json.Unmarshal(canonical, &value); err != nil {
			return nil, err
		}
		if value.Threshold > maximum {
			return nil, fmt.Errorf("threshold exceeds supported maximum")
		}
		return canonical, nil
	}
	return WithAccountingConfigDefinitions(definitions...)
}

func accountingConfigFixtureDefinitions(reportingDefault int64) []accountingconfig.Definition {
	return []accountingconfig.Definition{
		{
			Section: "reporting-policy", Label: "Reporting policy",
			Default: json.RawMessage(fmt.Sprintf(`{"threshold":%d}`, reportingDefault)),
			Normalize: func(raw json.RawMessage) (json.RawMessage, error) {
				var value struct {
					Threshold int64 `json:"threshold"`
				}
				if err := decodeAccountingConfigObject(raw, &value); err != nil {
					return nil, err
				}
				if value.Threshold < 1 {
					return nil, fmt.Errorf("threshold must be positive")
				}
				return json.Marshal(value)
			},
		},
		{
			Section: "exchange-rate-source", Label: "Exchange rate source",
			Default: json.RawMessage(`{"mode":"cached"}`),
			Normalize: func(raw json.RawMessage) (json.RawMessage, error) {
				var value struct {
					Mode string `json:"mode"`
				}
				if err := decodeAccountingConfigObject(raw, &value); err != nil {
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

func decodeAccountingConfigObject(raw json.RawMessage, dest any) error {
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

// AssertAccountingConfigValue checks one effective section through the generated REST client.
func (c *Client) AssertAccountingConfigValue(section, value string, revision int64) {
	c.t.Helper()
	response, err := c.REST().GetAccountingConfigWithResponse(context.Background(), section)
	if err != nil {
		c.t.Fatalf("read portable configuration %q: %v", section, err)
	}
	if response.StatusCode() != http.StatusOK || response.JSON200 == nil {
		c.t.Fatalf("read portable configuration %q: status %d body %s", section, response.StatusCode(), response.Body)
	}
	if string(response.JSON200.Value) != value || response.JSON200.Revision != revision {
		c.t.Fatalf("%s = value %s revision %d, want %s/%d", section, response.JSON200.Value, response.JSON200.Revision, value, revision)
	}
}
