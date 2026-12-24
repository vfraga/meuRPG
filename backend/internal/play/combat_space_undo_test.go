package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The master's Desfazer over the actions of a creature of 2 x 2 squares (#973): everything the action changed comes
// back, its place included; a zone's mark of who it hit stays, as the undo of a move looks at no zone. Each scenario
// compares every row before the action and after its undo. These tests need the database. The walk is TestUndoKindCombatantMovedWalksWithABigCreature.

func TestUndoKindCombatantMovedPlacesABigCreature(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.setupUnplaced(t)
	w := newUndoWatch(t, c.armed)

	w.run(t, "placing a big creature on the map", nil, func() {
		c.mustMove(t, c.master, "Ogro", 0, 0, func(r *playv1.MoveCombatantRequest) { r.Place = true })
		if o := c.who(t, c.master, "Ogro"); !o.GetPlaced() || o.GetSpaceSquares() != 2 {
			t.Fatalf("the ogre after the placement = %v, want placed with 2 squares", o)
		}
	})
}

func TestUndoKindCombatantMovedForcesABigCreature(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.spaceFight(t)
	c.mark(t, "Ogro", playv1.CoverDegree_COVER_DEGREE_HALF)
	w := newUndoWatch(t, c.armed)

	w.run(t, "the master's forced move of a big creature", nil, func() {
		c.mustMove(t, c.master, "Ogro", 17, 5)
		wantSquare(t, c, "Ogro", [2]int32{17, 5})
	})
}

// The ogre goes from (16..17, 2..3) to (17..18, 5..6), with half cover marked on it. A grease zone that asks no save
// lies on (18, 6) alone, so entering it writes the zone's mark and nothing else.
func TestUndoKindCombatantMovedForcesABigCreatureIntoAZone(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.spaceFight(t)
	c.mark(t, "Ogro", playv1.CoverDegree_COVER_DEGREE_HALF)
	c.zoneAt(t, greaseKey, "Pensantus", grid.Square{Col: 18, Row: 6})
	c.execSQL(t, `UPDATE spell_zones SET save_ability = ''`)
	ogre := c.id(t, "Ogro")
	w := newUndoWatch(t, c.armed)

	left := slices.Concat(
		deltaOf("-", "db", "spell_zones[#].", "hit_marks={}"),
		deltaOf("+", "db", "spell_zones[#].", "hit_marks."+ogre+"=1:#"),
	)
	w.run(t, "a move of a big creature into a zone by its far square", left, func() {
		c.mustMove(t, c.master, "Ogro", 17, 5)
		wantSquare(t, c, "Ogro", [2]int32{17, 5})
	})
	wantSquare(t, c, "Ogro", [2]int32{16, 2})
}

func TestUndoKindSpellCastPushesABigCreature(t *testing.T) {
	t.Parallel()
	c := newAreaCave(t)
	e := c.spaceFight(t)
	c.passTo(t, e, "Pensantus")
	c.aim(t, map[string][2]int32{"Ogro": {20, 5}, "Pensantus": {18, 5}})
	c.terrain.addWalls(grid.Square{Col: 22, Row: 5}, grid.Square{Col: 22, Row: 6}) // with column 23, no room two squares east
	w := newUndoWatch(t, c.armed)

	w.run(t, "a Thunderwave that pushes a big creature", nil, func() {
		c.h.roller.queue(1)
		c.wave(t)
		wantSquare(t, c, "Ogro", [2]int32{21, 5})
		if !c.who(t, c.master, "Ogro").GetSqueezed() {
			t.Error("the pushed ogre is not squeezed")
		}
	})
}

func TestUndoKindSpellCastTeleportsABigCreature(t *testing.T) {
	t.Parallel()
	c := newMistyCave(t)
	e := c.spaceFight(t)
	c.passTo(t, e, "Pensantus")
	c.aim(t, map[string][2]int32{"Pensantus": {12, 7}})
	c.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, c.id(t, "Pensantus"))
	w := newUndoWatch(t, c.armed)

	w.run(t, "a Misty Step of a big creature", nil, func() {
		if _, err := c.misty(t, c.ana, at(9, 7)); err != nil {
			t.Fatalf("CastSpell(Misty Step) error = %v", err)
		}
		wantSquare(t, c, "Pensantus", [2]int32{9, 7})
	})
}

func TestUndoKindCombatantMovedJumpsAndDragsWithABigCreature(t *testing.T) {
	t.Parallel()
	c := bigJumper(t)
	c.grapple(t, 5, 7, "small")
	c.withRunningStart(t, "Toren")
	w := newUndoWatch(t, c.armed)

	w.run(t, "a long jump of a big creature with a drag", nil, func() {
		c.mustMove(t, c.caio, "Toren", 10, 7, jumpTo(playv1.JumpKind_JUMP_KIND_LONG))
		wantSquare(t, c, "Toren", [2]int32{10, 7})
		wantSquare(t, c, "Goblin 1", [2]int32{9, 7})
	})
}

func TestUndoKindCombatantMountedOnABigCreature(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.spaceFight(t)
	c.steed(t)
	w := newUndoWatch(t, c.armed)

	w.run(t, "mounting a big creature", nil, func() {
		c.mustMount(t, c.caio, "Toren", "Ogro")
		if got := c.rideRowOf(t, "Toren"); got.MountedOn != c.id(t, "Ogro") || got.Col != 7 || got.Row != 7 {
			t.Fatalf("Toren after the mount = %+v, want on the ogre at (7, 7)", got)
		}
	})
	c.mustMount(t, c.caio, "Toren", "Ogro")
	c.nextTurnOf(t, "Toren")
	w.run(t, "dismounting a big creature", nil, func() {
		if _, err := c.dismountAs(t, c.caio, "Toren", 9, 7); err != nil {
			t.Fatalf("DismountCombatant() error = %v", err)
		}
		wantSquare(t, c, "Toren", [2]int32{9, 7})
	})
}

// One step of a big creature into two pits: the undo takes back the firings, then the move.
func TestUndoKindTrapTriggeredTwiceByABigStep(t *testing.T) {
	t.Parallel()
	r := newTrapRig(t)
	r.trap(t, "Fosso Dourado", 9, 7, pit("1d6"))
	r.trap(t, "Fosso de Ferro", 9, 8, pit("1d6"))
	bigToren(t, r)
	w := newUndoWatch(t, r.armed)

	w.run(t, "a step of a big creature into two traps", nil, func() {
		r.h.roller.queue(4, 4)
		r.mustMove(t, r.caio, "Toren", 8, 7)
		if n := len(r.trapDamages(t)); n != 2 {
			t.Fatalf("trap damages = %d, want both traps fired", n)
		}
		for range 2 {
			if len(r.trapDamages(t)) > 0 {
				r.undoLast(t)
			}
		}
		if n := len(r.trapDamages(t)); n != 0 {
			t.Fatalf("trap damages = %d after the firings were undone, want none", n)
		}
	})
}
