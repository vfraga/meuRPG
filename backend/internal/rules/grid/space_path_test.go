package grid

import (
	"slices"
	"testing"
)

// A space of 2 x 2 squares over an area that stays on the map (#973).

func TestSpaceZoneEntersAndCrossesByAnySquare(t *testing.T) {
	t.Parallel()
	big := Space{Side: 2}
	in := func(sq Square) bool { return sq == Square{5, 5} || sq == Square{6, 5} }
	from := Square{0, 4}
	// Stored on (4, 4), only the far square (5, 5) is in.
	if !big.Enters(&from, LineSquares(from, Square{4, 4}), in) {
		t.Error("the far square coming in is not an entry")
	}
	if inside := (Square{4, 4}); big.Enters(&inside, []Square{{5, 4}}, in) {
		t.Error("a step from inside to inside is an entry")
	}
	if !big.Enters(nil, []Square{{4, 4}}, in) {
		t.Error("a placement with a far square in is not an entry")
	}
	// Stored columns 4, 5 and 6 of row 4 touch: each step once, though the middle one holds two squares.
	if n := big.Crossed(&from, []Square{{8, 4}}, in); n != 3 {
		t.Errorf("Crossed = %d steps, want 3", n)
	}
	if n := (Space{}).Crossed(&Square{0, 5}, []Square{{8, 5}}, in); n != 2 {
		t.Errorf("one square: Crossed = %d steps, want 2", n)
	}
	if n := big.Crossed(nil, []Square{{5, 5}}, in); n != 0 {
		t.Errorf("Crossed of a creature that was not on the map = %d, want 0", n)
	}
}

func TestSpaceOnKeepsTheSquaresOfTheGrid(t *testing.T) {
	t.Parallel()
	s := Space{At: Square{3, 0}, Side: 2}
	if got, want := s.On(Grid{Columns: 4, Rows: 4}), []Square{{3, 0}, {3, 1}}; !slices.Equal(got, want) {
		t.Errorf("On = %v, want %v", got, want)
	}
	if got := s.On(Grid{}); len(got) != 4 {
		t.Errorf("On a grid with no size = %v, want all four", got)
	}
}
