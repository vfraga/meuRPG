package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Barkskin's floor against weapon and spell attacks, its concentration and its undo.
// The fixture is newBarkers (lasting_effects_barkskin_helpers_test.go).

// Toren's own 12 would be hit by a total of 15; with the floor only 16 reaches him.
func TestBarkskinMakesAWeaponAttackNeedSixteen(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	e := a.barkFight(t, "Toren")
	wantSwing(t, "one short", a.goblinSwings(t, e, "Toren", 11), barkFloor, false)
	wantSwing(t, "on the floor", a.goblinSwings(t, e, "Toren", 12), barkFloor, true)
}

// Pensantus's Acid Arrow has +7: a d20 of 8 totals 15, of 9 totals 16.
func TestBarkskinMakesASpellAttackNeedSixteen(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		face, total int32
		want        playv1.AttackOutcome
	}{
		{"one short", 8, 15, playv1.AttackOutcome_ATTACK_OUTCOME_MISS},
		{"on the floor", 9, 16, playv1.AttackOutcome_ATTACK_OUTCOME_HIT},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newBarkers(t)
			e := a.barkFight(t, "Toren")
			a.put(t, "Capitão Goblin", 12, 2) // no hostile beside the caster of the arrow
			e = a.passTo(t, e, "Pensantus")
			got := a.mustCast(t, a.ana, e, "Pensantus", acidArrow, slotOfLevel(2), a.at(t, "Toren"), d20Face(tc.face)).GetCast().GetTargets()[0]
			if total := got.GetAttackRoll().GetTotal(); total != tc.total {
				t.Fatalf("fixture: the arrow's total = %d, want %d", total, tc.total)
			}
			if got.GetOutcome() != tc.want {
				t.Errorf("an arrow of %d: outcome = %v, want %v", tc.total, got.GetOutcome(), tc.want)
			}
		})
	}
}

// 1 hour is 600 rounds; the floor goes with the concentration (SRD 5.1, Barkskin).
func TestBarkskinLastsAsLongAsTheConcentration(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	e := a.barkFight(t, "Toren")
	card := a.mustBark(t, "Toren")
	if !card.GetConcentration() || card.GetRoundsLeft() != 600 {
		t.Errorf("the card = concentration %v, %d rounds left; want a concentration of 600 rounds", card.GetConcentration(), card.GetRoundsLeft())
	}
	if got := byLabel(t, a.get(t, a.master), "Brisa").GetConcentrationSpell(); got != barkKey {
		t.Errorf("Brisa concentrates on %q, want %q", got, barkKey)
	}
	a.dropBark(t, e)
	if cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), barkKey) != nil {
		t.Error("the card outlasts the concentration")
	}
	a.wantFloorOn(t, a.master, "the master", "Toren", 0)
	a.wantFloorOn(t, a.caio, "Toren's player", "Toren", 0)
	wantSwing(t, "after the concentration", a.goblinSwings(t, e, "Toren", 11), 12, true)
}

func TestUndoKindSpellCastBarkskin(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	e := a.passTo(t, a.castersFight(t, 1), "Brisa")
	newUndoWatch(t, a).run(t, barkLabel, nil, func() {
		a.barkskin(t, e, "Toren")
		a.mustBark(t, "Toren")
	})
	if cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), barkKey) != nil {
		t.Error("the card of Barkskin outlasts the undo")
	}
	a.wantFloorOn(t, a.master, "the master", "Toren", 0)
	wantSwing(t, "after the undo", a.goblinSwings(t, e, "Toren", 11), 12, true)
}
