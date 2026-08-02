-- +goose Up
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE TABLE IF NOT EXISTS featured_projects (
    id VARCHAR(255) PRIMARY KEY DEFAULT gen_random_uuid(),
    liveUrl VARCHAR(255),
    githubUrl VARCHAR(255),
    thumbnail VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    tags TEXT[] NOT NULL DEFAULT '{}'
);

-- +goose Down
DROP TABLE IF EXISTS featured_projects;