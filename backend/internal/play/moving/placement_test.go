package moving

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A creature of 2 x 2 squares is placed where all four are free, away from the players by its nearest square, and keeps
// them.
func TestSpaceRoomPlacementFitsTheWholeSpace(t *testing.T) {
	t.Parallel()
	terrain := terrainWith(grid.Square{Col: 5, Row: 4})
	p := NewPlacement(terrain, []grid.Space{{Side: 1}}, nil, nil)
	at, ok := p.Next(2)
	if !ok || (grid.Space{At: at, Side: 2}).Has(grid.Square{Col: 5, Row: 4}) {
		t.Fatalf("Next(2) = %v %v, want a space with no wall", at, ok)
	}
	next, ok := p.Next(2)
	if !ok || (grid.Space{At: next, Side: 2}).Overlaps(grid.Space{At: at, Side: 2}) {
		t.Errorf("the second creature is on %v over the first on %v", next, at)
	}
	party := []grid.Space{{Side: 1}}
	if at, ok := NewPlacement(terrainWith(), party, party, &grid.Square{Col: 1, Row: 1}).Next(2); !ok ||
		grid.SpaceRangeSquares(party[0], grid.Space{At: at, Side: 2}) <= keepApartSquares {
		t.Errorf("Next(2) = %v, want out of the player's reach", at)
	}
}
