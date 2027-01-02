package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A removal or a master's end is offered while the turn has not passed since by something its undo leaves (#2087, #2139).

// greaseEntered is a fight where Toren walked into a Grease on his turn and is asked the save, with a hold on the goblin.
func greaseEntered(t *testing.T, secondArea bool) (*cave, *playv1.Encounter) {
	t.Helper()
	c := greaseCave(t)
	c.castGrease(t, greaseOrigin)
	e := c.get(t, c.master)
	if secondArea {
		c.passTo(t, e, "Brisa")
		c.passTo(t, e, "Pensantus")
		c.mustCastArea(t, c.ana, "Pensantus", webKey, slotOfLevel(2), at(18, 2), nil)
	}
	c.mustAddEffect(t, e, holdPerson, []string{"Goblin"}, c.rounds(t, 10, "Goblin"))
	c.passTo(t, e, "Toren")
	c.mustMove(t, c.master, "Toren", greaseOrigin, 7)
	e = c.get(t, c.master)
	return c, e
}

// greaseWaits is greaseEntered after Toren passed that save and ended his turn: the turn waits for the save of its end.
func greaseWaits(t *testing.T, secondArea bool) (*cave, *playv1.Encounter) {
	t.Helper()
	c, e := greaseEntered(t, secondArea)
	c.rollTorenSave(t, 20)
	c.endTurnLeavingSaves(t, c.caio, c.get(t, c.master))
	if c.torenSave(t) == nil {
		t.Fatal("Toren is asked no save at the end of his turn")
	}
	return c, e
}

type greaseStep struct {
	second bool
	take   func(c *cave, e *playv1.Encounter) func(t *testing.T)
}

// greaseSteps are the four steps of the master that do not pass a turn held in a Grease.
var greaseSteps = map[string]greaseStep{
	"a removal": {false, func(c *cave, e *playv1.Encounter) func(t *testing.T) {
		return func(t *testing.T) { t.Helper(); c.mustRemove(t, e, "Ogro") }
	}},
	"Encerrar": {false, func(c *cave, e *playv1.Encounter) func(t *testing.T) {
		return c.pressEnd(e, holdPerson, "Goblin", oneOnly)
	}},
	"Tirar de um alvo": {false, func(c *cave, e *playv1.Encounter) func(t *testing.T) { return c.pressRemove(e, holdPerson, "Goblin") }},
	"Encerrar zona":    {true, func(c *cave, _ *playv1.Encounter) func(t *testing.T) { return c.endArea(webSpell) }},
}

func TestUndo_ATurnPassedSinceClosesTheWay(t *testing.T) {
	t.Parallel()
	for name, step := range greaseSteps {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, e := greaseWaits(t, step.second)
			step.take(c, e)(t)
			offered := lastUndoable(t, c.armed)
			c.rollTorenSave(t, 20) // passes the turn
			if answered := c.get(t, c.master); labelOnTurn(answered) == labelOnTurn(e) {
				t.Fatalf("on turn = %q after the answer, want the turn passed", labelOnTurn(answered))
			}
			if got := c.log(t, c.master, e).GetUndoableEventId(); got != "" {
				t.Errorf("the log offers %q, want nothing", got)
			}
			w := newUndoWatch(t, c.armed)
			answered := w.picture(t)
			if err := c.undo(t, c.master, e, offered); err == nil {
				t.Error("UndoLastAction() went through, want it refused")
			}
			if d := difference(answered, w.picture(t)); len(d) != 0 {
				t.Errorf("after the refused undo the fight differs by %v", d)
			}
		})
	}
}

func TestUndo_AnAnswerThatLeavesTheTurnStands(t *testing.T) {
	t.Parallel()
	for name, step := range greaseSteps {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, e := greaseEntered(t, step.second)
			order := labels(e)
			step.take(c, e)(t)
			offered := lastUndoable(t, c.armed)
			c.rollTorenSave(t, 1)
			if got := lastUndoable(t, c.armed); got != offered {
				t.Fatalf("the log offers %q after the answer, want the step %q", got, offered)
			}
			c.undoLast(t)
			now := c.get(t, c.master)
			if w := c.torenSave(t); w != nil {
				t.Errorf("the answered save is asked again: %v", w)
			}
			if got := byLabel(t, now, "Toren").GetConditions(); !slices.Equal(got, []string{proneC}) {
				t.Errorf("Toren's conditions = %v, want prone once", got)
			}
			if now.GetCurrentCombatantId() != e.GetCurrentCombatantId() || now.GetRound() != e.GetRound() || !slices.Equal(labels(now), order) {
				t.Errorf("turn on %s in round %d with %v, want %s in round %d with %v", now.GetCurrentCombatantId(), now.GetRound(), labels(now), e.GetCurrentCombatantId(), e.GetRound(), order)
			}
		})
	}
}

// The save that the removal itself asked, of the next creature's turn, goes back with it, and the turn too.
func TestUndoRemoval_TheSaveTheRemovalAskedGoesBackWithIt(t *testing.T) {
	t.Parallel()
	c := webAsked(t, "Goblin", true) // the last in the order: the next turn is Toren's
	c.rollTorenSave(t, 20)
	e := c.get(t, c.master)
	before := byLabel(t, e, "Toren").GetConditions()
	c.mustRemove(t, e, "Goblin")
	offered := lastUndoable(t, c.armed)
	if c.torenSave(t) == nil {
		t.Fatal("Toren is asked no save at the start of his turn")
	}
	c.rollTorenSave(t, 1)
	if got := lastUndoable(t, c.armed); got != offered {
		t.Fatalf("the log offers %q after the answer, want the removal %q", got, offered)
	}
	c.undoLast(t)
	now := c.get(t, c.master)
	if now.GetCurrentCombatantId() != e.GetCurrentCombatantId() || now.GetRound() != e.GetRound() {
		t.Errorf("turn on %s in round %d, want %s in round %d", now.GetCurrentCombatantId(), now.GetRound(), e.GetCurrentCombatantId(), e.GetRound())
	}
	if got := byLabel(t, now, "Toren").GetConditions(); !slices.Equal(got, before) || c.torenSave(t) != nil {
		t.Errorf("Toren's conditions = %v and save = %v, want %v and none", got, c.torenSave(t), before)
	}
}

// A step that an answer given since overtook is not offered: what it would put back is no longer what it was.
func TestUndo_AStepOvertakenSinceIsNotOffered(t *testing.T) {
	t.Parallel()
	notOffered := func(t *testing.T, c *cave, step string) {
		t.Helper()
		if got := c.log(t, c.master, c.get(t, c.master)).GetUndoableEventId(); got == step {
			t.Errorf("the step is still offered")
		}
	}
	t.Run("a save of who the step changed", func(t *testing.T) {
		t.Parallel()
		c := webAsked(t, "Ogro", true)
		e := c.get(t, c.master)
		c.mustAddEffect(t, e, holdPerson, []string{"Toren"}, c.rounds(t, 10, "Toren"))
		c.pressEnd(e, holdPerson, "Toren", oneOnly)(t)
		step := lastUndoable(t, c.armed)
		c.rollTorenSave(t, 1)
		notOffered(t, c, step)
	})
	t.Run("a concentration ended since", func(t *testing.T) {
		t.Parallel()
		c, _ := webWalkCave(t)
		c.mustRemove(t, c.get(t, c.master), "Goblin")
		step := lastUndoable(t, c.armed)
		c.correct(t, c.pens, hpIs(0))
		notOffered(t, c, step)
	})
}
