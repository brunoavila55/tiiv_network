-- +goose Up
-- Dismissals are keyed fingerprints, never selected text or mutable offsets.
ALTER TABLE backups ADD COLUMN dismissed text[] NOT NULL DEFAULT '{}';

-- Retiring a rule must never reveal a previously hidden secret in history.
ALTER TABLE redaction_rules ADD COLUMN applies_through bigint;

-- +goose Down
ALTER TABLE redaction_rules DROP COLUMN applies_through;
ALTER TABLE backups DROP COLUMN dismissed;
