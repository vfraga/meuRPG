-- +goose NO TRANSACTION
-- +goose Up
-- What the master chose about who reads the name of what a combatant concentrates on (RN-22). NULL is nothing chosen:
-- the name is read when the combatant is on the party's side and its concentration holds no effect the master hid.
-- A row that exists keeps NULL. A boolean only; no personal data.
--
-- The column only adds, IF NOT EXISTS, and the kind passes over itself, so running the migration twice does not fail.
ALTER TABLE combatants ADD COLUMN IF NOT EXISTS concentration_name_seen BOOL;

-- The master's choice is a session event of its own.
INSERT INTO session_event_kinds (kind) VALUES
    ('concentration_name_set')
ON CONFLICT (kind) DO NOTHING;

-- +goose Down
DELETE FROM session_events WHERE kind = 'concentration_name_set';
DELETE FROM session_event_kinds WHERE kind = 'concentration_name_set';
ALTER TABLE combatants DROP COLUMN IF EXISTS concentration_name_seen;
