package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Sleep ends on the creature that takes damage, on every road the damage lands by, and the undo of that damage puts it
// back. These tests need the database (MEURPG_TEST_DATABASE_URL).

func TestTheMastersDamageWakesAndHisSetDoesNot(t *testing.T) {
	t.Parallel()
	a, e := twoSleepers(t)
	if _, err := a.adjustHP(t, e, "Goblin 1", func(r *playv1.AdjustCombatantHitPointsRequest) {
		r.Change = &playv1.AdjustCombatantHitPointsRequest_HitPoints{HitPoints: 1}
	}); err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
	a.wantSleeping(t, e, "after the master set the hit points", "Goblin 1")
	if _, err := a.adjustHP(t, e, "Goblin 2", damageHP(1)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
	a.wantAwake(t, e, "after the master's damage", "Goblin 2")
	a.wantSleeping(t, e, "after the damage to the other", "Goblin 1")
	a.undoLast(t, e)
	a.wantSleeping(t, e, "after the undo", "Goblin 1", "Goblin 2")
}

func TestASummonedCreatureWakesWithDamage(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	e := a.toSalvia(t, a.summonersFight(t))
	if _, err := a.summonWolves(t, a.bia, e, 10); err != nil {
		t.Fatalf("CastSpell(Conjure Animals) error = %v", err)
	}
	const wolf = "Lobo atroz 1"
	a.mustAddEffect(t, e, sleepSpell, []string{wolf}, nil)
	a.wantSleeping(t, e, "after the master put it to sleep", wolf)
	if _, err := a.adjustHP(t, e, wolf, damageHP(1)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
	a.wantAwake(t, e, "after the damage", wolf)
	a.undoLast(t, e)
	a.wantSleeping(t, e, "after the undo", wolf)
}

func TestATrapsDamageWakesAndItsUndoPutsTheSleepBack(t *testing.T) {
	t.Parallel()
	r := newTrapRig(t)
	statue := r.trap(t, "Estátua de Fogo", 15, 12, manyTrapEffect())
	e := r.fight(t)
	r.mustAddEffect(t, e, sleepSpell, []string{"Goblin 1"}, nil)
	r.h.roller.queue(5, 3, 4, 20, 6, 6)
	if _, err := r.fireByHand(t, statue, r.id(t, "Goblin 1")); err != nil {
		t.Fatalf("FireTrap() error = %v", err)
	}
	r.wantAwake(t, e, "after the trap", "Goblin 1")
	r.armed.undoLast(t, e)
	r.wantSleeping(t, e, "after the undo", "Goblin 1")
}

// Acid Arrow's later damage, put by the master, lands as the goblin's turn starts: after Brisa's, the one before it.
func TestAnEffectsDamageWakes(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFight(t, 1)
	a.mustAddEffect(t, e, sleepSpell, []string{"Goblin"}, nil)
	a.mustAddEffect(t, e, "spell:acid-arrow", []string{"Goblin"}, nil)
	a.passTo(t, e, "Brisa")
	a.wantSleeping(t, e, "before the acid", "Goblin")
	a.h.roller.queue(1, 1)
	a.mustEndTurn(t, a.master, e)
	a.wantAwake(t, e, "after the acid", "Goblin")
}
