package grid_test

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A creature put over a shut door opens it when it moves only when no smaller block leaves the door out.
func TestAShutDoorAlreadyInTheSpaceOpensWhenItIsNeeded(t *testing.T) {
	t.Parallel()
	m := squeezer(grid.SizeLarge)
	walled := open(4, "..#.", ".##.", "....")
	walled.Doors = grid.NewDoorLayer(walled.Grid)
	walled.Doors.Set(1, 0, grid.DoorClosed)
	plain := blank(5, 2)
	plain.Doors = grid.NewDoorLayer(plain.Grid)
	plain.Doors.Set(2, 0, grid.DoorClosed)
	for name, c := range map[string]struct {
		t        grid.Terrain
		from, to grid.Square
		door     grid.Square
		opens    bool
	}{
		"squeezed by walls": {walled, sq(0, 0), sq(1, 0), sq(1, 0), true},
		"in the open":       {plain, sq(1, 0), sq(2, 0), sq(2, 0), false},
	} {
		var want []grid.Square
		if c.opens {
			want = append(want, c.door)
		}
		mv := c.t.Move(c.from, c.to, nil, m)
		if mv.Blocked || !mv.Squeezed || mv.CostDFt != 100 || !slices.Equal(mv.Opens, want) {
			t.Errorf("%s: Move %+v", name, mv)
		}
		got := c.t.MoveUntil(c.from, c.to, nil, m, nil, 1000)
		if got.Reached != c.to || got.CostDFt != 100 || !slices.Equal(got.Opens, want) {
			t.Errorf("%s: MoveUntil %+v", name, got)
		}
		if !c.t.SqueezedAt(c.to, m) {
			t.Errorf("%s: SqueezedAt", name)
		}
	}
	// Staying put takes no step: the door stays shut, and it squeezes who stands over it.
	if mv := plain.Move(sq(1, 0), sq(1, 0), nil, m); len(mv.Opens) != 0 || !mv.Squeezed {
		t.Errorf("in place: %+v", mv)
	}
	// A jump opens no door, and one over a door it started on goes on as before.
	if mv := plain.Jump(sq(1, 0), sq(2, 0), nil, m); mv.Blocked || len(mv.Opens) != 0 {
		t.Errorf("jump: %+v", mv)
	}
}

// A Large space whose only two free squares touch at a corner is no room.
func TestTwoSquaresThatTouchAtACornerAreNoRoom(t *testing.T) {
	t.Parallel()
	m := squeezer(grid.SizeLarge)
	for name, tr := range map[string]grid.Terrain{
		"falling": open(4, "..##", "..##", "##..", "##.."),
		"rising":  open(4, "##..", "##..", "..##", "..##"),
	} {
		space := grid.Space{At: sq(1, 1), Side: 2}
		if _, room := tr.Stand(space); room != grid.RoomNone {
			t.Errorf("%s: Stand %d", name, room)
		}
		if room, by := tr.RoomFor(space, nil, m); room != grid.RoomNone || by != grid.StopWall {
			t.Errorf("%s: RoomFor %d %q", name, room, by)
		}
		if tr.SqueezedAt(sq(1, 1), m) {
			t.Errorf("%s: squeezed there", name)
		}
		walksOut(t, name, tr, m)
	}
}

// walksOut checks that a creature standing across the corner walks to every free space beside it.
func walksOut(t *testing.T, name string, tr grid.Terrain, m grid.Mover) {
	t.Helper()
	for _, to := range []grid.Square{sq(0, 0), sq(2, 2), sq(2, 0), sq(0, 2)} {
		if _, room := tr.Stand(grid.Space{At: to, Side: 2}); room != grid.RoomFree {
			continue
		}
		if mv := tr.Move(sq(1, 1), to, nil, m); mv.Blocked {
			t.Errorf("%s: out to %v: %+v", name, to, mv)
		}
	}
}

// A line that only goes by the corner, on one side of both walls, is refused at the step into that space too.
func TestAStepIntoTheCornerSpaceIsRefused(t *testing.T) {
	t.Parallel()
	tr := open(4, "....", "..#.", ".#..", "....")
	m := squeezer(grid.SizeLarge)
	if mv := tr.Move(sq(2, 0), sq(0, 2), nil, m); !mv.Blocked || mv.By != grid.StopWall {
		t.Errorf("Move: %+v", mv)
	}
	got := tr.MoveUntil(sq(2, 0), sq(0, 2), nil, m, nil, 1000)
	if got.Reached != sq(2, 0) || got.Reason != grid.StopWall {
		t.Errorf("MoveUntil: %+v", got)
	}
}

// No number of moves takes a creature between two walls that touch at a corner.
func TestNoRunOfMovesPassesTheCorner(t *testing.T) {
	t.Parallel()
	tr := open(4, "..##", "..##", "##..", "##..")
	m := squeezer(grid.SizeLarge)
	reached := []grid.Square{sq(0, 0)}
	add := func(at grid.Square) {
		if !slices.Contains(reached, at) {
			reached = append(reached, at)
		}
	}
	every := make([]grid.Square, 0, tr.Grid.Columns*tr.Grid.Rows)
	for row := range tr.Grid.Rows {
		for col := range tr.Grid.Columns {
			every = append(every, sq(col, row))
		}
	}
	for i := 0; i < len(reached); {
		for _, to := range every {
			add(tr.MoveUntil(reached[i], to, nil, m, nil, 1000).Reached)
			if !tr.Move(reached[i], to, nil, m).Blocked {
				add(to)
			}
		}
		i++
	}
	if slices.Contains(reached, sq(2, 2)) || slices.Contains(reached, sq(1, 1)) {
		t.Errorf("reached %v", reached)
	}
}

// A space over the edge is refused by the edge: no door would give it room.
func TestALockedDoorIsNotBlamedForASpaceOverTheEdge(t *testing.T) {
	t.Parallel()
	tr := blank(3, 3)
	tr.Doors = grid.NewDoorLayer(tr.Grid)
	tr.Doors.Set(2, 1, grid.DoorLocked)
	m := squeezer(grid.SizeLarge)
	if mv := tr.Move(sq(1, 0), sq(2, 0), nil, m); !mv.Blocked || mv.By != grid.StopWall {
		t.Errorf("Move: %+v", mv)
	}
	got := tr.MoveUntil(sq(1, 0), sq(2, 0), nil, m, nil, 1000)
	if got.Reason != grid.StopWall || got.LockedAt != (grid.Square{}) {
		t.Errorf("MoveUntil: %+v", got)
	}
}

// Cover is judged from and to the squares a squeezed space holds, not the wall beside them.
func TestSpaceCoverLeavesOutTheSquaresNotHeld(t *testing.T) {
	t.Parallel()
	tr := open(5, ".#...", "..#..")
	attacker, room := tr.Stand(grid.Space{At: sq(0, 0), Side: 2})
	if room != grid.RoomSqueezed {
		t.Fatalf("room %d", room)
	}
	target := grid.Space{At: sq(4, 0)}
	want := grid.CoverTotal
	for _, from := range attacker.Squares() {
		want = min(want, tr.CoverBetween(from, sq(4, 0), nil))
	}
	if from := tr.CoverBetween(sq(1, 0), sq(4, 0), nil); from >= want {
		t.Fatalf("the square not held gives %d, the held ones %d: the case shows nothing", from, want)
	}
	if got := tr.SpaceCover(attacker, target, nil); got != want {
		t.Errorf("attacker: cover %d, want %d", got, want)
	}
}

// The surface of a squeezed mover is that of the squares it holds.
func TestSqueezedSurfaceIsOfTheSquaresHeld(t *testing.T) {
	t.Parallel()
	tr := corridor1()
	tr.Surface = grid.NewSurfaceLayer(tr.Grid)
	for col := range 7 {
		tr.Surface.Set(col, 1, grid.SurfaceWater)
	}
	mv := tr.Move(sq(0, 1), sq(2, 1), nil, squeezer(grid.SizeLarge))
	if mv.Blocked || mv.Surface != grid.SurfaceWater || mv.SurfaceDFt != 100 {
		t.Errorf("%+v", mv)
	}
}

// A creature named by Once costs once in a big mover's walk, also after steps that take nobody, and a step costs for
// the squares it newly takes, not for those it already had.
func TestBigMoverPaysForTheSquaresItNewlyTakes(t *testing.T) {
	t.Parallel()
	tr := blank(8, 2)
	m := bigMover(grid.SizeLarge)
	once := grid.Occupant{Size: grid.SizeMedium, Once: 1}
	apart := grid.OccupantMap{sq(2, 0): once, sq(4, 0): once}
	mixed := grid.OccupantMap{sq(2, 0): once, sq(3, 0): once, sq(2, 1): {Size: grid.SizeMedium}}
	for name, c := range map[string]struct {
		occ  grid.OccupantMap
		to   grid.Square
		cost int
	}{"met again": {apart, sq(5, 0), 250 + 50}, "held already": {mixed, sq(4, 0), 200 + 50}} {
		if mv := tr.Move(sq(0, 0), c.to, c.occ, m); mv.Blocked || mv.CostDFt != c.cost {
			t.Errorf("%s: Move %+v", name, mv)
		}
		if got := tr.MoveUntil(sq(0, 0), c.to, c.occ, m, nil, 1000); got.Reached != c.to || got.CostDFt != c.cost {
			t.Errorf("%s: MoveUntil %+v", name, got)
		}
	}
}
