-- Roll back by stopping the reminder command and deploying the previous binary.
-- Retain all additive columns and tables for a lossless forward migration.
UPDATE study_settings SET email_enabled = false, revision = revision + 1 WHERE email_enabled;
