-- name: GetOpenGameSession :one
-- The campaign's open session, if any. The partial unique index
-- game_sessions_one_open_per_campaign allows at most one.
SELECT * FROM game_sessions
WHERE campaign_id = $1 AND ended_at IS NULL;

-- name: NextSessionNumber :one
-- Sessions count from 1. Two starts racing both read the same number;
-- CockroachDB's SERIALIZABLE isolation makes one of them retry, and the
-- UNIQUE (campaign_id, session_number) constraint is the backstop.
SELECT (COALESCE(max(session_number), 0) + 1)::INT4 AS next
FROM game_sessions
WHERE campaign_id = $1;

-- name: InsertGameSession :one
-- create_key and create_hash are the idempotency key of StartGameSession and the hash of its
-- request (NULL when the call sent no key); the caller reads the first row with
-- GetGameSessionByCreateKey.
INSERT INTO game_sessions (campaign_id, session_number, started_at, create_key, create_hash)
VALUES (sqlc.arg(campaign_id), sqlc.arg(session_number), sqlc.arg(started_at), sqlc.narg(create_key), sqlc.narg(create_hash))
ON CONFLICT (create_key) WHERE create_key IS NOT NULL DO NOTHING
RETURNING *;

-- name: GetGameSessionByCreateKey :one
-- The session a StartGameSession with this idempotency key started, if any (the key carries the
-- campaign's ID), open or ended.
SELECT * FROM game_sessions WHERE create_key = $1;

-- name: EndGameSession :one
-- Ending a session twice keeps the first ended_at, so the call is
-- idempotent. GREATEST keeps ended_at from being before started_at if two
-- servers' clocks disagree by a little (game_sessions_ends_after_start).
UPDATE game_sessions
SET ended_at = COALESCE(ended_at, GREATEST(sqlc.arg(now)::TIMESTAMPTZ, started_at))
WHERE campaign_id = $1 AND id = $2
RETURNING *;

-- name: ListGameSessions :many
-- Newest first.
SELECT * FROM game_sessions
WHERE campaign_id = $1
ORDER BY session_number DESC;

-- name: GetOpenGameSessionForUpdate :one
-- GetOpenGameSession, locking the session's row until the transaction ends.
-- Every change made during a session locks it first, so two changes at
-- once take turns: each one reads the next event number after the other
-- wrote its own, and EndGameSession waits for a change in progress.
SELECT * FROM game_sessions
WHERE campaign_id = $1 AND ended_at IS NULL
FOR UPDATE;

-- name: GetGameSessionForUpdate :one
-- One session of the campaign, locked until the transaction ends.
SELECT * FROM game_sessions
WHERE campaign_id = $1 AND id = $2
FOR UPDATE;

-- name: ListCampaignSessionIDs :many
-- The ids of the campaign's sessions, answered by the unique index on (campaign_id, session_number) alone: the rows of
-- other campaigns are never read, so a lock another transaction holds on one of them does not make the call wait
-- (CockroachDB makes a plain read of a locked row wait for it, so a lookup by id would).
SELECT id FROM game_sessions WHERE campaign_id = $1 ORDER BY session_number;

-- name: ListOpenGameSessions :many
-- The open sessions of the given campaigns, newest first (RN-06). The
-- partial unique index game_sessions_one_open_per_campaign finds each one.
SELECT * FROM game_sessions
WHERE campaign_id = ANY(sqlc.arg(campaign_ids)::UUID[]) AND ended_at IS NULL
ORDER BY started_at DESC, id;

-- name: GetSessionEventByIdempotencyKey :one
-- The event a change with this key already wrote, if any, with the hash of the request that
-- wrote it (NULL on an event made without one).
SELECT id, seq, kind, actor_user_id, character_id, payload, created_at, idempotency_hash FROM session_events
WHERE game_session_id = $1 AND idempotency_key = $2;

-- name: HasAskedCut :one
-- Whether a Cutting Words answer of the group took a die off a held roll of the combat.
SELECT EXISTS (
    SELECT 1 FROM session_events
    WHERE encounter_id = $1 AND kind = 'reaction_answered'
      AND payload->'reaction'->>'group' = sqlc.arg(group_id)::TEXT
      AND payload->'reaction'->>'kind' = 'cutting_words'
      AND payload->'reaction'->>'asked' = 'true'
);

-- name: NextSessionEventSeq :one
-- Events count from 1 in each session. The caller holds the session's row
-- lock (GetOpenGameSessionForUpdate), so no other change reads the same
-- number; UNIQUE (game_session_id, seq) is the backstop.
SELECT (COALESCE(max(seq), 0) + 1)::INT4 AS next
FROM session_events
WHERE game_session_id = $1;

-- name: InsertSessionEvent :one
INSERT INTO session_events
    (game_session_id, seq, kind, actor_user_id, character_id, payload, idempotency_key, created_at, encounter_id, idempotency_hash)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, sqlc.narg(idempotency_hash))
RETURNING id, seq;

-- name: GetOnScreen :one
-- What the open session shows: its current map and the image the master
-- shows (either NULL when none). No row: no open session.
SELECT current_map_id, shown_image_id FROM game_sessions
WHERE campaign_id = $1 AND ended_at IS NULL;

-- name: SetCurrentMap :one
-- The caller holds the session's row lock (GetOpenGameSessionForUpdate).
UPDATE game_sessions
SET current_map_id = sqlc.narg(current_map_id)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: SetShownImage :one
-- The caller holds the session's row lock (GetOpenGameSessionForUpdate).
UPDATE game_sessions
SET shown_image_id = sqlc.narg(shown_image_id), shown_image_keep = sqlc.arg(shown_image_keep)
WHERE id = sqlc.arg(id)
RETURNING *;

-- Combat (MR-013). Every write below runs after the caller locked the open
-- session's row (GetOpenGameSessionForUpdate), so two changes to a combat take
-- turns, as for the vitals.

-- name: GetLatestEncounter :one
-- The session's latest combat, ended or not: GetEncounter shows it, so the app
-- can also show the end of a combat that just ended. A session has at most one open
-- combat (encounters_one_open_per_session), and it is the latest whatever the clock that
-- stamped it said; the ended ones follow by the time they were made.
SELECT * FROM encounters
WHERE game_session_id = $1
ORDER BY (status <> 'ended') DESC, created_at DESC, id DESC
LIMIT 1;

-- name: ListEncountersOfCharacter :many
-- The combats the character is a combatant of, the latest first, ended or not: the search for the ammunition of its
-- last combat reads the latest few.
SELECT e.* FROM encounters e
WHERE EXISTS (SELECT 1 FROM combatants c WHERE c.encounter_id = e.id AND c.character_id = $1)
ORDER BY e.created_at DESC, e.id DESC
LIMIT 10;

-- name: GetOpenEncounter :one
-- The session's combat that is not ended, if any. The partial unique index
-- encounters_one_open_per_session allows at most one.
SELECT * FROM encounters
WHERE game_session_id = $1 AND status <> 'ended';

-- name: GetEncounterInSession :one
-- A combat by its ID, if it is in the session (so a combat of another
-- campaign matches no row).
SELECT * FROM encounters
WHERE game_session_id = $1 AND id = $2;

-- name: InsertEncounter :one
-- A new combat starts in setup, in round 0. The mode ('grid' or 'theatre') never
-- changes afterwards; a combat without a grid has no map and a grid of 0 by 0.
INSERT INTO encounters (game_session_id, map_id, map_point_id, name, status, grid_columns, grid_rows, created_at, mode)
VALUES ($1, $2, $3, $4, 'setup', $5, $6, $7, $8)
RETURNING *;

-- name: SetEncounterState :one
-- Where the combat is: its status, round and whose turn it is. Every change
-- to a combat raises its revision, so a write that changes only combatants
-- uses TouchEncounter.
-- same_turn_of is the current combatant that this write replaces by another
-- member of its group, on the same turn (NULL otherwise): the areas of spells
-- mark who they caught as "<round>:<current combatant>[:suffix]", and those
-- marks are renamed to the new one (RN-37). An undo that goes back to an
-- earlier round renames none.
WITH renamed AS (
    UPDATE spell_zones
    SET hit_marks = replace(hit_marks::TEXT,
        '"' || sqlc.arg(round)::INT4::TEXT || ':' || sqlc.narg(same_turn_of)::TEXT,
        '"' || sqlc.arg(round)::INT4::TEXT || ':' || sqlc.narg(current_combatant_id)::UUID::TEXT)::JSONB
    WHERE encounter_id = sqlc.arg(id) AND sqlc.narg(same_turn_of)::TEXT IS NOT NULL
      AND EXISTS (SELECT 1 FROM encounters AS e WHERE e.id = sqlc.arg(id) AND e.round = sqlc.arg(round))
    RETURNING id -- CockroachDB refuses a WITH clause that returns no column
)
UPDATE encounters
SET status = sqlc.arg(status), round = sqlc.arg(round), current_combatant_id = sqlc.narg(current_combatant_id),
    started_at = sqlc.narg(started_at), ended_at = sqlc.narg(ended_at), revision = revision + 1
WHERE encounters.id = sqlc.arg(id)
RETURNING *;

-- name: TouchEncounter :one
UPDATE encounters
SET revision = revision + 1
WHERE id = $1
RETURNING *;

-- name: SetEncounterSunlight :one
-- The master's switch of the sunlight (SetSunlight): on, where it reaches and the sunlit squares. It raises the revision.
UPDATE encounters
SET sunlight_on = sqlc.arg(sunlight_on), sunlight_scope = sqlc.arg(sunlight_scope), sunlight_squares = sqlc.arg(sunlight_squares),
    revision = revision + 1
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: ListCombatants :many
-- The combat's combatants in turn order. A creature whose concentration ended
-- is dismissed: it is out of the order and the map until an undo brings it back.
SELECT * FROM combatants
WHERE encounter_id = $1 AND NOT dismissed
ORDER BY order_index, created_at, id;

-- name: ListCombatantsWithDismissed :many
-- The same with the dismissed ones too: the combat log names who they were.
SELECT * FROM combatants
WHERE encounter_id = $1
ORDER BY order_index, created_at, id;

-- name: ListSpaces :many
-- What settling the spaces reads (combat_squeeze.go): the combatants whose space can be less than whole. A rider is
-- listed for its mount's sake.
SELECT id, size, grid_col, grid_row, mounted_on_id, hidden, space_off FROM combatants
WHERE encounter_id = $1 AND NOT dismissed
    AND (size IN ('large', 'huge', 'gargantuan') OR mounted_on_id IS NOT NULL OR space_off IS NOT NULL)
ORDER BY id;

-- name: SetCombatantSpace :exec
-- What a combatant's space does not hold, as worked out for where it stands (play/space.Pack).
UPDATE combatants
SET space_off = $2
WHERE id = $1;

-- name: InsertCombatant :one
INSERT INTO combatants (
    encounter_id, character_id, user_id, label, kind, hidden, initiative, initiative_bonus, initiative_face,
    order_index, grid_col, grid_row, speed_ft, hp_current, hp_max, hp_temp, created_at, xp_value,
    side, size, speed_fly_ft, jump_long_dft, jump_high_dft, jump_long_bonus_dft,
    speed_swim_ft, speed_climb_ft, speed_burrow_ft, hovers, airborne, unread_name
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9,
    $10, $11, $12, $13, $14, $15, $16, $17, $18,
    $19, $20, $21, $22, $23, $24,
    $25, $26, $27, $28, $21 > 0 AND $21 >= $13, sqlc.narg(unread_name)
)
RETURNING *;

-- name: SetCombatantInitiative :exec
-- A new roll breaks any tie order decided before (tie_ordered).
-- initiative_counted_as and initiative_counted_by say what a minimum made the d20 count as (NULL and '' when it counted as it came up).
UPDATE combatants
SET initiative = $2, initiative_face = $3, initiative_counted_as = $4, initiative_counted_by = $5, tie_ordered = false
WHERE id = $1;

-- name: SetCombatantOrder :exec
UPDATE combatants
SET order_index = $2, tie_ordered = $3
WHERE id = $1;

-- name: SetCombatantMove :exec
-- A move, or its undo: the square (NULL when the combatant was not on the map),
-- the movement walked (in feet, rounded down, for the shipped web, and in tenths
-- of a foot, which is the truth), the length of the last move on foot (the
-- running start of a jump) and the master's cover mark, which a move clears.
UPDATE combatants
SET grid_col = $2, grid_row = $3, movement_used_ft = $4, movement_used_dft = $5, last_move_dft = $6, cover_mark = $7
WHERE id = $1;

-- name: SetCombatantRun :exec
-- The length of the last run of moves on foot this turn (the running start of a
-- jump): 0 when an action, an attack, a spell or a jump breaks it, or its undo.
UPDATE combatants
SET last_move_dft = $2
WHERE id = $1;

-- name: SetCombatantAttackFigures :exec
-- The damage figures the master chose for the combatant's attacks (#1034), or their undo.
UPDATE combatants
SET attack_figures = $2
WHERE id = $1;

-- name: SetCombatantMountKind :exec
-- Whether the combatant is a willing mount and how it obeys ('', 'controlled' or 'independent'),
-- the master's mark (SetCombatantMount).
UPDATE combatants
SET mount_kind = $2
WHERE id = $1;

-- name: SetCombatantRide :exec
-- A rider mounts or dismounts (SRD 5.1, "Mounting and Dismounting"): the mount it sits on (NULL when it rides
-- nothing), its square, the movement it has used, whether it used its mount or dismount of the move and the master's cover mark
-- (a change of square clears it). The undo writes it back.
UPDATE combatants
SET mounted_on_id = $2, grid_col = $3, grid_row = $4, movement_used_ft = $5, movement_used_dft = $6, mount_move_used = $7, cover_mark = $8
WHERE id = $1;

-- name: SetCombatantJoin :exec
-- A controlled mount takes the initiative of its rider (the total, the d20, the bonus and whether the master ordered the tie) and
-- keeps its own in mount_prior_init, or gives the prior back and clears it (NULL). The undo writes the stored values back.
UPDATE combatants
SET initiative = sqlc.narg(initiative), initiative_face = sqlc.narg(initiative_face), initiative_bonus = sqlc.arg(initiative_bonus),
    tie_ordered = sqlc.arg(tie_ordered), mount_prior_init = sqlc.narg(mount_prior_init)
WHERE id = sqlc.arg(id);

-- name: SetCombatantTotal :exec
-- A correction of the initiative (#1668), a waiting one coming into force, or its undo: the total with what goes with it, the
-- place in the order and what a ridden mount keeps of its own in mount_prior_init.
UPDATE combatants
SET initiative = sqlc.narg(initiative), initiative_face = sqlc.narg(initiative_face), initiative_bonus = sqlc.arg(initiative_bonus),
    tie_ordered = sqlc.arg(tie_ordered), order_index = sqlc.arg(order_index), mount_prior_init = sqlc.narg(mount_prior_init),
    initiative_next = sqlc.narg(initiative_next), initiative_corrected = sqlc.narg(initiative_corrected)
WHERE id = sqlc.arg(id);

-- name: SetCombatantTurnState :exec
-- The part a combatant takes of the running turn: 'acting' (the mount that joins its rider's turn after its own passed) or
-- 'idle' (the mount that gets off and leaves the group); 'commanded' (a commanded creature that joins while its owner's part runs).
UPDATE combatants
SET turn_state = $2
WHERE id = $1;

-- name: RestoreCombatantTurn :exec
-- The undo of a mount or of a passed turn puts back what a turn's start resets (ResetCombatantTurn, bar the initiative's) and the turn state.
UPDATE combatants
SET creature_spent = sqlc.arg(creature_spent), movement_used_ft = sqlc.arg(movement_used_ft), movement_used_dft = sqlc.arg(movement_used_dft),
    last_move_dft = sqlc.arg(last_move_dft), dashed = sqlc.arg(dashed), disengaged = sqlc.arg(disengaged), jump_doubled = sqlc.arg(jump_doubled),
    mount_move_used = sqlc.arg(mount_move_used), action_surged = sqlc.arg(action_surged), spell_cast = sqlc.arg(spell_cast),
    bonus_spell_cast = sqlc.arg(bonus_spell_cast), action_used = sqlc.arg(action_used), bonus_action_used = sqlc.arg(bonus_action_used),
    object_interaction_used = sqlc.arg(object_interaction_used), reaction_used = sqlc.arg(reaction_used), reaction_kind = sqlc.narg(reaction_kind),
    reaction_round = sqlc.narg(reaction_round), attacks_made = sqlc.arg(attacks_made), action_attack_key = sqlc.narg(action_attack_key),
    bonus_attacks_left = sqlc.arg(bonus_attacks_left), ac_bonus = sqlc.arg(ac_bonus), extra_action_used = sqlc.arg(extra_action_used),
    death_save_rolled = sqlc.arg(death_save_rolled), turn_state = sqlc.arg(turn_state), commanded = sqlc.arg(commanded),
    attacked_hostile = sqlc.arg(attacked_hostile), took_damage = sqlc.arg(took_damage), rage_end_pending = sqlc.arg(rage_end_pending)
WHERE id = sqlc.arg(id);

-- name: CarryRiders :exec
-- The rider of a mount goes where the mount is: every mover that changes a square calls it for the mover (carryRider).
UPDATE combatants r
SET cover_mark = CASE WHEN r.grid_col IS DISTINCT FROM m.grid_col OR r.grid_row IS DISTINCT FROM m.grid_row THEN 'none' ELSE r.cover_mark END,
    grid_col = m.grid_col, grid_row = m.grid_row
FROM combatants m
WHERE m.id = $1 AND r.mounted_on_id = m.id;

-- name: SetCombatantSide :exec
-- Whose side the combatant fights on ('party' or 'enemy'), the master's "Aliado".
UPDATE combatants
SET side = $2
WHERE id = $1;

-- name: SetCombatantCoverMark :exec
-- The cover the master marked on the combatant ('none', 'half', 'three_quarters'
-- or 'total').
UPDATE combatants
SET cover_mark = $2
WHERE id = $1;

-- name: SetCombatantHidden :exec
UPDATE combatants
SET hidden = $2
WHERE id = $1;

-- name: SetCombatantLabel :exec
-- The label of a copy and the name of one no player has read (play/copies), written together.
UPDATE combatants
SET label = $2, unread_name = $3
WHERE id = $1;

-- name: ResetCombatantTurn :exec
-- The start of a combatant's own turn (every living member of a joint turn
-- gets it): movement, action, bonus action, dash, reaction and the attacks
-- made come back, the Escudo bonus ends, a death save is due again, and the
-- combatant acts ('acting') in the turn that starts. The legendary actions it
-- spent come back (creature_spent keeps every other key). A creature its owner's
-- bonus action commands is 'commanded' instead, with no order given yet. A
-- corrected initiative has had its turn (initiative_corrected false).
UPDATE combatants
SET creature_spent = creature_spent - 'legendary_actions', movement_used_ft = 0, movement_used_dft = 0, last_move_dft = 0, dashed = false, disengaged = false, jump_doubled = false, mount_move_used = false, action_surged = false, spell_cast = false, bonus_spell_cast = false, action_used = false, bonus_action_used = false, object_interaction_used = false, reaction_used = false, reaction_kind = NULL, reaction_round = NULL,
    attacks_made = 0, action_attack_key = NULL, bonus_attacks_left = 0, ac_bonus = 0, extra_action_used = false, death_save_rolled = false, commanded = false,
    initiative_corrected = CASE WHEN initiative_corrected THEN false ELSE initiative_corrected END,
    turn_state = CASE WHEN acts_on_owner_bonus THEN 'commanded' ELSE 'acting' END
WHERE id = $1;

-- name: JoinCombatantTurn :exec
-- ResetCombatantTurn for a mount that joins its rider's part of the turn: a reaction it spent stays spent (with its record), as it would
-- until its own turn came.
UPDATE combatants
SET creature_spent = creature_spent - 'legendary_actions', movement_used_ft = 0, movement_used_dft = 0, last_move_dft = 0, dashed = false, disengaged = false, jump_doubled = false, mount_move_used = false, action_surged = false, spell_cast = false, bonus_spell_cast = false, action_used = false, bonus_action_used = false, object_interaction_used = false,
    attacks_made = 0, action_attack_key = NULL, bonus_attacks_left = 0, ac_bonus = 0, extra_action_used = false, death_save_rolled = false, turn_state = 'acting'
WHERE id = $1;

-- name: ClearCombatTurns :exec
-- Nobody is on turn: every combatant of the combat goes back to 'idle'. A new
-- turn starts with this and then ResetCombatantTurn for each of its members.
UPDATE combatants
SET turn_state = 'idle', commanded = false
WHERE encounter_id = $1 AND turn_state <> 'idle';

-- name: EndCombatantTurnPart :exec
-- A member of the joint turn ended its part: it acts no more until its group's
-- next turn. So do the commanded creatures of a player's part.
UPDATE combatants
SET turn_state = 'ended'
WHERE combatants.id = $1 OR (combatants.turn_state = 'commanded' AND (combatants.encounter_id, combatants.character_id) IN (
    SELECT o.encounter_id, o.character_id FROM combatants o WHERE o.id = $1 AND o.kind = 'player'));

-- name: SetCombatantCommanded :exec
-- The order to a creature its owner's bonus action commands was given in this turn (or an undo takes it back).
UPDATE combatants SET commanded = $2 WHERE id = $1;

-- name: MarkCombatantDashed :exec
UPDATE combatants
SET dashed = true
WHERE id = $1;

-- name: SetCombatantDisengaged :exec
-- The Disengage action of this turn (true), or its undo (false).
UPDATE combatants
SET disengaged = $2
WHERE id = $1;

-- name: SetCombatantJumpDoubled :exec
-- Step of the Wind was used this turn (true), which doubles the jump distance for the
-- rest of it, or its undo (false).
UPDATE combatants
SET jump_doubled = $2
WHERE id = $1;

-- name: SetCombatantActionSurged :exec
-- Action Surge was used in this turn (true), or its undo (false).
UPDATE combatants
SET action_surged = $2
WHERE id = $1;

-- name: KeepAnsweredWindowsOfLeaver :exec
-- The windows a combatant that leaves had answered stay, with no reactor and closed_reason 'trigger_gone' as the mark that they
-- are not to reopen: what they took off a held roll is read from them. In the same statement, a group whose first open window
-- is the leaver's (that one goes with the combatant, by the foreign key) passes the turn to answer on: the wait of its other
-- open windows starts at left_at (RN-31).
UPDATE reaction_windows AS w SET
    reactor_id = CASE WHEN w.status = 'answered' THEN NULL ELSE w.reactor_id END,
    closed_reason = CASE WHEN w.status = 'answered' THEN 'trigger_gone' ELSE w.closed_reason END,
    created_at = CASE WHEN w.status = 'open' THEN sqlc.arg(left_at)::TIMESTAMPTZ ELSE w.created_at END
WHERE (w.status = 'answered' AND w.reactor_id = sqlc.arg(reactor_id)::UUID)
   OR (w.status = 'open' AND w.reactor_id IS DISTINCT FROM sqlc.arg(reactor_id)::UUID AND w.group_id IN (
       SELECT f.group_id FROM reaction_windows AS f
       WHERE f.reactor_id = sqlc.arg(reactor_id)::UUID AND f.status = 'open' AND NOT EXISTS (
           SELECT 1 FROM reaction_windows AS e
           WHERE e.encounter_id = f.encounter_id AND e.group_id = f.group_id AND e.status = 'open' AND e.seq < f.seq)));

-- name: DeleteCombatant :exec
DELETE FROM combatants
WHERE id = $1;

-- name: SetCombatantBody :exec
-- A character's numbers as a combatant change with its Wild Shape form (MR-037):
-- the beast's speed, fly speed, size and jumps while it lasts, the character's own
-- again when it ends. With no fly speed it is on the ground. airborne follows the new
-- speeds when the form changes or a fly speed is gained; any other change keeps it.
UPDATE combatants
SET speed_ft = sqlc.arg(speed_ft), speed_fly_ft = sqlc.arg(speed_fly_ft), size = sqlc.arg(size),
    jump_long_dft = sqlc.arg(jump_long_dft), jump_high_dft = sqlc.arg(jump_high_dft),
    jump_long_bonus_dft = sqlc.arg(jump_long_bonus_dft),
    speed_swim_ft = sqlc.arg(speed_swim_ft), speed_climb_ft = sqlc.arg(speed_climb_ft), speed_burrow_ft = sqlc.arg(speed_burrow_ft),
    hovers = sqlc.arg(hovers),
    airborne = CASE
        WHEN sqlc.arg(speed_fly_ft)::INT4 <= 0 THEN false
        WHEN sqlc.arg(form_changed)::BOOL OR speed_fly_ft <= 0 THEN sqlc.arg(speed_fly_ft)::INT4 >= sqlc.arg(speed_ft)::INT4
        ELSE airborne END
WHERE id = sqlc.arg(id);

-- name: SetCombatantBodyOfCharacter :exec
-- SetCombatantBody for a player's character, found by the character, in the session's
-- combat that is not ended: the form ended where only the vitals were at hand (the
-- druid fell to 0 hit points). airborne follows the speeds it goes back to.
UPDATE combatants
SET speed_ft = sqlc.arg(speed_ft), speed_fly_ft = sqlc.arg(speed_fly_ft), size = sqlc.arg(size),
    jump_long_dft = sqlc.arg(jump_long_dft), jump_high_dft = sqlc.arg(jump_high_dft),
    jump_long_bonus_dft = sqlc.arg(jump_long_bonus_dft),
    speed_swim_ft = sqlc.arg(speed_swim_ft), speed_climb_ft = sqlc.arg(speed_climb_ft), speed_burrow_ft = sqlc.arg(speed_burrow_ft),
    hovers = sqlc.arg(hovers), airborne = sqlc.arg(speed_fly_ft)::INT4 > 0 AND sqlc.arg(speed_fly_ft)::INT4 >= sqlc.arg(speed_ft)::INT4
WHERE character_id = sqlc.arg(character_id) AND kind = 'player'
  AND encounter_id IN (SELECT e.id FROM encounters AS e WHERE e.game_session_id = sqlc.arg(game_session_id) AND e.status <> 'ended');

-- name: SetCombatantAirborne :exec
-- The undo of a move or of a change of form puts the combatant back in the air, or on the ground: never in the air
-- with no fly speed, which it may have lost since.
UPDATE combatants
SET airborne = $2 AND speed_fly_ft > 0
WHERE id = $1;

-- name: LandRiders :exec
-- The rider of a mount that is about to lose it stands as the mount stands: in the air when the mount is and it has a fly
-- speed of its own. Only getting off writes it, so it runs before the link goes.
UPDATE combatants r
SET airborne = m.airborne AND r.speed_fly_ft > 0
FROM combatants m
WHERE m.id = $1 AND r.mounted_on_id = m.id;

-- name: SetCombatantHitPoints :exec
-- An NPC's hit points, temporary hit points and defeated flag (damage, healing,
-- the master's hand, an undo). When the combatant becomes defeated, the round and the
-- place in the order it died at are kept (Revivify counts its minute from them); when it
-- stops being, they and the master's switch go.
UPDATE combatants
SET hp_current = sqlc.arg(hp_current), hp_temp = sqlc.arg(hp_temp), defeated = sqlc.arg(defeated)::BOOL,
    death_round = CASE
        WHEN sqlc.arg(defeated)::BOOL AND NOT defeated THEN (SELECT e.round FROM encounters AS e WHERE e.id = combatants.encounter_id)
        WHEN NOT sqlc.arg(defeated)::BOOL THEN NULL ELSE death_round END,
    death_order_index = CASE
        WHEN sqlc.arg(defeated)::BOOL AND NOT defeated THEN (
            SELECT cur.order_index FROM combatants AS cur JOIN encounters AS e ON e.current_combatant_id = cur.id
            WHERE e.id = combatants.encounter_id)
        WHEN NOT sqlc.arg(defeated)::BOOL THEN NULL ELSE death_order_index END,
    revivify_blocked = CASE WHEN sqlc.arg(defeated)::BOOL THEN revivify_blocked ELSE false END
WHERE combatants.id = sqlc.arg(id);

-- name: SetCombatantHitPointsMax :exec
-- An NPC's or a creature's maximum hit points and the part of them Aid (Ajuda)
-- added (hp_max includes it), when the spell raises them, the master ends it, or
-- an undo puts them back.
UPDATE combatants
SET hp_max = $2, hp_max_bonus = $3
WHERE id = $1;

-- name: SetCombatantEconomy :exec
-- The turn's economy as an action, or its undo, leaves it. A reaction that is not
-- spent has no record; one that stays spent keeps its record.
UPDATE combatants
SET action_used = $2, bonus_action_used = $3, reaction_used = $4, dashed = $5,
    reaction_kind = CASE WHEN $4 THEN reaction_kind END,
    reaction_round = CASE WHEN $4 THEN reaction_round END
WHERE id = $1;

-- name: SetCombatantObjectInteractionUsed :exec
-- The turn's free object interaction (a weapon drawn or stowed) is spent; ResetCombatantTurn gives it back.
UPDATE combatants SET object_interaction_used = $2 WHERE id = $1;

-- name: SetCombatantReactionSpent :exec
-- Which reaction the combatant spent and in which round (after SetCombatantEconomy
-- marked it used).
UPDATE combatants
SET reaction_kind = $2, reaction_round = $3
WHERE id = $1;

-- name: SetCombatantSpellsCast :exec
-- Which kinds of spell the combatant cast this turn (the bonus action spell
-- limit), or the cast's undo.
UPDATE combatants
SET spell_cast = $2, bonus_spell_cast = $3
WHERE id = $1;

-- name: SetCombatantAttacksMade :exec
-- The attacks the Attack action made this turn (Extra Attack), or its undo.
UPDATE combatants
SET attacks_made = $2
WHERE id = $1;

-- name: SetCombatantAttackState :exec
-- The attack of the action this turn and the Flurry of Blows strikes left, or
-- their undo.
UPDATE combatants
SET action_attack_key = $2, bonus_attacks_left = $3
WHERE id = $1;

-- name: SetCombatantAcBonus :exec
-- Escudo's +5 until the start of the combatant's next turn, or its undo.
UPDATE combatants
SET ac_bonus = $2
WHERE id = $1;

-- name: SetCombatantConcentrationNameSeen :exec
-- The master's choice of who reads the name of its concentration, or NULL for none: the name is read when the combatant
-- is on the party's side and its concentration holds no effect the master hid (RN-22).
UPDATE combatants
SET concentration_name_seen = $2
WHERE id = $1;

-- name: SetCombatantConcentration :exec
-- The spell the combatant concentrates on, or NULL when it stops (RN-22).
UPDATE combatants
SET concentration_spell = $2
WHERE id = $1;

-- name: SetCombatantConditions :exec
-- The condition labels the master marked (RN-22).
UPDATE combatants
SET conditions = $2, own_conditions = $3
WHERE id = $1;

-- name: SetCombatantInspirationDie :exec
-- The Bardic Inspiration die a combatant holds: its size, the bard's combatant and
-- the round it runs out in; all NULL for no die (the die was used, ran out or the
-- giving was undone).
UPDATE combatants
SET inspiration_sides = sqlc.narg(sides), inspiration_from = sqlc.narg(from_id), inspiration_expires_round = sqlc.narg(expires_round)
WHERE id = sqlc.arg(id);

-- name: SetCombatantDeathSaves :exec
-- The death save counts, whether the turn's save was rolled, and whether the
-- combatant is out of the fight (a death the master confirmed), or their undo.
UPDATE combatants
SET death_successes = sqlc.arg(death_successes), death_failures = sqlc.arg(death_failures), death_save_rolled = sqlc.arg(death_save_rolled),
    defeated = sqlc.arg(defeated)::BOOL,
    death_round = CASE
        WHEN sqlc.arg(defeated)::BOOL AND NOT defeated THEN (SELECT e.round FROM encounters AS e WHERE e.id = combatants.encounter_id)
        WHEN NOT sqlc.arg(defeated)::BOOL THEN NULL ELSE death_round END,
    death_order_index = CASE
        WHEN sqlc.arg(defeated)::BOOL AND NOT defeated THEN (
            SELECT cur.order_index FROM combatants AS cur JOIN encounters AS e ON e.current_combatant_id = cur.id
            WHERE e.id = combatants.encounter_id)
        WHEN NOT sqlc.arg(defeated)::BOOL THEN NULL ELSE death_order_index END,
    revivify_blocked = CASE WHEN sqlc.arg(defeated)::BOOL THEN revivify_blocked ELSE false END
WHERE combatants.id = sqlc.arg(id);

-- name: ReviveCombatant :exec
-- A dead combatant lives again (the master's Reviver, Revivify): back in the fight where it
-- was in the order, no death save counted, and out of the running turn, so it acts on its
-- next turn. An NPC's hit points are set by SetCombatantHitPoints.
UPDATE combatants
SET defeated = false, death_successes = 0, death_failures = 0, death_save_rolled = false,
    turn_state = 'idle', death_round = NULL, death_order_index = NULL, revivify_blocked = false
WHERE id = sqlc.arg(id);

-- name: SetCombatantRevivifyBlocked :exec
-- The master's switch "Revivificar não funciona nesta morte", for a dead combatant.
UPDATE combatants
SET revivify_blocked = sqlc.arg(blocked)
WHERE id = sqlc.arg(id) AND defeated;

-- name: CopyDeathSavesToCombatant :exec
-- Gives the character's combatant in the session's combat that is not ended the
-- counts its vitals keep, after a change that leaves 0 hit points or falls there
-- (RN-03). An ended combat keeps its counts for the summary.
UPDATE combatants
SET death_successes = sqlc.arg(death_successes), death_failures = sqlc.arg(death_failures)
WHERE character_id = sqlc.arg(character_id)
  AND kind = 'player'
  AND encounter_id IN (SELECT id FROM encounters WHERE game_session_id = sqlc.arg(game_session_id) AND status <> 'ended');

-- name: MarkDeathSaveRolledOnTurn :exec
-- A character that drops to 0 hit points during its own turn owes no death save
-- until its next turn starts (SRD 5.1: the save is rolled at the start of the
-- turn), so this turn's save counts as done. Only a combatant who acts in the
-- turn, in the session's active combat.
UPDATE combatants
SET death_save_rolled = true
WHERE character_id = sqlc.arg(character_id)
  AND kind = 'player'
  AND turn_state = 'acting'
  AND encounter_id IN (
      SELECT id FROM encounters
      WHERE game_session_id = sqlc.arg(game_session_id) AND status = 'active'
  );

-- Pending damage (MR-012, MR-014): the damage of an attack that hit. Every write
-- below runs after the caller locked the open session's row.

-- name: InsertPendingDamage :one
-- A hit's damage waits for its roll, or, for a hit on a player's character that
-- may cast Escudo, for the target's reaction (attack_total is then kept for the
-- new comparison). A spell's damages carry their cast_id, and may be a heal or
-- a half damage. critical_max is what a critical hit adds without rolling (the
-- table's rule "máximo mais uma rolagem", RN-24). extra_dice are the weapon
-- dice a feature adds to a critical hit (Brutal Critical, Savage Attacks), always
-- rolled; savage_dice says how many of them are the Savage Attacks'.
INSERT INTO pending_damages (
    encounter_id, attacker_id, target_id, attack_key, status, critical,
    dice_count, dice_sides, dice_bonus, damage_type, created_at,
    cast_id, healing, half, attack_total, attack_armor_class, critical_max, critical_max_rule, extra_dice, savage_dice, figure
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
RETURNING *;

-- name: GetPendingDamage :one
-- A pending damage by its ID, if it is in the combat.
SELECT * FROM pending_damages
WHERE encounter_id = $1 AND id = $2;

-- name: ListOpenPendingDamages :many
-- What still waits for a reaction, to be rolled (or to have its group sum rolled) or applied in
-- the combat, oldest first.
SELECT * FROM pending_damages
WHERE encounter_id = $1 AND status IN ('awaiting_reaction', 'awaiting_roll', 'awaiting_group_sum', 'rolled')
ORDER BY created_at, id;

-- name: CastDieTaken :one
-- Says the die of a casting is taken: another pending damage of the combat that lists it (its parts hold the mark, JSONB
-- containment) rolled it, or a roll a reaction window holds did.
SELECT (EXISTS (
    SELECT 1 FROM pending_damages d
    WHERE d.encounter_id = sqlc.arg(encounter_id) AND d.id <> sqlc.arg(pending_id)
      AND d.parts @> sqlc.arg(mark)::JSONB AND d.part_rolls @> sqlc.arg(rolled)::JSONB
) OR EXISTS (
    SELECT 1 FROM reaction_holds h
    WHERE h.encounter_id = sqlc.arg(encounter_id) AND h.state = 'held' AND h.data @> sqlc.arg(held)::JSONB
))::BOOLEAN AS taken;

-- name: ListCastPendingDamages :many
-- The pending damages of one spell cast, oldest first.
SELECT * FROM pending_damages
WHERE encounter_id = $1 AND cast_id = $2
ORDER BY created_at, id;

-- name: SetPendingDamageRolled :one
-- The roll of a pending damage: 'rolled' for a player's character (waits for
-- the master), 'applied' for an NPC. amount is what lands, roll_total the roll
-- before a half damage halves it. counted_dice are the dice a table minimum raised.
UPDATE pending_damages
SET status = $2, faces = $3, physical = $4, amount = $5, resolved_at = $6, roll_total = $7, counted_dice = $8,
    awaited_damage_type_key = ''
WHERE id = $1
RETURNING *;

-- name: SetPendingDamageTaken :exec
-- What a damage that landed cost its target after temporary hit points.
UPDATE pending_damages
SET taken = $2
WHERE id = $1;

-- name: SetPendingDamageStatus :one
-- Applied or discarded by the master, a reaction's answer, or back to where it
-- was (an undo).
UPDATE pending_damages
SET status = $2, resolved_at = $3
WHERE id = $1
RETURNING *;

-- name: SetPendingDamageApplied :one
-- Applied by the master, with the amount when it is not the rolled one.
UPDATE pending_damages
SET status = 'applied', resolved_at = $2, applied_amount = $3
WHERE id = $1
RETURNING *;

-- name: ClearPendingDamageApplied :one
-- An undo of an applied damage: back to waiting for the master.
UPDATE pending_damages
SET status = 'rolled', resolved_at = NULL, applied_amount = NULL, taken = NULL
WHERE id = $1
RETURNING *;

-- name: ClearPendingDamageRoll :one
-- An undo of the damage roll: it waits to be rolled again. A roll with no parts of its
-- own leaves `parts` as the hit left it (SetPendingDamageDetail); one made before that
-- wrote a JSON null over the empty list, which goes back to the empty list here.
UPDATE pending_damages
SET status = 'awaiting_roll', faces = '{}', physical = false, amount = NULL, resolved_at = NULL, roll_total = NULL, taken = NULL,
    counted_dice = '[]', part_rolls = '[]', steps = '[]', after_steps = NULL, landed_before = NULL,
    awaited_damage_type_key = '',
    parts = COALESCE(NULLIF(parts, 'null'::JSONB), '[]'::JSONB)
WHERE id = $1
RETURNING *;

-- name: SetPendingDamageGroupSum :one
-- The master took a part out of a group of parts that share a damage type, and the damage waits for the sum of that
-- damage type alone: the parts as they are now (with the one taken out marked) and what the other damage types rolled.
-- Run after the damage was taken back (ClearPendingDamageRoll), which left nothing else on the row.
UPDATE pending_damages
SET status = 'awaiting_group_sum', awaited_damage_type_key = $2, parts = $3, part_rolls = $4
WHERE id = $1
RETURNING *;

-- name: DeletePendingDamage :exec
DELETE FROM pending_damages
WHERE id = $1;

-- The combat log and the undo read the session's events (ADR-0007).

-- name: ListEncounterEvents :many
-- A combat's latest events, newest first: when a combat is longer than the
-- limit, it is the oldest lines that fall off the log, never the newest (or the
-- one an undo would take back). The caller reverses them.
SELECT id, seq, kind, actor_user_id, payload, created_at FROM session_events
WHERE encounter_id = $1
ORDER BY seq DESC
LIMIT $2;

-- name: ListCombatantRemovals :many
-- A combat's removals that no undo took back, oldest first (session_events_left_idx).
SELECT e.id, e.payload FROM session_events e
WHERE e.encounter_id = $1 AND e.kind = 'combatant_removed'
  AND NOT EXISTS (
    SELECT 1 FROM session_events u
    WHERE u.encounter_id = $1 AND u.kind = 'action_undone' AND u.payload->>'undone_id' = e.id::TEXT)
ORDER BY e.seq;

-- name: ListBesideEvents :many
-- What a combat's events say of who stands beside whom, oldest first (play/beside). Only these fields, never the
-- payload: the events of the kinds that can say something and say it, the turns passed and the events that take others back.
SELECT id, kind, (payload->'beside')::JSONB AS beside, COALESCE(payload->>'undone_id', '')::TEXT AS undone,
       (payload->'undone_also')::JSONB AS undone_also
FROM session_events
WHERE encounter_id = $1
  AND (kind IN ('turn_ended', 'action_undone', 'damage_part_removed')
       OR (kind = ANY(sqlc.arg(kinds)::TEXT[]) AND payload->'beside' IS NOT NULL))
ORDER BY seq;

-- name: ListLateRolls :many
-- The initiatives rolled in a running combat that no undo took back, newest first (session_events_encounter_id_seq_idx).
-- One that started a turn keeps only "came".
SELECT e.payload FROM session_events e
WHERE e.encounter_id = sqlc.arg(encounter_id) AND e.kind = 'initiative_submitted'
  AND (e.payload->'late_roll' IS NOT NULL OR e.payload->'came' IS NOT NULL)
  AND NOT EXISTS (
    SELECT 1 FROM session_events u
    WHERE u.encounter_id = sqlc.arg(encounter_id) AND u.kind = 'action_undone' AND u.payload->>'undone_id' = e.id::TEXT)
ORDER BY e.seq DESC
LIMIT 100;

-- name: GetOfferRulesEvent :one
-- The event of an offer by hand that went past a rule (`rules_passed`), for the attack that answers it.
SELECT payload FROM session_events
WHERE encounter_id = $1 AND kind = 'opportunity_offered'
  AND payload->>'offer_id' = sqlc.arg(offer_id)::TEXT
  AND payload->'rules_passed' IS NOT NULL;

-- name: ListRecentSessionEvents :many
-- The session's latest events, newest first (the undo looks for the last action). The drop of a held roll is left out: it
-- is no action of anybody's, and no walk over these rows may stop on it.
SELECT id, seq, kind, encounter_id, payload, idempotency_key, character_id FROM session_events
WHERE game_session_id = $1 AND kind <> 'held_roll_dropped'
ORDER BY seq DESC
LIMIT $2;

-- The RP scene open in the session (MR-015, D7). The caller holds the
-- session's row lock (GetOpenGameSessionForUpdate) for the writes.

-- name: SetOpenScene :one
UPDATE game_sessions
SET open_scene_point_id = sqlc.narg(open_scene_point_id)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: SetOpenSceneEveryone :one
-- Whether the open scene is open to the whole table (true) or to the players of
-- game_session_scene_players only (MR-015, RN-10).
UPDATE game_sessions
SET open_scene_everyone = sqlc.arg(open_scene_everyone)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: PlayerReadsScene :one
-- Whether the player reads the scene open in the session: none is open, or it is
-- open to everyone, or to them (RN-10). The stage of the scene follows.
SELECT (gs.open_scene_point_id IS NULL OR gs.open_scene_everyone OR EXISTS (
    SELECT 1 FROM game_session_scene_players AS p
    WHERE p.game_session_id = gs.id AND p.user_id = sqlc.arg(user_id)::UUID
))::BOOL AS reads
FROM game_sessions AS gs
WHERE gs.id = sqlc.arg(session_id);

-- name: ListScenePlayers :many
-- The players the open scene is open to, when it is not open to everyone, and whether each joined by themselves.
SELECT user_id, joined_by_self FROM game_session_scene_players
WHERE game_session_id = $1
ORDER BY user_id;

-- name: InsertScenePlayer :exec
INSERT INTO game_session_scene_players (game_session_id, user_id, joined_by_self)
VALUES ($1, $2, $3)
ON CONFLICT (game_session_id, user_id) DO NOTHING;

-- name: SetScenePlayersMayJoin :one
UPDATE game_sessions SET scene_players_may_join = sqlc.arg(scene_players_may_join) WHERE id = sqlc.arg(id)
RETURNING *;

-- name: ClearScenePlayers :exec
DELETE FROM game_session_scene_players WHERE game_session_id = $1;

-- name: SetShownImageAudienceKind :exec
-- The kind of the shown image's audience: 'table', 'scene' or 'chosen' (MR-028).
UPDATE game_sessions SET shown_image_audience = sqlc.arg(shown_image_audience) WHERE id = sqlc.arg(id);

-- name: ListImageViewers :many
-- The players of a shown image whose audience is 'chosen'.
SELECT user_id FROM game_session_image_viewers
WHERE game_session_id = $1
ORDER BY user_id;

-- name: InsertImageViewer :exec
INSERT INTO game_session_image_viewers (game_session_id, user_id)
VALUES ($1, $2)
ON CONFLICT (game_session_id, user_id) DO NOTHING;

-- name: ClearImageViewers :exec
DELETE FROM game_session_image_viewers WHERE game_session_id = $1;

-- name: ShownImageSeenBy :one
-- Whether the player sees the image the campaign's open session shows now: it is
-- the shown image and the player is in its audience (RN-10). 'scene' is the
-- players of the scene open to only some players. The image route asks it for a
-- player on every request.
SELECT EXISTS (
    SELECT 1 FROM game_sessions AS gs
    WHERE gs.campaign_id = sqlc.arg(campaign_id) AND gs.ended_at IS NULL AND gs.shown_image_id = sqlc.arg(image_id)::UUID
      AND (
          gs.shown_image_audience = 'table'
          OR (gs.shown_image_audience = 'scene' AND EXISTS (
              SELECT 1 FROM game_session_scene_players AS p WHERE p.game_session_id = gs.id AND p.user_id = sqlc.arg(user_id)::UUID))
          OR (gs.shown_image_audience = 'chosen' AND EXISTS (
              SELECT 1 FROM game_session_image_viewers AS v WHERE v.game_session_id = gs.id AND v.user_id = sqlc.arg(user_id)::UUID))
      )
)::BOOL AS seen;

-- name: GetOpenSceneEvent :one
-- The event that opened the scene now open: the session's latest scene_opened.
-- Rolls after it belong to this opening; closing and opening again starts a new
-- one, so the players may roll again (question 55).
SELECT id, seq, created_at FROM session_events
WHERE game_session_id = $1 AND kind = 'scene_opened'
ORDER BY seq DESC
LIMIT 1;

-- name: ListSceneRollEvents :many
-- The scene checks rolled since the opening (seq), newest first.
SELECT id, seq, character_id, payload, created_at FROM session_events
WHERE game_session_id = $1 AND kind = 'scene_check_rolled' AND seq > $2
ORDER BY seq DESC;

-- name: CountSceneRolls :many
-- How many scene checks each character rolled at each action since the
-- opening (seq): what the attempts left are counted from, without reading the
-- rows.
SELECT character_id, COALESCE(payload->>'action_id', '')::TEXT AS action_id, count(*)::INT8 AS rolls
FROM session_events
WHERE game_session_id = $1 AND kind = 'scene_check_rolled' AND seq > $2
GROUP BY character_id, 2
ORDER BY character_id, action_id;

-- name: ListSceneAttemptGrantEvents :many
-- The attempts the master granted since the opening (seq): which character, at
-- which action (the payload's action_id), in the order they were granted.
SELECT character_id, payload FROM session_events
WHERE game_session_id = $1 AND kind = 'scene_attempt_granted' AND seq > $2
ORDER BY seq;

-- name: GetOpenScenePoint :one
-- The map point of the scene open in the campaign's open session (NULL when
-- none). No row: no open session.
SELECT open_scene_point_id FROM game_sessions
WHERE campaign_id = $1 AND ended_at IS NULL;

-- The stage (MR-031): the NPCs "em cena" in the open scene. Every write below
-- runs after the caller locked the open session's row.

-- name: ListStage :many
-- The session's stage, in the order the NPCs came in.
SELECT * FROM stage_npcs
WHERE game_session_id = $1
ORDER BY position, id;

-- name: ListShownStage :many
-- The NPCs of the stage the players see, in the order they came in: a hidden NPC is the master's alone
-- (RN-10). Everything a player, the casts and the portraits read of the stage goes through this one.
SELECT * FROM stage_npcs
WHERE game_session_id = $1 AND NOT hidden
ORDER BY position, id;

-- name: InsertStageNPC :one
-- An NPC comes in after the ones already there: the highest position plus one. It comes in hidden from
-- the players when the master said so.
INSERT INTO stage_npcs (game_session_id, character_id, position, hidden, created_at)
VALUES (
    sqlc.arg(game_session_id), sqlc.arg(character_id),
    (SELECT COALESCE(max(position) + 1, 0)::INT4 FROM stage_npcs WHERE game_session_id = sqlc.arg(game_session_id)),
    sqlc.arg(hidden), sqlc.arg(created_at)
)
RETURNING *;

-- name: DeleteStageNPC :one
-- Takes the NPC off the stage and says whether the players saw it. No row: it was not there.
DELETE FROM stage_npcs
WHERE game_session_id = $1 AND character_id = $2
RETURNING hidden;

-- name: ClearStage :execrows
-- The scene closed or changed: nobody is on the stage.
DELETE FROM stage_npcs
WHERE game_session_id = $1;

-- name: ClearStageSpeakers :exec
UPDATE stage_npcs SET speaking = false
WHERE game_session_id = $1 AND speaking;

-- name: SetStageSpeaker :execrows
-- The NPC speaks, and a hidden one is shown by it: giving the floor is showing.
UPDATE stage_npcs SET speaking = true, hidden = false
WHERE game_session_id = $1 AND character_id = $2;

-- name: SetStageNPCHidden :execrows
-- Hides or shows the NPC to the players. A hidden NPC does not speak.
UPDATE stage_npcs SET hidden = sqlc.arg(hidden), speaking = speaking AND NOT sqlc.arg(hidden)::BOOL
WHERE game_session_id = sqlc.arg(game_session_id) AND character_id = sqlc.arg(character_id);

-- name: ListEncounterCombatEvents :many
-- The events that count in the combat highlights (MR-032), oldest first, with
-- the undos that may take them back (and the take-out of a part of a group, which takes the damage's roll back), and
-- the removals, which keep who left.
SELECT id, kind, payload FROM session_events
WHERE encounter_id = $1
  AND kind IN ('attack_rolled', 'damage_rolled', 'damage_applied', 'spell_cast', 'action_taken', 'action_undone', 'damage_part_removed',
    'reaction_answered', 'reaction_used', 'spell_zone_triggered', 'lasting_effect_triggered', 'legendary_save_answered',
    'combatant_removed')
ORDER BY seq
LIMIT 20000;

-- The session summary (MR-032): what happened in an ended session.

-- name: GetGameSessionInCampaign :one
-- One session of the campaign, ended or not (a session of another campaign
-- matches no row).
SELECT * FROM game_sessions
WHERE campaign_id = $1 AND id = $2;

-- name: ListSessionCombats :many
-- The combats that began in the session, oldest first. A combat that never
-- left setup (the session ended first) has no started_at and is not a combat
-- that happened.
SELECT * FROM encounters
WHERE game_session_id = $1 AND started_at IS NOT NULL
ORDER BY created_at, id;

-- name: CountSessionScenesOpened :one
-- The scenes the master opened in the session.
SELECT count(*)::INT8 FROM session_events
WHERE game_session_id = $1 AND kind = 'scene_opened';

-- name: TallySessionSceneChecks :many
-- The checks rolled outside combat, per character: tried and passed, counting
-- only a roll the players could see the DC of, on an action that had one
-- (RN-20). A roll made in a scene open to only some players carries their
-- accounts (payload audience) and counts for them and for the master only
-- (RN-10). Done in SQL, so a session with any number of rolls costs one row
-- per character.
SELECT character_id,
       count(*)::INT8 AS tried,
       (count(*) FILTER (WHERE payload->>'passed' = 'true'))::INT8 AS passed
FROM session_events
WHERE game_session_id = sqlc.arg(game_session_id) AND kind = 'scene_check_rolled'
  AND character_id IS NOT NULL
  AND payload->>'dc_shown' = 'true' AND payload ? 'passed'
  AND (sqlc.arg(master)::BOOL OR NOT (payload ? 'audience') OR (payload->'audience') ? sqlc.arg(user_id)::TEXT)
GROUP BY character_id
ORDER BY character_id;

-- Progression (MR-016): what the XP awards read from the combats and the log.

-- name: GetCampaignEncounterXP :one
-- A combat of the campaign (never another campaign's) with the XP its defeated
-- NPC combatants give. No row: no such combat in the campaign.
SELECT e.name, e.status,
       COALESCE(SUM(c.xp_value) FILTER (WHERE c.kind = 'npc' AND c.defeated), 0)::INT8 AS xp
FROM encounters AS e
JOIN game_sessions AS gs ON gs.id = e.game_session_id
LEFT JOIN combatants AS c ON c.encounter_id = e.id
WHERE gs.campaign_id = sqlc.arg(campaign_id)::UUID AND e.id = sqlc.arg(id)
GROUP BY e.id, e.name, e.status;

-- name: ListCampaignEncounterNames :many
-- The names of the given combats of the campaign.
SELECT e.id, e.name FROM encounters AS e
JOIN game_sessions AS gs ON gs.id = e.game_session_id
WHERE gs.campaign_id = sqlc.arg(campaign_id)::UUID AND e.id = ANY(sqlc.arg(ids)::UUID[])
ORDER BY e.id;

-- The character's creatures in a combat (MR-037). A creature is a
-- combatant of kind 'creature': character_id is its owner's.

-- name: InsertCreatureCombatant :one
-- A creature joins a combat. It has no initiative until its group rolls one,
-- and no square until somebody places it; its hit points come from the
-- creature. A steed of Find Steed joins as a controlled mount (mount_kind), any other creature as no mount.
INSERT INTO combatants (
    encounter_id, character_id, user_id, label, kind, hidden, initiative, initiative_bonus, initiative_face,
    order_index, grid_col, grid_row, speed_ft, hp_current, hp_max, hp_temp, created_at,
    creature_id, monster_key, summon_attack, summon_group_id,
    side, size, speed_fly_ft, jump_long_dft, jump_high_dft,
    speed_swim_ft, speed_climb_ft, speed_burrow_ft, mount_kind, hovers, airborne, acts_on_owner_bonus, command_range_ft, stays_pt
) VALUES (
    $1, $2, $3, $4, 'creature', false, $5, $6, $7,
    $8, $9, $10, $11, $12, $13, 0, $14,
    $15, $16, $17, $18,
    'party', $19, $20, $21, $22,
    $23, $24, $25, $26, $27, $20 > 0 AND $20 >= $11, $28, $29, $30
)
RETURNING *;

-- name: SetGroupInitiative :exec
-- The roll of a group of creatures that came from one casting: every member of
-- the group in the combat takes the same total, face and bonus, so they take a
-- joint turn. A new roll breaks any tie order decided before.
UPDATE combatants
SET initiative = sqlc.arg(initiative), initiative_face = sqlc.arg(initiative_face),
    initiative_counted_as = sqlc.arg(initiative_counted_as), initiative_counted_by = sqlc.arg(initiative_counted_by),
    initiative_bonus = sqlc.arg(initiative_bonus), tie_ordered = false
WHERE encounter_id = sqlc.arg(encounter_id) AND summon_group_id = sqlc.arg(summon_group_id)::UUID;

-- name: GetEncounterByID :one
-- A combat by its ID alone (the creatures' host publishes the change of the
-- combat a dismissed creature left).
SELECT * FROM encounters WHERE id = $1;

-- name: GetEncounterCampaignID :one
-- The campaign a combat is in: a reader of the combat's states that has the combat's ID alone (the auras of a feature
-- need the bearer's hit points, which a campaign holds).
SELECT g.campaign_id FROM encounters e JOIN game_sessions g ON g.id = e.game_session_id WHERE e.id = $1;

-- name: ListCreatureCombatants :many
-- The creatures in a combat, in turn order: what the combat writes back to
-- their owners' lists and what it keeps in step with them.
SELECT * FROM combatants
WHERE encounter_id = $1 AND kind = 'creature' AND NOT dismissed
ORDER BY order_index, created_at, id;

-- name: ListOpenCombatantsOfCreatures :many
-- The combatants of these creatures in the campaign's combat that is not ended
-- (a session has at most one).
SELECT cb.* FROM combatants AS cb
JOIN encounters AS e ON e.id = cb.encounter_id
JOIN game_sessions AS gs ON gs.id = e.game_session_id
WHERE gs.campaign_id = sqlc.arg(campaign_id)::UUID
  AND e.status <> 'ended'
  AND NOT cb.dismissed
  AND cb.creature_id = ANY(sqlc.arg(creature_ids)::UUID[])
ORDER BY cb.order_index, cb.created_at, cb.id;

-- name: SetCreatureCombatantsDismissed :many
-- Hides (or brings back) the combatants of the creatures in the combat. A
-- dismissed one is out of the turn, and stays out when it comes back, unless
-- the undo gave it its turn first. Returns their IDs.
WITH changed AS (
    UPDATE combatants
    SET dismissed = sqlc.arg(dismissed), turn_state = CASE WHEN sqlc.arg(dismissed) THEN 'idle' ELSE turn_state END
    WHERE encounter_id = sqlc.arg(encounter_id) AND creature_id = ANY(sqlc.arg(creature_ids)::UUID[])
    RETURNING id
)
SELECT id FROM changed ORDER BY id;

-- name: SetCreatureCombatantLabel :many
-- A creature's new name on its combatant, in the combat that is not ended.
-- Returns the combats, by ID.
WITH changed AS (
    UPDATE combatants
    SET label = sqlc.arg(label)
    WHERE creature_id = sqlc.arg(creature_id)::UUID
      AND encounter_id IN (
          SELECT e.id FROM encounters AS e
          JOIN game_sessions AS gs ON gs.id = e.game_session_id
          WHERE gs.campaign_id = sqlc.arg(campaign_id)::UUID AND e.status <> 'ended'
      )
    RETURNING encounter_id
)
SELECT encounter_id FROM changed ORDER BY encounter_id;

-- Trap damage (MR-035, D5): the server rolls it when the trap fires.

-- name: InsertTrapPendingDamage :one
-- A trap's damage in a combat: no attacker, rolled already. 'rolled' for a
-- player's character (waits for the master), 'applied' for an NPC or a creature
-- (the caller put it on the combatant). amount is what lands, roll_total the roll
-- before a half damage halves it.
INSERT INTO pending_damages (
    encounter_id, attacker_id, target_id, attack_key, status, critical,
    dice_count, dice_sides, dice_bonus, damage_type, faces, amount, roll_total, half,
    created_at, resolved_at, trap_point_id, critical_max, critical_max_rule
) VALUES (
    $1, NULL, $2, 'trap', $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, sqlc.narg(resolved_at), $14, $15, $16
)
RETURNING *;

-- name: ListOpenTrapPendingDamages :many
-- The trap damages of the session's combats that wait for the master, oldest
-- first. A combat that ended takes its open damage with it: nothing can be applied
-- there anymore.
SELECT p.* FROM pending_damages AS p
JOIN encounters AS e ON e.id = p.encounter_id
WHERE e.game_session_id = $1 AND e.status <> 'ended' AND p.trap_point_id IS NOT NULL AND p.status = 'rolled'
ORDER BY p.created_at, p.id;

-- name: InsertTrapDamage :one
-- A trap's damage to a player's character outside a combat.
INSERT INTO trap_damages (
    game_session_id, trap_point_id, fire_id, character_id, status, critical,
    dice_count, dice_sides, dice_bonus, damage_type, faces, roll_total, half, amount, created_at, critical_max
) VALUES ($1, $2, $3, $4, 'rolled', $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
RETURNING *;

-- name: ListCampaignTrapDamages :many
-- The campaign's trap damages that wait for the master, outside a combat, from any
-- session (they outlive it), with the session's number and start.
SELECT d.*, g.session_number, g.started_at AS session_started_at FROM trap_damages AS d
JOIN game_sessions AS g ON g.id = d.game_session_id
WHERE g.campaign_id = $1 AND d.status = 'rolled'
ORDER BY d.created_at, d.id;

-- name: GetCampaignTrapDamageForUpdate :one
-- One trap damage of the campaign, locked, with its session's number and start.
SELECT d.*, g.session_number, g.started_at AS session_started_at FROM trap_damages AS d
JOIN game_sessions AS g ON g.id = d.game_session_id
WHERE g.campaign_id = $1 AND d.id = $2
FOR UPDATE OF d;

-- name: ListOpenTrapPendingDamagesOfEncounter :many
-- The trap damages a combat still holds for the master: what its end turns into
-- trap_damages rows.
SELECT * FROM pending_damages
WHERE encounter_id = $1 AND trap_point_id IS NOT NULL AND status = 'rolled'
ORDER BY created_at, id;

-- name: ListTrapEventsOfSession :many
-- The trap firings, searches and passive notices of a session outside a combat, newest first,
-- at most 500: a long session keeps the latest ones, and the caller puts them back in order.
-- (A notice has no combat even in one: the maps module writes it after the move.)
SELECT id, kind, character_id, payload, created_at FROM session_events
WHERE game_session_id = $1 AND encounter_id IS NULL AND kind IN ('trap_triggered', 'trap_searched', 'trap_noticed')
ORDER BY seq DESC
LIMIT 500;

-- name: GetSessionEventByID :one
SELECT id, kind, encounter_id, payload FROM session_events
WHERE game_session_id = $1 AND id = $2;

-- name: SetTrapDamageStatus :one
-- Applied (with the amount when it is not the rolled one) or discarded, with the key and the
-- request hash of the call that did it.
UPDATE trap_damages
SET status = $2, resolved_at = $3, applied_amount = $4, settle_key = $5, settle_hash = $6
WHERE id = $1
RETURNING *;

-- name: GetTrapDamageBySettleKey :one
-- The damage settled by the call with this (scoped) key, for a retry.
SELECT * FROM trap_damages WHERE settle_key = $1;

-- Opportunity offers (MR-034, RN-21): the right to one attack on a mover that
-- left a reactor's reach.

-- name: InsertOpportunityOffer :one
INSERT INTO opportunity_offers (encounter_id, move_id, mover_id, reactor_id, left_col, left_row, created_at, jumped)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: ListPendingOpportunityOffers :many
-- What waits in the combat, oldest first.
SELECT * FROM opportunity_offers
WHERE encounter_id = $1 AND state = 'pending'
ORDER BY created_at, id;

-- name: GetOpportunityOffer :one
SELECT * FROM opportunity_offers
WHERE encounter_id = $1 AND id = $2;

-- name: GetOpportunityOfferByAttack :one
-- The offer an opportunity attack answered, by the damage it opened.
SELECT * FROM opportunity_offers
WHERE encounter_id = $1 AND attack_pending_id = $2;

-- name: SetOpportunityOfferState :one
-- Answered (attacked, declined, skipped or withdrawn), or back to pending (an undo).
UPDATE opportunity_offers
SET state = $2, attack_pending_id = $3, answered_at = $4
WHERE id = $1
RETURNING *;

-- name: WaitOpportunityOfferAgain :exec
-- The undo of the turn's end that passed it over: the offer waits as it did before.
UPDATE opportunity_offers
SET state = 'pending', answered_at = $2
WHERE id = $1;

-- name: SkipPendingOpportunityOffersOfMover :execrows
-- The master ended the mover's turn: what it waited for is passed over.
UPDATE opportunity_offers
SET state = 'skipped', answered_at = $3
WHERE encounter_id = $1 AND mover_id = $2 AND state = 'pending';

-- name: SkipPendingOpportunityOffersBetweenAllies :execrows
-- A combatant changed side: the offers it is in (as mover or as reactor) whose
-- two sides are now the same are passed over, since only a hostile reactor may
-- attack.
UPDATE opportunity_offers AS o
SET state = 'skipped', answered_at = $3
FROM combatants AS mover, combatants AS reactor
WHERE o.encounter_id = $1 AND o.state = 'pending' AND (o.mover_id = $2 OR o.reactor_id = $2)
  AND mover.id = o.mover_id AND reactor.id = o.reactor_id AND mover.side = reactor.side;

-- name: DeleteOpportunityOffersOfMove :exec
-- The master's undo of the move that made them.
DELETE FROM opportunity_offers
WHERE move_id = $1;

-- name: ListWaitingOpportunityOffers :many
-- What holds the mover's turn: the offers nobody answered yet, and the offers
-- answered with an attack whose damage is still to roll, apply or discard.
SELECT o.* FROM opportunity_offers o
LEFT JOIN pending_damages p ON p.id = o.attack_pending_id
WHERE o.encounter_id = $1
  AND (o.state = 'pending' OR (o.state = 'attacked' AND p.status IN ('awaiting_reaction', 'awaiting_roll', 'awaiting_group_sum', 'rolled')))
ORDER BY o.created_at, o.id;

-- name: ListTrapDamageStatuses :many
-- Where trap damages are now (applied by the master since the firing), by ID.
SELECT id, status, applied_amount FROM trap_damages
WHERE id = ANY($1::uuid[])
ORDER BY id;

-- Puzzles (MR-038, RN-27): what the master makes (puzzles), what a
-- session plays (puzzle_runs) and every move (puzzle_moves). The service is in
-- puzzles*.go.

-- name: InsertPuzzle :one
INSERT INTO puzzles (
    campaign_id, kind, name, config, solution, seed, start, minimum_moves, clue, hints,
    solve_action, solve_target, hint_skill, hint_dc, parts, on_wrong, created_at, updated_at, create_key, create_hash
) VALUES (sqlc.arg(campaign_id), sqlc.arg(kind), sqlc.arg(name), sqlc.arg(config), sqlc.arg(solution), sqlc.arg(seed), sqlc.arg(start), sqlc.arg(minimum_moves), sqlc.arg(clue), sqlc.arg(hints), sqlc.arg(solve_action), sqlc.arg(solve_target), sqlc.arg(hint_skill), sqlc.arg(hint_dc), sqlc.arg(parts), sqlc.arg(on_wrong), sqlc.arg(created_at), sqlc.arg(created_at), sqlc.narg(create_key), sqlc.narg(create_hash))
ON CONFLICT (create_key) WHERE create_key IS NOT NULL DO NOTHING
RETURNING *;

-- name: GetPuzzleByCreateKey :one
-- The puzzle a CreatePuzzle with this idempotency key made, if any (the key carries the
-- campaign's ID).
SELECT * FROM puzzles WHERE create_key = $1;

-- name: GetPuzzle :one
SELECT * FROM puzzles
WHERE campaign_id = $1 AND id = $2;

-- name: GetPuzzleForUpdate :one
-- One puzzle of the campaign, locked until the transaction ends: an edit and a
-- show of the same puzzle take turns.
SELECT * FROM puzzles
WHERE campaign_id = $1 AND id = $2
FOR UPDATE;

-- name: ListPuzzles :many
-- The campaign's puzzles, newest first; the archived ones only when asked.
SELECT * FROM puzzles
WHERE campaign_id = $1 AND (archived_at IS NULL OR sqlc.arg(include_archived)::bool)
ORDER BY created_at DESC, id;

-- name: UpdatePuzzle :one
-- Everything the master writes about a puzzle.
UPDATE puzzles
SET name = $3, config = $4, solution = $5, seed = $6, start = $7, minimum_moves = $8,
    clue = $9, hints = $10, solve_action = $11, solve_target = $12,
    hint_skill = $13, hint_dc = $14, parts = $15, on_wrong = $16, updated_at = $17
WHERE campaign_id = $1 AND id = $2
RETURNING *;

-- name: SetPuzzleArchived :one
UPDATE puzzles
SET archived_at = $3, updated_at = $4
WHERE campaign_id = $1 AND id = $2
RETURNING *;

-- name: ListShownPuzzleIDs :many
-- The campaign's puzzles that were shown in any session: they can no longer be edited.
SELECT DISTINCT r.puzzle_id FROM puzzle_runs AS r
JOIN puzzles AS p ON p.id = r.puzzle_id
WHERE p.campaign_id = $1 AND r.shown_at IS NOT NULL
ORDER BY r.puzzle_id;

-- name: InsertPuzzleRun :one
-- A run starts with its state at its start. $5 is when it was shown (NULL for a run
-- that is only prepared) and $6 when the round's clock starts (NULL too for a sequence,
-- whose clock starts at its first play).
INSERT INTO puzzle_runs (game_session_id, puzzle_id, seed, start, state, shown_at, round_started_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $4, $5, $6, $7, $7)
RETURNING *;

-- name: GetPuzzleRun :one
SELECT * FROM puzzle_runs
WHERE game_session_id = $1 AND puzzle_id = $2;

-- name: GetPuzzleRunForUpdate :one
-- The run, locked until the transaction ends. Every change locks the session first
-- (GetOpenGameSessionForUpdate) and then the run, so two changes take turns.
SELECT * FROM puzzle_runs
WHERE game_session_id = $1 AND puzzle_id = $2
FOR UPDATE;

-- name: ListPuzzleRuns :many
SELECT * FROM puzzle_runs
WHERE game_session_id = $1
ORDER BY id;

-- name: ListShownPuzzleRuns :many
-- What a session shows now: shown and not closed, in the order they were shown.
SELECT r.*, p.name AS puzzle_name, p.kind AS puzzle_kind, p.on_wrong AS puzzle_on_wrong FROM puzzle_runs AS r
JOIN puzzles AS p ON p.id = r.puzzle_id
WHERE r.game_session_id = $1 AND r.shown_at IS NOT NULL AND r.closed_at IS NULL AND p.archived_at IS NULL
ORDER BY r.shown_at, r.id;

-- name: SavePuzzleRun :one
-- Writes every field of the run that changes after it is made: the caller holds the
-- run's row lock and worked the new values out from the row it read.
UPDATE puzzle_runs
SET seed = $2, start = $3, state = $4, released_hints = $5, shown_at = $6, closed_at = $7,
    solved_at = $8, solved_by_character_id = $9, solve_outcome = $10,
    last_mover_character_id = $11, last_move = $12, last_moved_at = $13,
    moves_made = $14, revision = $15, updated_at = $16, solve_message = $17,
    plays = $18, play_started_at = $19, round_start_seq = $20, round_started_at = $21
WHERE id = $1
RETURNING *;

-- name: GetPuzzleMoveByKey :one
-- The move a call with this key already made, if any.
SELECT * FROM puzzle_moves
WHERE run_id = $1 AND idempotency_key = $2;

-- name: InsertPuzzleMove :one
INSERT INTO puzzle_moves (run_id, seq, user_id, character_id, idempotency_key, move, revision, solved, wrong, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: CountWrongPuzzleMoves :many
-- The wrong moves of each player in the run's current round: the moves after the
-- seq the round began at. A player whose account was deleted has no user and no row.
SELECT user_id, count(*)::int4 AS wrong FROM puzzle_moves
WHERE run_id = $1 AND seq > $2 AND wrong AND user_id IS NOT NULL
GROUP BY user_id
ORDER BY user_id;

-- name: InsertPuzzleHintTry :one
-- lucky_index is the d20 the halfling's Lucky rolled again (NULL when none was); bonus_sides and
-- bonus_face the Bardic Inspiration die the player added (NULL when none was).
-- counted_by is the feature whose floor made the d20 that counts count as a higher number ('' when none did).
INSERT INTO puzzle_hint_tries (run_id, user_id, character_id, idempotency_key, hint_index, passed, granted_count, d20, modifier, total, physical, created_at, d20_b, counted, roll_mode, lucky_index, bonus_sides, bonus_face, counted_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
RETURNING *;

-- name: GetPuzzleHintTryByKey :one
-- The try a call with this key already made, if any.
SELECT * FROM puzzle_hint_tries
WHERE run_id = $1 AND idempotency_key = $2;

-- name: GetPuzzleHintCursor :one
-- How many hints the player has won in the run: the largest count a pass left.
SELECT COALESCE(max(granted_count), 0)::int4 AS granted FROM puzzle_hint_tries
WHERE run_id = $1 AND user_id = $2 AND passed;

-- name: HasTriedPuzzleHint :one
-- Whether the player tried for this hint already (a pass or a fail).
SELECT EXISTS (
    SELECT 1 FROM puzzle_hint_tries WHERE run_id = $1 AND user_id = $2 AND hint_index = $3
) AS tried;

-- name: ListRecentPuzzleHintTries :many
-- The run's latest tries, newest first (the master's view keeps the last 50).
SELECT * FROM puzzle_hint_tries
WHERE run_id = $1
ORDER BY created_at DESC, id DESC
LIMIT 50;

-- name: DeletePreparedPuzzleRuns :exec
-- The runs of a puzzle that were prepared ("Gerar outro começo") and never shown: an
-- edit of the puzzle makes their start wrong, so they go (the master draws another).
DELETE FROM puzzle_runs
WHERE puzzle_id = $1 AND shown_at IS NULL;

-- The encounter kept on a battle point (MR-043, slice 10.9c; encounters.go): the master's
-- secret, read by no query that serves a player.

-- name: GetBattleEncounter :one
SELECT * FROM battle_encounters
WHERE campaign_id = $1 AND map_point_id = $2;

-- name: UpsertBattleEncounter :one
-- Keeps the encounter on the point, in place of the one it had.
INSERT INTO battle_encounters (map_point_id, campaign_id, map_id, encounter, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $5)
ON CONFLICT (map_point_id) DO UPDATE
SET encounter = excluded.encounter, map_id = excluded.map_id, updated_at = excluded.updated_at
RETURNING *;

-- name: DeleteBattleEncounter :execrows
DELETE FROM battle_encounters
WHERE campaign_id = $1 AND map_point_id = $2;

-- name: ListBattleEncounters :many
-- The battle points of a map that keep an encounter, oldest first. A point that stopped being a
-- battle point is left out (its row stays until cleared).
SELECT e.* FROM battle_encounters AS e
JOIN map_points AS p ON p.id = e.map_point_id
WHERE e.campaign_id = $1 AND e.map_id = $2 AND p.kind = 'battle'
ORDER BY e.created_at, e.map_point_id;

-- name: InsertRevivifyRequest :one
-- A Revivify cast outside a combat, waiting for the master (SRD 5.1, Revivify). A second
-- insert with the same key inserts nothing, and the caller reads the first one.
INSERT INTO revivify_requests
    (campaign_id, game_session_id, caster_character_id, target_character_id, requested_by_user_id,
     slot_level, slot_pact, created_at, create_key, create_hash)
VALUES (
    sqlc.arg(campaign_id)::UUID, sqlc.arg(game_session_id)::UUID, sqlc.arg(caster_character_id)::UUID, sqlc.arg(target_character_id)::UUID,
    sqlc.narg(requested_by_user_id)::UUID, sqlc.arg(slot_level), sqlc.arg(slot_pact), sqlc.arg(created_at),
    sqlc.narg(create_key), sqlc.narg(create_hash)
)
ON CONFLICT (campaign_id, create_key) WHERE create_key IS NOT NULL DO NOTHING
RETURNING *;

-- name: GetRevivifyRequestByCreateKey :one
SELECT * FROM revivify_requests
WHERE campaign_id = sqlc.arg(campaign_id)::UUID AND create_key = sqlc.arg(create_key);

-- name: GetRevivifyRequestForUpdate :one
SELECT * FROM revivify_requests
WHERE campaign_id = sqlc.arg(campaign_id)::UUID AND id = sqlc.arg(id)::UUID
FOR UPDATE;

-- name: ListRevivifyRequests :many
-- The casts of a session, newest first. A player's list is filtered by the caller.
SELECT * FROM revivify_requests
WHERE game_session_id = sqlc.arg(game_session_id)::UUID
ORDER BY created_at DESC, id
LIMIT 50;

-- name: AnswerRevivifyRequest :one
UPDATE revivify_requests
SET status = sqlc.arg(status), answered_at = sqlc.arg(answered_at), answer_key = sqlc.narg(answer_key), answer_hash = sqlc.narg(answer_hash)
WHERE id = sqlc.arg(id)::UUID AND status = 'pending'
RETURNING *;


-- The attack rolls: a player's requests for a better mode, the short reasons of the
-- log, the states of a combatant and the parts of a damage.

-- name: InsertRollModeRequest :one
-- A player's request for a better mode than the suggested one. Any earlier request of
-- the same combatant is closed by CloseRollModeRequestsOf before.
INSERT INTO roll_mode_requests (
    encounter_id, combatant_id, target_id, attack_key, suggested_mode, requested_mode, status, reason, created_at
) VALUES ($1, $2, $3, $4, $5, $6, 'pending', $7, $8)
RETURNING *;

-- name: GetRollModeRequest :one
SELECT * FROM roll_mode_requests
WHERE encounter_id = $1 AND id = $2;

-- name: ListRollModeRequests :many
-- The requests that wait for the master or wait for their attack to be rolled.
SELECT * FROM roll_mode_requests
WHERE encounter_id = $1 AND status IN ('pending', 'answered')
ORDER BY created_at, id;

-- name: AnswerRollModeRequest :one
UPDATE roll_mode_requests
SET status = 'answered', decided_mode = $2, answered_at = $3
WHERE id = $1 AND status IN ('pending', 'answered')
RETURNING *;

-- name: CloseRollModeRequest :exec
UPDATE roll_mode_requests
SET status = 'closed', answered_at = COALESCE(answered_at, $2)
WHERE id = $1 AND status <> 'closed';

-- name: CloseRollModeRequestsOf :many
-- A new request, a used one, the end of the turn or of the combat: the open requests
-- of the combatant are closed. They come back as they were, in ID order.
WITH was AS (
    SELECT q.id, q.status, q.answered_at FROM roll_mode_requests AS q
    WHERE q.combatant_id = $1 AND q.status IN ('pending', 'answered')
), changed AS (
    UPDATE roll_mode_requests AS r
    SET status = 'closed', answered_at = COALESCE(r.answered_at, $2)
    FROM was
    WHERE r.id = was.id
    RETURNING was.id, was.status, was.answered_at
)
SELECT id, status, answered_at FROM changed ORDER BY id;

-- name: ReopenRollModeRequest :exec
-- The undo of the turn's end that closed it: the request is open as it was.
UPDATE roll_mode_requests
SET status = $2, answered_at = $3
WHERE id = $1;

-- name: InsertCombatReason :one
INSERT INTO combat_reasons (encounter_id, kind, reason, created_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListCombatReasons :many
-- The reasons the log reads, by ID.
SELECT * FROM combat_reasons
WHERE encounter_id = $1 AND id = ANY($2::UUID[])
ORDER BY id;

-- name: InsertCombatantState :one
INSERT INTO combatant_states (
    encounter_id, combatant_id, kind, source_id, ends_combatant_id, ends_phase, ends_round, started_round, amount, created_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: ListCombatantStates :many
SELECT * FROM combatant_states
WHERE encounter_id = $1
ORDER BY created_at, id;

-- name: DeleteCombatantState :exec
DELETE FROM combatant_states
WHERE id = $1;

-- name: DeleteCombatantStatesOfKind :many
-- The states of a kind a combatant has (a rage, a dodge), the IDs back for the event, in ID order.
WITH changed AS (
    DELETE FROM combatant_states
    WHERE combatant_id = $1 AND kind = $2
    RETURNING id
)
SELECT id FROM changed ORDER BY id;

-- name: DeleteCombatantStatesBySource :many
-- The states a source gave (the marks of a ranger who stopped concentrating), with what
-- the undo of a cast that moved a mark needs to put it back (RestoreHuntersMark).
-- Oldest first.
WITH changed AS (
    DELETE FROM combatant_states
    WHERE source_id = $1 AND kind = $2
    RETURNING id, combatant_id, started_round, created_at
)
SELECT id, combatant_id, started_round, created_at FROM changed ORDER BY created_at, id;

-- name: RestoreHuntersMark :exec
-- The undo of a cast that moved a Hunter's Mark: the mark it took off comes back with
-- its ID, its round and its time, as InsertCombatantState made it.
INSERT INTO combatant_states (id, encounter_id, combatant_id, kind, source_id, started_round, amount, created_at)
VALUES ($1, $2, $3, 'hunters_mark_target', $4, $5, 0, $6);

-- name: SetCombatantRageFlags :exec
-- What decides whether a rage ends: it attacked a hostile creature since its last turn,
-- it took damage since, and the turn waits for the player's answer.
UPDATE combatants
SET attacked_hostile = $2, took_damage = $3, rage_end_pending = $4
WHERE id = $1;

-- name: SetCombatantConditionSources :exec
UPDATE combatants
SET condition_sources = $2
WHERE id = $1;

-- name: SetCombatantFeatureState :exec
-- Replaces the whole feature_state document of a combatant (featurestate.go): the marks of its
-- features that last a turn, a round or a combat. The caller writes the document it read, changed.
UPDATE combatants
SET feature_state = $2
WHERE id = $1;

-- name: SetCombatantMeleeHitTurn :exec
-- The turn ("<round>:<combatant on turn>") of the combatant's last melee weapon hit; the
-- undo of a hit puts back the one before it (NULL: none).
UPDATE combatants
SET melee_hit_turn = $2
WHERE id = $1;

-- name: SetPendingDamageParts :exec
-- The lines the hit offers.
UPDATE pending_damages
SET parts = $2
WHERE id = $1;

-- name: SetPendingDamageDetail :exec
-- What a roll left: the parts as they were rolled, what each rolled, the steps of the
-- damage, the damage after them and, for an NPC that took it at once, how many hit
-- points it had before. A roll with no parts of its own (another target of a cast's
-- roll, a damage without parts) sends NULL parts and leaves the list the damage has,
-- so that the roll's undo finds it as it was.
UPDATE pending_damages
SET parts = COALESCE(sqlc.narg(parts)::JSONB, parts), part_rolls = sqlc.arg(part_rolls), steps = sqlc.arg(steps),
    after_steps = sqlc.narg(after_steps), landed_before = sqlc.narg(landed_before)
WHERE id = sqlc.arg(id);

-- name: SetPendingDamageLanding :one
-- The damage that lands, changed on its own: a monk's Slow Fall took points off a
-- fall (and an undo of it puts them back).
UPDATE pending_damages
SET amount = $2
WHERE id = $1
RETURNING *;

-- name: SetPendingDamageAmount :exec
-- The master took an extra out: the new total and what lands.
UPDATE pending_damages
SET amount = $2, roll_total = $3, parts = $4, part_rolls = $5, steps = $6, after_steps = $7
WHERE id = $1;

-- name: DeleteExpiredCombatantStates :many
-- The states that end at the start of a turn of one of these combatants, a dodge or a
-- reckless attack of their own, and the rages whose minute is over. Oldest first.
WITH changed AS (
    DELETE FROM combatant_states
    WHERE encounter_id = $1
      AND (
        (combatant_id = ANY($2::UUID[]) AND kind IN ('dodging', 'reckless'))
        OR (ends_combatant_id = ANY($2::UUID[]) AND ends_phase = 'start_of_turn' AND kind <> 'effect')
        OR (kind = 'rage' AND ends_round IS NOT NULL AND ends_round <= $3)
      )
    RETURNING *
)
SELECT * FROM changed ORDER BY created_at, id;

-- name: DeleteEndedCombatantStates :many
-- The states that end at the end of this combatant's turn, oldest first.
WITH changed AS (
    DELETE FROM combatant_states
    WHERE encounter_id = $1 AND ends_combatant_id = $2 AND ends_phase = 'end_of_turn' AND kind <> 'effect'
    RETURNING *
)
SELECT * FROM changed ORDER BY created_at, id;

-- name: DeleteStatesOfCombatant :many
-- The states of a kind a combatant has, oldest first.
WITH changed AS (
    DELETE FROM combatant_states
    WHERE combatant_id = $1 AND kind = $2
    RETURNING *
)
SELECT * FROM changed ORDER BY created_at, id;

-- name: DeleteUnansweredFeatureWindow :execrows
-- The undo of what opened a FEATURE window (a move, a turn): the window goes, unless it was answered (the answer is undone first).
DELETE FROM reaction_windows
WHERE id = sqlc.arg(id) AND encounter_id = sqlc.arg(encounter_id) AND kind = 'feature' AND status <> 'answered';

-- name: ListEncounterRollModeRequests :many
-- Every request of the combat, whatever its status, for the log.
SELECT * FROM roll_mode_requests
WHERE encounter_id = $1
ORDER BY created_at, id;

-- name: ListEncounterCombatReasons :many
-- Every reason of the combat, for the log.
SELECT * FROM combat_reasons
WHERE encounter_id = $1
ORDER BY created_at, id;

-- name: HasLongRestInSession :one
-- Whether the master already took a long rest in the session: the SRD allows one
-- in 24 hours and the app does not count hours, so the master is warned.
SELECT EXISTS (
    SELECT 1 FROM session_events
    WHERE game_session_id = $1 AND kind = 'rest_taken' AND payload ->> 'kind' = 'long'
) AS taken;

-- The campaign package (MR-050).

-- name: ListBattleEncountersOfCampaign :many
-- Every encounter kept on a battle point of the campaign, oldest first, for an export.
SELECT e.* FROM battle_encounters AS e
JOIN map_points AS p ON p.id = e.map_point_id
WHERE e.campaign_id = $1 AND p.kind = 'battle'
ORDER BY e.created_at, e.map_point_id;

-- name: NextHiddenRevealSeq :one
-- The place of the next question of the combat in the order they are answered.
SELECT (COALESCE(MAX(seq), 0) + 1)::INT4 FROM hidden_reveals WHERE encounter_id = $1;

-- name: InsertHiddenReveal :one
-- A player's area spell hit hidden creatures and the table asks the master: the
-- question, with where the area landed.
INSERT INTO hidden_reveals (encounter_id, caster_id, spell_key, combatant_ids, origin_col, origin_row, squares, seq, created_at)
VALUES (
    sqlc.arg(encounter_id), sqlc.arg(caster_id), sqlc.arg(spell_key), sqlc.arg(combatant_ids)::TEXT[],
    sqlc.arg(origin_col), sqlc.arg(origin_row), sqlc.arg(squares)::INT4[], sqlc.arg(seq), sqlc.arg(created_at)
)
RETURNING *;

-- name: ListPendingHiddenReveals :many
-- The questions the master has still to answer, oldest first. They hold the turn.
SELECT * FROM hidden_reveals WHERE encounter_id = $1 AND state = 'pending' ORDER BY seq;

-- name: GetHiddenReveal :one
SELECT * FROM hidden_reveals WHERE encounter_id = $1 AND id = $2;

-- name: AnswerHiddenReveal :one
-- The master's answer; only a question that waits can be answered.
UPDATE hidden_reveals SET state = sqlc.arg(state), answered_at = sqlc.arg(answered_at)
WHERE encounter_id = sqlc.arg(encounter_id) AND id = sqlc.arg(id) AND state = 'pending'
RETURNING *;

-- name: DeleteHiddenReveal :exec
-- An undo of the cast that opened the question takes it away.
DELETE FROM hidden_reveals WHERE id = $1;

-- name: DeleteHiddenRevealsOfEncounter :exec
-- Ending the combat drops what was still to answer.
DELETE FROM hidden_reveals WHERE encounter_id = $1;

-- name: InsertReactionHold :one
-- A held action (PM-04): the request of a cast, an attack or a damage roll that
-- waits for the reaction windows of its group, to be replayed when they are all
-- answered.
INSERT INTO reaction_holds (encounter_id, group_id, kind, actor_id, actor_user_id, actor_is_master, request, data, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetReactionHold :one
SELECT * FROM reaction_holds WHERE encounter_id = $1 AND id = $2;

-- name: GetReactionHoldOfGroup :one
SELECT * FROM reaction_holds WHERE encounter_id = $1 AND group_id = $2;

-- name: SetReactionHoldState :exec
-- The held action goes on or is dropped. A dropped one may leave its actor's READIED window or opportunity offer to be asked
-- again: its wait starts at restarted_at, not when it was first asked (RN-31).
WITH hold AS (
    UPDATE reaction_holds AS h SET state = sqlc.arg(state) WHERE h.id = sqlc.arg(id)
    RETURNING h.encounter_id, h.actor_id, h.state
), windows AS (
    UPDATE reaction_windows AS w SET created_at = sqlc.arg(restarted_at)::TIMESTAMPTZ
    FROM hold
    WHERE hold.state = 'dropped' AND w.encounter_id = hold.encounter_id AND w.reactor_id = hold.actor_id
      AND w.kind = 'readied' AND w.status = 'open'
    RETURNING w.id
)
UPDATE opportunity_offers AS o SET answered_at = sqlc.arg(restarted_at)::TIMESTAMPTZ
FROM hold
WHERE hold.state = 'dropped' AND o.encounter_id = hold.encounter_id AND o.reactor_id = hold.actor_id AND o.state = 'pending';

-- name: ListHeldReactionHolds :many
SELECT * FROM reaction_holds WHERE encounter_id = $1 AND state = 'held' ORDER BY created_at, id;

-- name: InsertReactionWindow :one
-- A question to a reactor. The windows of one trigger share group_id; seq (the
-- table's own counter) is the order they are answered in.
INSERT INTO reaction_windows (encounter_id, group_id, kind, reactor_id, pending_damage_id, hold_id, step, trigger, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: HasFeatureWindowAsked :one
-- Says the reactor was asked about the feature for the creature in the turn: a FEATURE window of the same reactor, feature, creature and
-- turn key is open or answered. A window the undo removed is not there, and one the undo opened again is.
SELECT EXISTS (
    SELECT 1 FROM reaction_windows
    WHERE encounter_id = sqlc.arg(encounter_id) AND reactor_id = sqlc.arg(reactor_id)::UUID AND kind = 'feature' AND status IN ('open', 'answered')
      AND trigger ->> 'actor' = sqlc.arg(actor)::TEXT AND trigger ->> 'key' = sqlc.arg(key)::TEXT AND trigger ->> 'turn' = sqlc.arg(turn)::TEXT
);

-- name: ListOpenReactionWindows :many
SELECT * FROM reaction_windows WHERE encounter_id = $1 AND status = 'open' ORDER BY seq;

-- name: ListWaitingEncounter :many
-- The campaign's open combat, at most one, only while it has an open window or a pending offer:
-- the one question of a stream's look when nothing waits.
SELECT e.* FROM encounters AS e
JOIN game_sessions AS s ON s.id = e.game_session_id
WHERE s.campaign_id = $1 AND s.ended_at IS NULL AND e.status <> 'ended'
  AND (EXISTS (SELECT 1 FROM reaction_windows AS w WHERE w.encounter_id = e.id AND w.status = 'open')
    OR EXISTS (SELECT 1 FROM opportunity_offers AS o WHERE o.encounter_id = e.id AND o.state = 'pending'))
ORDER BY e.id;

-- name: ListReactionWindowsOfGroup :many
SELECT * FROM reaction_windows WHERE encounter_id = $1 AND group_id = $2 ORDER BY seq;

-- name: GetReactionWindow :one
SELECT * FROM reaction_windows WHERE encounter_id = $1 AND id = $2;

-- name: GetReactionWindowForUpdate :one
SELECT * FROM reaction_windows WHERE encounter_id = $1 AND id = $2 FOR UPDATE;

-- name: CloseReactionWindow :one
-- A window answered, or closed by itself. Only an open one changes: a second
-- answer finds none.
UPDATE reaction_windows
SET status = $2, closed_reason = $3, outcome = $4, answered_at = $5
WHERE id = $1 AND status = 'open'
RETURNING *;

-- name: RestartReactionWindowsAfter :exec
-- A window closed: the turn to answer passes on, so the wait of the open windows of its group after it starts now. created_at
-- is when a window's turn came (RN-31); seq, not it, orders them.
UPDATE reaction_windows SET created_at = sqlc.arg(created_at)
WHERE encounter_id = sqlc.arg(encounter_id) AND group_id = sqlc.arg(group_id) AND status = 'open' AND seq > sqlc.arg(seq);

-- name: SetReactionWindowStep :one
-- The answer asks one more thing: the window stays open at its second step, with
-- the new trigger.
UPDATE reaction_windows SET step = $2, trigger = $3 WHERE id = $1 AND status = 'open'
RETURNING *;

-- name: SetReactionWindowTrigger :one
-- The trigger of an open window changes and nothing else does: a second push of the mount a rider's save is asked for.
UPDATE reaction_windows SET trigger = $2 WHERE id = $1 AND status = 'open'
RETURNING *;

-- name: DeleteReactionWindowsOfEncounter :exec
DELETE FROM reaction_windows WHERE encounter_id = $1;

-- name: DeleteReactionHoldsOfEncounter :exec
DELETE FROM reaction_holds WHERE encounter_id = $1;

-- name: BumpCombatantSlotsUsed :exec
-- Adds a delta to what a stat block spent under one key in this combat (a slot level,
-- "pact" or "res:<resource>"), never below 0, on the stored value: two changes in one
-- transaction both land.
UPDATE combatants
SET slots_used = jsonb_set(slots_used, ARRAY[sqlc.arg(key)::text], to_jsonb(GREATEST(COALESCE((slots_used->>sqlc.arg(key)::text)::int, 0) + sqlc.arg(delta)::int, 0)), true)
WHERE id = sqlc.arg(id);

-- name: SeedCombatantSlotsUsed :one
-- Gives a hand-made NPC's combatant what its character spent in earlier combats (npc_spell_use): its
-- slots and uses, and its uses a day and Legendary Resistance. No row when the character has spent nothing.
UPDATE combatants
SET slots_used = npc.slots_used, creature_spent = combatants.creature_spent || npc.creature_spent
FROM npc_spell_use npc
WHERE combatants.id = sqlc.arg(id) AND npc.character_id = combatants.character_id
RETURNING combatants.slots_used, combatants.creature_spent;

-- name: SyncNPCSpellUse :exec
-- Sets the NPC's own count under one key to the highest count any combatant of that character holds in
-- this combat, after the combatant's bump: several copies of one hand-made NPC share one row, and the row
-- keeps what one individual spent, never the sum. The copies each start the next combat with it. A
-- monster's character (combat_only), a creature and a player write nothing, so each fight of a monster
-- starts fresh.
WITH me AS (
    SELECT cb.character_id, cb.encounter_id
    FROM combatants cb
    JOIN characters ch ON ch.id = cb.character_id
    WHERE cb.id = sqlc.arg(id) AND cb.kind = 'npc'
      AND COALESCE(ch.sheet->'basic'->>'combat_only', 'false') <> 'true'
), top AS (
    SELECT me.character_id, COALESCE(max((cb.slots_used->>sqlc.arg(key)::text)::int), 0) AS n
    FROM me
    JOIN combatants cb ON cb.character_id = me.character_id AND cb.encounter_id = me.encounter_id
    GROUP BY me.character_id
)
INSERT INTO npc_spell_use (character_id, slots_used)
SELECT character_id, jsonb_build_object(sqlc.arg(key)::text, n) FROM top
ON CONFLICT (character_id) DO UPDATE
SET slots_used = jsonb_set(npc_spell_use.slots_used, ARRAY[sqlc.arg(key)::text], excluded.slots_used->sqlc.arg(key)::text, true),
    updated_at = now();

-- name: SyncNPCCreatureSpent :exec
-- Sets the NPC's own count under one key of creature_spent ("use:<action key>", "rest:<action key>" or "legendary_resistance") to
-- the highest count any combatant of that character holds in this combat, after the combatant's change: the
-- row keeps what one individual spent, never the sum, and a count that falls to 0 leaves the row. A
-- monster's character (combat_only), a creature and a player write nothing.
WITH me AS (
    SELECT cb.character_id, cb.encounter_id
    FROM combatants cb
    JOIN characters ch ON ch.id = cb.character_id
    WHERE cb.id = sqlc.arg(id) AND cb.kind = 'npc'
      AND COALESCE(ch.sheet->'basic'->>'combat_only', 'false') <> 'true'
), top AS (
    SELECT me.character_id, COALESCE(max(CASE WHEN jsonb_typeof(cb.creature_spent->sqlc.arg(key)::text) = 'number' THEN (cb.creature_spent->>sqlc.arg(key)::text)::int END), 0) AS n
    FROM me
    JOIN combatants cb ON cb.character_id = me.character_id AND cb.encounter_id = me.encounter_id
    GROUP BY me.character_id
)
INSERT INTO npc_spell_use (character_id, creature_spent)
SELECT character_id, jsonb_build_object(sqlc.arg(key)::text, n) FROM top
WHERE n > 0 OR EXISTS (SELECT 1 FROM npc_spell_use own WHERE own.character_id = top.character_id)
ON CONFLICT (character_id) DO UPDATE
SET creature_spent = CASE WHEN excluded.creature_spent->sqlc.arg(key)::text = '0'::jsonb
        THEN npc_spell_use.creature_spent - sqlc.arg(key)::text
        ELSE jsonb_set(npc_spell_use.creature_spent, ARRAY[sqlc.arg(key)::text], excluded.creature_spent->sqlc.arg(key)::text, true) END,
    updated_at = now();

-- name: GetNPCSpellUse :one
SELECT slots_used FROM npc_spell_use WHERE character_id = $1;

-- name: ClearSetupCombatantsSpellUse :exec
-- A combat still in setup holds the count it copied when its NPC joined: the long rest clears it too,
-- its slots and uses and the keys of its uses a day, rest actions and Legendary Resistance (the others stay).
UPDATE combatants
SET slots_used = '{}', creature_spent = combatants.creature_spent - ARRAY(
    SELECT k FROM jsonb_object_keys(combatants.creature_spent) k
    WHERE k = 'legendary_resistance' OR k LIKE 'use:%' OR k LIKE 'rest:%')
FROM encounters e, npc_spell_use npc, characters ch
WHERE e.id = combatants.encounter_id AND e.status = 'setup'
  AND npc.character_id = combatants.character_id
  AND ch.id = npc.character_id AND ch.campaign_id = $1;

-- name: ClearSetupCombatantsRestUses :exec
-- The short rest: a combat in setup gives back the actions that recharge after a rest ("rest:" keys) of its NPCs.
UPDATE combatants
SET creature_spent = combatants.creature_spent - ARRAY(
    SELECT k FROM jsonb_object_keys(combatants.creature_spent) k WHERE k LIKE 'rest:%')
FROM encounters e, npc_spell_use npc, characters ch
WHERE e.id = combatants.encounter_id AND e.status = 'setup'
  AND npc.character_id = combatants.character_id
  AND ch.id = npc.character_id AND ch.campaign_id = $1;

-- name: ResetNPCRestUsesOfCampaign :exec
-- The short rest: every hand-made NPC of the campaign gets its rest actions back.
UPDATE npc_spell_use npc
SET creature_spent = npc.creature_spent - ARRAY(
    SELECT k FROM jsonb_object_keys(npc.creature_spent) k WHERE k LIKE 'rest:%'),
    updated_at = now()
FROM characters ch
WHERE ch.id = npc.character_id AND ch.campaign_id = $1
  AND EXISTS (SELECT 1 FROM jsonb_object_keys(npc.creature_spent) k WHERE k LIKE 'rest:%');

-- name: ListNPCsGivingBackToRest :many
-- The hand-made NPCs (of any campaign: the caller keeps its campaign's, by name, through the roster) that this rest gives something
-- back to: after a long rest every NPC that kept a spell slot, a use a day, a rest action or Legendary Resistance (what
-- ResetNPCSpellUseOfCampaign clears); after a short rest every NPC that kept a rest action (what ResetNPCRestUsesOfCampaign
-- clears). The master's rest preview.
SELECT npc.character_id
FROM npc_spell_use npc
WHERE (sqlc.arg(long_rest)::bool AND (npc.slots_used <> '{}'::jsonb OR npc.creature_spent <> '{}'::jsonb))
   OR EXISTS (SELECT 1 FROM jsonb_object_keys(npc.creature_spent) k WHERE k LIKE 'rest:%')
ORDER BY npc.character_id;

-- name: DeleteEmptyNPCSpellUseOfCampaign :exec
-- A row of the campaign with nothing spent left goes.
DELETE FROM npc_spell_use
USING characters ch
WHERE ch.id = npc_spell_use.character_id AND ch.campaign_id = $1
  AND npc_spell_use.slots_used = '{}'::jsonb AND npc_spell_use.creature_spent = '{}'::jsonb;

-- name: ResetNPCSpellUseOfCampaign :exec
-- The table's long rest: every hand-made NPC of the campaign gets its slots, its uses and its Legendary Resistance back.
DELETE FROM npc_spell_use
USING characters ch
WHERE ch.id = npc_spell_use.character_id AND ch.campaign_id = $1;

-- name: ReopenReactionWindow :exec
-- The undo of a reaction's answer: the window waits again, from created_at on (its turn to be answered starts over). Not the answered one whose reactor left (KeepAnsweredWindowsOfLeaver):
-- nobody could answer it.
UPDATE reaction_windows
SET status = 'open', closed_reason = NULL, outcome = NULL, answered_at = NULL, created_at = sqlc.arg(created_at)
WHERE id = sqlc.arg(id) AND NOT (status = 'answered' AND reactor_id IS NULL AND closed_reason IS NOT DISTINCT FROM 'trigger_gone');

-- name: CloseOpenReactionWindowsOfPending :exec
-- The undo of a damage takes back the windows it opened (a concentration save, a
-- Hellish Rebuke): they were about that damage, which is not there any more.
UPDATE reaction_windows
SET status = 'closed', closed_reason = 'trigger_gone', answered_at = sqlc.arg(answered_at)::TIMESTAMPTZ
WHERE encounter_id = $1 AND status = 'open' AND trigger->>'pending' = sqlc.arg(pending)::TEXT;

-- Effects that last (RN-22): rows of combatant_states of the kind 'effect', one for each
-- target; the clock and the effects themselves expire in the service, never by the
-- generic deletes above.

-- name: InsertLastingEffect :one
INSERT INTO combatant_states (
    id, encounter_id, combatant_id, kind, source_id, ends_combatant_id, ends_phase, ends_round, started_round, amount, created_at,
    group_id, source_key, source_kind, concentration, condition_keys, modifiers, duration_kind,
    end_save_ability, start_save_ability, save_dc, on_fail_effect, follows_key,
    trigger_dice, trigger_damage_type, trigger_max_triggers, player_visible, audience, player_label, triggers_fired
) VALUES (
    COALESCE(sqlc.narg(id)::UUID, gen_random_uuid()), $1, $2, COALESCE(sqlc.narg(kind)::TEXT, 'effect'), sqlc.narg(source_id), sqlc.narg(ends_combatant_id), sqlc.narg(ends_phase), sqlc.narg(ends_round), $3,
    COALESCE(sqlc.narg(amount)::INT4, 0), $4,
    $5, $6, $7, $8, $9, $10, $11,
    sqlc.narg(end_save_ability), sqlc.narg(start_save_ability), sqlc.narg(save_dc), sqlc.narg(on_fail_effect), sqlc.narg(follows_key),
    sqlc.narg(trigger_dice), sqlc.narg(trigger_damage_type), sqlc.narg(trigger_max_triggers), $12, $13, sqlc.narg(player_label), COALESCE(sqlc.narg(triggers_fired)::INT4, 0)
)
RETURNING *;

-- name: ListLastingEffects :many
SELECT * FROM combatant_states
WHERE encounter_id = $1 AND kind = 'effect'
ORDER BY created_at, id;

-- name: GetLastingEffect :one
SELECT * FROM combatant_states
WHERE id = $1 AND encounter_id = $2 AND kind = 'effect';

-- name: DeleteLastingEffect :exec
DELETE FROM combatant_states WHERE id = $1 AND kind = 'effect';

-- name: SetLastingEffectEnds :one
UPDATE combatant_states
SET duration_kind = $2, ends_round = sqlc.narg(ends_round), ends_combatant_id = sqlc.narg(ends_combatant_id), ends_phase = sqlc.narg(ends_phase)
WHERE id = $1 AND kind = 'effect'
RETURNING *;

-- name: SetLastingEffectVisibility :one
UPDATE combatant_states
SET player_visible = $2, audience = $3, player_label = sqlc.narg(player_label)
WHERE id = $1 AND kind = 'effect'
RETURNING *;

-- name: SetLastingEffectSpent :exec
-- An effect a roll used up while its clock still runs (Zombaria Viciosa: the attack roll it gave
-- disadvantage to; Guiding Bolt: the attack roll against its bearer it gave advantage to); NULL gives
-- it back (the master's undo of that roll).
UPDATE combatant_states SET spent_at = sqlc.narg(spent_at) WHERE id = $1 AND kind = 'effect';

-- name: SetLastingEffectTriggers :exec
-- The undo of a turn's end: the times the effect's damage had hit before it.
UPDATE combatant_states SET triggers_fired = $2 WHERE id = $1;

-- name: CountLastingEffectTrigger :exec
-- One more time the effect's damage hit its target.
UPDATE combatant_states SET triggers_fired = triggers_fired + 1 WHERE id = $1;

-- name: SetCombatantEffectState :exec
-- What the effects leave on a combatant, worked out again (combat_effects.go): the
-- conditions (the ones set by hand and the effects'), the ones that came from effects,
-- the armor class bonus and floor, the speed in percent, the lethargy and the climbing.
UPDATE combatants
SET conditions = $2, effect_conditions = $3, effect_ac_bonus = $4, effect_speed_pct = $5, effect_no_action = $6, effect_no_move = $7, effect_speed_add_ft = $8, effect_no_reaction = $9, effect_ac_min = $10, effect_climb = $11, own_conditions = $12
WHERE id = $1;

-- name: SetCombatantExhaustion :exec
-- An NPC's exhaustion: the level, the hit points under the maximum the level leaves
-- (hp_max_base is the maximum before level 4 halved it) and the speed.
UPDATE combatants
SET exhaustion_level = $2, hp_max = sqlc.narg(hp_max), hp_current = sqlc.narg(hp_current), hp_max_base = sqlc.narg(hp_max_base),
    effect_speed_pct = $3, defeated = $4
WHERE id = $1;

-- name: SetCombatantExhaustionLevel :exec
-- A player's character's level, copied from its vitals so the advantage rules read it.
UPDATE combatants SET exhaustion_level = $2 WHERE id = $1;

-- name: SetCombatantExtraActionUsed :exec
UPDATE combatants SET extra_action_used = $2 WHERE id = $1;

-- name: InsertEffectPendingDamage :one
-- The damage a turn that starts under an effect deals (the web that burns): no
-- attacker, rolled already. 'rolled' for a player's character (waits for the master),
-- 'applied' for an NPC or a creature (the caller put it on the combatant).
INSERT INTO pending_damages (
    encounter_id, attacker_id, target_id, attack_key, status, critical,
    dice_count, dice_sides, dice_bonus, damage_type, faces, amount, roll_total, half,
    created_at, resolved_at, effect_source_key
) VALUES (
    $1, NULL, $2, 'effect', $3, false, $4, $5, $6, $7, $8, $9, $10, false, $11, sqlc.narg(resolved_at), $12
)
RETURNING *;

-- name: InsertCharacterEffect :one
-- An effect on a character out of a running combat, with the id it had in the combat when it
-- comes from one (the record changes home, it is never copied).
INSERT INTO character_effects (
    id, campaign_id, character_id, source_character_id, group_id, source_key, source_kind, concentration,
    condition_keys, modifiers, duration_kind, seconds_left, end_save_ability, start_save_ability, save_dc,
    on_fail_effect, follows_key, trigger_dice, trigger_damage_type, trigger_max_triggers, triggers_fired,
    player_visible, audience, player_label, created_at
) VALUES (
    COALESCE(sqlc.narg(id)::UUID, gen_random_uuid()), $1, $2, sqlc.narg(source_character_id), $3, $4, $5, $6,
    $7, $8, $9, sqlc.narg(seconds_left), sqlc.narg(end_save_ability), sqlc.narg(start_save_ability), sqlc.narg(save_dc),
    sqlc.narg(on_fail_effect), sqlc.narg(follows_key), sqlc.narg(trigger_dice), sqlc.narg(trigger_damage_type), sqlc.narg(trigger_max_triggers), $10,
    $11, $12, sqlc.narg(player_label), $13
)
RETURNING *;

-- name: ListCharacterEffects :many
SELECT * FROM character_effects WHERE character_id = ANY($1::UUID[]) ORDER BY created_at, id;

-- name: ListCharacterEffectsOfCampaign :many
SELECT * FROM character_effects WHERE campaign_id = $1 ORDER BY created_at, id;

-- name: GetCharacterEffect :one
SELECT * FROM character_effects WHERE id = $1 AND campaign_id = $2;

-- name: DeleteCharacterEffect :exec
DELETE FROM character_effects WHERE id = $1;

-- name: DeleteCharacterEffectsOfGroup :many
-- The effects of a casting end together. Oldest first.
WITH changed AS (
    DELETE FROM character_effects WHERE campaign_id = $1 AND group_id = $2 RETURNING *
)
SELECT * FROM changed ORDER BY created_at, id;

-- name: GroupConcentrationEffects :exec
-- What one concentration of a caster holds, under the one cast that keeps it.
UPDATE character_effects SET group_id = sqlc.arg(group_id)
WHERE campaign_id = sqlc.arg(campaign_id) AND source_character_id = sqlc.arg(caster_id)::UUID AND source_key = sqlc.arg(source_key) AND concentration;

-- name: SetCharacterEffectSeconds :exec
UPDATE character_effects SET seconds_left = $2 WHERE id = $1;

-- name: AdvanceCharacterEffects :many
-- The master moves game time on: what has a clock loses the seconds, and what has none left
-- is returned to be ended. Oldest first.
WITH changed AS (
    UPDATE character_effects SET seconds_left = GREATEST(seconds_left - $2::INT4, 0)
    WHERE campaign_id = $1 AND seconds_left IS NOT NULL
    RETURNING *
)
SELECT * FROM changed ORDER BY created_at, id;

-- name: DeleteFormClockOfCharacter :many
-- A druid's Wild Shape clock (one row, in a combat or out of it) goes with its form. The rows
-- come back so a change that can be undone keeps them (RN-22).
WITH gone AS (
    DELETE FROM combatant_states
    WHERE kind = 'effect' AND source_key = 'effect:wild-shape'
      AND combatant_id IN (SELECT id FROM combatants WHERE character_id = $1)
    RETURNING *
)
SELECT * FROM gone ORDER BY created_at, id;

-- name: FormClockSecondsLeft :one
-- The seconds a druid's Wild Shape form has left, -1 for a form with no clock: the row outside a
-- combat, else the row of its combatant in a combat (rounds left, 6 s each). The vitals carry it.
SELECT COALESCE(
    (SELECT ce.seconds_left FROM character_effects ce
      WHERE ce.character_id = $1 AND ce.source_key = 'effect:wild-shape' AND ce.seconds_left IS NOT NULL
      ORDER BY ce.created_at DESC, ce.id LIMIT 1),
    (SELECT GREATEST(cs.ends_round - GREATEST(e.round, 1), 0) * 6 FROM combatant_states cs
         JOIN combatants cb ON cb.id = cs.combatant_id JOIN encounters e ON e.id = cs.encounter_id
      WHERE cb.character_id = $1 AND cs.kind = 'effect' AND cs.source_key = 'effect:wild-shape' AND cs.ends_round IS NOT NULL
      ORDER BY cs.created_at DESC, cs.id LIMIT 1), -1)::INT4 AS seconds_left;

-- name: DeleteFormClockOfCharacterOutside :exec
DELETE FROM character_effects WHERE character_id = $1 AND source_key = 'effect:wild-shape';

-- name: DeleteCharacterEffectsOfCharacter :many
-- A character that died keeps no old effect when it lives again.
WITH changed AS (
    DELETE FROM character_effects WHERE character_id = $1 RETURNING *
)
SELECT * FROM changed ORDER BY created_at, id;

-- name: SetCharacterEffectModifiers :exec
UPDATE character_effects SET modifiers = $2 WHERE id = $1;

-- name: SetLastingEffectModifiers :exec
UPDATE combatant_states SET modifiers = $2 WHERE id = $1 AND kind = 'effect';

-- name: DeleteLongRestEffectsOfCampaign :many
-- A long rest ends what lasts until one (SRD 5.1, "Resting"): every character of the table rests.
-- Oldest first.
WITH changed AS (
    DELETE FROM character_effects WHERE campaign_id = $1 AND duration_kind = 'long_rest' RETURNING *
)
SELECT * FROM changed ORDER BY created_at, id;

-- name: ListCombatEffectsOfCharacter :many
-- The effects on a character's combatants in the combats that are not ended.
SELECT cs.* FROM combatant_states cs
JOIN combatants c ON c.id = cs.combatant_id
JOIN encounters e ON e.id = c.encounter_id
WHERE c.character_id = $1 AND cs.kind = 'effect' AND e.status <> 'ended'
ORDER BY cs.created_at, cs.id;

-- name: IsCharacterRaging :one
-- Says one of the character's combatants, in a combat that is not ended, is in a rage.
SELECT EXISTS (
    SELECT 1 FROM combatant_states cs
    JOIN combatants c ON c.id = cs.combatant_id
    JOIN encounters e ON e.id = c.encounter_id
    WHERE c.character_id = $1 AND cs.kind = 'rage' AND e.status <> 'ended'
);

-- name: ListOwnCombatEffectsOfCharacter :many
-- The effects on a character's own combatants in the combats that are not ended: not those of its creatures, whose
-- combatants carry their owner's character_id.
SELECT cs.* FROM combatant_states cs
JOIN combatants c ON c.id = cs.combatant_id
JOIN encounters e ON e.id = c.encounter_id
WHERE c.character_id = $1 AND c.kind = 'player' AND cs.kind = 'effect' AND e.status <> 'ended'
ORDER BY cs.created_at, cs.id;

-- name: ListCombatEffectsOfGroup :many
-- The effects of one casting that a combat holds now (the cast ended while a fight ran), with
-- the character each is on.
SELECT cs.id, cs.combatant_id, cs.encounter_id, c.character_id FROM combatant_states cs
JOIN combatants c ON c.id = cs.combatant_id
JOIN encounters e ON e.id = cs.encounter_id
WHERE cs.group_id = $1 AND cs.kind = 'effect' AND e.status <> 'ended'
ORDER BY cs.created_at, cs.id;

-- name: SetCombatEffectsSource :exec
-- The caster of a casting is in the combat: the effects of the casting that have no source get its combatant.
UPDATE combatant_states
SET source_id = sqlc.arg(source)::UUID
WHERE encounter_id = $1 AND kind = 'effect' AND source_id IS NULL AND group_id = sqlc.arg(cast_id)::UUID;

-- name: FreeCombatEffects :exec
-- The source of effects on others leaves the combat. A row that stays loses it, and a clock anchored on it is anchored on its
-- target. Left as they are, for the caller to end (the foreign key would delete them and leave the bearer's conditions and
-- speed as they were): what lasts until a turn of the leaver's, even under a concentration, and what the leaver held by a
-- concentration that does not go on. It goes on under the row's own cast while that runs, else under the cast the leaver
-- concentrates on, which only a player's character keeps (keeps): the row takes its id. caster_id is the leaver's character.
UPDATE combatant_states AS cs
SET source_id = CASE WHEN cs.source_id = sqlc.arg(leaver)::UUID THEN NULL ELSE cs.source_id END,
    ends_combatant_id = CASE WHEN cs.ends_combatant_id = sqlc.arg(leaver)::UUID THEN cs.combatant_id ELSE cs.ends_combatant_id END,
    group_id = CASE WHEN cs.concentration AND cs.source_id = sqlc.arg(leaver)::UUID THEN (
        SELECT sc.id FROM spell_casts AS sc
        WHERE sc.caster_id = sqlc.narg(caster_id)::UUID AND sc.status = 'active'
          AND (sc.id = cs.group_id OR (sc.concentrating AND sqlc.arg(keeps)::BOOL))
        ORDER BY sc.id = cs.group_id DESC LIMIT 1
    ) ELSE cs.group_id END
WHERE cs.encounter_id = sqlc.arg(encounter_id) AND cs.kind = 'effect' AND cs.combatant_id <> sqlc.arg(leaver)::UUID
  AND (cs.source_id = sqlc.arg(leaver)::UUID OR cs.ends_combatant_id = sqlc.arg(leaver)::UUID)
  AND (cs.ends_combatant_id IS DISTINCT FROM sqlc.arg(leaver)::UUID OR cs.duration_kind NOT IN ('until_start_of_turn_of', 'until_end_of_turn_of'))
  AND (NOT cs.concentration OR cs.source_id IS DISTINCT FROM sqlc.arg(leaver)::UUID OR EXISTS (
        SELECT 1 FROM spell_casts AS sc
        WHERE sc.caster_id = sqlc.narg(caster_id)::UUID AND sc.status = 'active'
          AND (sc.id = cs.group_id OR (sc.concentrating AND sqlc.arg(keeps)::BOOL))
  ));

-- name: DeleteCharacterEffectsOfSpell :many
-- The same spell cast again on a character replaces the first (SRD 5.1, Combining Magical
-- Effects): the effects of the other castings go.
WITH changed AS (
    DELETE FROM character_effects WHERE character_id = $1 AND source_key = $2 AND group_id <> $3 RETURNING *
)
SELECT * FROM changed ORDER BY created_at, id;

-- name: GetLatestRestKindInSession :one
-- The kind ('short' or 'long') of the latest rest the master took in the session. No row:
-- no rest yet. Arcane Recovery is allowed only when it is a short rest.
SELECT (payload ->> 'kind')::TEXT AS kind FROM session_events
WHERE game_session_id = $1 AND kind = 'rest_taken'
ORDER BY seq DESC
LIMIT 1;

-- name: IsAtEndOfShortRest :one
-- Whether a short rest has just ended in the session: its latest rest is a short one and no
-- combat has begun since it (a combat still in setup has no combat_begun event).
SELECT COALESCE((
    SELECT r.payload ->> 'kind' = 'short' AND NOT EXISTS (
        SELECT 1 FROM session_events AS b
        WHERE b.game_session_id = r.game_session_id AND b.kind = 'combat_begun' AND b.seq > r.seq
    )
    FROM session_events AS r
    WHERE r.game_session_id = $1 AND r.kind = 'rest_taken'
    ORDER BY r.seq DESC
    LIMIT 1
), FALSE)::BOOL AS at_end;

-- name: HasSongOfRestSinceLatestRest :one
-- Whether the character already regained the extra die of a bard's Song of Rest since
-- the latest rest the master took in the session: once for each rest.
SELECT EXISTS (
    SELECT 1 FROM session_events AS e
    WHERE e.game_session_id = $1 AND e.kind = 'hit_dice_spent' AND e.character_id = $2
      AND (e.payload ->> 'song_sides') IS NOT NULL
      AND e.seq > COALESCE((SELECT max(r.seq) FROM session_events AS r WHERE r.game_session_id = $1 AND r.kind = 'rest_taken'), 0)
)::BOOL AS sung;

-- name: GetCharacterInspiration :one
-- The Bardic Inspiration die a character holds out of a running combat.
SELECT * FROM character_inspiration WHERE character_id = $1 AND campaign_id = $2;

-- name: ListCharacterInspirationOfCampaign :many
SELECT * FROM character_inspiration WHERE campaign_id = $1 ORDER BY character_id;

-- name: InsertCharacterInspiration :exec
INSERT INTO character_inspiration (character_id, campaign_id, source_character_id, sides, seconds_left, created_at)
VALUES ($1, $2, sqlc.narg(source_character_id), $3, $4, $5)
ON CONFLICT (character_id) DO UPDATE SET source_character_id = EXCLUDED.source_character_id, sides = EXCLUDED.sides, seconds_left = EXCLUDED.seconds_left, created_at = EXCLUDED.created_at;

-- name: DeleteCharacterInspiration :execrows
DELETE FROM character_inspiration WHERE character_id = $1;

-- name: DeleteExpiredCharacterInspiration :many
WITH changed AS (
    DELETE FROM character_inspiration WHERE campaign_id = $1 AND seconds_left <= $2::INT4 RETURNING *
)
SELECT * FROM changed ORDER BY character_id;

-- name: AdvanceCharacterInspiration :many
WITH changed AS (
    UPDATE character_inspiration SET seconds_left = seconds_left - $2::INT4 WHERE campaign_id = $1 RETURNING *
)
SELECT * FROM changed ORDER BY character_id;

-- name: DeleteCharacterInspirationOfCampaign :exec
DELETE FROM character_inspiration WHERE campaign_id = $1;

-- name: InsertInspirationHold :one
-- A d20 roll that waits for the answer about a Bardic Inspiration die, or for the Lucky question
-- of a d20 that shows a 1 (lucky_index, NULL without one). A roll held in a combat also names its
-- combatant and its combat, which own the hold (00255); window_hold says a reaction window held the
-- request first and the roll is the one its replay held (the weapon attack, a contest start or answer,
-- or a Hide), so the hold has a key of its own.
-- favor_spent says the roll was made with the roller's Inspiration, which a retry or the answer reads; favor_prompt_id is the refund prompt
-- that spend opened (NULL when it opened none), which dropping the hold closes.
INSERT INTO inspiration_holds (campaign_id, character_id, user_id, kind, idempotency_key, request, faces, modifier, total, counted, physical, created_at, round, lucky_index, combatant_id, encounter_id, window_hold, indomitable_ask, indomitable_failed, stroke_ask, stroke_failed, reroll_ask, reroll_index, reroll_at_most, reroll_resource, reroll_cost, reroll_source, counted_by, favor_spent, favor_prompt_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, sqlc.narg(combatant_id), sqlc.narg(encounter_id), $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27, sqlc.narg(favor_prompt_id))
RETURNING *;

-- name: GetInspirationHoldByKey :one
SELECT * FROM inspiration_holds WHERE campaign_id = $1 AND idempotency_key = $2;

-- name: GetInspirationHoldOfRoller :one
-- The hold a roller made under a key. The key is the request's, and two members of one group check send the same one: the hold
-- is the roller's own, found by its character or by its combatant. A NULL parameter matches nothing.
SELECT * FROM inspiration_holds
WHERE campaign_id = $1 AND idempotency_key = $2
  AND (character_id = sqlc.narg(character_id) OR combatant_id = sqlc.narg(combatant_id));

-- name: GetInspirationHold :one
SELECT * FROM inspiration_holds WHERE campaign_id = $1 AND id = $2;

-- name: ListOpenInspirationHolds :many
-- The holds that wait for an answer and a roller owns. A combatant owns the holds made for it
-- (combatant_id), and, when a character backs it, the holds made before the column was written
-- (combatant_id NULL, found by the character); a roller out of a combat owns the holds that name
-- no combatant. The creatures and the copies of an NPC share a character_id with the one they
-- came from, so they pass no character: only the combatant owns. A NULL parameter matches nothing. The master's check of an NPC
-- (npc_check) is the NPC's character_id and nobody's roll to answer: it is never one of a roller's holds.
SELECT * FROM inspiration_holds
WHERE answer_key IS NULL
  AND kind <> 'npc_check'
  AND ((encounter_id = sqlc.narg(encounter_id) AND combatant_id = sqlc.narg(combatant_id))
    OR (combatant_id IS NULL AND character_id = sqlc.narg(character_id)))
ORDER BY created_at;

-- name: ListOpenInspirationHoldsOfCampaign :many
-- Every roll of the campaign that waits for an answer, for the master's list and the players' own.
SELECT * FROM inspiration_holds WHERE campaign_id = $1 AND answer_key IS NULL ORDER BY created_at, id;

-- name: ListOpenInspirationHoldsOfEncounter :many
-- Every roll held in the combat that waits for an answer, whichever roll it is, for the combatants' views.
SELECT * FROM inspiration_holds WHERE encounter_id = $1 AND answer_key IS NULL ORDER BY created_at, id;

-- name: ListOpenAttackHolds :many
-- The weapon attacks of the combat that wait for an answer and are kept in inspiration_holds, for
-- the combatants' views. The rolls of the other kinds held in a combat are not part of the view.
SELECT * FROM inspiration_holds WHERE encounter_id = $1 AND kind = 'weapon_attack' AND answer_key IS NULL ORDER BY created_at, id;

-- name: DeleteInspirationHold :many
-- One hold, answered or not. Says whether it spent the character's Inspiration and never got the roll (no answer yet): that
-- spend goes back. Only hold_forget.go calls it. The unanswered question of an attack's roll held its roller's READIED window
-- or opportunity offer: without it they are asked again, so their wait starts at restarted_at (RN-31).
WITH changed AS (
DELETE FROM inspiration_holds
WHERE inspiration_holds.id = sqlc.arg(id)
RETURNING id, campaign_id, character_id, user_id, combatant_id, encounter_id, window_hold, idempotency_key, favor_spent, favor_prompt_id, answer_key, kind
), windows AS (
    UPDATE reaction_windows AS w SET created_at = sqlc.arg(restarted_at)::TIMESTAMPTZ
    FROM changed
    WHERE changed.answer_key IS NULL AND changed.kind IN ('weapon_attack', 'spell_attack')
      AND w.encounter_id = changed.encounter_id AND w.reactor_id = changed.combatant_id AND w.kind = 'readied' AND w.status = 'open'
    RETURNING w.id
), offers AS (
    UPDATE opportunity_offers AS o SET answered_at = sqlc.arg(restarted_at)::TIMESTAMPTZ
    FROM changed
    WHERE changed.answer_key IS NULL AND changed.kind IN ('weapon_attack', 'spell_attack')
      AND o.encounter_id = changed.encounter_id AND o.reactor_id = changed.combatant_id AND o.state = 'pending'
    RETURNING o.id
)
SELECT campaign_id, character_id, user_id, combatant_id, encounter_id, window_hold, idempotency_key, (answer_key IS NULL)::boolean AS unanswered, (favor_spent AND answer_key IS NULL)::boolean AS unsettled_favor, favor_prompt_id FROM changed ORDER BY id;

-- name: DeleteInspirationHoldsOf :many
-- Every hold a roller owns, answered or not (ListOpenInspirationHolds says who owns what). Says which of them spent the
-- character's Inspiration and never got the roll (no answer yet): that spend goes back. Only hold_forget.go calls it.
-- It also drops the character's holds outside a combat (combatant_id IS NULL) when its combatant leaves or the combat ends, and those are
-- refunded too. Not the master's check of an NPC (npc_check): it names the NPC's character, not a roll of its combatant, and the bards
-- still answer it.
WITH changed AS (
DELETE FROM inspiration_holds
WHERE kind <> 'npc_check'
  AND ((encounter_id = sqlc.narg(encounter_id) AND combatant_id = sqlc.narg(combatant_id))
    OR (combatant_id IS NULL AND character_id = sqlc.narg(character_id)))
RETURNING id, campaign_id, character_id, user_id, combatant_id, encounter_id, window_hold, idempotency_key, favor_spent, favor_prompt_id, answer_key
)
SELECT campaign_id, character_id, user_id, combatant_id, encounter_id, window_hold, idempotency_key, (answer_key IS NULL)::boolean AS unanswered, (favor_spent AND answer_key IS NULL)::boolean AS unsettled_favor, favor_prompt_id FROM changed ORDER BY id;

-- name: KeepInspirationHold :one
-- A held roll as an end of turn drops it, for its undo (RestoreInspirationHold): the row, the waits its delete restarts
-- (DeleteInspirationHold), whether the delete gives the Inspiration back, and the refund prompt it closes then.
SELECT jsonb_build_object(
    'hold', to_jsonb(h),
    'windows', (SELECT jsonb_agg(jsonb_build_object('id', w.id, 'at', w.created_at)) FROM reaction_windows w
        WHERE w.encounter_id = h.encounter_id AND w.reactor_id = h.combatant_id AND w.kind = 'readied' AND w.status = 'open'),
    'offers', (SELECT jsonb_agg(jsonb_build_object('id', o.id, 'at', o.answered_at)) FROM opportunity_offers o
        WHERE o.encounter_id = h.encounter_id AND o.reactor_id = h.combatant_id AND o.state = 'pending'),
    'favor', h.favor_spent AND NOT EXISTS (SELECT 1 FROM favor_refund_prompts p WHERE p.id = h.favor_prompt_id AND p.status = 'returned'),
    'prompt', (SELECT p.id FROM favor_refund_prompts p WHERE p.id = h.favor_prompt_id AND p.status = 'open')
)::jsonb AS kept
FROM inspiration_holds h WHERE h.id = $1;

-- name: KeepInspirationHoldsOf :many
-- KeepInspirationHold for every hold that waits for an answer and that the combatants ids or their characters own
-- (ListOpenInspirationHolds says who owns what), for the undo of their removal.
SELECT jsonb_build_object(
    'hold', to_jsonb(h),
    'windows', (SELECT jsonb_agg(jsonb_build_object('id', w.id, 'at', w.created_at)) FROM reaction_windows w
        WHERE w.encounter_id = h.encounter_id AND w.reactor_id = h.combatant_id AND w.kind = 'readied' AND w.status = 'open'),
    'offers', (SELECT jsonb_agg(jsonb_build_object('id', o.id, 'at', o.answered_at)) FROM opportunity_offers o
        WHERE o.encounter_id = h.encounter_id AND o.reactor_id = h.combatant_id AND o.state = 'pending'),
    'favor', h.favor_spent AND NOT EXISTS (SELECT 1 FROM favor_refund_prompts p WHERE p.id = h.favor_prompt_id AND p.status = 'returned'),
    'prompt', (SELECT p.id FROM favor_refund_prompts p WHERE p.id = h.favor_prompt_id AND p.status = 'open')
)::jsonb AS kept
FROM inspiration_holds h
WHERE h.answer_key IS NULL
  AND h.kind <> 'npc_check'
  AND ((h.encounter_id = sqlc.arg(encounter)::UUID AND h.combatant_id = ANY(sqlc.arg(ids)::UUID[]))
    OR (h.combatant_id IS NULL AND h.character_id = ANY(sqlc.arg(characters)::UUID[])))
ORDER BY h.created_at;

-- name: RestoreInspirationHold :one
-- Writes again the held roll KeepInspirationHold kept, under its own id and key. The Inspiration its delete gave back is
-- spent again, and its refund prompt asked again; with none left, the roll comes back without having spent it. A wait that
-- this undo started again (at) keeps its new start (RN-31).
WITH k AS (SELECT sqlc.arg(kept)::jsonb AS j, sqlc.arg(at)::timestamptz AS at),
windows AS (
    UPDATE reaction_windows AS w SET created_at = (x->>'at')::timestamptz
    FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'windows', 'null'::jsonb), '[]'::jsonb)) AS x
    WHERE w.id = (x->>'id')::uuid AND w.created_at <> k.at
    RETURNING w.id
), offers AS (
    UPDATE opportunity_offers AS o SET answered_at = (x->>'at')::timestamptz
    FROM k, jsonb_array_elements(COALESCE(NULLIF(k.j->'offers', 'null'::jsonb), '[]'::jsonb)) AS x
    WHERE o.id = (x->>'id')::uuid AND o.answered_at IS DISTINCT FROM k.at
    RETURNING o.id
), spent AS (
    DELETE FROM character_favor AS f USING k
    WHERE (k.j->>'favor')::boolean AND f.character_id = (k.j->'hold'->>'character_id')::uuid
    RETURNING f.character_id
), prompt AS (
    UPDATE favor_refund_prompts AS p SET status = 'open', answered_at = NULL
    FROM k, spent WHERE p.id = (k.j->>'prompt')::uuid
    RETURNING p.id
)
INSERT INTO inspiration_holds
SELECT (jsonb_populate_record(NULL::inspiration_holds, (k.j->'hold') || jsonb_build_object('favor_spent',
    (k.j->'hold'->>'favor_spent')::boolean AND (NOT (k.j->>'favor')::boolean OR EXISTS (SELECT 1 FROM spent))))).*
FROM k
ON CONFLICT DO NOTHING
RETURNING *;

-- name: AnswerInspirationHold :exec
UPDATE inspiration_holds SET answer_key = $2 WHERE id = $1;

-- name: AnswerInspirationHoldLucky :one
-- The answer to the Lucky question of a held roll: the d20 after it (the faces, the one that
-- counts and the total), the answer's key and the new face (NULL when the player kept the 1).
UPDATE inspiration_holds SET faces = $2, counted = $3, total = $4, lucky_answer_key = $5, lucky_to = $6, counted_by = $7 WHERE id = $1
RETURNING *;

-- name: AnswerInspirationHoldReroll :exec
-- The answer to the reroll's question: the d20 after it (the faces, the one that counts and the total) and the faces that
-- counted before and after (NULL when the player kept the roll), with the answer's key. The roll is closed by the
-- answer_key the settled path writes.
UPDATE inspiration_holds SET faces = $2, counted = $3, total = $4, reroll_answer_key = $5, reroll_from = $6, reroll_to = $7, counted_by = $8 WHERE id = $1;

-- name: AskInspirationHoldIndomitable :exec
-- The save as it stands (after Lucky and the die) failed: the row stays open for Indomitable's question. The
-- die's answer, when there was a die question, is kept with it (die_answer_key, die_used), since the die is spent.
UPDATE inspiration_holds SET indomitable_ask = TRUE, indomitable_failed = $2, die_answer_key = $3, die_used = $4 WHERE id = $1;

-- name: AnswerInspirationHoldIndomitable :exec
-- The answer to Indomitable's question: the d20 after it (the faces, the one that counts and the total) and the
-- d20 that counted before and after (NULL when the player kept the roll), with the answer's key. The roll is
-- closed by the answer_key the settled path writes.
UPDATE inspiration_holds SET faces = $2, counted = $3, total = $4, indomitable_answer_key = $5, indomitable_from = $6, indomitable_to = $7, counted_by = $8 WHERE id = $1;

-- name: AskInspirationHoldStroke :exec
-- The attack or check as it stands (after Lucky and the die) missed or failed: the row stays open for Stroke of Luck's
-- question. The die's answer, when there was a die question, is kept with it (die_answer_key, die_used), as for Indomitable.
UPDATE inspiration_holds SET stroke_ask = TRUE, stroke_failed = $2, die_answer_key = $3, die_used = $4 WHERE id = $1;

-- name: AnswerInspirationHoldStroke :exec
-- The answer to Stroke of Luck's question: the d20 after it (the faces, the one that counts and the total; a check
-- counted as 20, an attack unchanged) and the d20 that counted before (NULL when the player kept the roll), with the
-- answer's key. The roll is closed by the answer_key the settled path writes.
UPDATE inspiration_holds SET faces = $2, counted = $3, total = $4, stroke_answer_key = $5, stroke_from = $6, counted_by = $7 WHERE id = $1;

-- name: DeleteOrphanInspirationHolds :many
-- The held rolls of a character whose die is gone (it ran out): there is nothing left to ask.
-- A roll held in a combat (round set) has its die on the combatant and is forgotten by the
-- round it was held in (outsideRoll) or when the combat ends (dieToCharacters). A roll whose
-- Lucky question, whose reroll question or whose Stroke of Luck question still waits stays: those questions need no die. A check of
-- the master's side (npc_check) waits for the bards' dice, never for the NPC's: it stays. An initiative in a running
-- fight names no round, and its die is on the combatant.
-- Only hold_forget.go calls it.
WITH changed AS (
DELETE FROM inspiration_holds h
WHERE h.campaign_id = $1 AND h.answer_key IS NULL AND h.round IS NULL
  AND (h.lucky_index IS NULL OR h.lucky_answer_key IS NOT NULL)
  AND NOT h.stroke_ask
  AND NOT h.reroll_ask
  AND h.kind <> 'npc_check'
  AND NOT EXISTS (SELECT 1 FROM character_inspiration d WHERE d.character_id = h.character_id)
  AND NOT (h.kind = 'initiative' AND EXISTS (SELECT 1 FROM combatants c JOIN encounters e ON e.id = c.encounter_id
    WHERE c.character_id = h.character_id AND c.kind = 'player' AND c.inspiration_sides IS NOT NULL AND e.status = 'active'))
RETURNING h.id, h.campaign_id, h.character_id, h.user_id, h.combatant_id, h.encounter_id, h.window_hold, h.idempotency_key, h.favor_spent, h.favor_prompt_id, h.answer_key
)
SELECT campaign_id, character_id, user_id, combatant_id, encounter_id, window_hold, idempotency_key, (answer_key IS NULL)::boolean AS unanswered, (favor_spent AND answer_key IS NULL)::boolean AS unsettled_favor, favor_prompt_id FROM changed ORDER BY id;

-- name: InsertHitRider :one
-- A rider a monk's hit offers (combat_riders.go).
INSERT INTO hit_riders (encounter_id, attacker_id, target_id, kind, round, created_at, action_key, pending_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: DeleteHitRidersOfPending :exec
-- The offers the landing of a damage opened go when that damage is undone.
DELETE FROM hit_riders WHERE pending_id = $1;

-- name: CountHitRidersOfPending :one
-- Whether the damage already opened an offer of the kind, a creature's rider or a reminder: one damage offers each once.
SELECT count(*) FROM hit_riders WHERE pending_id = $1 AND kind = $2;

-- name: GetHitRider :one
SELECT * FROM hit_riders WHERE encounter_id = $1 AND id = $2;

-- name: ListHitRiders :many
-- Two effects of one hit have one created_at: the key of each keeps them in one order, hit after hit.
SELECT * FROM hit_riders WHERE encounter_id = $1 ORDER BY created_at, action_key, id;

-- name: UseHitRider :exec
UPDATE hit_riders SET used = true, choice = $3 WHERE encounter_id = $1 AND id = $2;

-- name: InsertFeatureHitRider :exec
-- The offer a feature's push, pull or lasting effect opens on a hit (play/riders). action_key is the rider's key,
-- pending_id the hit's damage and turn_key the turn it lasts.
INSERT INTO hit_riders (encounter_id, attacker_id, target_id, kind, round, created_at, action_key, pending_id, turn_key)
VALUES ($1, $2, $3, 'feature', $4, $5, $6, $7, $8);

-- name: CloseHitRidersOfTurn :many
-- A once-a-turn rider was applied: the other offers of it that the attacker has open in the turn close. The ids are
-- what the undo of the answer opens again.
WITH changed AS (
    UPDATE hit_riders SET used = true
    WHERE encounter_id = $1 AND attacker_id = $2 AND action_key = $3 AND turn_key = $4 AND NOT used
    RETURNING id
)
SELECT id FROM changed ORDER BY id;

-- name: ReopenHitRiders :exec
-- The undo of an answer: the offer and the ones it closed are open again.
UPDATE hit_riders SET used = false, choice = NULL WHERE encounter_id = $1 AND id = ANY(sqlc.arg(ids)::uuid[]);

-- name: ListFreeRollEvents :many
-- The free dice roller's rolls of the session (MR-052), newest first. A player's list asks for
-- only_table: a roll is the table's when its payload says "secret": false, so an event without the
-- key is never shown to a player (the master's secret rolls are the master's alone, RN-10).
SELECT id, actor_user_id, payload, created_at FROM session_events
WHERE game_session_id = $1 AND kind = 'free_roll_rolled'
  AND (NOT sqlc.arg(only_table)::BOOL OR payload->>'secret' = 'false')
ORDER BY seq DESC
LIMIT $2;

-- name: ListUserFreeRollEvents :many
-- The rolls one user made in the session, newest first: the master's secret ones included, since
-- only the master makes them.
SELECT id, actor_user_id, payload, created_at FROM session_events
WHERE game_session_id = $1 AND kind = 'free_roll_rolled' AND actor_user_id = $2
ORDER BY seq DESC
LIMIT $3;

-- name: SetCombatantCreatureSpent :exec
-- What the combatant's stat block has spent: JSON {"<key>": N}.
UPDATE combatants SET creature_spent = $2 WHERE id = $1;

-- name: GetCombatantCreatureSpent :one
-- What the combatant's stat block has spent now (JSON), read inside the change's
-- transaction so two spends in one change add up.
SELECT creature_spent FROM combatants WHERE id = $1;

-- name: SetTableScreenChoice :one
-- The master's choice for the TV; the caller holds the session's lock and has checked the
-- revision. It writes these three columns and nothing else.
UPDATE game_sessions
SET tv_mirror = sqlc.arg(tv_mirror), tv_pin = sqlc.arg(tv_pin), tv_choice_revision = tv_choice_revision + 1
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: LockSessionForHints :one
-- The first statement of Service.tx: it takes the session's row lock until the transaction ends, so the writes of one
-- session take turns in the same order (GetOpenGameSessionForUpdate takes the same lock).
SELECT id FROM game_sessions WHERE id = $1 FOR UPDATE;

-- name: BumpHintSeq :one
-- A write that told the live streams something adds 1 to the session's number, in the same transaction as the write
-- (Service.tx), which holds the row's lock already (LockSessionForHints).
UPDATE game_sessions SET hint_seq = hint_seq + 1 WHERE id = $1 RETURNING hint_seq;

-- name: GetHintSeq :one
-- The session's number now: a read of one row by its primary key.
SELECT hint_seq FROM game_sessions WHERE id = $1;

-- name: ListCampaignFavor :many
-- Who has the Inspiration in the campaign. The names come from the characters module's link, not a join.
SELECT * FROM character_favor WHERE campaign_id = $1 ORDER BY created_at, character_id;

-- name: InsertCharacterFavor :one
-- No row comes back when the character already has it.
INSERT INTO character_favor (character_id, campaign_id, granted_by_user_id)
VALUES ($1, $2, sqlc.narg(granted_by_user_id))
ON CONFLICT (character_id) DO NOTHING
RETURNING *;

-- name: SpendCharacterFavor :one
-- Takes the character's Inspiration; no row comes back when it has none, so of two spends only one wins.
DELETE FROM character_favor WHERE character_id = $1 AND campaign_id = $2 RETURNING character_id;

-- name: HasCharacterFavor :one
-- Says the character has the Inspiration, without taking it: a roll a reaction window holds is checked against it, and the replay spends it.
SELECT EXISTS (SELECT 1 FROM character_favor WHERE character_id = $1 AND campaign_id = $2);

-- name: InsertFavorPass :one
-- No row comes back when the giver already has a pending pass (the partial unique index): the ask is refused PASS_PENDING. A retry of
-- the same key finds its row with GetFavorPassByAskKey first.
INSERT INTO favor_passes (campaign_id, game_session_id, from_character_id, to_character_id, asked_by_user_id, ask_key)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT DO NOTHING
RETURNING *;

-- name: GetFavorPass :one
SELECT * FROM favor_passes WHERE id = $1 AND campaign_id = $2;

-- name: GetFavorPassByAskKey :one
SELECT * FROM favor_passes WHERE campaign_id = $1 AND ask_key = $2;

-- name: GetFavorPassByClosedKey :one
SELECT * FROM favor_passes WHERE campaign_id = $1 AND closed_key = $2;

-- name: ListPendingFavorPasses :many
-- Every pending pass of the campaign, oldest first: the master's list.
SELECT * FROM favor_passes WHERE campaign_id = $1 AND status = 'pending' ORDER BY created_at, id;

-- name: ListPendingFavorPassesOfGivers :many
-- The pending passes asked from these characters: a player reads their own asks.
SELECT * FROM favor_passes WHERE campaign_id = $1 AND status = 'pending' AND from_character_id = ANY(sqlc.arg(from_character_ids)::uuid[]) ORDER BY created_at, id;

-- name: GetPendingFavorPassOfGiver :one
SELECT * FROM favor_passes WHERE from_character_id = $1 AND status = 'pending';

-- name: CloseFavorPass :one
-- Closes a pass that is still pending; no row comes back when another call closed it first, so of two answers only one wins.
UPDATE favor_passes SET status = sqlc.arg(status), closed_key = sqlc.arg(closed_key), closed_at = now()
WHERE id = sqlc.arg(id) AND campaign_id = sqlc.arg(campaign_id) AND status = 'pending'
RETURNING *;

-- name: CloseFavorPassesOfSession :many
-- The end of a session cancels every pass still pending in it. The closed rows come back for the events.
WITH changed AS (
    UPDATE favor_passes SET status = 'canceled', closed_at = now()
    WHERE game_session_id = $1 AND status = 'pending'
    RETURNING *
)
SELECT * FROM changed ORDER BY created_at, id;

-- name: InsertFavorRefundPrompt :one
INSERT INTO favor_refund_prompts (campaign_id, game_session_id, character_id, roll_label_pt, hidden_sources)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetFavorRefundPrompt :one
SELECT * FROM favor_refund_prompts WHERE id = $1 AND campaign_id = $2;

-- name: GetFavorRefundPromptByAnswerKey :one
SELECT * FROM favor_refund_prompts WHERE campaign_id = $1 AND answer_key = $2;

-- name: ListOpenFavorRefundPrompts :many
-- The master's questions that wait, oldest first.
SELECT * FROM favor_refund_prompts WHERE campaign_id = $1 AND status = 'open' ORDER BY created_at, id;

-- name: AnswerFavorRefundPrompt :one
-- Answers a prompt that is still open; no row comes back when another call answered it first.
UPDATE favor_refund_prompts SET status = sqlc.arg(status), answer_key = sqlc.arg(answer_key), answered_at = now()
WHERE id = sqlc.arg(id) AND campaign_id = sqlc.arg(campaign_id) AND status = 'open'
RETURNING *;

-- name: KeepFavorRefundPrompt :execrows
-- The roll a prompt belongs to is gone (undone, or its held roll forgotten): the Inspiration it spent went back, so the prompt closes as kept.
-- Only that prompt, by its id: a prompt that is not open any more (answered, or closed with its session) stays as it is.
UPDATE favor_refund_prompts SET status = 'kept', answered_at = now()
WHERE id = $1 AND campaign_id = $2 AND status = 'open';

-- name: CloseFavorRefundPromptsOfSession :many
-- The end of a session keeps spent the Inspiration of every prompt still open in it.
WITH changed AS (
    UPDATE favor_refund_prompts SET status = 'kept', answered_at = now()
    WHERE game_session_id = $1 AND status = 'open'
    RETURNING *
)
SELECT * FROM changed ORDER BY created_at, id;

-- name: EncounterHasRiders :one
-- Whether any combatant of the combat sits on a mount: the cheap check before the scans that look for a mount's rider.
SELECT EXISTS (SELECT 1 FROM combatants WHERE encounter_id = $1 AND mounted_on_id IS NOT NULL);

-- name: RollModeAskedFromOtherDistance :one
-- Whether a request for a roll mode was asked from another distance than this one, in a combat without a map
-- (useModeRequest). A request whose event says no distance accepts any.
SELECT EXISTS (
  SELECT 1 FROM session_events
  WHERE encounter_id = $1 AND kind = 'roll_mode_requested' AND payload->>'request_id' = sqlc.arg(request_id)::TEXT
    AND payload->>'distance' <> sqlc.arg(distance)::TEXT
);

-- name: GetPendingDamageCaster :one
-- The caster named by the line of a damage that a zone or an effect rolled, and that waited for the master.
SELECT (payload->'lasting'->>'caster')::TEXT AS caster FROM session_events
WHERE encounter_id = $1 AND payload->>'pending_id' = sqlc.arg(pending_id)::TEXT AND payload->'lasting'->>'caster' IS NOT NULL
ORDER BY seq DESC
LIMIT 1;
