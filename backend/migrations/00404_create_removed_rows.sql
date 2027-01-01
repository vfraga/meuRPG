-- +goose Up
-- The rows of who "Remover do combate" takes out of a running fight, as they stood, for the master's undo alone (#2087).
-- The combatants are deleted as ever, with all that hangs on them; the undo writes the rows again with their ids.
--   - kept: one list of whole rows for each table, by its name (KeepLeavers).
--   - home: how the removal left the characters and creatures outside the fight; the undo refuses when it changed since.
-- user_id is the player of who left, null for an NPC: the copy goes with the account.
-- A copy goes when its undo writes the rows back, and every copy of a fight goes when the fight ends.
-- No copy outlives a release, since a release waits until no session is open, so its rows have every column of today.
-- The migration only adds, and may run twice.
CREATE TABLE IF NOT EXISTS removed_rows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    encounter_id UUID NOT NULL REFERENCES encounters (id) ON DELETE CASCADE,
    kept JSONB NOT NULL,
    home JSONB NOT NULL,
    user_id UUID NULL REFERENCES users (id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS removed_rows_encounter_id_idx ON removed_rows (encounter_id);
CREATE INDEX IF NOT EXISTS removed_rows_user_id_idx ON removed_rows (user_id);

-- +goose Down
DROP TABLE IF EXISTS removed_rows;
