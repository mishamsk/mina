package bankfeeds

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"

	"github.com/mishamsk/mina/internal/services/accounts"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

// ReadingPosition is how far a connection's changes were read. Position is the source's own marker.
type ReadingPosition struct {
	Position string
	// MappingDigest tells whether the mapping is still the one the position was read under.
	MappingDigest string
}

// digest changes with any mapped account or first day of the connection, and with nothing else.
func (f Feed) digest() string {
	mapped := make([]string, 0, len(f.Accounts))
	for _, account := range f.Accounts {
		mapped = append(mapped, fmt.Sprintf("%s %d %d %s", account.SourceID, account.Account.ID, account.Account.CreatedAt.UnixMicro(), account.Account.FirstDay))
	}
	slices.Sort(mapped)
	sum := sha256.Sum256([]byte(strings.Join(mapped, "\n")))

	return hex.EncodeToString(sum[:])
}

// destination is where the new lines of one bank account go.
type destination struct {
	account  accounts.Account
	firstDay values.CivilDate
}

// apply brings the books in line with one read of a connection and stores its position with them.
func (s *Service) apply(ctx context.Context, books Books, feed Feed, changes Changes, result *ConnectionLoad) error {
	destinations, err := destinationsOf(ctx, books.Accounts, feed)
	if err != nil {
		return err
	}
	if err := books.Transactions.ForgetBankLinesWithoutAccount(ctx); err != nil {
		return err
	}
	known, err := knownLines(ctx, books.Transactions, s.provider.ID(), changes)
	if err != nil {
		return err
	}

	var followed, unknown []Line
	removed := slices.Clone(changes.Removed)
	for _, line := range changes.Lines {
		movesMoney := !line.Amount.IsZero()
		_, isKnown := known[line.ID]
		replaced, replacesKnown := known[line.Replaces]
		if !isKnown && !replacesKnown {
			// A fee that the bank waived is a line without money.
			if movesMoney {
				unknown = append(unknown, line)
			}
			continue
		}
		if movesMoney && line.Currency == "" {
			result.leaveOut(line, LeftOutNoCurrency)
			continue
		}
		if !isKnown {
			if err := books.Transactions.MoveBankLine(ctx, replaced, line.ID); err != nil {
				return err
			}
			delete(known, line.Replaces)
			known[line.ID] = replaced
		}
		if movesMoney {
			followed = append(followed, line)
		} else {
			// Setting a known line to zero is how the bank says that it never happened.
			removed = append(removed, line.ID)
		}
	}
	for _, line := range followed {
		changed, err := follow(ctx, books.Transactions, known[line.ID], line.BankFacts)
		if err != nil {
			return err
		}
		if changed {
			result.Changed++
		}
	}
	for _, id := range removed {
		if line, ok := known[id]; ok && line.State == transactions.BankLineInBooks {
			if err := books.Transactions.DeleteBankLine(ctx, line); err != nil {
				return err
			}
			result.Deleted++
		}
	}
	for _, line := range unknown {
		if err := s.add(ctx, books.Transactions, line, destinations, result); err != nil {
			return err
		}
	}
	if err := s.noteListed(ctx, books.Repository, changes, destinations); err != nil {
		return err
	}
	// Without the whole history a later read would never bring what is missing.
	if changes.History != HistoryComplete {
		return nil
	}

	return books.Repository.SaveReadingPosition(ctx, s.provider.ID(), feed.ConnectionHandle, ReadingPosition{Position: changes.Position, MappingDigest: feed.digest()})
}

// noteListed keeps which bank lines the bank still lists. Only a complete history can tell that it left one out.
func (s *Service) noteListed(ctx context.Context, repo Repository, changes Changes, destinations map[string]destination) error {
	listed := make([]string, 0, len(changes.Lines))
	for _, line := range changes.Lines {
		listed = append(listed, line.ID)
	}
	if err := repo.NoteListed(ctx, s.provider.ID(), listed); err != nil {
		return err
	}
	if changes.Period == nil || changes.History != HistoryComplete || len(listed) == 0 {
		return nil
	}
	var fed []int64
	for _, to := range destinations {
		fed = append(fed, to.account.ID)
	}

	return repo.NoteLeftOut(ctx, s.provider.ID(), fed, *changes.Period, listed)
}

// destinationsOf keys the mapped accounts by the source's id. A mapping that waits for confirmation has no destination.
func destinationsOf(ctx context.Context, books Accounts, feed Feed) (map[string]destination, error) {
	destinations := map[string]destination{}
	for _, mapped := range feed.Accounts {
		waiting, account, err := resolveAccount(ctx, books, &mapped.Account.MinaAccount)
		if err != nil {
			return nil, err
		}
		if waiting == "" {
			destinations[mapped.SourceID] = destination{account: account, firstDay: mapped.Account.FirstDay}
		}
	}

	return destinations, nil
}

func knownLines(ctx context.Context, books BankLines, provider string, changes Changes) (map[string]transactions.BankLine, error) {
	ids := slices.Clone(changes.Removed)
	for _, line := range changes.Lines {
		ids = append(ids, line.ID)
		if line.Replaces != "" {
			ids = append(ids, line.Replaces)
		}
	}
	lines, err := books.BankLines(ctx, provider, ids)
	if err != nil {
		return nil, err
	}
	known := make(map[string]transactions.BankLine, len(lines))
	for _, line := range lines {
		known[line.ID] = line
	}

	return known, nil
}

func (c *ConnectionLoad) leaveOut(line Line, reason LeftOutReason) {
	c.LeftOut = append(c.LeftOut, LeftOutLine{Day: line.Day, Description: line.Description, Amount: line.Amount, Currency: line.Currency, Reason: reason})
}

// follow tells whether a known line changed.
func follow(ctx context.Context, books BankLines, line transactions.BankLine, facts transactions.BankFacts) (bool, error) {
	isRestored := line.State == transactions.BankLineBankDeleted
	isChanged := !facts.Equal(line.Details.BankFacts)
	if line.State == transactions.BankLineClosed || !isRestored && !isChanged {
		return false, nil
	}
	if isRestored {
		if err := books.RestoreBankLine(ctx, line); err != nil {
			return false, err
		}
	}
	if isChanged {
		if err := books.FollowBankLine(ctx, line, facts); err != nil {
			return false, err
		}
	}

	return true, nil
}

// add books a new line of a mapped bank account from its first day on.
func (s *Service) add(ctx context.Context, books BankLines, line Line, destinations map[string]destination, result *ConnectionLoad) error {
	to, isMapped := destinations[line.SourceID]
	if !isMapped || line.Day.Time().Before(to.firstDay.Time()) {
		return nil
	}
	switch {
	case line.Currency == "":
		result.leaveOut(line, LeftOutNoCurrency)
		return nil
	case to.account.Currency != nil && *to.account.Currency != line.Currency:
		result.leaveOut(line, LeftOutAccountCurrency)
		return nil
	}
	result.Added++

	return books.AddBankLine(ctx, transactions.NewBankLine{Provider: s.provider.ID(), ID: line.ID, AccountID: to.account.ID, Facts: line.BankFacts})
}
