-- +goose Up
CREATE TABLE IF NOT EXISTS work_experience (
    id VARCHAR(255) PRIMARY KEY DEFAULT gen_random_uuid(),
    date TIMESTAMP WITH TIME ZONE NOT NULL,
    frontendDate VARCHAR(255) NOT NULL,
    companyName VARCHAR(255) NOT NULL,
    role VARCHAR(255) NOT NULL,
    tags TEXT[] NOT NULL DEFAULT '{}',
    description TEXT NOT NULL,
    companyWebsite VARCHAR(255)
);
CREATE INDEX idx_work_experience_date ON work_experience(date DESC);

-- +goose Down
DROP TABLE IF EXISTS work_experience;