CREATE TABLE IF NOT EXISTS study_progress (
    account_id bigint NOT NULL REFERENCES study_accounts(id) ON DELETE CASCADE,
    lesson_id text NOT NULL,
    opened bigint GENERATED ALWAYS AS IDENTITY,
    completed boolean NOT NULL DEFAULT false,
    PRIMARY KEY (account_id, lesson_id)
);
