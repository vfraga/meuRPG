package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Misty Step under the master's warning: what refuses the cast anyway comes first, then the warning, then what is spent.
// The plain warning and its confirmation are in TestIssue1258_TheMastersCastPastTheRangeIsWarned and
// TestIssue1258_ATeleportOntoATrapKeepsItsRulesOnTheCast. These tests need the database (MEURPG_TEST_DATABASE_URL).

// mistyConfirmed casts Misty Step as the master with the rules in confirmed_rules.
func (c *cave) mistyConfirmed(t *testing.T, dest *playv1.SpellOrigin, rules ...playv1.MasterRule) (*playv1.CastSpellResponse, error) {
	t.Helper()
	return c.castArea(t, c.master, "Pensantus", mistyStep, slotOfLevel(2), nil, nil,
		confirmingCast(func(r *playv1.CastSpellRequest) { r.Destination = dest }, rules))
}

func (c *cave) wantCasterUnspent(t *testing.T) {
	t.Helper()
	if got := c.squareOf(t, c.master, "Pensantus"); got != [2]int32{12, 7} {
		t.Errorf("a refused cast moved Pensantus to %v", got)
	}
	if c.who(t, c.master, "Pensantus").GetBonusActionUsed() || usedSlots(c.vitals(t, c.pens), 2) != 0 {
		t.Error("a refused cast spent the bonus action or the slot")
	}
}

func TestMistyStepPastTheReachOntoATakenSquareIsRefusedWithoutAWarning(t *testing.T) {
	t.Parallel()
	c := newMistyCave(t)
	c.areaFight(t)
	c.terrain.addWalls(grid.Square{Col: 5, Row: 8})
	c.mustMove(t, c.master, "Goblin 2", 5, 7) // both squares are 35 ft away
	_, err := c.mistyConfirmed(t, at(5, 8))
	wantBlockedBy(t, "a wall past the reach", err, blockedWall)
	_, err = c.mistyConfirmed(t, at(5, 7))
	wantBlockedBy(t, "a creature past the reach", err, blockedOccupied)
	c.wantCasterUnspent(t)
}

// A confirmed cast past the reach that was held takes place: the reach does not make it fail. A creature that took the
// square meanwhile does, and the answer asks nothing.
func TestMistyStepConfirmedPastTheReachAndHeldForACounterspell(t *testing.T) {
	t.Parallel()
	for name, taken := range map[string]bool{"a free square": false, "a creature on the square meanwhile": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newMistyCave(t)
			e := c.mageAtTheCave(t)
			_, err := c.mistyConfirmed(t, at(5, 7))
			wantMasterWarned(t, "Misty Step 35 ft", err, brk(ruleSpellRange, 5, ""))
			c.wantCasterUnspent(t)
			res, err := c.mistyConfirmed(t, at(5, 7), ruleSpellRange)
			if err != nil || res.GetCast() != nil {
				t.Fatalf("CastSpell(Misty Step) = %v, %v, want a held cast", res.GetCast(), err)
			}
			sq, why := [2]int32{5, 7}, ""
			if taken {
				c.mustMove(t, c.master, "Goblin 2", 5, 7)
				sq, why = [2]int32{12, 7}, "Havia uma criatura no espaço escolhido."
			}
			w := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
			c.mustAnswer(t, c.master, e, w.GetId(), passAnswer)
			c.wantCasterSpent(t, sq)
			line := c.spellLineOf(t, c.master, e)
			if line.GetFailed() != taken || line.GetFailedWhyPt() != why {
				t.Errorf("the master reads failed %v and why %q, want %v and %q", line.GetFailed(), line.GetFailedWhyPt(), taken, why)
			}
			if !taken {
				wantKept(t, "the master", c.loggedRules(t, c.master, e), ruleSpellRange)
			}
		})
	}
}

// A player's held cast whose square is past the reach when it takes place, the caster moved meanwhile, fails and spends:
// there is no warning.
func TestMistyStepOfAPlayerHeldAndLeftPastTheReachFails(t *testing.T) {
	t.Parallel()
	c := newMistyCave(t)
	e := c.mageAtTheCave(t)
	res, err := c.misty(t, c.ana, at(8, 7))
	if err != nil || res.GetCast() != nil {
		t.Fatalf("CastSpell(Misty Step) = %v, %v, want a held cast", res.GetCast(), err)
	}
	c.mustMove(t, c.master, "Pensantus", 20, 7) // 60 ft from the square chosen
	w := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
	c.mustAnswer(t, c.master, e, w.GetId(), passAnswer)
	c.wantCasterSpent(t, [2]int32{20, 7})
	if got := usedSlots(c.vitals(t, c.pens), 2); got != 1 {
		t.Errorf("slots of the 2nd level used = %d, want 1", got)
	}
	line := c.spellLineOf(t, c.master, e)
	wantFailedCast(t, "the master", line.GetFailed(), line.GetFailedWhyPt(), "O espaço escolhido ficou longe demais.")
	wantKept(t, "the master", c.loggedRules(t, c.master, e))
}
