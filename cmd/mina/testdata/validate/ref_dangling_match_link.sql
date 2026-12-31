INSERT INTO demo.match_link (record_id, other_record_id, kind, state, is_exact, basis)
SELECT MIN(record_id), MAX(record_id) + 1, 'TYPED_ENTRY', 'PROPOSED', true, 'EQUAL_AMOUNT'
FROM demo.journal_record;
