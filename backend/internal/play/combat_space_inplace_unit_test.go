package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The room the master's move needs, over plain values (#973): no database.

func walkSq(col, row int) grid.Square { return grid.Square{Col: col, Row: row} }

func walker(id, side, size string, col, row int32) playdb.Combatant {
	return playdb.Combatant{ID: id, EncounterID: "e", Side: side, Size: size, GridCol: &col, GridRow: &row}
}

// A creature that stays where it stands is not refused for its room; anywhere else it is.
func TestSpaceUnitTheMasterLiftsAnOgreInPlace(t *testing.T) {
	t.Parallel()
	ogre := walker("ogre", "enemy", "large", 1, 1)
	g := grid.Grid{Columns: 8, Rows: 6}
	terrain := grid.Terrain{Grid: g, Walls: grid.NewLayer(g)}
	terrain.Walls.Set(2, 2, true)
	terrain.Walls.Set(3, 1, true) // with it, one square east there is no room
	a := &moveAttempt{cs: []playdb.Combatant{ogre}, target: ogre, terrain: terrain, col: 1, row: 1}
	if err := a.mustHaveRoom(); err != nil {
		t.Errorf("in place: %v", err)
	}
	a.col = 2
	wantBlockedBy(t, "one square east", a.mustHaveRoom(), playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WALL_ON_SQUARE)
}

// A jump that drags leaves the dragged creature's squares free for the one jumping, as a walk does; a forced move does not.
func TestSpaceUnitAJumpThatDragsHasRoomWhereTheDraggedStood(t *testing.T) {
	t.Parallel()
	toren, ogre := walker("toren", "party", "medium", 1, 1), walker("ogre", "enemy", "large", 2, 1)
	a := &moveAttempt{
		cs: []playdb.Combatant{toren, ogre}, target: toren, dragged: ogre, dragging: true, col: 3, row: 1,
		terrain: grid.Terrain{Grid: grid.Grid{Columns: 8, Rows: 6}}, req: moveRequest{jump: playv1.JumpKind_JUMP_KIND_LONG},
	}
	if err := a.mustHaveRoom(); err != nil {
		t.Errorf("a jump onto the dragged creature's square: %v", err)
	}
	a.req = moveRequest{forced: true}
	wantBlockedBy(t, "a forced move onto it", a.mustHaveRoom(), reasonOccupied)
}
