-- The copy of who "Remover do combate" takes out of a running fight, and its way back (combat_undo_removal.go).

-- name: KeepLeavers :one
-- The rows that leave or change with the combatants ids, whole, by table: the ones the foreign keys delete, what they put on
-- others, the open windows, and what their characters hold outside the fight. riders: who stays and rode one of them. A JSON
-- null of a column that takes no NULL is kept as its empty value, which jsonb_populate_record can write back.
SELECT jsonb_build_object(
    'combatants', (SELECT jsonb_agg(to_jsonb(t) || jsonb_build_object('condition_sources', COALESCE(NULLIF(t.condition_sources, 'null'::jsonb), '[]'::jsonb), 'slots_used', COALESCE(NULLIF(t.slots_used, 'null'::jsonb), '{}'::jsonb), 'table_once_turns', COALESCE(NULLIF(t.table_once_turns, 'null'::jsonb), '{}'::jsonb), 'creature_spent', COALESCE(NULLIF(t.creature_spent, 'null'::jsonb), '{}'::jsonb), 'feature_state', COALESCE(NULLIF(t.feature_state, 'null'::jsonb), '{}'::jsonb))) FROM combatants AS t WHERE t.id = ANY(sqlc.arg(ids)::UUID[])),
    'riders', (SELECT jsonb_agg(jsonb_build_object('id', t.id, 'mounted_on_id', t.mounted_on_id, 'airborne', t.airborne)) FROM combatants AS t WHERE t.mounted_on_id = ANY(sqlc.arg(ids)::UUID[]) AND NOT t.id = ANY(sqlc.arg(ids)::UUID[])),
    'combatant_states', (SELECT jsonb_agg(to_jsonb(t) || jsonb_build_object('modifiers', COALESCE(NULLIF(t.modifiers, 'null'::jsonb), '[]'::jsonb))) FROM combatant_states AS t WHERE t.combatant_id = ANY(sqlc.arg(ids)::UUID[]) OR t.source_id = ANY(sqlc.arg(ids)::UUID[]) OR t.ends_combatant_id = ANY(sqlc.arg(ids)::UUID[])),
    'spell_zones', (SELECT jsonb_agg(to_jsonb(t) || jsonb_build_object('squares', COALESCE(NULLIF(t.squares, 'null'::jsonb), '[]'::jsonb), 'hit_marks', COALESCE(NULLIF(t.hit_marks, 'null'::jsonb), '{}'::jsonb))) FROM spell_zones AS t WHERE t.owner_id = ANY(sqlc.arg(ids)::UUID[])),
    'pending_damages', (SELECT jsonb_agg(to_jsonb(t) || jsonb_build_object('parts', COALESCE(NULLIF(t.parts, 'null'::jsonb), '[]'::jsonb), 'part_rolls', COALESCE(NULLIF(t.part_rolls, 'null'::jsonb), '[]'::jsonb), 'steps', COALESCE(NULLIF(t.steps, 'null'::jsonb), '[]'::jsonb), 'counted_dice', COALESCE(NULLIF(t.counted_dice, 'null'::jsonb), '[]'::jsonb))) FROM pending_damages AS t WHERE t.attacker_id = ANY(sqlc.arg(ids)::UUID[]) OR t.target_id = ANY(sqlc.arg(ids)::UUID[])),
    'readied_actions', (SELECT jsonb_agg(to_jsonb(t)) FROM readied_actions AS t WHERE t.combatant_id = ANY(sqlc.arg(ids)::UUID[]) OR t.target_id = ANY(sqlc.arg(ids)::UUID[])),
    'combat_holds', (SELECT jsonb_agg(to_jsonb(t)) FROM combat_holds AS t WHERE t.grappled_id = ANY(sqlc.arg(ids)::UUID[]) OR t.grappler_id = ANY(sqlc.arg(ids)::UUID[])),
    'combat_hiding', (SELECT jsonb_agg(to_jsonb(t)) FROM combat_hiding AS t WHERE t.hider_id = ANY(sqlc.arg(ids)::UUID[]) OR t.observer_id = ANY(sqlc.arg(ids)::UUID[])),
    'combat_hide_attempts', (SELECT jsonb_agg(to_jsonb(t)) FROM combat_hide_attempts AS t WHERE t.hider_id = ANY(sqlc.arg(ids)::UUID[])),
    'hidden_reveals', (SELECT jsonb_agg(to_jsonb(t)) FROM hidden_reveals AS t WHERE t.caster_id = ANY(sqlc.arg(ids)::UUID[])),
    'combat_helps', (SELECT jsonb_agg(to_jsonb(t)) FROM combat_helps AS t WHERE t.helper_combatant_id = ANY(sqlc.arg(ids)::UUID[]) OR t.ally_combatant_id = ANY(sqlc.arg(ids)::UUID[]) OR t.target_id = ANY(sqlc.arg(ids)::UUID[])),
    'combat_surprised', (SELECT jsonb_agg(to_jsonb(t)) FROM combat_surprised AS t WHERE t.combatant_id = ANY(sqlc.arg(ids)::UUID[])),
    'combat_contests', (SELECT jsonb_agg(to_jsonb(t)) FROM combat_contests AS t WHERE t.initiator_id = ANY(sqlc.arg(ids)::UUID[]) OR t.defender_id = ANY(sqlc.arg(ids)::UUID[])),
    'hit_riders', (SELECT jsonb_agg(to_jsonb(t)) FROM hit_riders AS t WHERE t.attacker_id = ANY(sqlc.arg(ids)::UUID[]) OR t.target_id = ANY(sqlc.arg(ids)::UUID[])),
    'roll_holds', (SELECT jsonb_agg(to_jsonb(t)) FROM roll_holds AS t WHERE t.combatant_id = ANY(sqlc.arg(ids)::UUID[])),
    'roll_mode_requests', (SELECT jsonb_agg(to_jsonb(t)) FROM roll_mode_requests AS t WHERE t.combatant_id = ANY(sqlc.arg(ids)::UUID[]) OR t.target_id = ANY(sqlc.arg(ids)::UUID[])),
    'opportunity_offers', (SELECT jsonb_agg(to_jsonb(t)) FROM opportunity_offers AS t WHERE t.mover_id = ANY(sqlc.arg(ids)::UUID[]) OR t.reactor_id = ANY(sqlc.arg(ids)::UUID[]) OR t.attack_pending_id IN (SELECT d.id FROM pending_damages AS d WHERE d.attacker_id = ANY(sqlc.arg(ids)::UUID[]) OR d.target_id = ANY(sqlc.arg(ids)::UUID[]))),
    'reaction_windows', (SELECT jsonb_agg(to_jsonb(t) || jsonb_build_object('trigger', COALESCE(NULLIF(t.trigger, 'null'::jsonb), '{}'::jsonb))) FROM reaction_windows AS t WHERE t.encounter_id = sqlc.arg(encounter)::UUID AND (t.status = 'open' OR t.reactor_id = ANY(sqlc.arg(ids)::UUID[]) OR t.pending_damage_id IN (SELECT d.id FROM pending_damages AS d WHERE d.attacker_id = ANY(sqlc.arg(ids)::UUID[]) OR d.target_id = ANY(sqlc.arg(ids)::UUID[])) OR t.hold_id IN (SELECT h.id FROM reaction_holds AS h WHERE h.actor_id = ANY(sqlc.arg(ids)::UUID[])))),
    'reaction_holds', (SELECT jsonb_agg(to_jsonb(t) || jsonb_build_object('data', COALESCE(NULLIF(t.data, 'null'::jsonb), '{}'::jsonb))) FROM reaction_holds AS t WHERE t.encounter_id = sqlc.arg(encounter)::UUID AND (t.state = 'held' OR t.actor_id = ANY(sqlc.arg(ids)::UUID[]))),
    'character_effects', (SELECT jsonb_agg(to_jsonb(t)) FROM character_effects AS t WHERE t.character_id = ANY(sqlc.arg(characters)::UUID[]) OR t.source_character_id = ANY(sqlc.arg(characters)::UUID[])),
    'character_inspiration', (SELECT jsonb_agg(to_jsonb(t)) FROM character_inspiration AS t WHERE t.character_id = ANY(sqlc.arg(characters)::UUID[])),
    'spell_casts', (SELECT jsonb_agg(to_jsonb(t) || jsonb_build_object('targets', COALESCE(NULLIF(t.targets, 'null'::jsonb), '[]'::jsonb))) FROM spell_casts AS t WHERE t.caster_id = ANY(sqlc.arg(characters)::UUID[]) AND t.status IN ('casting', 'active'))
)::jsonb AS kept;

-- name: ReadHomes :one
-- What the characters hold outside the fight, in one order: kept as a removal left it, and compared before its undo.
SELECT jsonb_build_object(
    'character_effects', (SELECT jsonb_agg(to_jsonb(t) ORDER BY t.id) FROM character_effects AS t WHERE t.character_id = ANY(sqlc.arg(characters)::UUID[]) OR t.source_character_id = ANY(sqlc.arg(characters)::UUID[])),
    'character_inspiration', (SELECT jsonb_agg(to_jsonb(t) ORDER BY t.character_id) FROM character_inspiration AS t WHERE t.character_id = ANY(sqlc.arg(characters)::UUID[])),
    'spell_casts', (SELECT jsonb_agg(to_jsonb(t) ORDER BY t.id) FROM spell_casts AS t WHERE t.caster_id = ANY(sqlc.arg(characters)::UUID[]) AND t.status IN ('casting', 'active'))
)::jsonb AS home;

-- name: InsertRemovedRows :one
-- Runs after the removal's writes. Of the questions, the held actions, the effects and the readied actions, the copy keeps
-- only what the removal took or changed (more than a wait's start): what was never out of the fight stays as it is. A kept
-- question that still waited with others of its group says so (waited), and what is still there says how it was left.
WITH k AS (SELECT sqlc.arg(kept)::jsonb AS j)
INSERT INTO removed_rows (encounter_id, kept, home, user_id)
SELECT sqlc.arg(encounter_id), k.j || jsonb_build_object(
    'combatant_states', (SELECT jsonb_agg(x) FROM jsonb_array_elements(COALESCE(NULLIF(k.j->'combatant_states', 'null'::jsonb), '[]'::jsonb)) AS x
        LEFT JOIN combatant_states AS t ON t.id = (x->>'id')::uuid
        WHERE t.id IS NULL OR (to_jsonb(t) || jsonb_build_object('modifiers', COALESCE(NULLIF(t.modifiers, 'null'::jsonb), '[]'::jsonb))) - 'created_at' <> x - 'created_at'),
    'readied_actions', (SELECT jsonb_agg(x || jsonb_build_object('left', t.status)) FROM jsonb_array_elements(COALESCE(NULLIF(k.j->'readied_actions', 'null'::jsonb), '[]'::jsonb)) AS x
        LEFT JOIN readied_actions AS t ON t.id = (x->>'id')::uuid
        WHERE t.id IS NULL OR (to_jsonb(t)) - 'created_at' <> x - 'created_at'),
    'reaction_holds', (SELECT jsonb_agg(x || jsonb_build_object('left', t.state)) FROM jsonb_array_elements(COALESCE(NULLIF(k.j->'reaction_holds', 'null'::jsonb), '[]'::jsonb)) AS x
        LEFT JOIN reaction_holds AS t ON t.id = (x->>'id')::uuid
        WHERE t.id IS NULL OR (to_jsonb(t) || jsonb_build_object('data', COALESCE(NULLIF(t.data, 'null'::jsonb), '{}'::jsonb))) - 'created_at' <> x - 'created_at'),
    'reaction_windows', (SELECT jsonb_agg(x || jsonb_build_object('left', t.status, 'waited', EXISTS (SELECT 1 FROM reaction_windows AS o
            WHERE o.encounter_id = sqlc.arg(encounter_id) AND o.group_id = (x->>'group_id')::uuid AND o.status = 'open' AND o.id <> (x->>'id')::uuid))) FROM jsonb_array_elements(COALESCE(NULLIF(k.j->'reaction_windows', 'null'::jsonb), '[]'::jsonb)) AS x
        LEFT JOIN reaction_windows AS t ON t.id = (x->>'id')::uuid
        WHERE t.id IS NULL OR (to_jsonb(t) || jsonb_build_object('trigger', COALESCE(NULLIF(t.trigger, 'null'::jsonb), '{}'::jsonb))) - 'created_at' <> x - 'created_at')
), sqlc.arg(home), sqlc.arg(user_id)
FROM k
RETURNING id;

-- name: TakeRemovedRows :one
-- The one query that reads a copy: the undo's, which takes it away.
DELETE FROM removed_rows WHERE id = $1 AND encounter_id = $2
RETURNING kept, home;

-- name: DeleteRemovedRowsOfEncounter :exec
DELETE FROM removed_rows WHERE encounter_id = $1;

-- name: ClearForLeavers :exec
-- Before RestoreLeavers: what is still there of the rows it writes, and what the removal gave the characters. A question, a held
-- action and a readied one that are still there are not deleted (PutBackKept updates them): what came of them since would go too.
WITH k AS (SELECT sqlc.arg(kept)::jsonb AS j),
combatant_states_gone AS (
    DELETE FROM combatant_states AS t WHERE t.id IN (SELECT (x->>'id')::uuid FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'combatant_states', 'null'::jsonb), '[]'::jsonb)) AS x) RETURNING t.id
),
opportunity_offers_gone AS (
    DELETE FROM opportunity_offers AS t WHERE t.id IN (SELECT (x->>'id')::uuid FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'opportunity_offers', 'null'::jsonb), '[]'::jsonb)) AS x) RETURNING t.id
),
character_effects_gone AS (
    DELETE FROM character_effects AS t WHERE t.character_id = ANY(sqlc.arg(characters)::UUID[]) OR t.source_character_id = ANY(sqlc.arg(characters)::UUID[]) RETURNING t.character_id
),
character_inspiration_gone AS (
    DELETE FROM character_inspiration AS t WHERE t.character_id = ANY(sqlc.arg(characters)::UUID[]) RETURNING t.character_id
),
spell_casts_gone AS (
    DELETE FROM spell_casts AS t WHERE (t.caster_id = ANY(sqlc.arg(characters)::UUID[]) AND t.status IN ('casting', 'active')) OR t.id IN (SELECT (x->>'id')::uuid FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'spell_casts', 'null'::jsonb), '[]'::jsonb)) AS x) RETURNING t.id
)
SELECT 1;

-- name: RestoreLeavers :exec
-- Writes the rows of the copy that are gone, with their ids. A question or an offer that waits again waits from at (RN-31).
-- A question that waited with others of its group, none of which waits now, is asked of nobody: its action went on.
WITH k AS (SELECT sqlc.arg(kept)::jsonb AS j, sqlc.arg(at)::timestamptz AS at),
combatants_back AS (
    INSERT INTO combatants SELECT (jsonb_populate_record(NULL::combatants, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'combatants', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
combatant_states_back AS (
    INSERT INTO combatant_states SELECT (jsonb_populate_record(NULL::combatant_states, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'combatant_states', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
spell_zones_back AS (
    INSERT INTO spell_zones SELECT (jsonb_populate_record(NULL::spell_zones, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'spell_zones', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
pending_damages_back AS (
    INSERT INTO pending_damages SELECT (jsonb_populate_record(NULL::pending_damages, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'pending_damages', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
readied_actions_back AS (
    INSERT INTO readied_actions SELECT (jsonb_populate_record(NULL::readied_actions, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'readied_actions', 'null'::jsonb), '[]'::jsonb)) AS x ON CONFLICT DO NOTHING RETURNING 1
),
combat_holds_back AS (
    INSERT INTO combat_holds SELECT (jsonb_populate_record(NULL::combat_holds, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'combat_holds', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
combat_hiding_back AS (
    INSERT INTO combat_hiding SELECT (jsonb_populate_record(NULL::combat_hiding, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'combat_hiding', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
combat_hide_attempts_back AS (
    INSERT INTO combat_hide_attempts SELECT (jsonb_populate_record(NULL::combat_hide_attempts, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'combat_hide_attempts', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
hidden_reveals_back AS (
    INSERT INTO hidden_reveals SELECT (jsonb_populate_record(NULL::hidden_reveals, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'hidden_reveals', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
combat_helps_back AS (
    INSERT INTO combat_helps SELECT (jsonb_populate_record(NULL::combat_helps, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'combat_helps', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
combat_surprised_back AS (
    INSERT INTO combat_surprised SELECT (jsonb_populate_record(NULL::combat_surprised, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'combat_surprised', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
combat_contests_back AS (
    INSERT INTO combat_contests SELECT (jsonb_populate_record(NULL::combat_contests, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'combat_contests', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
hit_riders_back AS (
    INSERT INTO hit_riders SELECT (jsonb_populate_record(NULL::hit_riders, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'hit_riders', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
roll_holds_back AS (
    INSERT INTO roll_holds SELECT (jsonb_populate_record(NULL::roll_holds, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'roll_holds', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
roll_mode_requests_back AS (
    INSERT INTO roll_mode_requests SELECT (jsonb_populate_record(NULL::roll_mode_requests, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'roll_mode_requests', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
opportunity_offers_back AS (
    INSERT INTO opportunity_offers SELECT (jsonb_populate_record(NULL::opportunity_offers,
        x || CASE WHEN x->>'state' = 'pending' THEN jsonb_build_object('answered_at', k.at) ELSE '{}'::jsonb END)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'opportunity_offers', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
reaction_windows_back AS (
    INSERT INTO reaction_windows SELECT (jsonb_populate_record(NULL::reaction_windows,
        x || CASE WHEN x->>'status' = 'open' THEN jsonb_build_object('created_at', k.at) ELSE '{}'::jsonb END)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'reaction_windows', 'null'::jsonb), '[]'::jsonb)) AS x
    WHERE NOT (x->>'status' = 'open' AND COALESCE((x->>'waited')::boolean, false) AND NOT EXISTS (SELECT 1 FROM reaction_windows AS o
        WHERE o.group_id = (x->>'group_id')::uuid AND o.status = 'open'))
    ON CONFLICT DO NOTHING RETURNING 1
),
reaction_holds_back AS (
    INSERT INTO reaction_holds SELECT (jsonb_populate_record(NULL::reaction_holds, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'reaction_holds', 'null'::jsonb), '[]'::jsonb)) AS x ON CONFLICT DO NOTHING RETURNING 1
),
character_effects_back AS (
    INSERT INTO character_effects SELECT (jsonb_populate_record(NULL::character_effects, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'character_effects', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
),
character_inspiration_back AS (
    INSERT INTO character_inspiration SELECT (jsonb_populate_record(NULL::character_inspiration, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'character_inspiration', 'null'::jsonb), '[]'::jsonb)) AS x RETURNING 1
)
INSERT INTO spell_casts SELECT (jsonb_populate_record(NULL::spell_casts, x)).* FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'spell_casts', 'null'::jsonb), '[]'::jsonb)) AS x;

-- name: PutBackKept :exec
-- After RestoreLeavers: the riders who stayed sit again, and the questions, held actions and readied ones that were still there
-- are as the copy has them, each only while it is as the removal left it. A statement of its own, since one writes a table once.
WITH k AS (SELECT sqlc.arg(kept)::jsonb AS j, sqlc.arg(at)::timestamptz AS at),
riders_back AS (
    UPDATE combatants AS t SET mounted_on_id = (x->>'mounted_on_id')::uuid, airborne = (x->>'airborne')::boolean
    FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'riders', 'null'::jsonb), '[]'::jsonb)) AS x
    WHERE t.id = (x->>'id')::uuid RETURNING 1
),
readied_back AS (
    UPDATE readied_actions AS t SET target_id = (x->>'target_id')::uuid, status = CASE WHEN t.status = x->>'left' THEN x->>'status' ELSE t.status END
    FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'readied_actions', 'null'::jsonb), '[]'::jsonb)) AS x
    WHERE t.id = (x->>'id')::uuid RETURNING 1
),
holds_back AS (
    UPDATE reaction_holds AS t SET state = x->>'state', data = x->'data'
    FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'reaction_holds', 'null'::jsonb), '[]'::jsonb)) AS x
    WHERE t.id = (x->>'id')::uuid AND t.state = x->>'left' RETURNING 1
),
windows_back AS (
    UPDATE reaction_windows AS t SET status = x->>'status', closed_reason = x->>'closed_reason', outcome = NULLIF(x->'outcome', 'null'::jsonb),
        answered_at = (x->>'answered_at')::timestamptz, reactor_id = (x->>'reactor_id')::uuid,
        created_at = CASE WHEN x->>'status' = 'open' THEN k.at ELSE (x->>'created_at')::timestamptz END
    FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'reaction_windows', 'null'::jsonb), '[]'::jsonb)) AS x
    WHERE t.id = (x->>'id')::uuid AND t.status = x->>'left' AND NOT (x->>'status' = 'open' AND COALESCE((x->>'waited')::boolean, false)
        AND NOT EXISTS (SELECT 1 FROM reaction_windows AS o WHERE o.group_id = t.group_id AND o.status = 'open'))
    RETURNING 1
)
SELECT 1;

-- name: ListOwnStates :many
-- The own state of each player's character of the fight, in one order: its conditions, its concentration, whom it rides, the
-- effects on it and the grapples it is in. Not its place in the order, its turn nor its economy; its vitals are its sheet's.
SELECT c.id, c.character_id, jsonb_build_array(c.conditions, c.concentration_spell, c.mounted_on_id,
    (SELECT jsonb_agg(to_jsonb(t) ORDER BY t.id) FROM combatant_states AS t WHERE t.combatant_id = c.id AND t.kind = 'effect'),
    (SELECT jsonb_agg(to_jsonb(t) ORDER BY t.grappled_id) FROM combat_holds AS t WHERE t.grappled_id = c.id OR t.grappler_id = c.id)
)::text AS state
FROM combatants AS c WHERE c.encounter_id = $1 AND c.kind = 'player' ORDER BY c.id;
