package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
)

// filterArgs collects the values a compiled filter binds: by position in Mina's own statements, by name in page SQL,
// which DuckDB does not let a statement mix.
type filterArgs struct {
	named  bool
	values []any
}

func (a *filterArgs) bind(value any) string {
	if !a.named {
		a.values = append(a.values, value)
		return "?"
	}
	name := fmt.Sprintf("%s%d", ownArg, len(a.values)+1)
	a.values = append(a.values, sql.Named(name, value))
	return "$" + name
}

// filterCompiler turns a resolved filter expression into a condition that is never NULL. Over transactions the
// condition reads one transaction tx, and a term about records asks whether any of its active records passes. Over
// records it reads one record jr, its transaction tx, account a and optional category c, and such a term asks about
// that record. Every value is bound and cast to its type.
type filterCompiler struct {
	db      *AppDB
	records bool
	args    *filterArgs
	// named gives the value of a name the filter reads, nil when it is missing.
	named func(string) any
}

func (c filterCompiler) condition(expression transactions.FilterExpression) string {
	switch node := expression.(type) {
	case *transactions.FilterAnd:
		return c.join(node.Terms, " AND ")
	case *transactions.FilterOr:
		return c.join(node.Terms, " OR ")
	case *transactions.FilterNot:
		return "(NOT " + c.condition(node.Term) + ")"
	case *transactions.FilterEntityTerm:
		return c.entity(node)
	case *transactions.FilterMemberTerm:
		if node.Parameter != nil {
			return c.record("jr.member_id IN (SELECT member_id FROM " + c.db.accountingName("member") +
				" WHERE tombstoned_at IS NULL AND list_contains(" + c.list(node.Parameter) + ", name))")
		}
		return c.record("jr.member_id = " + c.cast(node.MemberID, "BIGINT"))
	case *transactions.FilterMemoTerm:
		text := c.value(node.Parameter, node.Text, "VARCHAR")
		if node.Exact {
			return c.record("jr.memo = " + text)
		}
		return c.record("contains(lower(jr.memo), lower(" + text + "))")
	case *transactions.FilterCurrencyTerm:
		return c.record("jr.currency = " + c.cast(node.Currency, "VARCHAR"))
	case *transactions.FilterEnumTerm:
		return c.enum(node)
	case *transactions.FilterDecimalTerm:
		return c.amount(node)
	case *transactions.FilterDateTerm:
		return "COALESCE(tx.initiated_date " + filterComparisonSQL(node.Op) + " " + c.value(node.Parameter, node.Date, "DATE") + ", FALSE)"
	case *transactions.FilterTimestampTerm:
		return c.timestamp(node)
	default:
		panic("unsupported transaction filter term")
	}
}

func (c filterCompiler) join(terms []transactions.FilterExpression, operator string) string {
	conditions := make([]string, len(terms))
	for index, term := range terms {
		conditions[index] = c.condition(term)
	}
	return "(" + strings.Join(conditions, operator) + ")"
}

func (c filterCompiler) cast(value any, sqlType string) string {
	return "CAST(" + c.args.bind(reportArg(value)) + " AS " + sqlType + ")"
}

// value is a term's literal, or the value of the name it reads instead.
func (c filterCompiler) value(parameter *transactions.FilterParameter, literal any, sqlType string) string {
	if parameter != nil {
		literal = c.named(parameter.Name)
	}
	return c.cast(literal, sqlType)
}

// list is every element a name stands for: a list's own, one value alone, or none for a missing value.
func (c filterCompiler) list(parameter *transactions.FilterParameter) string {
	value := c.named(parameter.Name)
	if parameter.Type == transactions.FilterValueInteger {
		return "CAST(" + c.args.bind(listArg[int64](elements[int64](value))) + " AS BIGINT[])"
	}
	return "CAST(" + c.args.bind(listArg[string](elements[string](value))) + " AS VARCHAR[])"
}

func elements[T any](value any) []T {
	switch typed := value.(type) {
	case []T:
		return typed
	case T:
		return []T{typed}
	default:
		return []T{}
	}
}

// record states a condition on one record of the transaction. It may read only jr.
func (c filterCompiler) record(condition string) string {
	if c.records {
		return "COALESCE(" + condition + ", FALSE)"
	}
	return `EXISTS (
	SELECT 1
	FROM ` + c.db.accountingName("journal_record") + ` jr
	WHERE jr.transaction_id = tx.transaction_id
	  AND jr.tombstoned_at IS NULL
	  AND ` + condition + `
)`
}

func (c filterCompiler) entity(term *transactions.FilterEntityTerm) string {
	switch term.Field {
	case transactions.FilterFieldTransaction:
		return c.ledgerID(term, "tx.transaction_id")
	case transactions.FilterFieldRecord:
		return c.record(c.ledgerID(term, "jr.record_id"))
	case transactions.FilterFieldRecurringDefinition:
		return "COALESCE(" + c.refersTo(term, "tx.recurring_definition_id") + ", FALSE)"
	case transactions.FilterFieldAccount:
		return c.record(c.refersTo(term, "jr.account_id"))
	case transactions.FilterFieldCategory:
		return c.record(c.refersTo(term, "jr.category_id"))
	case transactions.FilterFieldTag:
		if scope, ok := c.scope(term); ok {
			return c.record("list_has_any(jr.tag_ids, ARRAY(" + scope + "))")
		}
		return c.record("list_contains(jr.tag_ids, " + c.cast(term.EntityID, "BIGINT") + ")")
	default:
		panic("unsupported transaction filter entity field")
	}
}

func (c filterCompiler) ledgerID(term *transactions.FilterEntityTerm, column string) string {
	if term.Parameter != nil {
		return "list_contains(" + c.list(term.Parameter) + ", " + column + ")"
	}
	return column + " = " + c.cast(term.EntityID, "BIGINT")
}

func (c filterCompiler) refersTo(term *transactions.FilterEntityTerm, column string) string {
	if scope, ok := c.scope(term); ok {
		return column + " IN (" + scope + ")"
	}
	return column + " = " + c.cast(term.EntityID, "BIGINT")
}

// scope selects the active entities at or under the path a term names, or under any path its named value holds. It
// reports false for a term that names one entity.
func (c filterCompiler) scope(term *transactions.FilterEntityTerm) (string, bool) {
	entity := filterEntityTables[term.Field]
	active := "SELECT entity." + entity.id + " FROM " + c.db.accountingName(entity.table) + " entity WHERE entity.tombstoned_at IS NULL"
	switch {
	case term.Parameter != nil:
		return active + " AND EXISTS (SELECT 1 FROM unnest(" + c.list(term.Parameter) + ") AS named(path) WHERE starts_with(entity.fqn || ':', named.path || ':'))", true
	case term.Scoped && term.FQN != "":
		return active + " AND starts_with(entity.fqn || ':', " + c.cast(term.FQN, "VARCHAR") + " || ':')", true
	default:
		return active, term.Scoped
	}
}

// timestamp compares a named date as its UTC midnight, as a literal date does.
func (c filterCompiler) timestamp(term *transactions.FilterTimestampTerm) string {
	column := "jr.pending_date"
	if term.Field == transactions.FilterFieldPosted {
		column = "jr.posted_date"
	}
	var instant any
	if term.Parameter == nil {
		instant = timestampArg(term.Time)
	} else if date, ok := c.named(term.Parameter.Name).(values.CivilDate); ok {
		instant = timestampArg(date.Time())
	}
	return c.record(column + " " + filterComparisonSQL(term.Op) + " CAST(" + c.args.bind(instant) + " AS TIMESTAMP WITH TIME ZONE)")
}

func (c filterCompiler) enum(term *transactions.FilterEnumTerm) string {
	switch term.Field {
	case transactions.FilterFieldLifecycle:
		return "tx.lifecycle_status = CAST(" + c.args.bind(enumValue(transactions.LifecycleStatus(term.Value))) + " AS " + c.db.accountingName("transaction_lifecycle_status") + ")"
	case transactions.FilterFieldSettlement:
		return transactionSettlementExpression(c.db) + " = " + c.cast(term.Value, "VARCHAR")
	case transactions.FilterFieldClass:
		return transactionClassExpression(c.db) + " = " + c.cast(term.Value, "VARCHAR")
	case transactions.FilterFieldShape:
		return transactionShapeCondition(c.db, transactions.TransactionShapeType(term.Value))
	case transactions.FilterFieldRole:
		role := recordRoleExpression(c.db) + " = " + c.cast(term.Value, "VARCHAR")
		if c.records {
			return c.record(role)
		}
		return classifiedRecordExists(c.db, role)
	default:
		panic("unsupported transaction filter enum field")
	}
}

// amount compares a record's own size over records. Over transactions it compares each shape's total in each currency:
// shape contributions mirror accounting classification, whatever the other terms say, and are grouped before comparing.
func (c filterCompiler) amount(term *transactions.FilterDecimalTerm) string {
	source := "candidate"
	if c.records {
		source = "jr"
	}
	size := "abs(" + source + ".amount)"
	if term.Field == transactions.FilterFieldAmountUSD {
		size = "abs(" + source + ".amount_usd)"
	}
	var condition string
	switch {
	case term.Parameter != nil:
		// A named integer may exceed the whole digits an amount has.
		condition = size + " " + filterComparisonSQL(term.Op) + " " + c.value(term.Parameter, nil, "DECIMAL(38,8)")
	case term.Upper != nil:
		condition = size + " BETWEEN " + c.cast(term.Value, "DECIMAL(18,8)") + " AND " + c.cast(*term.Upper, "DECIMAL(18,8)")
	default:
		condition = size + " " + filterComparisonSQL(term.Op) + " " + c.cast(term.Value, "DECIMAL(18,8)")
	}
	if term.Currency != "" {
		condition += " AND " + source + ".currency = " + c.cast(term.Currency, "VARCHAR")
	}
	if c.records {
		return c.record(condition)
	}
	return `EXISTS (
		WITH classified AS (
			SELECT jr.transaction_id, jr.currency, jr.amount, jr.amount_usd, a.account_type,
				` + recordRoleExpression(c.db) + ` AS role
			FROM ` + c.db.accountingName("journal_record") + ` jr
			JOIN ` + c.db.accountingName("account") + ` a ON a.account_id = jr.account_id
			LEFT JOIN ` + c.db.accountingName("category") + ` c ON c.category_id = jr.category_id
			WHERE jr.transaction_id = tx.transaction_id AND jr.tombstoned_at IS NULL
		), flags AS (
			SELECT transaction_id, bool_or(role = 'exchange') AS has_exchange,
				bool_or(role = 'balance' AND amount > 0) AS has_positive,
				bool_or(role = 'balance' AND amount < 0) AS has_negative,
				bool_or(role = 'balance' AND account_type = 'PARTY') AS has_party
			FROM classified GROUP BY transaction_id
		), flagged AS (
			SELECT * FROM classified JOIN flags USING (transaction_id)
		), contributions AS (
			SELECT *, CASE
				WHEN role IN ('expense', 'refund', 'income', 'clawback', 'adjustment') THEN role
				WHEN role = 'balance' AND has_exchange THEN 'exchange'
				WHEN role = 'balance' AND NOT has_exchange AND has_positive AND has_negative
					AND ((has_party AND account_type = 'PARTY') OR (NOT has_party AND amount > 0)) THEN 'transfer'
			END AS shape
			FROM flagged
		)
		SELECT 1 FROM (
			SELECT shape, currency, CAST(sum(amount) AS DECIMAL(18,8)) AS amount,
				CASE WHEN count(amount_usd) = count(*) THEN TRY_CAST(sum(amount_usd) AS DECIMAL(18,8)) END AS amount_usd
			FROM contributions WHERE shape IS NOT NULL GROUP BY shape, currency
		) candidate WHERE ` + condition + `
	)`
}

func filterComparisonSQL(operator transactions.FilterCompareOp) string {
	switch operator {
	case transactions.FilterCompareEqual, transactions.FilterCompareGreater, transactions.FilterCompareAtLeast,
		transactions.FilterCompareLess, transactions.FilterCompareAtMost:
		return string(operator)
	default:
		panic("unsupported transaction filter comparison operator")
	}
}

// filterEntityTables say where the entities a filter names live and which column holds the exact name.
var filterEntityTables = map[transactions.FilterField]struct{ table, id, name string }{
	transactions.FilterFieldAccount:             {"account", "account_id", "fqn"},
	transactions.FilterFieldCategory:            {"category", "category_id", "fqn"},
	transactions.FilterFieldTag:                 {"tag", "tag_id", "fqn"},
	transactions.FilterFieldMember:              {"member", "member_id", "name"},
	transactions.FilterFieldRecurringDefinition: {"recurring_definition", "recurring_definition_id", "fqn"},
}

// activeFilterEntity looks an entity up by exact name on the connection that runs the filter, hidden ones included.
func activeFilterEntity(ctx context.Context, conn sqlQueryer, db *AppDB) transactions.FilterEntityLookup {
	return func(field transactions.FilterField, name string) (id int64, err error) {
		entity := filterEntityTables[field]
		err = conn.QueryRowContext(ctx,
			"SELECT "+entity.id+" FROM "+db.accountingName(entity.table)+" WHERE tombstoned_at IS NULL AND "+entity.name+" = ?", name,
		).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, services.ErrInvalidReference
		}
		return id, err
	}
}

// transactionSettlementExpression is the settlement summary of the transaction tx.
func transactionSettlementExpression(db *AppDB) string {
	accountType := db.accountingName("account_type")
	return `(SELECT CASE
	WHEN COUNT(*) FILTER (WHERE a.account_type IN (CAST('OWNED' AS ` + accountType + `), CAST('PARTY' AS ` + accountType + `))) = 0 THEN 'not_applicable'
	WHEN COUNT(*) FILTER (WHERE a.account_type IN (CAST('OWNED' AS ` + accountType + `), CAST('PARTY' AS ` + accountType + `)) AND (jr.pending_date IS NOT NULL OR jr.posted_date IS NOT NULL)) = 0 THEN 'not_applicable'
	WHEN BOOL_AND(jr.posted_date IS NULL) FILTER (WHERE a.account_type IN (CAST('OWNED' AS ` + accountType + `), CAST('PARTY' AS ` + accountType + `))) THEN 'pending'
	WHEN BOOL_AND(jr.posted_date IS NOT NULL) FILTER (WHERE a.account_type IN (CAST('OWNED' AS ` + accountType + `), CAST('PARTY' AS ` + accountType + `))) THEN 'posted'
	ELSE 'mixed'
END
FROM ` + db.accountingName("journal_record") + ` jr
JOIN ` + db.accountingName("account") + ` a ON a.account_id = jr.account_id
WHERE jr.transaction_id = tx.transaction_id AND jr.tombstoned_at IS NULL)`
}

// classifiedRecordExists states a condition on one active record jr of tx with its account a and optional category c.
func classifiedRecordExists(db *AppDB, condition string) string {
	return `EXISTS (
	SELECT 1
	FROM ` + db.accountingName("journal_record") + ` jr
	JOIN ` + db.accountingName("account") + ` a ON a.account_id = jr.account_id
	LEFT JOIN ` + db.accountingName("category") + ` c ON c.category_id = jr.category_id
	WHERE jr.transaction_id = tx.transaction_id
	  AND jr.tombstoned_at IS NULL
	  AND ` + condition + `
)`
}

func transactionShapeCondition(db *AppDB, shape transactions.TransactionShapeType) string {
	switch shape {
	case transactions.TransactionShapeSpend:
		return classifiedRecordExists(db, recordRoleExpression(db)+" = 'expense'")
	case transactions.TransactionShapeRefund:
		return classifiedRecordExists(db, recordRoleExpression(db)+" = 'refund'")
	case transactions.TransactionShapeIncome:
		return classifiedRecordExists(db, recordRoleExpression(db)+" = 'income'")
	case transactions.TransactionShapeClawback:
		return classifiedRecordExists(db, recordRoleExpression(db)+" = 'clawback'")
	case transactions.TransactionShapeAdjustment:
		return classifiedRecordExists(db, recordRoleExpression(db)+" = 'adjustment'")
	case transactions.TransactionShapeExchange:
		return classifiedRecordExists(db, recordRoleExpression(db)+" = 'exchange'")
	case transactions.TransactionShapeTransfer:
		return "(" + classifiedRecordExists(db, recordRoleExpression(db)+" = 'balance' AND jr.amount > 0") +
			" AND " + classifiedRecordExists(db, recordRoleExpression(db)+" = 'balance' AND jr.amount < 0") +
			" AND NOT " + classifiedRecordExists(db, recordRoleExpression(db)+" = 'exchange'") + ")"
	default:
		return "FALSE"
	}
}

// transactionClassExpression is the class of the transaction tx.
func transactionClassExpression(db *AppDB) string {
	return `(SELECT CASE
	WHEN economic_count > 1 THEN 'mixed'
	WHEN has_expense THEN 'spend'
	WHEN has_refund THEN 'refund'
	WHEN has_income THEN 'income'
	WHEN has_clawback THEN 'clawback'
	WHEN has_adjustment THEN 'adjustment'
	WHEN has_exchange THEN 'currency_exchange'
	ELSE 'transfer'
END
FROM (
	SELECT
		CAST(has_expense AS INTEGER) + CAST(has_refund AS INTEGER) +
		CAST(has_income AS INTEGER) + CAST(has_clawback AS INTEGER) +
		CAST(has_adjustment AS INTEGER) + CAST(has_exchange AS INTEGER) AS economic_count,
		has_expense,
		has_refund,
		has_income,
		has_clawback,
		has_adjustment,
		has_exchange
	FROM (
		SELECT
			COALESCE(bool_or(role = 'expense'), false) AS has_expense,
			COALESCE(bool_or(role = 'refund'), false) AS has_refund,
			COALESCE(bool_or(role = 'income'), false) AS has_income,
			COALESCE(bool_or(role = 'clawback'), false) AS has_clawback,
			COALESCE(bool_or(role = 'adjustment'), false) AS has_adjustment,
			COALESCE(bool_or(role = 'exchange'), false) AS has_exchange
		FROM (
			SELECT ` + recordRoleExpression(db) + ` AS role
			FROM ` + db.accountingName("journal_record") + ` jr
			JOIN ` + db.accountingName("account") + ` a ON a.account_id = jr.account_id
			LEFT JOIN ` + db.accountingName("category") + ` c ON c.category_id = jr.category_id
			WHERE jr.transaction_id = tx.transaction_id
			  AND jr.tombstoned_at IS NULL
		) classified_records
	) economic_presence
) classification)`
}
