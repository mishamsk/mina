package bankfeeds

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

// Provider is one source of bank connections. It holds everything specific to that source.
//
// Every method but ID and Status is called only when the provider is ready. The errors it returns are service errors
// whose text a client may see.
type Provider interface {
	// ID names the provider in addresses and in stored records.
	ID() string
	// Status reports the provider and the connections it can use now, without contacting the source.
	Status() Status
	// Refresh asks the source about one connection's health and balances and keeps the answers in memory for Status to report.
	// A failure is kept there too and returned as a SourceError.
	Refresh(ctx context.Context, connectionHandle string) error
	// ReadChanges reads what the bank changed on a connection since position, or its whole history when position is empty.
	// It keeps nothing of what it reads. A failure is kept for Status to report and returned as a SourceError; only
	// ErrPositionNotAccepted is no failure.
	ReadChanges(ctx context.Context, connectionHandle string, position string) (Changes, error)
	// StartSignIn prepares a sign-in and returns the address where the person completes it. It repairs the connection with that
	// handle, or connects a bank when the handle is empty.
	StartSignIn(ctx context.Context, connectionHandle string) (StartedSignIn, error)
	// CheckSignIn asks the source once what became of a sign-in, and saves the connection of a finished one. A finished repair
	// makes no connection; its bank accounts are read again and saved.
	// A sign-in that is over answers the same again without asking.
	CheckSignIn(ctx context.Context, handle string) (SignIn, error)
	// DecideSignIn accepts or declines a sign-in that looks like an existing connection. Only accepting makes a connection.
	DecideSignIn(ctx context.Context, handle string, accept bool) (SignIn, error)
	// Disconnect ends a connection at the source and then removes it from provider configuration.
	Disconnect(ctx context.Context, connectionHandle string) error
	// SetMapping stores what a person chose for a bank account. When another bank account fed the same Mina account, that one
	// becomes undecided and is returned. Demo answers too.
	SetMapping(connectionHandle string, bankAccountHandle string, mapping Mapping) (*UnlinkedAccount, error)
	// Feeds returns every connection with its mapped bank accounts for a load. They hold ids of the source, so no client sees them.
	Feeds() []Feed
}

// State says whether a provider can be used, and why not.
type State string

const (
	// StateNotConfigured means that a key is missing.
	StateNotConfigured State = "not_configured"
	// StateConfigurationUnreadable means that provider configuration exists but cannot be used.
	StateConfigurationUnreadable State = "configuration_unreadable"
	// StateReady means that the provider can contact its source.
	StateReady State = "ready"
	// StateDemo means that the provider never contacts its source.
	StateDemo State = "demo"
)

// Status is what a client may see of a provider: no credential and no id its source gave out.
type Status struct {
	State State
	// Reason explains every state but ready.
	Reason string
	// Keys lists the provider's keys; demo lists none because it never looks for them.
	Keys []Key
	// SignIns lists the sign-ins in progress; a restart forgets them.
	SignIns     []SignIn
	Connections []Connection
}

// Key is one credential the provider takes from the environment.
type Key struct {
	// Name is the environment variable that holds the key.
	Name  string
	IsSet bool
}

// SignInState says how far a sign-in came.
type SignInState string

const (
	// SignInPending means that the person has not finished yet.
	SignInPending SignInState = "pending"
	// SignInLooksLikeExisting means that the result waits for a person to accept or decline it.
	SignInLooksLikeExisting SignInState = "looks_like_existing"
	// SignInConnected means that the sign-in made a connection.
	SignInConnected SignInState = "connected"
	// SignInRepaired means that the sign-in repaired a connection and that its bank accounts are read and saved.
	SignInRepaired SignInState = "repaired"
	// SignInDeclined means that a person said no to a result that looks like an existing connection.
	SignInDeclined SignInState = "declined"
	// SignInExited means that the person left the sign-in without finishing it.
	SignInExited SignInState = "exited"
	// SignInExpired means that the sign-in was not finished in time.
	SignInExpired SignInState = "expired"
)

// SignIn is one attempt to connect a bank or to repair a connection.
type SignIn struct {
	// Handle is Mina's own name for the sign-in.
	Handle    string
	State     SignInState
	ExpiresAt time.Time
	// ConnectionHandle names the connection that the sign-in repairs or made; empty until a new one is connected.
	ConnectionHandle string
	// Matches lists the bank accounts that make the result look like an existing connection, while it waits for an answer.
	Matches []SignInMatch
}

// SignInMatch is a bank account of an existing connection with the same name and last digits as one in the result.
type SignInMatch struct {
	ConnectionHandle string
	BankName         string
	AccountName      string
	LastDigits       string
}

// StartedSignIn is a new sign-in with the address that only its start returns.
type StartedSignIn struct {
	SignIn
	Address string
}

// Health is what the source last said about a connection.
type Health string

const (
	// HealthNotChecked means that this process has not asked the source yet.
	HealthNotChecked Health = "not_checked"
	// HealthHealthy means that the source can read the bank.
	HealthHealthy Health = "healthy"
	// HealthNeedsRepair means that the source needs a new sign-in at the bank.
	HealthNeedsRepair Health = "needs_repair"
)

// RepairReason says why a connection needs repair.
type RepairReason string

const (
	// RepairSignInRequired means that signing in at the bank again repairs the connection.
	RepairSignInRequired RepairReason = "sign_in_required"
	// RepairConnectionGone means that the source no longer knows the connection, so only connecting the bank as new helps.
	RepairConnectionGone RepairReason = "connection_gone"
)

// ErrorKind is the provider-neutral meaning of a failure at the source.
type ErrorKind string

const (
	// ErrorBankUnavailable means that the source cannot reach the bank.
	ErrorBankUnavailable ErrorKind = "bank_unavailable"
	// ErrorTryLater means that the source gave no usable answer this time.
	ErrorTryLater ErrorKind = "try_later"
	// ErrorNotConfigured means that the source rejected the provider's keys.
	ErrorNotConfigured ErrorKind = "not_configured"
	// ErrorNeedsRepair means that the connection needs repair. A status reports it as the connection's health.
	ErrorNeedsRepair ErrorKind = "needs_repair"
)

// ErrPositionNotAccepted means that the source cannot continue from the position it was given. The connection itself is fine.
var ErrPositionNotAccepted = errors.New("bank feed: position not accepted")

// SourceError is a failure at the source with nothing left of the source's own answer.
type SourceError struct {
	Kind ErrorKind
}

func (e SourceError) Error() string {
	return "bank feed: " + string(e.Kind)
}

// ConnectionError is the failure that ended the last read from a connection.
type ConnectionError struct {
	Kind       ErrorKind
	OccurredAt time.Time
}

// Connection is one sign-in at one bank.
type Connection struct {
	// Handle is Mina's own name for the connection.
	Handle   string
	BankName string
	Health   Health
	// RepairReason is set only when the connection needs repair.
	RepairReason RepairReason
	// ConsentExpiresAt is nil until a refresh reads it, and when the bank's consent has no end.
	ConsentExpiresAt *time.Time
	ConsentExpiring  bool
	LastError        *ConnectionError
	// LastLoad and Period are what this process last loaded. The service sets them, because it owns loading.
	LastLoad *LastLoad
	// Period is nil until a read from the start has shown it.
	Period       *Period
	BankAccounts []BankAccount
}

// LastLoad is how the last load of a connection ended.
type LastLoad struct {
	FinishedAt time.Time
	// Skipped is empty when the connection was loaded.
	Skipped SkipReason
}

// Period is the stretch of bank days that a read from the start covered.
type Period struct {
	From    values.CivilDate
	Through values.CivilDate
}

// BankAccount is one account the bank shares through a connection.
type BankAccount struct {
	// Handle is Mina's own name for the bank account.
	Handle     string
	Name       string
	LastDigits string
	Type       string
	Subtype    string
	Mapping    Mapping
	// Suggested is the Mina account that the same bank account of another sign-in feeds, while this one is undecided.
	Suggested *MinaAccount
	// Balance is nil until a refresh reads it, and when the bank gives no figure.
	Balance *Balance
	// Comparison is set by the service for a mapped bank account, because only it can read Mina's balances.
	Comparison *BalanceComparison
}

// ComparisonState says how the bank's balance stands to Mina's.
type ComparisonState string

const (
	// ComparisonMatches means that the bank's figure is Mina's posted balance or its balance with pending records.
	ComparisonMatches ComparisonState = "matches"
	// ComparisonDiffers means that it is neither.
	ComparisonDiffers ComparisonState = "differs"
	// ComparisonNotCompared means that there is no figure to compare, or that Mina's books lack what the last load should have brought.
	ComparisonNotCompared ComparisonState = "not_compared"
)

// BalanceComparison sets the bank's balance beside the Mina account's in the bank's currency.
type BalanceComparison struct {
	State ComparisonState
	// Mina is nil while nothing is compared.
	Mina *MinaBalances
}

// MinaBalances is what Mina has for a compared bank account.
type MinaBalances struct {
	Posted      values.Decimal
	WithPending values.Decimal
	// Difference is the bank's balance minus Mina's posted balance; it is zero when they match.
	Difference values.Decimal
}

// MappingState says what Mina does with a bank account.
type MappingState string

const (
	// MappingUndecided means that nobody has chosen yet.
	MappingUndecided MappingState = "undecided"
	// MappingDoNotImport means that the bank account is left out on purpose.
	MappingDoNotImport MappingState = "do_not_import"
	// MappingMapped means that the bank account feeds a Mina account.
	MappingMapped MappingState = "mapped"
)

// Mapping is the stored choice for a bank account. Account is set only when it is mapped.
type Mapping struct {
	State   MappingState
	Account *MappedAccount
}

// MinaAccount is an account as provider configuration remembers it: the id and the creation time tell which one it is, and the
// name is for display.
type MinaAccount struct {
	ID        int64
	CreatedAt time.Time
	Name      string
}

// MappedAccount is the Mina account a bank account feeds, from the bank day on which new lines are imported.
type MappedAccount struct {
	MinaAccount
	FirstDay values.CivilDate
	// Waiting says why nothing loads until a person confirms the mapping. The service sets it, because only it can read accounts.
	Waiting WaitingReason
}

// WaitingReason says why a mapping waits for confirmation; it is empty while the mapping holds.
type WaitingReason string

const (
	// WaitingAccountGone means that the mapped account is not an active account any more.
	WaitingAccountGone WaitingReason = "account_gone"
	// WaitingOtherAccount means that the mapped id now belongs to an account created at another time.
	WaitingOtherAccount WaitingReason = "other_account"
)

// UnlinkedAccount is a bank account that lost its Mina account to another one.
type UnlinkedAccount struct {
	ConnectionHandle  string
	BankAccountHandle string
	BankName          string
	Name              string
}

// Feed is what a load needs to know of one connection and its mapping.
type Feed struct {
	ConnectionHandle string
	BankName         string
	Accounts         []FeedAccount
}

// FeedAccount is one mapped bank account under the source's own id.
type FeedAccount struct {
	SourceID string
	Account  MappedAccount
}

// Balance is the bank's figure in Mina's sign convention: what is owed is negative.
type Balance struct {
	Amount   values.Decimal
	Currency string
	ReadAt   time.Time
}

// History says how much of the bank's history the source has read by now.
type History string

const (
	// HistoryNotReady means that the source has nothing yet, so the read says nothing about the bank.
	HistoryNotReady History = "not_ready"
	// HistoryPartial means that older lines are still to come.
	HistoryPartial History = "partial"
	// HistoryComplete means that the source has all the history it will have.
	HistoryComplete History = "complete"
)

// Changes is what one read of a connection returned, with the last word on each line.
type Changes struct {
	// Lines are the new and changed lines in the order the source reports them.
	Lines []Line
	// Removed lists the ids of lines the bank took back.
	Removed []string
	// Position is where the next read continues.
	Position string
	History  History
	// Period is set by a read from the start that returned a line.
	Period *Period
}

// Line is one bank transaction as the source describes it.
type Line struct {
	// ID is the source's id of the line, and Replaces the id of the line it takes the place of, as a posted line does of its
	// pending one.
	ID       string
	Replaces string
	// SourceID is the source's id of the bank account.
	SourceID string
	// BankFacts has an empty currency when the source gives no official code.
	transactions.BankFacts
}

// Page is one part of what a source reports about lines.
type Page struct {
	Lines   []Line
	Removed []string
}

// JoinPages keeps the last thing the pages say about each line. Within a page a removal comes last.
func JoinPages(pages []Page) ([]Line, []string) {
	var lines []Line
	var removed []string
	told := map[string]bool{}
	for _, page := range slices.Backward(pages) {
		for _, id := range slices.Backward(page.Removed) {
			if !told[id] {
				removed = append(removed, id)
			}
			told[id] = true
		}
		for _, line := range slices.Backward(page.Lines) {
			if !told[line.ID] {
				lines = append(lines, line)
			}
			told[line.ID] = true
		}
	}
	slices.Reverse(lines)
	slices.Reverse(removed)

	return lines, removed
}
