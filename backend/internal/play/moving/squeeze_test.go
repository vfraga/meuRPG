package moving

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Forced movement into and out of a smaller space (#973).

func squeezing(size grid.Size) grid.Mover {
	return grid.Mover{Size: size, Side: size.Side(), Squeezes: true}
}

func at(col, row int) grid.Square { return grid.Square{Col: col, Row: row} }

// A push goes on squeezed where only a smaller space is left, past a shut door too, which stays shut; one that every way
// of going on needs stops it.
func TestSpaceSqueezePush(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		walls []grid.Square
		door  *grid.Square
		want  PushPlan
	}{
		{"its far side meets a wall", []grid.Square{at(7, 3)}, nil, PushPlan{To: at(6, 2)}},
		{"over a shut door", nil, &grid.Square{Col: 5, Row: 2}, PushPlan{To: at(6, 2)}},
		{"past a shut door", nil, &grid.Square{Col: 7, Row: 2}, PushPlan{To: at(6, 2)}},
		{"into a shut door", []grid.Square{at(6, 3), at(7, 3)}, &grid.Square{Col: 6, Row: 2}, PushPlan{To: at(5, 2), Short: true}},
	} {
		terrain := terrainWith(tc.walls...)
		if tc.door != nil {
			terrain.Doors.Set(tc.door.Col, tc.door.Row, grid.DoorClosed)
		}
		got := PlanPush(terrain, grid.OccupantMap{}, squeezing(grid.SizeLarge), grid.Space{At: at(1, 2)}, at(4, 2), 10)
		if got != tc.want {
			t.Errorf("%s: PlanPush = %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// openOnly is a terrain that is wall everywhere but on the spaces given.
func openOnly(open ...grid.Space) grid.Terrain {
	t := terrainWith()
	for col := range t.Grid.Columns {
		for row := range t.Grid.Rows {
			sq := at(col, row)
			t.Walls.Set(col, row, !slices.ContainsFunc(open, func(s grid.Space) bool { return s.Has(sq) }))
		}
	}
	return t
}

// A rider gets off, or falls, onto a whole free square first; where only a smaller space is left, onto that.
func TestSpaceSqueezeLanding(t *testing.T) {
	t.Parallel()
	mount := grid.Space{At: at(2, 2), Side: 3}
	strip := []grid.Space{mount, {At: at(5, 3)}, {At: at(6, 3)}}
	rider := squeezing(grid.SizeLarge)
	occ := grid.OccupantMap{}

	got := LandingSquares(openOnly(strip...), mount, occ, rider)
	if want := []grid.Square{at(5, 2), at(5, 3)}; !slices.Equal(got, want) {
		t.Errorf("only smaller spaces: LandingSquares = %v, want %v", got, want)
	}
	whole := openOnly(append([]grid.Space{{At: at(5, 3), Side: 2}}, strip...)...)
	if got := LandingSquares(whole, mount, occ, rider); !slices.Equal(got, []grid.Square{at(5, 3)}) {
		t.Errorf("a whole square first: LandingSquares = %v, want (5, 3)", got)
	}
	far := openOnly(append([]grid.Space{{At: at(6, 0), Side: 2}}, strip...)...)
	if to, noRoom := ThrownSquare(far, occ, mount, rider); to != at(6, 0) || !noRoom {
		t.Errorf("thrown: %v noRoom %v, want the whole square (6, 0) away from the mount", to, noRoom)
	}
	if to, noRoom := ThrownSquare(openOnly(strip...), occ, mount, rider); to != at(5, 2) || noRoom {
		t.Errorf("thrown with no whole square: %v noRoom %v, want (5, 2) beside the mount", to, noRoom)
	}
}

// The creature a grappler drags follows to a whole free square first; where only a smaller space is left, to that.
func TestSpaceSqueezeDrag(t *testing.T) {
	t.Parallel()
	free := func(grid.Square) bool { return true }
	drag := func(terrain grid.Terrain) (grid.Square, bool) {
		d := DragOf(terrain, grid.Space{At: at(3, 3), Side: 2}, grid.Space{At: at(1, 3), Side: 2}, squeezing(grid.SizeLarge))
		d.To = at(5, 3)
		sq, ok := d.Walk(free)
		if ok && !d.MayLeave(sq, true) {
			t.Errorf("may not leave it on %v", sq)
		}
		return sq, ok
	}
	var corridor, open []grid.Square
	for col := range 10 {
		for row := range 8 {
			if row != 3 {
				corridor = append(corridor, at(col, row))
			}
		}
	}
	if sq, ok := drag(terrainWith(corridor...)); !ok || sq != at(3, 3) {
		t.Errorf("in a corridor: %v %v, want (3, 3) squeezed", sq, ok)
	}
	open = []grid.Square{at(3, 4)}
	if sq, ok := drag(terrainWith(open...)); !ok || sq != at(3, 2) {
		t.Errorf("a whole square beside the squeezed one: %v %v, want (3, 2)", sq, ok)
	}
}

// A landing's walk enters no shut door: the rider of a big mount does not get off, or fall beside it, through one.
func TestSpaceSqueezeLandingEntersNoShutDoor(t *testing.T) {
	t.Parallel()
	mount := grid.Space{At: at(2, 2), Side: 3}
	terrain := openOnly(mount, grid.Space{At: at(6, 2)}, grid.Space{At: at(6, 3)})
	terrain.Walls.Set(5, 2, false)
	terrain.Doors.Set(5, 2, grid.DoorClosed)
	rider, occ := squeezing(grid.SizeLarge), grid.OccupantMap{}
	if got := LandingSquares(terrain, mount, occ, rider); len(got) != 0 {
		t.Errorf("through a shut door: LandingSquares = %v, want none", got)
	}
	if to, noRoom := ThrownSquare(terrain, occ, mount, rider); !noRoom {
		t.Errorf("through a shut door: thrown onto %v beside the mount", to)
	}
	terrain.Doors.Set(5, 2, grid.DoorOpen)
	if got := LandingSquares(terrain, mount, occ, rider); len(got) == 0 {
		t.Errorf("through an open door: LandingSquares is empty")
	}
}
