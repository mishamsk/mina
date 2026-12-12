-- +goose Up
CREATE TABLE inflation_index_observation (
    source TEXT NOT NULL,
    series TEXT NOT NULL,
    month DATE NOT NULL,
    index_value DECIMAL(18,8) NOT NULL,
    loaded_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (source, series, month)
);

COMMENT ON TABLE inflation_index_observation IS 'Published monthly price-index observations by source and provider series; rows are upserted by loads and never deleted.';
