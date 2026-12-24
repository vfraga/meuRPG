package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The Shield reaction over the floor: the armor class with it is the larger of 16 and the real sum
// plus 5, and the prompt says that number.

// captainSwings has the Capitão Goblin (+4), beside Pensantus, attack him on its turn.
func (a *armed) captainSwings(t *testing.T, e *playv1.Encounter, face int32) (*playv1.Encounter, *playv1.RollAttackResponse) {
	t.Helper()
	e = a.passTo(t, e, "Capitão Goblin")
	return e, a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Pensantus", d20(face))
}

func TestShieldOverBarkskinTellsTheArmorClassTruly(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		dex        int32
		face, with int32
		want       playv1.ReactionOutcome
	}{
		{"sum 12, a total of 16", 14, 12, 17, playv1.ReactionOutcome_REACTION_OUTCOME_STOPPED},
		{"sum 12, a total of 17", 14, 13, 17, playv1.ReactionOutcome_REACTION_OUTCOME_STILL_HIT},
		{"sum 10, a total of 16", 10, 12, 16, playv1.ReactionOutcome_REACTION_OUTCOME_STILL_HIT},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newArmedWith(t, barkHeroes(t, tc.dex))
			e, res := a.captainSwings(t, a.barkFight(t, "Pensantus"), tc.face)
			wantSwing(t, tc.name, res.GetRoll(), barkFloor, true)
			w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_SHIELD)
			if w == nil {
				t.Fatalf("the hit %v offers no Shield", res.GetRoll())
			}
			if tr := w.GetTrigger(); tr.GetTargetArmorClass() != barkFloor || tr.GetArmorClassWithShield() != tc.with {
				t.Errorf("the prompt = armor class %d, %d with Shield; want %d and %d", tr.GetTargetArmorClass(), tr.GetArmorClassWithShield(), barkFloor, tc.with)
			}
			used, err := a.useReaction(t, a.ana, e, res.GetPendingDamage().GetId(), slotOfLevel(1))
			if err != nil {
				t.Fatalf("UseReaction() error = %v", err)
			}
			if used.GetOutcome() != tc.want {
				t.Errorf("Shield against it: outcome = %v, want %v", used.GetOutcome(), tc.want)
			}
		})
	}
}

// Under the floor nothing is offered, because nothing was hit: 15 misses a sum of 12.
func TestBarkskinMissOffersNoShield(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	_, res := a.captainSwings(t, a.barkFight(t, "Pensantus"), 11)
	wantSwing(t, "one short", res.GetRoll(), barkFloor, false)
	if w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_SHIELD); w != nil {
		t.Errorf("a miss offers Shield: %v", w)
	}
}
