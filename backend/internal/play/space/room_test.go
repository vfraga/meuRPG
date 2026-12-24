package space

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

func terrainWith(walls ...grid.Square) grid.Terrain {
	g := grid.Grid{Columns: 10, Rows: 8}
	t := grid.Terrain{Grid: g, Walls: grid.NewLayer(g), Cover: grid.NewCoverLayer(g), Doors: grid.NewDoorLayer(g)}
	for _, sq := range walls {
		t.Walls.Set(sq.Col, sq.Row, true)
	}
	return t
}

func body(col, row, side int, size grid.Size) Body {
	return Body{Space: grid.Space{At: grid.Square{Col: col, Row: row}, Side: side}, Size: size}
}

// The master is kept out by the edge, a creature it may not share with; not by a column or a
// shut door, and a creature of one square not by another of one square.
func TestSpaceRoomTheMastersRefusals(t *testing.T) {
	t.Parallel()
	terrain := terrainWith(grid.Square{Col: 1, Row: 1}, grid.Square{Col: 9, Row: 1})
	terrain.Cover.Set(4, 1, grid.CoverThreeQuarters)
	terrain.Doors.Set(5, 1, grid.DoorLocked)
	others := []Body{body(0, 0, 1, grid.SizeMedium), body(7, 4, 1, grid.SizeMedium), body(1, 4, 2, grid.SizeLarge), body(4, 6, 1, grid.SizeTiny), body(5, 6, 2, grid.SizeLarge)}
	large, medium, tiny := grid.Mover{Size: grid.SizeLarge}, grid.Mover{Size: grid.SizeMedium}, grid.Mover{Size: grid.SizeTiny}
	for _, tc := range []struct {
		name           string
		col, row, side int
		mover          grid.Mover
		want           Refusal
	}{
		{"the last column, over a wall too", 9, 0, 2, large, OffMap},
		{"the last row", 0, 7, 2, large, OffMap},
		{"a creature on a square beside a wall it squeezes by", 0, 0, 2, large, Taken},
		{"a column and a shut door", 4, 0, 2, large, Fits},
		{"a creature on a far square", 6, 3, 2, large, Taken},
		{"one square onto one square", 7, 4, 1, medium, Fits},
		{"one square onto a big creature's far square", 2, 5, 1, medium, Taken},
		{"Tiny with Tiny", 4, 6, 1, tiny, Fits},
		{"Tiny onto a big creature", 6, 7, 1, tiny, Taken},
	} {
		s := grid.Space{At: grid.Square{Col: tc.col, Row: tc.row}, Side: tc.side}
		if got := ForMaster(terrain, s, others, tc.mover); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSpaceRoomAnOccupiedSquareKeepsTheLargestAndAnyEnemy(t *testing.T) {
	t.Parallel()
	foe := body(0, 0, 1, grid.SizeSmall)
	foe.Hostile = true
	got := Occupants([]Body{body(0, 0, 2, grid.SizeLarge), foe})
	want := grid.Occupant{Size: grid.SizeLarge, Hostile: true}
	if len(got) != 4 || got[grid.Square{}] != want {
		t.Errorf("Occupants = %v, want four squares and %v on the first", got, want)
	}
}

func TestSpaceRoomNearGoesRingByRing(t *testing.T) {
	t.Parallel()
	var asked []grid.Square
	got, ok := Near(grid.Square{Col: 5, Row: 5}, 2, func(sq grid.Square) bool {
		asked = append(asked, sq)
		return sq == grid.Square{Col: 3, Row: 5}
	})
	if !ok || got != (grid.Square{Col: 3, Row: 5}) || asked[0] != (grid.Square{Col: 4, Row: 4}) || len(asked) != 16 {
		t.Errorf("Near = %v %v after %v", got, ok, asked)
	}
	if _, ok := Near(grid.Square{}, 1, func(grid.Square) bool { return false }); ok {
		t.Error("Near found a square")
	}
}

// The master may squeeze a big creature: walls refuse it only with no block free of them, and a creature only on a
// square that is no wall.
func TestSpaceRoomTheMasterSqueezesABigCreature(t *testing.T) {
	t.Parallel()
	big := grid.Space{At: grid.Square{Col: 2, Row: 2}, Side: 2}
	m := grid.Mover{Size: grid.SizeLarge, Side: 2}
	half := terrainWith(grid.Square{Col: 3, Row: 2}, grid.Square{Col: 3, Row: 3})
	for name, tc := range map[string]struct {
		t      grid.Terrain
		bodies []Body
		want   Refusal
	}{
		"half a wall":          {t: half, want: Fits},
		"two corners":          {t: terrainWith(grid.Square{Col: 3, Row: 2}, grid.Square{Col: 2, Row: 3}), want: Wall},
		"one square free":      {t: terrainWith(grid.Square{Col: 3, Row: 2}, grid.Square{Col: 3, Row: 3}, grid.Square{Col: 2, Row: 3}), want: Fits},
		"a creature":           {t: half, bodies: []Body{body(2, 3, 1, grid.SizeMedium)}, want: Taken},
		"a creature on a wall": {t: half, bodies: []Body{body(3, 3, 1, grid.SizeMedium)}, want: Fits},
	} {
		if got := ForMaster(tc.t, big, tc.bodies, m); got != tc.want {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}

// Those standing on the squares of a space are named once each, in the order given.
func TestSpaceRoomStandingOnASpace(t *testing.T) {
	t.Parallel()
	a, b, c := body(3, 3, 1, grid.SizeMedium), body(2, 2, 2, grid.SizeLarge), body(9, 9, 1, grid.SizeMedium)
	a.ID, b.ID, c.ID = "a", "b", "c"
	got := Standing(grid.Space{At: grid.Square{Col: 2, Row: 2}, Side: 2}, []Body{a, b, c})
	if !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Standing = %v", got)
	}
}
