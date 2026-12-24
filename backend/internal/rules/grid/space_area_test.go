package grid

import (
	"slices"
	"testing"
)

func TestSpaceEdgeAndNearest(t *testing.T) {
	t.Parallel()
	s := Space{At: Square{5, 5}, Side: 2}
	for d, want := range map[Direction]Square{
		{Dx: 1}: {6, 5}, {Dx: -1}: {5, 5}, {Dy: 1}: {5, 6}, {Dy: -1}: {5, 5},
		{Dx: 1, Dy: 1}: {6, 6}, {Dx: -1, Dy: 1}: {5, 6},
	} {
		if got := s.Edge(d); got != want {
			t.Errorf("Edge(%v) = %v, want %v", d, got, want)
		}
	}
	if got := (Space{At: Square{0, 0}, Side: 4}).Edge(Direction{Dx: 1}); got != (Square{3, 1}) {
		t.Errorf("the edge of a side of 4 = %v, want (3, 1)", got)
	}
	if got := s.Nearest(Square{9, 2}); got != (Square{6, 5}) {
		t.Errorf("Nearest = %v, want (6, 5)", got)
	}
}

func TestSpaceAreaFromALargeCasterStartsAtTheFarEdge(t *testing.T) {
	t.Parallel()
	cone := Area{Shape: ShapeCone, SizeFt: 15}
	s := Space{At: Square{5, 5}, Side: 2}
	from := Terrain{Grid: Grid{Columns: 20, Rows: 20}}.OpenEdge(s, Direction{Dx: 1})
	if from != (Square{6, 5}) {
		t.Fatalf("OpenEdge = %v", from)
	}
	got := cone.FromCaster(from, Direction{Dx: 1})
	if slices.ContainsFunc(got, s.Has) || !slices.Contains(got, Square{7, 5}) {
		t.Errorf("the cone %v starts past the caster's edge", got)
	}
}

func TestSpaceAreaOfOneSquareIsTheCastersSquare(t *testing.T) {
	t.Parallel()
	at := Square{8, 8}
	one, open := Space{At: at, Side: 1}, Terrain{Grid: Grid{Columns: 20, Rows: 20}}
	for _, a := range []Area{{Shape: ShapeSphere, SizeFt: 15}, {Shape: ShapeCube, SizeFt: 10}, {Shape: ShapeCone, SizeFt: 15}} {
		if !slices.Equal(open.OpenAround(a, one, false), open.OpenArea(at, a.FromPoint(at), false)) {
			t.Errorf("OpenAround of one square, %v", a)
		}
		if got := open.OpenEdge(one, Direction{Dx: -1, Dy: 1}); got != at {
			t.Errorf("OpenEdge of one square = %v", got)
		}
	}
}

func TestSpaceAreaAroundALargeCasterHasNoDoubles(t *testing.T) {
	t.Parallel()
	sphere := Area{Shape: ShapeSphere, SizeFt: 5}
	got := Terrain{Grid: Grid{Columns: 20, Rows: 20}}.OpenAround(sphere, Space{At: Square{5, 5}, Side: 2}, false)
	want := []Square{{5, 4}, {6, 4}, {4, 5}, {5, 5}, {6, 5}, {7, 5}, {4, 6}, {5, 6}, {6, 6}, {7, 6}, {5, 7}, {6, 7}}
	if !slices.Equal(got, want) {
		t.Errorf("OpenAround = %v, want %v", got, want)
	}
}

// A wall on the edge's square moves the origin along the sides facing the direction; with all of them walls it stays.
func TestSpaceOpenEdgeGoesAroundAWall(t *testing.T) {
	t.Parallel()
	s := Space{At: Square{5, 5}, Side: 3}
	walls := func(sq ...Square) Terrain {
		m := NewLayer(Grid{Columns: 20, Rows: 20})
		for _, w := range sq {
			m.Set(w.Col, w.Row, true)
		}
		return Terrain{Grid: Grid{Columns: 20, Rows: 20}, Walls: m}
	}
	east := Direction{Dx: 1}
	if got := walls(Square{7, 6}).OpenEdge(s, east); got != (Square{7, 5}) {
		t.Errorf("east, the middle walled = %v, want (7, 5)", got)
	}
	if got := walls(Square{7, 7}, Square{7, 6}).OpenEdge(s, Direction{Dx: 1, Dy: 1}); got != (Square{6, 7}) {
		t.Errorf("southeast, the corner walled = %v, want (6, 7)", got)
	}
	if got := walls(Square{7, 5}, Square{7, 6}, Square{7, 7}).OpenEdge(s, east); got != (Square{7, 6}) {
		t.Errorf("all walled = %v, want (7, 6)", got)
	}
}

func TestSpaceWithinIsBetweenTheNearestSquares(t *testing.T) {
	t.Parallel()
	big := Space{At: Square{5, 5}, Side: 2}
	if near := (Space{At: Square{9, 6}}); !SpaceWithin(big, near, 3) || SpaceWithin(big, near, 2) {
		t.Errorf("SpaceWithin(%v, %v) is not 3 squares", big, near)
	}
}

// Around a large caster a wall stops only the squares that cannot reach past it.
func TestSpaceOpenAroundReachesFromEverySquare(t *testing.T) {
	t.Parallel()
	m := NewLayer(Grid{Columns: 20, Rows: 20})
	m.Set(4, 5, true)
	got := Terrain{Grid: Grid{Columns: 20, Rows: 20}, Walls: m}.OpenAround(Area{Shape: ShapeSphere, SizeFt: 5}, Space{At: Square{5, 5}, Side: 2}, false)
	if slices.Contains(got, Square{4, 5}) || !slices.Contains(got, Square{4, 6}) {
		t.Errorf("OpenAround = %v, want (4, 6) and not the wall", got)
	}
}
