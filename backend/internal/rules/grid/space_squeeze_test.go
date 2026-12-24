package grid_test

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

func squeezer(size grid.Size) grid.Mover {
	m := bigMover(size)
	m.Squeezes = true
	return m
}

// corridor1 is a passage one square wide along row 1.
func corridor1() grid.Terrain { return open(7, "#######", ".......", "#######") }

func TestSqueezeThroughAPassageOneWide(t *testing.T) {
	t.Parallel()
	tr := corridor1()
	m := squeezer(grid.SizeLarge)
	mv := tr.Move(sq(0, 1), sq(5, 1), nil, m)
	// Each square costs 5 ft, and 5 ft more squeezed.
	if mv.Blocked || !mv.Squeezed || mv.CostDFt != 250+250 || mv.SqueezeDFt != 250 || len(mv.Entered) != 5 {
		t.Errorf("Move: %+v", mv)
	}
	got := tr.MoveUntil(sq(0, 1), sq(5, 1), nil, m, nil, 1000)
	if got.Reached != sq(5, 1) || got.CostDFt != 500 || !tr.SqueezedAt(got.Reached, m) {
		t.Errorf("MoveUntil: %+v", got)
	}
	got = tr.MoveUntil(sq(0, 1), sq(5, 1), nil, m, nil, 299)
	if got.Reached != sq(2, 1) || got.CostDFt != 200 || got.Reason != grid.StopMovement {
		t.Errorf("out of movement: %+v", got)
	}
	tr.Difficult = grid.NewLayer(tr.Grid)
	tr.Difficult.Set(3, 1, true)
	if mv := tr.Move(sq(0, 1), sq(5, 1), nil, m); mv.CostDFt != 550 {
		t.Errorf("difficult adds up with squeezing: %+v", mv)
	}
}

func TestSqueezingIsOneSwitch(t *testing.T) {
	t.Parallel()
	tr := corridor1()
	if mv := tr.Move(sq(0, 1), sq(5, 1), nil, bigMover(grid.SizeLarge)); !mv.Blocked || mv.By != grid.StopWall {
		t.Errorf("without Squeezes: %+v", mv)
	}
	if tr.SqueezedAt(sq(2, 1), bigMover(grid.SizeLarge)) {
		t.Error("a mover that does not squeeze is never squeezed")
	}
	if mv := tr.Jump(sq(0, 1), sq(5, 1), nil, squeezer(grid.SizeLarge)); !mv.Blocked {
		t.Errorf("a jump does not squeeze: %+v", mv)
	}
	if mv := tr.Move(sq(0, 1), sq(5, 1), nil, grid.Mover{Squeezes: true}); mv.Squeezed || mv.CostDFt != 250 {
		t.Errorf("one square is never squeezed: %+v", mv)
	}
}

func TestSqueezeThroughADoorOneWide(t *testing.T) {
	t.Parallel()
	tr := open(7, "...#...", ".......", "...#...")
	tr.Doors = grid.NewDoorLayer(tr.Grid)
	tr.Doors.Set(3, 1, grid.DoorClosed)
	m := squeezer(grid.SizeLarge)
	door := []grid.Square{sq(3, 1)}
	mv := tr.Move(sq(0, 0), sq(5, 0), nil, m)
	if mv.Blocked || mv.Squeezed || !slices.Equal(mv.Opens, door) {
		t.Errorf("Move: %+v", mv)
	}
	got := tr.MoveUntil(sq(0, 0), sq(5, 0), nil, m, nil, 1000)
	if got.Reached != sq(5, 0) || !slices.Equal(got.Opens, door) || got.CostDFt != mv.CostDFt || tr.SqueezedAt(got.Reached, m) {
		t.Errorf("out again into a free space: %+v", got)
	}
	// Past the door, the free steps cost as they do for anybody.
	if out := tr.Move(sq(4, 0), sq(5, 0), nil, m); out.CostDFt != 50 || out.Squeezed {
		t.Errorf("in the open: %+v", out)
	}
}

func TestSqueezeDoesNotSlipBetweenCorners(t *testing.T) {
	t.Parallel()
	tr := open(4, "..##", "..##", "##..", "##..")
	m := squeezer(grid.SizeLarge)
	// The space across the corner has only two free squares, which touch at that corner: it is no room.
	for _, to := range []grid.Square{sq(1, 1), sq(2, 2)} {
		if mv := tr.Move(sq(0, 0), to, nil, m); !mv.Blocked || mv.By != grid.StopWall {
			t.Errorf("to %v: %+v", to, mv)
		}
		got := tr.MoveUntil(sq(0, 0), to, nil, m, nil, 1000)
		if got.Reached != sq(0, 0) || got.Reason != grid.StopWall {
			t.Errorf("MoveUntil stops before the corner: %+v", got)
		}
	}
}

func TestHugeSqueezesThroughTwoWideOnly(t *testing.T) {
	t.Parallel()
	m := squeezer(grid.SizeHuge)
	two := open(6, "######", "......", "......", "######")
	if mv := two.Move(sq(0, 1), sq(3, 1), nil, m); mv.Blocked || !mv.Squeezed || mv.CostDFt != 300 {
		t.Errorf("two wide: %+v", mv)
	}
	one := open(8, "...#....", "........", "...#....", "...#....")
	if mv := one.Move(sq(0, 0), sq(5, 0), nil, m); !mv.Blocked || mv.By != grid.StopWall {
		t.Errorf("one wide: %+v", mv)
	}
}

// Only terrain makes a creature squeeze: one in the way refuses as it does a whole space, and no square of the space is
// given up to keep clear of it.
func TestACreatureNeverMakesAMoverSqueeze(t *testing.T) {
	t.Parallel()
	tr := blank(8, 2)
	m := squeezer(grid.SizeLarge)
	foe := grid.OccupantMap{sq(3, 0): {Size: grid.SizeMedium, Hostile: true}}
	if mv := tr.Move(sq(0, 0), sq(5, 0), foe, m); !mv.Blocked || mv.By != grid.StopOccupied {
		t.Errorf("past a hostile creature: %+v", mv)
	}
	ally := grid.OccupantMap{sq(3, 1): {Size: grid.SizeMedium}}
	if mv := tr.Move(sq(0, 0), sq(2, 0), ally, m); !mv.Blocked || mv.By != grid.StopOccupied {
		t.Errorf("ending on an ally: %+v", mv)
	}
	got := tr.MoveUntil(sq(0, 0), sq(2, 0), ally, m, nil, 1000)
	if got.Reached != sq(1, 0) || got.CostDFt != 50 || got.Reason != grid.StopOccupied || tr.SqueezedAt(got.Reached, m) {
		t.Errorf("MoveUntil: %+v", got)
	}
	if mv := tr.Move(sq(0, 0), sq(5, 0), ally, m); mv.Blocked || mv.Squeezed || mv.SqueezeDFt != 0 || mv.CostDFt != 250+50 {
		t.Errorf("past an ally: %+v", mv)
	}
}

// A squeezed mover holds every square of its space it can stand on, so rubble there costs; a door it can do without stays shut.
func TestSqueezedHoldsEverySquareItCanStandOn(t *testing.T) {
	t.Parallel()
	tr := open(5, ".....", "...#.")
	tr.Doors = grid.NewDoorLayer(tr.Grid)
	tr.Doors.Set(3, 0, grid.DoorClosed)
	m := squeezer(grid.SizeLarge)
	if mv := tr.Move(sq(1, 0), sq(2, 0), nil, m); mv.Blocked || len(mv.Opens) != 0 || mv.CostDFt != 100 {
		t.Errorf("a door in the space: %+v", mv)
	}
	tr.Doors = nil
	tr.Difficult = grid.NewLayer(tr.Grid)
	tr.Difficult.Set(3, 0, true)
	if mv := tr.Move(sq(1, 0), sq(2, 0), nil, m); mv.Blocked || mv.CostDFt != 150 || mv.SqueezeDFt != 50 {
		t.Errorf("rubble in the space: %+v", mv)
	}
}

func TestSqueezedStartWalksOut(t *testing.T) {
	t.Parallel()
	tr := open(7, "###....", ".......", ".......")
	m := squeezer(grid.SizeLarge)
	mv := tr.Move(sq(0, 0), sq(3, 0), nil, m)
	if mv.Blocked || mv.Squeezed {
		t.Errorf("from a wall into the open: %+v", mv)
	}
	if got := tr.MoveUntil(sq(0, 0), sq(0, 0), nil, m, nil, 1000); got.Reached != sq(0, 0) || !tr.SqueezedAt(got.Reached, m) {
		t.Errorf("staying: %+v", got)
	}
	if mv := tr.Move(sq(0, 0), sq(0, 0), nil, m); !mv.Squeezed {
		t.Errorf("staying, Move: %+v", mv)
	}
}

func TestRoomFor(t *testing.T) {
	t.Parallel()
	tr := open(5, "..#..", ".....", ".....")
	tr.Doors = grid.NewDoorLayer(tr.Grid)
	tr.Doors.Set(4, 2, grid.DoorClosed)
	occ := grid.OccupantMap{sq(0, 2): {Size: grid.SizeMedium}, sq(3, 2): {Size: grid.SizeTiny}}
	large, tiny := bigMover(grid.SizeLarge), grid.Mover{Size: grid.SizeTiny}
	cases := []struct {
		name string
		s    grid.Space
		m    grid.Mover
		room grid.Room
		by   grid.StopReason
	}{
		{"open floor", grid.Space{At: sq(0, 0), Side: 2}, large, grid.RoomFree, grid.StopNone},
		{"a wall", grid.Space{At: sq(1, 0), Side: 2}, large, grid.RoomSqueezed, grid.StopWall},
		{"over the edge", grid.Space{At: sq(4, 0), Side: 2}, large, grid.RoomNone, grid.StopWall},
		{"off the grid", grid.Space{At: sq(5, 0), Side: 2}, large, grid.RoomNone, grid.StopWall},
		{"a creature", grid.Space{At: sq(0, 1), Side: 2}, large, grid.RoomNone, grid.StopOccupied},
		{"a creature on a square held squeezed", grid.Space{At: sq(2, 0), Side: 2}, large, grid.RoomSqueezed, grid.StopWall},
		{"a shut door", grid.Space{At: sq(4, 2)}, grid.Mover{}, grid.RoomNone, grid.StopWall},
		{"one square on a creature", grid.Space{At: sq(0, 2)}, grid.Mover{}, grid.RoomNone, grid.StopOccupied},
		{"Tiny with Tiny", grid.Space{At: sq(3, 2)}, tiny, grid.RoomFree, grid.StopNone},
		{"Tiny with Medium", grid.Space{At: sq(0, 2)}, tiny, grid.RoomNone, grid.StopOccupied},
	}
	for _, c := range cases {
		if room, by := tr.RoomFor(c.s, occ, c.m); room != c.room || by != c.by {
			t.Errorf("%s: room %d %q, want %d %q", c.name, room, by, c.room, c.by)
		}
	}
}

// The speed, the cost and the surface of a big mover's MoveUntil are those of
// the squares most of its space is on, not of its stored square.
func TestBigMoverUntilCostsAndSpeeds(t *testing.T) {
	t.Parallel()
	tr := blank(6, 2)
	tr.Surface = grid.NewSurfaceLayer(tr.Grid)
	for _, s := range []grid.Square{sq(2, 1), sq(3, 0), sq(3, 1)} {
		tr.Surface.Set(s.Col, s.Row, grid.SurfaceWater)
	}
	m := bigMover(grid.SizeLarge)
	got := tr.MoveUntil(sq(0, 0), sq(2, 0), nil, m, nil, 1000)
	if got.Reached != sq(2, 0) || got.CostDFt != 150 || got.Reason != grid.StopNone {
		t.Errorf("%+v, want 50 of swimming", got)
	}
	m.Speeds = &grid.Speeds{FloorDFt: 300, WaterDFt: 100}
	got = tr.MoveUntil(sq(0, 0), sq(2, 0), nil, m, nil, 1000)
	if got.Reached != sq(1, 0) || got.CostDFt != 50 || got.Reason != grid.StopMovement {
		t.Errorf("%+v, want stopped at the water speed", got)
	}
}

// A space with a square off the grid is never squeezed.
func TestSpaceOverTheEdgeIsNotSqueezed(t *testing.T) {
	t.Parallel()
	tr := blank(3, 3)
	m := squeezer(grid.SizeLarge)
	if mv := tr.Move(sq(0, 0), sq(2, 0), nil, m); !mv.Blocked || mv.By != grid.StopWall {
		t.Errorf("Move: %+v", mv)
	}
	if got := tr.MoveUntil(sq(0, 0), sq(2, 0), nil, m, nil, 1000); got.Reached != sq(1, 0) {
		t.Errorf("MoveUntil: %+v", got)
	}
	if tr.SqueezedAt(sq(2, 0), m) {
		t.Error("squeezed over the edge")
	}
}

func TestACreatureInTheCorridorRefusesASqueezedMover(t *testing.T) {
	t.Parallel()
	tr := corridor1()
	m := squeezer(grid.SizeLarge)
	foe := grid.OccupantMap{sq(3, 1): {Size: grid.SizeMedium, Hostile: true}}
	if mv := tr.Move(sq(0, 1), sq(1, 1), foe, m); mv.Blocked {
		t.Fatalf("short of the creature: %+v", mv)
	}
	if mv := tr.Move(sq(0, 1), sq(2, 1), foe, m); !mv.Blocked || mv.By != grid.StopOccupied {
		t.Errorf("onto it: %+v", mv)
	}
}

// A mover with no free block at its start is not kept in by who stands there.
func TestSqueezerWithNoFreeBlockWalksOut(t *testing.T) {
	t.Parallel()
	m := squeezer(grid.SizeLarge)
	walled := open(5, "##...", "##...")
	if mv := walled.Move(sq(0, 0), sq(2, 0), nil, m); mv.Blocked {
		t.Errorf("out of a wall: %+v", mv)
	}
	all := grid.OccupantMap{}
	for _, s := range (grid.Space{Side: 2}).Squares() {
		all[s] = grid.Occupant{Size: grid.SizeMedium, Hostile: true}
	}
	if mv := blank(5, 2).Move(sq(0, 0), sq(2, 0), all, m); mv.Blocked || mv.Squeezed || mv.CostDFt != 100 {
		t.Errorf("from under creatures: %+v", mv)
	}
}

func TestRefusedSqueezerReadsWhatStoppedItsBlock(t *testing.T) {
	t.Parallel()
	m := squeezer(grid.SizeLarge)
	foe := grid.OccupantMap{sq(3, 1): {Size: grid.SizeMedium, Hostile: true}}
	door := corridor1()
	door.Doors = grid.NewDoorLayer(door.Grid)
	door.Doors.Set(3, 1, grid.DoorLocked)
	for _, row := range []int{0, 1} {
		got := door.MoveUntil(sq(0, row), sq(5, row), foe, m, nil, 1000)
		if got.Reason != grid.StopLocked || got.LockedAt != sq(3, 1) || got.Reached != sq(2, row) {
			t.Errorf("row %d, locked door: %+v", row, got)
		}
		got = corridor1().MoveUntil(sq(0, row), sq(5, row), foe, m, nil, 1000)
		if got.Reason != grid.StopOccupied || got.Reached != sq(1, row) {
			t.Errorf("row %d, creature: %+v", row, got)
		}
	}
}

func TestStayingSqueezedAgreesWithSqueezedAt(t *testing.T) {
	t.Parallel()
	tr := open(4, "....", ".#..")
	m := squeezer(grid.SizeLarge)
	mv := tr.Move(sq(0, 0), sq(0, 0), nil, m)
	if !mv.Squeezed || !tr.SqueezedAt(sq(0, 0), m) {
		t.Errorf("%+v", mv)
	}
}

// A mover that starts squeezed has stood on the squares it holds: it does not pay for them again.
func TestSqueezedStartDoesNotPayForItsOwnSquares(t *testing.T) {
	t.Parallel()
	tr := corridor1()
	tr.Difficult = grid.NewLayer(tr.Grid)
	tr.Difficult.Set(1, 1, true)
	if mv := tr.Move(sq(0, 1), sq(1, 1), nil, squeezer(grid.SizeLarge)); mv.Blocked || mv.CostDFt != 100 {
		t.Errorf("Move() = %+v, want cost 100", mv)
	}
}

func TestStandIsTheSquaresOfTheSpaceThatCanBeStoodOn(t *testing.T) {
	t.Parallel()
	tr := open(6, "......", "###...", "......", "......")
	tr.Doors = grid.NewDoorLayer(tr.Grid)
	tr.Doors.Set(4, 0, grid.DoorClosed)
	cases := []struct {
		name  string
		s     grid.Space
		room  grid.Room
		holds []grid.Square
	}{
		{"whole", grid.Space{At: sq(4, 1), Side: 2}, grid.RoomFree, []grid.Square{sq(4, 1), sq(5, 1), sq(4, 2), sq(5, 2)}},
		{"a row in the wall", grid.Space{At: sq(0, 1), Side: 3}, grid.RoomSqueezed, []grid.Square{sq(0, 2), sq(1, 2), sq(2, 2), sq(0, 3), sq(1, 3), sq(2, 3)}},
		{"half in a wall", grid.Space{At: sq(0, 0), Side: 2}, grid.RoomSqueezed, []grid.Square{sq(0, 0), sq(1, 0)}},
		{"a shut door is no floor", grid.Space{At: sq(3, 0), Side: 2}, grid.RoomSqueezed, []grid.Square{sq(3, 0), sq(3, 1), sq(4, 1)}},
		{"one square", grid.Space{At: sq(0, 1)}, grid.RoomNone, []grid.Square{sq(0, 1)}},
		{"a wall across the middle", grid.Space{At: sq(0, 0), Side: 3}, grid.RoomNone, []grid.Square{sq(0, 0), sq(1, 0), sq(2, 0), sq(0, 1), sq(1, 1), sq(2, 1), sq(0, 2), sq(1, 2), sq(2, 2)}},
		{"off the grid", grid.Space{At: sq(5, 0), Side: 2}, grid.RoomNone, []grid.Square{sq(5, 0), sq(6, 0), sq(5, 1), sq(6, 1)}},
	}
	for _, c := range cases {
		got, room := tr.Stand(c.s)
		if room != c.room || !slices.Equal(got.Squares(), c.holds) || got.Whole() != c.s {
			t.Errorf("%s: room %d holding %v, want %d %v", c.name, room, got.Squares(), c.room, c.holds)
		}
	}
}

// Every question about a squeezed space is answered from the squares it holds.
func TestSpaceMethodsReadOnlyTheSquaresHeld(t *testing.T) {
	t.Parallel()
	tr := open(8, "..##....", "........")
	s, room := tr.Stand(grid.Space{At: sq(1, 0), Side: 2})
	if room != grid.RoomSqueezed {
		t.Fatalf("room %d", room)
	}
	held := []grid.Square{sq(1, 0), sq(1, 1), sq(2, 1)}
	if !slices.Equal(s.Squares(), held) || s.Has(sq(2, 0)) || !s.Has(sq(2, 1)) || s.Any(func(at grid.Square) bool { return at == sq(2, 0) }) {
		t.Errorf("squares %v", s.Squares())
	}
	if s.MoveTo(s.At) != s || s.MoveTo(sq(4, 0)) != (grid.Space{At: sq(4, 0), Side: 2}) {
		t.Error("MoveTo keeps what it holds only where it is")
	}
}

// A squeezed space is measured, covered and left by the squares it holds.
func TestSqueezedSpaceIsMeasuredFromTheSquaresHeld(t *testing.T) {
	t.Parallel()
	tr := open(8, "..##....", "........")
	s, _ := tr.Stand(grid.Space{At: sq(1, 0), Side: 2})
	far := grid.Space{At: sq(4, 1)}
	if dc, dr := grid.Gap(s, far); dc != 2 || dr != 0 {
		t.Errorf("Gap %d %d", dc, dr)
	}
	if grid.SpaceRangeSquares(s, far) != 2 || s.Overlaps(grid.Space{At: sq(2, 0)}) || !s.Overlaps(grid.Space{At: sq(2, 1)}) {
		t.Errorf("range %d", grid.SpaceRangeSquares(s, far))
	}
	if got := s.Nearest(sq(3, 0)); got != sq(2, 1) {
		t.Errorf("Nearest %v", got)
	}
	if got := s.Edge(grid.Direction{Dx: 1}); got != sq(1, 0) && got != sq(2, 1) {
		t.Errorf("Edge %v", got)
	}
	if got := tr.SpaceCover(far, s, grid.Squares{sq(2, 0)}); got != grid.CoverNone {
		t.Errorf("cover %d", got)
	}
	if re := grid.SpaceLeavesReach(sq(4, 0), sq(5, 0), 1, s, 10); !re.Leaves {
		t.Error("the reactor's held square is 10 ft from the start")
	}
	if re := grid.SpaceLeavesReach(sq(2, 0), sq(5, 0), 1, s, 0); re.Leaves {
		t.Error("a square the reactor does not hold is not where it is")
	}
}

// The master's drop asks a terrain of walls only: columns, shut doors and no-pass squares refuse nothing, and a
// creature refuses only on a square that is no wall.
func TestRoomForOnWallsAlone(t *testing.T) {
	t.Parallel()
	full := open(5, "#....", ".....")
	walls := grid.Terrain{Grid: full.Grid, Walls: full.Walls}
	m := squeezer(grid.SizeLarge)
	s := grid.Space{At: sq(0, 0), Side: 2}
	if room, _ := walls.RoomFor(s, grid.OccupantMap{sq(0, 0): {}}, m); room != grid.RoomSqueezed {
		t.Errorf("a creature in the wall: %d", room)
	}
	if room, by := walls.RoomFor(s, grid.OccupantMap{sq(1, 1): {}}, m); room != grid.RoomNone || by != grid.StopOccupied {
		t.Errorf("a creature on the floor: %d %q", room, by)
	}
	if room, _ := walls.RoomFor(grid.Space{At: sq(4, 0), Side: 2}, nil, m); room != grid.RoomNone {
		t.Errorf("over the edge: %d", room)
	}
}

// A Large mover never passes between two walls that touch at a corner, whichever way they face.
func TestSqueezeNeverSlipsBetweenTwoWalls(t *testing.T) {
	t.Parallel()
	m := squeezer(grid.SizeLarge)
	down := open(4, "..##", "..##", "##..", "##..")
	up := open(4, "##..", "##..", "..##", "..##")
	for _, c := range []struct {
		t        grid.Terrain
		from, to grid.Square
	}{{down, sq(0, 0), sq(2, 2)}, {down, sq(2, 2), sq(0, 0)}, {up, sq(2, 0), sq(0, 2)}, {up, sq(0, 2), sq(2, 0)}} {
		if mv := c.t.Move(c.from, c.to, nil, m); !mv.Blocked || mv.By != grid.StopWall {
			t.Errorf("%v to %v: %+v", c.from, c.to, mv)
		}
		if got := c.t.MoveUntil(c.from, c.to, nil, m, nil, 1000); got.Reached == c.to {
			t.Errorf("MoveUntil %v to %v: %+v", c.from, c.to, got)
		}
	}
}
