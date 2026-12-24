package grid_test

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

func large(c, r int) grid.Space { return grid.Space{At: sq(c, r), Side: 2} }

func TestSizeSidesAndSquares(t *testing.T) {
	t.Parallel()
	sides := map[grid.Size]int{
		0: 1, grid.SizeTiny: 1, grid.SizeSmall: 1, grid.SizeMedium: 1,
		grid.SizeLarge: 2, grid.SizeHuge: 3, grid.SizeGargantuan: 4,
	}
	for size, side := range sides {
		if got := size.Side(); got != side {
			t.Errorf("size %d: side %d, want %d", size, got, side)
		}
		s := grid.SpaceOf(sq(2, 3), size)
		all := s.Squares()
		if len(all) != side*side || all[0] != sq(2, 3) || all[len(all)-1] != sq(1+side, 2+side) {
			t.Errorf("size %d: squares %v", size, all)
		}
	}
	want := []grid.Square{sq(1, 1), sq(2, 1), sq(1, 2), sq(2, 2)}
	if got := large(1, 1).Squares(); !slices.Equal(got, want) {
		t.Errorf("reading order: %v", got)
	}
	if got := (grid.Space{At: sq(4, 4)}).Squares(); !slices.Equal(got, []grid.Square{sq(4, 4)}) {
		t.Errorf("a side of 0 is one square, got %v", got)
	}
	for _, out := range []grid.Square{sq(0, 1), sq(1, 0), sq(3, 1), sq(1, 3)} {
		if large(1, 1).Has(out) {
			t.Errorf("%v is not in the space", out)
		}
	}
}

func TestGapAndRangeBetweenSpaces(t *testing.T) {
	t.Parallel()
	a := large(5, 5)
	cases := []struct {
		name           string
		b              grid.Space
		dc, dr, rangeN int
	}{
		{"east", grid.Space{At: sq(9, 5)}, 3, 0, 3},
		{"west", grid.Space{At: sq(2, 6)}, -3, 0, 3},
		{"north", grid.Space{At: sq(5, 2)}, 0, -3, 3},
		{"south", grid.Space{At: sq(6, 9)}, 0, 3, 3},
		{"south-east", grid.Space{At: sq(9, 9)}, 3, 3, 4},
		{"north-west", grid.Space{At: sq(3, 3)}, -2, -2, 2},
		{"north-east of a large one", large(8, 2), 2, -2, 2},
		{"overlapping", grid.Space{At: sq(6, 6)}, 0, 0, 0},
		{"holding it whole", grid.Space{At: sq(4, 4), Side: 4}, 0, 0, 0},
	}
	for _, c := range cases {
		dc, dr := grid.Gap(a, c.b)
		if dc != c.dc || dr != c.dr {
			t.Errorf("%s: gap %d,%d, want %d,%d", c.name, dc, dr, c.dc, c.dr)
		}
		if bc, br := grid.Gap(c.b, a); bc != -c.dc || br != -c.dr {
			t.Errorf("%s: the gap back is %d,%d", c.name, bc, br)
		}
		if got := grid.SpaceRangeSquares(a, c.b); got != c.rangeN || grid.SpaceRangeFt(c.b, a) != 5*c.rangeN {
			t.Errorf("%s: range %d squares, want %d", c.name, got, c.rangeN)
		}
		if got := a.Overlaps(c.b); got != (c.rangeN == 0) {
			t.Errorf("%s: overlaps %v", c.name, got)
		}
	}
	// A Huge creature reaches from its far side, not from its stored square.
	huge := grid.SpaceOf(sq(0, 0), grid.SizeHuge)
	if got := grid.SpaceRangeFt(huge, grid.Space{At: sq(8, 0)}); got != 30 {
		t.Errorf("from the far side: %d ft, want 30", got)
	}
}

func TestSpaceLeavesReach(t *testing.T) {
	t.Parallel()
	one := grid.Space{At: sq(5, 5)}
	cases := []struct {
		name     string
		from, to grid.Square
		side     int
		reactor  grid.Space
		want     grid.Reaction
	}{
		{"to the other side, still touching", sq(6, 5), sq(3, 5), 2, one, grid.Reaction{}},
		{"along the body", sq(3, 3), sq(6, 3), 2, one, grid.Reaction{}},
		{"away east", sq(6, 5), sq(10, 5), 2, one, grid.Reaction{Leaves: true, LastInReach: sq(6, 5)}},
		{"past it", sq(6, 5), sq(1, 5), 2, one, grid.Reaction{Leaves: true, LastInReach: sq(3, 5)}},
		{"passing through from outside", sq(9, 6), sq(0, 6), 2, one, grid.Reaction{Leaves: true, LastInReach: sq(3, 6)}},
		{"past it to the west, beside it at the start", sq(3, 5), sq(0, 5), 2, one, grid.Reaction{Leaves: true, LastInReach: sq(3, 5)}},
		{"away north, beside it at the start", sq(5, 3), sq(5, 0), 2, one, grid.Reaction{Leaves: true, LastInReach: sq(5, 3)}},
		{"never near", sq(0, 0), sq(9, 0), 2, one, grid.Reaction{}},
		{"from a large reactor", sq(7, 5), sq(10, 5), 1, large(5, 5), grid.Reaction{Leaves: true, LastInReach: sq(7, 5)}},
		{"along a large reactor", sq(7, 5), sq(7, 6), 1, large(5, 5), grid.Reaction{}},
	}
	for _, c := range cases {
		if got := grid.SpaceLeavesReach(c.from, c.to, c.side, c.reactor, 5); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestSpaceCover(t *testing.T) {
	t.Parallel()
	tr := blank(8, 4)
	attacker, target := grid.Space{At: sq(0, 1)}, grid.Space{At: sq(6, 1)}
	// Any square of a creature in between covers, not only its stored one.
	if got := tr.SpaceCover(attacker, target, grid.Squares(large(3, 0).Squares())); got != grid.CoverHalf {
		t.Errorf("a large creature in between: %d, want half", got)
	}
	// The squares of the two spaces are not creatures in between.
	big := large(4, 1)
	if got := tr.SpaceCover(attacker, big, grid.Squares(big.Squares())); got != grid.CoverNone {
		t.Errorf("the target's own squares: %d, want none", got)
	}
	if got := tr.SpaceCover(big, large(5, 2), grid.Squares{sq(5, 2)}); got != grid.CoverNone {
		t.Errorf("overlapping spaces: %d, want none", got)
	}
	// The attacker's own squares never cover, nor do they when it is shot at.
	walled := blank(5, 4)
	walled.Walls = grid.NewLayer(walled.Grid)
	for _, s := range []grid.Square{sq(1, 3), sq(1, 2), sq(4, 3)} {
		walled.Walls.Set(s.Col, s.Row, true)
	}
	body, lone := large(1, 0), grid.Space{At: sq(0, 3)}
	own := grid.Squares(body.Squares())
	if got := walled.SpaceCover(body, lone, own); got != grid.CoverNone {
		t.Errorf("the attacker's own squares: %d, want none", got)
	}
	if got := walled.SpaceCover(lone, body, own); got != grid.CoverNone {
		t.Errorf("the target's own squares, from afar: %d, want none", got)
	}
	// The least cover counts: a wall hides the stored square and not the one below it.
	corner := open(6, "..#...", "......", "......")
	if got := corner.CoverBetween(sq(0, 0), sq(3, 0), nil); got != grid.CoverTotal {
		t.Errorf("the stored square alone: %d, want total", got)
	}
	if got := corner.SpaceCover(grid.Space{At: sq(0, 0)}, large(3, 0), nil); got != grid.CoverNone {
		t.Errorf("round the wall's corner: %d, want none", got)
	}
}

func bigMover(size grid.Size) grid.Mover { return grid.Mover{Size: size, Side: size.Side()} }

func TestBigMoverNeedsRoom(t *testing.T) {
	t.Parallel()
	m := bigMover(grid.SizeLarge)
	narrow := open(7, "...#...", ".......", "...#...")
	for _, row := range []int{0, 1} {
		if mv := narrow.Move(sq(0, row), sq(5, row), nil, m); !mv.Blocked || mv.By != grid.StopWall {
			t.Errorf("row %d of a corridor one wide: %+v", row, mv)
		}
	}
	if mv := narrow.Move(sq(0, 1), sq(6, 1), nil, grid.Mover{}); mv.Blocked {
		t.Errorf("one square passes a corridor one wide: %+v", mv)
	}
	wide := open(7, "...#...", ".......", ".......", "...#...")
	if mv := wide.Move(sq(0, 1), sq(5, 1), nil, m); mv.Blocked || mv.CostDFt != 250 || len(mv.Entered) != 5 || mv.Entered[4] != sq(5, 1) {
		t.Errorf("a corridor two wide: %+v", mv)
	}
	var stored []grid.Square
	for _, r := range blank(6, 2).Reach(sq(0, 0), 1000, nil, m) {
		stored = append(stored, r.Square)
	}
	if want := []grid.Square{sq(1, 0), sq(2, 0), sq(3, 0), sq(4, 0)}; !slices.Equal(stored, want) {
		t.Errorf("Reach lists stored squares: %v, want %v", stored, want)
	}
}

func TestBigMoverAtTheEdges(t *testing.T) {
	t.Parallel()
	tr := blank(6, 6)
	for _, size := range []grid.Size{grid.SizeLarge, grid.SizeHuge, grid.SizeGargantuan} {
		last := 6 - size.Side()
		for _, in := range []grid.Square{sq(0, 0), sq(last, 0), sq(0, last), sq(last, last)} {
			checkFits(t, tr, size, in, true)
		}
		for _, out := range []grid.Square{sq(last+1, 1), sq(1, last+1), sq(-1, 0), sq(0, -1)} {
			checkFits(t, tr, size, out, false)
		}
	}
}

// checkFits: a creature of the size can stand, and end a move from (1,1), on at
// only when it has room there.
func checkFits(t *testing.T, tr grid.Terrain, size grid.Size, at grid.Square, fits bool) {
	t.Helper()
	if got, _ := tr.RoomFor(grid.SpaceOf(at, size), nil, bigMover(size)); (got == grid.RoomFree) != fits {
		t.Errorf("size %d at %v: room %d", size, at, got)
	}
	if mv := tr.Move(sq(1, 1), at, nil, bigMover(size)); mv.Blocked == fits || (mv.Blocked && mv.By != grid.StopWall) {
		t.Errorf("size %d to %v: %+v", size, at, mv)
	}
}

func TestBigMoverAndDoors(t *testing.T) {
	t.Parallel()
	tr := blank(6, 2)
	tr.Doors = grid.NewDoorLayer(tr.Grid)
	tr.Doors.Set(3, 1, grid.DoorClosed)
	m := bigMover(grid.SizeLarge)
	door := []grid.Square{sq(3, 1)}
	if mv := tr.Move(sq(0, 0), sq(4, 0), nil, m); mv.Blocked || !slices.Equal(mv.Opens, door) {
		t.Errorf("a closed door on the lower row opens: %+v", mv)
	}
	if got := tr.MoveUntil(sq(0, 0), sq(4, 0), nil, m, nil, 1000); !slices.Equal(got.Opens, door) || got.Reached != sq(4, 0) {
		t.Errorf("MoveUntil opens it too: %+v", got)
	}
	if mv := tr.Jump(sq(0, 0), sq(4, 0), nil, m); !mv.Blocked {
		t.Errorf("a jump opens nothing: %+v", mv)
	}
	tr.Doors.Set(3, 1, grid.DoorLocked)
	got := tr.MoveUntil(sq(0, 0), sq(4, 0), nil, m, nil, 1000)
	if got.Reason != grid.StopLocked || got.LockedAt != sq(3, 1) || got.Reached != sq(1, 0) {
		t.Errorf("a locked door: %+v", got)
	}
}

// On a corner step the space enters both squares beside its leading corner, so
// no squeeze rule is needed: a wall there blocks and two shut doors both open.
func TestBigMoverAtTheLeadingCorner(t *testing.T) {
	t.Parallel()
	tr := blank(4, 4)
	tr.Doors = grid.NewDoorLayer(tr.Grid)
	tr.Doors.Set(2, 1, grid.DoorClosed)
	tr.Doors.Set(1, 2, grid.DoorClosed)
	doors := []grid.Square{sq(2, 1), sq(1, 2)}
	if mv := tr.Move(sq(0, 0), sq(1, 1), nil, bigMover(grid.SizeLarge)); mv.Blocked || !slices.Equal(mv.Opens, doors) {
		t.Errorf("two shut doors beside the corner: %+v", mv)
	}
	wall := open(4, "....", "..#.", "....", "....")
	if mv := wall.Move(sq(0, 0), sq(1, 1), nil, bigMover(grid.SizeLarge)); !mv.Blocked || mv.By != grid.StopWall {
		t.Errorf("a wall beside the corner: %+v", mv)
	}
}

func TestBigMoverPaysOncePerStep(t *testing.T) {
	t.Parallel()
	tr := blank(6, 2)
	tr.Difficult = grid.NewLayer(tr.Grid)
	for _, s := range []grid.Square{sq(2, 0), sq(3, 0), sq(3, 1)} {
		tr.Difficult.Set(s.Col, s.Row, true)
	}
	occ := grid.OccupantMap{sq(3, 1): {Size: grid.SizeMedium}}
	m := bigMover(grid.SizeLarge)
	if mv := tr.Move(sq(0, 0), sq(2, 0), occ, m); !mv.Blocked {
		t.Errorf("ends on a creature: %+v", mv)
	}
	// Four squares, and two steps with something that costs more: 200 + 50 + 50.
	if mv := tr.Move(sq(0, 0), sq(4, 0), occ, m); mv.CostDFt != 200+100 {
		t.Errorf("cost %d, want 300", mv.CostDFt)
	}
	if mv := tr.Jump(sq(0, 0), sq(4, 0), occ, m); mv.Blocked || mv.CostDFt != 200 {
		t.Errorf("a jump pays the length alone: %+v", mv)
	}
}

func TestBigMoverAndBigBodies(t *testing.T) {
	t.Parallel()
	tr := blank(8, 3)
	body := func(at grid.Square, hostile bool) grid.OccupantMap {
		occ := grid.OccupantMap{}
		for _, s := range grid.SpaceOf(at, grid.SizeLarge).Squares() {
			occ[s] = grid.Occupant{Size: grid.SizeLarge, Hostile: hostile}
		}
		return occ
	}
	// Only the body's lower squares are in the way.
	if mv := tr.Move(sq(0, 0), sq(6, 0), body(sq(3, 1), true), bigMover(grid.SizeLarge)); !mv.Blocked || mv.By != grid.StopOccupied {
		t.Errorf("a hostile body entered at its far square: %+v", mv)
	}
	tiny := grid.Mover{Size: grid.SizeTiny}
	if mv := tr.Move(sq(0, 0), sq(6, 0), body(sq(3, 0), true), tiny); mv.Blocked {
		t.Errorf("a Tiny creature passes a Large body: %+v", mv)
	}
	if mv := tr.Move(sq(0, 0), sq(4, 0), body(sq(3, 0), true), tiny); !mv.Blocked {
		t.Errorf("a Tiny creature cannot end in it: %+v", mv)
	}
}

func TestBigMoverEndsClearOfEverySquare(t *testing.T) {
	t.Parallel()
	tr := blank(8, 3)
	m := bigMover(grid.SizeLarge)
	for _, held := range large(3, 0).Squares() {
		occ := grid.OccupantMap{held: {Size: grid.SizeMedium}}
		if mv := tr.Move(sq(0, 0), sq(3, 0), occ, m); !mv.Blocked || mv.By != grid.StopOccupied {
			t.Errorf("ending over %v: %+v", held, mv)
		}
		got := tr.MoveUntil(sq(0, 0), sq(3, 0), occ, m, nil, 1000)
		if got.Reason != grid.StopOccupied || large(got.Reached.Col, got.Reached.Row).Has(held) {
			t.Errorf("MoveUntil over %v: %+v", held, got)
		}
	}
}

func TestBigMoverStartingInTheWay(t *testing.T) {
	t.Parallel()
	m := bigMover(grid.SizeLarge)
	occ := grid.OccupantMap{sq(1, 1): {Size: grid.SizeMedium, Hostile: true}}
	if mv := open(6, "#.....", "......").Move(sq(0, 0), sq(3, 0), occ, m); mv.Blocked {
		t.Errorf("walks out of a wall and a creature: %+v", mv)
	}
	stuck := open(6, ".#....", "......")
	if mv := stuck.Move(sq(0, 0), sq(1, 0), nil, m); !mv.Blocked || mv.By != grid.StopWall {
		t.Errorf("ends on a wall it started on: %+v", mv)
	}
	got := stuck.MoveUntil(sq(0, 0), sq(1, 0), nil, m, nil, 1000)
	if got.Reached != sq(0, 0) || got.Reason != grid.StopWall || got.CostDFt != 0 {
		t.Errorf("MoveUntil stays: %+v", got)
	}
}

func TestBigMoverHitsATrapWithItsFarColumn(t *testing.T) {
	t.Parallel()
	got := blank(6, 2).MoveUntil(sq(0, 0), sq(4, 0), nil, bigMover(grid.SizeLarge), grid.Squares{sq(3, 1)}, 1000)
	if !got.Marked || got.MarkedAt != sq(3, 1) || got.Reached != sq(2, 0) || got.Reason != grid.StopMarked {
		t.Errorf("%+v", got)
	}
}

func TestBigMoverSwimsWhereMostOfItIs(t *testing.T) {
	t.Parallel()
	tr := blank(6, 2)
	tr.Surface = grid.NewSurfaceLayer(tr.Grid)
	for _, s := range []grid.Square{sq(2, 0), sq(2, 1), sq(3, 0)} {
		tr.Surface.Set(s.Col, s.Row, grid.SurfaceWater)
	}
	m := bigMover(grid.SizeLarge)
	// Half water at the first step (the floor wins), three quarters at the second.
	mv := tr.Move(sq(0, 0), sq(2, 0), nil, m)
	if mv.SurfaceDFt != 50 || mv.Surface != grid.SurfaceWater || mv.CostDFt != 150 {
		t.Errorf("%+v, want 50 of swimming", mv)
	}
	// Water and climb alike: water.
	tr.Surface.Set(2, 1, grid.SurfaceClimb)
	tr.Surface.Set(3, 1, grid.SurfaceClimb)
	m.Speeds = &grid.Speeds{FloorDFt: 300, WaterDFt: 160, ClimbDFt: 0}
	mv = tr.Move(sq(0, 0), sq(2, 0), nil, m)
	if mv.Surface != grid.SurfaceWater || mv.OverDFt != 0 || mv.LeftAfterDFt != 10 {
		t.Errorf("%+v, want the water speed", mv)
	}
}
