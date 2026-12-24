-- +goose Up
-- What a lasting effect leaves on a combatant, worked out again with every change to the effects
-- (like effect_ac_bonus): effect_ac_min is the floor under its armor class (Barkskin: 16; 0 for
-- none) and effect_climb says it has a climbing speed from an effect (Spider Climb).
-- armor_class_min is the same floor on a player's character, in its vitals, for what hits it
-- outside a combat and for the session's panels (NULL for none), like armor_class_base.
-- Production is live: the columns only add, with defaults that change nothing, so running the
-- migration twice is safe.
ALTER TABLE combatants ADD COLUMN IF NOT EXISTS effect_ac_min INT4 NOT NULL DEFAULT 0;
ALTER TABLE combatants ADD COLUMN IF NOT EXISTS effect_climb BOOL NOT NULL DEFAULT false;
ALTER TABLE character_vitals ADD COLUMN IF NOT EXISTS armor_class_min INT4 NULL;
-- The checks are statements of their own: CockroachDB refuses a named check of a column that is there already.
ALTER TABLE combatants
    DROP CONSTRAINT IF EXISTS combatants_effect_ac_min_valid,
    ADD CONSTRAINT combatants_effect_ac_min_valid CHECK (effect_ac_min BETWEEN 0 AND 60);
ALTER TABLE character_vitals
    DROP CONSTRAINT IF EXISTS character_vitals_armor_class_min_valid,
    ADD CONSTRAINT character_vitals_armor_class_min_valid CHECK (armor_class_min IS NULL OR armor_class_min BETWEEN 1 AND 60);

-- +goose Down
ALTER TABLE combatants
    DROP CONSTRAINT IF EXISTS combatants_effect_ac_min_valid,
    DROP COLUMN IF EXISTS effect_ac_min;
ALTER TABLE combatants
    DROP COLUMN IF EXISTS effect_climb;
ALTER TABLE character_vitals
    DROP CONSTRAINT IF EXISTS character_vitals_armor_class_min_valid,
    DROP COLUMN IF EXISTS armor_class_min;
