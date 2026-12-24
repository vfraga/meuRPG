package grid_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A door opens, or stops a walk, only when the step cannot be made without its square (RN-26, #973).

var shutDoors = map[string]grid.Door{"shut": grid.DoorClosed, "locked": grid.DoorLocked, "barred": grid.DoorBarred, "secret": grid.DoorSecret}

// passage is a passage along the map, one size narrower than the creature, with the creature against one of its two walls:
// along says the step of the stored square, and at turns a square of the passage (steps along it, squares across it, from the
// wall the space leans on: 0 is in the wall) into one of the map.
type passage struct {
	name     string
	t        grid.Terrain
	m        grid.Mover
	from, to grid.Square
	at       func(along, across int) grid.Square
}

const passageLength = 9

// passages are the passages for a creature of the size: along the rows and the columns, with the space in the wall on
// either side.
func passages(size grid.Size) []passage {
	return []passage{newPassage(size, false, false), newPassage(size, false, true), newPassage(size, true, false), newPassage(size, true, true)}
}

func newPassage(size grid.Size, down, far bool) passage {
	n := size.Side()
	p := passage{name: fmt.Sprintf("size %d down %v far %v", size, down, far), m: squeezer(size)}
	// Across: a wall at 0, the passage from 1 to n-1, a wall at n. The space takes 0 to n-1, or 1 to n.
	stored := 0
	if far {
		stored = 1
	}
	flip := func(along, across int) grid.Square {
		if down {
			return sq(across, along)
		}
		return sq(along, across)
	}
	p.at = func(along, across int) grid.Square {
		if far {
			across = n - across
		}
		return flip(along, across)
	}
	g := flip(passageLength, n+1)
	p.t = grid.Terrain{Grid: grid.Grid{Columns: g.Col, Rows: g.Row}}
	p.t.Walls, p.t.Doors = grid.NewLayer(p.t.Grid), grid.NewDoorLayer(p.t.Grid)
	for along := range passageLength {
		p.wall(flip(along, 0))
		p.wall(flip(along, n))
	}
	p.from, p.to = flip(0, stored), flip(passageLength-n, stored)
	return p
}

// eachDoorBeside checks the passage with each kind of shut door in each square of the wall the creature leans on.
func (p passage) eachDoorBeside(check func(where string)) {
	for name, door := range shutDoors {
		for along := range passageLength {
			beside := p.at(along, 0)
			p.door(beside, door)
			check(fmt.Sprintf("%s at %d", name, along))
			p.door(beside, grid.DoorNone)
			p.wall(beside)
		}
	}
}

func (p passage) wall(s grid.Square) { p.t.Walls.Set(s.Col, s.Row, true) }

// door puts a door on the square, in the wall or across the passage.
func (p passage) door(s grid.Square, d grid.Door) {
	p.t.Walls.Set(s.Col, s.Row, false)
	p.t.Doors.Set(s.Col, s.Row, d)
}

// doorAcross puts a door on every square across the passage and returns them.
func (p passage) doorAcross(along int, d grid.Door) (out []grid.Square) {
	for across := 1; across < p.m.Side; across++ {
		out = append(out, p.at(along, across))
		p.door(p.at(along, across), d)
	}
	return out
}

func sameSquares(a, b []grid.Square) bool {
	return len(a) == len(b) && !slices.ContainsFunc(a, func(s grid.Square) bool { return !slices.Contains(b, s) })
}

func eachPassage(t *testing.T, check func(t *testing.T, p passage)) {
	t.Helper()
	for _, size := range []grid.Size{grid.SizeLarge, grid.SizeHuge} {
		for _, p := range passages(size) {
			t.Run(p.name, func(t *testing.T) {
				t.Parallel()
				check(t, p)
			})
		}
	}
}

// Whatever door is in the wall the creature leans on, the walk goes by: it opens nothing, stops nowhere, costs what it costs
// along a plain wall, and the squares offered are the same.
func TestADoorInTheSideWallIsNotInTheWay(t *testing.T) {
	t.Parallel()
	eachPassage(t, func(t *testing.T, p passage) {
		t.Helper()
		plain := p.t.Move(p.from, p.to, nil, p.m)
		reach := p.t.Reach(p.from, 1000, nil, p.m)
		p.eachDoorBeside(func(where string) {
			if mv := p.t.Move(p.from, p.to, nil, p.m); mv.Blocked || len(mv.Opens) != 0 || mv.CostDFt != plain.CostDFt || !mv.Squeezed {
				t.Errorf("%s: Move %+v", where, mv)
			}
			if got := p.t.MoveUntil(p.from, p.to, nil, p.m, nil, math.MaxInt); got.Reached != p.to || len(got.Opens) != 0 || got.Reason != grid.StopNone {
				t.Errorf("%s: MoveUntil %+v", where, got)
			}
			if got := p.t.Reach(p.from, 1000, nil, p.m); !slices.Equal(got, reach) {
				t.Errorf("%s: Reach %v, want %v", where, got, reach)
			}
		})
	})
}

// A door across the passage still opens, or stops the walk, and the one in the side wall beside it stays shut.
func TestADoorAcrossThePassageIsInTheWay(t *testing.T) {
	t.Parallel()
	eachPassage(t, func(t *testing.T, p passage) {
		t.Helper()
		const along = 5
		p.door(p.at(along, 0), grid.DoorClosed)
		across := p.doorAcross(along, grid.DoorClosed)
		mv := p.t.Move(p.from, p.to, nil, p.m)
		got := p.t.MoveUntil(p.from, p.to, nil, p.m, nil, math.MaxInt)
		if mv.Blocked || !sameSquares(mv.Opens, across) || got.Reached != p.to || !sameSquares(got.Opens, across) {
			t.Errorf("shut: Move %+v, MoveUntil %+v, want %v opened", mv, got, across)
		}
		for name, door := range map[string]grid.Door{"locked": grid.DoorLocked, "barred": grid.DoorBarred, "secret": grid.DoorSecret} {
			p.doorAcross(along, door)
			mv, got := p.t.Move(p.from, p.to, nil, p.m), p.t.MoveUntil(p.from, p.to, nil, p.m, nil, math.MaxInt)
			if !mv.Blocked || got.Reached == p.to || len(got.Opens) != 0 {
				t.Errorf("%s: Move %+v, MoveUntil %+v, want stopped", name, mv, got)
			}
			if locked := got.Reason == grid.StopLocked && slices.Contains(across, got.LockedAt); locked != (door == grid.DoorLocked) {
				t.Errorf("%s: MoveUntil %+v", name, got)
			}
		}
	})
}

// A step beside a door across the passage is made without its square: the door opens on the step that takes it.
func TestADoorAheadOpensOnlyWhenItsSquareIsNeeded(t *testing.T) {
	t.Parallel()
	eachPassage(t, func(t *testing.T, p passage) {
		t.Helper()
		across := p.doorAcross(p.m.Side, grid.DoorClosed) // right ahead of the space
		line := grid.LineSquares(p.from, p.to)
		if mv := p.t.Move(p.from, line[0], nil, p.m); mv.Blocked || len(mv.Opens) != 0 || !mv.Squeezed {
			t.Errorf("against the door: %+v", mv)
		}
		if mv := p.t.Move(p.from, line[1], nil, p.m); mv.Blocked || !sameSquares(mv.Opens, across) {
			t.Errorf("through the door: %+v", mv)
		}
	})
}

// A door as wide as a creature that is not squeezed opens whole, and the creature goes through it whole.
func TestADoorAsWideAsTheCreatureOpensWhole(t *testing.T) {
	t.Parallel()
	for _, size := range []grid.Size{grid.SizeLarge, grid.SizeHuge} {
		n := size.Side()
		tr := blank(12, n+2)
		tr.Doors = grid.NewDoorLayer(tr.Grid)
		var doors []grid.Square
		for row := range tr.Grid.Rows {
			if row == 0 || row > n {
				tr.Walls.Set(5, row, true)
				continue
			}
			doors = append(doors, sq(5, row))
			tr.Doors.Set(5, row, grid.DoorClosed)
		}
		mv := tr.Move(sq(0, 1), sq(8, 1), nil, squeezer(size))
		if mv.Blocked || !sameSquares(mv.Opens, doors) || mv.Squeezed {
			t.Errorf("size %d: %+v, want %v opened", size, mv, doors)
		}
	}
}

// Whoever stands beside the doorway a creature ends in has not been left: the door the walk opened is held at its end.
func TestAWalkThatEndsInTheDoorwayItOpenedLeavesNoReach(t *testing.T) {
	t.Parallel()
	tr := blank(12, 8)
	tr.Doors = grid.NewDoorLayer(tr.Grid)
	for row := range tr.Grid.Rows {
		tr.Walls.Set(6, row, row != 4)
	}
	tr.Doors.Set(6, 4, grid.DoorClosed)
	beside := grid.Space{At: sq(5, 3), Side: 1}
	if got := tr.SpaceLeavesReach(sq(2, 4), sq(6, 4), 2, beside, 5); got.Leaves {
		t.Errorf("in the doorway: %+v, want nobody left", got)
	}
	if got := tr.SpaceLeavesReach(sq(2, 4), sq(8, 4), 2, beside, 5); !got.Leaves || got.LastInReach != sq(6, 4) {
		t.Errorf("past the doorway: %+v, want left at 6,4", got)
	}
}

// The reason of a refusal is what stops the step: the lock of a door in the side wall is not it.
func TestALockInTheSideWallIsNotTheReason(t *testing.T) {
	t.Parallel()
	eachPassage(t, func(t *testing.T, p passage) {
		t.Helper()
		const along = 5
		p.door(p.at(along, 0), grid.DoorLocked)
		for name, door := range map[string]grid.Door{"barred": grid.DoorBarred, "secret": grid.DoorSecret} {
			p.doorAcross(along, door)
			if got := p.t.MoveUntil(p.from, p.to, nil, p.m, nil, math.MaxInt); got.Reached == p.to || got.Reason != grid.StopWall {
				t.Errorf("%s: MoveUntil %+v, want the wall as the reason", name, got)
			}
		}
	})
}
