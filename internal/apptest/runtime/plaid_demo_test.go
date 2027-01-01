package runtime_test

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestPlaidDemoHoldsWhatItsLoadsAndDecisionsLeft(t *testing.T) {
	household, plaid := newPlaidDemo(t, filepath.Join(t.TempDir(), "mina.duckdb"))

	provider := getPlaid(t, household.Client)
	if got, want := describeProvider(provider), []string{
		"Chase healthy, loaded, lines from 2026-07-25 through 2026-08-14",
		"  Total Checking mapped to bank:Chase:joint_checking from 2026-07-18, differs",
		"  Sapphire Preferred mapped to bank:Chase:Sapphire from 2026-07-18, matches",
		"  Premier Savings undecided, balance 8240.11",
		"American Express needs_repair, skipped for needs_repair",
		"  Blue Cash Everyday mapped to bank:Amex:BlueCash from 2026-07-18, not_compared",
		"  Gold Card do_not_import",
	}; provider.State != httpclient.ProviderStateDemo || !slices.Equal(got, want) {
		t.Fatalf("Plaid = %s with\n%s\nwant\n%s", provider.State, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if chase := provider.Connections[0]; chase.ConsentExpiresAt == nil || chase.ConsentExpiring {
		t.Fatalf("Chase = %+v, want a consent that ends later", chase)
	}

	household.requireLinks(
		"expected_bill proposed exact equal_amount: bank:Chase:joint_checking -21.99 #demo-streaming ~ bank:Chase:joint_checking -21.99 of 2026-07-24",
		"typed_entry approved exact equal_amount: bank:Chase:joint_checking 3250 of 2026-07-29 ~ bank:Chase:joint_checking 3250 #demo-payroll-earlier",
		"typed_entry proposed not exact close_amount: bank:Chase:joint_checking -123.5 #demo-withdrawal ~ bank:Chase:joint_checking -120 of 2026-07-31",
		"transfer proposed exact equal_amount: bank:Chase:joint_checking -1200 #demo-payment-out ~ bank:Chase:Sapphire 1200 #demo-payment-in",
		"possible_duplicate proposed exact bank_deleted: bank:Chase:Sapphire -186 #demo-hotel ~ bank:Chase:Sapphire -186 #demo-hotel-pending",
		"typed_entry proposed exact equal_amount: bank:Chase:joint_checking 3250 #demo-payroll ~ bank:Chase:joint_checking 3250 of 2026-08-12",
	)
	household.requireReview("bank_line:unreconciled and lifecycle:active",
		"demo-coffee", "demo-hotel", "demo-household", "demo-market", "demo-payment-in", "demo-payment-out",
		"demo-payroll", "demo-pharmacy", "demo-streaming", "demo-withdrawal",
	)
	household.requireReview("bank_line:unreconciled and settlement:pending", "demo-household")
	household.requireReview("bank_line:unreconciled and not account:\"system:suspense\"", "demo-pharmacy")
	household.requireReview("bank_line:reconciled", "demo-coffee-known", "demo-furniture", "demo-payroll-earlier")
	suggested := []string{}
	for id, suggestion := range household.suggestions() {
		if suggestion != nil {
			suggested = append(suggested, id)
		}
	}
	slices.Sort(suggested)
	if want := []string{"demo-coffee", "demo-payroll"}; !slices.Equal(suggested, want) {
		t.Fatalf("lines with a suggestion = %v, want %v", suggested, want)
	}

	operation, limit := httpclient.BackgroundOperationIdPlaidTransactionLoading, 10
	runs, err := household.REST().ListBackgroundOperationRunEnvelopesWithResponse(context.Background(), &httpclient.ListBackgroundOperationRunEnvelopesParams{OperationId: &operation, Limit: &limit})
	requireClientResponse(t, "list loads", err, runs.StatusCode(), http.StatusOK, runs.Body)
	loads := []string{}
	for _, listed := range runs.JSON200.Runs {
		run := household.AwaitPlaidLoad(listed.OperationRunId)
		chase := connectionLoad(t, run, "demo-chase")
		loads = append(loads, fmt.Sprintf("%s: %d added, %d changed, %d deleted, %d left out, %d links", run.Outcome, chase.Added, chase.Changed, chase.Deleted, len(chase.LeftOut), run.ProposedLinks))
		requireSkipped(t, run, "demo-amex", httpclient.ConnectionLoadSkipReasonNeedsRepair)
	}
	if want := []string{"succeeded: 4 added, 1 changed, 1 deleted, 1 left out, 2 links", "succeeded: 10 added, 0 changed, 0 deleted, 0 left out, 4 links"}; !slices.Equal(loads, want) {
		t.Fatalf("loads = %v, want %v", loads, want)
	}
	if requests := plaid.Requests(); len(requests) != 0 {
		t.Fatalf("requests to Plaid = %+v, want none", requests)
	}
	household.requireReopens()
}

func TestPlaidDemoKeepsAMappingInMemoryAndRefusesWhatNeedsABank(t *testing.T) {
	household, plaid := newPlaidDemo(t, "")
	savings := household.accountNamed("bank:Ally:emergency_savings")

	setPlaidMapping(t, household.Client, mapTo("demo-chase", "demo-chase-savings", savings.AccountId, "2026-08-01"))
	if got, want := describeProvider(getPlaid(t, household.Client))[3], "  Premier Savings mapped to bank:Ally:emergency_savings from 2026-08-01, differs"; got != want {
		t.Fatalf("bank account after its mapping = %q, want %q", got, want)
	}
	if written, err := filepath.Glob(filepath.Join(household.ConfigDirectory(), "*plaid*")); err != nil || len(written) != 0 {
		t.Fatalf("provider configuration = %v, error %v; want none in demo", written, err)
	}

	ctx := context.Background()
	refreshed, err := household.REST().RefreshProviderWithResponse(ctx, httpclient.ProviderIdPlaid)
	requireClientResponse(t, "refresh in demo", err, refreshed.StatusCode(), http.StatusConflict, refreshed.Body)
	loaded, err := household.REST().StartPlaidTransactionLoadingRunWithResponse(ctx, httpclient.PlaidTransactionLoadingStartRequest{})
	requireClientResponse(t, "load in demo", err, loaded.StatusCode(), http.StatusConflict, loaded.Body)
	handle := "demo-amex"
	repair, err := household.REST().StartProviderSignInWithResponse(ctx, httpclient.ProviderIdPlaid, httpclient.ProviderSignInStartRequest{ConnectionHandle: &handle})
	requireClientResponse(t, "repair in demo", err, repair.StatusCode(), http.StatusConflict, repair.Body)
	for _, refusal := range []string{
		refreshed.JSON409.Error.Message, loaded.JSON409.Error.Message, repair.JSON409.Error.Message,
		disconnectPlaid(t, household.Client, "demo-chase", http.StatusConflict).JSON409.Error.Message,
	} {
		if !strings.Contains(refusal, "unavailable in demo") {
			t.Fatalf("refusal = %q, want unavailable in demo", refusal)
		}
	}
	if requests := plaid.Requests(); len(requests) != 0 {
		t.Fatalf("requests to Plaid = %+v, want none", requests)
	}
}

// newPlaidDemo seeds a process started in demo, on a database file when one is named.
func newPlaidDemo(t *testing.T, database string) (*plaidHousehold, *apptest.FakePlaid) {
	t.Helper()
	plaid := apptest.NewFakePlaid(t)
	options := []apptest.Option{apptest.WithDemo(), apptest.WithPlaidKeys(), apptest.WithFakePlaid(plaid)}
	if database != "" {
		options = append(options, apptest.WithDatabasePath(database))
	}
	client := newSharedClient(t, options...)
	months := 1
	seeded, err := client.REST().SeedDemoWithResponse(context.Background(), &httpclient.SeedDemoParams{MaxMonths: &months})
	requireClientResponse(t, "seed demo", err, seeded.StatusCode(), http.StatusOK, seeded.Body)
	household := &plaidHousehold{Client: client, t: t, plaid: plaid, database: database}
	household.checking, household.card = household.accountNamed("bank:Chase:joint_checking"), household.accountNamed("bank:Chase:Sapphire")

	return household, plaid
}

// describeProvider names each connection and each of its bank accounts with one text line.
func describeProvider(provider *httpclient.ProviderResponse) []string {
	lines := []string{}
	for _, connection := range provider.Connections {
		line := fmt.Sprintf("%s %s", connection.BankName, connection.Health)
		if connection.LastLoad != nil {
			if connection.LastLoad.SkipReason == nil {
				line += ", loaded"
			} else {
				line += fmt.Sprintf(", skipped for %s", *connection.LastLoad.SkipReason)
			}
		}
		if connection.Period != nil {
			line += fmt.Sprintf(", lines from %s through %s", connection.Period.From, connection.Period.Through)
		}
		lines = append(lines, line)
		for _, account := range connection.BankAccounts {
			line := fmt.Sprintf("  %s %s", account.Name, account.Mapping.State)
			if account.Mapping.AccountName != nil {
				line += fmt.Sprintf(" to %s from %s, %s", *account.Mapping.AccountName, account.Mapping.FirstDay, account.BalanceComparison.State)
			} else if account.Balance != nil {
				line += ", balance " + strings.TrimRight(account.Balance.Amount, "0")
			}
			lines = append(lines, line)
		}
	}

	return lines
}
