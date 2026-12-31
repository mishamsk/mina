INSERT INTO demo.import_details (record_id, status, bank_date, amount, currency)
SELECT MAX(record_id) + 1, 'POSTED', DATE '2026-01-15', -12.50, 'USD'
FROM demo.journal_record;
