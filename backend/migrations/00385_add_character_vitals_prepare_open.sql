-- +goose Up
-- Whether the window to change the prepared spells is open for a character (SRD 5.1: a class
-- that prepares changes its list after a long rest). The master's long rest opens it for a
-- character whose class prepares; the player's save spends it, with the same list too. A
-- character without a vitals row has it closed.
-- The session event kind `character_spells_prepared` is written by SetPreparedSpells, with the
-- character's ID and how many spells came in and went out, never a name. A new kind is one row
-- of the table the foreign key on session_events.kind points at (00168).
-- Production is live: the column only adds, with every row as it was (false), and both
-- statements are safe to run twice.
ALTER TABLE character_vitals
    ADD COLUMN IF NOT EXISTS prepare_open BOOLEAN NOT NULL DEFAULT false;

INSERT INTO session_event_kinds (kind) VALUES ('character_spells_prepared')
ON CONFLICT (kind) DO NOTHING;

-- +goose Down
DELETE FROM session_events WHERE kind = 'character_spells_prepared';
DELETE FROM session_event_kinds WHERE kind = 'character_spells_prepared';

ALTER TABLE character_vitals
    DROP COLUMN IF EXISTS prepare_open;
