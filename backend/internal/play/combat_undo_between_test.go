package play

import (
	"slices"
	"testing"
	"time"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// What is answered, asked and passed between a step and its "Desfazer" (#2087, #2139): the undo writes back what the
// step took and no more, and a question that waits again waits from the undo (RN-31).

// webAsked has Toren walk into the web, as u, on the turn of the creature with the label: his player is asked the save.
func webAsked(t *testing.T, onTurn string, master bool) *cave {
	t.Helper()
	c, e := webWalkCave(t)
	c.passTo(t, e, onTurn)
	if master {
		c.mustMove(t, c.master, "Toren", 15, 7) // out of his turn: put in the web
	} else {
		c.mustMove(t, c.caio, "Toren", 15, 7)
	}
	if c.torenSave(t) == nil {
		t.Fatal("Toren's player is asked no save")
	}
	return c
}

// An answer given after a removal stands after its undo: the save is not asked again, and what it did is done once.
func TestUndoRemoval_ASaveAnsweredSinceIsNotAskedAgain(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		onTurn, leaver string
		master         bool
	}{
		"on the character's turn":                         {"Toren", "Goblin", false},
		"the creature on turn leaves, the character next": {"Ogro", "Ogro", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := webAsked(t, tc.onTurn, tc.master)
			c.mustRemove(t, c.get(t, c.master), tc.leaver)
			c.rollTorenSave(t, 1)
			after := byLabel(t, c.get(t, c.master), "Toren")
			c.undoLast(t)
			if !slices.Contains(labels(c.get(t, c.master)), tc.leaver) {
				t.Fatalf("%s is not back", tc.leaver)
			}
			if w := c.torenSave(t); w != nil {
				t.Errorf("the answered save is asked again: %v", w)
			}
			now := byLabel(t, c.get(t, c.master), "Toren")
			if now.GetHitPointsCurrent() != after.GetHitPointsCurrent() || !slices.Equal(now.GetConditions(), after.GetConditions()) ||
				len(now.GetEffects()) != len(after.GetEffects()) {
				t.Errorf("Toren after the undo = %v, want as after the answer, %v", now, after)
			}
			c.wantWebbed(t, "Toren", true)
		})
	}
}

// reactions are the rows of the questions and held actions, whole.
func (a *armed) reactions(t *testing.T) []string {
	t.Helper()
	return a.copyRead(t, []string{"reaction_windows", "reaction_holds"})
}

// A held action that stays, with an answer on it, is not written again: the answer counts when the last one is given.
func TestUndoRemoval_AnAnswerOnAHeldRollStays(t *testing.T) {
	t.Parallel()
	tb := enemyBards(t)
	tb.a.mustAttack(t, tb.a.caio, tb.e, "Pipo", battleaxe, "Bardo", d20(10))
	first := bardCut{bard: tb.cut(t, tb.a.master, cutWith(5)), die: 5, before: 15, after: 10}
	before := tb.a.reactions(t)
	tb.a.mustRemove(t, tb.e, "Orla")
	tb.a.h.clock.advance(20 * time.Second)
	tb.a.undoLast(t, tb.e)
	if now := tb.a.reactions(t); !slices.Equal(now, before) {
		t.Errorf("the questions after the undo = %v, want %v", now, before)
	}
	second := bardCut{bard: tb.cut(t, tb.a.master, cutWith(3)), die: 3, before: 10, after: 7}
	tb.wantDone(t, "errou", first, second)
}

const openWindows = `SELECT count(*) FROM reaction_windows WHERE status = 'open'`

// heldForTwo is the goblin's attack held for two bards, with the first of them taken out of the fight.
func heldForTwo(t *testing.T) (*twoBards, string) {
	t.Helper()
	tb := playerBards(t)
	tb.a.mustAttack(t, tb.a.master, tb.e, "Goblin", sword, "Toren", d20(8))
	first := tb.a.windowOf(t, tb.a.ana, playv1.ReactionKind_REACTION_KIND_CUTTING_WORDS)
	if first == nil || first.GetReactorLabel() != "Reator" {
		t.Fatalf("Ana is asked %v, want Reator's window", first)
	}
	tb.a.mustRemove(t, tb.e, "Reator")
	return tb, first.GetId()
}

// The question of who left is asked again, and the next of its group keeps waiting.
func TestUndoRemoval_TheFirstQuestionOfAGroupIsAskedAgain(t *testing.T) {
	t.Parallel()
	tb, first := heldForTwo(t)
	tb.a.h.clock.advance(40 * time.Second)
	tb.a.undoLast(t, tb.e)
	if n := tb.a.countOf(t, openWindows); n != 2 {
		t.Fatalf("%d open windows after the undo, want both bards'", n)
	}
	w := tb.a.windowOf(t, tb.a.ana, playv1.ReactionKind_REACTION_KIND_CUTTING_WORDS)
	if w == nil || w.GetId() != first {
		t.Fatalf("Ana is asked %v after the undo, want the window %s", w, first)
	}
	tb.a.wantStart(t, tb.a.ana, w.GetKind(), tb.a.nowIs(t))
}

// The action went on without who left: its question is asked of nobody.
func TestUndoRemoval_AQuestionWhoseActionWentOnIsNotAskedAgain(t *testing.T) {
	t.Parallel()
	tb, first := heldForTwo(t)
	tb.a.execSQL(t, `UPDATE reaction_windows SET status = 'answered' WHERE status = 'open'`) // the next was answered since
	tb.a.undoLast(t, tb.e)
	if n := tb.a.countOf(t, openWindows); n != 0 {
		t.Errorf("%d open windows after the undo, want none (%s among them)", n, first)
	}
}

// A question that left with its reactor waits from the undo, and the server's pass gives it its whole time.
func TestUndoRemoval_AQuestionThatLeftWaitsFromTheUndo(t *testing.T) {
	t.Parallel()
	t.Run("an opportunity offer", func(t *testing.T) {
		t.Parallel()
		c, owner := offeredToAHero(t)
		goesAndComesBack(t, c.armed, owner, func() { c.mustRemove(t, c.get(t, c.master), "Goblin 1") }, func() { c.undoLast(t) })
		c.wantStart(t, owner, oppKind, c.nowIs(t))
	})
	t.Run("a reaction window", func(t *testing.T) {
		t.Parallel()
		tb := playerBards(t)
		tb.a.mustAttack(t, tb.a.master, tb.e, "Goblin", sword, "Toren", d20(8))
		goesAndComesBack(t, tb.a, tb.a.ana, func() { tb.a.mustRemove(t, tb.e, "Reator") }, func() { tb.a.undoLast(t, tb.e) })
	})
	t.Run("an offer the end of a turn passed over", func(t *testing.T) {
		t.Parallel()
		c, owner := offeredToAHero(t)
		goesAndComesBack(t, c.armed, owner, func() { c.mustEndTurn(t, c.master, c.get(t, c.master)) }, func() { c.undoLast(t) })
		c.wantStart(t, owner, oppKind, c.nowIs(t))
	})
}

// The removal of the first bard asked has the second one's turn begin. With the first back, the server's pass gives the first
// its whole time again, and the second its own when its turn comes.
func TestUndoRemoval_TheSecondOfAGroupWaitsItsOwnTime(t *testing.T) {
	t.Parallel()
	tb := playerBards(t)
	tb.a.mustAttack(t, tb.a.master, tb.e, "Goblin", sword, "Toren", d20(8))
	gate := &passGate{s: tb.a.h.svc, campaignID: tb.a.campaignID, since: tb.a.h.svc.now()}
	pass := func(after time.Duration, open int) {
		t.Helper()
		tb.a.h.clock.advance(after)
		if err := gate.passOver(t.Context()); err != nil {
			t.Fatalf("passOver() error = %v", err)
		}
		if n := tb.a.countOf(t, openWindows); n != open {
			t.Fatalf("%d open windows after the server's pass, want %d", n, open)
		}
	}
	tb.a.mustRemove(t, tb.e, "Reator")
	tb.a.h.clock.advance(40 * time.Second)
	tb.a.undoLast(t, tb.e)
	pass(20*time.Second, 2)
	first := tb.a.windowOf(t, tb.a.ana, playv1.ReactionKind_REACTION_KIND_CUTTING_WORDS)
	tb.a.mustAnswer(t, tb.a.ana, tb.e, first.GetId(), passAnswer)
	pass(20*time.Second, 1)
	pass(15*time.Second, 0)
}

// offeredToAHero is a cave where Goblin 1, on turn, left the reach of a hero, and the player who is offered the attack.
func offeredToAHero(t *testing.T) (*cave, *user) {
	t.Helper()
	c := newCave(t)
	c.fight(t)
	c.moveOffering(t, "Goblin 1", 6, 8) // a placement beside Toren and Pensantus
	c.onTurnOf(t, c.get(t, c.master), "Goblin 1")
	c.moveOffering(t, "Goblin 1", 9, 8)
	offers := c.offersOf(t, c.master)
	if len(offers) == 0 {
		t.Fatal("no opportunity offer")
	}
	return c, map[string]*user{c.id(t, "Toren"): c.caio, c.id(t, "Pensantus"): c.ana, c.id(t, "Brisa"): c.bia}[offers[0].GetReactorId()]
}

// goesAndComesBack takes the waiting question of u away with gone and, 40 seconds later, back with undo, while u's stream
// runs the server's pass: as many questions wait after as before.
func goesAndComesBack(t *testing.T, a *armed, u *user, gone, undo func()) {
	t.Helper()
	waiting := a.unpassed(t)
	gone()
	passing(a.h)
	w := a.joined(t, u)
	a.h.clock.advance(40 * time.Second)
	undo()
	sawChange(t, w)
	if n := a.unpassed(t); n != waiting || n == 0 {
		t.Errorf("%d wait(s) left after the undo, want %d", n, waiting)
	}
}

// A readied action whose target the removal took, and that its readier lost since, has its target again and stays lost.
func TestUndoRemoval_AReadiedActionLostSinceStaysLost(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.passTo(t, a.closeFight(t), "Goblin")
	req := a.readyAttack(t, e)
	req.CombatantId, req.TargetCombatantId, req.ActionKey = a.id(t, "Goblin"), a.id(t, "Toren"), sword
	a.mustReady(t, a.master, req)
	readied := func(want string) {
		t.Helper()
		var got string
		if err := a.h.pool.QueryRow(t.Context(), `SELECT status || ' ' || COALESCE(target_id::text, 'none') FROM readied_actions WHERE encounter_id = $1`, e.GetId()).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("the readied action is %q, want %q", got, want)
		}
	}
	toren := a.id(t, "Toren")
	a.mustRemove(t, e, "Toren")
	readied("waiting none")
	if _, err := a.adjustHP(t, e, "Goblin", func(r *playv1.AdjustCombatantHitPointsRequest) {
		r.Change = &playv1.AdjustCombatantHitPointsRequest_Damage{Damage: 200}
	}); err != nil {
		t.Fatal(err)
	}
	readied("lost none")
	a.undoLast(t, e)
	a.undoLast(t, e)
	readied("lost " + toren)
}
