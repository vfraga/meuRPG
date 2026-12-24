package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The undo comparison (combat_undo_snapshot_test.go) of the casts and the roll of a table option's die (#874): the
// pictures hold what the master, the caster and another player read, and the pending damages with their parts. Each
// undo leaves nothing behind.

func TestUndoOfACastWithADieThatIsAlwaysOn(t *testing.T) {
	t.Parallel()
	g := newOptionTableOf(t, rayWizard, dieEffect(""))
	e := g.optionFight(t)
	w := newUndoWatch(t, g.armed)

	w.run(t, "a cast with a die that is always on", nil, func() {
		pending := g.capitaoRays(t, e, 15, 15, 2)
		g.wantDieOffered(t, e, true, pending[0].GetId(), pending[1].GetId())
	})
}

func TestUndoOfACastWhoseDieCostsAUse(t *testing.T) {
	t.Parallel()
	paid := dieEffect("")
	paid.Resource = emberUses
	g := newOptionTableOf(t, rayWizard, emberResource(), paid)
	e := g.optionFight(t)
	w := newUndoWatch(t, g.armed)

	w.run(t, "a cast whose die costs a use", nil, func() {
		pending := g.rays(t, e, capitaoShares, []string{"Capitão Goblin"}, []int{15, 15, 2}, &playv1.SpellOptionChoice{Key: g.featureKey(t)})
		if got := g.usesLeft(t); got != 1 {
			t.Fatalf("uses left = %d, want 1", got)
		}
		g.wantDieOffered(t, e, true, pending[0].GetId(), pending[1].GetId())
	})
}

func TestUndoOfTheDamageRollThatTookTheDie(t *testing.T) {
	t.Parallel()
	g := newOptionTableOf(t, rayWizard, dieEffect(""))
	e := g.optionFight(t)
	pending := g.capitaoRays(t, e, 15, 15, 2)
	w := newUndoWatch(t, g.armed)

	w.run(t, "the roll that takes the die", nil, func() {
		g.rollRay(t, e, pending[0].GetId(), []int{3, 4, 5}, 12, true)
	})
	g.wantDieOffered(t, e, true, pending[0].GetId(), pending[1].GetId())
}
