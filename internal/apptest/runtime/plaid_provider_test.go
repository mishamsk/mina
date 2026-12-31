package runtime_test

import (
	"bytes"
	"context"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestPlaidWithoutKeysIsOffAndNamesThem(t *testing.T) {
	client := newSharedClient(t)

	provider := getPlaid(t, client)
	if provider.State != httpclient.ProviderStateNotConfigured || len(provider.Connections) != 0 {
		t.Fatalf("Plaid without keys = %+v, want not configured without connections", provider)
	}
	for _, name := range []string{"MINA_PLAID_CLIENT_ID", "MINA_PLAID_SECRET"} {
		if provider.Reason == nil || !strings.Contains(*provider.Reason, name) {
			t.Fatalf("reason = %v, want it to name %s", provider.Reason, name)
		}
	}
	wantKeys := []httpclient.ProviderKey{{Name: "MINA_PLAID_CLIENT_ID"}, {Name: "MINA_PLAID_SECRET"}}
	if !reflect.DeepEqual(provider.Keys, wantKeys) {
		t.Fatalf("keys = %+v, want both missing", provider.Keys)
	}

	settings, err := client.REST().GetSettingsWithResponse(context.Background())
	requireSettingsResponse(t, err, settings.StatusCode(), settings.Body)
	group := settingsGroup(t, settings.JSON200.Groups, "plaid", "Plaid", 37)
	environment := settingsField(t, group.Fields, "plaid.environment", 10)
	if environment.Value != "sandbox" || environment.Source != httpclient.Default {
		t.Fatalf("Plaid environment = %+v, want the sandbox default", environment)
	}
	schedule := settingsField(t, group.Fields, "plaid.load_schedule_utc", 20)
	if schedule.Value != "" || schedule.Source != httpclient.Default {
		t.Fatalf("Plaid load schedule = %+v, want none by default", schedule)
	}
}

func TestPlaidWithOneKeyNamesTheOther(t *testing.T) {
	client := newSharedClient(t, apptest.WithPlaidKeyValues(apptest.PlaidTestClientID, ""))

	provider := getPlaid(t, client)
	if provider.State != httpclient.ProviderStateNotConfigured {
		t.Fatalf("Plaid state with one key = %q, want not configured", provider.State)
	}
	if provider.Reason == nil || !strings.Contains(*provider.Reason, "MINA_PLAID_SECRET") || strings.Contains(*provider.Reason, "MINA_PLAID_CLIENT_ID") {
		t.Fatalf("reason = %v, want only the missing key", provider.Reason)
	}
	wantKeys := []httpclient.ProviderKey{{Name: "MINA_PLAID_CLIENT_ID", IsSet: true}, {Name: "MINA_PLAID_SECRET"}}
	if !reflect.DeepEqual(provider.Keys, wantKeys) {
		t.Fatalf("keys = %+v, want only the client id set", provider.Keys)
	}
}

func TestPlaidWithBothKeysIsReady(t *testing.T) {
	client := newSharedClient(t, apptest.WithPlaidKeys())

	provider := getPlaid(t, client)
	if provider.State != httpclient.ProviderStateReady || provider.Reason != nil || len(provider.Connections) != 0 {
		t.Fatalf("Plaid with both keys = %+v, want ready without a reason or connections", provider)
	}
}

func TestPlaidShowsItsHostSettingsAsTheSettingsReadDoes(t *testing.T) {
	const configFile = "[plaid]\nenvironment = \"production\"\nload_schedule_utc = \"0 6 * * *\"\n"
	for name, test := range map[string]struct {
		sources         apptest.SettingsSourceValues
		wantEnvironment string
		wantSchedule    string
		wantSource      httpclient.SettingSource
	}{
		"config file": {
			sources:         apptest.SettingsSourceValues{ConfigFile: configFile},
			wantEnvironment: "production", wantSchedule: "0 6 * * *", wantSource: httpclient.ConfigFile,
		},
		"environment over config file": {
			sources:         apptest.SettingsSourceValues{ConfigFile: configFile, EnvironmentPlaidEnvironment: "sandbox", EnvironmentPlaidLoadScheduleUTC: "0 7 * * *"},
			wantEnvironment: "sandbox", wantSchedule: "0 7 * * *", wantSource: httpclient.Environment,
		},
	} {
		t.Run(name, func(t *testing.T) {
			settingsSources, _ := apptest.WithSettingsSources(t, test.sources)
			client := newSharedClient(t, settingsSources, apptest.WithPlaidKeys())

			settings, err := client.REST().GetSettingsWithResponse(context.Background())
			requireSettingsResponse(t, err, settings.StatusCode(), settings.Body)
			group := settingsGroup(t, settings.JSON200.Groups, "plaid", "Plaid", 37)
			environment := settingsField(t, group.Fields, "plaid.environment", 10)
			if environment.Value != test.wantEnvironment || environment.Source != test.wantSource {
				t.Fatalf("Plaid environment = %+v, want %q from %q", environment, test.wantEnvironment, test.wantSource)
			}
			schedule := settingsField(t, group.Fields, "plaid.load_schedule_utc", 20)
			if schedule.Value != test.wantSchedule || schedule.Source != test.wantSource {
				t.Fatalf("Plaid load schedule = %+v, want %q from %q", schedule, test.wantSchedule, test.wantSource)
			}
			if provider := getPlaid(t, client); !reflect.DeepEqual(provider.Settings, group.Fields) {
				t.Fatalf("Plaid settings = %+v, want those of the settings read %+v", provider.Settings, group.Fields)
			}
			for _, key := range []string{apptest.PlaidTestClientID, apptest.PlaidTestSecret} {
				if bytes.Contains(settings.Body, []byte(key)) {
					t.Fatalf("settings read holds the Plaid key %q", key)
				}
			}
		})
	}
}

func TestPlaidListsPreparedConnections(t *testing.T) {
	mapped := map[string]any{"account": map[string]any{
		"id": 41, "created_at": "2026-05-01T08:00:00Z", "name": "checking:First", "first_day": "2026-06-01",
	}}
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConnections(
		apptest.PreparedPlaidConnection("first",
			apptest.PlaidBankAccount{AccountID: "first-checking", Name: "Everyday Checking", LastDigits: "0101", Type: "depository", Subtype: "checking", Mapping: mapped},
			apptest.PlaidBankAccount{AccountID: "first-card", Name: "Travel Card", LastDigits: "0202", Type: "credit", Subtype: "credit card", Mapping: map[string]any{"do_not_import": true}},
		),
		apptest.PreparedPlaidConnection("second",
			apptest.PlaidBankAccount{AccountID: "second-other", Name: "Something Else", Type: "other", Mapping: map[string]any{}},
		),
	))

	response, err := client.REST().GetProviderWithResponse(context.Background(), httpclient.ProviderIdPlaid)
	requireClientResponse(t, "read Plaid", err, response.StatusCode(), http.StatusOK, response.Body)
	accountGone := httpclient.ProviderMappingWaitingReasonAccountGone
	want := []httpclient.ProviderConnection{
		{
			Handle: "first", BankName: "Bank of first", Health: httpclient.ProviderConnectionHealthNotChecked,
			BankAccounts: []httpclient.ProviderBankAccount{
				{
					Handle: "first-checking-handle", Name: "Everyday Checking", LastDigits: apptest.StringPtr("0101"), Type: "depository", Subtype: apptest.StringPtr("checking"),
					Mapping: httpclient.ProviderBankAccountMapping{
						State: httpclient.ProviderBankAccountMappingStateMapped, AccountId: apptest.Int64Ptr(41), AccountName: apptest.StringPtr("checking:First"),
						FirstDay: apptest.DatePtr("2026-06-01"), WaitingReason: &accountGone,
					},
					BalanceComparison: &httpclient.ProviderBalanceComparison{State: httpclient.ProviderBalanceComparisonStateNotCompared},
				},
				{
					Handle: "first-card-handle", Name: "Travel Card", LastDigits: apptest.StringPtr("0202"), Type: "credit", Subtype: apptest.StringPtr("credit card"),
					Mapping: httpclient.ProviderBankAccountMapping{State: httpclient.ProviderBankAccountMappingStateDoNotImport},
				},
			},
		},
		{
			Handle: "second", BankName: "Bank of second", Health: httpclient.ProviderConnectionHealthNotChecked,
			BankAccounts: []httpclient.ProviderBankAccount{
				{Handle: "second-other-handle", Name: "Something Else", Type: "other", Mapping: httpclient.ProviderBankAccountMapping{State: httpclient.ProviderBankAccountMappingStateUndecided}},
			},
		},
	}
	if response.JSON200.State != httpclient.ProviderStateReady || !reflect.DeepEqual(response.JSON200.Connections, want) {
		t.Fatalf("Plaid = %s, want ready with connections %+v", response.Body, want)
	}
	for _, private := range []string{
		apptest.PlaidTestClientID, apptest.PlaidTestSecret,
		"access-token", "first-item", "second-item", "first-institution", "second-institution", "\"first-checking\"", "\"first-card\"", "\"second-other\"",
	} {
		if bytes.Contains(response.Body, []byte(private)) {
			t.Fatalf("Plaid answer holds %q: %s", private, response.Body)
		}
	}
}

func TestPlaidLeavesUnreadableConfigurationUntouched(t *testing.T) {
	for name, content := range map[string]string{
		"not JSON":         `{"version": 1, "document": {"connections": "from-the-file"`,
		"unknown version":  `{"version": 98765, "document": {"connections": []}}`,
		"undeclared field": `{"version": 1, "document": {"connections": [], "sign_ins": "from-the-file"}}`,
		"no access token":  `{"version": 1, "document": {"connections": [{"handle": "from-the-file", "item_id": "from-the-file"}]}}`,
		"no bank account handle": `{"version": 1, "document": {"connections": [
			{"handle": "from-the-file", "access_token": "from-the-file", "item_id": "from-the-file", "bank_accounts": [{"account_id": "from-the-file"}]}
		]}}`,
	} {
		t.Run(name, func(t *testing.T) {
			client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConfiguration(content))

			provider := getPlaid(t, client)
			if provider.State != httpclient.ProviderStateConfigurationUnreadable || len(provider.Connections) != 0 {
				t.Fatalf("Plaid = %+v, want unreadable configuration without connections", provider)
			}
			if provider.Reason == nil || *provider.Reason == "" {
				t.Fatal("unreadable configuration has no reason")
			}
			for _, stored := range []string{"from-the-file", "98765", "sign_ins"} {
				if strings.Contains(*provider.Reason, stored) {
					t.Fatalf("reason %q quotes %q from the file", *provider.Reason, stored)
				}
			}
			if got := string(client.PlaidConfiguration()); got != content {
				t.Fatalf("provider configuration = %q, want it unchanged", got)
			}
		})
	}
}

func TestPlaidLeavesOutConnectionsOfTheOtherEnvironment(t *testing.T) {
	production := apptest.PreparedPlaidConnection("production")
	production.Environment = "production"
	client := newSharedClient(t, apptest.WithPlaidKeys(), apptest.WithPlaidConnections(
		production, apptest.PreparedPlaidConnection("running"),
	))

	provider := getPlaid(t, client)
	if len(provider.Connections) != 1 || provider.Connections[0].Handle != "running" {
		t.Fatalf("connections = %+v, want only the one made in the running environment", provider.Connections)
	}
}

func TestPlaidInDemoLooksForNothing(t *testing.T) {
	client := newSharedClient(t, apptest.WithDemo(), apptest.WithPlaidKeys(), apptest.WithPlaidConfiguration("not JSON"))

	provider := getPlaid(t, client)
	if provider.State != httpclient.ProviderStateDemo || provider.Reason == nil || len(provider.Keys) != 0 || len(provider.Connections) != 0 {
		t.Fatalf("Plaid in demo = %+v, want demo without keys or connections", provider)
	}
}

func TestPlaidAnswersInAOneShotSession(t *testing.T) {
	client := newSharedClient(t,
		apptest.WithOneShotExecutionProfile(),
		apptest.WithDatabasePath(filepath.Join(t.TempDir(), "mina.duckdb")),
		apptest.WithPlaidKeys(),
		apptest.WithPlaidConnections(apptest.PreparedPlaidConnection("first")),
	)

	provider := getPlaid(t, client)
	if provider.State != httpclient.ProviderStateReady || len(provider.Connections) != 1 || provider.Connections[0].Handle != "first" {
		t.Fatalf("one-shot Plaid = %+v, want ready with the prepared connection", provider)
	}
}

func getPlaid(t *testing.T, client *apptest.Client) *httpclient.ProviderResponse {
	t.Helper()
	response, err := client.REST().GetProviderWithResponse(context.Background(), httpclient.ProviderIdPlaid)
	requireClientResponse(t, "read Plaid", err, response.StatusCode(), http.StatusOK, response.Body)
	return response.JSON200
}
