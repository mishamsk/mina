package runtime_test

import (
	"context"
	"math/big"
	"net/http"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestSeedDemoRequiresUSD(t *testing.T) {
	client := apptest.New(t, apptest.WithFreshHousehold())
	initializeEuro(t, client)
	seed, err := client.REST().SeedDemoWithResponse(t.Context(), nil)
	requireClientResponse(t, "reject EUR demo", err, seed.StatusCode(), http.StatusConflict, seed.Body)
	list, err := client.REST().ListTransactionsWithResponse(t.Context(), nil)
	requireClientResponse(t, "empty EUR household", err, list.StatusCode(), http.StatusOK, list.Body)
	if list.JSON200.TotalCount != 0 {
		t.Fatalf("transactions after rejected demo: %s", list.Body)
	}
}

func TestSeedDemoReadsInRealDollarsOffline(t *testing.T) {
	fake := apptest.NewFakeBLS()
	clock := apptest.NewFakeClock(time.Date(2026, 8, 14, 12, 0, 0, 0, time.UTC))
	client := apptest.New(t, apptest.WithFakeBLS(fake), apptest.WithClock(clock))
	ctx := context.Background()
	seeded, err := client.REST().SeedDemoWithResponse(ctx, nil)
	requireClientResponse(t, "seed demo", err, seeded.StatusCode(), http.StatusOK, seeded.Body)

	client.AssertHouseholdConfigValue(apptest.InflationIndexSection, `{"area":"0000","source":"bls-cpi-u"}`, 2)
	index := client.InflationIndex("2026-03", "")
	requireCoverage(t, index, httpclient.Ready, "2025-08", "2026-07")
	if index.Area == nil || index.Area.Code != "0000" {
		t.Fatalf("demo index area = %+v", index.Area)
	}
	kinds := map[string]httpclient.InflationIndexMonthKind{}
	for _, month := range index.Months {
		kinds[month.Month] = month.Kind
	}
	if kinds["2026-03"] != httpclient.Published || kinds["2026-04"] != httpclient.Interpolated || kinds["2026-07"] != httpclient.Published || kinds["2026-08"] != httpclient.Carried {
		t.Fatalf("demo index months = %+v", index.Months)
	}

	groceries := findCategoryID(t, client, "Food:Groceries")
	nominal := getCategoryOverview(t, client, groceries).Dataset
	adjusted := getCategoryOverviewWithParams(t, client, groceries, cpiCategoryParams("")).Dataset
	requireDisclosure(t, adjusted, "2026-07", "2025-08", "2026-07")
	if got, want := periodBarGroupSum(t, adjusted, "2026-08"), periodBarGroupSum(t, nominal, "2026-08"); got.Cmp(want) != 0 || want.Sign() == 0 {
		t.Fatalf("anchor-month groceries = %s adjusted, %s nominal; want equal nonzero amounts", got.FloatString(8), want.FloatString(8))
	}
	if got, want := periodBarGroupSum(t, adjusted, "2026-03"), periodBarGroupSum(t, nominal, "2026-03"); got.Cmp(want) <= 0 {
		t.Fatalf("March groceries = %s adjusted, %s nominal; want more July dollars", got.FloatString(8), want.FloatString(8))
	}
	if requests := len(fake.Requests()); requests != 0 {
		t.Fatalf("demo seeding and reports sent %d BLS requests", requests)
	}
}

func periodBarGroupSum(t *testing.T, report httpclient.HouseholdFlowDataset, label string) *big.Rat {
	t.Helper()
	for _, period := range report.Periods {
		if period.Label != label {
			continue
		}
		total := new(big.Rat)
		for _, group := range period.BarGroupTotals {
			parsed, ok := new(big.Rat).SetString(amountText(group.AmountBase))
			if !ok {
				t.Fatalf("parse bar-group total %q", amountText(group.AmountBase))
			}
			total.Add(total, parsed)
		}
		return total
	}
	t.Fatalf("flow period %s not found", label)
	return nil
}

func findCategoryID(t *testing.T, client *apptest.Client, fqn string) int64 {
	t.Helper()
	limit := 500
	response, err := client.REST().ListCategoriesWithResponse(context.Background(), &httpclient.ListCategoriesParams{Limit: &limit})
	requireClientResponse(t, "list categories", err, response.StatusCode(), http.StatusOK, response.Body)
	for _, category := range response.JSON200.Categories {
		if category.Fqn == fqn {
			return category.CategoryId
		}
	}
	t.Fatalf("category %q not found", fqn)
	return 0
}
