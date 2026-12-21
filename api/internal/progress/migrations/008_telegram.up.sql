CREATE TABLE IF NOT EXISTS study_telegram (
 account_id bigint PRIMARY KEY REFERENCES study_accounts(id) ON DELETE CASCADE,
 bot_id bigint NOT NULL CHECK(bot_id>0),
 challenge bytea UNIQUE,
 expires_at timestamptz,
 UNIQUE(bot_id,chat_id),
 chat_id bigint CHECK (chat_id > 0),
 CHECK ((challenge IS NULL) = (expires_at IS NULL)),
 CHECK ((challenge IS NULL) <> (chat_id IS NULL))
);
CREATE TABLE IF NOT EXISTS study_telegram_days (
 account_id bigint REFERENCES study_accounts(id) ON DELETE CASCADE,
 day date NOT NULL,
 state text NOT NULL CHECK(state IN ('claimed','sent','failed')),
 PRIMARY KEY(account_id,day)
);
