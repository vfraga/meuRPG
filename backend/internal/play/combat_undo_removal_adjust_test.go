package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// An "Ajustar" refuses the undo of a removal, or of a master's end, only on a character whose own state the step changed
// (RN-02): a place in the order and having the turn are not its own state.
func TestAnAdjustmentRefusesOnlyTheCharacterTheStepChanged(t *testing.T) {
	t.Parallel()
	goblinOut := func(t *testing.T, a *armed, e *playv1.Encounter) { t.Helper(); a.mustRemove(t, e, "Goblin") }
	pensantusOut := func(t *testing.T, a *armed, e *playv1.Encounter) { t.Helper(); a.mustRemove(t, e, "Pensantus") }
	endOn := func(label string) func(t *testing.T, a *armed, e *playv1.Encounter) {
		return func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.catalogEffect(t, e, "spell:longstrider", label, "")
			a.pressEnd(e, "spell:longstrider", label, playv1.EffectEndScope_EFFECT_END_SCOPE_THIS)(t)
		}
	}
	for name, row := range map[string]struct {
		step    func(t *testing.T, a *armed, e *playv1.Encounter)
		adjust  string
		refused bool
	}{
		"a removal, and one who acts after who left": {pensantusOut, "Brisa", false},
		"a removal, and the one who has the turn":    {goblinOut, "Toren", false},
		"an end on another, and who has the turn":    {endOn("Pensantus"), "Toren", false},
		"an end on the character itself":             {endOn("Toren"), "Toren", true},
		"a removal that ended an effect on the character": {func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.heldByHand(t, e, holdPerson, "Toren", "Goblin")
			a.mustRemove(t, e, "Goblin")
		}, "Toren", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newBlessParty(t)
			e := a.closeFight(t)
			row.step(t, a, e)
			last := lastUndoable(t, a)
			who := a.toren
			if row.adjust == "Brisa" {
				who = a.bri
			}
			a.correct(t, who, hpIs(3))
			if row.refused {
				a.wantRefused(t, e, last, row.adjust)
				return
			}
			if err := a.undo(t, a.master, e, last); err != nil {
				t.Fatalf("UndoLastAction() error = %v", err)
			}
			if got := a.vitals(t, who).GetHitPointsCurrent(); got != 3 {
				t.Errorf("%s has %d hit points after the undo, want the 3 of the adjustment", row.adjust, got)
			}
		})
	}
}

// A removal that took the mount from under a rider changed whom the rider rides.
func TestAnAdjustmentOfARiderWhoseMountLeftRefusesTheUndo(t *testing.T) {
	t.Parallel()
	r := riddenRemoval(t, "Ogro")
	r.act(t)
	r.a.mustRemove(t, r.e, r.label)
	last := lastUndoable(t, r.a)
	r.a.correct(t, r.a.toren, hpIs(3))
	r.a.wantRefused(t, r.e, last, "Toren")
}
