package play

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/PuraFome/meuRPG/backend/internal/platform/undotest"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The copy of who leaves a running fight (KeepLeavers) and its way back (RestoreLeavers), on both databases (#2087).

// aRowOfEach writes one row of each table that hangs on a combatant, $1 the one who leaves: what the copy must hold.
// $2 is another combatant, who rides $1, $3 the encounter, $4 the character of $1, $5 the campaign, $6 the session.
var aRowOfEach = []string{
	`UPDATE combatants SET mounted_on_id = $1, airborne = true WHERE id = $2`,
	`INSERT INTO pending_damages (encounter_id, attacker_id, target_id, attack_key, status, critical, dice_count, dice_sides, dice_bonus, damage_type, amount, created_at)
		VALUES ($3, $2, $1, 'item:club', 'applied', false, 1, 4, 0, 'damage:bludgeoning', 3, now())`,
	// One the leaver dealt, with a JSON null in a column that takes no NULL.
	`INSERT INTO pending_damages (encounter_id, attacker_id, target_id, attack_key, status, critical, dice_count, dice_sides, dice_bonus, damage_type, amount, part_rolls, created_at)
		VALUES ($3, $1, $2, 'item:club', 'applied', false, 1, 4, 0, 'damage:bludgeoning', 2, 'null'::jsonb, now())`,
	`INSERT INTO combatant_states (encounter_id, combatant_id, source_id, ends_combatant_id, kind, started_round, created_at, group_id, source_key, source_kind, concentration, condition_keys, modifiers, duration_kind, player_visible, audience)
		VALUES ($3, $2, $1, $1, 'effect', 1, now(), gen_random_uuid(), 'spell:bless', 'spell', true, ARRAY['condition:paralyzed'], '[{"a": 1.5}]', 'concentration', true, 'all')`,
	`INSERT INTO spell_zones (encounter_id, owner_id, spell_key, cast_id, slot_level, origin_col, origin_row, squares, concentration, started_round, created_at)
		VALUES ($3, $1, 'spell:web', 'x', 2, 3, 3, '[3, 4]', true, 1, now())`,
	`INSERT INTO readied_actions (encounter_id, combatant_id, target_id, round, trigger_text, kind, action_key, created_at) VALUES ($3, $2, $1, 1, 'se vier', 'attack', 'item:club', now())`,
	`INSERT INTO combat_holds (grappled_id, encounter_id, grappler_id, escape_dc, created_at) VALUES ($1, $3, $2, 12, now())`,
	`INSERT INTO combat_hiding (hider_id, observer_id, encounter_id, noticed, total, passive, created_at) VALUES ($1, $2, $3, false, 15, 10, now())`,
	`INSERT INTO combat_hide_attempts (encounter_id, hider_id, status, roll, round, created_at) VALUES ($3, $1, 'applied', '{"faces": [12]}', 1, now())`,
	`INSERT INTO hidden_reveals (encounter_id, caster_id, spell_key, combatant_ids, origin_col, origin_row, squares, seq, created_at) VALUES ($3, $1, 'spell:web', ARRAY[$2::TEXT], 1, 1, ARRAY[1, 2], 1, now())`,
	`INSERT INTO combat_helps (game_session_id, encounter_id, kind, helper_character_id, ally_character_id, target_id, helper_combatant_id, ally_combatant_id, created_at) VALUES ($6, $3, 'attack', $4, $4, $1, $2, $2, now())`,
	`INSERT INTO combat_surprised (combatant_id, encounter_id, created_at) VALUES ($1, $3, now())`,
	`INSERT INTO combat_contests (encounter_id, kind, purpose, initiator_id, defender_id, status, round, created_at) VALUES ($3, 'contest', 'shove', $1, $2, 'closed', 1, now())`,
	`INSERT INTO hit_riders (encounter_id, attacker_id, target_id, kind, round, created_at) VALUES ($3, $1, $2, 'creature', 1, now())`,
	`INSERT INTO roll_holds (encounter_id, combatant_id, idempotency_key, request, face, round, created_at) VALUES ($3, $1, 'k', '\x00ff10', 4, 1, now())`,
	`INSERT INTO roll_mode_requests (encounter_id, combatant_id, target_id, attack_key, suggested_mode, requested_mode, status, reason, created_at) VALUES ($3, $1, $2, 'item:club', 'normal', 'advantage', 'closed', 'do alto', now())`,
	`INSERT INTO opportunity_offers (encounter_id, move_id, mover_id, reactor_id, attack_pending_id, state, created_at) SELECT $3, gen_random_uuid(), $2, $1, id, 'attacked', now() FROM pending_damages WHERE target_id = $1`,
	`INSERT INTO reaction_windows (encounter_id, group_id, kind, status, reactor_id, pending_damage_id, trigger, created_at) SELECT $3, gen_random_uuid(), 'shield', 'answered', $1, id, '{"n": 7}', now() FROM pending_damages WHERE target_id = $1`,
	`INSERT INTO reaction_holds (encounter_id, group_id, kind, actor_id, actor_user_id, actor_is_master, request, created_at) VALUES ($3, gen_random_uuid(), 'attack', $1, gen_random_uuid(), true, '\x0102', now())`,
	// An answered window of the leaver's own held action, whose reactor stays.
	`INSERT INTO reaction_windows (encounter_id, group_id, kind, status, reactor_id, hold_id, trigger, created_at)
		SELECT $3, group_id, 'cutting_words', 'answered', $2, id, '{}', now() FROM reaction_holds WHERE actor_id = $1`,
	`INSERT INTO character_effects (campaign_id, character_id, group_id, source_key, source_kind, duration_kind, condition_keys, created_at) VALUES ($5, $4, gen_random_uuid(), 'spell:bless', 'spell', 'until_dismissed', ARRAY['condition:prone'], now())`,
	`INSERT INTO character_inspiration (character_id, campaign_id, sides, seconds_left) VALUES ($4, $5, 8, 60)`,
	`INSERT INTO spell_casts (campaign_id, game_session_id, caster_id, spell_key, status, started_at, roll_faces) VALUES ($5, $6, $4, 'spell:bless', 'active', now(), ARRAY[1, 2])`,
}

// copyRead are the tables of the copy and the rows that name them, as text.
func (a *armed) copyRead(t *testing.T, tables []string) []string {
	t.Helper()
	names := undotest.NewNames()
	out := undotest.Lines{}
	for _, table := range tables {
		if err := undotest.RowLines(t.Context(), a.h.pool, names, table, &out); err != nil {
			t.Fatal(err)
		}
	}
	return append(out.State, out.Times...)
}

// writeARowOfEach writes the rows of aRowOfEach on the leaver, with the other and the leaver's character.
func (a *armed) writeARowOfEach(t *testing.T, leaver, other, encounter, character string) {
	t.Helper()
	var session string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT game_session_id FROM encounters WHERE id = $1`, encounter).Scan(&session); err != nil {
		t.Fatal(err)
	}
	for i, q := range aRowOfEach {
		// Each statement names the six arguments, so that all of them have a type.
		if _, err := a.h.pool.Exec(t.Context(), `WITH args AS (SELECT $1::UUID, $2::UUID, $3::UUID, $4::UUID, $5::UUID, $6::UUID) `+q, leaver, other, encounter, character, a.campaignID, session); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
	}
}

func TestTheCopyOfWhoLeavesHoldsARowOfEveryTableAndGivesItBack(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.closeFight(t)
	ctx, pool := t.Context(), a.h.pool
	leaver, other, character := a.id(t, "Toren"), a.id(t, "Goblin"), a.toren.GetId()
	a.writeARowOfEach(t, leaver, other, e.GetId(), character)
	q, who := playdb.New(pool), []string{character}
	raw, err := q.KeepLeavers(ctx, playdb.KeepLeaversParams{Ids: []string{leaver}, Encounter: e.GetId(), Characters: who})
	if err != nil {
		t.Fatalf("KeepLeavers() error = %v", err)
	}
	var kept map[string][]json.RawMessage
	if err := json.Unmarshal(raw, &kept); err != nil {
		t.Fatal(err)
	}
	var tables []string
	for table, rows := range kept {
		want := max(1, map[string]int{"pending_damages": 2, "reaction_windows": 2}[table])
		if len(rows) != want {
			t.Errorf("the copy holds %d rows of %s, want %d", len(rows), table, want)
		}
		if table != "riders" { // who stays and rode the leaver: no table of its own
			tables = append(tables, table)
		}
	}
	if len(kept["riders"]) != 1 {
		t.Errorf("the copy holds %d riders, want 1", len(kept["riders"]))
	}
	slices.Sort(tables)
	a.wantEveryTableOfACombatant(t, tables)

	// The copy keeps the JSON null as an empty list, which is what comes back.
	if _, err := pool.Exec(ctx, `UPDATE pending_damages SET part_rolls = '[]' WHERE part_rolls = 'null'::jsonb`); err != nil {
		t.Fatal(err)
	}
	before := a.copyRead(t, tables)
	if _, err := pool.Exec(ctx, `DELETE FROM combatants WHERE id = $1`, leaver); err != nil {
		t.Fatal(err)
	}
	if err := q.ClearForLeavers(ctx, playdb.ClearForLeaversParams{Kept: raw, Characters: who}); err != nil {
		t.Fatalf("ClearForLeavers() error = %v", err)
	}
	if err := q.RestoreLeavers(ctx, playdb.RestoreLeaversParams{Kept: raw, At: time.Now()}); err != nil {
		t.Fatalf("RestoreLeavers() error = %v", err)
	}
	// The delete emptied the rider's seat; with its flag off too, only PutBackKept can set both.
	if _, err := pool.Exec(ctx, `UPDATE combatants SET airborne = false WHERE id = $1`, other); err != nil {
		t.Fatal(err)
	}
	if err := q.PutBackKept(ctx, playdb.PutBackKeptParams{Kept: raw, At: time.Now()}); err != nil {
		t.Fatalf("PutBackKept() error = %v", err)
	}
	if diff := undotest.Difference(before, a.copyRead(t, tables)); len(diff) != 0 {
		t.Errorf("the rows written back differ:\n%v", diff)
	}
}

// wantEveryTableOfACombatant fails when a table with a foreign key to a combatant is not in the copy. The held rolls have a
// copy of their own (KeepInspirationHold).
func (a *armed) wantEveryTableOfACombatant(t *testing.T, tables []string) {
	t.Helper()
	rows, err := a.h.pool.Query(t.Context(), `SELECT DISTINCT r.relname::TEXT FROM pg_constraint c JOIN pg_class r ON r.oid = c.conrelid
		JOIN pg_class f ON f.oid = c.confrelid WHERE c.contype = 'f' AND f.relname = 'combatants' ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			t.Fatal(err)
		}
		n++
		if table != "inspiration_holds" && !slices.Contains(tables, table) {
			t.Errorf("%s hangs on a combatant and is not in the copy (KeepLeavers)", table)
		}
	}
	if n < 18 {
		t.Errorf("%d tables hang on a combatant, want at least 18: the query reads nothing", n)
	}
}
