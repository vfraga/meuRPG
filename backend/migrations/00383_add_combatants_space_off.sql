-- +goose Up
-- The squares of its space a squeezing combatant does not hold (SRD 5.1, "Squeezing into a Smaller Space"), packed with the
-- square and the side they were worked out for, so a value for another place says nothing. NULL holds the whole space, or
-- nothing was worked out yet; a combat that runs gets it at its next change. A rider's row carries its mount's value.
-- Numbers only; no personal data.
--
-- The column only adds, IF NOT EXISTS, so running the migration twice does not fail.
ALTER TABLE combatants
    ADD COLUMN IF NOT EXISTS space_off BIGINT;

-- +goose Down
ALTER TABLE combatants
    DROP COLUMN IF EXISTS space_off;
