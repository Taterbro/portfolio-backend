-- +goose Up
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS journals(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    title TEXT NOT NULL,

    media TEXT[],

    body VARCHAR(1000) NOT NULL,

    tags TEXT[] NOT NULL DEFAULT '{}',

    mood VARCHAR(10) NOT NULL,
    createdAt TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS journals;
