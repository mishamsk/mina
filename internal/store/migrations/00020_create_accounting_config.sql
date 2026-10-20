-- +goose Up
CREATE TABLE accounting_config (
    section TEXT PRIMARY KEY,
    value JSON NOT NULL,
    revision BIGINT NOT NULL
);

COMMENT ON TABLE accounting_config IS 'Portable feature-owned accounting configuration; registered defaults are inserted before serving requests.';
