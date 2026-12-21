CREATE TABLE IF NOT EXISTS study_accounts (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email text NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS study_codes (
    email text PRIMARY KEY,
    digest bytea,
    sent_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 5)
);

CREATE TABLE IF NOT EXISTS study_sessions (
    digest bytea PRIMARY KEY,
    account_id bigint NOT NULL REFERENCES study_accounts(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
