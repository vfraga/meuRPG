package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Forced movement and the teleport around a smaller space, over plain values (#973): no database.

// A shove stops at a shut door across its way, and not at one the pushed creature does without.
func TestSpaceSqueezeAShoveAndAShutDoor(t *testing.T) {
	t.Parallel()
	ogre := spaceFighter("ogre", "large", 4, 2)
	for name, tc := range map[string]struct {
		door    grid.Square
		wall    grid.Square
		blocked bool
	}{
		"under the ogre": {walkSq(5, 2), walkSq(9, 7), false},
		"at its side":    {walkSq(6, 2), walkSq(9, 7), false},
		"across its way": {walkSq(5, 2), walkSq(5, 3), true},
	} {
		terrain := floorOf(10, 8)
		terrain.Doors = grid.NewDoorLayer(terrain.Grid)
		terrain.Doors.Set(tc.door.Col, tc.door.Row, grid.DoorClosed)
		terrain.Walls = grid.NewLayer(terrain.Grid)
		terrain.Walls.Set(tc.wall.Col, tc.wall.Row, true)
		got := pushBlocks(terrain, terrain, []playdb.Combatant{ogre}, ogre, combatViewer{master: true}, pushPlan{has: true, to: walkSq(5, 2)})
		if got.blocked != tc.blocked || got.reallyBlocked != tc.blocked {
			t.Errorf("%s: blocked %v really %v, want %v", name, got.blocked, got.reallyBlocked, tc.blocked)
		}
	}
}

// A teleport takes a whole free space only: a column, a square that does not let through or a shut door refuse it, the
// master told a wall and a player only that it is not available.
func TestSpaceSqueezeATeleportNeedsAWholeFreeSpace(t *testing.T) {
	t.Parallel()
	ogre := spaceFighter("ogre", "large", 0, 0)
	g := grid.Grid{Columns: 8, Rows: 8}
	cover, doors := grid.NewCoverLayer(g), grid.NewDoorLayer(g)
	cover.Set(5, 5, grid.CoverThreeQuarters)
	doors.Set(3, 5, grid.DoorClosed)
	f := &castFlow{c: &combatTx{}, caster: ogre, cs: []playdb.Combatant{ogre}, terrain: grid.Terrain{Grid: g, Cover: cover, Doors: doors}, v: combatViewer{master: true}}
	for name, sq := range map[string]grid.Square{"a column": walkSq(4, 4), "a shut door": walkSq(2, 4)} {
		wantBlockedBy(t, name, f.squareFree(sq, false), playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WALL_ON_SQUARE)
		p := *f
		p.v = combatViewer{}
		wantBlockedBy(t, name, p.squareFree(sq, false), blockedUnavailable)
	}
	if err := f.squareFree(walkSq(0, 2), false); err != nil {
		t.Errorf("a whole free space: %v", err)
	}
}

// A form that grows where it stands squeezes when only a smaller block holds it, and with no room at all stands whole.
func TestSpaceSqueezeAFormThatGrows(t *testing.T) {
	t.Parallel()
	bear := spaceFighter("bear", "large", 4, 2)
	for name, tc := range map[string]struct {
		walls []grid.Square
		want  bool
	}{
		"a smaller block": {[]grid.Square{walkSq(5, 2), walkSq(5, 3)}, true},
		"no room at all":  {[]grid.Square{walkSq(4, 2), walkSq(5, 2), walkSq(4, 3), walkSq(5, 3)}, false},
	} {
		got := standing([]playdb.Combatant{bear}, floorOf(10, 8, tc.walls...))[0]
		if squeezes(got) != tc.want {
			t.Errorf("%s: squeezes %v, want %v", name, squeezes(got), tc.want)
		}
	}
}

// A creature of one square is shoved onto a shut door as before: what blocks it is a wall or a column alone.
func TestSpaceSqueezeAShoveOfOneSquareOntoAShutDoor(t *testing.T) {
	t.Parallel()
	goblin := spaceFighter("goblin", "medium", 4, 2)
	terrain := floorOf(10, 8)
	terrain.Doors = grid.NewDoorLayer(terrain.Grid)
	terrain.Doors.Set(5, 2, grid.DoorClosed)
	got := pushBlocks(terrain, terrain, []playdb.Combatant{goblin}, goblin, combatViewer{master: true}, pushPlan{has: true, to: walkSq(5, 2)})
	if got.blocked || got.reallyBlocked {
		t.Errorf("one square onto a shut door: blocked %v really %v", got.blocked, got.reallyBlocked)
	}
}

// A caster of one square teleports onto a column, a square that does not let through or a shut door as before; a wall
// still refuses it.
func TestSpaceSqueezeATeleportOfOneSquare(t *testing.T) {
	t.Parallel()
	goblin := spaceFighter("goblin", "medium", 0, 0)
	g := grid.Grid{Columns: 8, Rows: 8}
	walls, cover, doors, noPass := grid.NewLayer(g), grid.NewCoverLayer(g), grid.NewDoorLayer(g), grid.NewLayer(g)
	walls.Set(1, 5, true)
	cover.Set(5, 5, grid.CoverThreeQuarters)
	doors.Set(3, 5, grid.DoorClosed)
	noPass.Set(6, 5, true)
	f := &castFlow{c: &combatTx{}, caster: goblin, cs: []playdb.Combatant{goblin}, terrain: grid.Terrain{Grid: g, Walls: walls, Cover: cover, Doors: doors, NoPass: noPass}, v: combatViewer{master: true}}
	for name, sq := range map[string]grid.Square{"a column": walkSq(5, 5), "a shut door": walkSq(3, 5), "no passage": walkSq(6, 5)} {
		if err := f.squareFree(sq, false); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	wantBlockedBy(t, "a wall", f.squareFree(walkSq(1, 5), false), playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WALL_ON_SQUARE)
}

// The player of a rider who sees no square of the mount, as one looking through a familiar, is not told of its squeeze.
func TestSpaceSqueezeAMountTheRidersPlayerDoesNotSee(t *testing.T) {
	t.Parallel()
	mount := spaceFighter("mount", "large", 4, 2)
	mount.Kind = kindNPC
	rider := spaceFighter("rider", "medium", 4, 2)
	user, on := "ana", "mount"
	rider.UserID, rider.MountedOnID = &user, &on
	cs := []playdb.Combatant{mount, rider}
	sees := &stampSight{sees: map[string][]grid.Square{}}
	sight := &fogSight{sight: sees}
	if got := unseenByPlayer(sight, rider, cs); !got["mount"] {
		t.Errorf("unseen = %v, want the mount", got)
	}
	sees.sees[user] = []grid.Square{walkSq(4, 2)}
	if got := unseenByPlayer(sight, rider, cs); got["mount"] {
		t.Errorf("unseen = %v, want the mount seen", got)
	}
}
