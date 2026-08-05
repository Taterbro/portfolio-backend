-- +goose Up
-- Enable UUID generation (run once per database)
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_name TEXT NOT NULL,
    project_year INTEGER NOT NULL,
    project_date TIMESTAMPTZ NOT NULL,
    project_link TEXT NOT NULL,
    project_link_text TEXT
);

-- +goose Down
DROP TABLE IF EXISTS projects;
