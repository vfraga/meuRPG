package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// What of the creature holds its owner's end of turn.

// A damage of the creature still to roll holds its owner's EndTurn.
func TestCannonCommandPendingDamageHoldsTheOwnersEndTurn(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	res, err := c.shoot(t, c.ana, c.shotKey(t))
	if err != nil {
		t.Fatalf("shoot: %v", err)
	}
	if res.GetPendingDamage() == nil {
		t.Fatalf("no damage from the hit: %v", res)
	}
	_, err = c.endTurn(t, c.ana, c.get(t, c.master), false)
	wantBlockedBy(t, "EndTurn with the creature's damage to roll", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_PENDING_DAMAGE)
	if got := current(c.get(t, c.master)); got != cannonOwner {
		t.Errorf("current = %q, want %s", got, cannonOwner)
	}
}

// A saving throw the creature owes at the end of its turn opens when the owner's part ends and holds the turn as the
// owner's own does: nobody acts, and the next turn starts only at the answer.
func TestCannonCommandSaveAtTheEndHoldsTheOwnersTurn(t *testing.T) {
	t.Parallel()
	for name, who := range map[string]string{"the owner owes it": cannonOwner, "the creature owes it": "Canhão"} {
		t.Run(name, func(t *testing.T) {
			t.Helper()
			t.Parallel()
			c := newOrdered(t, false)
			c.mustAddEffect(t, c.e, "spell:hold-person", []string{who}, c.rounds(t, 3, cannonOwner))
			if _, err := c.endTurnRaw(t, c.ana, c.get(t, c.master), false); err != nil {
				t.Fatalf("EndTurn: %v", err)
			}
			w := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
			if w == nil {
				t.Fatal("no saving throw window")
			}
			c.wantActing(t, "while the save is open", "")
			if _, err := c.rollEffectSave(t, c.master, c.e, w.GetId(), func(r *playv1.RollEffectSaveRequest) {
				r.Roll = &playv1.RollEffectSaveRequest_Skip{Skip: true}
			}); err != nil {
				t.Fatalf("RollEffectSave: %v", err)
			}
			if got := current(c.get(t, c.master)); got == "" || got == cannonOwner {
				t.Errorf("current after the answer = %q, want the next one", got)
			}
		})
	}
}

// wantActing fails unless the master reads this current combatant and, with none, nobody's part runs.
func (c *ordered) wantActing(t *testing.T, when, label string) {
	t.Helper()
	if got := current(c.get(t, c.master)); got != label {
		t.Errorf("current %s = %q, want %q", when, got, label)
	}
	var acting int
	if err := c.h.pool.QueryRow(t.Context(), `SELECT count(*) FROM combatants WHERE encounter_id = $1 AND turn_state = 'acting'`, c.e.GetId()).Scan(&acting); err != nil {
		t.Fatalf("count who acts: %v", err)
	}
	if label == "" && acting != 0 {
		t.Errorf("%d combatants act %s, want none", acting, when)
	}
}
