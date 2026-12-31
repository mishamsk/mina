package runtime_test

import (
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
	"github.com/oapi-codegen/nullable"
)

// filterLedger is one household ledger with a name for every transaction and record.
type filterLedger struct {
	client       *apptest.Client
	f            *semanticFixture
	transactions map[string]httpclient.Transaction
	records      map[string]int64
}

func newFilterLedger(t *testing.T) filterLedger {
	t.Helper()
	client := newSharedClient(t, apptest.WithClock(apptest.NewFakeClock(time.Date(2026, time.August, 15, 12, 0, 0, 0, time.UTC))))
	f := newSemanticFixture(t, client)
	ledger := filterLedger{client: client, f: f, transactions: map[string]httpclient.Transaction{}, records: map[string]int64{}}
	coast, home := client.Scenario().Tag("Trips:Coast").TagId, client.Scenario().Tag("Home").TagId
	avery, blake := client.Scenario().Member("Avery").MemberId, client.Scenario().Member("Blake").MemberId
	household := client.Scenario().Category("Household").CategoryId
	add := func(name, date string, parts []string, records ...httpclient.CreateJournalRecordRequest) {
		t.Helper()
		ledger.name(name, parts, createOverviewTransaction(t, client, date, records...))
	}
	with := func(entry httpclient.CreateJournalRecordRequest, member int64, memo string, tags ...int64) httpclient.CreateJournalRecordRequest {
		entry = withOverviewTags(entry, tags...)
		if member != 0 {
			entry.MemberId = &member
		}
		if memo != "" {
			entry.Memo = &memo
		}
		return entry
	}
	add("shop", "2026-06-01", []string{"paid", "food", "goods"},
		balanceRecord(f.checking.AccountId, "USD", "-120"),
		with(record(f.supermarket.AccountId, f.groceries.CategoryId, "USD", "80"), avery, "Weekly shop"),
		with(record(f.supermarket.AccountId, household, "USD", "40"), 0, "Birthday gift", home))
	add("dinner", "2026-06-10", []string{"paid", "meal", "lent"},
		with(balanceRecord(f.checking.AccountId, "USD", "-72"), 0, "", coast),
		with(record(f.restaurant.AccountId, f.expense.CategoryId, "USD", "54"), blake, ""),
		balanceRecord(f.jordan.AccountId, "USD", "18"))
	pending := balanceRecord(f.checking.AccountId, "USD", "1000")
	pending.Settlement = apptest.PendingSettlement()
	add("pay", "2026-08-10", []string{"in", "salary"}, pending, record(f.employer.AccountId, f.salary.CategoryId, "USD", "-1000"))
	add("market", "2026-07-01", []string{"paid", "food"},
		balanceRecord(f.cashEUR.AccountId, "EUR", "-25"), record(f.merchantA.AccountId, f.groceries.CategoryId, "EUR", "25"))
	dropped := balanceRecord(f.checking.AccountId, "USD", "-9")
	dropped.Settlement = apptest.PendingSettlement()
	add("void", "2026-07-20", []string{"paid", "food"}, dropped, record(f.supermarket.AccountId, f.groceries.CategoryId, "USD", "9"))
	cancelled, err := client.REST().CancelTransactionWithResponse(t.Context(), ledger.transactions["void"].TransactionId)
	requireClientResponse(t, "cancel", err, cancelled.StatusCode(), http.StatusOK, cancelled.Body)
	createRecurringDefinition(t, client, httpclient.RecurringDefinitionWriteRequest{
		Fqn: "Monthly:Box", ScheduleRule: intervalRule(1, "MONTH"), AnchorDate: apptest.Date("2026-08-05"),
		Records: &[]httpclient.RecurringDefinitionRecordRequest{
			{AccountId: &f.checking.AccountId, Currency: ptrTo("USD"), Amount: ptrTo("-30")},
			{AccountId: &f.supermarket.AccountId, Currency: ptrTo("USD"), Amount: ptrTo("30"), CategoryId: nullable.NewNullableWithValue(f.groceries.CategoryId)},
		},
	})
	runRecurringCatchUp(t, client)
	expected, err := client.REST().ListTransactionsWithResponse(t.Context(), &httpclient.ListTransactionsParams{Filter: ptrTo("lifecycle:expected")})
	requireClientResponse(t, "list expected", err, expected.StatusCode(), http.StatusOK, expected.Body)
	ledger.name("box", []string{"paid", "food"}, expected.JSON200.Transactions[0])
	return ledger
}

func (l filterLedger) name(name string, parts []string, transaction httpclient.Transaction) {
	l.transactions[name] = transaction
	for index, part := range parts {
		l.records[name+"."+part] = transaction.Records[index].RecordId
	}
}

// expand writes the IDs of {transaction} and {transaction.record} names.
func (l filterLedger) expand(text string) string {
	for name, id := range l.records {
		text = strings.ReplaceAll(text, "{"+name+"}", fmt.Sprint(id))
	}
	for name, transaction := range l.transactions {
		text = strings.ReplaceAll(text, "{"+name+"}", fmt.Sprint(transaction.TransactionId))
	}
	return text
}

const ledgerVariables = `
	{"id":"food","kind":"value","label":"Food","type":"text","value":"Food"},
	{"id":"spots","kind":"list","label":"Spots","type":"text","values":["Household","Food:Restaurants"]},
	{"id":"nothing","kind":"list","label":"Nothing","type":"text","values":[]},
	{"id":"people","kind":"list","label":"People","type":"text","values":["Avery","Blake"]},
	{"id":"word","kind":"value","label":"Word","type":"text","value":"SHOP"},
	{"id":"picked","kind":"list","label":"Picked","type":"integer","values":[{shop.food},{pay.salary}]},
	{"id":"trades","kind":"list","label":"Trades","type":"integer","values":[{dinner},{box}]},
	{"id":"one","kind":"value","label":"One","type":"integer","value":{shop}},
	{"id":"none","kind":"list","label":"None","type":"integer","values":[]},
	{"id":"cut","kind":"value","label":"Cut","type":"date","value":"2026-07-01"},
	{"id":"size","kind":"value","label":"Size","type":"decimal","value":"54"},
	{"id":"whole","kind":"value","label":"Whole","type":"integer","value":54}`

// picks lists the named rows a filter variable over transactions or records holds.
func (l filterLedger) picks(t *testing.T, over string, expression string) []string {
	t.Helper()
	names, column := map[string]string{}, "transaction_id"
	if over == "records" {
		column = "record_id"
		for name, id := range l.records {
			names[fmt.Sprint(id)] = name
		}
	} else {
		for name, transaction := range l.transactions {
			names[fmt.Sprint(transaction.TransactionId)] = name
		}
	}
	variables := fmt.Sprintf(`[{"id":"picks","kind":"filter","label":"Picks","over":%q,"expression":%s},%s]`, over, jsonText(l.expand(expression)), l.expand(ledgerVariables))
	response := previewVariables(t, l.client, variables, "SELECT "+column+" FROM picks")
	requireClientResponse(t, expression, nil, response.StatusCode(), http.StatusOK, response.Body)
	picked := []string{}
	for _, row := range response.JSON200.Rows {
		picked = append(picked, names[*row[0]])
	}
	slices.Sort(picked)
	return picked
}

// require checks what an expression picks, and that its negation picks everything else.
func (l filterLedger) require(t *testing.T, over string, expression string, want string) {
	t.Helper()
	all := slices.Sorted(maps.Keys(l.records))
	if over == "transactions" {
		all = slices.Sorted(maps.Keys(l.transactions))
	}
	wanted := strings.Fields(want)
	slices.Sort(wanted)
	if got := l.picks(t, over, expression); !slices.Equal(got, wanted) {
		t.Errorf("%s: %s picks %v, want %v", over, expression, got, wanted)
	}
	others := slices.DeleteFunc(all, func(name string) bool { return slices.Contains(wanted, name) })
	if got := l.picks(t, over, "not ("+expression+")"); !slices.Equal(got, others) {
		t.Errorf("%s: not (%s) picks %v, want %v", over, expression, got, others)
	}
}

func TestPageFilterVariableTestsEachRecord(t *testing.T) {
	l := newFilterLedger(t)
	for _, tc := range []struct{ expression, want string }{
		{`account:"banks:Chase:checking:Joint"`, "shop.paid dinner.paid pay.in void.paid box.paid"},
		{`account:"merchants:*"`, "shop.food shop.goods dinner.meal market.food void.food box.food"},
		{fmt.Sprintf("account:#%d", l.f.jordan.AccountId), "dinner.lent"},
		{`category:"Food:Groceries"`, "shop.food market.food void.food box.food"},
		{`category:"Food:*"`, "shop.food dinner.meal market.food void.food box.food"},
		{`category:"*"`, "shop.food shop.goods dinner.meal pay.salary market.food void.food box.food"},
		{`tag:"Trips:Coast"`, "dinner.paid"},
		{`tag:"Trips:*"`, "dinner.paid"},
		{`tag:"*"`, "dinner.paid shop.goods"},
		{`member:Avery`, "shop.food"},
		{`currency:EUR`, "market.paid market.food"},
		{`role:expense`, "shop.food shop.goods dinner.meal market.food void.food box.food"},
		{`role:balance and not account:"banks:*"`, "dinner.lent market.paid"},
		{`memo:"gift"`, "shop.goods"},
		{`memo="Weekly shop"`, "shop.food"},
		{`pending>=2026-01-01 and posted<1970-01-01`, ""},
		{`posted>=1970-01-01 and transaction:#{dinner}`, "dinner.paid dinner.lent"},
		{`record:#{shop.goods}`, "shop.goods"},
		{`transaction:#{dinner}`, "dinner.paid dinner.meal dinner.lent"},
		{`initiated<=2026-06-01`, "shop.paid shop.food shop.goods"},
		{`initiated>=-30d`, "void.paid void.food box.paid box.food pay.in pay.salary"},
		{`lifecycle:cancelled`, "void.paid void.food"},
		{`lifecycle:expected`, "box.paid box.food"},
		{`recurring_definition:"Monthly:Box"`, "box.paid box.food"},
		{`recurring_definition:"Monthly:*"`, "box.paid box.food"},
		{`class:income`, "pay.in pay.salary"},
		{`shape:transfer`, "dinner.paid dinner.meal dinner.lent"},
		{`settlement:pending and lifecycle:active`, "pay.in pay.salary"},
		{`amount=80`, "shop.food"},
		{`amount=40..54`, "shop.goods dinner.meal"},
		{`amount<30EUR`, "market.paid market.food"},
		{`amount_usd>=100`, "shop.paid pay.in pay.salary"},
		{`amount_usd<30`, "dinner.lent void.paid void.food"},
		// and means the same record.
		{`account:"banks:Chase:checking:Joint" and category:"Food:Groceries"`, ""},
		{`account:"merchants:Supermarket" and category:"Food:Groceries"`, "shop.food void.food box.food"},
		{`not memo:"gift" and transaction:#{shop}`, "shop.paid shop.food"},
	} {
		l.require(t, "records", tc.expression, tc.want)
	}
	l.require(t, "transactions", `account:"banks:Chase:checking:Joint" and category:"Food:Groceries"`, "shop void box")
	l.require(t, "transactions", `record:#{shop.goods}`, "shop")
}

func TestPageFilterVariableReadsNames(t *testing.T) {
	l := newFilterLedger(t)
	for _, tc := range []struct{ expression, records, transactions string }{
		{"category:$(food)", "shop.food dinner.meal market.food void.food box.food", "shop dinner market void box"},
		{"category:$(spots)", "shop.goods dinner.meal", "shop dinner"},
		{"category:$(nothing)", "", ""},
		{"member:$(people)", "shop.food dinner.meal", "shop dinner"},
		{"account:$(nothing) or tag:$(nothing) or member:$(nothing) or recurring_definition:$(nothing) or record:$(none) or transaction:$(none)", "", ""},
		{"memo:$(word)", "shop.food", "shop"},
		{"memo=$(word)", "", ""},
		{"record:$(picked)", "shop.food pay.salary", "shop pay"},
		{"transaction:$(trades)", "dinner.paid dinner.meal dinner.lent box.paid box.food", "dinner box"},
		{"transaction:$(one)", "shop.paid shop.food shop.goods", "shop"},
		{"initiated<$(cut)", "shop.paid shop.food shop.goods dinner.paid dinner.meal dinner.lent", "shop dinner"},
		{"initiated<=$(today)", strings.Join(slices.Sorted(maps.Keys(l.records)), " "), strings.Join(slices.Sorted(maps.Keys(l.transactions)), " ")},
		{"posted>=$(cut)", "market.paid", "market"},
		{"pending<=$(today)", "pay.in void.paid", "pay void"},
		{"amount=$(size)", "dinner.meal", "dinner"},
		{"amount_usd=$(whole)", "dinner.meal", "dinner"},
	} {
		l.require(t, "records", tc.expression, tc.records)
		l.require(t, "transactions", tc.expression, tc.transactions)
	}
}

func TestPageFilterVariableHoldsNamedValuesToTheRulesForLiterals(t *testing.T) {
	l := newFilterLedger(t)
	const amounts = "needs nonnegative decimals with at most 10 integer digits and 8 fractional digits"
	const gone = "transaction filters reference missing or inactive resource"
	for _, tc := range []struct{ term, typ, saved, input, want string }{
		{"memo:%s", "text", `"shop"`, "", "filter memo text must not be empty"},
		{"memo=%s", "text", `"shop"`, "", "filter memo text must not be empty"},
		{"amount>%s", "decimal", `"10"`, "-10", "filter field amount " + amounts},
		{"amount>%s", "integer", `10`, "-10", "filter field amount " + amounts},
		{"amount_usd<%s", "integer", `10`, "10000000000", "filter field amount_usd " + amounts},
		{"category:%s", "text", `"Food"`, "Food::Fish", `filter entity value "Food::Fish" must be a valid FQN`},
		{"record:%s", "integer", l.expand("{shop.food}"), "0", "filter field record needs positive IDs"},
		{"member:%s", "text", `"Avery"`, "", "filter member value must be a member name"},
		{"not member:%s", "text", `"Avery"`, "Nobody", gone},
	} {
		literal := "'" + tc.input + "'"
		if tc.typ != "text" {
			literal = tc.input
		}
		if tc.typ == "decimal" {
			literal = "CAST(" + tc.input + " AS DECIMAL(18,8))"
		}
		variables := "[" + strings.Join([]string{
			fmt.Sprintf(`{"id":"value","kind":"value","label":"V","type":%q,"value":%s}`, tc.typ, tc.saved),
			queryVariable("found", fmt.Sprintf(`"columns":{"value":%q}`, tc.typ), "SELECT "+literal+" AS value"),
			fmt.Sprintf(`{"id":"given","kind":"filter","label":"G","expression":%s}`, jsonText(fmt.Sprintf(tc.term, "$(value)"))),
			fmt.Sprintf(`{"id":"returned","kind":"filter","label":"R","expression":%s}`, jsonText(fmt.Sprintf(tc.term, "$(found.value)"))),
		}, ",") + "]"
		name := tc.term + " " + tc.input
		response := previewVariables(t, l.client, variables, "SELECT count(*) FROM given")
		requireClientResponse(t, name, nil, response.StatusCode(), http.StatusOK, response.Body)
		response = previewVariables(t, l.client, variables, "SELECT count(*) FROM given", "value="+tc.input)
		requireRequestError(t, "input "+name, response.StatusCode(), response.Body, http.StatusBadRequest, "invalid_request", `"message":`+strings.TrimSuffix(jsonText("variables[2].expression: "+tc.want), `"`))
		response = previewVariables(t, l.client, variables, "SELECT count(*) FROM returned")
		requireRequestError(t, "query "+name, response.StatusCode(), response.Body, http.StatusBadRequest, "invalid_request", `"message":`+strings.TrimSuffix(jsonText("variables[3].expression: "+tc.want), `"`))
	}

	saved, err := l.client.REST().PutPageWithBodyWithResponse(t.Context(), "custom_report", "application/json", strings.NewReader(reportPage(`[
		{"id":"least","kind":"value","label":"Least","type":"decimal","value":"-10"},{"id":"large","kind":"filter","label":"Large","expression":"amount>$(least)"}]`, "SELECT count(*) FROM large")))
	requireNoTransportError(t, "save a negative amount", err)
	requireRequestError(t, "save a negative amount", saved.StatusCode(), saved.Body, http.StatusBadRequest, "invalid_request", "variables[1].expression: filter field amount "+amounts)

	putPage(t, l.client, "custom_report", reportPage(`[
		{"id":"people","kind":"list","label":"People","type":"text","values":["Blake","Avery"]},{"id":"others","kind":"filter","label":"Others","expression":"not member:$(people)"}]`, "SELECT count(*) FROM others"))
	renamed, err := l.client.REST().UpdateMemberWithResponse(t.Context(), *l.transactions["shop"].Records[1].MemberId, httpclient.UpdateMemberRequest{Name: "Robin"})
	requireClientResponse(t, "rename", err, renamed.StatusCode(), http.StatusOK, renamed.Body)
	read := readReport(t, l.client)
	requireRequestError(t, "renamed member", read.StatusCode(), read.Body, http.StatusBadRequest, "invalid_request", "variables[1].expression: "+gone)
}

func TestPageSQLReadsFilterTables(t *testing.T) {
	l := newFilterLedger(t)
	variables := l.expand(`[
		{"id":"meals","kind":"filter","label":"Meals","expression":"category:\"Food:Restaurants\""},
		{"id":"groceries","kind":"filter","label":"Groceries","over":"records","expression":"category:$(paths) and initiated<=$(today)"},
		{"id":"coast","kind":"filter","label":"Coast","over":"records","expression":"tag:\"Trips:*\""},
		{"id":"paths","kind":"list","label":"Paths","type":"text","values":["Food:Groceries"]},
		{"id":"order","kind":"filter","label":"A keyword","expression":"transaction:#{pay}"}]`)
	for _, tc := range []struct{ query, want string }{
		// Whole transactions count all of a dinner of 54, not the 18 lent.
		{"SELECT sum(net_spend), count(*) FROM records WHERE transaction_id IN (SELECT transaction_id FROM meals)", "54.00000000 3"},
		// Records count one line of a split.
		{"SELECT sum(r.net_spend) FROM records r JOIN groceries USING (record_id) WHERE r.currency = 'USD'", "80.00000000"},
		// Expected and cancelled matches are in the filter table and not among active records.
		{"SELECT count(*), count(DISTINCT transaction_id) FROM groceries", "4 4"},
		{"SELECT count(*) FROM records JOIN groceries USING (record_id, transaction_id)", "2"},
		{"SELECT sum(net_spend), count(*) FROM records JOIN coast USING (record_id)", "NULL 1"},
		{"SELECT $today, list_contains($paths, 'Food:Groceries'), (SELECT count(*) FROM Meals), (SELECT count(*) FROM groceries), (SELECT count(*) FROM cpi)", "2026-08-15 true 1 4 0"},
		{`WITH chosen AS (SELECT transaction_id FROM meals UNION ALL SELECT transaction_id FROM "order") SELECT count(*) FROM chosen, unnest($paths) AS t(path) WHERE path <> ''`, "2"},
	} {
		response := previewVariables(t, l.client, variables, tc.query)
		requireClientResponse(t, tc.query, nil, response.StatusCode(), http.StatusOK, response.Body)
		if got := sqlRows(response.JSON200.Rows); got != tc.want {
			t.Errorf("%s = %q, want %q", tc.query, got, tc.want)
		}
	}
	for _, tc := range []struct{ query, want string }{
		{"SELECT $meals", "query: $meals is a table; read it by its name, meals"},
		{"SELECT * FROM paths", "query: paths is not a table; read it as $paths"},
		{"WITH meals AS (SELECT 1) SELECT * FROM meals", "query: CTE meals has the name of a page variable; rename the CTE"},
	} {
		response := previewVariables(t, l.client, variables, tc.query)
		requireRequestError(t, tc.query, response.StatusCode(), response.Body, http.StatusBadRequest, "invalid_request", tc.want)
	}
	response := previewVariables(t, l.client, variables, "SELECT 1", "meals=1")
	requireRequestError(t, "filter input", response.StatusCode(), response.Body, http.StatusBadRequest, "invalid_request", `input: \"meals\" is not a value variable`)
}

func TestPageSQLFollowsACorrectedSplit(t *testing.T) {
	client := newSharedClient(t)
	f := newSemanticFixture(t, client)
	household := client.Scenario().Category("Household").CategoryId
	line := func(categoryID int64, amount string) httpclient.CreateJournalRecordRequest {
		return record(f.supermarket.AccountId, categoryID, "USD", amount)
	}
	paid := balanceRecord(f.checking.AccountId, "USD", "-120")
	shop := createOverviewTransaction(t, client, "2026-05-04", paid, line(f.groceries.CategoryId, "80"), line(household, "40"))
	require := func(spending, lines string) {
		t.Helper()
		requireSQLRows(t, client, "SELECT category, sum(net_spend) FROM records WHERE role = 'expense' GROUP BY 1 ORDER BY 1", spending)
		requireVariableRows(t, client, `[{"id":"bought","kind":"filter","label":"Bought","over":"records","expression":"account:\"merchants:*\""}]`, "SELECT count(*) FROM bought", lines)
	}
	require("Food:Groceries 80.00000000 / Household 40.00000000", "2")

	// The receipt says 70 for groceries, and the other line was a lunch and a lamp.
	corrected, err := client.REST().ReplaceTransactionWithResponse(t.Context(), shop.TransactionId, &httpclient.ReplaceTransactionParams{IfMatch: shop.Etag}, httpclient.UpdateTransactionRequest{
		InitiatedDate: shop.InitiatedDate,
		Records: []httpclient.UpdateTransactionRequest_Records_Item{
			apptest.ExistingTransactionRecord(shop.Records[0].RecordId, paid),
			apptest.ExistingTransactionRecord(shop.Records[1].RecordId, line(f.groceries.CategoryId, "70")),
			apptest.NewTransactionRecord(line(f.expense.CategoryId, "20")),
			apptest.NewTransactionRecord(line(household, "30")),
		},
	})
	requireClientResponse(t, "correct the split", err, corrected.StatusCode(), http.StatusOK, corrected.Body)
	require("Food:Groceries 70.00000000 / Food:Restaurants 20.00000000 / Household 30.00000000", "3")
}

func TestPageFilterVariablesAreRejectedByField(t *testing.T) {
	client := newSharedClient(t)
	newSemanticFixture(t, client)
	filter := func(fields string) string {
		return `[{"id":"f","kind":"filter","label":"F",` + fields + `},{"id":"g","kind":"filter","label":"G","expression":"class:spend"},
			{"id":"day","kind":"value","label":"Day","type":"date","value":"2026-01-01"},{"id":"n","kind":"value","label":"N","type":"integer","value":1},
			{"id":"text","kind":"value","label":"Text","type":"text","value":"Food"},{"id":"texts","kind":"list","label":"Texts","type":"text","values":["Food"]},
			{"id":"ids","kind":"list","label":"Ids","type":"integer","values":[]}]`
	}
	expression := func(text string) string { return filter(`"expression":` + jsonText(text)) }
	const where = "variables[0].expression: filter "
	for _, tc := range []struct{ variables, want string }{
		{filter(`"over":"records"`), "variables[0].expression: is required"},
		{filter(`"expression":"class:spend","over":"accounts"`), "variables[0].over: must be transactions or records"},
		{filter(`"expression":"class:spend","sql":"SELECT 1"`), "variables[0].sql: is not a supported property"},
		{expression("class:lunch"), where + `field class has unknown value`},
		{expression("category:$(missing)"), where + "names $(missing), which is not a variable of the page, at byte 9"},
		{expression("category:$(g)"), where + "names $(g), another filter, at byte 9"},
		{expression("category:$(f)"), where + "names $(f), another filter, at byte 9"},
		{expression("category:$(n)"), where + "field category needs a text or a text list, and $(n) is of type integer at byte 9"},
		{expression("record:$(texts)"), where + "field record needs an integer or an integer list, and $(texts) is of type text list at byte 7"},
		{expression("memo:$(texts)"), where + "field memo needs a text, and $(texts) is of type text list at byte 5"},
		{expression("initiated<$(n)"), where + "field initiated needs a date, and $(n) is of type integer at byte 10"},
		{expression("amount=$(day)"), where + "field amount needs a decimal or an integer, and $(day) is of type date at byte 7"},
		{expression("amount=$(ids)"), where + "field amount needs a decimal or an integer, and $(ids) is of type integer list at byte 7"},
		{expression("currency:$(text)"), where + "field currency takes no $(name) at byte 9"},
		{expression("class:$(text)"), where + "field class takes no $(name) at byte 6"},
		{expression("amount=$(n)..5"), where + "needs $(name) alone as the whole value at byte 7"},
		{expression("amount=$(n)USD"), where + "needs $(name) alone as the whole value at byte 7"},
		{expression("category:$(Text)"), where + "needs $(name) alone as the whole value at byte 9"},
		{expression("category:$(text"), where + "has an unclosed $( name at byte 9"},
		{expression("category=$(text)"), where + "field category only supports : membership terms at byte 0"},
		{expression("initiated:$(day)"), where + "field initiated requires"},
	} {
		want := `"message":"` + strings.ReplaceAll(tc.want, `"`, `\"`)
		saved, err := client.REST().PutPageWithBodyWithResponse(t.Context(), "custom_report", "application/json", strings.NewReader(reportPage(tc.variables, "SELECT 1")))
		requireNoTransportError(t, "put "+tc.variables, err)
		requireRequestError(t, "save "+tc.variables, saved.StatusCode(), saved.Body, http.StatusBadRequest, "invalid_request", want)
		preview, err := client.REST().PreviewSQLWidgetWithBodyWithResponse(t.Context(), "application/json", strings.NewReader(`{"query":"SELECT 1","display":"table","variables":`+tc.variables+`}`))
		requireNoTransportError(t, "preview "+tc.variables, err)
		requireRequestError(t, "preview "+tc.variables, preview.StatusCode(), preview.Body, http.StatusBadRequest, "invalid_request", want)
	}
}

func TestPageKeepsTheReferencesOfItsFilterVariables(t *testing.T) {
	l := newFilterLedger(t)
	definition := func(housing string) string {
		return l.expand(`{"id":"custom_report","title":"Report","variables":[
			{"id":"paths","kind":"list","label":"Paths","type":"text","values":["Household","` + housing + `"]},
			{"id":"picked","kind":"value","label":"Picked","type":"integer","value":{dinner.meal}},
			{"id":"goods","kind":"filter","label":"Goods","over":"records","expression":"category:$(paths) or not record:$(picked) or not record:$(only) or not record:$(several)"},
			{"id":"only","kind":"list","label":"Only","type":"integer","values":[{dinner.paid}]},
			{"id":"several","kind":"list","label":"Several","type":"integer","values":[{dinner.lent},{shop.food}]},
			{"id":"meals","kind":"filter","label":"Meals","expression":"category:\"Food:Restaurants\" and not tag:\"Home\""},
			{"id":"food","kind":"value","label":"Food","type":"text","value":"Food"},
			{"id":"eaten","kind":"filter","label":"Eaten","over":"records","expression":"category:$(food)"},
			{"id":"rest","kind":"filter","label":"Rest","over":"records","expression":"not category:$(food) and not record:$(dinner)"},
			{"id":"dinner","kind":"list","label":"Dinner","type":"integer","values":[{dinner.meal},{dinner.paid}]}],
			"widgets":[
			{"id":"eaten","kind":"sql","config":{"query":"SELECT count(*) FROM eaten","display":"table"}},
			{"id":"rest","kind":"sql","config":{"query":"SELECT count(*) FROM rest","display":"table"}},
			{"id":"name","kind":"sql","config":{"query":"SELECT $food","display":"table"}},
			{"id":"sums","kind":"sql","config":{"query":"SELECT count(*) FROM goods","display":"table"}},
			{"id":"meals","kind":"sql","config":{"query":"SELECT count(*) FROM meals","display":"table"}},
			{"id":"plain","kind":"sql","config":{"query":"SELECT count(*) FROM records","display":"table"}}]}`)
	}
	response, err := l.client.REST().PutPageWithBodyWithResponse(t.Context(), "custom_report", "application/json", strings.NewReader(definition("Attic")))
	requireNoTransportError(t, "put", err)
	requireRequestError(t, "missing path", response.StatusCode(), response.Body, http.StatusBadRequest, "invalid_request", `variables[0].values[1]: category path \"Attic\" has no active category at or under it`)
	preview := previewVariables(t, l.client, `[{"id":"gym","kind":"filter","label":"Gym","expression":"category:\"Health:*\""}]`, "SELECT 1")
	requireRequestError(t, "preview missing path", preview.StatusCode(), preview.Body, http.StatusBadRequest, "invalid_request", `variables[0].expression: category path \"Health\" has no active category at or under it`)
	if notices := putPage(t, l.client, "custom_report", definition("Food")).Notices; len(notices) != 0 {
		t.Fatalf("notices on save = %+v", notices)
	}

	deleted, err := l.client.REST().DeleteTransactionWithResponse(t.Context(), l.transactions["dinner"].TransactionId)
	requireClientResponse(t, "delete", err, deleted.StatusCode(), http.StatusNoContent, deleted.Body)
	moved, err := l.client.REST().RestructureCategoriesWithResponse(t.Context(), httpclient.RestructureRequest{FromFqn: "Food", ToFqn: "Eating"})
	requireClientResponse(t, "move", err, moved.StatusCode(), http.StatusOK, moved.Body)
	const whole = "; under not, the filter can match every row"
	want := []httpclient.PageNotice{
		{WidgetId: "sums", Field: "variables[0].values[1]", Message: `category path "Food" has no active category at or under it`, Reference: "the missing category group “Food”."},
		{WidgetId: "sums", Field: "variables[1].value", Message: l.expand("record #{dinner.meal} does not exist") + whole, Reference: "a missing record. This condition can match every record."},
		{WidgetId: "sums", Field: "variables[3].values[0]", Message: l.expand("record #{dinner.paid} does not exist") + whole, Reference: "a missing record. This condition can match every record."},
		{WidgetId: "sums", Field: "variables[4].values[0]", Message: l.expand("record #{dinner.lent} does not exist"), Reference: "a missing record."},
		{WidgetId: "meals", Field: "variables[5].expression", Message: `category "Food:Restaurants" is not active`, Reference: "the missing category “Food:Restaurants”."},
		{WidgetId: "eaten", Field: "variables[6].value", Message: `category path "Food" has no active category at or under it`, Reference: "the missing category group “Food”."},
		{WidgetId: "rest", Field: "variables[6].value", Message: `category path "Food" has no active category at or under it` + whole, Reference: "the missing category group “Food”. This condition can match every record."},
		{WidgetId: "rest", Field: "variables[9].values[0]", Message: l.expand("record #{dinner.meal} does not exist") + whole, Reference: "a missing record. This condition can match every record."},
		{WidgetId: "rest", Field: "variables[9].values[1]", Message: l.expand("record #{dinner.paid} does not exist") + whole, Reference: "a missing record. This condition can match every record."},
	}
	if notices := getPage(t, l.client, "custom_report", nil).Notices; !reflect.DeepEqual(notices, want) {
		t.Errorf("notices = %+v, want %+v", notices, want)
	}
	if read := readReport(t, l.client); read.StatusCode() != http.StatusOK || sqlRows(read.JSON200.Rows) == "0" {
		t.Errorf("a missing path and ID still read: %d %s", read.StatusCode(), read.Body)
	}
	failed, err := l.client.REST().GetSQLWidgetDataWithResponse(t.Context(), "custom_report", "meals", nil)
	requireNoTransportError(t, "read meals", err)
	requireRequestError(t, "missing exact name", failed.StatusCode(), failed.Body, http.StatusBadRequest, "invalid_request", "variables[5].expression: transaction filters reference missing or inactive resource")
}
