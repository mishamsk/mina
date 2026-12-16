-- +goose Up
-- Rebuild the indexed table because DuckDB can abort at commit after DROP INDEX and RENAME COLUMN.
CREATE TABLE journal_record_v22 (
	record_id INTEGER PRIMARY KEY DEFAULT nextval('primary_key_gen_seq'),
	transaction_id INTEGER NOT NULL,
	account_id INTEGER NOT NULL,
	member_id INTEGER,
	currency TEXT NOT NULL,
	amount DECIMAL(18,8) NOT NULL,
	amount_base DECIMAL(18,8),
	category_id INTEGER,
	tag_ids INTEGER[] NOT NULL DEFAULT [],
	memo TEXT,
	pending_date TIMESTAMP WITH TIME ZONE,
	posted_date TIMESTAMP WITH TIME ZONE DEFAULT NULL,
	reconciliation_status reconciliation_status NOT NULL DEFAULT 'RECONCILED',
	source source NOT NULL,
	external_id TEXT,
	external_system TEXT,
	created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
	tombstoned_at TIMESTAMP WITH TIME ZONE
);

INSERT INTO journal_record_v22
SELECT
	record_id, transaction_id, account_id, member_id, currency, amount, amount_usd,
	category_id, tag_ids, memo, pending_date,
	posted_date, reconciliation_status, source, external_id,
	external_system, created_at, updated_at,
	tombstoned_at
FROM journal_record;

DROP TABLE journal_record;
ALTER TABLE journal_record_v22 RENAME TO journal_record;

COMMENT ON COLUMN journal_record.currency IS 'ISO 4217 code or C::-prefixed crypto ticker; must match account.currency when that account is single-currency.';
COMMENT ON COLUMN journal_record.amount IS 'Signed debit or credit amount in the record currency.';
COMMENT ON COLUMN journal_record.category_id IS 'Category for flow records; NULL on every other record.';
COMMENT ON COLUMN journal_record.tag_ids IS 'Tag IDs assigned to this record for flexible grouping.';
COMMENT ON COLUMN journal_record.memo IS 'Optional record note or description.';
COMMENT ON COLUMN journal_record.pending_date IS 'UTC timestamp when the record entered pending; NULL when the record never had a pending stage.';
COMMENT ON COLUMN journal_record.posted_date IS 'UTC timestamp when the record posted; NULL until the record reaches the posted stage.';
COMMENT ON COLUMN journal_record.reconciliation_status IS 'Import/reconciliation matching state.';
COMMENT ON COLUMN journal_record.source IS 'Origin of this record.';
COMMENT ON COLUMN journal_record.external_id IS 'Identifier assigned by an external system when this record is linked outside Mina.';
COMMENT ON COLUMN journal_record.external_system IS 'External system namespace for external_id.';
CREATE INDEX journal_record_transaction_id_idx ON journal_record(transaction_id);
COMMENT ON COLUMN journal_record.amount_base IS 'Signed household base equivalent, null when unresolved.';
COMMENT ON COLUMN transaction_template_record.currency IS 'Optional currency default. Templates carry no valuation.';
