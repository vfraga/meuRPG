-- +goose NO TRANSACTION
-- +goose Up
-- A cast made outside a combat keeps the accounts of the players of its scene (RN-10, MR-015): the ones in it when
-- the cast was made, plus the ones in it when a long casting finishes. NULL is none kept: the scene was open to the
-- whole table, or the row is older than the column. An empty list is nobody. No row is filled.
--
-- Erasing an account takes its ID out of these lists in the same statement (docs/privacy.md, "Delete the account"),
-- as users_scrub_session_events (00266) does for the history's payloads. It is a trigger of its own. Only the casts
-- of the campaigns the account belongs to are looked at. A list that loses its last ID stays, empty.
--
-- Running it twice is safe. Each statement commits by itself: the function reads the column the first one adds.

ALTER TABLE spell_casts ADD COLUMN IF NOT EXISTS audience UUID[];

DROP TRIGGER IF EXISTS users_scrub_spell_casts ON users;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION users_scrub_spell_casts() RETURNS TRIGGER
LANGUAGE plpgsql AS $$
DECLARE
    erased UUID;
BEGIN
    erased := (OLD).id; -- the parentheses are what CockroachDB needs to read a field of OLD
    UPDATE spell_casts
    SET audience = array_remove(audience, erased)
    WHERE campaign_id IN (SELECT campaign_id FROM campaign_members WHERE user_id = erased)
        AND erased = ANY(audience);
    RETURN OLD;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER users_scrub_spell_casts
    BEFORE DELETE ON users
    FOR EACH ROW EXECUTE FUNCTION users_scrub_spell_casts();

-- The master's answer to a reaction window that holds nothing, with what it landed, is a session event of its own.
INSERT INTO session_event_kinds (kind) VALUES
    ('legendary_save_answered')
ON CONFLICT (kind) DO NOTHING;

-- +goose Down
DELETE FROM session_events WHERE kind = 'legendary_save_answered';
DELETE FROM session_event_kinds WHERE kind = 'legendary_save_answered';
DROP TRIGGER IF EXISTS users_scrub_spell_casts ON users;
DROP FUNCTION IF EXISTS users_scrub_spell_casts();
ALTER TABLE spell_casts DROP COLUMN IF EXISTS audience;
