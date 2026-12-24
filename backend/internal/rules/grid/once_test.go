package grid

import (
	"math"
	"slices"
	"testing"
)

// onceWalk is a random walk over rubble, and the square of its line where a creature is first met.
type onceWalk struct {
	t        Terrain
	from, to Square
	line     []Step
	k        int
}

func randomOnceWalk(r *draws) onceWalk {
	g := Grid{Columns: 14, Rows: 14}
	rubble := NewLayer(g)
	for row := range g.Rows {
		for col := range g.Columns {
			rubble.Set(col, row, r.IntN(3) == 0)
		}
	}
	w := onceWalk{t: Terrain{Grid: g, Difficult: rubble}, from: Square{r.IntN(14), r.IntN(14)}, to: Square{r.IntN(14), r.IntN(14)}}
	w.line = Line(w.from, w.to)
	if len(w.line) > 1 {
		w.k = r.IntN(len(w.line) - 1)
	}
	return w
}

// bodies are the spaces of the side whose first square the line enters is the k-th: they hold neither end of the walk.
func (w onceWalk) bodies(side int) (out []Space) {
	x := w.line[w.k].Square
	for dr := range side {
		for dc := range side {
			s := Space{At: Square{x.Col - dc, x.Row - dr}, Side: side}
			early := slices.ContainsFunc(w.line[:w.k], func(st Step) bool { return s.Has(st.Square) })
			if !early && !s.Has(w.from) && !s.Has(w.to) {
				out = append(out, s)
			}
		}
	}
	return out
}

func once(s Space, hostile bool) OccupantMap {
	occ := OccupantMap{}
	for _, sq := range s.Squares() {
		occ[sq] = Occupant{Size: SizeMedium, Hostile: hostile, Once: 7}
	}
	return occ
}

// comparePast walks past each bigger body of w as past the one square one, and counts them.
func comparePast(t *testing.T, w onceWalk, one Space, m Mover) (compared int) {
	t.Helper()
	want := w.t.Move(w.from, w.to, once(one, false), m).CostDFt
	stop := w.t.MoveUntil(w.from, w.to, once(one, true), m, nil, math.MaxInt)
	if plain := w.t.Move(w.from, w.to, OccupantMap{one.At: {Size: SizeMedium}}, m).CostDFt; plain != want {
		t.Fatalf("walk %v to %v: one square charged once costs %d, charged always %d", w.from, w.to, want, plain)
	}
	for side := 2; side <= 4; side++ {
		for _, s := range w.bodies(side) {
			compared++
			if got := w.t.Move(w.from, w.to, once(s, false), m).CostDFt; got != want {
				t.Fatalf("walk %v to %v: past %v costs %d, past one square %d", w.from, w.to, s, got, want)
			}
			got := w.t.MoveUntil(w.from, w.to, once(s, true), m, nil, math.MaxInt)
			if got.Reached != stop.Reached || got.CostDFt != stop.CostDFt || got.Reason != stop.Reason {
				t.Fatalf("walk %v to %v: stopped by %v = %+v, by one square %+v", w.from, w.to, s, got, stop)
			}
		}
	}
	return compared
}

// A creature charged once costs the same whatever its side, first met on the same square, on any ground: the walk
// past it, and the walk a hostile one stops.
func TestMoveOnceCostsTheSameForEverySide(t *testing.T) {
	r := newDraws(10)
	m := Mover{Size: SizeMedium}
	compared := 0
	for range 4000 {
		w := randomOnceWalk(r)
		if len(w.line) < 2 {
			continue
		}
		one := w.bodies(1)
		if len(one) == 0 {
			continue
		}
		compared += comparePast(t, w, one[0], m)
	}
	if compared < 1000 {
		t.Fatalf("only %d bodies compared", compared)
	}
}

// A bigger mover pays each creature charged once at the first step that takes one of its squares, and rubble there
// still costs.
func TestMoveOnceBiggerMover(t *testing.T) {
	ground := Terrain{Grid: Grid{Columns: 12, Rows: 4}}
	m := Mover{Size: SizeLarge, Side: 2}
	first := once(Space{At: Square{3, 0}, Side: 3}, false)
	two := once(Space{At: Square{3, 0}, Side: 3}, false)
	for _, sq := range (Space{At: Square{7, 0}, Side: 2}).Squares() {
		two[sq] = Occupant{Size: SizeMedium, Once: 8}
	}
	line := lengthDFt(Square{0, 0}, Square{9, 0})
	for name, tc := range map[string]struct {
		occ  OccupantMap
		want int
	}{"one creature": {first, line + DFtPerSquare}, "two creatures": {two, line + 2*DFtPerSquare}} {
		if got := ground.Move(Square{0, 0}, Square{9, 0}, tc.occ, m).CostDFt; got != tc.want {
			t.Errorf("%s: Move costs %d, want %d", name, got, tc.want)
		}
		if got := ground.MoveUntil(Square{0, 0}, Square{9, 0}, tc.occ, m, nil, tc.want); got.CostDFt != tc.want || got.Reached != (Square{9, 0}) {
			t.Errorf("%s: MoveUntil = %+v, want the end for %d", name, got, tc.want)
		}
	}
	ground.Difficult = NewLayer(ground.Grid)
	ground.Difficult.Set(6, 0, true)
	if got := ground.Move(Square{0, 0}, Square{9, 0}, first, m).CostDFt; got != line+2*DFtPerSquare {
		t.Errorf("rubble under a creature already paid: cost %d, want %d", got, line+2*DFtPerSquare)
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
