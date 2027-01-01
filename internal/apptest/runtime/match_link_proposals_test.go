package runtime_test

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
)

func TestMatchLinksAreProposedAfterALoad(t *testing.T) {
	household := newMatchLinkHousehold(t)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("retired", bankChecking, "90", "2026-08-01")}})
	household.replaceSuspense(http.StatusOK, household.grocer, &household.food, "retired")
	household.enter("2026-08-02", side{account: household.card, amount: "-30", settles: true}, side{account: household.grocer, category: &household.food, amount: "30"})
	household.recurs("Bills:Power", "2026-08-05", side{account: household.checking, amount: "-60"}, side{account: household.grocer, category: &household.food, amount: "60"})

	household.answer(household.position, apptest.PlaidPage{
		Added: []apptest.PlaidLine{
			bankLine("current", bankChecking, "90", "2026-08-03"),
			bankLine("lunch", bankCard, "30", "2026-08-03"),
			bankLine("power", bankChecking, "60", "2026-08-06"),
			bankLine("out", bankChecking, "200", "2026-08-10"),
			bankLine("in", bankCard, "-200", "2026-08-11"),
		},
		Removed: []string{"retired"},
	})
	if run := household.LoadPlaid(); run.ProposedLinks != 4 {
		t.Fatalf("proposed links of the load = %d, want 4", run.ProposedLinks)
	}
	household.requireLinks(
		"possible_duplicate proposed exact bank_deleted: checking:Everyday -90 #current ~ checking:Everyday -90 of 2026-08-01",
		"typed_entry proposed exact equal_amount: card:Travel -30 #lunch ~ card:Travel -30 of 2026-08-02",
		"expected_bill proposed exact equal_amount: checking:Everyday -60 #power ~ checking:Everyday -60 of 2026-08-05",
		"transfer proposed exact equal_amount: checking:Everyday -200 #out ~ card:Travel 200 #in",
	)
	household.requireReopens()
}

func TestMatchLinksAreFoundOnRequest(t *testing.T) {
	household := newMatchLinkHousehold(t)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("power", bankChecking, "60", "2026-08-06")}})
	household.requireLinks()
	household.recurs("Bills:Power", "2026-08-05", side{account: household.checking, amount: "-60"}, side{account: household.grocer, category: &household.food, amount: "60"})

	if proposed := household.findLinks(); proposed != 1 {
		t.Fatalf("proposed = %d, want the bill that catch-up creates first", proposed)
	}
	if proposed := household.findLinks(); proposed != 0 {
		t.Fatalf("proposed again = %d, want nothing new", proposed)
	}
	household.requireLinks("expected_bill proposed exact equal_amount: checking:Everyday -60 #power ~ checking:Everyday -60 of 2026-08-05")
	household.requireReopens()
}

// Every group has amounts that are far from those of the other groups.
func TestMatchLinksPinTheirWindows(t *testing.T) {
	household := newMatchLinkHousehold(t)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		bankLine("deleted near", bankChecking, "100000", "2026-07-10"), bankLine("deleted far", bankChecking, "200000", "2026-07-10"),
	}})
	household.replaceSuspense(http.StatusOK, household.grocer, &household.food, "deleted near", "deleted far")
	for _, amount := range []string{"3", "10", "75", "749", "-5000"} {
		spent := side{account: household.grocer, category: &household.food, amount: amount}
		household.enter("2026-07-10", side{account: household.checking, amount: strings.TrimPrefix("-"+amount, "--"), settles: true}, spent)
	}
	household.load(apptest.PlaidPage{
		Added: []apptest.PlaidLine{
			bankLine("entry after six days", bankChecking, "3", "2026-07-16"),
			bankLine("entry after five days", bankChecking, "10", "2026-07-15"),
			bankLine("entry before five days", bankChecking, "10", "2026-07-05"),
			bankLine("a quarter more", bankChecking, "100", "2026-07-10"),
			bankLine("over a quarter more", bankChecking, "1000", "2026-07-10"),
			bankLine("the other way", bankChecking, "5000", "2026-07-10"),
			bankLine("out", bankChecking, "20000", "2026-07-10"), bankLine("in after three days", bankCard, "-20000", "2026-07-13"),
			bankLine("sent", bankChecking, "40000", "2026-07-10"), bankLine("in after four days", bankCard, "-40000", "2026-07-14"),
			bankLine("again after five days", bankChecking, "100000", "2026-07-15"),
			bankLine("again after six days", bankChecking, "200000", "2026-07-16"),
		},
		Removed: []string{"deleted near", "deleted far"},
	})
	household.requireLinks(
		"typed_entry proposed not exact equal_amount: checking:Everyday -10 #entry after five days ~ checking:Everyday -10 of 2026-07-10",
		"typed_entry proposed not exact equal_amount: checking:Everyday -10 #entry before five days ~ checking:Everyday -10 of 2026-07-10",
		"typed_entry proposed not exact close_amount: checking:Everyday -100 #a quarter more ~ checking:Everyday -75 of 2026-07-10",
		"transfer proposed exact equal_amount: checking:Everyday -20000 #out ~ card:Travel 20000 #in after three days",
		"possible_duplicate proposed exact bank_deleted: checking:Everyday -100000 #again after five days ~ checking:Everyday -100000 of 2026-07-10",
	)
	household.requireReopens()
}

func TestMatchLinksLeaveLinesApartThatTheBankListsSideBySide(t *testing.T) {
	household := newMatchLinkHousehold(t)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		bankLine("coffee", bankCard, "4", "2026-08-03"), bankLine("another coffee", bankCard, "4", "2026-08-03"),
		bankLine("bus", bankCard, "9", "2026-08-03"),
	}})
	household.requireLinks()

	deleted := household.recordOf("bus")
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("bus again", bankCard, "9", "2026-08-04")}, Removed: []string{"bus"}})
	household.requireLinks()

	household.requireMerged(household.linkByHand(household.recordOf("bus again"), deleted))
	household.requireLinks("possible_duplicate approved exact by_hand: card:Travel -9 of 2026-08-04 ~ card:Travel -9 #bus again")
	household.requireBooks(
		"2026-08-03: card:Travel -4 posted 2026-08-03 #coffee | system:suspense 4",
		"2026-08-03: card:Travel -4 posted 2026-08-03 #another coffee | system:suspense 4",
		"2026-08-04: card:Travel -9 posted 2026-08-04 #bus again | system:suspense 9",
	)
	household.requireReopens()
}

func TestMatchLinksLeaveAnEntryWithAnOutsideIDAlone(t *testing.T) {
	household := newMatchLinkHousehold(t)
	spent := side{account: household.card, amount: "-30", settles: true}.record()
	spent.Source = httpclient.WritableSourceImported
	spent.ExternalSystem, spent.ExternalId = recurringStringPtr("spreadsheet"), recurringStringPtr("row-7")
	response, err := household.REST().CreateTransactionWithResponse(context.Background(), httpclient.CreateTransactionRequest{
		InitiatedDate: apptest.Date("2026-08-03"),
		Records:       []httpclient.CreateJournalRecordRequest{spent, side{account: household.grocer, category: &household.food, amount: "30"}.record()},
	})
	requireClientResponse(t, "create transaction", err, response.StatusCode(), http.StatusCreated, response.Body)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{bankLine("lunch", bankCard, "30", "2026-08-03")}})

	household.requireLinks()
	household.refuseLinkByHand("the entry has an outside id of its own", household.recordOf("lunch"), response.JSON201.Records[0].RecordId)
	household.requireLinks()
	household.requireReopens()
}

func TestMatchLinksAreProposedByHand(t *testing.T) {
	household := newMatchLinkHousehold(t)
	entry := household.enter("2026-07-01", side{account: household.card, amount: "-30", settles: true}, side{account: household.grocer, category: &household.food, amount: "30"})
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		bankLine("lunch", bankCard, "80", "2026-08-03"),
		bankLine("out", bankChecking, "200", "2026-07-02"), bankLine("in", bankCard, "-200", "2026-08-11"),
		bankLine("less in", bankCard, "-150", "2026-08-11"),
	}})
	household.requireLinks()
	typed, spent := entry.Records[0].RecordId, entry.Records[1].RecordId
	lunch, out, in, lessIn := household.recordOf("lunch"), household.recordOf("out"), household.recordOf("in"), household.recordOf("less in")

	byHand := household.linkByHand(typed, lunch)
	transfer := household.linkByHand(lessIn, out)
	if again := household.linkByHand(lunch, typed); again.MatchLinkId != byHand.MatchLinkId {
		t.Fatalf("link of the same pair the other way round = %d, want the one there is: %d", again.MatchLinkId, byHand.MatchLinkId)
	}
	byHandLinks := []string{
		"typed_entry proposed not exact by_hand: card:Travel -80 #lunch ~ card:Travel -30 of 2026-07-01",
		"transfer proposed not exact by_hand: checking:Everyday -200 #out ~ card:Travel 150 #less in",
	}
	household.requireLinks(byHandLinks...)
	household.findLinks()
	household.requireLinks(byHandLinks...)

	for reason, records := range map[string][2]int64{
		"two different records":                  {lunch, lunch},
		"one of the records must be a bank line": {typed, spent},
		"be on the bank line's account":          {lunch, spent},
		"different accounts":                     {out, typed},
		"one record takes money in":              {in, typed},
		"opposite amounts in one currency":       {out, lunch},
		"delete its transaction":                 {in, lessIn},
	} {
		household.refuseLinkByHand(reason, records[0], records[1])
	}
	household.requireLinks(byHandLinks...)

	household.requireMerged(byHand)
	household.reconcileLine("out")
	household.requireMerged(transfer)
	merged := "2026-08-03: card:Travel -80 posted 2026-08-03 reconciled #lunch | expense:Grocer 80 [Food] reconciled"
	untouched := "2026-08-11: card:Travel 200 posted 2026-08-11 #in | system:suspense -200"
	household.requireBooks("2026-07-02: checking:Everyday -200 posted 2026-07-02 #out | card:Travel 150 posted 2026-08-11 #less in | system:suspense 50", merged, untouched)
	household.splitLink(transfer)
	household.requireBooks(
		"2026-07-02: checking:Everyday -200 posted 2026-07-02 #out | system:suspense 200", merged, untouched,
		"2026-08-11: card:Travel 150 posted 2026-08-11 #less in | system:suspense -150",
	)
	household.requireReopens()
}

func TestMatchLinksJoinACategorizedIncomingHalfByHand(t *testing.T) {
	household := newMatchLinkHousehold(t)
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		bankLine("out", bankChecking, "200", "2026-08-10"), bankLine("in", bankCard, "-200", "2026-08-11"), bankLine("spent", bankChecking, "70", "2026-08-10"),
	}})
	household.replaceSuspense(http.StatusOK, household.grocer, &household.food, "in", "spent")
	household.findLinks()
	household.requireLinks()

	household.refuseLinkByHand("the outgoing half of a transfer must be a plain import", household.recordOf("spent"), household.recordOf("in"))
	link := household.linkByHand(household.recordOf("in"), household.recordOf("out"))
	household.requireLinks("transfer proposed exact by_hand: checking:Everyday -200 #out ~ card:Travel 200 #in")
	discards := httpclient.MatchLinkDiscards{AccountIds: []int64{household.grocer.AccountId}, CategoryIds: []int64{household.food.CategoryId}, TagIds: []int64{}, MemberIds: []int64{}, Memos: []string{}}
	if !reflect.DeepEqual(link.Discards, discards) {
		t.Fatalf("discards = %+v, want %+v", link.Discards, discards)
	}

	household.requireMerged(link)
	spent := "2026-08-10: checking:Everyday -70 posted 2026-08-10 #spent | expense:Grocer 70 [Food]"
	household.requireBooks("2026-08-10: checking:Everyday -200 posted 2026-08-10 #out | card:Travel 200 posted 2026-08-11 #in", spent)
	household.splitLink(link)
	household.requireBooks(
		"2026-08-10: checking:Everyday -200 posted 2026-08-10 #out | system:suspense 200", spent,
		"2026-08-11: card:Travel 200 posted 2026-08-11 #in | system:suspense -200",
	)
	household.requireReopens()
}

func TestMatchLinksAreListedByStateKindAccountAndTransaction(t *testing.T) {
	household := newMatchLinkHousehold(t)
	household.enter("2026-08-02", side{account: household.card, amount: "-30", settles: true}, side{account: household.grocer, category: &household.food, amount: "30"})
	typedDinner := household.enter("2026-08-03", side{account: household.checking, amount: "-50", settles: true}, side{account: household.grocer, category: &household.food, amount: "50"})
	household.load(apptest.PlaidPage{Added: []apptest.PlaidLine{
		bankLine("lunch", bankCard, "30", "2026-08-02"), bankLine("dinner", bankChecking, "50", "2026-08-03"),
		bankLine("out", bankChecking, "200", "2026-08-10"), bankLine("in", bankCard, "-200", "2026-08-11"),
	}})
	household.rejectLink(household.linkOf("lunch"))
	importedOut, _ := household.line("out")

	const lunch, dinner, transfer = "typed_entry rejected", "typed_entry proposed", "transfer proposed"
	proposed, typed := httpclient.MatchLinkStateProposed, httpclient.MatchLinkKindTypedEntry
	one := 1
	type listing struct {
		params httpclient.ListMatchLinksParams
		total  int64
		want   []string
	}
	requireListings := func(listings map[string]listing) {
		t.Helper()
		for name, test := range listings {
			response, err := household.REST().ListMatchLinksWithResponse(context.Background(), &test.params)
			requireClientResponse(t, "list match links", err, response.StatusCode(), http.StatusOK, response.Body)
			got := []string{}
			for _, link := range response.JSON200.MatchLinks {
				got = append(got, string(link.Kind)+" "+string(link.State))
			}
			if response.JSON200.TotalCount != test.total || !slices.Equal(got, test.want) {
				t.Fatalf("links %s = %v of %d, want %v of %d", name, got, response.JSON200.TotalCount, test.want, test.total)
			}
		}
	}
	requireListings(map[string]listing{
		"all":                       {total: 3, want: []string{transfer, dinner, lunch}},
		"proposed":                  {params: httpclient.ListMatchLinksParams{State: &proposed}, total: 2, want: []string{transfer, dinner}},
		"typed entries":             {params: httpclient.ListMatchLinksParams{Kind: &typed}, total: 2, want: []string{dinner, lunch}},
		"on the card":               {params: httpclient.ListMatchLinksParams{AccountId: &household.card.AccountId}, total: 2, want: []string{transfer, lunch}},
		"proposed, on the checking": {params: httpclient.ListMatchLinksParams{AccountId: &household.checking.AccountId, State: &proposed}, total: 2, want: []string{transfer, dinner}},
		"second page":               {params: httpclient.ListMatchLinksParams{Limit: &one, Offset: &one}, total: 3, want: []string{dinner}},
		"of a typed entry":          {params: httpclient.ListMatchLinksParams{TransactionId: &typedDinner.TransactionId}, total: 1, want: []string{dinner}},
		"of an imported half":       {params: httpclient.ListMatchLinksParams{TransactionId: &importedOut.TransactionId}, total: 1, want: []string{transfer}},
	})
	household.requireMerged(household.linkOf("dinner"))
	household.requireMerged(household.linkOf("out"))
	joined, _ := household.line("out")
	requireListings(map[string]listing{
		"of the entry that stayed": {params: httpclient.ListMatchLinksParams{TransactionId: &typedDinner.TransactionId}, total: 1, want: []string{"typed_entry approved"}},
		"of the joined transfer":   {params: httpclient.ListMatchLinksParams{TransactionId: &joined.TransactionId}, total: 1, want: []string{"transfer approved"}},
	})
	household.requireReopens()
}

// newMatchLinkHousehold keeps its books in a database file. Every match-link test closes that file and opens it again at its end.
func newMatchLinkHousehold(t *testing.T) *plaidHousehold {
	t.Helper()
	database := filepath.Join(t.TempDir(), "mina.duckdb")
	household := newPlaidHousehold(t, apptest.WithDatabasePath(database))
	household.database = database

	return household
}

// requireReopens opens the closed database file with full validation, and compares the books and the match links.
func (h *plaidHousehold) requireReopens() {
	h.t.Helper()
	books, links := booksOf(h.t, h.Client), h.links()
	h.restart(h.database)
	h.requireBooks(books...)
	if reopened := h.links(); !reflect.DeepEqual(reopened, links) {
		h.t.Fatalf("match links after a restart = %+v, want %+v", reopened, links)
	}
}

func bankLine(id string, account string, amount string, date string) apptest.PlaidLine {
	return apptest.PlaidLine{ID: id, AccountID: account, Amount: amount, Date: date, Name: "Bank says " + id}
}

// recurs defines a monthly transaction.
func (h *plaidHousehold) recurs(fqn string, anchor string, sides ...side) {
	h.t.Helper()
	records := make([]httpclient.RecurringDefinitionRecordRequest, 0, len(sides))
	for _, side := range sides {
		currency := side.record().Currency
		record := httpclient.RecurringDefinitionRecordRequest{AccountId: &side.account.AccountId, Currency: &currency, Amount: &side.amount}
		if side.category != nil {
			record.CategoryId.Set(side.category.CategoryId)
		}
		records = append(records, record)
	}
	createRecurringDefinition(h.t, h.Client, httpclient.RecurringDefinitionWriteRequest{
		Fqn: fqn, AnchorDate: apptest.Date(anchor), ScheduleRule: intervalRule(1, "MONTH"), Records: &records,
	})
}

func (h *plaidHousehold) recordOf(id string) int64 {
	h.t.Helper()
	transaction, index := h.line(id)
	return transaction.Records[index].RecordId
}

// links lists every match link, oldest first.
func (h *plaidHousehold) links() []httpclient.MatchLink {
	h.t.Helper()
	response, err := h.REST().ListMatchLinksWithResponse(context.Background(), nil)
	requireClientResponse(h.t, "list match links", err, response.StatusCode(), http.StatusOK, response.Body)
	slices.Reverse(response.JSON200.MatchLinks)

	return response.JSON200.MatchLinks
}

// linkOf returns the one match link that names a bank line.
func (h *plaidHousehold) linkOf(id string) httpclient.MatchLink {
	h.t.Helper()
	links := slices.DeleteFunc(h.links(), func(link httpclient.MatchLink) bool { return !strings.Contains(h.describe(link), "#"+id) })
	if len(links) != 1 {
		h.t.Fatalf("%d match links name bank line %q, want one", len(links), id)
	}

	return links[0]
}

// requireLinks compares every match link with one text line each, oldest first.
func (h *plaidHousehold) requireLinks(want ...string) {
	h.t.Helper()
	got := []string{}
	for _, link := range h.links() {
		got = append(got, h.describe(link))
	}
	if !slices.Equal(got, want) {
		h.t.Fatalf("match links =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func (h *plaidHousehold) describe(link httpclient.MatchLink) string {
	exactness := "not exact"
	if link.IsExact {
		exactness = "exact"
	}

	return fmt.Sprintf("%s %s %s %s: %s ~ %s", link.Kind, link.State, exactness, link.Basis,
		h.linked(link.Transaction, link.RecordId), h.linked(link.OtherTransaction, link.OtherRecordId))
}

// linked names a record by its bank line, or by the day of its transaction when it has no bank id.
func (h *plaidHousehold) linked(transaction httpclient.Transaction, recordID int64) string {
	index := slices.IndexFunc(transaction.Records, func(record httpclient.JournalRecord) bool { return record.RecordId == recordID })
	if index < 0 {
		return "a line taken back from the transaction of " + transaction.InitiatedDate.String()
	}
	record := transaction.Records[index]
	account := map[int64]string{h.checking.AccountId: h.checking.Fqn, h.card.AccountId: h.card.Fqn}[record.AccountId]
	text := account + " " + strings.TrimSuffix(strings.TrimRight(record.Amount, "0"), ".")
	if record.ExternalId != nil {
		return text + " #" + *record.ExternalId
	}

	return text + " of " + transaction.InitiatedDate.String()
}

func (h *plaidHousehold) findLinks() int {
	h.t.Helper()
	response, err := h.REST().FindMatchLinksWithResponse(context.Background())
	requireClientResponse(h.t, "find match links", err, response.StatusCode(), http.StatusOK, response.Body)

	return response.JSON200.Proposed
}

func (h *plaidHousehold) linkByHand(recordID int64, otherID int64) httpclient.MatchLink {
	h.t.Helper()
	response, err := h.REST().CreateMatchLinkWithResponse(context.Background(), httpclient.CreateMatchLinkRequest{RecordId: recordID, OtherRecordId: otherID})
	requireClientResponse(h.t, "link two records", err, response.StatusCode(), http.StatusCreated, response.Body)

	return *response.JSON201
}

func (h *plaidHousehold) refuseLinkByHand(reason string, recordID int64, otherID int64) {
	h.t.Helper()
	response, err := h.REST().CreateMatchLinkWithResponse(context.Background(), httpclient.CreateMatchLinkRequest{RecordId: recordID, OtherRecordId: otherID})
	requireClientResponse(h.t, "link two records that cannot be one", err, response.StatusCode(), http.StatusBadRequest, response.Body)
	if !strings.Contains(string(response.Body), reason) {
		h.t.Fatalf("refusal = %s, want it to say %q", response.Body, reason)
	}
}

func (h *plaidHousehold) rejectLink(link httpclient.MatchLink) {
	h.t.Helper()
	response, err := h.REST().RejectMatchLinkWithResponse(context.Background(), link.MatchLinkId)
	requireClientResponse(h.t, "reject a match link", err, response.StatusCode(), http.StatusOK, response.Body)
	if response.JSON200.State != httpclient.MatchLinkStateRejected {
		h.t.Fatalf("rejected link = %+v", response.JSON200)
	}
}

func (h *plaidHousehold) approve(links ...httpclient.MatchLink) httpclient.MatchLinkApprovalResult {
	h.t.Helper()
	request := httpclient.ApproveMatchLinksRequest{}
	for _, link := range links {
		request.MatchLinkIds = append(request.MatchLinkIds, link.MatchLinkId)
	}
	response, err := h.REST().ApproveMatchLinksWithResponse(context.Background(), request)
	requireClientResponse(h.t, "approve match links", err, response.StatusCode(), http.StatusOK, response.Body)

	return *response.JSON200
}

// requireMerged approves one link and returns it as it is stored from then on.
func (h *plaidHousehold) requireMerged(link httpclient.MatchLink) httpclient.MatchLink {
	h.t.Helper()
	result := h.approve(link)
	if len(result.Merged) != 1 || len(result.Skipped) != 0 || result.Merged[0].MatchLinkId != link.MatchLinkId || result.Merged[0].State != httpclient.MatchLinkStateApproved {
		h.t.Fatalf("approval = %+v, want link %d merged", result, link.MatchLinkId)
	}

	return result.Merged[0]
}

func (h *plaidHousehold) splitLink(link httpclient.MatchLink) {
	h.t.Helper()
	response, err := h.REST().SplitMatchLinkWithResponse(context.Background(), link.MatchLinkId)
	requireClientResponse(h.t, "split a match link apart", err, response.StatusCode(), http.StatusOK, response.Body)
	if response.JSON200.State != httpclient.MatchLinkStateRejected || response.JSON200.AbsorbedRecordId != nil {
		h.t.Fatalf("split link = %+v, want it rejected and naming no absorbed record", response.JSON200)
	}
}

func (h *plaidHousehold) refuseToSplit(link httpclient.MatchLink, reason string) {
	h.t.Helper()
	response, err := h.REST().SplitMatchLinkWithResponse(context.Background(), link.MatchLinkId)
	requireClientResponse(h.t, "split a match link that has no clean cut", err, response.StatusCode(), http.StatusConflict, response.Body)
	if !strings.Contains(string(response.Body), reason) {
		h.t.Fatalf("refusal = %s, want it to say %q", response.Body, reason)
	}
}
