package transactions

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/mishamsk/mina/internal/services/accounts"
	"github.com/mishamsk/mina/internal/services/values"
)

// The methods in this file have no REST operation. Their caller runs them inside one database transaction and holds the shared
// reference lease around it.

// SuspenseFQN names the account that takes the other side of a bank line until someone says where the money went.
const SuspenseFQN = "system:suspense"

const exchangeFQN = "system:exchange"

// BankFacts is what the bank says about one line.
type BankFacts struct {
	// Description is the bank's own text. It is empty when the bank gives none, and so are Merchant and Category.
	Description string
	Merchant    string
	// Category is the source's category and never a Mina category.
	Category string
	Status   SettlementStatus
	// AuthorizedDay and AuthorizedAt tell when the purchase was made, when the bank says so.
	AuthorizedDay *values.CivilDate
	AuthorizedAt  *time.Time
	// Day is the bank's day for the line, and At its exact time when the bank gives one.
	Day values.CivilDate
	At  *time.Time
	// Amount is in Mina's sign convention: money that enters the account is positive.
	Amount   values.Decimal
	Currency string
}

// ImportDetails is what Mina keeps of the bank's side of a bank line.
type ImportDetails struct {
	BankFacts
	// BankDeletedAt is set while the bank has taken the line back.
	BankDeletedAt *time.Time
}

// BankLineState tells which bank changes a known line takes.
type BankLineState string

const (
	// BankLineInBooks is a line of an active transaction; it follows the bank.
	BankLineInBooks BankLineState = "in_books"
	// BankLineBankDeleted is a line the bank took back; it returns when the bank lists it again.
	BankLineBankDeleted BankLineState = "bank_deleted"
	// BankLineClosed is a line whose transaction a person deleted or cancelled, also when the bank had taken the line back before, or one
	// that an approved possible duplicate retired; no bank change reopens it.
	BankLineClosed BankLineState = "closed"
)

// BankLine is a journal record that carries an outside id and import details.
type BankLine struct {
	// ID is the provider's id of the line.
	ID            string
	TransactionID int64
	RecordID      int64
	State         BankLineState
	Details       ImportDetails
}

// NewBankLine is a line that no record carries yet. Provider is the outside system that ID belongs to.
type NewBankLine struct {
	Provider  string
	ID        string
	AccountID int64
	Facts     BankFacts
}

// Equal tells whether the bank says the same.
func (f BankFacts) Equal(other BankFacts) bool {
	return f.Description == other.Description && f.Merchant == other.Merchant && f.Category == other.Category &&
		f.Status == other.Status && optionalSame(f.AuthorizedDay, other.AuthorizedDay) && optionalInstant(f.AuthorizedAt, other.AuthorizedAt) &&
		f.Day == other.Day && optionalInstant(f.At, other.At) && f.Amount.Cmp(other.Amount) == 0 && f.Currency == other.Currency
}

func optionalSame[T comparable](left *T, right *T) bool {
	return left == right || left != nil && right != nil && *left == *right
}

func optionalInstant(left *time.Time, right *time.Time) bool {
	return left == right || left != nil && right != nil && left.Equal(*right)
}

func (f BankFacts) initiatedDate() values.CivilDate {
	if f.AuthorizedDay != nil {
		return *f.AuthorizedDay
	}
	return f.Day
}

func (f BankFacts) settledAt() time.Time {
	if f.At != nil {
		return *f.At
	}
	return SettlementTimestampFromInitiatedDate(f.Day)
}

// settlement keeps the pending time the record had before the line posted, unless it is later than the posted time.
func (f BankFacts) settlement(pending *time.Time) *SettlementIntent {
	at := f.settledAt()
	if f.Status == SettlementStatusPending {
		return &SettlementIntent{Status: SettlementStatusPending, PendingDate: &at}
	}
	if pending != nil && pending.After(at) {
		pending = nil
	}
	return &SettlementIntent{Status: SettlementStatusPosted, PendingDate: pending, PostedDate: &at}
}

// BankLines finds the bank lines that carry one of the provider's ids, deleted ones included.
func (s *Service) BankLines(ctx context.Context, provider string, ids []string) ([]BankLine, error) {
	return s.repo.BankLines(ctx, provider, ids)
}

// AddBankLine books a new line against system:suspense.
func (s *Service) AddBankLine(ctx context.Context, line NewBankLine) error {
	suspense, err := s.accounts.ActiveReferenceByFQN(ctx, SuspenseFQN, accounts.ReferenceOptions{})
	if err != nil {
		return err
	}
	created, err := s.Create(ctx, CreateInput{InitiatedDate: line.Facts.initiatedDate(), Records: []JournalRecordInput{
		{
			AccountID: line.AccountID, Currency: line.Facts.Currency, Amount: line.Facts.Amount, Settlement: line.Facts.settlement(nil),
			ReconciliationStatus: ReconciliationStatusUnreconciled, Source: SourceImported, ExternalID: &line.ID, ExternalSystem: &line.Provider,
		},
		{
			AccountID: suspense.ID, Currency: line.Facts.Currency, Amount: line.Facts.Amount.Neg(),
			ReconciliationStatus: ReconciliationStatusUnreconciled, Source: SourceManual,
		},
	}})
	if err != nil {
		return err
	}
	bank := slices.IndexFunc(created.Records, func(record JournalRecord) bool { return record.AccountID == line.AccountID })

	return s.repo.AddImportDetails(ctx, created.Records[bank].ID, line.Facts)
}

// FollowBankLine applies what the bank changed on a line in the books. A fact the bank did not change stays as a person left it.
func (s *Service) FollowBankLine(ctx context.Context, line BankLine, facts BankFacts) error {
	current, err := s.Get(ctx, line.TransactionID, false)
	if err != nil {
		return err
	}
	said := line.Details.BankFacts
	desired := UpdateInput{InitiatedDate: current.InitiatedDate, Records: retainedRecords(current.Records)}
	if facts.initiatedDate() != said.initiatedDate() {
		desired.InitiatedDate = facts.initiatedDate()
	}
	for index, record := range current.Records {
		if record.ID != line.RecordID {
			continue
		}
		// A person can move the record to an account whose records have no settlement.
		if desired.Records[index].Settlement != nil && (facts.Status != said.Status || !facts.settledAt().Equal(said.settledAt())) {
			desired.Records[index].Settlement = facts.settlement(record.PendingDate)
		}
		if facts.Amount.Cmp(said.Amount) != 0 {
			if desired.Records, err = s.followAmount(ctx, current.Records, index, facts.Amount, desired.Records); err != nil {
				return err
			}
		}
	}
	if _, err := s.replaceCurrent(ctx, current, desired); err != nil {
		return err
	}

	return s.repo.SetImportDetails(ctx, line.RecordID, facts)
}

// followAmount gives the bank record its new amount. One other record can simply follow; in any other transaction
// system:suspense takes the difference and the line is open for review again.
func (s *Service) followAmount(ctx context.Context, current []JournalRecord, bank int, amount values.Decimal, desired []UpdateJournalRecordInput) ([]UpdateJournalRecordInput, error) {
	if len(current) == 2 {
		if other := 1 - bank; current[other].Import == nil && current[other].Currency == current[bank].Currency {
			desired[bank].Amount, desired[other].Amount = amount, amount.Neg()
			return desired, nil
		}
	}
	desired[bank].ReconciliationStatus = ReconciliationStatusUnreconciled
	for _, record := range current {
		// An exchange takes no suspense record, so a person corrects its amounts.
		if record.AccountFQN == exchangeFQN {
			return desired, nil
		}
	}
	desired[bank].Amount = amount

	return s.balanceWithSuspense(ctx, desired, current[bank].Currency)
}

// balanceWithSuspense sets the system:suspense record of a currency so that the currency balances. It creates the record when it
// is missing and drops it when nothing is left for it.
func (s *Service) balanceWithSuspense(ctx context.Context, records []UpdateJournalRecordInput, currency string) ([]UpdateJournalRecordInput, error) {
	suspense, err := s.accounts.ActiveReferenceByFQN(ctx, SuspenseFQN, accounts.ReferenceOptions{})
	if err != nil {
		return nil, err
	}
	placeholder := UpdateJournalRecordInput{JournalRecordInput: JournalRecordInput{
		AccountID: suspense.ID, Currency: currency, ReconciliationStatus: ReconciliationStatusUnreconciled, Source: SourceManual,
	}}
	kept := make([]UpdateJournalRecordInput, 0, len(records)+1)
	for _, record := range records {
		if record.Currency == currency && record.AccountID == suspense.ID && placeholder.RecordID == nil && record.RecordID != nil {
			placeholder = record
			continue
		}
		kept = append(kept, record)
	}
	difference, err := differenceIn(kept, currency)
	if err != nil {
		return nil, err
	}
	if difference.IsZero() {
		return kept, nil
	}
	placeholder.Amount = difference.Neg()

	return append(kept, placeholder), nil
}

// retainedRecords describes a replacement that changes nothing.
func retainedRecords(records []JournalRecord) []UpdateJournalRecordInput {
	retained := make([]UpdateJournalRecordInput, 0, len(records))
	for _, record := range records {
		retained = append(retained, UpdateJournalRecordInput{RecordID: &record.ID, JournalRecordInput: JournalRecordInput{
			AccountID: record.AccountID, MemberID: record.MemberID, Currency: record.Currency, Amount: record.Amount, CategoryID: record.CategoryID,
			TagIDs: record.TagIDs, Memo: record.Memo, Settlement: recordSettlement(record), ReconciliationStatus: record.ReconciliationStatus,
		}})
	}

	return retained
}

func recordSettlement(record JournalRecord) *SettlementIntent {
	switch {
	case record.PostedDate != nil:
		return &SettlementIntent{Status: SettlementStatusPosted, PendingDate: record.PendingDate, PostedDate: record.PostedDate}
	case record.PendingDate != nil:
		return &SettlementIntent{Status: SettlementStatusPending, PendingDate: record.PendingDate}
	default:
		return nil
	}
}

// MoveBankLine gives a line, whatever its state, the id the provider now uses for it.
func (s *Service) MoveBankLine(ctx context.Context, line BankLine, id string) error {
	return s.repo.SetBankLineID(ctx, line.RecordID, id)
}

// DeleteBankLine deletes the transaction of a line in the books because the bank took the line back. A transaction that holds
// another bank line stays, without this one.
func (s *Service) DeleteBankLine(ctx context.Context, line BankLine) error {
	current, err := s.Get(ctx, line.TransactionID, false)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(current.Records, func(record JournalRecord) bool { return record.Import != nil && record.ID != line.RecordID }) {
		if err := s.repo.Tombstone(ctx, line.TransactionID); err != nil {
			return err
		}
		return s.repo.MarkBankDeleted(ctx, line.RecordID)
	}
	if err := s.repo.TombstoneRecord(ctx, line.RecordID); err != nil {
		return err
	}
	if err := s.repo.MarkBankDeleted(ctx, line.RecordID); err != nil {
		return err
	}

	return s.rebalance(ctx, line.TransactionID, func(record JournalRecord) bool { return record.Import != nil })
}

// ForgetBankLinesWithoutAccount lets go of each line that the bank took back from an account that was deleted since. It has no place to
// return to, so the bank can list it again only as a new one.
func (s *Service) ForgetBankLinesWithoutAccount(ctx context.Context) error {
	return s.repo.ForgetBankDeletedWithoutAccount(ctx)
}

// RestoreBankLine brings back what DeleteBankLine deleted. A transaction that went on without the line, or that returns without a record
// whose category, tag, member or account is gone, is balanced again.
func (s *Service) RestoreBankLine(ctx context.Context, line BankLine) error {
	if err := s.repo.RestoreBankDeleted(ctx, line.TransactionID, line.RecordID); err != nil {
		return err
	}

	return s.rebalance(ctx, line.TransactionID, func(record JournalRecord) bool { return record.ID == line.RecordID })
}

// rebalance lets system:suspense take the difference in every currency of a transaction that lost or regained a record, and reopens the
// records that isOpen names. A transaction that balances stays as it is.
func (s *Service) rebalance(ctx context.Context, transactionID int64, isOpen func(JournalRecord) bool) error {
	// An exchange that lost a side has no class, so the service's own read would refuse it.
	current, err := s.repo.Get(ctx, transactionID, false)
	if err != nil {
		return err
	}
	differences := map[string]values.Decimal{}
	records := make([]UpdateJournalRecordInput, 0, len(current.Records))
	for index, record := range retainedRecords(current.Records) {
		difference, err := differences[record.Currency].Add(record.Amount)
		if err != nil {
			return err
		}
		differences[record.Currency] = difference
		// An exchange with one side left is none, and suspense takes the place of its markers.
		if current.Records[index].AccountFQN == exchangeFQN {
			continue
		}
		if isOpen(current.Records[index]) {
			record.ReconciliationStatus = ReconciliationStatusUnreconciled
		}
		records = append(records, record)
	}
	currencies := slices.Sorted(maps.Keys(differences))
	if !slices.ContainsFunc(currencies, func(currency string) bool { return !differences[currency].IsZero() }) {
		return nil
	}
	for _, currency := range currencies {
		if records, err = s.balanceWithSuspense(ctx, records, currency); err != nil {
			return err
		}
	}
	_, err = s.replaceCurrent(ctx, current, UpdateInput{InitiatedDate: current.InitiatedDate, Records: records})

	return err
}

func differenceIn(records []UpdateJournalRecordInput, currency string) (values.Decimal, error) {
	var sum values.Decimal
	var err error
	for _, record := range records {
		if record.Currency == currency {
			if sum, err = sum.Add(record.Amount); err != nil {
				return values.Decimal{}, err
			}
		}
	}

	return sum, nil
}

// withWholeBankLines adds to the selected records every record of a transaction whose bank line is selected.
func withWholeBankLines(recordIDs []int64, affected []Transaction) []int64 {
	selected := idSet(recordIDs)
	expanded := append([]int64{}, recordIDs...)
	for _, transaction := range affected {
		isSelected := func(record JournalRecord) bool {
			_, ok := selected[record.ID]
			return ok
		}
		if !slices.ContainsFunc(transaction.Records, func(record JournalRecord) bool { return record.Import != nil && isSelected(record) }) {
			continue
		}
		for _, record := range transaction.Records {
			if !isSelected(record) {
				expanded = append(expanded, record.ID)
			}
		}
	}

	return expanded
}

// reconciledWithBankLine reconciles every record of a replacement that reconciles a bank line.
func reconciledWithBankLine(currentByID map[int64]JournalRecord, records []UpdateJournalRecordInput) []UpdateJournalRecordInput {
	if !slices.ContainsFunc(records, func(record UpdateJournalRecordInput) bool {
		if record.RecordID == nil || record.ReconciliationStatus != ReconciliationStatusReconciled {
			return false
		}
		current := currentByID[*record.RecordID]
		return current.Import != nil && current.ReconciliationStatus == ReconciliationStatusUnreconciled
	}) {
		return records
	}
	reconciled := slices.Clone(records)
	for index := range reconciled {
		reconciled[index].ReconciliationStatus = ReconciliationStatusReconciled
	}

	return reconciled
}
