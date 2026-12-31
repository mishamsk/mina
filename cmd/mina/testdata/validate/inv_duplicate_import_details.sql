INSERT INTO demo.import_details (record_id, status, bank_date, amount, currency)
SELECT (SELECT MIN(record_id) FROM demo.journal_record), 'POSTED', DATE '2026-01-15', -12.50, 'USD'
FROM range(2);
