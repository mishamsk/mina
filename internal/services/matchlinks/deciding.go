package matchlinks

import (
	"context"
	"errors"
	"slices"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/recurring"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

// Approve merges the records of each named link as they are now, in one database transaction. A link that cannot be approved is
// skipped with the reason. A request that names several takes only pairs that leave no doubt.
func (s *Service) Approve(ctx context.Context, ids []int64) (ApprovalResult, error) {
	var skipped []Skipped
	var merged []Link
	if err := s.atomically(ctx, func(ctx context.Context, books Books) error {
		ledger, err := books.Repository.Ledger(ctx)
		if err != nil {
			return err
		}
		links, err := books.Repository.All(ctx)
		if err != nil {
			return err
		}
		batch := approvalBatch{
			books: books, waiting: byKey(match(ledger, links)), lines: make(map[int64]Line, len(ledger.Lines)),
			confirmed: map[int64]bool{}, isOne: len(ids) == 1, today: values.LocalCivilDateFromTime(s.clock.Now()),
		}
		for _, line := range ledger.Lines {
			batch.lines[line.RecordID] = line
		}
		for _, id := range ids {
			link, reason, err := batch.approve(ctx, id)
			switch {
			case err != nil:
				return err
			case reason != "":
				skipped = append(skipped, Skipped{LinkID: id, Reason: reason})
			default:
				merged = append(merged, link)
			}
		}
		return nil
	}); err != nil {
		return ApprovalResult{}, err
	}
	read, err := views(ctx, s.books.Transactions, merged)

	return ApprovalResult{Merged: read, Skipped: skipped}, err
}

// approvalBatch judges by the books as they were before it.
type approvalBatch struct {
	books   Books
	waiting map[pairKey]Pair
	lines   map[int64]Line
	// confirmed holds the expected transactions that the batch confirmed. Another bank line matches them as typed entries by now.
	confirmed map[int64]bool
	isOne     bool
	today     values.CivilDate
}

func (b approvalBatch) approve(ctx context.Context, id int64) (Link, SkipReason, error) {
	link, err := b.books.Repository.Get(ctx, id)
	switch {
	case errors.Is(err, services.ErrNotFound) || err == nil && link.State != StateProposed:
		return Link{}, SkippedNotProposed, nil
	case err != nil:
		return Link{}, "", err
	}
	pair, isWaiting := b.waiting[link.key()]
	if !isWaiting || b.confirmed[link.Other.TransactionID] {
		return Link{}, SkippedNoLongerMatches, nil
	}
	if line := b.lines[link.Record.RecordID]; !b.isOne {
		switch {
		case link.Kind != KindExpectedBill && link.Kind != KindTypedEntry:
			return Link{}, SkippedNeedsOwnRequest, nil
		case !pair.IsExact:
			return Link{}, SkippedNotExact, nil
		case !line.IsPosted:
			return Link{}, SkippedPending, nil
		case !line.IsPlain || line.CarriesWork:
			return Link{}, SkippedNotPlainImport, nil
		}
	}
	approved, err := b.merge(ctx, link)
	if err != nil {
		return Link{}, "", err
	}
	if err := b.withdrawOthers(ctx, link); err != nil {
		return Link{}, "", err
	}

	return approved, "", b.books.Repository.Settle(ctx, approved)
}

// merge changes the books and returns the link as it is stored from then on.
func (b approvalBatch) merge(ctx context.Context, link Link) (Link, error) {
	link.State = StateApproved
	absorbed := link.Record
	var err error
	switch link.Kind {
	case KindExpectedBill:
		// A bank can date a line ahead, and nothing is confirmed on a day to come. The merge sets the bank's day.
		day := b.lines[link.Record.RecordID].InitiatedDay
		if day.Time().After(b.today.Time()) {
			day = b.today
		}
		posted := transactions.SettlementTimestampFromInitiatedDate(day)
		if _, err = b.books.Recurring.ConfirmExpected(ctx, link.Other.TransactionID, recurring.ConfirmExpectedInput{
			ActualDate: &day, Settlement: transactions.SettlementIntent{Status: transactions.SettlementStatusPosted, PostedDate: &posted},
		}); err != nil {
			return Link{}, err
		}
		b.confirmed[link.Other.TransactionID] = true
		err = b.books.Transactions.MergeBankLine(ctx, link.Record, link.Other)
	case KindTypedEntry:
		err = b.books.Transactions.MergeBankLine(ctx, link.Record, link.Other)
	case KindTransfer:
		absorbed = link.Other
		link.Other.TransactionID = link.Record.TransactionID
		link.Other.RecordID, err = b.books.Transactions.JoinTransfer(ctx, link.Record, absorbed)
	case KindPossibleDuplicate:
		err = b.books.Transactions.SupersedeBankLine(ctx, link.Other, link.Record)
	}
	link.Absorbed = &absorbed

	return link, err
}

// withdrawOthers removes every other proposal on either record of a link that was just approved.
func (b approvalBatch) withdrawOthers(ctx context.Context, approved Link) error {
	links, err := b.books.Repository.All(ctx)
	if err != nil {
		return err
	}
	var others []int64
	for _, link := range links {
		if link.ID != approved.ID && link.State == StateProposed && link.names(approved.Record.RecordID, approved.Other.RecordID) {
			others = append(others, link.ID)
		}
	}

	return b.books.Repository.Withdraw(ctx, others)
}

func (l Link) names(recordIDs ...int64) bool {
	return slices.Contains(recordIDs, l.Record.RecordID) || slices.Contains(recordIDs, l.Other.RecordID) ||
		l.Absorbed != nil && slices.Contains(recordIDs, l.Absorbed.RecordID)
}

// Split undoes an approval and rejects the pair, or refuses when the books went on in a way that leaves no clean cut. A link that is
// not approved stays as it is.
func (s *Service) Split(ctx context.Context, id int64) (View, error) {
	if err := s.atomically(ctx, func(ctx context.Context, books Books) error {
		link, err := existing(ctx, books.Repository, id)
		if err != nil {
			return err
		}
		if link.State != StateApproved {
			return nil
		}
		if refusal, err := splitRefusal(ctx, books, link); err != nil {
			return err
		} else if refusal != "" {
			return services.Conflict("this match link can no longer be split apart: " + refusal)
		}
		absorbed := *link.Absorbed
		link.State, link.Absorbed = StateRejected, nil
		switch link.Kind {
		case KindExpectedBill, KindTypedEntry:
			err = books.Transactions.UnmergeBankLine(ctx, absorbed, link.Other)
		case KindTransfer:
			err = books.Transactions.SplitTransfer(ctx, link.Record, link.Other.RecordID, absorbed)
			link.Other = absorbed
		case KindPossibleDuplicate:
			err = books.Transactions.UnsupersedeBankLine(ctx, link.Other, absorbed)
		}
		if err != nil {
			return err
		}

		return books.Repository.Settle(ctx, link)
	}); err != nil {
		return View{}, err
	}

	return s.get(ctx, id)
}

func splitRefusal(ctx context.Context, books Books, link Link) (string, error) {
	read, err := views(ctx, books.Transactions, []Link{link})
	if err != nil {
		return "", err
	}
	survivor := read[0].OtherTransaction
	isActive := survivor.TombstonedAt == nil && survivor.LifecycleStatus == transactions.LifecycleStatusActive
	holds := func(recordID int64) bool {
		return slices.ContainsFunc(survivor.Records, func(record transactions.JournalRecord) bool { return record.ID == recordID })
	}
	isTransfer := link.Kind == KindTransfer
	if !isActive || !holds(link.Other.RecordID) || isTransfer && !holds(link.Record.RecordID) {
		return "the merged entry was deleted or cancelled", nil
	}
	if isTransfer && slices.ContainsFunc(survivor.Records, func(record transactions.JournalRecord) bool {
		return record.ID != link.Record.RecordID && record.ID != link.Other.RecordID && record.AccountFQN != transactions.SuspenseFQN
	}) {
		return "the transfer holds more than its two bank lines now", nil
	}
	links, err := books.Repository.All(ctx)
	if err != nil {
		return "", err
	}
	if slices.ContainsFunc(links, func(later Link) bool {
		return later.State == StateApproved && later.UpdatedAt.After(link.UpdatedAt) && later.names(link.Record.RecordID, link.Other.RecordID, link.Absorbed.RecordID)
	}) {
		return "one of its records was merged again later, so split that match link apart first", nil
	}

	return "", nil
}
