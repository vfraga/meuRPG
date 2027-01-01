package play

import "testing"

// What is passed over since a removal, and passes the turn or ends what the removal's turn start counted, closes the way
// (#2087).

func (a *armed) wantNothingOffered(t *testing.T, offered string) {
	t.Helper()
	e := a.get(t, a.master)
	if got := a.log(t, a.master, e).GetUndoableEventId(); got != "" {
		t.Errorf("the log offers %q, want nothing", got)
	}
	w := newUndoWatch(t, a)
	before := w.picture(t)
	if err := a.undo(t, a.master, e, offered); err == nil {
		t.Error("UndoLastAction() went through, want it refused")
	}
	if d := difference(before, w.picture(t)); len(d) != 0 {
		t.Errorf("after the refused undo the fight differs by %v", d)
	}
}

func TestUndoRemoval_ACreatureThatLeftItsTurnSinceClosesTheWay(t *testing.T) {
	t.Parallel()
	for name, leave := range map[string]func(t *testing.T, a *armed){
		"its caster's concentration ended": func(t *testing.T, a *armed) { t.Helper(); a.correct(t, a.bri, hpIs(0)) },
		"its player dismissed it": func(t *testing.T, a *armed) {
			t.Helper()
			for _, cr := range a.mustCreatures(t, a.bia, a.bri) {
				a.dismissCreatureAs(t, a.bia, cr.GetId())
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, wolf := conjured(t, wolfCreature)
			a.mustRemove(t, e, "Toren")
			offered := lastUndoable(t, a)
			leave(t, a)
			if now := a.get(t, a.master); now.GetCurrentCombatantId() == e.GetCurrentCombatantId() {
				t.Fatalf("the turn is still %s's", wolf)
			}
			a.wantNothingOffered(t, offered)
		})
	}
}

// The removal of who is on turn starts the next turn, which counts a round of Toren's state. The state ends after that, and
// the removal's undo would give it back to him as he was before the count.
func TestUndoRemoval_AStateTheTurnCountedAndThatEndedSinceClosesTheWay(t *testing.T) {
	t.Parallel()
	r := newStanceRig(t, stanceEffects("10", "incapacitated"))
	r.mustToggle(t, stanceName, false)
	e := r.a.passTo(t, r.a.get(t, r.a.master), "Goblin") // the last in the order: the next turn is Toren's
	r.a.mustRemove(t, e, "Goblin")
	offered := lastUndoable(t, r.a)
	r.a.correct(t, r.a.toren, hpIs(0))
	if got := r.states(t); len(got) != 0 {
		t.Fatalf("states at 0 hit points = %v, want none", got)
	}
	r.a.wantNothingOffered(t, offered)
}
