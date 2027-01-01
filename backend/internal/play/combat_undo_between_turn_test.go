package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The turn that an answer passed after a removal or a master's end stays passed when the step is taken back (#2087, #2139).

// greaseWaits is a fight where Toren ended his turn in a Grease and the turn waits for his save, with a hold on the goblin.
func greaseWaits(t *testing.T, secondArea bool) (*cave, *playv1.Encounter) {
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
	c.rollTorenSave(t, 20) // on entering
	c.endTurnLeavingSaves(t, c.caio, c.get(t, c.master))
	if c.torenSave(t) == nil {
		t.Fatal("Toren is asked no save at the end of his turn")
	}
	return c, c.get(t, c.master)
}

func TestUndo_TheTurnAnAnswerPassedStaysPassed(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		second bool
		step   func(c *cave, e *playv1.Encounter) func(t *testing.T)
	}{
		"a removal": {false, func(c *cave, e *playv1.Encounter) func(t *testing.T) {
			return func(t *testing.T) { t.Helper(); c.mustRemove(t, e, "Ogro") }
		}},
		"Encerrar": {false, func(c *cave, e *playv1.Encounter) func(t *testing.T) {
			return c.pressEnd(e, holdPerson, "Goblin", oneOnly)
		}},
		"Tirar de um alvo": {false, func(c *cave, e *playv1.Encounter) func(t *testing.T) { return c.pressRemove(e, holdPerson, "Goblin") }},
		"Encerrar zona":    {true, func(c *cave, _ *playv1.Encounter) func(t *testing.T) { return c.endArea(webSpell) }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, e := greaseWaits(t, tc.second)
			was := labels(c.get(t, c.master))
			tc.step(c, e)(t)
			c.rollTorenSave(t, 20) // passes the turn
			answered := c.get(t, c.master)
			if labelOnTurn(answered) == labelOnTurn(e) {
				t.Fatalf("on turn = %q (round %d) before and %q after the answer, want the turn passed", labelOnTurn(e), e.GetRound(), labelOnTurn(answered))
			}
			c.undoLast(t)
			now := c.get(t, c.master)
			if now.GetCurrentCombatantId() != answered.GetCurrentCombatantId() || now.GetRound() != answered.GetRound() || labelOnTurn(now) != labelOnTurn(answered) {
				t.Errorf("after the undo the turn is on %s (acting %q) in round %d, want %s (acting %q) in round %d", now.GetCurrentCombatantId(), labelOnTurn(now), now.GetRound(),
					answered.GetCurrentCombatantId(), labelOnTurn(answered), answered.GetRound())
			}
			if got := labels(now); !slices.Equal(got, was) {
				t.Errorf("order after the undo = %v, want %v", got, was)
			}
		})
	}
}
