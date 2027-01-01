package bankfeeds

import (
	"context"
	"errors"
	"time"

	"github.com/mishamsk/mina/internal/services/values"
)

// LoadDetail is what one load did.
type LoadDetail struct {
	// Connections are in the order they were loaded.
	Connections []ConnectionLoad
	// ProposedLinks counts the match links the load proposed.
	ProposedLinks int
}

// ConnectionLoad is what one load did with one connection.
type ConnectionLoad struct {
	ConnectionHandle string
	BankName         string
	// Skipped says why nothing was applied; it is empty when the connection was loaded.
	Skipped SkipReason
	// FromStart says why the read began at the start of the bank's history; it is empty when it continued from a position.
	FromStart FromStartReason
	Added     int
	// Changed counts known lines that took a bank change, a new id or the way back after the bank had deleted them.
	Changed int
	Deleted int
	LeftOut []LeftOutLine
}

// SkipReason says why a load applied nothing of a connection. A failure at the source has the name of its ErrorKind.
type SkipReason string

const (
	// SkippedHistoryNotReady means that the source has not read the bank yet; the next load tries again.
	SkippedHistoryNotReady SkipReason = "history_not_ready"
)

// FromStartReason says why a read began at the start of the bank's history.
type FromStartReason string

const (
	// FromStartAsked means that the start of the load asked for it.
	FromStartAsked FromStartReason = "asked"
	// FromStartNoPosition means that no earlier load read the bank's whole history.
	FromStartNoPosition FromStartReason = "no_position"
	// FromStartMappingChanged means that a mapping or a first day differs from the one the position was read under.
	FromStartMappingChanged FromStartReason = "mapping_changed"
	// FromStartPositionNotAccepted means that the source could not continue from the stored position.
	FromStartPositionNotAccepted FromStartReason = "position_not_accepted"
)

// LeftOutLine is a bank line that could not be booked.
type LeftOutLine struct {
	Day         values.CivilDate
	Description string
	Amount      values.Decimal
	// Currency is empty when the bank gives no official code.
	Currency string
	Reason   LeftOutReason
}

// LeftOutReason says why a line could not be booked.
type LeftOutReason string

const (
	// LeftOutNoCurrency means that the bank gives no official currency code.
	LeftOutNoCurrency LeftOutReason = "no_currency"
	// LeftOutAccountCurrency means that the Mina account does not take the line's currency.
	LeftOutAccountCurrency LeftOutReason = "account_currency"
)

// loaded is what this process remembers of a connection's loads.
type loaded struct {
	load   *LastLoad
	period *Period
}

// HasLoading tells whether loading is one of this Mina's operations. Demo has it, although no load runs there.
func (s *Service) HasLoading() bool {
	return s.requireConfiguration("loading") == nil
}

// RequireLoading refuses a load that cannot run, with the reason.
func (s *Service) RequireLoading() error {
	return s.requireReady("loading")
}

// Load brings recurring transactions up to today, then reads each connection under the mapping it had at the start, and then
// proposes match links. A connection that cannot be read is skipped and the others go on. Report gets the detail again after each step.
func (s *Service) Load(ctx context.Context, readFromStart bool, report func(LoadDetail)) error {
	if err := s.RequireLoading(); err != nil {
		return err
	}
	if err := s.recurring.CatchUp(ctx, values.LocalCivilDateFromTime(s.clock.Now())); err != nil {
		return err
	}
	var detail LoadDetail
	for _, feed := range s.provider.Feeds() {
		connection, period, err := s.loadConnection(ctx, feed, readFromStart)
		if err != nil {
			return err
		}
		s.remember(connection, period, s.clock.Now())
		detail.Connections = append(detail.Connections, connection)
		report(detail)
	}
	proposed, err := s.matchLinks.Propose(ctx)
	if err != nil {
		return err
	}
	detail.ProposedLinks = proposed
	report(detail)

	return nil
}

func (s *Service) loadConnection(ctx context.Context, feed Feed, readFromStart bool) (ConnectionLoad, *Period, error) {
	result := ConnectionLoad{ConnectionHandle: feed.ConnectionHandle, BankName: feed.BankName}
	if err := s.provider.Refresh(ctx, feed.ConnectionHandle); err != nil {
		return result.skippedBy(ctx, err)
	}
	stored, err := s.repo.ReadingPosition(ctx, s.provider.ID(), feed.ConnectionHandle)
	if err != nil {
		return ConnectionLoad{}, nil, err
	}
	switch {
	case readFromStart:
		result.FromStart = FromStartAsked
	case stored == nil:
		result.FromStart = FromStartNoPosition
	case stored.MappingDigest != feed.digest():
		result.FromStart = FromStartMappingChanged
	}
	changes, err := s.readChanges(ctx, feed.ConnectionHandle, stored, &result.FromStart)
	if err != nil {
		return result.skippedBy(ctx, err)
	}
	if changes.History == HistoryNotReady {
		result.Skipped = SkippedHistoryNotReady
	} else if err := s.atomically(ctx, func(ctx context.Context, books Books) error {
		return s.apply(ctx, books, feed, changes, &result)
	}); err != nil {
		return ConnectionLoad{}, nil, err
	}

	return result, changes.Period, nil
}

// readChanges reads what changed since the stored position. A read from the start adds the bank's history, in which the changes
// have the last word, because the history alone cannot tell what the bank took back. A position that the source does not accept
// leaves the history alone and becomes the reason in fromStart.
func (s *Service) readChanges(ctx context.Context, connectionHandle string, stored *ReadingPosition, fromStart *FromStartReason) (Changes, error) {
	var since Changes
	if stored != nil {
		var err error
		since, err = s.provider.ReadChanges(ctx, connectionHandle, stored.Position)
		switch {
		case errors.Is(err, ErrPositionNotAccepted):
			stored, *fromStart = nil, FromStartPositionNotAccepted
		case err != nil || *fromStart == "":
			return since, err
		}
	}
	history, err := s.provider.ReadChanges(ctx, connectionHandle, "")
	if err != nil || stored == nil {
		return history, err
	}
	history.Lines, history.Removed = JoinPages([]Page{{Lines: history.Lines}, {Lines: since.Lines, Removed: since.Removed}})
	history.Position = since.Position

	return history, nil
}

// skippedBy turns a failure of one connection into its result. Only a load that is over itself fails.
func (c ConnectionLoad) skippedBy(ctx context.Context, err error) (ConnectionLoad, *Period, error) {
	if ctx.Err() != nil {
		return ConnectionLoad{}, nil, ctx.Err()
	}
	var source SourceError
	if !errors.As(err, &source) {
		return ConnectionLoad{}, nil, err
	}
	c.Skipped = SkipReason(source.Kind)

	return c, nil, nil
}

// remember keeps the period of an earlier read from the start until a new one replaces it.
func (s *Service) remember(connection ConnectionLoad, period *Period, finishedAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	last := s.loads[connection.ConnectionHandle]
	last.load = &LastLoad{FinishedAt: finishedAt, Skipped: connection.Skipped}
	if period != nil {
		last.period = period
	}
	s.loads[connection.ConnectionHandle] = last
}
