package play

import (
	"strings"
	"testing"
)

// The walk of a creature of 2 x 2 squares (#973), its undo and what a walk that runs into a hidden one tells. These
// tests need the database.

func TestRN10_SpaceAWalkStoppedByAHiddenOgreTellsNobodyOfIt(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.spaceFight(t)
	c.mustMove(t, c.master, "Ogro", 17, 5)
	c.hide(t, "Ogro")
	c.mustMove(t, c.master, "Toren", 18, 3)
	ogre := c.id(t, "Ogro")
	res, err := c.moveResponse(t, c.caio, "Toren", 18, 5) // the ogre's far square
	if err != nil || !res.GetStoppedEarly() {
		t.Fatalf("MoveCombatant() = %v, %v, want the walk stopped early", res, err)
	}
	for name, u := range map[string]*user{"the walker's player": c.caio, "another player": c.ana, "a third player": c.bia} {
		e := c.get(t, u)
		for part, text := range map[string]string{"the combat": asJSON(t, e), "the log": asJSON(t, c.log(t, u, e))} {
			for _, secret := range []string{ogre, "Ogro", "spaceSquares"} {
				if strings.Contains(text, secret) {
					t.Errorf("%s reads %q in %s", name, secret, part)
				}
			}
		}
	}
	if got := c.who(t, c.master, "Ogro").GetSpaceSquares(); got != 2 {
		t.Errorf("the master reads the ogre with space_squares %d, want 2", got)
	}
}

// TestUndoKindCombatantMovedWalksWithABigCreature: the walk of a creature of 2 x 2 squares, and one whose far square
// fires a trap.
func TestUndoKindCombatantMovedWalksWithABigCreature(t *testing.T) {
	t.Parallel()
	r := newTrapRig(t)
	r.trap(t, "Fosso Dourado", 9, 8, pit("1d6"))
	r.spaceFight(t)
	r.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, r.id(t, "Toren"))
	w := newUndoWatch(t, r.armed)

	w.run(t, "a walk of a big creature", nil, func() { r.mustMove(t, r.caio, "Toren", 7, 7) })
	r.mustMove(t, r.caio, "Toren", 7, 7)
	w.run(t, "a pit fired by the far square of a big creature", nil, func() {
		r.h.roller.queue(4)
		r.mustMove(t, r.caio, "Toren", 8, 7)
		if n := len(r.trapDamages(t)); n != 1 {
			t.Fatalf("the trap damages = %d, want the pit fired", n)
		}
		r.undoLast(t)
	})
}
