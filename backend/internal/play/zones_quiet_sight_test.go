package play

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The area that follows its caster catches a creature as the caster walks: the question is judged by what the caster's
// player sees from the new square. These tests need the database (MEURPG_TEST_DATABASE_URL).

// casterSight is a fog where the players see every square while the caster's column passes sees, and none else.
func (c *cave) casterSight(t *testing.T, sees func(col int32) bool) {
	t.Helper()
	id := c.id(t, "Toren")
	c.h.svc.SetFog(sightFog{read: func(ctx context.Context, tx pgx.Tx) (squareSight, error) {
		query := c.h.pool.QueryRow
		if tx != nil {
			query = tx.QueryRow
		}
		var col int32
		err := query(ctx, `SELECT grid_col FROM combatants WHERE id = $1`, id).Scan(&col)
		return squareSight(sees(col)), err
	}})
}

// windowFor is the master's open window of the creature with the label, or nil.
func (c *cave) windowFor(t *testing.T, label string) *playv1.ReactionWindow {
	t.Helper()
	id := c.id(t, label)
	for _, w := range c.windows(t, c.master) {
		if w.GetReactorId() == id && w.GetKind() == playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE {
			return w
		}
	}
	return nil
}

func TestTheSaveOfAnAreaThatFollowsIsJudgedFromTheNewSquare(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		sees  func(col int32) bool
		quiet bool
	}{
		{"the creature comes into sight", func(col int32) bool { return col >= 8 }, false},
		{"the creature goes out of sight", func(col int32) bool { return col < 8 }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := zoneCave(t)
			c.lichFight(t)
			c.mustMove(t, c.master, "Lich", 14, 7)
			c.castSpiritGuardians(t, 3)
			c.declineCounterspell(t)
			c.casterSight(t, tc.sees)
			c.mustMove(t, c.master, "Toren", 11, 7)
			w := c.windowFor(t, "Lich")
			if w == nil || w.GetHoldsNothing() != tc.quiet {
				t.Errorf("the lich's window = %v, want holds nothing = %v", w, tc.quiet)
			}
		})
	}
}
