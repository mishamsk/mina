package runtime_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestInflationIndexChoiceDefaultsToNoIndexAndAcceptsOnlyCatalogChoices(t *testing.T) {
	client := apptest.New(t)
	client.AssertHouseholdConfigValue(apptest.InflationIndexSection, `{}`, 1)

	for _, rejected := range []string{
		`{"source":"bls-cpi-u"}`,
		`{"area":"S49B"}`,
		`{"source":"bls-cpi-u","area":"S49B","label":"San Francisco"}`,
		`{"source":"bls-cpi-u","area":"S49B","base_period":"2025-01"}`,
		`{"source":"bls-cpi-u-sa","area":"S49B"}`,
		`{"source":"bls-cpi-u","area":"0110"}`,
		`{"source":"bls-cpi-u","area":"s49b"}`,
		`{"source":"bls-cpi-u","area":""}`,
		`{"source":"bls-cpi-u","area":null}`,
		`{"source":null,"area":"S49B"}`,
		`{"source":"bls-cpi-u","area":49}`,
		`{"Source":"bls-cpi-u","Area":"S49B"}`,
		`{"mode":"automatic"}`,
	} {
		response := client.ReplaceInflationIndexChoice(rejected)
		requireClientResponse(t, "reject "+rejected, nil, response.StatusCode(), http.StatusBadRequest, response.Body)
	}
	client.AssertHouseholdConfigValue(apptest.InflationIndexSection, `{}`, 1)

	chosen := client.ReplaceInflationIndexChoice(`{ "area" : "S49B", "source" : "bls-cpi-u" }`)
	requireClientResponse(t, "choose San Francisco", nil, chosen.StatusCode(), http.StatusOK, chosen.Body)
	client.AssertHouseholdConfigValue(apptest.InflationIndexSection, `{"area":"S49B","source":"bls-cpi-u"}`, 2)

	switched := client.ReplaceInflationIndexChoice(`{"source":"bls-cpi-u","area":"0000"}`)
	requireClientResponse(t, "switch to the national index", nil, switched.StatusCode(), http.StatusOK, switched.Body)
	cleared := client.ReplaceInflationIndexChoice(`{}`)
	requireClientResponse(t, "clear the choice", nil, cleared.StatusCode(), http.StatusOK, cleared.Body)
	client.AssertHouseholdConfigValue(apptest.InflationIndexSection, `{}`, 4)
}

func TestInflationAreasListTheCatalogNationFirstThenRegionsThenMetros(t *testing.T) {
	client := apptest.New(t)
	response, err := client.REST().ListInflationAreasWithResponse(context.Background())
	requireClientResponse(t, "list inflation areas", err, response.StatusCode(), http.StatusOK, response.Body)
	areas := response.JSON200.Areas
	want := []httpclient.InflationArea{
		{Code: "0000", Label: "U.S. city average", Kind: httpclient.National},
		{Code: "0100", Label: "Northeast", Kind: httpclient.Region},
		{Code: "0200", Label: "Midwest", Kind: httpclient.Region},
		{Code: "0300", Label: "South", Kind: httpclient.Region},
		{Code: "0400", Label: "West", Kind: httpclient.Region},
		{Code: "S11A", Label: "Boston", Kind: httpclient.Metro},
		{Code: "S12A", Label: "New York", Kind: httpclient.Metro},
		{Code: "S12B", Label: "Philadelphia", Kind: httpclient.Metro},
		{Code: "S23A", Label: "Chicago", Kind: httpclient.Metro},
		{Code: "S23B", Label: "Detroit", Kind: httpclient.Metro},
		{Code: "S24A", Label: "Minneapolis", Kind: httpclient.Metro},
		{Code: "S24B", Label: "St. Louis", Kind: httpclient.Metro},
		{Code: "S35A", Label: "Washington", Kind: httpclient.Metro},
		{Code: "S35B", Label: "Miami", Kind: httpclient.Metro},
		{Code: "S35C", Label: "Atlanta", Kind: httpclient.Metro},
		{Code: "S35D", Label: "Tampa", Kind: httpclient.Metro},
		{Code: "S35E", Label: "Baltimore", Kind: httpclient.Metro},
		{Code: "S37A", Label: "Dallas", Kind: httpclient.Metro},
		{Code: "S37B", Label: "Houston", Kind: httpclient.Metro},
		{Code: "S48A", Label: "Phoenix", Kind: httpclient.Metro},
		{Code: "S48B", Label: "Denver", Kind: httpclient.Metro},
		{Code: "S49A", Label: "Los Angeles", Kind: httpclient.Metro},
		{Code: "S49B", Label: "San Francisco", Kind: httpclient.Metro},
		{Code: "S49C", Label: "Riverside", Kind: httpclient.Metro},
		{Code: "S49D", Label: "Seattle", Kind: httpclient.Metro},
		{Code: "S49E", Label: "San Diego", Kind: httpclient.Metro},
		{Code: "S49F", Label: "Urban Hawaii", Kind: httpclient.Metro},
		{Code: "S49G", Label: "Urban Alaska", Kind: httpclient.Metro},
	}
	if len(areas) != len(want) {
		t.Fatalf("areas = %d entries, want %d: %+v", len(areas), len(want), areas)
	}
	for index := range want {
		if areas[index] != want[index] {
			t.Fatalf("area %d = %+v, want %+v", index, areas[index], want[index])
		}
	}
}
