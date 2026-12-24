package migrations

import (
	"fmt"
	"testing"
)

// TestCombatantCommandedMigration: 00388 gives a combatant the columns of a creature that acts with its owner's bonus action,
// with defaults that leave every old row as it was, adds the turn state "commanded", and coming down turns the rows with that
// state into "ended" before the old check comes back.
func TestCombatantCommandedMigration(t *testing.T) {
	t.Parallel()
	db := freshDatabase(t)
	ctx := t.Context()
	provider, err := NewTestProvider(ctx, db)
	if err != nil {
		t.Fatalf("NewProvider() error = %v", err)
	}
	if _, err := provider.UpTo(ctx, 387); err != nil {
		t.Fatalf("UpTo(387) error = %v", err)
	}
	scan := func(query string, dest ...any) {
		t.Helper()
		if err := db.QueryRowContext(ctx, query).Scan(dest...); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	var user, campaign, session, character, encounter, row string
	scan(`INSERT INTO users DEFAULT VALUES RETURNING id`, &user)
	scan(fmt.Sprintf(`INSERT INTO campaigns (name, xp_mode, created_by) VALUES ('Torre de Vidro', 'enemies', '%s') RETURNING id`, user), &campaign)
	scan(fmt.Sprintf(`INSERT INTO game_sessions (campaign_id, session_number, started_at) VALUES ('%s', 1, now()) RETURNING id`, campaign), &session)
	scan(fmt.Sprintf(`INSERT INTO characters (campaign_id, kind, name, sheet, master_user_id, created_at, updated_at)
		VALUES ('%s', 'minion', 'Canhão', '{}', '%s', now(), now()) RETURNING id`, campaign, user), &character)
	scan(fmt.Sprintf(`INSERT INTO encounters (game_session_id, name, status, grid_columns, grid_rows, created_at, mode)
		VALUES ('%s', 'No mapa', 'ended', 20, 10, now(), 'grid') RETURNING id`, session), &encounter)
	scan(fmt.Sprintf(`INSERT INTO combatants (encounter_id, character_id, label, kind, hidden, initiative_bonus, order_index, speed_ft, created_at, hp_current, hp_max, hp_temp)
		VALUES ('%s', '%s', 'Canhão', 'npc', false, 0, 0, 30, now(), 7, 7, 0) RETURNING id`, encounter, character), &row)
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`UPDATE combatants SET turn_state = 'commanded' WHERE id = '%s'`, row)); err == nil {
		t.Error("the state commanded was accepted before 00388")
	}

	if _, err := provider.UpTo(ctx, 388); err != nil {
		t.Fatalf("UpTo(388) error = %v", err)
	}
	var onBonus, commanded bool
	var rangeFt *int32
	var stays string
	scan(fmt.Sprintf(`SELECT acts_on_owner_bonus, command_range_ft, commanded, stays_pt FROM combatants WHERE id = '%s'`, row), &onBonus, &rangeFt, &commanded, &stays)
	if onBonus || rangeFt != nil || commanded || stays != "" {
		t.Errorf("an old row = on bonus %v, range %v, commanded %v, stays %q; want false, none, false, empty", onBonus, rangeFt, commanded, stays)
	}
	exec(t, db, fmt.Sprintf(`UPDATE combatants SET turn_state = 'commanded', acts_on_owner_bonus = true, command_range_ft = 60, commanded = true, stays_pt = 'Fica por até 1 hora.' WHERE id = '%s'`, row))

	if _, err := provider.DownTo(ctx, 387); err != nil {
		t.Fatalf("DownTo(387) error = %v", err)
	}
	var state string
	scan(fmt.Sprintf(`SELECT turn_state FROM combatants WHERE id = '%s'`, row), &state)
	if state != "ended" {
		t.Errorf("turn_state after the Down = %q, want ended", state)
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`UPDATE combatants SET turn_state = 'commanded' WHERE id = '%s'`, row)); err == nil {
		t.Error("the state commanded was accepted after the Down")
	}
	if _, err := provider.UpTo(ctx, 388); err != nil {
		t.Fatalf("second UpTo(388) error = %v", err)
	}
}
