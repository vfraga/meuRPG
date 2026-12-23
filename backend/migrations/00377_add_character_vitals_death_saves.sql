-- +goose Up
-- The death save counts of a player's character while it is at 0 hit points (SRD 5.1, "Death
-- Saving Throws": both are reset when the creature regains any hit points). They last from one
-- fight to the next; a count is kept only while hit_points_current is 0. A character without a
-- vitals row has none.
-- Production is live: the columns only add, with every row at zero, so running the migration
-- twice is safe.
ALTER TABLE character_vitals ADD COLUMN IF NOT EXISTS death_successes INT4 NOT NULL DEFAULT 0;
ALTER TABLE character_vitals ADD COLUMN IF NOT EXISTS death_failures INT4 NOT NULL DEFAULT 0;
-- The checks are statements of their own: CockroachDB refuses a named check of a column that is there already.
ALTER TABLE character_vitals
    DROP CONSTRAINT IF EXISTS character_vitals_death_successes_valid,
    ADD CONSTRAINT character_vitals_death_successes_valid CHECK (death_successes BETWEEN 0 AND 3);
ALTER TABLE character_vitals
    DROP CONSTRAINT IF EXISTS character_vitals_death_failures_valid,
    ADD CONSTRAINT character_vitals_death_failures_valid CHECK (death_failures BETWEEN 0 AND 3);

-- +goose Down
ALTER TABLE character_vitals
    DROP COLUMN IF EXISTS death_successes;
ALTER TABLE character_vitals
    DROP COLUMN IF EXISTS death_failures;
