-- +goose Up
CREATE TABLE household_config (
    section TEXT PRIMARY KEY,
    value JSON NOT NULL,
    revision BIGINT NOT NULL
);

COMMENT ON TABLE household_config IS 'Feature-owned household config sections; registered defaults are inserted before serving requests.';
