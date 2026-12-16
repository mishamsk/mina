-- +goose Up
CREATE TABLE page (
    page_id TEXT PRIMARY KEY,
    definition JSON NOT NULL
);

COMMENT ON TABLE page IS 'Stored page definitions keyed by page ID: overrides of built-in pages and custom pages; a built-in page without a row serves Mina''s default.';
