-- +goose Up
-- A creature its owner's bonus action commands (#874): whether it is one (acts_on_owner_bonus), the most feet from its
-- owner for a command (command_range_ft, NULL or 0 for no distance), whether the order was given in this turn
-- (commanded) and how long its summon lasts, in words (stays_pt, '' for none). A creature keeps them from the moment
-- it joins a combat. turn_state gains 'commanded': the creature is in its owner's part of the turn and holds no end of
-- it. A row that exists is none of it. Production is live: the columns only add, with defaults, and the widened CHECK
-- only adds a value, so running the migration twice is safe.
ALTER TABLE combatants
    ADD COLUMN IF NOT EXISTS acts_on_owner_bonus BOOL NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS command_range_ft INT4 NULL,
    ADD COLUMN IF NOT EXISTS commanded BOOL NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS stays_pt TEXT NOT NULL DEFAULT '';
ALTER TABLE combatants
    DROP CONSTRAINT IF EXISTS combatants_turn_state_valid,
    ADD CONSTRAINT combatants_turn_state_valid CHECK (turn_state IN ('idle', 'acting', 'ended', 'commanded'));

-- +goose Down
UPDATE combatants SET turn_state = 'ended' WHERE turn_state = 'commanded';
ALTER TABLE combatants
    DROP CONSTRAINT IF EXISTS combatants_turn_state_valid,
    ADD CONSTRAINT combatants_turn_state_valid CHECK (turn_state IN ('idle', 'acting', 'ended'));
ALTER TABLE combatants
    DROP COLUMN IF EXISTS stays_pt,
    DROP COLUMN IF EXISTS commanded,
    DROP COLUMN IF EXISTS command_range_ft,
    DROP COLUMN IF EXISTS acts_on_owner_bonus;
