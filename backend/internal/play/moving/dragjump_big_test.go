package moving

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

func cell(col, row int) grid.Square { return grid.Square{Col: col, Row: row} }

// drawnTerrain is a 10 x 8 map with walls, water and closed doors drawn at random.
func drawnTerrain(r *draws) grid.Terrain {
	t := terrainWith()
	t.Surface = grid.NewSurfaceLayer(t.Grid)
	for row := range t.Grid.Rows {
		for col := range t.Grid.Columns {
			switch r.IntN(12) {
			case 0:
				t.Walls.Set(col, row, true)
			case 1:
				t.Surface.Set(col, row, grid.SurfaceWater)
			case 2:
				t.Doors.Set(col, row, grid.DoorClosed)
			}
		}
	}
	return t
}

func drawnSquare(r *draws) grid.Square { return cell(r.IntN(10), r.IntN(8)) }

// drawnFree is a set of taken squares, as the free of a drag of one square.
func drawnFree(r *draws) func(grid.Square) bool {
	seed := r.IntN(1000)
	return func(at grid.Square) bool { return (at.Col*31+at.Row*17+seed)%3 != 0 }
}

// Between two creatures of one square a drag is DragSquare and JumpDragSquare.
func TestADragOfOneSquareIsAsBefore(t *testing.T) {
	t.Parallel()
	r := newDraws(1)
	for range 20000 {
		terrain, from, to, free := drawnTerrain(r), drawnSquare(r), drawnSquare(r), drawnFree(r)
		mover := grid.Mover{Size: grid.SizeMedium, Side: 1, Flier: r.IntN(2) == 0}
		d := DragOf(terrain, grid.Space{At: from, Side: 1}, grid.Space{At: drawnSquare(r), Side: 1}, mover)
		d.To = to
		walk, walkOK := d.Place(true, free)
		want := DragSquare(terrain, from, to, mover)
		if walk != want || walkOK != free(want) || !d.MayLeave(walk, true) {
			t.Fatalf("walk %v to %v = %v, %v; want %v, %v", from, to, walk, walkOK, want, free(want))
		}
		jump, jumpOK := d.Place(false, free)
		wantJump, wantOK := JumpDragSquare(terrain, from, to, mover, free)
		if jump != wantJump || jumpOK != wantOK || d.MayLeave(jump, false) != CanLeave(terrain, from, to, jump, mover) {
			t.Fatalf("jump %v to %v = %v, %v; want %v, %v", from, to, jump, jumpOK, wantJump, wantOK)
		}
	}
}

// A bigger pair's creature ends apart from the grappler and beside it, on the squares it holds there: its whole space
// where that can be stood in, else squeezed. None of them is one the grappler takes.
func TestABigDragEndsBesideTheNewSpaceWhereItFits(t *testing.T) {
	t.Parallel()
	r := newDraws(3)
	for range 4000 {
		terrain := drawnTerrain(r)
		by, held := grid.Space{At: drawnSquare(r), Side: 1 + r.IntN(3)}, grid.Space{At: drawnSquare(r), Side: 1 + r.IntN(3)}
		if by.Side == 1 && held.Side == 1 {
			continue
		}
		d := DragOf(terrain, by, held, grid.Mover{Size: grid.SizeLarge})
		d.To = drawnSquare(r)
		for _, walking := range []bool{true, false} {
			wantBeside(t, d, held, by, walking)
		}
	}
}

// wantBeside checks where d leaves held: apart from the grappler's new space, beside it and on free ground.
func wantBeside(t *testing.T, d Drag, held, by grid.Space, walking bool) {
	t.Helper()
	got, ok := d.Place(walking, func(grid.Square) bool { return true })
	if !ok {
		return
	}
	left, now, stand := held.MoveTo(got), by.MoveTo(d.To), d.Plan
	if walking { // the doors its walk opens are open
		stand = d.opened(d.Plan)
	}
	left, room := stand.Stand(left)
	if dc, dr := grid.Gap(now, left); max(dc, -dc, dr, -dr) != 1 || room == grid.RoomNone {
		t.Fatalf("walking %v: %+v of %+v ends on %v, not beside %v on free ground", walking, held, by, got, now)
	}
}

func TestWhereABigDragEnds(t *testing.T) {
	t.Parallel()
	open := func() grid.Terrain {
		t := terrainWith()
		t.Surface = grid.NewSurfaceLayer(t.Grid)
		return t
	}
	all := func(grid.Square) bool { return true }
	but := func(taken ...grid.Square) func(grid.Square) bool {
		return func(at grid.Square) bool {
			for _, x := range taken {
				if at == x {
					return false
				}
			}
			return true
		}
	}
	for name, tc := range map[string]struct {
		by, held grid.Space
		to       grid.Square
		walking  bool
		water    []grid.Square
		free     func(grid.Square) bool
		want     grid.Square
		none     bool
	}{
		"a big grappler east":         {by: grid.Space{At: cell(2, 2), Side: 2}, held: grid.Space{At: cell(1, 3), Side: 1}, to: cell(4, 2), walking: true, free: all, want: cell(3, 3)},
		"a big creature east":         {by: grid.Space{At: cell(3, 3), Side: 1}, held: grid.Space{At: cell(1, 2), Side: 2}, to: cell(5, 3), walking: true, free: all, want: cell(3, 2)},
		"a diagonal":                  {by: grid.Space{At: cell(2, 2), Side: 2}, held: grid.Space{At: cell(0, 0), Side: 2}, to: cell(4, 4), walking: true, free: all, want: cell(2, 2)},
		"right behind is taken":       {by: grid.Space{At: cell(2, 2), Side: 2}, held: grid.Space{At: cell(1, 3), Side: 1}, to: cell(4, 2), walking: true, free: but(cell(3, 3)), want: cell(3, 2)},
		"never in front of a walk":    {by: grid.Space{At: cell(2, 2), Side: 2}, held: grid.Space{At: cell(1, 3), Side: 1}, to: cell(4, 2), walking: true, free: func(at grid.Square) bool { return at.Col != 3 }, none: true},
		"a jump takes any side":       {by: grid.Space{At: cell(2, 2), Side: 2}, held: grid.Space{At: cell(1, 3), Side: 1}, to: cell(5, 2), free: func(at grid.Square) bool { return at.Col != 4 }, want: cell(5, 1)},
		"a jump leaves the water dry": {by: grid.Space{At: cell(2, 2), Side: 2}, held: grid.Space{At: cell(1, 3), Side: 1}, to: cell(5, 2), water: []grid.Square{cell(4, 3)}, free: all, want: cell(4, 2)},
		"no room":                     {by: grid.Space{At: cell(2, 2), Side: 2}, held: grid.Space{At: cell(1, 3), Side: 1}, to: cell(5, 2), free: func(grid.Square) bool { return false }, none: true},
	} {
		terrain := open()
		for _, w := range tc.water {
			terrain.Surface.Set(w.Col, w.Row, grid.SurfaceWater)
		}
		d := DragOf(terrain, tc.by, tc.held, grid.Mover{Size: grid.SizeLarge})
		d.To = tc.to
		got, ok := d.Place(tc.walking, tc.free)
		if ok == tc.none || ok && got != tc.want {
			t.Errorf("%s: Place = %v, %v; want %v, %v", name, got, ok, tc.want, !tc.none)
		}
	}
}

// A wall the plan does not know keeps the creature from really being left there.
func TestABigDragIsNotLeftInAWallItDidNotKnow(t *testing.T) {
	t.Parallel()
	d := DragOf(terrainWith(), grid.Space{At: cell(3, 3), Side: 1}, grid.Space{At: cell(1, 2), Side: 2}, grid.Mover{})
	d.To, d.Real = cell(5, 3), terrainWith(cell(3, 2), cell(4, 2), cell(3, 3), cell(4, 3))
	got, ok := d.Walk(func(grid.Square) bool { return true })
	if !ok || d.MayLeave(got, true) {
		t.Errorf("Walk = %v, %v and it may be left there; want a place that may not", got, ok)
	}
}

// jumpsOf are the squares offered to a long jump, with what each costs and leaves.
func jumpsOf(out *playv1.GetMoveOptionsResponse) map[grid.Square][2]int {
	got := map[grid.Square][2]int{}
	for _, r := range out.Reachable {
		got[cell(int(r.Col), int(r.Row))] = [2]int{int(r.CostDft), int(r.LeftAfterDft)}
	}
	return got
}

// A jumper of one square is offered what it was, and a bigger one only where its whole space lands.
func TestTheOptionsOfAJumpGoByTheWholeSpace(t *testing.T) {
	t.Parallel()
	r := newDraws(5)
	body := Body{WalkFt: 30, SwimFt: 10, JumpLongDFt: 400, Size: grid.SizeMedium}
	for range 500 {
		terrain, from := drawnTerrain(r), drawnSquare(r)
		occ := grid.OccupantMap{drawnSquare(r): {Size: grid.SizeMedium}}
		one := JumpOptions(terrain, body, from, grid.Mover{Size: grid.SizeMedium, Side: 1}, occ, 1)
		sp := body.Speeds()
		for at, got := range jumpsOf(one) {
			mv := terrain.Jump(from, at, occ, grid.Mover{Size: grid.SizeMedium})
			if want := [2]int{mv.CostDFt, max(sp.LeftAt(terrain.Surface.Get(at.Col, at.Row))-mv.CostDFt, 0)}; mv.Blocked || got != want {
				t.Fatalf("jump %v to %v = %v, want %v (blocked %v)", from, at, got, want, mv.Blocked)
			}
		}
		if was := JumpOptions(terrain, body, from, grid.Mover{Size: grid.SizeMedium}, occ, 1); len(jumpsOf(was)) != len(jumpsOf(one)) {
			t.Fatalf("from %v: %d squares, want %d", from, len(jumpsOf(one)), len(jumpsOf(was)))
		}
	}
	terrain := terrainWith(cell(6, 3))
	terrain.Surface = grid.NewSurfaceLayer(terrain.Grid)
	for _, w := range []grid.Square{cell(4, 1), cell(3, 2), cell(4, 2)} {
		terrain.Surface.Set(w.Col, w.Row, grid.SurfaceWater)
	}
	got := jumpsOf(JumpOptions(terrain, body, cell(0, 1), grid.Mover{Size: grid.SizeLarge, Side: 2}, grid.OccupantMap{}, 1))
	if _, ok := got[cell(5, 2)]; ok {
		t.Error("(5, 2) is offered with a wall on its far square")
	}
	// Most of the landing on (3, 1) is water, whose speed of 10 ft the 15 ft jump is past: nothing is left.
	if at, ok := got[cell(3, 1)]; !ok || at[1] != 0 {
		t.Errorf("(3, 1) = %v, %v; want it offered with what the water leaves", at, ok)
	}
}

// The doors a walk opens are open where a big pair's held creature ends, through a wall too when the walk passes walls.
func TestADragThroughTheDoorsItsWalkOpens(t *testing.T) {
	t.Parallel()
	terrain := terrainWith()
	for row := range terrain.Grid.Rows {
		terrain.Walls.Set(4, row, row != 3 && row != 4)
	}
	terrain.Doors.Set(4, 3, grid.DoorClosed)
	terrain.Doors.Set(4, 4, grid.DoorClosed)
	d := DragOf(terrain, grid.Space{At: cell(2, 3), Side: 2}, grid.Space{At: cell(1, 3), Side: 1}, grid.Mover{Size: grid.SizeLarge})
	d.To = cell(5, 3)
	sq, ok := d.Place(true, func(grid.Square) bool { return true })
	if !ok || sq != cell(4, 3) || !d.MayLeave(sq, true) {
		t.Errorf("the held creature ends on %v, %v; want (4, 3), in the doorway the walk opened", sq, ok)
	}
	if terrain.Doors.Get(4, 3) != grid.DoorClosed {
		t.Error("the drag changed the terrain it was given")
	}
	terrain.Walls.Set(3, 3, true) // on the line from (0, 3), before the doors
	terrain.Walls.Set(3, 4, true)
	d.From, d.Plan, d.Real, d.PassesWalls = cell(0, 3), terrain, terrain, true
	if sq, ok = d.Place(true, func(grid.Square) bool { return true }); !ok || sq != cell(4, 3) || !d.MayLeave(sq, true) {
		t.Errorf("through the wall the held creature ends on %v, %v; want (4, 3)", sq, ok)
	}
}

// draws is a small deterministic generator (xorshift64): the drawn cases are the same on every run.
type draws struct{ state uint64 }

func newDraws(seed uint64) *draws { return &draws{state: seed*0x9E3779B97F4A7C15 + 1} }

// IntN is a number from 0 to n-1.
func (d *draws) IntN(n int) int {
	d.state ^= d.state << 13
	d.state ^= d.state >> 7
	d.state ^= d.state << 17
	return int(uint32(d.state>>32)) % n
}
