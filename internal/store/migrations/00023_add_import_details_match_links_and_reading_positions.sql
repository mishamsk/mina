-- +goose Up
-- No version of Mina wrote to this table, so there is nothing to carry over.
DROP TABLE imported_record_metadata;

CREATE TYPE bank_line_status AS ENUM ('PENDING', 'POSTED');
CREATE TYPE match_link_kind AS ENUM ('EXPECTED_BILL', 'TYPED_ENTRY', 'TRANSFER', 'POSSIBLE_DUPLICATE');
CREATE TYPE match_link_state AS ENUM ('PROPOSED', 'APPROVED', 'REJECTED');
CREATE TYPE match_link_basis AS ENUM ('EQUAL_AMOUNT', 'CLOSE_AMOUNT', 'BANK_DELETED', 'LEFT_OUT', 'BY_HAND');

CREATE TABLE import_details (
	import_details_id INTEGER PRIMARY KEY DEFAULT nextval('primary_key_gen_seq'),
	record_id INTEGER NOT NULL,
	description TEXT,
	merchant_name TEXT,
	bank_category TEXT,
	status bank_line_status NOT NULL,
	authorized_date DATE,
	authorized_at TIMESTAMP WITH TIME ZONE,
	bank_date DATE NOT NULL,
	bank_date_at TIMESTAMP WITH TIME ZONE,
	amount DECIMAL(18,8) NOT NULL,
	currency TEXT NOT NULL,
	raw_payload JSON,
	bank_deleted_at TIMESTAMP WITH TIME ZONE,
	left_out_at TIMESTAMP WITH TIME ZONE,
	created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON TABLE import_details IS 'What the bank last said about a bank line; the row makes its journal record a bank line and is never tombstoned.';
COMMENT ON COLUMN import_details.record_id IS 'Journal record that is the bank line; it carries the provider''s id of the line in external_system and external_id until the bank takes the line back.';
COMMENT ON COLUMN import_details.description IS 'The bank''s own text for the line.';
COMMENT ON COLUMN import_details.merchant_name IS 'Merchant the bank or provider names.';
COMMENT ON COLUMN import_details.bank_category IS 'Category the provider gives the line; never a Mina category.';
COMMENT ON COLUMN import_details.authorized_date IS 'Day the bank says the line was authorized; NULL when it does not say.';
COMMENT ON COLUMN import_details.authorized_at IS 'Exact time of authorization when the bank gives one.';
COMMENT ON COLUMN import_details.bank_date IS 'The bank''s day for the line.';
COMMENT ON COLUMN import_details.bank_date_at IS 'Exact time behind bank_date when the bank gives one.';
COMMENT ON COLUMN import_details.amount IS 'The bank''s last amount in Mina''s sign convention: money entering the account is positive.';
COMMENT ON COLUMN import_details.currency IS 'The bank''s last currency.';
COMMENT ON COLUMN import_details.raw_payload IS 'Last complete transaction object the provider supplied for this bank line, including its account and transaction ids. NULL for a demo line without a provider answer.';
COMMENT ON COLUMN import_details.bank_deleted_at IS 'When the bank removed the line while it was in the books, or later the rest of its transaction; NULL for every other line.';
COMMENT ON COLUMN import_details.left_out_at IS 'When a read of the bank''s complete history last left the line out; NULL once a read lists it.';

CREATE TABLE match_link (
	match_link_id INTEGER PRIMARY KEY DEFAULT nextval('primary_key_gen_seq'),
	record_id INTEGER NOT NULL,
	other_record_id INTEGER NOT NULL,
	kind match_link_kind NOT NULL,
	state match_link_state NOT NULL,
	is_exact BOOLEAN NOT NULL,
	basis match_link_basis NOT NULL,
	absorbed_record_id INTEGER,
	created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX match_link_pair_kind_unique
ON match_link (least(record_id, other_record_id), greatest(record_id, other_record_id), kind);

COMMENT ON TABLE match_link IS 'Pair of journal records that may be the same event; rejected pairs are kept so that they are never proposed again.';
COMMENT ON COLUMN match_link.record_id IS 'The bank line; the outgoing half of a transfer, or the current line of a possible duplicate.';
COMMENT ON COLUMN match_link.other_record_id IS 'The entry or expected record, the incoming half of a transfer, or the earlier line of a possible duplicate.';
COMMENT ON COLUMN match_link.is_exact IS 'Whether the amounts are equal and each record is the other''s only candidate of the kind.';
COMMENT ON COLUMN match_link.basis IS 'What the pair rests on.';
COMMENT ON COLUMN match_link.absorbed_record_id IS 'Record an approval tombstoned in favor of the surviving one; set only while the link is approved.';

CREATE TABLE reading_position (
	provider TEXT NOT NULL,
	connection_handle TEXT NOT NULL,
	position TEXT NOT NULL,
	mapping_digest TEXT NOT NULL,
	updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
	PRIMARY KEY (provider, connection_handle)
);

COMMENT ON TABLE reading_position IS 'How far one bank connection was read, written with the lines it covers.';
COMMENT ON COLUMN reading_position.position IS 'The provider''s opaque marker.';
COMMENT ON COLUMN reading_position.mapping_digest IS 'Digest of the mapping the position was read under; another mapping makes the next load read from the start.';
