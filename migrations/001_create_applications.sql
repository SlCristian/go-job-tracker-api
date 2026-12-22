-- 001_create_applications.sql
-- Job application tracker — PostgreSQL schema

CREATE TABLE IF NOT EXISTS applications (
    id         BIGSERIAL PRIMARY KEY,
    company    TEXT        NOT NULL,
    role       TEXT        NOT NULL,
    status     TEXT        NOT NULL DEFAULT 'saved'
               CHECK (status IN ('saved', 'applied', 'interview', 'offer', 'rejected')),
    url        TEXT        NOT NULL DEFAULT '',
    notes      TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_applications_status ON applications (status);
