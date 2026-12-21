CREATE TABLE IF NOT EXISTS study_calculator (
    account_id bigint PRIMARY KEY REFERENCES study_accounts(id) ON DELETE CASCADE,
    source text NOT NULL CHECK (octet_length(source) <= 32768),
    version bigint NOT NULL DEFAULT 0 CHECK (version >= 0),
    checks boolean[] NOT NULL DEFAULT '{}',
    passed boolean NOT NULL DEFAULT false
);
