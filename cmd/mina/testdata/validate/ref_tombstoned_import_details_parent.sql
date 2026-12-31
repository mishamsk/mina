UPDATE demo.journal_record
SET tombstoned_at = CURRENT_TIMESTAMP
WHERE transaction_id = (SELECT MIN(transaction_id) FROM demo.transaction WHERE tombstoned_at IS NULL);

UPDATE demo.transaction
SET tombstoned_at = CURRENT_TIMESTAMP
WHERE transaction_id = (SELECT MIN(transaction_id) FROM demo.transaction WHERE tombstoned_at IS NULL);

INSERT INTO demo.import_details (record_id, status, bank_date, amount, currency)
SELECT MIN(record_id), 'POSTED', DATE '2026-01-15', -12.50, 'USD'
FROM demo.journal_record
WHERE tombstoned_at IS NOT NULL;
