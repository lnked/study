ALTER TABLE study_progress ADD COLUMN IF NOT EXISTS completed_at timestamptz;

CREATE TABLE IF NOT EXISTS study_skills (
    account_id bigint NOT NULL REFERENCES study_accounts(id) ON DELETE CASCADE,
    stage_id text NOT NULL,
    earned_at timestamptz NOT NULL DEFAULT now(),
    reviews timestamptz[] NOT NULL DEFAULT '{}' CHECK (cardinality(reviews) <= 4),
    PRIMARY KEY (account_id, stage_id)
);

-- Earlier versions recorded credit without a timestamp. Start their review clock
-- on first import. Credit earned during a rollback is imported on the next upgrade.
INSERT INTO study_skills(account_id,stage_id)
SELECT account_id,stage_id FROM study_assessments WHERE passed
UNION ALL SELECT account_id,'calculator' FROM study_calculator WHERE passed
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS study_notes (
    account_id bigint NOT NULL REFERENCES study_accounts(id) ON DELETE CASCADE,
    id bigint GENERATED ALWAYS AS IDENTITY,
    lesson_id text NOT NULL,
    step integer NOT NULL CHECK (step >= 0),
    body text NOT NULL CHECK (length(body) BETWEEN 1 AND 4000),
    PRIMARY KEY (account_id,id)
);
CREATE TABLE IF NOT EXISTS study_bookmarks (
    account_id bigint NOT NULL REFERENCES study_accounts(id) ON DELETE CASCADE,
    lesson_id text NOT NULL,
    step integer NOT NULL CHECK (step >= 0),
    PRIMARY KEY(account_id,lesson_id,step)
);

CREATE TABLE IF NOT EXISTS study_attempts (
    account_id bigint NOT NULL REFERENCES study_accounts(id) ON DELETE CASCADE,
    id bigint GENERATED ALWAYS AS IDENTITY,
    lesson_id text NOT NULL,
    stage_id text NOT NULL,
    task_id text NOT NULL,
    variant integer NOT NULL,
    version text NOT NULL,
    source bytea NOT NULL CHECK (octet_length(source) <= 32768),
    status text NOT NULL,
    correct boolean NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id,id)
);

CREATE TABLE IF NOT EXISTS study_settings (
    account_id bigint PRIMARY KEY REFERENCES study_accounts(id) ON DELETE CASCADE,
    theme text NOT NULL CHECK (theme IN ('system','light','dark')),
    timezone text NOT NULL,
    weekdays integer[] NOT NULL,
    local_time text NOT NULL,
    email_enabled boolean NOT NULL DEFAULT false,
    revision bigint NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS study_reminders (
    account_id bigint NOT NULL REFERENCES study_accounts(id) ON DELETE CASCADE,
    day date NOT NULL,
    state text NOT NULL CHECK (state IN ('claimed','sent','failed')),
    PRIMARY KEY (account_id,day)
);
