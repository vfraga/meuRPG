package grid_test

import (
	"math"
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A door narrower than the smaller block of the creature, in a wall one square thick, on the master's free walk (#973). The
// creature leans on the wall before the step that takes the door's square: that its block covered it does not count.

// narrowDoor is a wall along column 6 with a door of one square in it, on the given row; turned, columns and rows change places.
func narrowDoor(row int, d grid.Door, turned bool) grid.Terrain {
	t := blank(16, 16)
	t.Doors = grid.NewDoorLayer(t.Grid)
	for r := range t.Grid.Rows {
		if r == row {
			continue
		}
		wall := turn(sq(6, r), turned)
		t.Walls.Set(wall.Col, wall.Row, true)
	}
	door := turn(sq(6, row), turned)
	t.Doors.Set(door.Col, door.Row, d)
	return t
}

func turn(s grid.Square, turned bool) grid.Square {
	if turned {
		return sq(s.Row, s.Col)
	}
	return s
}

func throughWalls(size grid.Size) grid.Mover {
	m := squeezer(size)
	m.ThroughWalls = true
	return m
}

func freeWalk(t grid.Terrain, from, to grid.Square, size grid.Size) grid.Stopped {
	return t.MoveUntil(from, to, nil, throughWalls(size), nil, math.MaxInt)
}

// unopened are the doors that do not open, and why each stops a walk.
var unopened = map[grid.Door]grid.StopReason{grid.DoorLocked: grid.StopLocked, grid.DoorBarred: grid.StopWall, grid.DoorSecret: grid.StopWall}

// approach is a straight way to the wall of narrowDoor and past it, and the last square before it.
type approach struct {
	name           string
	from, last, to grid.Square
	turned         bool
}

// approaches are the ways from the four sides for a creature of the side: the stored square is the top-left one, so the
// last square before the wall is on another column from the right than from the left.
func approaches(side int) []approach {
	return []approach{
		{"from the left", sq(1, 5), sq(7-side, 5), sq(9, 5), false},
		{"from the right", sq(10, 5), sq(6, 5), sq(1, 5), false},
		{"from above", sq(5, 1), sq(5, 7-side), sq(5, 9), true},
		{"from below", sq(5, 10), sq(5, 6), sq(5, 1), true},
	}
}

// eachApproach is every way to the wall for a Huge and a Gargantuan creature, with the door on every row of its space.
func eachApproach(check func(size grid.Size, row int, way approach)) {
	for _, size := range []grid.Size{grid.SizeHuge, grid.SizeGargantuan} {
		for row := 5; row < 5+size.Side(); row++ {
			for _, way := range approaches(size.Side()) {
				check(size, row, way)
			}
		}
	}
}

func TestThroughWallsANarrowDoorThatDoesNotOpenStopsTheStepThatTakesIt(t *testing.T) {
	t.Parallel()
	eachApproach(func(size grid.Size, row int, way approach) {
		for door, reason := range unopened {
			got := freeWalk(narrowDoor(row, door, way.turned), way.from, way.to, size)
			if got.Reached != way.last || got.Reason != reason || len(got.Opens) != 0 {
				t.Errorf("size %d, %s, door %d on row %d: %+v, want stopped on %v", size, way.name, door, row, got, way.last)
			}
		}
	})
}

func TestThroughWallsANarrowShutDoorOpens(t *testing.T) {
	t.Parallel()
	eachApproach(func(size grid.Size, row int, way approach) {
		got := freeWalk(narrowDoor(row, grid.DoorClosed, way.turned), way.from, way.to, size)
		if door := turn(sq(6, row), way.turned); got.Reached != way.to || !slices.Equal(got.Opens, []grid.Square{door}) {
			t.Errorf("size %d, %s, row %d: %+v, want the door opened", size, way.name, row, got)
		}
	})
}

// On open floor, with a door of one square: a creature with the door locked under its space, and one that leans on it,
// walk away from it.
func TestThroughWallsALockedDoorKeepsNobodyIn(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		from grid.Square
		to   []grid.Square
	}{
		"held":      {sq(5, 5), []grid.Square{sq(9, 5), sq(1, 5), sq(5, 1), sq(5, 9), sq(2, 2), sq(8, 8), sq(8, 2), sq(2, 8)}},
		"leaned on": {sq(4, 5), []grid.Square{sq(1, 5), sq(4, 1), sq(4, 9), sq(1, 2), sq(1, 8)}},
		"beyond":    {sq(6, 5), []grid.Square{sq(9, 5), sq(6, 1), sq(6, 9), sq(9, 2), sq(9, 8)}},
	} {
		for _, row := range []int{5, 6, 7} {
			for _, to := range tc.to {
				if got := freeWalk(narrowDoor(row, grid.DoorLocked, false), tc.from, to, grid.SizeHuge); got.Reached != to || got.Reason != grid.StopNone {
					t.Errorf("%s, the door on row %d, to %v: %+v", name, row, to, got)
				}
			}
		}
	}
}
