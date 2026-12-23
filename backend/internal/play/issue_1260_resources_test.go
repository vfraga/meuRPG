package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

func (a *armed) spendEconomyOf(t *testing.T, label string, action, bonus bool) {
	t.Helper()
	a.execSQL(t, `UPDATE combatants SET action_used = $2, bonus_action_used = $3 WHERE id = $1`, a.id(t, label), action, bonus)
}

func (a *armed) attacksMade(t *testing.T, label string) int {
	t.Helper()
	var n int
	if err := a.h.pool.QueryRow(t.Context(), `SELECT attacks_made FROM combatants WHERE id = $1`, a.id(t, label)).Scan(&n); err != nil {
		t.Fatalf("read attacks_made: %v", err)
	}
	return n
}

// The resource calls that name no rule to confirm stay the master's past a spent economy, and a player is refused.
func TestIssue1260_TheMasterUsesAResourcePastASpentEconomy(t *testing.T) {
	t.Parallel()
	calls := map[string]struct {
		actor  string
		player func(a *armed) *user
		reason playv1.EncounterBlockedReason
		call   func(t *testing.T, a *armed, u *user, e *playv1.Encounter) error
	}{
		"Lay on Hands": {"Tavo", func(a *armed) *user { return a.caio }, blockedActionUsed, func(t *testing.T, a *armed, u *user, e *playv1.Encounter) error {
			t.Helper()
			_, err := a.layOnHands(t, u, e, "Tavo", "Nael", healAmount(5))
			return err
		}},
		"points into a slot": {"Nael", func(a *armed) *user { return a.ana }, blockedBonusUsed, func(t *testing.T, a *armed, u *user, e *playv1.Encounter) error {
			t.Helper()
			_, err := a.createSlot(t, u, e, "Nael", 2)
			return err
		}},
		"a slot into points": {"Nael", func(a *armed) *user { return a.ana }, blockedBonusUsed, func(t *testing.T, a *armed, u *user, e *playv1.Encounter) error {
			t.Helper()
			a.correct(t, a.pens, func(r *playv1.AdjustCharacterVitalsRequest) {
				r.ResourcesUsed = []*playv1.ResourceUsed{{Key: rules.SorceryPointsKey, Used: 3}}
			})
			_, err := a.convertSlot(t, u, e, "Nael", 1)
			return err
		}},
		"Bardic Inspiration": {"Orla", func(a *armed) *user { return a.bia }, blockedBonusUsed, func(t *testing.T, a *armed, u *user, e *playv1.Encounter) error {
			t.Helper()
			_, err := a.giveInspiration(t, u, e, "Orla", "Tavo")
			return err
		}},
	}
	for name, c := range calls {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newResourceTable(t)
			a.resourceFight(t)
			e := a.turnOf(t, c.actor)
			a.spendEconomyOf(t, c.actor, true, true)
			wantBlockedBy(t, "the player's "+name, c.call(t, a, c.player(a), e), c.reason)
			if err := c.call(t, a, a.master, e); err != nil {
				t.Errorf("the master's %s error = %v, want none", name, err)
			}
		})
	}
}
