ALTER TABLE study_progress
    ADD COLUMN IF NOT EXISTS draft_source bytea NOT NULL DEFAULT '' CHECK (octet_length(draft_source) <= 32768),
    ADD COLUMN IF NOT EXISTS draft_version bigint NOT NULL DEFAULT 0 CHECK (draft_version >= 0),
    ADD COLUMN IF NOT EXISTS solution_revealed_at timestamptz;
