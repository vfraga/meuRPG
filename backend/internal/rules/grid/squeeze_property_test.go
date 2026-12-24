package grid

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

var sizes = []Size{SizeTiny, SizeSmall, SizeMedium, SizeLarge, SizeHuge, SizeGargantuan}

// squeezeCase is a random move over walls, columns, shut and locked doors, difficult terrain and creatures.
type squeezeCase struct {
	t        Terrain
	occ      OccupantMap
	m        Mover
	from, to Square
}

func randomSqueezeCase(r *draws) squeezeCase {
	g := Grid{Columns: 9, Rows: 9}
	t := Terrain{Grid: g, Walls: NewLayer(g), Cover: NewCoverLayer(g), Doors: NewDoorLayer(g), Difficult: NewLayer(g)}
	occ := OccupantMap{}
	walls, bodies, doors := 3+r.IntN(20), 3+r.IntN(40), 3+r.IntN(30)
	for row := range g.Rows {
		for col := range g.Columns {
			switch {
			case r.IntN(walls) == 0:
				t.Walls.Set(col, row, true)
			case r.IntN(walls) == 1:
				t.Cover.Set(col, row, CoverThreeQuarters)
			case r.IntN(bodies) == 0:
				occ[Square{col, row}] = Occupant{Size: sizes[r.IntN(len(sizes))], Hostile: r.IntN(2) == 0}
			case r.IntN(doors) == 0:
				t.Doors.Set(col, row, DoorClosed)
			case r.IntN(doors) == 1:
				t.Doors.Set(col, row, DoorLocked)
			}
			if r.IntN(8) == 0 {
				t.Difficult.Set(col, row, true)
			}
		}
	}
	size := sizes[2+r.IntN(4)]
	c := squeezeCase{t: t, occ: occ, m: Mover{Size: size, Side: size.Side(), Squeezes: true}}
	c.from = Square{r.IntN(9), r.IntN(9)}
	c.to = Square{min(max(c.from.Col+r.IntN(7)-3, 0), 8), min(max(c.from.Row+r.IntN(7)-3, 0), 8)}
	return c
}

// unsquashed says no space on the way holds a solid square or a closed door.
func (c squeezeCase) unsquashed() bool {
	free := func(at Square) bool { return !c.m.space(at).Any(func(sq Square) bool { return !c.t.Standable(sq) }) }
	return free(c.from) && !slices.ContainsFunc(LineSquares(c.from, c.to), func(at Square) bool { return !free(at) })
}

// opened is the terrain with the doors on the squares open.
func (c squeezeCase) opened(doors []Square) Terrain {
	t := c.t
	t.Doors = NewDoorLayer(t.Grid)
	for row := range t.Grid.Rows {
		for col := range t.Grid.Columns {
			if d := c.t.Doors.Get(col, row); d != DoorNone {
				t.Doors.Set(col, row, d)
			}
		}
	}
	for _, sq := range doors {
		t.Doors.Set(sq.Col, sq.Row, DoorOpen)
	}
	return t
}

// everyDoor is every square of the grid with a closed door.
func (c squeezeCase) everyDoor() (out []Square) {
	for row := range c.t.Grid.Rows {
		for col := range c.t.Grid.Columns {
			if c.t.Doors.Get(col, row) == DoorClosed {
				out = append(out, Square{col, row})
			}
		}
	}
	return out
}

// agrees checks Move, MoveUntil, SqueezedAt and Stand against each other on one case.
func (c squeezeCase) agrees(t *testing.T) {
	t.Helper()
	mv := c.t.Move(c.from, c.to, c.occ, c.m)
	st := c.t.MoveUntil(c.from, c.to, c.occ, c.m, nil, math.MaxInt)
	c.squeezedAsStandSays(t, st.Reached)
	if st.Reached != c.from {
		c.endsWell(t, st)
	}
	if mv.Blocked {
		if c.from != c.to && st.Reached == c.to {
			t.Fatalf("%+v: Move is blocked by %q and MoveUntil arrives: %+v", c, mv.By, st)
		}
		return
	}
	if st.Reached != c.to || (c.from != c.to && (st.CostDFt != mv.CostDFt || !slices.Equal(st.Opens, mv.Opens))) || (c.from == c.to && mv.Squeezed != c.t.SqueezedAt(c.to, c.m)) {
		t.Fatalf("%+v: Move %+v, MoveUntil %+v", c, mv, st)
	}
	c.standsSoOnceOpened(t, mv)
	c.needsItsDoors(t, mv)
	if mv.SqueezeDFt%DFtPerSquare != 0 || mv.SqueezeDFt > len(mv.Entered)*DFtPerSquare {
		t.Fatalf("%+v: squeeze extra %d", c, mv.SqueezeDFt)
	}
}

// needsItsDoors checks that the walk cannot be made with every door it opens shut for good.
func (c squeezeCase) needsItsDoors(t *testing.T, mv Move) {
	t.Helper()
	if len(mv.Opens) == 0 {
		return
	}
	barred := c.opened(nil)
	for _, sq := range mv.Opens {
		barred.Doors.Set(sq.Col, sq.Row, DoorBarred)
	}
	if again := barred.Move(c.from, c.to, c.occ, c.m); !again.Blocked {
		t.Fatalf("%+v: Move %+v opens doors it does not need: %+v", c, mv, again)
	}
}

// squeezedAsStandSays checks SqueezedAt against Stand at the start, the destination and where the move ended.
func (c squeezeCase) squeezedAsStandSays(t *testing.T, reached Square) {
	t.Helper()
	for _, at := range []Square{c.from, c.to, reached} {
		_, room := c.t.Stand(c.m.space(at))
		if room == RoomNone { // the move opens what it needs
			_, room = c.opened(c.everyDoor()).Stand(c.m.space(at))
		}
		if got := c.t.SqueezedAt(at, c.m); got != (c.m.Side > 1 && room == RoomSqueezed) {
			t.Fatalf("%+v: SqueezedAt(%v) = %v, Stand says %d", c, at, got, room)
		}
	}
}

// standsSoOnceOpened checks Move.Squeezed against Stand on the terrain with the move's doors open.
func (c squeezeCase) standsSoOnceOpened(t *testing.T, mv Move) {
	t.Helper()
	if c.from == c.to {
		return // no step, no door
	}
	after := c.opened(mv.Opens)
	if _, room := after.Stand(c.m.space(c.to)); (c.m.Side > 1 && room == RoomSqueezed) != mv.Squeezed {
		t.Fatalf("%+v: Move %+v, after the doors opened Stand says %d", c, mv, room)
	}
}

// endsWell checks that the mover that moved has room where it ended, once its doors are open, and shares it with
// nobody it may not.
func (c squeezeCase) endsWell(t *testing.T, got Stopped) {
	t.Helper()
	at := got.Reached
	after := c.opened(got.Opens)
	stood, room := after.Stand(c.m.space(at))
	if room == RoomNone {
		t.Fatalf("%+v: ends on %v with no room", c, at)
	}
	for _, sq := range stood.Squares() {
		if o, ok := c.occ[sq]; ok && !c.m.canEnd(o) {
			t.Fatalf("%+v: ends on %v with a creature on %v", c, at, sq)
		}
	}
}

// sameAsUnsqueezed checks that squeezing changes nothing for the case.
func (c squeezeCase) sameAsUnsqueezed(t *testing.T) {
	t.Helper()
	stiff := c.m
	stiff.Squeezes = false
	if a, b := c.t.Move(c.from, c.to, c.occ, c.m), c.t.Move(c.from, c.to, c.occ, stiff); !reflect.DeepEqual(a, b) {
		t.Fatalf("%+v: Move %+v, without squeezing %+v", c, a, b)
	}
	a, b := c.t.MoveUntil(c.from, c.to, c.occ, c.m, nil, 200), c.t.MoveUntil(c.from, c.to, c.occ, stiff, nil, 200)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("%+v: MoveUntil %+v, without squeezing %+v", c, a, b)
	}
}

// Move, MoveUntil, SqueezedAt and Stand agree; a mover of one square, or one whose way holds no solid square, moves
// as one that does not squeeze.
func TestSqueezingAgreesWithStand(t *testing.T) {
	r := newDraws(973)
	var squeezed, plain int
	for range 60000 {
		c := randomSqueezeCase(r)
		c.agrees(t)
		if c.m.Side == 1 || c.unsquashed() {
			plain++
			c.sameAsUnsqueezed(t)
		}
		if mv := c.t.Move(c.from, c.to, c.occ, c.m); mv.Squeezed && !mv.Blocked {
			squeezed++
		}
	}
	if squeezed < 500 || plain < 5000 {
		t.Fatalf("only %d squeezed and %d plain cases", squeezed, plain)
	}
}
