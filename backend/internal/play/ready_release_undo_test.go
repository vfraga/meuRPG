package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The master's undo of a readied attack released with the die an effect adds typed: nothing of the release is left, the window
// is open and the row waits again, and what the master and the players read is what they read before it.
func TestTheUndoOfAReadiedAttackReleasedWithATypedEffectDieLeavesNoTrace(t *testing.T) {
	t.Parallel()
	a, e, w := physicalRelease(t)
	watch := newUndoWatch(t, a)
	watch.run(t, "the release with the Bless die typed", nil, func() {
		res := a.mustAnswer(t, a.caio, e, w.GetId(), func(r *playv1.AnswerReactionRequest) {
			useTyped(15)(r)
			withExtra(3)(r)
		})
		if dice := res.GetAttackRoll().GetD20().GetExtraDice(); len(dice) != 1 || dice[0].GetFace() != 3 {
			t.Fatalf("the released roll's extra dice = %v, want the typed 3", dice)
		}
	})
	if a.readiedStatus(t, "Toren") != readiedWaiting || !a.readiedOpen(t, "Toren") {
		t.Errorf("after the undo: row %q, window open %v; want it waiting and open", a.readiedStatus(t, "Toren"), a.readiedOpen(t, "Toren"))
	}
}
