package play

import (
	"testing"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// A trap's attack meets the floor too, in a combat and outside one.

// barkDart is a manual trap with one attack of +4, so that a d20 of 11 totals 15.
func (r *trapRig) barkDart(t *testing.T, name string, col int) *mapsv1.MapPoint {
	t.Helper()
	return r.trap(t, name, col, 12, func(s *mapsv1.TrapSpec) {
		s.Trigger = rulesv1.TrapTrigger_TRAP_TRIGGER_MANUAL
		s.Effect = &rulesv1.TrapEffect{
			Attack:  &rulesv1.TrapAttack{Bonus: 4, Count: 1, Damage: &rulesv1.TrapDamage{Dice: "1d6", DamageTypeKey: "damage-type:piercing"}},
			Targets: rulesv1.TrapTargets_TRAP_TARGETS_MANUAL,
		}
	})
}

// wantDarts fires a dart of 15 and one of 16 at the target and checks each against the floor.
func (r *trapRig) wantDarts(t *testing.T, low, high *mapsv1.MapPoint, target string) {
	t.Helper()
	for _, tc := range []struct {
		trap *mapsv1.MapPoint
		face int
		want playv1.AttackOutcome
	}{
		{low, 11, playv1.AttackOutcome_ATTACK_OUTCOME_MISS},
		{high, 12, playv1.AttackOutcome_ATTACK_OUTCOME_HIT},
	} {
		r.h.roller.queue(tc.face, 3) // the damage die stays in the queue on a miss
		res, err := r.fireByHand(t, tc.trap, target)
		r.h.roller.drain()
		if err != nil {
			t.Fatalf("FireTrap() error = %v", err)
		}
		got := res.GetFiring().GetCaught()[0].GetAttacks()[0]
		if got.GetOutcome() != tc.want || got.GetTargetArmorClass() != barkFloor {
			t.Errorf("a dart of %d: outcome %v against armor class %d, want %v against %d", got.GetRoll().GetTotal(), got.GetOutcome(), got.GetTargetArmorClass(), tc.want, barkFloor)
		}
	}
}

func TestBarkskinAgainstATrapOutsideCombat(t *testing.T) {
	t.Parallel()
	r := newTrapRigOn(t, newCaveFrom(t, barkHeroes(t, 14)))
	low, high := r.barkDart(t, "Dardo um", 15), r.barkDart(t, "Dardo dois", 17)
	r.place(t, r.toren.GetId(), 12, 7)
	r.mustBarkOut(t, r.toren)
	r.wantDarts(t, low, high, r.toren.GetId())
}

func TestBarkskinAgainstATrapInACombat(t *testing.T) {
	t.Parallel()
	r := newTrapRigOn(t, newCaveFrom(t, barkHeroes(t, 14)))
	low, high := r.barkDart(t, "Dardo um", 15), r.barkDart(t, "Dardo dois", 17)
	e := r.fight(t)
	r.put(t, "Toren", 5, 7) // beside Brisa
	r.barkskin(t, e, "Toren")
	r.mustBark(t, "Toren")
	r.wantDarts(t, low, high, r.id(t, "Toren"))
}
