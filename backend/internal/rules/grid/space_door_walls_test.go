package grid_test

import (
	"math"
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The master's free walk (Mover.ThroughWalls) reads the doors as every walk does, and no wall stops it.
func TestThroughWallsADoorInTheSideWallIsNotInTheWay(t *testing.T) {
	t.Parallel()
	eachPassage(t, func(t *testing.T, p passage) {
		t.Helper()
		p.m.ThroughWalls = true
		p.eachDoorBeside(func(where string) {
			if got := p.t.MoveUntil(p.from, p.to, nil, p.m, nil, math.MaxInt); got.Reached != p.to || len(got.Opens) != 0 || got.Reason != grid.StopNone {
				t.Errorf("%s: %+v", where, got)
			}
		})
		across := p.doorAcross(5, grid.DoorClosed)
		if got := p.t.MoveUntil(p.from, p.to, nil, p.m, nil, math.MaxInt); got.Reached != p.to || !sameSquares(got.Opens, across) {
			t.Errorf("shut across: %+v, want %v opened", got, across)
		}
		p.doorAcross(5, grid.DoorLocked)
		if got := p.t.MoveUntil(p.from, p.to, nil, p.m, nil, math.MaxInt); got.Reached == p.to || got.Reason != grid.StopLocked || !slices.Contains(across, got.LockedAt) {
			t.Errorf("locked across: %+v", got)
		}
		p.doorAcross(5, grid.DoorBarred)
		if got := p.t.MoveUntil(p.from, p.to, nil, p.m, nil, math.MaxInt); got.Reached == p.to || got.Reason != grid.StopWall {
			t.Errorf("barred across: %+v", got)
		}
	})
}

// A walk through rock goes on, and a door in rock that leaves no smaller block free opens, or stops it, as before.
func TestThroughWallsRockStopsNothingAndADoorInItDoes(t *testing.T) {
	t.Parallel()
	tr := open(10, "...####...", "...####...", "...####...")
	tr.Doors = grid.NewDoorLayer(tr.Grid)
	m := squeezer(grid.SizeLarge)
	m.ThroughWalls = true
	if got := tr.MoveUntil(sq(0, 0), sq(8, 0), nil, m, nil, math.MaxInt); got.Reached != sq(8, 0) || got.Reason != grid.StopNone {
		t.Errorf("rock: %+v", got)
	}
	tr.Walls.Set(5, 1, false)
	tr.Doors.Set(5, 1, grid.DoorClosed)
	if got := tr.MoveUntil(sq(0, 0), sq(8, 0), nil, m, nil, math.MaxInt); got.Reached != sq(8, 0) || !slices.Equal(got.Opens, []grid.Square{sq(5, 1)}) {
		t.Errorf("a shut door in rock: %+v", got)
	}
	tr.Doors.Set(5, 1, grid.DoorLocked)
	if got := tr.MoveUntil(sq(0, 0), sq(8, 0), nil, m, nil, math.MaxInt); got.Reached == sq(8, 0) || got.Reason != grid.StopLocked || got.LockedAt != sq(5, 1) {
		t.Errorf("a locked door in rock: %+v", got)
	}
	if got := tr.MoveUntil(sq(0, 1), sq(8, 1), nil, grid.Mover{ThroughWalls: true}, nil, math.MaxInt); got.Reached != sq(4, 1) || got.Reason != grid.StopLocked {
		t.Errorf("one square: %+v", got)
	}
}

// The spaces of a walk: a door in the side wall is on none of them, one across is on those of the steps that take it.
func TestHeldAlongIsWhatTheWalkHolds(t *testing.T) {
	t.Parallel()
	eachPassage(t, func(t *testing.T, p passage) {
		t.Helper()
		side := p.at(3, 0)
		p.door(side, grid.DoorClosed)
		across := p.doorAcross(5, grid.DoorClosed)
		took := 0
		for i, s := range p.t.HeldAlong(grid.Space{At: p.from, Side: p.m.Side}, grid.LineSquares(p.from, p.to)) {
			if s.Has(side) {
				t.Errorf("step %d holds the door in the side wall", i)
			}
			if s.Has(across[0]) {
				took++
			}
		}
		if took != p.m.Side-1 {
			t.Errorf("the door across is held on %d steps, want %d", took, p.m.Side-1)
		}
	})
}
