package space

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// What the mover's space overlaps at the start does not block its way out; anyone else keeps their side.
func TestSpaceMoveForgivesWhatTheMoverStandsOn(t *testing.T) {
	t.Parallel()
	under, far := body(1, 1, 2, grid.SizeLarge), body(5, 0, 1, grid.SizeMedium)
	under.Hostile, far.Hostile = true, true
	bodies := []Body{under, far}
	got := ForMove(grid.Space{At: grid.Square{Col: 2, Row: 2}}, bodies)
	if got[grid.Square{Col: 1, Row: 1}].Hostile || !got[grid.Square{Col: 5, Row: 0}].Hostile || len(got) != 5 {
		t.Errorf("ForMove = %v", got)
	}
	if !bodies[0].Hostile {
		t.Error("ForMove changed the bodies it was given")
	}
}

// A walk of the master's that is cut short ends on the last square where it has room, squeezed or not, opening only the doors
// the way there takes.
func TestSpaceRoomACutShortWalkEndsWhereTheSpaceIsFree(t *testing.T) {
	t.Parallel()
	from := grid.Space{At: grid.Square{Col: 0, Row: 0}, Side: 2}
	entered := []grid.Square{{Col: 1, Row: 0}, {Col: 2, Row: 0}, {Col: 3, Row: 0}}
	st := grid.Stopped{Entered: entered, Opens: []grid.Square{{Col: 2, Row: 1}, {Col: 4, Row: 1}}}
	m := grid.Mover{Size: grid.SizeLarge}
	to, opens := CutShort(terrainWith(grid.Square{Col: 3, Row: 1}, grid.Square{Col: 4, Row: 0}), from, st, nil, m)
	if to != (grid.Square{Col: 2, Row: 0}) || !slices.Equal(opens, []grid.Square{{Col: 2, Row: 1}}) {
		t.Errorf("CutShort = %v, %v; want (2, 0) and the door on (2, 1)", to, opens)
	}
	var shut []grid.Square
	for col := 1; col <= 4; col++ {
		shut = append(shut, grid.Square{Col: col, Row: 0}, grid.Square{Col: col, Row: 1})
	}
	to, opens = CutShort(terrainWith(shut...), from, st, nil, m)
	if to != from.At || len(opens) != 0 {
		t.Errorf("CutShort with no room = %v, %v; want the start and no door", to, opens)
	}
}

// A creature of one square is kept out of a bigger creature's space when the master's walk is cut short, and of nothing
// else: walls and creatures of one square leave it where the walk stopped.
func TestCutShortForOneSquare(t *testing.T) {
	g := grid.Grid{Columns: 8, Rows: 2}
	terrain := grid.Terrain{Grid: g, Walls: grid.NewLayer(g)}
	terrain.Walls.Set(4, 0, true)
	st := grid.Stopped{Reached: grid.Square{Col: 4}, Entered: []grid.Square{{Col: 1}, {Col: 2}, {Col: 3}, {Col: 4}}, Reason: grid.StopLocked}
	goblin := grid.Mover{Size: grid.SizeSmall, Side: 1}
	from := grid.Space{Side: 1}
	one := Body{Space: grid.Space{At: grid.Square{Col: 4}}, Size: grid.SizeMedium, Hostile: true}
	if to, _ := CutShort(terrain, from, st, []Body{one}, goblin); to != st.Reached {
		t.Errorf("among creatures of one square the walk ends on %v, want %v", to, st.Reached)
	}
	ogre := Body{Space: grid.Space{At: grid.Square{Col: 3}, Side: 2}, Size: grid.SizeLarge, Hostile: true}
	if to, _ := CutShort(terrain, from, st, []Body{ogre}, goblin); to != (grid.Square{Col: 2}) {
		t.Errorf("with an ogre on (3, 0) the walk ends on %v, want (2, 0)", to)
	}
}
