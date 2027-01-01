package matchlinks

import (
	"time"

	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

// The windows are starting values. The tests pin them.
const (
	entryDays     = 5
	transferDays  = 3
	duplicateDays = 5
	// closeParts makes amounts close when they differ by at most one of so many parts of the larger one.
	closeParts = 4
)

// Ledger is everything that a match link can join: the bank lines, and the entries on accounts that have some.
type Ledger struct {
	Lines   []Line
	Entries []Entry
}

// Line is a bank line in the books, or one that the bank deleted. A record that an approved link absorbed is none.
type Line struct {
	transactions.RecordRef
	AccountID int64
	Currency  string
	// Amount is the bank's, and Booked the one in the books, which a person may have changed.
	Amount values.Decimal
	Booked values.Decimal
	// Day is the bank's day for the line, and InitiatedDay the one the import dates its transaction by.
	Day          values.CivilDate
	InitiatedDay values.CivilDate
	// Order grows in the order the import met the lines.
	Order int64
	// InBooks is false for a line that the bank deleted.
	InBooks     bool
	CarriesWork bool
	IsPosted    bool
	// IsLeftOut tells that the bank's complete history last came without the line.
	IsLeftOut bool
	// IsPlain tells that its transaction is a plain import, and IsAlone that it holds no other bank line.
	IsPlain bool
	IsAlone bool
}

// Entry is a record of an active or expected transaction that is no bank line, on an account that has bank lines.
type Entry struct {
	transactions.RecordRef
	AccountID int64
	Currency  string
	Amount    values.Decimal
	Day       values.CivilDate
	// IsExpected tells that its transaction is a recurring one that waits for confirmation.
	IsExpected bool
	// HasOutsideID tells that the entry came from somewhere else and is known there by an id.
	HasOutsideID bool
}

// Pair is two records that may be one event, in the places their kind gives them.
type Pair struct {
	Kind  Kind
	Basis Basis
	// IsExact means that the amounts are equal and that neither record has another candidate of the kind.
	IsExact bool
	Record  transactions.RecordRef
	Other   transactions.RecordRef

	amountsEqual bool
}

// pairKey is the same whichever way round a pair is given.
type pairKey struct {
	kind Kind
	low  int64
	high int64
}

func keyOf(kind Kind, record int64, other int64) pairKey {
	return pairKey{kind: kind, low: min(record, other), high: max(record, other)}
}

func (p Pair) key() pairKey {
	return keyOf(p.Kind, p.Record.RecordID, p.Other.RecordID)
}

// place is where and when a record can meet a candidate.
type place struct {
	accountID int64
	currency  string
	day       int
}

func dayNumber(day values.CivilDate) int {
	return int(day.Time().Unix() / int64(24*time.Hour/time.Second))
}

// match finds every pair that waits for a decision. A pair that was decided does not, also when its bill has become a typed entry
// since, and a pair that a person proposed needs neither a day nor an amount nearby.
func match(ledger Ledger, links []Link) []Pair {
	type records struct{ low, high int64 }
	recordsOf := func(key pairKey) records { return records{key.low, key.high} }
	taken := map[records]bool{}
	var pairs []Pair
	for _, link := range links {
		switch {
		case link.State != StateProposed:
			taken[recordsOf(link.key())] = true
		case link.Basis == BasisByHand:
			if pair, refusal := pairOf(ledger, link.Record.RecordID, link.Other.RecordID); refusal == "" && pair.key() == link.key() {
				taken[recordsOf(pair.key())] = true
				pair.Basis = BasisByHand
				pairs = append(pairs, pair)
			}
		}
	}
	for _, pair := range candidates(ledger) {
		if !taken[recordsOf(pair.key())] {
			pairs = append(pairs, pair)
		}
	}

	type candidate struct {
		kind     Kind
		recordID int64
	}
	count := map[candidate]int{}
	for _, pair := range pairs {
		count[candidate{pair.Kind, pair.Record.RecordID}]++
		count[candidate{pair.Kind, pair.Other.RecordID}]++
	}
	for index, pair := range pairs {
		pairs[index].IsExact = pair.amountsEqual &&
			count[candidate{pair.Kind, pair.Record.RecordID}] == 1 && count[candidate{pair.Kind, pair.Other.RecordID}] == 1
	}

	return pairs
}

func candidates(ledger Ledger) []Pair {
	entries, incoming, listed := map[place][]Entry{}, map[place][]Line{}, map[place][]Line{}
	for _, entry := range ledger.Entries {
		at := place{entry.AccountID, entry.Currency, dayNumber(entry.Day)}
		entries[at] = append(entries[at], entry)
	}
	for _, line := range ledger.Lines {
		at := place{line.AccountID, line.Currency, dayNumber(line.Day)}
		listed[at] = append(listed[at], line)
		if line.Booked.Sign() > 0 {
			// The two halves of a transfer are on different accounts.
			at.accountID = 0
			incoming[at] = append(incoming[at], line)
		}
	}

	var pairs []Pair
	for _, line := range ledger.Lines {
		at := place{line.AccountID, line.Currency, dayNumber(line.Day)}
		for _, entry := range nearby(entries, at, entryDays) {
			if entryRefusal(line, entry) == "" && areClose(line.Amount, entry.Amount) {
				pairs = append(pairs, entryPair(line, entry))
			}
		}
		for _, current := range nearby(listed, at, duplicateDays) {
			// Only a person or an agent links a deleted line that carried no work, because there is nothing to keep from it.
			if duplicateRefusal(line, current) == "" && (line.InBooks || line.CarriesWork) && line.Amount.Cmp(current.Amount) == 0 {
				pairs = append(pairs, duplicatePair(line, current))
			}
		}
		at.accountID = 0
		for _, other := range nearby(incoming, at, transferDays) {
			// Only a person or an agent links an incoming half that carries work, which approval discards.
			if pair := transferPair(line, other); transferRefusal(line, other) == "" && other.IsPlain && pair.amountsEqual {
				pairs = append(pairs, pair)
			}
		}
	}

	return pairs
}

func nearby[T any](at map[place][]T, around place, days int) []T {
	var found []T
	for offset := -days; offset <= days; offset++ {
		found = append(found, at[place{around.accountID, around.currency, around.day + offset}]...)
	}

	return found
}

func areClose(left values.Decimal, right values.Decimal) bool {
	larger, smaller := left.Abs(), right.Abs()
	if larger.Cmp(smaller) < 0 {
		larger, smaller = smaller, larger
	}
	parts, partsErr := values.DecimalFromInt64(closeParts)
	part, partErr := larger.Div(parts)
	difference, differenceErr := larger.Sub(smaller)

	return partsErr == nil && partErr == nil && differenceErr == nil && difference.Cmp(part) <= 0
}

func entryPair(line Line, entry Entry) Pair {
	pair := Pair{
		Kind: KindTypedEntry, Basis: BasisCloseAmount, Record: line.RecordRef, Other: entry.RecordRef,
		amountsEqual: line.Amount.Cmp(entry.Amount) == 0,
	}
	if entry.IsExpected {
		pair.Kind = KindExpectedBill
	}
	if pair.amountsEqual {
		pair.Basis = BasisEqualAmount
	}

	return pair
}

func transferPair(outgoing Line, incoming Line) Pair {
	return Pair{
		Kind: KindTransfer, Basis: BasisEqualAmount, Record: outgoing.RecordRef, Other: incoming.RecordRef,
		amountsEqual: outgoing.Booked.Neg().Cmp(incoming.Booked) == 0,
	}
}

func duplicatePair(earlier Line, current Line) Pair {
	pair := Pair{
		Kind: KindPossibleDuplicate, Basis: BasisLeftOut, Record: current.RecordRef, Other: earlier.RecordRef,
		amountsEqual: earlier.Amount.Cmp(current.Amount) == 0,
	}
	if !earlier.InBooks {
		pair.Basis = BasisBankDeleted
	}

	return pair
}

// The refusals below say why two records can never be one, whatever their days and how far their amounts lie apart. They are empty
// when they can.

func entryRefusal(line Line, entry Entry) string {
	switch {
	case !line.InBooks:
		return "the bank deleted that bank line"
	case entry.HasOutsideID:
		return "the entry has an outside id of its own, and a bank line would replace it"
	case line.AccountID != entry.AccountID:
		return "the bank line and the entry are on different accounts"
	case line.Currency != entry.Currency:
		return "the bank line and the entry are in different currencies"
	case line.Amount.Sign() != entry.Amount.Sign():
		return "one record takes money in and the other gives it out"
	case line.TransactionID == entry.TransactionID:
		return "both records belong to one transaction"
	case !line.IsAlone:
		return "the bank line's transaction holds another bank line"
	default:
		return ""
	}
}

func transferRefusal(outgoing Line, incoming Line) string {
	switch {
	case !outgoing.IsPlain:
		return "the outgoing half of a transfer must be a plain import, a bank line against system:suspense and nothing else"
	case !incoming.InBooks:
		return "the bank deleted the incoming bank line"
	case !incoming.IsAlone:
		return "the incoming bank line's transaction holds another bank line"
	case outgoing.AccountID == incoming.AccountID:
		return "the halves of a transfer are on two accounts"
	case outgoing.Currency != incoming.Currency || outgoing.Booked.Sign() >= 0 || incoming.Booked.Sign() <= 0:
		return "the halves of a transfer have opposite amounts in one currency"
	default:
		return ""
	}
}

// duplicateRefusal keeps lines apart that the bank lists, or listed, side by side.
func duplicateRefusal(earlier Line, current Line) string {
	switch {
	case !current.InBooks || current.IsLeftOut || earlier.Order >= current.Order || earlier.InBooks && !earlier.IsLeftOut:
		return "of two bank lines on one account, the earlier must be one that the bank no longer lists, and the later one that it lists; to drop one of two lines that the bank lists, delete its transaction"
	case earlier.TransactionID == current.TransactionID:
		return "both records belong to one transaction"
	case earlier.Currency != current.Currency:
		return "the bank lines are in different currencies"
	case earlier.Amount.Sign() != current.Amount.Sign():
		return "one bank line takes money in and the other gives it out"
	case !current.IsAlone:
		return "the later bank line's transaction holds another bank line"
	default:
		return ""
	}
}

// pairOf joins two records in the one way that their nature allows, or says why there is none.
func pairOf(ledger Ledger, recordID int64, otherID int64) (Pair, string) {
	if recordID == otherID {
		return Pair{}, "a match link joins two different records"
	}
	lines, entries := map[int64]Line{}, map[int64]Entry{}
	for _, line := range ledger.Lines {
		lines[line.RecordID] = line
	}
	for _, entry := range ledger.Entries {
		entries[entry.RecordID] = entry
	}
	line, isLine := lines[recordID]
	other, isOtherLine := lines[otherID]
	if !isLine {
		line, isLine, otherID = other, isOtherLine, recordID
		other, isOtherLine = lines[otherID]
	}
	switch {
	case !isLine:
		return Pair{}, "one of the records must be a bank line of an active transaction, or one that the bank deleted"
	case !isOtherLine:
		entry, isEntry := entries[otherID]
		if !isEntry {
			return Pair{}, "the other record must belong to an active or expected transaction and be on the bank line's account"
		}
		return entryPair(line, entry), entryRefusal(line, entry)
	case line.AccountID == other.AccountID:
		if line.Order > other.Order {
			line, other = other, line
		}
		return duplicatePair(line, other), duplicateRefusal(line, other)
	default:
		if line.Booked.Sign() > 0 {
			line, other = other, line
		}
		return transferPair(line, other), transferRefusal(line, other)
	}
}
