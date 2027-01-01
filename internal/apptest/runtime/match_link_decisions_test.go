package runtime_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestMatchLinksMergeABillWithItsBankLine(t *testing.T) {
	household := newMatchLinkHousehold(t)
	household.recurs("Bills:Power", "2026-08-05", side{account: household.checking, amount: "-60"}, side{account: household.grocer, category: &household.food, amount: "60"})
	power := bankLine("power", bankChecking, "66", "2026-08-07")
	power.AuthorizedDate = "2026-08-06"
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{power}})
	household.requireLinks("expected_bill proposed not exact close_amount: checking:Everyday -66 #power ~ checking:Everyday -60 of 2026-08-05")

	merged := household.requireMerged(household.linkOf("power"))
	household.requireBooks("2026-08-06: checking:Everyday -66 posted 2026-08-07 reconciled #power | expense:Grocer 66 [Food] reconciled")
	bill, index := household.line("power")
	if bill.RecurringDefinitionId == nil || bill.Records[index].Source != httpclient.RecurringTemplate || textOf(bill.Records[index].ImportDetails.Description) != "Bank says power" {
		t.Fatalf("merged bill = %+v, want its recurring definition and source kept beside the bank's details", bill)
	}
	power.Amount = "70"
	household.requireCounts(household.load(changed(power)), 0, 1, 0)
	followed := "checking:Everyday -70 posted 2026-08-07 reconciled #power | expense:Grocer 70 [Food] reconciled"
	household.requireBooks("2026-08-06: " + followed)

	household.splitLink(merged)
	apart := []string{
		"2026-08-06: checking:Everyday -70 posted 2026-08-07 reconciled | expense:Grocer 70 [Food] reconciled",
		"2026-08-06: checking:Everyday -70 posted 2026-08-07 #power | system:suspense 70",
	}
	household.requireBooks(apart...)
	household.requireCounts(household.loadHistory(apptest.PlaidPage{Added: []apptest.PlaidLine{power}}, apptest.PlaidPage{}), 0, 0, 0)
	household.requireBooks(apart...)
	household.requireLinks("expected_bill rejected not exact close_amount: checking:Everyday -70 #power ~ checking:Everyday -70 of 2026-08-06")

	household.recurs("Bills:Water", "2026-08-14", side{account: household.checking, amount: "-35"}, side{account: household.grocer, category: &household.food, amount: "35"})
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("water, dated tomorrow", bankChecking, "35", "2026-08-15")}})
	household.requireMerged(household.linkOf("water"))
	household.requireBooks(append(apart, "2026-08-15: checking:Everyday -35 posted 2026-08-15 reconciled #water, dated tomorrow | expense:Grocer 35 [Food] reconciled")...)
	household.requireCounts(household.load(apptest.PlaidPage{Removed: []string{"water, dated tomorrow"}}), 0, 0, 1)
	household.requireBooks(apart...)
	household.requireReopens()
}

func TestMatchLinksValueABillOnTheBanksDay(t *testing.T) {
	household := newMatchLinkHousehold(t)
	createExchangeRate(t, household.Client, "USD", "EUR", "2.00000000", "2026-08-05T00:00:00Z")
	createExchangeRate(t, household.Client, "USD", "EUR", "4.00000000", "2026-08-07T00:00:00Z")
	euros := household.Scenario().AccountWithCurrency("checking:Euro", "EUR")
	setPlaidMapping(t, household.Client, mapTo("bank", bankChecking+"-handle", euros.AccountId, "2026-06-01"))
	household.recurs("Bills:Rent", "2026-08-05", side{account: euros, amount: "-60", currency: "EUR"}, side{account: household.grocer, category: &household.food, amount: "60", currency: "EUR"})
	rent := bankLine("rent", bankChecking, "60", "2026-08-07")
	rent.Currency = "EUR"
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{rent}})

	household.requireMerged(household.linkOf("rent"))
	bill, index := household.line("rent")
	if usd := textOf(bill.Records[index].AmountUsd); usd != "-15.00000000" {
		t.Fatalf("amount_usd of the bill = %s, want the bank's day to value it at -15.00000000", usd)
	}
	household.requireReopens()
}

func TestMatchLinksMergeATypedEntryWithItsBankLine(t *testing.T) {
	household := newMatchLinkHousehold(t)
	market := household.Scenario().Account("expense:Market")
	tag, member := household.Scenario().Tag("Outing"), household.Scenario().Member("Robin")
	household.enter("2026-08-05",
		side{account: household.card, amount: "-30", settles: true},
		side{account: household.grocer, category: &household.food, amount: "10"}, side{account: market, category: &household.food, amount: "20"},
	)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("lunch", bankCard, "33", "2026-08-03")}})
	plain, bank := household.line("lunch")
	other := side{account: market, category: &household.food, amount: "33"}.record()
	other.TagIds, other.MemberId, other.Memo = &[]int64{tag.TagId}, &member.MemberId, recurringStringPtr("With friends")
	household.replace(plain, []httpclient.UpdateTransactionRequest_Records_Item{
		apptest.ExistingTransactionRecord(plain.Records[bank].RecordId, retainedRecord(plain.Records[bank])), apptest.NewTransactionRecord(other),
	})

	link := household.linkOf("lunch")
	discards := httpclient.MatchLinkDiscards{
		AccountIds: []int64{market.AccountId}, CategoryIds: []int64{household.food.CategoryId}, TagIds: []int64{tag.TagId},
		MemberIds: []int64{member.MemberId}, Memos: []string{"With friends"},
	}
	if !reflect.DeepEqual(link.Discards, discards) {
		t.Fatalf("discards = %+v, want %+v", link.Discards, discards)
	}
	merged := household.requireMerged(link)
	household.requireBooks("2026-08-03: card:Travel -33 posted 2026-08-03 #lunch | expense:Grocer 10 [Food] | expense:Market 20 [Food] | system:suspense 3")

	household.splitLink(merged)
	apart := []string{
		"2026-08-03: card:Travel -33 posted 2026-08-03 | expense:Grocer 10 [Food] | expense:Market 20 [Food] | system:suspense 3",
		"2026-08-03: card:Travel -33 posted 2026-08-03 #lunch | system:suspense 33",
	}
	household.requireBooks(apart...)
	household.requireCounts(household.load(apptest.PlaidPage{}), 0, 0, 0)
	household.requireBooks(apart...)
	for _, operation := range []string{"replaceTransaction", "approveMatchLinks", "splitMatchLink"} {
		entries := listAPIAuditEntries(t, household.Client, &httpclient.ListAPIAuditEntriesParams{OperationId: &operation}).Entries
		logged, err := json.Marshal(entries)
		if err != nil || len(entries) != 1 || !strings.Contains(string(logged), `"import_details"`) || strings.Contains(string(logged), `"raw_payload"`) {
			t.Fatalf("%d audit entries of %s = %s (%v), want one with the bank's details and without the raw payload", len(entries), operation, logged, err)
		}
	}
	household.requireReopens()
}

func TestMatchLinksLeaveTheAmountsOfAnExchange(t *testing.T) {
	household := newMatchLinkHousehold(t)
	exchange := household.systemAccount("system:exchange")
	household.enter("2026-08-03",
		side{account: household.card, amount: "-50", settles: true}, side{account: exchange, amount: "50"}, side{account: exchange, amount: "-45", currency: "EUR"},
		side{account: household.Scenario().AccountWithCurrency("wallet:Euros", "EUR"), amount: "45", currency: "EUR", settles: true},
	)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("exchange", bankCard, "52", "2026-08-04")}})

	household.requireMerged(household.linkOf("exchange"))
	household.requireBooks("2026-08-04: card:Travel -50 posted 2026-08-04 #exchange | system:exchange 50 | system:exchange -45 EUR | wallet:Euros 45 EUR posted 2026-08-03")
	household.requireReopens()
}

func TestMatchLinksLoseOneSideOfAnExchange(t *testing.T) {
	household := newMatchLinkHousehold(t)
	euro, exchange := household.Scenario().AccountWithCurrency("card:Euro", "EUR"), household.systemAccount("system:exchange")
	setPlaidMapping(t, household.Client, mapTo("bank", bankCard+"-handle", euro.AccountId, "2026-06-01"))
	household.enter("2026-08-03",
		side{account: household.checking, amount: "-50", settles: true}, side{account: exchange, amount: "50"},
		side{account: exchange, amount: "-45", currency: "EUR"}, side{account: euro, amount: "45", currency: "EUR", settles: true},
	)
	sold, bought := bankLine("sold", bankChecking, "50", "2026-08-03"), bankLine("bought", bankCard, "-45", "2026-08-03")
	bought.Currency = "EUR"
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{sold, bought}})
	links := household.links()
	household.requireMerged(links[0])
	household.requireMerged(links[1])

	household.requireCounts(household.load(apptest.PlaidPage{Removed: []string{"bought"}}), 0, 0, 1)
	household.requireBooks("2026-08-03: checking:Everyday -50 posted 2026-08-03 #sold | system:suspense 50")
	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bought}}), 1, 0, 0)
	household.requireMerged(household.linkOf("bought"))
	household.requireBooks("2026-08-03: checking:Everyday -50 posted 2026-08-03 #sold | card:Euro 45 EUR posted 2026-08-03 #bought | system:suspense 50 | system:suspense -45 EUR")
	household.requireReopens()
}

func TestMatchLinksMergeBothSidesOfARecurringTransfer(t *testing.T) {
	household := newMatchLinkHousehold(t)
	household.recurs("Savings:Card", "2026-08-10", side{account: household.checking, amount: "-200"}, side{account: household.card, amount: "200"})
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		bankLine("out", bankChecking, "200", "2026-08-10"), bankLine("in", bankCard, "-200", "2026-08-11"),
	}})
	household.requireLinks(
		"expected_bill proposed exact equal_amount: checking:Everyday -200 #out ~ checking:Everyday -200 of 2026-08-10",
		"transfer proposed exact equal_amount: checking:Everyday -200 #out ~ card:Travel 200 #in",
		"expected_bill proposed exact equal_amount: card:Travel 200 #in ~ card:Travel 200 of 2026-08-10",
	)

	// The first approval confirms the bill, and the second line has a typed entry to match from then on.
	proposed := household.links()
	result := household.approve(proposed[0], proposed[2])
	household.requireSkipped(result, httpclient.MatchLinkSkippedNoLongerMatches)
	household.requireBooks(
		"2026-08-10: checking:Everyday -200 posted 2026-08-10 reconciled #out | card:Travel 200 posted 2026-08-10 reconciled",
		"2026-08-11: card:Travel 200 posted 2026-08-11 #in | system:suspense -200",
	)
	household.findLinks()
	approved := "expected_bill approved exact equal_amount: checking:Everyday -200 of 2026-08-10 ~ checking:Everyday -200 #out"
	household.requireLinks(approved, "typed_entry proposed exact equal_amount: card:Travel 200 #in ~ card:Travel 200 of 2026-08-10")

	household.requireMerged(household.linkOf("in"))
	household.requireBooks("2026-08-11: checking:Everyday -200 posted 2026-08-10 reconciled #out | card:Travel 200 posted 2026-08-11 reconciled #in")
	household.requireLinks(approved, "typed_entry approved exact equal_amount: card:Travel 200 of 2026-08-11 ~ card:Travel 200 #in")
	household.requireReopens()
}

func TestMatchLinksMergeATransfer(t *testing.T) {
	household := newMatchLinkHousehold(t)
	out, in := bankLine("out", bankChecking, "200", "2026-08-10"), bankLine("in", bankCard, "-200", "2026-08-11")
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{out, in}})
	merged := household.requireMerged(household.linkOf("out"))
	household.requireLinks("transfer approved exact equal_amount: checking:Everyday -200 #out ~ card:Travel 200 #in")
	household.requireBooks("2026-08-10: checking:Everyday -200 posted 2026-08-10 #out | card:Travel 200 posted 2026-08-11 #in")

	household.reconcileLine("out")
	out.Amount = "210"
	household.requireCounts(household.load(changed(out)), 0, 1, 0)
	household.requireBooks("2026-08-10: checking:Everyday -210 posted 2026-08-10 #out | card:Travel 200 posted 2026-08-11 reconciled #in | system:suspense 10")

	in.Amount = "-210"
	household.requireCounts(household.load(changed(in)), 0, 1, 0)
	household.requireBooks("2026-08-10: checking:Everyday -210 posted 2026-08-10 #out | card:Travel 210 posted 2026-08-11 #in")

	household.splitLink(merged)
	apart := []string{
		"2026-08-10: checking:Everyday -210 posted 2026-08-10 #out | system:suspense 210",
		"2026-08-11: card:Travel 210 posted 2026-08-11 #in | system:suspense -210",
	}
	household.requireBooks(apart...)
	household.requireCounts(household.loadHistory(apptest.PlaidPage{Added: []apptest.PlaidLine{out, in}}, apptest.PlaidPage{}), 0, 0, 0)
	household.requireBooks(apart...)
	household.requireLinks("transfer rejected exact equal_amount: checking:Everyday -210 #out ~ card:Travel 210 #in")
	household.requireReopens()
}

func TestMatchLinksLeaveATransferThatAPersonDeletedOrCancelled(t *testing.T) {
	household := newMatchLinkHousehold(t)
	out, in := bankLine("out", bankChecking, "200", "2026-08-10"), bankLine("in", bankCard, "-200", "2026-08-10")
	heldOut, heldIn := bankLine("held out", bankChecking, "300", "2026-08-10"), bankLine("held in", bankCard, "-300", "2026-08-10")
	out.Pending, in.Pending, heldOut.Pending, heldIn.Pending = true, true, true, true
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{out, in, heldOut, heldIn}})
	household.requireMerged(household.linkOf("out"))
	household.requireMerged(household.linkOf("held out"))
	household.requireCounts(household.load(apptest.PlaidPage{Removed: []string{"in", "held in"}}), 0, 0, 2)
	household.deleteLine("out")
	household.cancelLine("held out")
	cancelled := "2026-08-10 cancelled: checking:Everyday -300 pending 2026-08-10 #held out | system:suspense 300"
	household.requireBooks(cancelled)
	links := household.links()

	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{out, in, heldOut, heldIn}}), 2, 0, 0)
	household.requireBooks(
		cancelled,
		"2026-08-10: card:Travel 200 pending 2026-08-10 #in | system:suspense -200",
		"2026-08-10: card:Travel 300 pending 2026-08-10 #held in | system:suspense -300",
	)
	if after := household.links(); !reflect.DeepEqual(after, links) {
		t.Fatalf("match links = %+v, want no new one: %+v", after, links)
	}
	household.requireReopens()
}

func TestMatchLinksBringBackBothSidesOfATransferTakenBackInTwoLoads(t *testing.T) {
	household := newMatchLinkHousehold(t)
	out, in := bankLine("out", bankChecking, "200", "2026-08-10"), bankLine("in", bankCard, "-200", "2026-08-11")
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{out, in}})
	household.requireMerged(household.linkOf("out"))
	household.reconcileLine("in")
	household.requireCounts(household.load(apptest.PlaidPage{Removed: []string{"out"}}), 0, 0, 1)
	household.requireBooks("2026-08-10: card:Travel 200 posted 2026-08-11 #in | system:suspense -200")
	household.requireCounts(household.load(apptest.PlaidPage{Removed: []string{"in"}}), 0, 0, 1)
	household.requireBooks()

	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{out, in}}), 2, 0, 0)
	household.requireBooks(
		"2026-08-10: checking:Everyday -200 posted 2026-08-10 #out | system:suspense 200",
		"2026-08-11: card:Travel 200 posted 2026-08-11 #in | system:suspense -200",
	)
	leg := "a line taken back from the transaction of 2026-08-10"
	household.requireLinks(
		"transfer approved exact equal_amount: "+leg+" ~ card:Travel 200 of 2026-08-10",
		"possible_duplicate proposed exact bank_deleted: checking:Everyday -200 #out ~ "+leg,
		"transfer proposed exact equal_amount: checking:Everyday -200 #out ~ card:Travel 200 #in",
		"possible_duplicate proposed exact bank_deleted: card:Travel 200 #in ~ card:Travel 200 of 2026-08-10",
	)

	links := household.links()
	household.requireMerged(links[1])
	household.requireMerged(links[3])
	household.requireBooks("2026-08-10: checking:Everyday -200 posted 2026-08-10 #out | card:Travel 200 posted 2026-08-11 #in")
	household.requireReopens()
}

func TestMatchLinksLeaveALegApartFromItsOwnTransaction(t *testing.T) {
	household := newMatchLinkHousehold(t)
	out, in := bankLine("out", bankChecking, "200", "2026-08-10"), bankLine("in", bankCard, "-200", "2026-08-11")
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{out, in}})
	household.requireMerged(household.linkOf("out"))
	household.load(apptest.PlaidPage{Removed: []string{"in"}})
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{in}})
	household.requireMerged(household.links()[1])

	household.load(apptest.PlaidPage{Removed: []string{"out"}})
	leg := "a line taken back from the transaction of 2026-08-10"
	household.requireLinks("transfer approved exact equal_amount: "+leg+" ~ "+leg, "transfer approved exact equal_amount: "+leg+" ~ card:Travel 200 #in")
	household.requireReopens()
}

func TestMatchLinksBringBackTheWorkOfADeletedLine(t *testing.T) {
	household := newMatchLinkHousehold(t)
	gifts := household.Scenario().CategoryWithIntent("Gifts", httpclient.CategoryEconomicIntentExpense)
	pending, posted := pendingAndPosted()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{pending}})
	household.categorize("pending", httpclient.Reconciled, "",
		side{account: household.grocer, category: &household.food, amount: "30"}, side{account: household.grocer, category: &gifts, amount: "10"})
	household.requireCounts(household.load(apptest.PlaidPage{Removed: []string{"pending"}}), 0, 0, 1)
	deleteCategory(t, household.Client, gifts.CategoryId)

	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{posted}}), 1, 0, 0)
	plain := "2026-08-08: card:Travel -40 posted 2026-08-10 #posted | system:suspense 40"
	household.requireBooks(plain)
	household.requireLinks("possible_duplicate proposed exact bank_deleted: card:Travel -40 #posted ~ card:Travel -40 of 2026-08-08")

	merged := household.requireMerged(household.linkOf("posted"))
	household.requireBooks("2026-08-08: card:Travel -40 pending 2026-08-08 posted 2026-08-10 #posted | expense:Grocer 30 [Food] reconciled | system:suspense 10")
	household.requireCounts(household.loadHistory(apptest.PlaidPage{Added: []apptest.PlaidLine{posted}}, apptest.PlaidPage{}), 0, 0, 0)
	household.splitLink(merged)
	household.requireBooks(plain)
	household.requireLinks("possible_duplicate rejected exact bank_deleted: card:Travel -40 #posted ~ card:Travel -40 of 2026-08-08")
	household.requireReopens()
}

func TestMatchLinksMergeAPossibleDuplicate(t *testing.T) {
	household := newMatchLinkHousehold(t)
	retired, current := bankLine("retired", bankChecking, "90", "2026-08-03"), bankLine("current", bankChecking, "90", "2026-08-01")
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{retired}})
	household.replaceSuspense(http.StatusOK, household.grocer, &household.food, "retired")
	household.loadHistory(apptest.PlaidPage{Added: []apptest.PlaidLine{current}}, apptest.PlaidPage{})

	merged := household.requireMerged(household.linkOf("current"))
	household.requireLinks("possible_duplicate approved exact left_out: checking:Everyday -90 #retired ~ checking:Everyday -90 #current")
	one := "2026-08-01: checking:Everyday -90 posted 2026-08-01 #current | expense:Grocer 90 [Food]"
	household.requireBooks(one)

	live, _ := household.line("current")
	retired.Amount = "95"
	for _, message := range []apptest.PlaidPage{changed(retired), {Added: []apptest.PlaidLine{retired}}, {Removed: []string{"retired"}}} {
		household.requireCounts(household.load(message), 0, 0, 0)
		household.requireBooks(one)
		if after, _ := household.line("current"); !reflect.DeepEqual(after, live) {
			t.Fatalf("transaction after %+v = %+v, want it untouched: %+v", message, after, live)
		}
	}
	household.requireCounts(household.loadHistory(apptest.PlaidPage{Added: []apptest.PlaidLine{current}}, apptest.PlaidPage{Removed: []string{"retired"}}), 0, 0, 0)
	household.requireBooks(one)
	current.Amount = "91"
	household.requireCounts(household.load(changed(current)), 0, 1, 0)
	household.requireBooks("2026-08-01: checking:Everyday -91 posted 2026-08-01 #current | expense:Grocer 91 [Food]")

	household.splitLink(merged)
	apart := []string{
		"2026-08-01: checking:Everyday -91 posted 2026-08-01 #retired | expense:Grocer 91 [Food]",
		"2026-08-01: checking:Everyday -91 posted 2026-08-01 #current | system:suspense 91",
	}
	household.requireBooks(apart...)
	household.requireCounts(household.loadHistory(apptest.PlaidPage{Added: []apptest.PlaidLine{current}}, apptest.PlaidPage{}), 0, 0, 0)
	household.requireBooks(apart...)
	household.requireLinks("possible_duplicate rejected exact left_out: checking:Everyday -91 #current ~ checking:Everyday -91 #retired")
	household.requireReopens()
}

func TestMatchLinksMergeWhatABankConnectedAgainLists(t *testing.T) {
	household := newMatchLinkHousehold(t)
	held := bankLine("held", bankChecking, "40", "2026-08-12")
	held.Pending = true
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("dinner", bankChecking, "50", "2026-08-03"), bankLine("stamps", bankChecking, "7", "2026-08-04"), held}})
	household.replaceSuspense(http.StatusOK, household.grocer, &household.food, "dinner")
	household.plaid.AnswerRemove(household.bank, apptest.PlaidRemoved())
	disconnectPlaid(t, household.Client, "bank", http.StatusOK)

	again := apptest.PreparedPlaidConnection("again",
		apptest.PlaidBankAccount{AccountID: "again-checking", Name: "Everyday", LastDigits: "0101", Type: "depository", Subtype: "checking"},
	)
	started := startPlaidSignIn(t, household.Client, household.plaid)
	finishPlaidSignIn(household.plaid, again)
	handle := *checkPlaidSignIn(t, household.Client, started.SignIn.Handle).ConnectionHandle
	setPlaidMapping(t, household.Client, mapTo(handle, getPlaid(t, household.Client).Connections[0].BankAccounts[0].Handle, household.checking.AccountId, "2026-08-01"))
	household.bank, household.position = again, ""
	lists := apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("dinner again", "again-checking", "50", "2026-08-03"), bankLine("no longer held", "again-checking", "40", "2026-08-13")}}
	household.answer("", lists)
	household.requireCounts(connectionLoad(t, household.LoadPlaid(), handle), 2, 0, 0)

	household.requireLinks(
		"possible_duplicate proposed exact left_out: checking:Everyday -50 #dinner again ~ checking:Everyday -50 #dinner",
		"possible_duplicate proposed exact left_out: checking:Everyday -40 #no longer held ~ checking:Everyday -40 #held",
	)
	household.requireMerged(household.linkOf("dinner again"))
	household.requireMerged(household.linkOf("no longer held"))
	books := []string{
		"2026-08-03: checking:Everyday -50 posted 2026-08-03 #dinner again | expense:Grocer 50 [Food]",
		"2026-08-04: checking:Everyday -7 posted 2026-08-04 #stamps | system:suspense 7",
		"2026-08-13: checking:Everyday -40 pending 2026-08-12 posted 2026-08-13 #no longer held | system:suspense 40",
	}
	household.requireBooks(books...)

	household.answerHistory(lists, apptest.PlaidPage{})
	household.requireCounts(connectionLoad(t, household.LoadPlaidFromStart(), handle), 0, 0, 0)
	household.requireBooks(books...)
	household.requireReopens()
}

func TestMatchLinksWithTwoBankLinesForOneBill(t *testing.T) {
	household := newMatchLinkHousehold(t)
	household.recurs("Bills:Power", "2026-08-05", side{account: household.checking, amount: "-60"}, side{account: household.grocer, category: &household.food, amount: "60"})
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("power", bankChecking, "60", "2026-08-05"), bankLine("another", bankChecking, "60", "2026-08-06")}})
	household.requireLinks(
		"expected_bill proposed not exact equal_amount: checking:Everyday -60 #power ~ checking:Everyday -60 of 2026-08-05",
		"expected_bill proposed not exact equal_amount: checking:Everyday -60 #another ~ checking:Everyday -60 of 2026-08-05",
	)

	household.requireMerged(household.linkOf("another"))
	household.requireLinks("expected_bill approved not exact equal_amount: checking:Everyday -60 of 2026-08-06 ~ checking:Everyday -60 #another")
	household.load(apptest.PlaidPage{})
	household.requireLinks("expected_bill approved not exact equal_amount: checking:Everyday -60 of 2026-08-06 ~ checking:Everyday -60 #another")
	household.requireBooks(
		"2026-08-05: checking:Everyday -60 posted 2026-08-05 #power | system:suspense 60",
		"2026-08-06: checking:Everyday -60 posted 2026-08-06 reconciled #another | expense:Grocer 60 [Food] reconciled",
	)
	household.requireReopens()
}

// typed enters what was paid with the card.
func (h *plaidHousehold) typed(date string, amounts ...string) {
	h.t.Helper()
	for _, amount := range amounts {
		h.enter(date, side{account: h.card, amount: "-" + amount, settles: true}, side{account: h.grocer, category: &h.food, amount: amount})
	}
}

func (h *plaidHousehold) requireSkipped(result httpclient.MatchLinkApprovalResult, want ...httpclient.MatchLinkSkipReason) {
	h.t.Helper()
	got := []httpclient.MatchLinkSkipReason{}
	for _, skipped := range result.Skipped {
		got = append(got, skipped.Reason)
	}
	if !slices.Equal(got, want) {
		h.t.Fatalf("skipped = %v, want %v", got, want)
	}
}

func TestMatchLinksApproveSeveralWithoutADoubt(t *testing.T) {
	household := newMatchLinkHousehold(t)
	household.typed("2026-08-03", "10", "20", "40", "80", "160", "320")
	pending := bankLine("pending", bankCard, "20", "2026-08-03")
	pending.Pending = true
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("retired", bankChecking, "7000", "2026-08-03")}})
	household.replaceSuspense(http.StatusOK, household.grocer, &household.food, "retired")
	household.load(apptest.PlaidPage{
		Added: []apptest.PlaidLine{
			bankLine("clear", bankCard, "10", "2026-08-03"), pending, bankLine("sorted", bankCard, "40", "2026-08-03"), bankLine("more", bankCard, "90", "2026-08-03"),
			bankLine("rejected", bankCard, "160", "2026-08-03"), bankLine("noted", bankCard, "320", "2026-08-03"),
			bankLine("out", bankChecking, "5000", "2026-08-03"), bankLine("in", bankCard, "-5000", "2026-08-03"), bankLine("current", bankChecking, "7000", "2026-08-03"),
		},
		Removed: []string{"retired"},
	})
	household.replaceSuspense(http.StatusOK, household.grocer, &household.food, "sorted")
	noted, bank := household.line("noted")
	line, suspense := retainedRecord(noted.Records[bank]), retainedRecord(noted.Records[1-bank])
	line.Memo = recurringStringPtr("With friends")
	household.replace(noted, []httpclient.UpdateTransactionRequest_Records_Item{
		apptest.ExistingTransactionRecord(noted.Records[bank].RecordId, line), apptest.ExistingTransactionRecord(noted.Records[1-bank].RecordId, suspense),
	})
	household.rejectLink(household.linkOf("rejected"))
	named := func(ids ...string) (links []httpclient.MatchLink) {
		for _, id := range ids {
			links = append(links, household.linkOf(id))
		}
		return links
	}

	result := household.approve(named("clear", "pending", "sorted", "noted", "more", "rejected", "out", "current")...)
	household.requireSkipped(result, httpclient.MatchLinkSkippedPending, httpclient.MatchLinkSkippedNotPlainImport, httpclient.MatchLinkSkippedNotPlainImport, httpclient.MatchLinkSkippedNotExact,
		httpclient.MatchLinkSkippedNotProposed, httpclient.MatchLinkSkippedNeedsOwnRequest, httpclient.MatchLinkSkippedNeedsOwnRequest)
	if len(result.Merged) != 1 || household.describe(result.Merged[0]) != "typed_entry approved exact equal_amount: card:Travel -10 of 2026-08-03 ~ card:Travel -10 #clear" {
		t.Fatalf("merged = %+v, want only the clear one", result.Merged)
	}

	for _, link := range named("pending", "sorted", "noted", "more", "out", "current") {
		household.requireMerged(link)
	}
	household.requireSkipped(household.approve(httpclient.MatchLink{MatchLinkId: 4711}), httpclient.MatchLinkSkippedNotProposed)
	posted := bankLine("posted", bankCard, "24", "2026-08-04")
	posted.Replaces = "pending"
	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{posted}, Removed: []string{"pending"}}), 0, 1, 0)
	household.requireBooks(
		"2026-08-03: card:Travel -10 posted 2026-08-03 reconciled #clear | expense:Grocer 10 [Food] reconciled",
		"2026-08-03: card:Travel -40 posted 2026-08-03 reconciled #sorted | expense:Grocer 40 [Food] reconciled",
		"2026-08-03: card:Travel -90 posted 2026-08-03 reconciled #more | expense:Grocer 90 [Food] reconciled",
		"2026-08-03: card:Travel -160 posted 2026-08-03 | expense:Grocer 160 [Food]",
		"2026-08-03: card:Travel -320 posted 2026-08-03 reconciled #noted | expense:Grocer 320 [Food] reconciled",
		"2026-08-03: checking:Everyday -7000 posted 2026-08-03 #current | expense:Grocer 7000 [Food]",
		"2026-08-03: card:Travel -160 posted 2026-08-03 #rejected | system:suspense 160",
		"2026-08-03: checking:Everyday -5000 posted 2026-08-03 #out | card:Travel 5000 posted 2026-08-03 #in",
		"2026-08-04: card:Travel -24 pending 2026-08-03 posted 2026-08-04 reconciled #posted | expense:Grocer 24 [Food] reconciled",
	)
	household.requireReopens()
}

func TestMatchLinksApproveWhatIsStillTrue(t *testing.T) {
	household := newMatchLinkHousehold(t)
	household.typed("2026-08-03", "10", "40", "160")
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		bankLine("clear", bankCard, "10", "2026-08-03"), bankLine("crowded", bankCard, "40", "2026-08-03"), bankLine("edited", bankCard, "160", "2026-08-03"),
	}})
	seen := household.links()

	household.typed("2026-08-04", "40")
	transaction := seen[2].OtherTransaction
	spent, other := retainedRecord(transaction.Records[0]), retainedRecord(transaction.Records[1])
	spent.Amount, other.Amount = "-100", "100"
	household.replace(transaction, []httpclient.UpdateTransactionRequest_Records_Item{
		apptest.ExistingTransactionRecord(transaction.Records[0].RecordId, spent), apptest.ExistingTransactionRecord(transaction.Records[1].RecordId, other),
	})

	household.requireSkipped(household.approve(seen...), httpclient.MatchLinkSkippedNotExact, httpclient.MatchLinkSkippedNoLongerMatches)
	household.findLinks()
	household.requireLinks(
		"typed_entry approved exact equal_amount: card:Travel -10 of 2026-08-03 ~ card:Travel -10 #clear",
		"typed_entry proposed not exact equal_amount: card:Travel -40 #crowded ~ card:Travel -40 of 2026-08-03",
		"typed_entry proposed not exact equal_amount: card:Travel -40 #crowded ~ card:Travel -40 of 2026-08-04",
	)
	household.requireReopens()
}

func TestMatchLinksRememberARejection(t *testing.T) {
	household := newMatchLinkHousehold(t)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("out", bankChecking, "200", "2026-08-10"), bankLine("in", bankCard, "-200", "2026-08-11")}})
	link := household.linkOf("out")
	household.rejectLink(link)
	household.requireSkipped(household.approve(link), httpclient.MatchLinkSkippedNotProposed)

	household.load(apptest.PlaidPage{})
	if proposed := household.findLinks(); proposed != 0 {
		t.Fatalf("proposed = %d, want the rejected pair left alone", proposed)
	}
	household.requireLinks("transfer rejected exact equal_amount: checking:Everyday -200 #out ~ card:Travel 200 #in")

	if again := household.linkByHand(household.recordOf("in"), household.recordOf("out")); again.MatchLinkId != link.MatchLinkId {
		t.Fatalf("link by hand = %d, want the rejected one proposed again: %d", again.MatchLinkId, link.MatchLinkId)
	}
	household.requireLinks("transfer proposed exact by_hand: checking:Everyday -200 #out ~ card:Travel 200 #in")
	household.requireReopens()
}

func TestMatchLinksRefuseASplitWithoutACleanCut(t *testing.T) {
	household := newMatchLinkHousehold(t)
	household.typed("2026-08-03", "10", "40")
	out, earlier := bankLine("out", bankChecking, "200", "2026-08-10"), bankLine("earlier", bankCard, "40", "2026-08-03")
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("lunch", bankCard, "10", "2026-08-03"), earlier, out, bankLine("in", bankCard, "-200", "2026-08-10")}})
	lunch, first, transfer := household.requireMerged(household.linkOf("lunch")), household.requireMerged(household.linkOf("earlier")), household.requireMerged(household.linkOf("out"))

	household.deleteLine("lunch")
	out.Amount = "210"
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("later", bankCard, "40", "2026-08-05")}, Modified: []apptest.PlaidLine{out}, Removed: []string{"earlier"}})
	paid, _ := household.line("out")
	records := []httpclient.UpdateTransactionRequest_Records_Item{apptest.NewTransactionRecord(side{account: household.grocer, category: &household.food, amount: "10"}.record())}
	for _, record := range paid.Records {
		if record.ExternalId != nil {
			records = append(records, apptest.ExistingTransactionRecord(record.RecordId, retainedRecord(record)))
		}
	}
	household.replace(paid, records)
	second := household.requireMerged(household.linkOf("later"))
	books, links := booksOf(t, household.Client), household.links()

	household.refuseToSplit(lunch, "the merged entry was deleted or cancelled")
	household.refuseToSplit(first, "merged again later")
	household.refuseToSplit(transfer, "more than its two bank lines")
	household.requireBooks(books...)
	if after := household.links(); !reflect.DeepEqual(after, links) {
		t.Fatalf("match links after refused splits = %+v, want %+v", after, links)
	}

	household.splitLink(second)
	household.refuseToSplit(first, "the merged entry was deleted or cancelled")
	household.requireReopens()
}
