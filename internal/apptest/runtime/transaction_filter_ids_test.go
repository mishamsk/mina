package runtime_test

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/httpclient"
)

func TestTransactionFilterMemoAndIDTerms(t *testing.T) {
	f := newFilterParityFixture(t)
	const everything = "spend refund income clawback transfer exchange adjustment mixed"
	for _, tc := range []struct{ expression, want string }{
		{`memo:"monthly DUES"`, "spend"},
		{`memo:due`, "spend"},
		{`memo="Monthly dues"`, "spend"},
		{`memo="monthly dues"`, ""},
		{`memo=Monthly`, ""},
		{`memo:"%"`, ""},
		{`memo:"M_nthly"`, ""},
		{`memo:"*"`, ""},
		{`memo:dues and category:"Health:Gym"`, "spend"},
		{`transaction:#9223372036854775807`, ""},
		{`record:#9223372036854775807`, ""},
	} {
		f.require(t, tc.expression, tc.want, tc.want)
	}

	listed, err := f.client.REST().ListTransactionsWithResponse(t.Context(), &httpclient.ListTransactionsParams{Filter: ptrTo(`category:$housing and lifecycle:expected`)})
	requireClientResponse(t, "find refund", err, listed.StatusCode(), http.StatusOK, listed.Body)
	refund := listed.JSON200.Transactions[0]
	// Only the stored occurrence has these IDs.
	f.require(t, fmt.Sprintf("transaction:#%d", refund.TransactionId), "refund", "")
	f.require(t, fmt.Sprintf("record:#%d", refund.Records[1].RecordId), "refund", "")
	f.require(t, fmt.Sprintf("not transaction:#%d or memo:dues", refund.TransactionId), strings.ReplaceAll(everything, "refund", ""), everything)
}

func TestPageKeepsLedgerIDsInAFilter(t *testing.T) {
	client := newSharedClient(t)
	f := newSemanticFixture(t, client)
	buy := func(memo string) httpclient.Transaction {
		entry := record(f.supermarket.AccountId, f.groceries.CategoryId, "USD", "20")
		entry.Memo = &memo
		return createOverviewTransaction(t, client, "2026-05-04", balanceRecord(f.checking.AccountId, "USD", "-20"), entry)
	}
	kept, gone := buy("Picnic"), buy("Party")
	page := func(filter string) string {
		return fmt.Sprintf(`{"id":"custom_picks","title":"Picks","widgets":[{"id":"picks","kind":"transactions","config":{"form":"preview","limit":3,"filter":%q}}]}`, filter)
	}
	requirePageRefusal := func(filter, want string) {
		t.Helper()
		response, err := client.REST().PutPageWithBodyWithResponse(t.Context(), "custom_picks", "application/json", strings.NewReader(page(filter)))
		requireClientResponse(t, filter, err, response.StatusCode(), http.StatusBadRequest, response.Body)
		if !strings.Contains(response.JSON400.Error.Message, want) {
			t.Errorf("%s: refusal = %q, want %q", filter, response.JSON400.Error.Message, want)
		}
	}
	requirePageRefusal("transaction:#99999", "widgets[0].config.filter: transaction #99999 does not exist")
	requirePageRefusal(fmt.Sprintf("record:#%d or not record:#99999", kept.Records[1].RecordId), "widgets[0].config.filter: record #99999 does not exist; under not, the filter can match every row")

	filter := fmt.Sprintf("transaction:#%d or record:#%d or transaction:#%d or not record:#%d", kept.TransactionId, kept.Records[1].RecordId, gone.TransactionId, gone.Records[1].RecordId)
	if notices := putPage(t, client, "custom_picks", page(filter)).Notices; len(notices) != 0 {
		t.Fatalf("notices on save = %+v", notices)
	}
	deleted, err := client.REST().DeleteTransactionWithResponse(t.Context(), gone.TransactionId)
	requireClientResponse(t, "delete", err, deleted.StatusCode(), http.StatusNoContent, deleted.Body)
	want := []httpclient.PageNotice{
		{WidgetId: "picks", Field: "filter", Message: fmt.Sprintf("transaction #%d does not exist", gone.TransactionId), Reference: "a missing transaction."},
		{WidgetId: "picks", Field: "filter", Message: fmt.Sprintf("record #%d does not exist; under not, the filter can match every row", gone.Records[1].RecordId), Reference: "a missing record. This condition can match every transaction."},
	}
	if notices := getPage(t, client, "custom_picks", nil).Notices; !reflect.DeepEqual(notices, want) {
		t.Fatalf("notices = %+v, want %+v", notices, want)
	}
}
