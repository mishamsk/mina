// Package matchlinks proposes pairs of journal records that may be one event, and merges or separates them when a person decides.
package matchlinks

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/recurring"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

// Kind says what a match link takes its two records for.
type Kind string

const (
	// KindExpectedBill is a bank line and a record of an expected transaction.
	KindExpectedBill Kind = "expected_bill"
	// KindTypedEntry is a bank line and a record of an active transaction that is no bank line.
	KindTypedEntry Kind = "typed_entry"
	// KindTransfer is the outgoing and the incoming bank line of one transfer.
	KindTransfer Kind = "transfer"
	// KindPossibleDuplicate is a bank line and an earlier one that the bank no longer lists.
	KindPossibleDuplicate Kind = "possible_duplicate"
)

// State is how far a match link is decided.
type State string

const (
	// StateProposed waits for a person.
	StateProposed State = "proposed"
	// StateApproved made one record, or one transaction, of two.
	StateApproved State = "approved"
	// StateRejected keeps the pair from being proposed again.
	StateRejected State = "rejected"
)

// Basis is what a proposal rests on.
type Basis string

const (
	// BasisEqualAmount means equal amounts, or equal opposite ones for a transfer.
	BasisEqualAmount Basis = "equal_amount"
	// BasisCloseAmount means amounts that differ a little.
	BasisCloseAmount Basis = "close_amount"
	// BasisBankDeleted means that the bank deleted the earlier line.
	BasisBankDeleted Basis = "bank_deleted"
	// BasisLeftOut means that the bank's complete history came without the earlier line.
	BasisLeftOut Basis = "left_out"
	// BasisByHand means that a person or an agent proposed the pair.
	BasisByHand Basis = "by_hand"
)

// Link is a stored match link.
type Link struct {
	ID      int64
	Kind    Kind
	State   State
	Basis   Basis
	IsExact bool
	// Record is the bank line: the outgoing one of a transfer, and the later one of a possible duplicate.
	Record transactions.RecordRef
	// Other is the entry, the incoming line of a transfer, or the earlier line of a possible duplicate.
	Other transactions.RecordRef
	// Absorbed is the record that an approval deleted in favor of another; it is nil in every other state.
	Absorbed  *transactions.RecordRef
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (l Link) key() pairKey {
	return keyOf(l.Kind, l.Record.RecordID, l.Other.RecordID)
}

// View is a match link with what a person needs to decide on it.
type View struct {
	Link
	// Transaction holds Record and OtherTransaction holds Other. Both are the same for an approved transfer.
	Transaction      transactions.Transaction
	OtherTransaction transactions.Transaction
	// Revision changes with either transaction. An approval names the one it was decided on.
	Revision string
	Discards Discards
}

// Discards is what an approval would lose: everything on the import it deletes that a plain import does not have.
type Discards struct {
	AccountIDs  []int64
	CategoryIDs []int64
	TagIDs      []int64
	MemberIDs   []int64
	Memos       []string
}

// ListOptions selects match links; a nil field selects all.
type ListOptions struct {
	State *State
	Kind  *Kind
	// AccountID selects links with a record on the account.
	AccountID *int64
	Limit     *int
	Offset    int
}

// Approval names a proposed match link and the revision of it that a person saw.
type Approval struct {
	LinkID   int64
	Revision string
}

// SkipReason says why an approval left a match link alone.
type SkipReason string

const (
	// SkippedNotProposed means that the link is decided already, or that its proposal was withdrawn.
	SkippedNotProposed SkipReason = "not_proposed"
	// SkippedChanged means that one of the transactions changed after the link was read.
	SkippedChanged SkipReason = "changed"
	// SkippedNoLongerMatches means that the records no longer qualify for the kind.
	SkippedNoLongerMatches SkipReason = "no_longer_matches"
	// SkippedNeedsOwnRequest means that this kind is approved one link at a time. It and the reasons below hold only for a
	// request that names several links.
	SkippedNeedsOwnRequest SkipReason = "needs_own_request"
	// SkippedNotExact means that the amounts differ or that a record has another candidate.
	SkippedNotExact SkipReason = "not_exact"
	// SkippedPending means that the bank line is not posted yet.
	SkippedPending SkipReason = "pending"
	// SkippedNotPlainImport means that the bank line carries work, which the approval would discard.
	SkippedNotPlainImport SkipReason = "not_plain_import"
)

// Skipped is a match link that an approval left alone.
type Skipped struct {
	LinkID int64
	Reason SkipReason
}

// ApprovalResult accounts for every link that a request named.
type ApprovalResult struct {
	Merged  []View
	Skipped []Skipped
}

// Repository stores match links and reads what they can join.
type Repository interface {
	Ledger(ctx context.Context) (Ledger, error)
	// List returns the newest links first.
	List(ctx context.Context, opts ListOptions) (services.PaginatedList[Link], error)
	All(ctx context.Context) ([]Link, error)
	// Get returns services.ErrNotFound for an unknown link.
	Get(ctx context.Context, id int64) (Link, error)
	// Propose stores new proposals and returns their ids.
	Propose(ctx context.Context, pairs []Pair) ([]int64, error)
	// Repropose makes a link a proposal with the pair's basis and exactness.
	Repropose(ctx context.Context, id int64, pair Pair) error
	Withdraw(ctx context.Context, ids []int64) error
	// Settle stores a decision. An approval changes which records a link names.
	Settle(ctx context.Context, link Link) error
}

// Transactions reads the transactions of match links and changes them inside a batch.
type Transactions interface {
	ListIncludingDeleted(ctx context.Context, ids []int64) ([]transactions.Transaction, error)
	MergeBankLine(ctx context.Context, line transactions.RecordRef, entry transactions.RecordRef) error
	UnmergeBankLine(ctx context.Context, line transactions.RecordRef, entry transactions.RecordRef) error
	JoinTransfer(ctx context.Context, outgoing transactions.RecordRef, incoming transactions.RecordRef) (int64, error)
	SplitTransfer(ctx context.Context, outgoing transactions.RecordRef, joined int64, own transactions.RecordRef) error
	SupersedeBankLine(ctx context.Context, earlier transactions.RecordRef, current transactions.RecordRef) error
	UnsupersedeBankLine(ctx context.Context, earlier transactions.RecordRef, current transactions.RecordRef) error
}

// Recurring creates and confirms expected transactions.
type Recurring interface {
	CatchUp(ctx context.Context, today values.CivilDate) error
	ConfirmExpected(ctx context.Context, id int64, input recurring.ConfirmExpectedInput) (transactions.Transaction, error)
}

// Books is what one batch works with, all of it inside the batch's database transaction.
type Books struct {
	Repository   Repository
	Transactions Transactions
	Recurring    Recurring
}

// Atomically runs a batch in one database transaction, apart from other batches.
type Atomically func(ctx context.Context, batch func(ctx context.Context, books Books) error) error

// Clock supplies today.
type Clock interface {
	Now() time.Time
}

// Service owns match links.
type Service struct {
	books      Books
	atomically Atomically
	clock      Clock
}

// NewService creates the service. It reads through books and changes them in batches.
func NewService(books Books, atomically Atomically, clock Clock) *Service {
	return &Service{books: books, atomically: atomically, clock: clock}
}

// List returns match links, newest first.
func (s *Service) List(ctx context.Context, opts ListOptions) (services.PaginatedList[View], error) {
	links, err := s.books.Repository.List(ctx, opts)
	if err != nil {
		return services.PaginatedList[View]{}, err
	}
	listed, err := views(ctx, s.books.Transactions, links.Items)

	return services.PaginatedList[View]{Items: listed, TotalCount: links.TotalCount}, err
}

// Find brings recurring transactions up to today and proposes what matches now. It returns the number of new proposals.
func (s *Service) Find(ctx context.Context) (int, error) {
	if err := s.books.Recurring.CatchUp(ctx, values.LocalCivilDateFromTime(s.clock.Now())); err != nil {
		return 0, err
	}

	return s.Propose(ctx)
}

// Propose brings the proposals in line with the books and returns the number of new ones.
func (s *Service) Propose(ctx context.Context) (int, error) {
	var proposed int
	err := s.atomically(ctx, func(ctx context.Context, books Books) error {
		waiting, links, err := waitingPairs(ctx, books.Repository)
		if err != nil {
			return err
		}
		var withdrawn []int64
		for _, link := range links {
			if link.State != StateProposed {
				continue
			}
			pair, isWaiting := waiting[link.key()]
			delete(waiting, link.key())
			switch {
			case !isWaiting:
				withdrawn = append(withdrawn, link.ID)
			case pair.IsExact != link.IsExact || pair.Basis != link.Basis:
				if err := books.Repository.Repropose(ctx, link.ID, pair); err != nil {
					return err
				}
			}
		}
		if err := books.Repository.Withdraw(ctx, withdrawn); err != nil {
			return err
		}
		added := slices.SortedFunc(maps.Values(waiting), func(left Pair, right Pair) int {
			return cmp.Or(cmp.Compare(left.Record.RecordID, right.Record.RecordID), cmp.Compare(left.Other.RecordID, right.Other.RecordID))
		})
		proposed = len(added)
		_, err = books.Repository.Propose(ctx, added)

		return err
	})

	return proposed, err
}

// waitingPairs finds the pairs that wait for a decision now, and reads the links beside them.
func waitingPairs(ctx context.Context, repo Repository) (map[pairKey]Pair, []Link, error) {
	ledger, err := repo.Ledger(ctx)
	if err != nil {
		return nil, nil, err
	}
	links, err := repo.All(ctx)
	if err != nil {
		return nil, nil, err
	}

	return byKey(match(ledger, links)), links, nil
}

func byKey(pairs []Pair) map[pairKey]Pair {
	keyed := make(map[pairKey]Pair, len(pairs))
	for _, pair := range pairs {
		keyed[pair.key()] = pair
	}

	return keyed
}

// Create proposes a pair that a person or an agent chose. The records may be given either way round, and their nature decides the
// kind. A rejected pair is proposed again, and one that is proposed already stays as it is.
func (s *Service) Create(ctx context.Context, recordID int64, otherID int64) (View, error) {
	var id int64
	if err := s.atomically(ctx, func(ctx context.Context, books Books) error {
		ledger, err := books.Repository.Ledger(ctx)
		if err != nil {
			return err
		}
		pair, refusal := pairOf(ledger, recordID, otherID)
		if refusal != "" {
			return services.InvalidRequest("these records cannot be linked: " + refusal)
		}
		pair.Basis = BasisByHand
		links, err := books.Repository.All(ctx)
		if err != nil {
			return err
		}
		if at := slices.IndexFunc(links, func(link Link) bool { return link.key() == pair.key() }); at >= 0 {
			if id = links[at].ID; links[at].State == StateProposed {
				return nil
			}
			links[at].State, links[at].Basis = StateProposed, BasisByHand
		} else {
			links = append(links, Link{Kind: pair.Kind, State: StateProposed, Basis: BasisByHand, Record: pair.Record, Other: pair.Other})
		}
		pair.IsExact = byKey(match(ledger, links))[pair.key()].IsExact
		if id != 0 {
			return books.Repository.Repropose(ctx, id, pair)
		}
		ids, err := books.Repository.Propose(ctx, []Pair{pair})
		if err != nil {
			return err
		}
		id = ids[0]
		return nil
	}); err != nil {
		return View{}, err
	}

	return s.get(ctx, id)
}

// Reject keeps a proposed pair from being proposed again.
func (s *Service) Reject(ctx context.Context, id int64) (View, error) {
	if err := s.atomically(ctx, func(ctx context.Context, books Books) error {
		link, err := existing(ctx, books.Repository, id)
		if err != nil {
			return err
		}
		if link.State != StateProposed {
			return services.Conflict("only a proposed match link can be rejected")
		}
		link.State = StateRejected

		return books.Repository.Settle(ctx, link)
	}); err != nil {
		return View{}, err
	}

	return s.get(ctx, id)
}

func existing(ctx context.Context, repo Repository, id int64) (Link, error) {
	link, err := repo.Get(ctx, id)
	if errors.Is(err, services.ErrNotFound) {
		return Link{}, services.NotFound("match link not found")
	}

	return link, err
}

func (s *Service) get(ctx context.Context, id int64) (View, error) {
	link, err := existing(ctx, s.books.Repository, id)
	if err != nil {
		return View{}, err
	}
	read, err := views(ctx, s.books.Transactions, []Link{link})
	if err != nil {
		return View{}, err
	}

	return read[0], nil
}

// views adds to each link its two transactions and what follows from them.
func views(ctx context.Context, reader Transactions, links []Link) ([]View, error) {
	ids := make([]int64, 0, 2*len(links))
	for _, link := range links {
		ids = append(ids, link.Record.TransactionID, link.Other.TransactionID)
	}
	slices.Sort(ids)
	read, err := reader.ListIncludingDeleted(ctx, slices.Compact(ids))
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]transactions.Transaction, len(read))
	for _, transaction := range read {
		byID[transaction.ID] = transaction
	}
	built := make([]View, 0, len(links))
	for _, link := range links {
		view := View{Link: link, Transaction: byID[link.Record.TransactionID], OtherTransaction: byID[link.Other.TransactionID]}
		view.Revision = fmt.Sprintf("%d-%d", view.Transaction.UpdatedAt.UnixMicro(), view.OtherTransaction.UpdatedAt.UnixMicro())
		if link.State == StateProposed {
			view.Discards = discardsOf(view)
		}
		built = append(built, view)
	}

	return built, nil
}

func discardsOf(view View) Discards {
	absorbed, line := view.Transaction, view.Record.RecordID
	if view.Kind == KindTransfer {
		absorbed, line = view.OtherTransaction, view.Other.RecordID
	}
	var discards Discards
	for _, record := range absorbed.Records {
		if record.ID != line && record.AccountFQN != transactions.SuspenseFQN {
			discards.AccountIDs = addNew(discards.AccountIDs, record.AccountID)
		}
		if record.CategoryID != nil {
			discards.CategoryIDs = addNew(discards.CategoryIDs, *record.CategoryID)
		}
		if record.MemberID != nil {
			discards.MemberIDs = addNew(discards.MemberIDs, *record.MemberID)
		}
		if record.Memo != nil {
			discards.Memos = addNew(discards.Memos, *record.Memo)
		}
		for _, tagID := range record.TagIDs {
			discards.TagIDs = addNew(discards.TagIDs, tagID)
		}
	}

	return discards
}

func addNew[T comparable](values []T, value T) []T {
	if slices.Contains(values, value) {
		return values
	}

	return append(values, value)
}
