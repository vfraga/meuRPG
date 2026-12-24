package grid

import (
	"cmp"
	"slices"
	"testing"
)

func TestSpaceSightSquaresAtAndAnyPair(t *testing.T) {
	t.Parallel()
	big := Space{Side: 2}
	if got := big.SquaresAt(Square{1, 1}, Square{5, 5}); len(got) != 8 || got[0] != (Square{1, 1}) || got[7] != (Square{6, 6}) {
		t.Errorf("SquaresAt = %v", got)
	}
	asked := 0
	if AnyPair(Space{}, Space{At: Square{3, 3}}, func(Square, Square) bool { asked++; return false }); asked != 1 {
		t.Errorf("two one-square spaces asked %d times", asked)
	}
	if !AnyPair(big, big.MoveTo(Square{5, 5}), func(a, b Square) bool { return a == Square{1, 1} && b == Square{6, 6} }) {
		t.Error("AnyPair misses the far pair")
	}
}

func TestSpaceSightSurfaceOn(t *testing.T) {
	t.Parallel()
	of := func(sq Square) Surface { return []Surface{SurfaceFloor, SurfaceWater, SurfaceClimb}[sq.Col] }
	on := func(cols ...int) []Square {
		return slices.Collect(func(yield func(Square) bool) {
			for _, c := range cols {
				if !yield(Square{Col: c}) {
					return
				}
			}
		})
	}
	for _, tc := range []struct {
		squares []Square
		want    Surface
	}{
		{nil, SurfaceFloor}, {on(0, 1), SurfaceFloor}, {on(0, 1, 1), SurfaceWater}, {on(1, 2), SurfaceWater}, {on(2, 2, 1), SurfaceClimb},
	} {
		if got := SurfaceOn(tc.squares, of); got != tc.want {
			t.Errorf("SurfaceOn(%v) = %v, want %v", tc.squares, got, tc.want)
		}
	}
}

func TestSpaceSightSeeingSquaresStopAtWalls(t *testing.T) {
	t.Parallel()
	g := Grid{Columns: 10, Rows: 10}
	walls := func(squares ...Square) Terrain {
		l := NewLayer(g)
		for _, sq := range squares {
			l.Set(sq.Col, sq.Row, true)
		}
		return Terrain{Grid: g, Walls: l}
	}
	door := func(state Door) Terrain {
		d := NewDoorLayer(g)
		for row := range 3 {
			d.Set(2, 2+row, state)
		}
		return Terrain{Grid: g, Doors: d}
	}
	big, huge := Space{At: Square{1, 1}, Side: 2}, Space{At: Square{1, 2}, Side: 3}
	west := []Square{{1, 2}, {1, 3}, {1, 4}}
	for _, tc := range []struct {
		name string
		t    Terrain
		s    Space
		want []Square
	}{
		{"Large beside a wall", walls(Square{2, 1}, Square{2, 2}), big, []Square{{1, 1}, {1, 2}}},
		{"stored square in a wall", walls(Square{1, 1}), big, []Square{{2, 1}, {1, 2}, {2, 2}}},
		{"all walls", walls(big.Squares()...), big, []Square{{1, 1}}},
		{"one square in a wall", walls(Square{1, 1}), Space{At: Square{1, 1}}, []Square{{1, 1}}},
		{"Huge across a wall", walls(Square{2, 2}, Square{2, 3}, Square{2, 4}), huge, west},
		{"Huge across a closed door", door(DoorClosed), huge, west},
		{"Huge across a locked door", door(DoorLocked), huge, west},
		{"Huge across the door open", door(DoorOpen), huge, huge.Squares()},
		{"off the grid", Terrain{Grid: g}, Space{At: Square{9, 0}, Side: 2}, []Square{{9, 0}, {9, 1}}},
	} {
		got := tc.t.SeeingSquares(tc.s)
		slices.SortFunc(got, func(a, b Square) int { return cmp.Or(a.Row-b.Row, a.Col-b.Col) })
		slices.SortFunc(tc.want, func(a, b Square) int { return cmp.Or(a.Row-b.Row, a.Col-b.Col) })
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}
