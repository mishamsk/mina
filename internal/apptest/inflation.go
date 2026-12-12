package apptest

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/mishamsk/mina/internal/httpclient"
)

// InflationIndexSection is the household config section that holds the CPI area choice.
const InflationIndexSection = "inflation-index"

// ReplaceInflationIndexChoice replaces the inflation-index section at its current revision and returns the response.
func (c *Client) ReplaceInflationIndexChoice(value string) *httpclient.ReplaceHouseholdConfigResponse {
	c.t.Helper()
	ctx := context.Background()
	current, err := c.REST().GetHouseholdConfigWithResponse(ctx, InflationIndexSection)
	requireNoClientError(c, "read inflation-index", err)
	requireStatus(c, "read inflation-index", current.StatusCode(), http.StatusOK, current.Body)
	response, err := c.REST().ReplaceHouseholdConfigWithResponse(ctx, InflationIndexSection, httpclient.HouseholdConfigReplaceRequest{
		ExpectedRevision: current.JSON200.Revision,
		Value:            json.RawMessage(value),
	})
	requireNoClientError(c, "replace inflation-index", err)
	return response
}

// ChooseInflationArea chooses a BLS CPI-U catalog area for the household.
func (c *Client) ChooseInflationArea(area string) {
	c.t.Helper()
	response := c.ReplaceInflationIndexChoice(`{"source":"bls-cpi-u","area":"` + area + `"}`)
	requireStatus(c, "choose inflation area", response.StatusCode(), http.StatusOK, response.Body)
}

// InflationIndex reads the chosen index for an optional YYYY-MM range; empty bounds are omitted.
func (c *Client) InflationIndex(from string, to string) *httpclient.InflationIndexResponse {
	c.t.Helper()
	params := &httpclient.GetInflationIndexParams{}
	if from != "" {
		params.From = &from
	}
	if to != "" {
		params.To = &to
	}
	response, err := c.REST().GetInflationIndexWithResponse(context.Background(), params)
	requireNoClientError(c, "read inflation index", err)
	requireStatus(c, "read inflation index", response.StatusCode(), http.StatusOK, response.Body)
	return response.JSON200
}
