package transactions

import (
	"context"
	"slices"

	"github.com/mishamsk/mina/internal/services/accounts"
)

// The methods in this file have no REST operation either. Match links decide when two records are one and call them.

// RecordRef names a journal record together with its transaction.
type RecordRef struct {
	TransactionID int64
	RecordID      int64
}

// ListIncludingDeleted reads transactions by id, a deleted one with the records deleted together with it.
func (s *Service) ListIncludingDeleted(ctx context.Context, ids []int64) ([]Transaction, error) {
	listed, err := s.repo.TransactionsIncludingDeleted(ctx, ids)
	if err != nil {
		return nil, err
	}
	for index := range listed {
		if listed[index], err = ClassifyTransaction(listed[index]); err != nil {
			return nil, err
		}
	}

	return listed, nil
}

// MergeBankLine makes an entry's record the bank line and deletes the transaction that the line had of its own. The entry takes the
// bank's date, settlement and amount and keeps everything else. It is reconciled unless a difference is left in suspense.
func (s *Service) MergeBankLine(ctx context.Context, line RecordRef, entry RecordRef) error {
	own, err := s.Get(ctx, line.TransactionID, false)
	if err != nil {
		return err
	}
	bank := journalRecordsByID(own.Records)[line.RecordID]
	if err := s.deleteMergedAway(ctx, line.TransactionID); err != nil {
		return err
	}
	if err := s.repo.MoveBankLines(ctx, map[int64]int64{line.RecordID: entry.RecordID}); err != nil {
		return err
	}
	current, err := s.Get(ctx, entry.TransactionID, false)
	if err != nil {
		return err
	}
	isEntry := func(record UpdateJournalRecordInput) bool {
		return record.RecordID != nil && *record.RecordID == entry.RecordID
	}
	records := retainedRecords(current.Records)
	at := slices.IndexFunc(records, isEntry)
	records[at].Settlement = recordSettlement(bank)
	if records[at].Amount.Cmp(bank.Import.Amount) != 0 {
		if records, err = s.followAmount(ctx, current.Records, at, bank.Import.Amount, records); err != nil {
			return err
		}
		at = slices.IndexFunc(records, isEntry)
	}
	suspense, err := s.accounts.ActiveReferenceByFQN(ctx, SuspenseFQN, accounts.ReferenceOptions{})
	if err != nil {
		return err
	}
	isOpen := records[at].Amount.Cmp(bank.Import.Amount) != 0 ||
		slices.ContainsFunc(records, func(record UpdateJournalRecordInput) bool { return record.AccountID == suspense.ID })
	for index := range records {
		if !isOpen {
			records[index].ReconciliationStatus = ReconciliationStatusReconciled
		}
	}
	if isOpen {
		records[at].ReconciliationStatus = ReconciliationStatusUnreconciled
	}
	_, err = s.replaceCurrent(ctx, current, UpdateInput{InitiatedDate: bank.Import.initiatedDate(), Records: records})

	return err
}

// UnmergeBankLine undoes MergeBankLine: the line is a plain import again, and the entry keeps everything but the line.
func (s *Service) UnmergeBankLine(ctx context.Context, line RecordRef, entry RecordRef) error {
	if err := s.repo.MoveBankLines(ctx, map[int64]int64{entry.RecordID: line.RecordID}); err != nil {
		return err
	}

	return s.restorePlainImport(ctx, line)
}

// JoinTransfer puts the incoming line in place of the system:suspense record of the outgoing one, a plain import, and deletes the
// transaction that the incoming line had of its own. A difference between the two stays in suspense and leaves both open for review.
// It returns the record that is the incoming line now.
func (s *Service) JoinTransfer(ctx context.Context, outgoing RecordRef, incoming RecordRef) (int64, error) {
	own, err := s.Get(ctx, incoming.TransactionID, false)
	if err != nil {
		return 0, err
	}
	line := journalRecordsByID(own.Records)[incoming.RecordID]
	current, err := s.Get(ctx, outgoing.TransactionID, false)
	if err != nil {
		return 0, err
	}
	_, suspense, _ := plainImport(current)
	joined := suspense.ID
	if err := s.deleteMergedAway(ctx, incoming.TransactionID); err != nil {
		return 0, err
	}
	if err := s.repo.MoveBankLines(ctx, map[int64]int64{incoming.RecordID: joined}); err != nil {
		return 0, err
	}
	if err := s.repo.SetRecordSource(ctx, joined, SourceImported); err != nil {
		return 0, err
	}
	if current, err = s.Get(ctx, outgoing.TransactionID, false); err != nil {
		return 0, err
	}
	records := retainedRecords(current.Records)
	for index := range records {
		if *records[index].RecordID == joined {
			records[index].AccountID, records[index].Amount = line.AccountID, line.Amount
			records[index].Settlement = recordSettlement(line)
			records[index].ReconciliationStatus = line.ReconciliationStatus
		}
	}
	balanced, err := s.balanceWithSuspense(ctx, records, line.Currency)
	if err != nil {
		return 0, err
	}
	if len(balanced) > len(records) {
		for index := range balanced {
			balanced[index].ReconciliationStatus = ReconciliationStatusUnreconciled
		}
	}
	_, err = s.replaceCurrent(ctx, current, UpdateInput{InitiatedDate: current.InitiatedDate, Records: balanced})

	return joined, err
}

// SplitTransfer undoes JoinTransfer: joined is suspense again, own is the record that the incoming line had, and both lines are plain
// imports. The transaction must hold nothing but the two lines and suspense, which goes with the split.
func (s *Service) SplitTransfer(ctx context.Context, outgoing RecordRef, joined int64, own RecordRef) error {
	if err := s.repo.MoveBankLines(ctx, map[int64]int64{joined: own.RecordID}); err != nil {
		return err
	}
	if err := s.repo.SetRecordSource(ctx, joined, SourceManual); err != nil {
		return err
	}
	current, err := s.Get(ctx, outgoing.TransactionID, false)
	if err != nil {
		return err
	}
	line := journalRecordsByID(current.Records)[outgoing.RecordID]
	if err := s.makePlainImport(ctx, current, UpdateInput{InitiatedDate: current.InitiatedDate, Records: retainedRecords([]JournalRecord{line})}, &joined); err != nil {
		return err
	}

	return s.restorePlainImport(ctx, own)
}

// SupersedeBankLine makes an earlier record the bank line that took its place at the bank. The earlier record keeps its work and
// follows the bank as if its line had changed. The other record is deleted and keeps the earlier line, so that nothing the bank still
// says about that one reaches the books.
func (s *Service) SupersedeBankLine(ctx context.Context, earlier RecordRef, current RecordRef) error {
	lines, err := s.repo.BankLinesByRecord(ctx, []int64{earlier.RecordID, current.RecordID})
	if err != nil {
		return err
	}
	retired, listed := lines[earlier.RecordID], lines[current.RecordID]
	if err := s.deleteMergedAway(ctx, current.TransactionID); err != nil {
		return err
	}
	if err := s.repo.MoveBankLines(ctx, map[int64]int64{earlier.RecordID: current.RecordID, current.RecordID: earlier.RecordID}); err != nil {
		return err
	}
	if retired.State == BankLineBankDeleted {
		if err := s.RestoreBankLine(ctx, retired); err != nil {
			return err
		}
	}

	return s.FollowBankLine(ctx, retired, listed.Details.BankFacts)
}

// UnsupersedeBankLine undoes SupersedeBankLine: each record is its own line again, the later one as a plain import, and an earlier
// line that the bank had deleted is deleted again.
func (s *Service) UnsupersedeBankLine(ctx context.Context, earlier RecordRef, current RecordRef) error {
	if err := s.repo.MoveBankLines(ctx, map[int64]int64{earlier.RecordID: current.RecordID, current.RecordID: earlier.RecordID}); err != nil {
		return err
	}
	if err := s.restorePlainImport(ctx, current); err != nil {
		return err
	}
	lines, err := s.repo.BankLinesByRecord(ctx, []int64{earlier.RecordID})
	if err != nil {
		return err
	}
	if line := lines[earlier.RecordID]; line.State == BankLineBankDeleted {
		return s.DeleteBankLine(ctx, line)
	}

	return nil
}

// deleteMergedAway deletes the transaction that a bank line had of its own. A line that the bank took back from it earlier has no place to
// return to, so Mina forgets that line, and a later listing books it as new.
func (s *Service) deleteMergedAway(ctx context.Context, transactionID int64) error {
	if err := s.repo.Tombstone(ctx, transactionID); err != nil {
		return err
	}

	return s.repo.ForgetBankDeleted(ctx, transactionID)
}

// restorePlainImport brings a deleted bank line back as the import would book it now.
func (s *Service) restorePlainImport(ctx context.Context, line RecordRef) error {
	if err := s.repo.ReactivateRecord(ctx, line.TransactionID, line.RecordID); err != nil {
		return err
	}
	current, err := s.Get(ctx, line.TransactionID, false)
	if err != nil {
		return err
	}
	bank := journalRecordsByID(current.Records)[line.RecordID]
	facts := bank.Import.BankFacts

	return s.makePlainImport(ctx, current, UpdateInput{InitiatedDate: facts.initiatedDate(), Records: []UpdateJournalRecordInput{
		{RecordID: &bank.ID, JournalRecordInput: JournalRecordInput{
			AccountID: bank.AccountID, Currency: facts.Currency, Amount: facts.Amount, Settlement: facts.settlement(nil),
		}},
	}}, nil)
}

// makePlainImport leaves a transaction with the one bank record that desired holds and suspense against it, both open for review.
// The suspense record is the given one, or a new one.
func (s *Service) makePlainImport(ctx context.Context, current Transaction, desired UpdateInput, suspenseID *int64) error {
	suspense, err := s.accounts.ActiveReferenceByFQN(ctx, SuspenseFQN, accounts.ReferenceOptions{})
	if err != nil {
		return err
	}
	bank := &desired.Records[0]
	bank.ReconciliationStatus = ReconciliationStatusUnreconciled
	placeholder := UpdateJournalRecordInput{RecordID: suspenseID, JournalRecordInput: JournalRecordInput{
		AccountID: suspense.ID, Currency: bank.Currency, Amount: bank.Amount.Neg(), ReconciliationStatus: ReconciliationStatusUnreconciled,
	}}
	if suspenseID == nil {
		placeholder.Source = SourceManual
	}
	desired.Records = append(desired.Records, placeholder)
	_, err = s.replaceCurrent(ctx, current, desired)

	return err
}
