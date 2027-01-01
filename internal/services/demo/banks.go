package demo

import (
	"context"
	"fmt"

	"github.com/mishamsk/mina/internal/services/accounts"
	"github.com/mishamsk/mina/internal/services/bankfeeds"
	"github.com/mishamsk/mina/internal/services/matchlinks"
	"github.com/mishamsk/mina/internal/services/recurring"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

// Banks is what the seed of a process started in demo plays two banks with, and the person who connected them.
type Banks struct {
	Provider BankProvider
	// Load runs one load of every connection as a run of the loading operation.
	Load         func(context.Context) error
	Feeds        *bankfeeds.Service
	MatchLinks   *matchlinks.Service
	Accounts     *accounts.Service
	Transactions *transactions.Service
}

// BankProvider keeps made-up connections.
type BankProvider interface {
	ID() string
	// Open adds a connection and what its coming loads read, one after another. The source id of a bank account is its handle.
	Open(connection bankfeeds.Connection, reads []bankfeeds.Changes)
}

const (
	healthyBank  = "demo-chase"
	bankChecking = "demo-chase-checking"
	bankCard     = "demo-chase-sapphire"
	brokenBank   = "demo-amex"
	bankBlueCash = "demo-amex-blue-cash"
	bankGold     = "demo-amex-gold"

	// feedDays is how long before the anchor the mapped bank accounts begin, which is later than the shortest history window does.
	feedDays = 27
	// consentMonths keeps the healthy connection clear of a consent that expires soon.
	consentMonths = 5

	earlierPayroll = "demo-payroll-earlier"
	knownCoffee    = "demo-coffee-known"
	furniture      = "demo-furniture"
	pharmacy       = "demo-pharmacy"
	pendingHotel   = "demo-hotel-pending"
	pendingMarket  = "demo-market-pending"
)

// bankLine is one line of the healthy bank. Money that enters the account is positive.
type bankLine struct {
	id          string
	account     string
	day         values.CivilDate
	cents       int
	currency    string
	description string
	merchant    string
	category    string
	isPending   bool
	replaces    string
	// typedCents is what the books already have of the line, typed in by hand, so the bank's balance holds it only once.
	typedCents int
}

func (l bankLine) line() bankfeeds.Line {
	status := transactions.SettlementStatusPosted
	if l.isPending {
		status = transactions.SettlementStatusPending
	}
	currency := l.currency
	if currency == "" {
		currency = "USD"
	}

	return bankfeeds.Line{ID: l.id, Replaces: l.replaces, SourceID: l.account, BankFacts: transactions.BankFacts{
		Description: l.description, Merchant: l.merchant, Category: l.category, Status: status, Day: l.day, Amount: money(l.cents), Currency: currency,
	}}
}

// firstLines are amounts and days that meet the typed books in exactly one place each: a bill that is due, an entry, and a
// withdrawal to which the bank added a fee. The earliest line comes first.
func (b *seedBuilder) firstLines() []bankLine {
	streamingDue := recurring.IntervalDueDate(mustCivilDate(b.templateDate("2026-06-10")), -1, "MONTH")

	return []bankLine{
		{id: "demo-streaming", account: bankChecking, day: values.CivilDateFromTime(streamingDue.Time().AddDate(0, 0, 1)), cents: -2199, description: "NETFLIX.COM 866-579-7172 CA", merchant: "Netflix", category: "ENTERTAINMENT_TV_AND_MOVIES"},
		{id: knownCoffee, account: bankChecking, day: b.daysBefore(16), cents: -1240, description: "BLUE BOTTLE COFFEE 0147 BROOKLYN NY", merchant: "Blue Bottle Coffee", category: "FOOD_AND_DRINK_COFFEE"},
		{id: earlierPayroll, account: bankChecking, day: b.daysBefore(16), cents: 325000, typedCents: 325000, description: "ACME CORP DIRECT DEP PPD", merchant: "Acme", category: "INCOME_WAGES"},
		{id: "demo-withdrawal", account: bankChecking, day: b.daysBefore(14), cents: -12350, typedCents: -12000, description: "NON-CHASE ATM WITHDRAW 7TH AVE BROOKLYN NY", category: "TRANSFER_OUT_WITHDRAWAL"},
		{id: furniture, account: bankCard, day: b.daysBefore(13), cents: -21435, description: "IKEA 921 BROOKLYN NY", merchant: "IKEA", category: "GENERAL_MERCHANDISE_SUPERSTORES"},
		{id: pharmacy, account: bankChecking, day: b.daysBefore(11), cents: -3315, description: "CVS/PHARMACY #02914 BROOKLYN NY", merchant: "CVS", category: "MEDICAL_PHARMACIES_AND_SUPPLEMENTS"},
		{id: "demo-payment-out", account: bankChecking, day: b.daysBefore(9), cents: -120000, description: "CHASE CREDIT CRD AUTOPAY PPD", category: "LOAN_PAYMENTS_CREDIT_CARD_PAYMENT"},
		{id: "demo-payment-in", account: bankCard, day: b.daysBefore(8), cents: 120000, description: "AUTOMATIC PAYMENT - THANK YOU", category: "LOAN_PAYMENTS_CREDIT_CARD_PAYMENT"},
		{id: pendingMarket, account: bankChecking, day: b.daysBefore(8), cents: -3420, isPending: true, description: "GREENMARKET GRAND ARMY PLZ", category: "FOOD_AND_DRINK_GROCERIES"},
		{id: pendingHotel, account: bankCard, day: b.daysBefore(6), cents: -18600, isPending: true, description: "HARBOR INN HOLD", merchant: "Harbor Inn", category: "TRAVEL_LODGING"},
	}
}

// laterLines post the market's pending line and take the hotel's back, whose final line does not name it.
func (b *seedBuilder) laterLines() []bankLine {
	return []bankLine{
		{id: "demo-market", replaces: pendingMarket, account: bankChecking, day: b.daysBefore(7), cents: -3420, description: "GREENMARKET GRAND ARMY PLZ", category: "FOOD_AND_DRINK_GROCERIES"},
		{id: "demo-hotel", account: bankCard, day: b.daysBefore(4), cents: -18600, description: "HARBOR INN MYSTIC CT", merchant: "Harbor Inn", category: "TRAVEL_LODGING"},
		{id: "demo-bakery", account: bankCard, day: b.daysBefore(3), cents: -1450, currency: "EUR", description: "PASTEIS DE BELEM LISBOA", merchant: "Pasteis de Belem", category: "FOOD_AND_DRINK_RESTAURANT"},
		{id: "demo-coffee", account: bankChecking, day: b.daysBefore(3), cents: -1180, description: "BLUE BOTTLE COFFEE 0147 BROOKLYN NY", merchant: "Blue Bottle Coffee", category: "FOOD_AND_DRINK_COFFEE"},
		{id: "demo-payroll", account: bankChecking, day: b.daysBefore(2), cents: 325000, typedCents: 325000, description: "ACME CORP DIRECT DEP PPD", merchant: "Acme", category: "INCOME_WAGES"},
		{id: "demo-household", account: bankChecking, day: b.anchorDate, cents: -4175, isPending: true, description: "TARGET T-1849 BROOKLYN NY", merchant: "Target", category: "GENERAL_MERCHANDISE_SUPERSTORES"},
	}
}

func (b *seedBuilder) daysBefore(days int) values.CivilDate {
	return values.CivilDateFromTime(b.anchorDate.Time().AddDate(0, 0, -days))
}

// seedBanks runs on the seeded books, as loads and decisions on them do, each in a database transaction of its own.
func (b *seedBuilder) seedBanks(ctx context.Context, banks Banks, clock Clock) error {
	if err := b.openBanks(ctx, banks, clock); err != nil {
		return err
	}
	for _, mapping := range []struct {
		connection, bankAccount string
		state                   bankfeeds.MappingState
		account                 string
	}{
		{healthyBank, bankChecking, bankfeeds.MappingMapped, "bank:Chase:joint_checking"},
		{healthyBank, bankCard, bankfeeds.MappingMapped, "bank:Chase:Sapphire"},
		{brokenBank, bankBlueCash, bankfeeds.MappingMapped, "bank:Amex:BlueCash"},
		{brokenBank, bankGold, bankfeeds.MappingDoNotImport, ""},
	} {
		input := bankfeeds.MappingInput{ConnectionHandle: mapping.connection, BankAccountHandle: mapping.bankAccount, State: mapping.state}
		if mapping.state == bankfeeds.MappingMapped {
			accountID, firstDay := b.accounts[mapping.account], b.daysBefore(feedDays)
			input.AccountID, input.FirstDay = &accountID, &firstDay
		}
		if _, err := banks.Feeds.SetMapping(ctx, input); err != nil {
			return fmt.Errorf("map bank account %q: %w", mapping.bankAccount, err)
		}
	}
	if err := banks.Load(ctx); err != nil {
		return fmt.Errorf("load bank lines: %w", err)
	}
	if err := b.reviewFirstLoad(ctx, banks); err != nil {
		return err
	}
	if err := banks.Load(ctx); err != nil {
		return fmt.Errorf("load later bank lines: %w", err)
	}

	return nil
}

func (b *seedBuilder) openBanks(ctx context.Context, banks Banks, clock Clock) error {
	first, later := b.firstLines(), b.laterLines()
	balances, err := b.bankBalances(ctx, banks, first, later)
	if err != nil {
		return err
	}
	readAt := clock.Now()
	balance := func(amount values.Decimal) *bankfeeds.Balance {
		return &bankfeeds.Balance{Amount: amount, Currency: "USD", ReadAt: readAt}
	}
	consent := readAt.AddDate(0, consentMonths, 0)
	banks.Provider.Open(bankfeeds.Connection{
		Handle: healthyBank, BankName: "Chase", Health: bankfeeds.HealthHealthy, ConsentExpiresAt: &consent,
		BankAccounts: []bankfeeds.BankAccount{
			{Handle: bankChecking, Name: "Total Checking", LastDigits: "4821", Type: "depository", Subtype: "checking", Balance: balance(balances[bankChecking])},
			{Handle: bankCard, Name: "Sapphire Preferred", LastDigits: "7730", Type: "credit", Subtype: "credit card", Balance: balance(balances[bankCard])},
			{Handle: "demo-chase-savings", Name: "Premier Savings", LastDigits: "5512", Type: "depository", Subtype: "savings", Balance: balance(money(824011))},
		},
	}, []bankfeeds.Changes{
		{
			Lines: bankLines(first), Position: "demo-first", History: bankfeeds.HistoryComplete,
			Period: &bankfeeds.Period{From: first[0].day, Through: b.anchorDate},
		},
		{Lines: bankLines(later), Removed: []string{pendingHotel}, Position: "demo-later", History: bankfeeds.HistoryComplete},
	})
	banks.Provider.Open(bankfeeds.Connection{
		Handle: brokenBank, BankName: "American Express", Health: bankfeeds.HealthNeedsRepair, RepairReason: bankfeeds.RepairSignInRequired,
		BankAccounts: []bankfeeds.BankAccount{
			{Handle: bankBlueCash, Name: "Blue Cash Everyday", LastDigits: "3005", Type: "credit", Subtype: "credit card"},
			{Handle: bankGold, Name: "Gold Card", LastDigits: "1009", Type: "credit", Subtype: "credit card"},
		},
	}, nil)

	return nil
}

func bankLines(listed []bankLine) []bankfeeds.Line {
	lines := make([]bankfeeds.Line, 0, len(listed))
	for _, line := range listed {
		lines = append(lines, line.line())
	}

	return lines
}

// bankBalances are the typed books plus what only the bank knows. Mina differs from them by the entries it has twice until their
// match links are approved.
func (b *seedBuilder) bankBalances(ctx context.Context, banks Banks, loads ...[]bankLine) (map[string]values.Decimal, error) {
	balances := map[string]values.Decimal{}
	for bankAccount, account := range map[string]string{bankChecking: "bank:Chase:joint_checking", bankCard: "bank:Chase:Sapphire"} {
		booked, err := banks.Accounts.ListBalances(ctx, accounts.BalanceListOptions{AccountIDs: []int64{b.accounts[account]}})
		if err != nil {
			return nil, fmt.Errorf("read the balance of %q: %w", account, err)
		}
		balance := booked[0].PostedBalance
		for _, lines := range loads {
			for _, line := range lines {
				if line.account != bankAccount || line.isPending || line.currency != "" {
					continue
				}
				if balance, err = balance.Add(money(line.cents - line.typedCents)); err != nil {
					return nil, fmt.Errorf("add up the balance of %q: %w", bankAccount, err)
				}
			}
		}
		balances[bankAccount] = balance
	}

	return balances, nil
}

// reviewFirstLoad leaves the pharmacy categorized and not reconciled. The hotel carries a category when the bank takes it back.
func (b *seedBuilder) reviewFirstLoad(ctx context.Context, banks Banks) error {
	read, err := banks.Transactions.BankLines(ctx, banks.Provider.ID(), []string{knownCoffee, furniture, pharmacy, pendingHotel, earlierPayroll})
	if err != nil {
		return fmt.Errorf("read loaded bank lines: %w", err)
	}
	loaded := map[string]transactions.BankLine{}
	for _, line := range read {
		loaded[line.ID] = line
	}
	for _, work := range []struct{ id, account, category string }{
		{knownCoffee, "merchant:BlueBottle", "Food:Coffee"},
		{furniture, "merchant:unspecified", "Shopping:Household"},
		{pharmacy, "merchant:CVS", "Health:Pharmacy"},
		{pendingHotel, "merchant:unspecified", "Travel:Vacation"},
	} {
		category := b.cats[work.category]
		if _, err := banks.Transactions.BulkReplaceAccount(
			ctx, []int64{loaded[work.id].TransactionID}, b.accounts[transactions.SuspenseFQN], b.accounts[work.account], &category,
		); err != nil {
			return fmt.Errorf("categorize bank line %q: %w", work.id, err)
		}
	}
	if _, err := banks.Transactions.BulkSetReconciliation(
		ctx, []int64{loaded[knownCoffee].RecordID, loaded[furniture].RecordID}, transactions.ReconciliationStatusReconciled,
	); err != nil {
		return fmt.Errorf("reconcile bank lines: %w", err)
	}

	proposed := matchlinks.StateProposed
	links, err := banks.MatchLinks.List(ctx, matchlinks.ListOptions{State: &proposed})
	if err != nil {
		return fmt.Errorf("list match links: %w", err)
	}
	for _, link := range links.Items {
		if link.Record.RecordID == loaded[earlierPayroll].RecordID {
			if _, err := banks.MatchLinks.Approve(ctx, []int64{link.ID}); err != nil {
				return fmt.Errorf("approve a match link: %w", err)
			}
		}
	}

	return nil
}
