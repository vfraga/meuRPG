-- +goose Up
-- How far apart the two were when a grapple the master confirmed from past the reach was taken
-- (#1252): the hold lasts where it was taken or nearer. Every other hold keeps 0, the reach alone.
-- Production is live: the column only adds, with every row at zero, so running the migration twice
-- is safe.
ALTER TABLE combat_holds ADD COLUMN IF NOT EXISTS taken_ft INT4 NOT NULL DEFAULT 0;
-- The check is a statement of its own: CockroachDB refuses a named check of a column that is there already.
ALTER TABLE combat_holds
    DROP CONSTRAINT IF EXISTS combat_holds_taken_ft_valid,
    ADD CONSTRAINT combat_holds_taken_ft_valid CHECK (taken_ft >= 0);

-- +goose Down
ALTER TABLE combat_holds
    DROP COLUMN IF EXISTS taken_ft;
