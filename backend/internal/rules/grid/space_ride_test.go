package grid_test

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A rider takes other squares before a mount or a dismount than after it: the area is entered by those, not by the new
// size on the old square.
func TestSpaceZonesEntersAfterARideReadsTheSpaceBefore(t *testing.T) {
	t.Parallel()
	in := func(sq grid.Square) bool { return sq.Col >= 5 }
	from, to := grid.Square{Col: 4, Row: 4}, grid.Square{Col: 5, Row: 4}
	small := grid.Space{At: to, Side: 1}
	if got := small.EntersAfter(&grid.Space{At: from, Side: 2}, []grid.Square{to}, in); got {
		t.Error("a rider that gets off inside the area it was in on its mount entered it")
	}
	big := grid.Space{At: to, Side: 2}
	if got := big.EntersAfter(&grid.Space{At: from, Side: 1}, []grid.Square{to}, in); !got {
		t.Error("a rider that mounts into the area did not enter it")
	}
}
