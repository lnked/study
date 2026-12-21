CREATE TABLE IF NOT EXISTS study_workspace (
 account_id bigint NOT NULL REFERENCES study_accounts(id) ON DELETE CASCADE,
 stage_id text NOT NULL,
 task_id text NOT NULL,
 variant integer NOT NULL,
 revision bigint NOT NULL DEFAULT 1,
 model text NOT NULL, logic text NOT NULL,
 passed boolean NOT NULL DEFAULT false,
 PRIMARY KEY (account_id, stage_id, task_id, variant),
 CHECK (octet_length(model)+octet_length(logic)<=32768)
);
CREATE TABLE IF NOT EXISTS study_goals (
 account_id bigint PRIMARY KEY REFERENCES study_accounts(id) ON DELETE CASCADE,
 target integer NOT NULL DEFAULT 3 CHECK (target BETWEEN 1 AND 30),
 graduated_at timestamptz
);
CREATE TABLE IF NOT EXISTS study_editions (
 lesson_id text NOT NULL, locale text NOT NULL, revision bigint NOT NULL,
 content jsonb NOT NULL, published boolean NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(lesson_id,locale,revision)
);
