package plaid

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	sdk "github.com/plaid/plaid-go/v52"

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

func (p *Provider) readPages(ctx context.Context, accessToken string, position string) ([]*sdk.TransactionsSyncResponse, error) {
	var pages []*sdk.TransactionsSyncResponse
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

func (p *Provider) readPage(ctx context.Context, accessToken string, position string) (*sdk.TransactionsSyncResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, pageTimeout)
	defer cancel()
	count, originalDescription := pageLines, true
	request := &sdk.TransactionsSyncRequest{
		AccessToken: accessToken, Count: &count, Options: &sdk.TransactionsSyncRequestOptions{IncludeOriginalDescription: &originalDescription},
	}
	if position != "" {
		request.Cursor = &position
	}
	return p.client.Transactions.Sync(ctx, request)
}

// changesOf joins the pages of one read. The last page tells how far Plaid's history came and where the next read continues.
func changesOf(pages []*sdk.TransactionsSyncResponse, fromStart bool, today values.CivilDate) (bankfeeds.Changes, error) {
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
		for _, transaction := range slices.Concat(page.GetAdded(), page.GetModified()) {
			line, err := lineOf(transaction)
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

func lineOf(transaction *sdk.Transaction) (bankfeeds.Line, error) {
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
			Status: transactions.SettlementStatusPosted,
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
