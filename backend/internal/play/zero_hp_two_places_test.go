package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The counts of a character's death saves stand in two places, its combatant and its vitals. They are the same after every
// write that leaves the character at 0 hit points (SRD 5.1, "Dropping to 0 Hit Points").

// wantSameCounts reads Toren's two rows and checks that, at 0 hit points, both hold these counts.
func wantSameCounts(t *testing.T, a *armed, step string, successes, failures int32) {
	t.Helper()
	var s, f, keptS, keptF, hp int32
	if err := a.h.pool.QueryRow(t.Context(), `
		SELECT c.death_successes, c.death_failures, v.death_successes, v.death_failures, v.hit_points_current
		FROM combatants AS c JOIN character_vitals AS v ON v.character_id = c.character_id
		WHERE c.id = $1`, a.id(t, "Toren")).Scan(&s, &f, &keptS, &keptF, &hp); err != nil {
		t.Fatalf("%s: read the counts: %v", step, err)
	}
	if hp != 0 {
		t.Fatalf("%s: Toren has %d hit points, want 0", step, hp)
	}
	if s != keptS || f != keptF {
		t.Errorf("%s: the combatant has %d and %d, the character %d and %d", step, s, f, keptS, keptF)
	}
	if s != successes || f != failures {
		t.Errorf("%s: the counts = %d successes and %d failures, want %d and %d", step, s, f, successes, failures)
	}
}

// exhaustedToDeath takes Toren, above 0 hit points, from exhaustion 5 to 6; the master does not confirm the death.
func exhaustedToDeath(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	for _, l := range []struct{ to, from int32 }{{5, 0}, {6, 5}} {
		if _, err := a.setExhaustion(t, e, "Toren", l.to, l.from, l.to == 6); err != nil {
			t.Fatalf("SetExhaustion(%d) error = %v", l.to, err)
		}
	}
	wantCounts(t, a, 0, 3)
}

// wantDeadToren checks that the master is asked to confirm Toren's death and that no healing works on him.
func wantDeadToren(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	if got := combatantState(a.get(t, a.master), "Toren"); got != playv1.CombatantState_COMBATANT_STATE_DYING {
		t.Errorf("Toren's state for the master = %v, want DYING", got)
	}
	a.passTo(t, e, "Brisa")
	_, err := a.cast(t, a.bia, e, "Brisa", cureWounds, slotOfLevel(1), a.at(t, "Toren"), noCastRoll)
	wantBlockedBy(t, "a healing", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_DEAD)
}

// A fall at exhaustion 6, which is death, leaves three failures with the combatant and with the character, so the next fight
// asks the master to confirm the death too.
func TestZeroHPAFallAtExhaustionSixIsDeathInTheNextFightToo(t *testing.T) {
	t.Parallel()
	a, e := keptStart(t)
	a.correct(t, a.toren, hpIs(1))
	exhaustedToDeath(t, a, e)
	bowBlow(t, a, e, 3)
	wantSameCounts(t, a, "after the blow", 0, 3)
	wantDeadToren(t, a, e)
	e = nextFight(t, a, e)
	wantSameCounts(t, a, "in the second fight", 0, 3)
	wantDeadToren(t, a, e)
	confirmToren(t, a, e)
}

// The undo of that fall puts back what each place had: the combatant its three failures, and the character, above 0 hit
// points, none.
func TestZeroHPTheUndoOfAFallAtExhaustionSixRestoresBothPlaces(t *testing.T) {
	t.Parallel()
	a, e := keptStart(t)
	a.correct(t, a.toren, hpIs(1))
	exhaustedToDeath(t, a, e)
	bowBlow(t, a, e, 3)
	undoLast(t, a, e)
	wantCounts(t, a, 0, 3)
	var kept int32
	if err := a.h.pool.QueryRow(t.Context(), `SELECT death_successes + death_failures FROM character_vitals WHERE character_id = $1`, a.toren.GetId()).Scan(&kept); err != nil || kept != 0 {
		t.Errorf("the counts kept above 0 hit points = %d, %v; want none", kept, err)
	}
	bowBlow(t, a, e, 3, ruleActionUsed) // the undo gave back the damage, not the action
	wantSameCounts(t, a, "after the blow made again", 0, 3)
}

// The two places agree after each of the roads the table lists; a road it does not list is not tested here.
func TestZeroHPTheTwoPlacesOfTheCountsAgreeOnEachRoad(t *testing.T) {
	t.Parallel()
	for name, road := range map[string]func(t *testing.T, a *armed, e *playv1.Encounter){
		"the master's correction, again and again": func(t *testing.T, a *armed, _ *playv1.Encounter) {
			t.Helper()
			a.correct(t, a.toren, hpIs(0))
			wantSameCounts(t, a, "the fall", 0, 0)
			withCounts(t, a, 1, 2)
			a.correct(t, a.toren, hpIs(4))
			a.correct(t, a.toren, hpIs(0))
			wantSameCounts(t, a, "the second fall", 0, 0)
		},
		"blows and death saves": func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.correct(t, a.toren, hpIs(1))
			bowBlow(t, a, e, 3)
			wantSameCounts(t, a, "the blow", 0, 0)
			torenSaves(t, a, e, 12, 5)
			wantSameCounts(t, a, "the saves", 1, 1)
			bowBlow(t, a, e, 3)
			wantSameCounts(t, a, "the blow at 0", 1, 2)
			undoLast(t, a, e)
			wantSameCounts(t, a, "the undo of the blow", 1, 1)
			undoLast(t, a, e)                                     // the damage's roll
			bowBlow(t, a, e, torenMax(t, a), ruleActionUsed)      // the attack itself stands, so the action is spent
			wantSameCounts(t, a, "the blow of the maximum", 0, 3) // killed outright: no success is left
		},
		"a blow that kills outright": func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.correct(t, a.toren, hpIs(1))
			bowBlow(t, a, e, 1+torenMax(t, a))
			wantSameCounts(t, a, "the blow", 0, 3)
		},
		"a stable character": func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			torenSaves(t, a, e, 12, 12, 12)
			wantSameCounts(t, a, "stable", 3, 0)
			bowBlow(t, a, e, 3)
			wantSameCounts(t, a, "the blow", 0, 1)
			undoLast(t, a, e)
			wantSameCounts(t, a, "the undo", 3, 0)
		},
		"a heal taken back": func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			torenSaves(t, a, e, 5, 5)
			a.passTo(t, e, "Brisa")
			healToren(t, a, e)
			undoLast(t, a, e)
			wantSameCounts(t, a, "the undo of the heal", 0, 2)
		},
		"Aid taken back": func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			torenSaves(t, a, e, 5, 5)
			a.passTo(t, e, "Brisa")
			a.mustCast(t, a.bia, e, "Brisa", aidSpell, slotOfLevel(2), a.at(t, "Toren"), noCastRoll)
			undoLast(t, a, e)
			wantSameCounts(t, a, "the undo of Aid", 0, 2)
		},
		"Spare the Dying": func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			torenSaves(t, a, e, 5, 5)
			a.passTo(t, e, "Brisa")
			a.mustCast(t, a.bia, e, "Brisa", spareDying, nil, a.at(t, "Toren"), noCastRoll)
			wantSameCounts(t, a, "the cast", 3, 0)
			undoLast(t, a, e)
			wantSameCounts(t, a, "the undo", 0, 2)
		},
		"exhaustion 6 at 0 hit points": func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			torenSaves(t, a, e, 5)
			exhaustedToDeath(t, a, e)
			wantSameCounts(t, a, "the level", 0, 3)
			nextFight(t, a, e)
			wantSameCounts(t, a, "the next fight", 0, 3)
		},
		"a fall at exhaustion 6 after a correction": func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.correct(t, a.toren, hpIs(0))
			exhaustedToDeath(t, a, e)
			a.correct(t, a.toren, hpIs(3))
			a.correct(t, a.toren, hpIs(0))
			wantSameCounts(t, a, "the fall", 0, 3)
		},
		"exhaustion 6 in one fight and the fall in the next": func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.correct(t, a.toren, hpIs(1))
			exhaustedToDeath(t, a, e)
			e = nextFight(t, a, e)
			bowBlow(t, a, e, 3)
			wantSameCounts(t, a, "the fall", 0, 3)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := keptStart(t)
			road(t, a, e)
		})
	}
}

// A trap's damage is a road of its own.
func TestZeroHPTheTwoPlacesOfTheCountsAgreeAfterATrapsDamage(t *testing.T) {
	t.Parallel()
	r, d := trapOnToren(t, true, 1)
	zeroHPApply(t, r.armed, r.get(t, r.master), d.GetId(), 3)
	wantSameCounts(t, r.armed, "the trap's damage", 0, 0)
}
