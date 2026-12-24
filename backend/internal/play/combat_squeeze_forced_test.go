package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The master's warning on calls around a smaller space (#973): what refuses anyway comes first, and a warned call writes
// nothing, the space column included. These tests need the database.

func TestSqueezeAWarnedShoveWritesNothing(t *testing.T) {
	t.Parallel()
	x := sizeFight(t)
	// A wall beside the ogre that no change of the combat has read yet.
	at := x.cave.square(t, "Ogro")
	x.cave.terrain.addWalls(grid.Square{Col: int(at[0]) + 1, Row: int(at[1])})
	call := x.contestCall(t, playv1.ContestPurpose_CONTEST_PURPOSE_SHOVE, "Goblin 1", "Ogro")
	wantMasterWarned(t, "the shove", call(), brk(ruleGrappleSize, 0, x.id(t, "Ogro")))
	if ogre := x.cave.who(t, x.master, "Ogro"); ogre.GetSqueezed() || ogre.GetCol() != at[0] || ogre.GetRow() != at[1] {
		t.Errorf("after the warning the ogre = %v, want as before", ogre)
	}
}

func TestSqueezeAWarnedTeleportWritesNothing(t *testing.T) {
	t.Parallel()
	c := newMistyCave(t)
	e := c.spaceFight(t)
	c.passTo(t, e, "Pensantus")
	c.aim(t, map[string][2]int32{"Pensantus": {12, 7}})
	c.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, c.id(t, "Pensantus"))
	c.terrain.addWalls(grid.Square{Col: 13, Row: 7}, grid.Square{Col: 3, Row: 7})
	// No whole space there: refused, warned or not.
	_, err := c.misty(t, c.master, at(2, 7))
	wantBlockedBy(t, "a teleport onto a wall past the range", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WALL_ON_SQUARE)
	_, err = c.misty(t, c.master, at(2, 9))
	wantOnlyRule(t, "a teleport past the range", err, ruleSpellRange)
	if pens := c.who(t, c.master, "Pensantus"); pens.GetSqueezed() || pens.GetCol() != 12 || pens.GetRow() != 7 {
		t.Errorf("after the warning Pensantus = %v, want as before", pens)
	}
}
