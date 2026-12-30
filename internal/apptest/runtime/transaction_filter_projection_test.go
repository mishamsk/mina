package runtime_test

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
	"github.com/oapi-codegen/nullable"
)

const (
	parityStoredDate    = "2024-03-12"
	parityProjectedDate = "2024-03-13"
)

// filterParityFixture holds one daily definition per transaction shape. Each has a stored expected occurrence on
// parityStoredDate and a projected one on parityProjectedDate, with the same records.
type filterParityFixture struct {
	client      *apptest.Client
	names       map[int64]string
	definitions map[string]int64
	refs        map[string]int64
}

type parityRecord struct {
	account, currency, amount, category, member, memo string
	tags                                              []string
}

func newFilterParityFixture(t *testing.T) filterParityFixture {
	t.Helper()
	client := newSharedClient(t, apptest.WithClock(apptest.NewFakeClock(apptest.Timestamp(parityStoredDate+"T12:00:00Z"))))
	scenario := client.Scenario()
	systems := fixedSystemAccounts(t, client)
	refs := map[string]int64{
		"checking": scenario.AccountWithCurrency("bank:Harbor:Checking", "USD").AccountId,
		"savings":  scenario.AccountWithCurrency("bank:Harbor:Savings", "USD").AccountId,
		"euros":    scenario.AccountWithCurrency("cash:Euros", "EUR").AccountId,
		"robin":    scenario.AccountWithType("people:Robin", httpclient.WritableAccountTypeParty).AccountId,
		"shop":     scenario.Account("shops:Corner").AccountId,
		"gym":      scenario.Account("shops:Gym").AccountId,
		"employer": scenario.Account("work:Studio").AccountId,
		"exchange": systems["system:exchange"].AccountId,
		"correct":  systems["system:correction"].AccountId,
		"Avery":    scenario.Member("Avery").MemberId,
		"Blake":    scenario.Member("Blake").MemberId,
	}
	for _, category := range []string{"Health:Gym", "Food:Groceries", "$housing"} {
		refs[category] = scenario.Category(category).CategoryId
	}
	refs["Work:Pay"] = scenario.CategoryWithIntent("Work:Pay", httpclient.CategoryEconomicIntentIncome).CategoryId
	for _, tag := range []string{"Goals:Fit", "Goals:Save"} {
		refs[tag] = scenario.Tag(tag).TagId
	}
	f := filterParityFixture{client: client, names: map[int64]string{}, definitions: map[string]int64{}, refs: refs}
	for _, definition := range []struct {
		name    string
		records []parityRecord
	}{
		{"spend", []parityRecord{
			{account: "checking", currency: "USD", amount: "-72", member: "Avery", memo: "Monthly dues", tags: []string{"Goals:Fit"}},
			{account: "gym", currency: "USD", amount: "54", category: "Health:Gym", tags: []string{"Goals:Fit", "Goals:Save"}},
			{account: "robin", currency: "USD", amount: "18"},
		}},
		{"refund", []parityRecord{{account: "checking", currency: "USD", amount: "5"}, {account: "shop", currency: "USD", amount: "-5", category: "$housing", member: "Blake"}}},
		{"income", []parityRecord{{account: "euros", currency: "EUR", amount: "50"}, {account: "employer", currency: "EUR", amount: "-50", category: "Work:Pay", member: "Blake"}}},
		{"clawback", []parityRecord{{account: "checking", currency: "USD", amount: "-7"}, {account: "employer", currency: "USD", amount: "7", category: "Work:Pay"}}},
		{"transfer", []parityRecord{{account: "checking", currency: "USD", amount: "-100", tags: []string{"Goals:Save"}}, {account: "savings", currency: "USD", amount: "100"}}},
		{"exchange", []parityRecord{
			{account: "checking", currency: "USD", amount: "-30"}, {account: "exchange", currency: "USD", amount: "30"},
			{account: "euros", currency: "EUR", amount: "25"}, {account: "exchange", currency: "EUR", amount: "-25"},
		}},
		{"adjustment", []parityRecord{{account: "checking", currency: "USD", amount: "3"}, {account: "correct", currency: "USD", amount: "-3"}}},
		{"mixed", []parityRecord{
			{account: "checking", currency: "USD", amount: "11"}, {account: "employer", currency: "USD", amount: "-20", category: "Work:Pay"},
			{account: "shop", currency: "USD", amount: "9", category: "Food:Groceries"},
		}},
	} {
		records := []httpclient.RecurringDefinitionRecordRequest{}
		for _, record := range definition.records {
			request := httpclient.RecurringDefinitionRecordRequest{AccountId: ptrTo(refs[record.account]), Currency: &record.currency, Amount: &record.amount}
			if record.category != "" {
				request.CategoryId = nullable.NewNullableWithValue(refs[record.category])
			}
			if record.member != "" {
				request.MemberId = nullable.NewNullableWithValue(refs[record.member])
			}
			if record.memo != "" {
				request.Memo = nullable.NewNullableWithValue(record.memo)
			}
			tags := []int64{}
			for _, tag := range record.tags {
				tags = append(tags, refs[tag])
			}
			request.TagIds = &tags
			records = append(records, request)
		}
		created := createRecurringDefinition(t, client, httpclient.RecurringDefinitionWriteRequest{
			Fqn: "Daily:" + definition.name, ScheduleRule: intervalRule(1, "DAY"), AnchorDate: apptest.Date(parityStoredDate), Records: &records,
		})
		f.names[created.JSON201.RecurringDefinitionId] = definition.name
		f.definitions[definition.name] = created.JSON201.RecurringDefinitionId
	}
	runRecurringCatchUp(t, client)
	return f
}

// matches lists the definitions whose stored and projected occurrences the expression picks.
func (f filterParityFixture) matches(t *testing.T, expression string) (stored []string, projected []string) {
	t.Helper()
	response, err := f.client.REST().ListTransactionsWithResponse(context.Background(), &httpclient.ListTransactionsParams{
		Filter: &expression, AnchorDate: apptest.DatePtr(parityProjectedDate), Offset: ptrTo(0), Limit: ptrTo(100),
	})
	requireClientResponse(t, expression, err, response.StatusCode(), http.StatusOK, response.Body)
	if got := int(response.JSON200.TotalCount); got != len(response.JSON200.Transactions) {
		t.Fatalf("%s: total_count = %d for %d transactions", expression, got, len(response.JSON200.Transactions))
	}
	for _, transaction := range response.JSON200.Transactions {
		name := f.names[*transaction.RecurringDefinitionId]
		switch transaction.InitiatedDate.Format("2006-01-02") {
		case parityStoredDate:
			stored = append(stored, name)
		case parityProjectedDate:
			projected = append(projected, name)
		default:
			t.Fatalf("%s: unexpected occurrence %+v", expression, transaction)
		}
	}
	slices.Sort(stored)
	slices.Sort(projected)
	return stored, projected
}

// require checks one expression and its negation against both forms of every definition.
func (f filterParityFixture) require(t *testing.T, expression string, stored string, projected string) {
	t.Helper()
	others := func(names []string) []string {
		return slices.DeleteFunc(slices.Sorted(maps.Values(f.names)), func(name string) bool { return slices.Contains(names, name) })
	}
	wantStored, wantProjected := strings.Fields(stored), strings.Fields(projected)
	slices.Sort(wantStored)
	slices.Sort(wantProjected)
	for _, check := range []struct {
		expression        string
		stored, projected []string
	}{
		{expression, wantStored, wantProjected},
		{"not (" + expression + ")", others(wantStored), others(wantProjected)},
	} {
		gotStored, gotProjected := f.matches(t, check.expression)
		if !reflect.DeepEqual(append([]string{}, gotStored...), append([]string{}, check.stored...)) {
			t.Errorf("%s: stored = %v, want %v", check.expression, gotStored, check.stored)
		}
		if !reflect.DeepEqual(append([]string{}, gotProjected...), append([]string{}, check.projected...)) {
			t.Errorf("%s: projected = %v, want %v", check.expression, gotProjected, check.projected)
		}
	}
}

func TestTransactionFilterMatchesStoredAndProjectedAlike(t *testing.T) {
	f := newFilterParityFixture(t)
	const all = "spend refund income clawback transfer exchange adjustment mixed"
	id := func(field string, name string) string { return fmt.Sprintf("%s:#%d", field, f.refs[name]) }

	for _, tc := range []struct{ expression, want string }{
		{`account:"bank:Harbor:Savings"`, "transfer"},
		{`account:"bank:Harbor:*"`, "spend refund clawback transfer exchange adjustment mixed"},
		{`account:"shops:*"`, "spend refund mixed"},
		{`account:"shop:*"`, ""},
		{`account:*`, all},
		{id("account", "robin"), "spend"},
		{`account:#9223372036854775807`, ""},
		{`category:"Health:Gym"`, "spend"},
		{`category:"Food:*"`, "mixed"},
		{`category:*`, "spend refund income clawback mixed"},
		{id("category", "Work:Pay"), "income clawback mixed"},
		{`category:$housing`, "refund"},
		{`category:"$housing"`, "refund"},
		{`tag:"Goals:Fit"`, "spend"},
		{`tag:"Goals:*"`, "spend transfer"},
		{`tag:*`, "spend transfer"},
		{id("tag", "Goals:Save"), "spend transfer"},
		{`member:Avery`, "spend"},
		{id("member", "Blake"), "refund income"},
		{`recurring_definition:"Daily:income"`, "income"},
		{`recurring_definition:"Daily:*"`, all},
		{`recurring_definition:*`, all},
		{fmt.Sprintf("recurring_definition:#%d", f.definitions["refund"]), "refund"},
		{`currency:EUR`, "income exchange"},
		{`currency:gbp`, ""},
		{`currency:"C::BTC"`, ""},
		{`role:expense`, "spend mixed"},
		{`role:refund`, "refund"},
		{`role:income`, "income mixed"},
		{`role:clawback`, "clawback"},
		{`role:exchange`, "exchange"},
		{`role:adjustment`, "adjustment"},
		{`role:balance`, all},
		{`class:spend`, "spend"},
		{`class:refund`, "refund"},
		{`class:income`, "income"},
		{`class:clawback`, "clawback"},
		{`class:transfer`, "transfer"},
		{`class:currency_exchange`, "exchange"},
		{`class:adjustment`, "adjustment"},
		{`class:mixed`, "mixed"},
		{`lifecycle:expected`, all},
		{`lifecycle:active`, ""},
		{`lifecycle:cancelled`, ""},
		{`settlement:not_applicable`, all},
		{`settlement:pending`, ""},
		{`settlement:posted`, ""},
		{`settlement:mixed`, ""},
		{`shape:spend`, "spend mixed"},
		{`shape:refund`, "refund"},
		{`shape:income`, "income mixed"},
		{`shape:clawback`, "clawback"},
		{`shape:adjustment`, "adjustment"},
		{`shape:exchange`, "exchange"},
		{`shape:transfer`, "spend transfer"},
		{`amount=54`, "spend"},
		{`amount=72`, ""},
		{`amount>50`, "spend transfer"},
		{`amount>=50`, "spend income transfer"},
		{`amount<5`, "adjustment"},
		{`amount<=5`, "refund adjustment"},
		{`amount=18..25`, "spend exchange mixed"},
		{`amount=50EUR`, "income"},
		{`amount=50USD`, ""},
		{`amount=18..25USD`, "spend mixed"},
		{`pending>=2000-01-01`, ""},
		{`posted<=2100-01-01`, ""},
		{`initiated>=2024-03-12`, all},
		{`initiated>2024-03-13`, ""},
		// Each term tests the whole transaction, so terms may match different records.
		{`account:"bank:Harbor:Checking" and category:"Health:Gym"`, "spend"},
		{`member:Avery and tag:"Goals:Save" and role:expense`, "spend"},
		{`category:"Work:Pay" and not class:mixed or tag:"Goals:Save"`, "spend income clawback transfer"},
		{`(class:refund or class:mixed) and amount<=9`, "refund mixed"},
	} {
		f.require(t, tc.expression, tc.want, tc.want)
	}

	// The two occurrences differ only in their dates and in the stored USD amount, which a projection never has.
	for _, tc := range []struct{ expression, stored, projected string }{
		{`initiated=2024-03-12`, all, ""},
		{`initiated>2024-03-12`, "", all},
		{`initiated>=+1d`, "", all},
		{`initiated<2024-03-13`, all, ""},
		{`initiated<=+0d`, all, ""},
		{`initiated="2024-03-13T01:00:00+02:00"`, all, ""},
		{`amount_usd=54`, "spend", ""},
		{`amount_usd>50`, "spend transfer", ""},
		{`amount_usd<=5`, "refund adjustment", ""},
	} {
		f.require(t, tc.expression, tc.stored, tc.projected)
	}
}

func TestTransactionFilterRefusalMessages(t *testing.T) {
	client := newSharedClient(t)
	for _, tc := range []struct{ expression, want string }{
		{`bogus>5`, `has unknown field "bogus" at byte 0`},
		{`role:expense and Tag:Trips`, `has unknown field "Tag" at byte 17`},
		{`currency:#1`, "field currency does not accept entity-ID literals at byte 9"},
		{`amount=#1`, "field amount does not accept entity-ID literals at byte 7"},
		{`tag:#0`, "entity-ID literal must use # followed by a positive base-10 integer at byte 4"},
		{`transaction:42`, "field transaction needs an ID literal such as #42 at byte 12"},
		{`record:"#42"`, "field record needs an ID literal such as #42 at byte 7"},
		{`record:*`, "field record needs an ID literal such as #42 at byte 7"},
		{`transaction=#42`, "field transaction only supports : membership terms at byte 0"},
		{`record:#-1`, "entity-ID literal must use # followed by a positive base-10 integer at byte 7"},
		{`memo>5`, "field memo only supports : to search and = to match exactly at byte 0"},
		{`memo:""`, "memo text must not be empty at byte 5"},
		{`memo=`, "memo text must not be empty at byte 5"},
		{`memo:#5`, "memo text starting with # must be quoted at byte 5"},
		{`memo:"a\b"`, "invalid quoted-value escape at byte"},
		{`memo:$(word)`, "at byte"},
		{`transaction:$(picked)`, "at byte"},
		{`category:`, `entity value "" must be a valid FQN at byte 0`},
		{`amount>1..2`, "field amount interval requires =lower..upper at byte 0"},
		{`amount=2..1`, "field amount interval lower bound must not exceed upper bound at byte 0"},
		{`amount=5US`, "amount currency suffix needs three letters or C:: followed by a token at byte 0"},
		{`amount_usd=5USD`, "field amount_usd does not support a currency suffix at byte 0"},
		{`not`, "expected a term at byte 3"},
		{`role:expense or or role:income`, "unexpected or at byte 16"},
		{`tag:(Trips)`, "at byte"},
		// A parenthesis ends an unquoted value, so no saved filter holds $(name) as a value.
		{`category:$(housing)`, "at byte"},
		{`member:$(who)`, "at byte"},
		{`currency:$(money)`, "at byte"},
		{`role:$(kind)`, "at byte"},
		{`amount>$(floor)`, "at byte"},
		{`initiated<=$(today)`, "at byte"},
		{`posted=$(dates.as_of)`, "at byte"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			response, err := client.REST().ListTransactionsWithResponse(context.Background(), &httpclient.ListTransactionsParams{Filter: &tc.expression})
			requireClientResponse(t, "refused filter", err, response.StatusCode(), http.StatusBadRequest, response.Body)
			if response.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest || !strings.Contains(response.JSON400.Error.Message, tc.want) {
				t.Fatalf("refusal = %q, want %q", response.JSON400.Error.Message, tc.want)
			}
		})
	}
}
