package runtime_test

import (
	"path/filepath"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func groceries() apptest.PlaidLine {
	return apptest.PlaidLine{ID: "groceries", AccountID: bankChecking, Amount: "50", Date: "2026-08-03", AuthorizedDate: "2026-08-02", Name: "Grocer"}
}

func changed(line apptest.PlaidLine) apptest.PlaidPage {
	return apptest.PlaidPage{Modified: []apptest.PlaidLine{line}}
}

func TestPlaidFollowsChangedDaysAndDetails(t *testing.T) {
	household := newPlaidHousehold(t)
	line := groceries()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{line}})
	household.categorize("groceries", httpclient.Reconciled, "", side{account: household.grocer, category: &household.food, amount: "50"})

	line.Date, line.AuthorizedDate = "2026-08-05", "2026-08-01"
	household.requireCounts(household.load(changed(line)), 0, 1, 0)
	household.requireBooks("2026-08-01: checking:Everyday -50 posted 2026-08-05 reconciled #groceries | expense:Grocer 50 [Food] reconciled")

	line.OriginalDescription, line.Merchant, line.Category = "GROCER 0042", "Grocer Ltd", "FOOD_AND_DRINK_GROCERIES"
	household.requireCounts(household.load(changed(line)), 0, 1, 0)
	household.requireBooks("2026-08-01: checking:Everyday -50 posted 2026-08-05 reconciled #groceries | expense:Grocer 50 [Food] reconciled")
	details := household.details("groceries")
	if textOf(details.Description) != "GROCER 0042" || textOf(details.MerchantName) != "Grocer Ltd" || textOf(details.BankCategory) != "FOOD_AND_DRINK_GROCERIES" ||
		details.BankDate.String() != "2026-08-05" || details.AuthorizedDate.String() != "2026-08-01" {
		t.Fatalf("details = %+v, want what the bank says now", details)
	}

	household.requireCounts(household.load(changed(line)), 0, 0, 0)
}

func TestPlaidFollowsAnAmountWithOneOtherRecord(t *testing.T) {
	household := newPlaidHousehold(t)
	line := groceries()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{line}})
	household.categorize("groceries", httpclient.Reconciled, "", side{account: household.grocer, category: &household.food, amount: "50"})

	line.Amount = "60"
	household.requireCounts(household.load(changed(line)), 0, 1, 0)

	household.requireBooks("2026-08-02: checking:Everyday -60 posted 2026-08-03 reconciled #groceries | expense:Grocer 60 [Food] reconciled")
}

func TestPlaidPutsASplitDifferenceOnSuspense(t *testing.T) {
	household := newPlaidHousehold(t)
	line := groceries()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{line}})
	split := []side{
		{account: household.grocer, category: &household.food, amount: "30"},
		{account: household.grocer, category: &household.food, amount: "20"},
	}
	household.categorize("groceries", httpclient.Reconciled, "", split...)
	const splitText = "expense:Grocer 30 [Food] reconciled | expense:Grocer 20 [Food] reconciled"

	line.Amount = "57"
	household.load(changed(line))
	household.requireBooks("2026-08-02: checking:Everyday -57 posted 2026-08-03 #groceries | " + splitText + " | system:suspense 7")

	line.Amount = "48"
	household.load(changed(line))
	household.requireBooks("2026-08-02: checking:Everyday -48 posted 2026-08-03 #groceries | " + splitText + " | system:suspense -2")

	line.Amount = "50"
	household.load(changed(line))
	household.requireBooks("2026-08-02: checking:Everyday -50 posted 2026-08-03 #groceries | " + splitText)
}

func TestPlaidLeavesAnEditedAmountUntilTheBankChangesIt(t *testing.T) {
	household := newPlaidHousehold(t)
	line := groceries()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{line}})
	household.categorize("groceries", httpclient.Unreconciled, "-55", side{account: household.grocer, category: &household.food, amount: "55"})

	line.Merchant = "Grocer Ltd"
	household.load(changed(line))
	household.requireBooks("2026-08-02: checking:Everyday -55 posted 2026-08-03 #groceries | expense:Grocer 55 [Food]")

	line.Amount = "56"
	household.load(changed(line))
	household.requireBooks("2026-08-02: checking:Everyday -56 posted 2026-08-03 #groceries | expense:Grocer 56 [Food]")
}

func TestPlaidOnlyReopensAnExchange(t *testing.T) {
	household := newPlaidHousehold(t)
	line := groceries()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{line}})
	exchange := fixedSystemAccounts(t, household.Client)["system:exchange"]
	household.categorize("groceries", httpclient.Reconciled, "",
		side{account: exchange, amount: "50"},
		side{account: exchange, amount: "-45", currency: "EUR"},
		side{account: household.Scenario().AccountWithCurrency("wallet:Euros", "EUR"), amount: "45", currency: "EUR", settles: true},
	)
	reopened := "2026-08-02: checking:Everyday -50 posted 2026-08-03 #groceries | system:exchange 50 reconciled | " +
		"system:exchange -45 EUR reconciled | wallet:Euros 45 EUR posted 2026-08-14T12:00:00Z reconciled"

	line.Amount = "52"
	household.requireCounts(household.load(changed(line)), 0, 1, 0)
	household.requireBooks(reopened)

	transaction, bank := household.line("groceries")
	household.reconcile(transaction.Records[bank].RecordId)
	line.Merchant = "Exchange Office"
	household.load(changed(line))
	household.requireBooks("2026-08-02: checking:Everyday -50 posted 2026-08-03 reconciled #groceries | system:exchange 50 reconciled | " +
		"system:exchange -45 EUR reconciled | wallet:Euros 45 EUR posted 2026-08-14T12:00:00Z reconciled")

	line.Amount = "53"
	household.load(changed(line))
	household.requireBooks(reopened)
}

func TestPlaidDeletesWhatTheBankTakesBack(t *testing.T) {
	database := filepath.Join(t.TempDir(), "mina.duckdb")
	household := newPlaidHousehold(t, apptest.WithDatabasePath(database))
	line := groceries()
	other := apptest.PlaidLine{ID: "bakery", AccountID: bankCard, Amount: "4", Date: "2026-08-04", Name: "Corner Bakery"}
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{line, other}})
	household.categorize("groceries", httpclient.Reconciled, "", side{account: household.grocer, category: &household.food, amount: "50"})
	removed := apptest.PlaidPage{Removed: []string{"groceries", "bakery", "never-seen"}}

	household.requireCounts(household.load(removed), 0, 0, 2)
	household.requireBooks()
	household.requireCounts(household.load(removed), 0, 0, 0)

	line.Amount = "60"
	household.requireCounts(household.loadHistory(apptest.PlaidPage{Added: []apptest.PlaidLine{line, other}}, apptest.PlaidPage{}), 0, 2, 0)
	household.requireBooks(
		"2026-08-02: checking:Everyday -60 posted 2026-08-03 reconciled #groceries | expense:Grocer 60 [Food] reconciled",
		"2026-08-04: card:Travel -4 posted 2026-08-04 #bakery | system:suspense 4",
	)
	if details := household.details("groceries"); details.BankDeletedAt != nil {
		t.Fatalf("details = %+v, want the bank-deleted mark cleared", details)
	}
	household.restart(database)
}

func TestPlaidDeletesWhatTheBankSetsToZero(t *testing.T) {
	household := newMatchLinkHousehold(t)
	line, out, in := groceries(), bankLine("out", bankChecking, "200", "2026-08-10"), bankLine("in", bankCard, "-200", "2026-08-11")
	pending, posted := pendingAndPosted()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{line, out, in, pending}})
	household.categorize("groceries", httpclient.Reconciled, "", side{account: household.grocer, category: &household.food, amount: "50"})
	household.requireMerged(household.linkOf("out"))

	line.Amount, in.Amount, posted.Amount = "0", "0", "0"
	zero := apptest.PlaidPage{Added: []apptest.PlaidLine{posted}, Modified: []apptest.PlaidLine{line, in}, Removed: []string{"pending"}}
	household.requireCounts(household.load(zero), 0, 0, 3)
	left := "2026-08-10: checking:Everyday -200 posted 2026-08-10 #out | system:suspense 200"
	household.requireBooks(left)
	household.requireCounts(household.loadHistory(apptest.PlaidPage{Added: []apptest.PlaidLine{line, out, in, posted}}, apptest.PlaidPage{}), 0, 0, 0)
	household.requireBooks(left)

	line.Amount, in.Amount = "60", "-200"
	household.requireCounts(household.load(apptest.PlaidPage{Modified: []apptest.PlaidLine{line, in}}), 0, 2, 0)
	household.requireBooks(
		"2026-08-02: checking:Everyday -60 posted 2026-08-03 reconciled #groceries | expense:Grocer 60 [Food] reconciled",
		"2026-08-10: checking:Everyday -200 posted 2026-08-10 #out | card:Travel 200 posted 2026-08-11 #in",
	)
	household.requireReopens()
}

func TestPlaidLeavesALineThatAPersonDeletedOrCancelled(t *testing.T) {
	household := newPlaidHousehold(t)
	line := groceries()
	held := apptest.PlaidLine{ID: "held", AccountID: bankCard, Amount: "80", Date: "2026-08-10", Name: "Hotel", Pending: true}
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{line, held}})
	household.deleteLine("groceries")
	household.cancelLine("held")
	cancelled := "2026-08-10 cancelled: card:Travel -80 pending 2026-08-10 #held | system:suspense 80"
	household.requireBooks(cancelled)

	line.Amount, held.Amount = "60", "90"
	household.requireCounts(household.load(apptest.PlaidPage{Modified: []apptest.PlaidLine{line, held}}), 0, 0, 0)
	household.requireCounts(household.load(apptest.PlaidPage{Removed: []string{"groceries", "held"}}), 0, 0, 0)
	household.requireCounts(household.loadHistory(apptest.PlaidPage{Added: []apptest.PlaidLine{line, held}}, apptest.PlaidPage{}), 0, 0, 0)
	household.requireBooks(cancelled)
}

// pendingAndPosted is a restaurant bill as its pending line and as the posted line that names it.
func pendingAndPosted() (apptest.PlaidLine, apptest.PlaidLine) {
	pending := apptest.PlaidLine{ID: "pending", AccountID: bankCard, Amount: "40", Date: "2026-08-08", Name: "Bistro", Pending: true}
	return pending, apptest.PlaidLine{ID: "posted", AccountID: bankCard, Amount: "40", Date: "2026-08-10", AuthorizedDate: "2026-08-08", Name: "Bistro", Replaces: "pending"}
}

func TestPlaidPostsAPendingLineInOneLoad(t *testing.T) {
	household := newPlaidHousehold(t)
	pending, posted := pendingAndPosted()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{pending}})
	household.requireBooks("2026-08-08: card:Travel -40 pending 2026-08-08 #pending | system:suspense 40")
	household.categorize("pending", httpclient.Reconciled, "", side{account: household.grocer, category: &household.food, amount: "40"})

	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{posted}, Removed: []string{"pending"}}), 0, 1, 0)

	household.requireBooks("2026-08-08: card:Travel -40 pending 2026-08-08 posted 2026-08-10 reconciled #posted | expense:Grocer 40 [Food] reconciled")
	household.requireCounts(household.load(apptest.PlaidPage{Removed: []string{"pending"}}), 0, 0, 0)
}

func TestPlaidPostsAPendingLineWithATipAcrossTwoLoads(t *testing.T) {
	household := newPlaidHousehold(t)
	pending, posted := pendingAndPosted()
	posted.Amount = "48"
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{pending}})
	household.categorize("pending", httpclient.Unreconciled, "", side{account: household.grocer, category: &household.food, amount: "40"})

	household.requireCounts(household.load(apptest.PlaidPage{Removed: []string{"pending"}}), 0, 0, 1)
	household.requireBooks()
	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{posted}}), 0, 1, 0)

	household.requireBooks("2026-08-08: card:Travel -48 pending 2026-08-08 posted 2026-08-10 #posted | expense:Grocer 48 [Food]")
}

func TestPlaidPostsAPendingLineWhoseCategoryIsGone(t *testing.T) {
	household := newMatchLinkHousehold(t)
	gifts := household.Scenario().CategoryWithIntent("Gifts", httpclient.CategoryEconomicIntentExpense)
	pending, posted := pendingAndPosted()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{pending}})
	household.categorize("pending", httpclient.Reconciled, "",
		side{account: household.grocer, category: &household.food, amount: "30"}, side{account: household.grocer, category: &gifts, amount: "10"})
	household.load(apptest.PlaidPage{Removed: []string{"pending"}})
	deleteCategory(t, household.Client, gifts.CategoryId)

	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{posted}}), 0, 1, 0)
	household.requireBooks("2026-08-08: card:Travel -40 pending 2026-08-08 posted 2026-08-10 #posted | expense:Grocer 30 [Food] reconciled | system:suspense 10")
	posted.Amount = "48"
	household.requireCounts(household.load(changed(posted)), 0, 1, 0)
	household.requireBooks("2026-08-08: card:Travel -48 pending 2026-08-08 posted 2026-08-10 #posted | expense:Grocer 30 [Food] reconciled | system:suspense 18")
	household.requireReopens()
}

func TestPlaidListsALineAgainWhoseAccountIsGone(t *testing.T) {
	household := newMatchLinkHousehold(t)
	pending, posted := pendingAndPosted()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{pending}})
	household.load(apptest.PlaidPage{Removed: []string{"pending"}})
	deleteAccount(t, household.Client, household.card.AccountId)
	shop := bankLine("shop", bankChecking, "9", "2026-08-09")
	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{posted, shop}}), 1, 0, 0)
	other := "2026-08-09: checking:Everyday -9 posted 2026-08-09 #shop | system:suspense 9"
	household.requireBooks(other)

	household.card = household.Scenario().AccountWithCurrency("card:Next", "USD")
	setPlaidMapping(t, household.Client, mapTo("bank", bankCard+"-handle", household.card.AccountId, "2026-06-01"))
	household.answerHistory(apptest.PlaidPage{Added: []apptest.PlaidLine{posted, shop}}, apptest.PlaidPage{})
	household.requireCounts(connectionLoad(t, household.LoadPlaid(), "bank"), 1, 0, 0)
	household.requireBooks("2026-08-08: card:Next -40 posted 2026-08-10 #posted | system:suspense 40", other)
	household.requireReopens()
}

func TestPlaidDropsAPendingTimeAfterThePostedOne(t *testing.T) {
	household := newPlaidHousehold(t)
	pending, posted := pendingAndPosted()
	posted.Date, posted.AuthorizedDate = "2026-08-07", "2026-08-07"
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{pending}})

	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{posted}, Removed: []string{"pending"}})

	household.requireBooks("2026-08-07: card:Travel -40 posted 2026-08-07 #posted | system:suspense 40")
}

func TestPlaidDoesNotImportThePostedVersionOfADeletedLine(t *testing.T) {
	household := newPlaidHousehold(t)
	pending, posted := pendingAndPosted()
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{pending}})
	household.deleteLine("pending")

	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{posted}, Removed: []string{"pending"}}), 0, 0, 0)
	posted.Name = "Bistro Central"
	household.requireCounts(household.load(changed(posted)), 0, 0, 0)

	household.requireBooks()
}

func TestPlaidImportsAPostedLineWhosePendingOneItNeverHad(t *testing.T) {
	household := newPlaidHousehold(t)
	early := apptest.PlaidLine{ID: "early", AccountID: bankCard, Amount: "40", Date: "2026-05-31", Name: "Bistro", Pending: true}
	named := apptest.PlaidLine{ID: "named", AccountID: bankCard, Amount: "40", Date: "2026-06-01", Name: "Bistro", Replaces: "early"}
	unnamed := apptest.PlaidLine{ID: "unnamed", AccountID: bankCard, Amount: "40", Date: "2026-06-02", Name: "Bistro"}

	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{early}}), 0, 0, 0)
	household.requireCounts(household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{named, unnamed}, Removed: []string{"early"}}), 2, 0, 0)

	household.requireBooks(
		"2026-06-01: card:Travel -40 posted 2026-06-01 #named | system:suspense 40",
		"2026-06-02: card:Travel -40 posted 2026-06-02 #unnamed | system:suspense 40",
	)
}
