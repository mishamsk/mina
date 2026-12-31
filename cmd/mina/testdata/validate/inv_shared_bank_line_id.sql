UPDATE demo.journal_record
SET external_system = 'plaid', external_id = 'shared'
WHERE record_id IN (SELECT MIN(record_id) FROM demo.journal_record UNION SELECT MAX(record_id) FROM demo.journal_record);

INSERT INTO demo.import_details (record_id, status, bank_date, amount, currency)
SELECT record_id, 'POSTED', DATE '2026-01-15', -12.50, 'USD'
FROM demo.journal_record
WHERE external_id = 'shared';
