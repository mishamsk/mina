package plaid

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"time"

	sdk "github.com/plaid/plaid-go/v52"
	"github.com/plaid/plaid-go/v52/option"

	"github.com/mishamsk/mina/internal/services/bankfeeds"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

const (
	pageLines = 500
	// pageTimeout is longer than callTimeout, because Plaid can take long over a full page and no person waits for it.
	pageTimeout = time.Minute
)

// ReadChanges pages through the lines of a connection. When the bank's data changes meanwhile, it begins again.
func (p *Provider) ReadChanges(ctx context.Context, connectionHandle string, position string) (bankfeeds.Changes, error) {
	stored, err := p.connection(connectionHandle)
	if err != nil {
		return bankfeeds.Changes{}, err
	}
	for {
		pages, err := p.readPages(ctx, stored.AccessToken, position)
		if err == nil {
			_ = p.observe(ctx, stored.Handle, func(seen *observation) error { seen.lastError = nil; return nil })
			return changesOf(pages, position == "", values.LocalCivilDateFromTime(p.clock.Now()))
		}
		answer := plaidAnswer(err)
		switch answer.GetErrorCode() {
		case "TRANSACTIONS_SYNC_MUTATION_DURING_PAGINATION":
			continue
		case "INVALID_FIELD":
			// Of everything the request holds, only the position comes from an earlier answer.
			return bankfeeds.Changes{}, bankfeeds.ErrPositionNotAccepted
		}
		return bankfeeds.Changes{}, p.observe(ctx, stored.Handle, func(seen *observation) error { return seen.fail(answer, p.clock.Now()) })
	}
}

// changesPage is one answer to a read of changes. Objects holds the JSON of its lines as Plaid sent it, the added ones first.
type changesPage struct {
	*sdk.TransactionsSyncResponse
	objects []json.RawMessage
}

func (p *Provider) readPages(ctx context.Context, accessToken string, position string) ([]changesPage, error) {
	var pages []changesPage
	for {
		page, err := p.readPage(ctx, accessToken, position)
		if err != nil {
			return nil, err
		}
		pages = append(pages, page)
		if !page.GetHasMore() {
			return pages, nil
		}
		position = page.GetNextCursor()
	}
}

func (p *Provider) readPage(ctx context.Context, accessToken string, position string) (changesPage, error) {
	ctx, cancel := context.WithTimeout(ctx, pageTimeout)
	defer cancel()
	count, originalDescription := pageLines, true
	request := &sdk.TransactionsSyncRequest{
		AccessToken: accessToken, Count: &count, Options: &sdk.TransactionsSyncRequestOptions{IncludeOriginalDescription: &originalDescription},
	}
	if position != "" {
		request.Cursor = &position
	}
	httpClient := *p.httpClient
	kept := &keptAnswer{next: cmp.Or(httpClient.Transport, http.DefaultTransport)}
	httpClient.Transport = kept
	answer, err := p.client.Transactions.Sync(ctx, request, option.WithHTTPClient(&httpClient))
	if err != nil {
		return changesPage{}, err
	}
	var sent struct {
		Added    []json.RawMessage `json:"added"`
		Modified []json.RawMessage `json:"modified"`
	}
	if err := json.Unmarshal(kept.body.Bytes(), &sent); err != nil {
		return changesPage{}, fmt.Errorf("read the lines of a Plaid answer: %w", err)
	}
	if len(sent.Added) != len(answer.GetAdded()) || len(sent.Modified) != len(answer.GetModified()) {
		return changesPage{}, errors.New("the lines of a Plaid answer do not match its JSON")
	}

	return changesPage{TransactionsSyncResponse: answer, objects: slices.Concat(sent.Added, sent.Modified)}, nil
}

// keptAnswer copies a successful answer while the SDK reads it, because the SDK's types lose fields and the text of numbers.
type keptAnswer struct {
	next http.RoundTripper
	body bytes.Buffer
}

func (k *keptAnswer) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := k.next.RoundTrip(request)
	if err != nil || response.StatusCode < 200 || response.StatusCode >= 300 {
		return response, err
	}
	response.Body = struct {
		io.Reader
		io.Closer
	}{io.TeeReader(response.Body, &k.body), response.Body}

	return response, nil
}

// changesOf joins the pages of one read. The last page tells how far Plaid's history came and where the next read continues.
func changesOf(pages []changesPage, fromStart bool, today values.CivilDate) (bankfeeds.Changes, error) {
	last := pages[len(pages)-1]
	changes := bankfeeds.Changes{Position: last.GetNextCursor()}
	switch last.GetTransactionsUpdateStatus() {
	case sdk.TransactionsUpdateStatusNotReady:
		changes.History = bankfeeds.HistoryNotReady
	case sdk.TransactionsUpdateStatusHistoricalUpdateComplete:
		changes.History = bankfeeds.HistoryComplete
	default:
		changes.History = bankfeeds.HistoryPartial
	}
	read := make([]bankfeeds.Page, 0, len(pages))
	for _, page := range pages {
		var reported bankfeeds.Page
		for index, transaction := range slices.Concat(page.GetAdded(), page.GetModified()) {
			line, err := lineOf(transaction, page.objects[index])
			if err != nil {
				return bankfeeds.Changes{}, err
			}
			reported.Lines = append(reported.Lines, line)
		}
		for _, removed := range page.GetRemoved() {
			reported.Removed = append(reported.Removed, removed.GetTransactionID())
		}
		read = append(read, reported)
	}
	changes.Lines, changes.Removed = bankfeeds.JoinPages(read)
	if fromStart && len(changes.Lines) > 0 {
		changes.Period = &bankfeeds.Period{From: changes.Lines[0].Day, Through: today}
		for _, line := range changes.Lines {
			if line.Day.Time().Before(changes.Period.From.Time()) {
				changes.Period.From = line.Day
			}
		}
	}

	return changes, nil
}

func lineOf(transaction *sdk.Transaction, object json.RawMessage) (bankfeeds.Line, error) {
	amount, err := decimal(transaction.GetAmount())
	if err != nil {
		return bankfeeds.Line{}, fmt.Errorf("read the amount of a bank line: %w", err)
	}
	line := bankfeeds.Line{
		ID: transaction.GetTransactionID(), Replaces: text(transaction.GetPendingTransactionID()), SourceID: transaction.GetAccountID(),
		BankFacts: transactions.BankFacts{
			// Plaid counts money that leaves the account as positive.
			Amount: amount.Neg(), Currency: text(transaction.GetIsoCurrencyCode()),
			Day: values.CivilDateFromTime(transaction.GetDate()), At: transaction.GetDatetime(), AuthorizedAt: transaction.GetAuthorizedDatetime(),
			Description: cmp.Or(text(transaction.GetOriginalDescription()), transaction.GetName()), Merchant: text(transaction.GetMerchantName()),
			Status: transactions.SettlementStatusPosted, RawPayload: object,
		},
	}
	if transaction.GetPending() {
		line.Status = transactions.SettlementStatusPending
	}
	if authorized := transaction.GetAuthorizedDate(); authorized != nil {
		day := values.CivilDateFromTime(*authorized)
		line.AuthorizedDay = &day
	}
	category := transaction.GetPersonalFinanceCategory()
	line.Category = cmp.Or(text(category.GetDetailed()), text(category.GetPrimary()))

	return line, nil
}
