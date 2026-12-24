package moving

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

func terrainWith(walls ...grid.Square) grid.Terrain {
	g := grid.Grid{Columns: 10, Rows: 8}
	t := grid.Terrain{Grid: g, Walls: grid.NewLayer(g), Cover: grid.NewCoverLayer(g), Doors: grid.NewDoorLayer(g)}
	for _, sq := range walls {
		t.Walls.Set(sq.Col, sq.Row, true)
	}
	return t
}

func TestSpaceLandingGoesAroundTheWholeMount(t *testing.T) {
	t.Parallel()
	mount := grid.Space{At: grid.Square{Col: 3, Row: 3}, Side: 2}
	terrain := terrainWith(grid.Square{Col: 6, Row: 6})
	occ := grid.OccupantMap{{Col: 5, Row: 2}: {Size: grid.SizeMedium}}
	got := LandingSquares(terrain, mount, occ, grid.Mover{Size: grid.SizeMedium})
	// 12 squares around 2 x 2, less the one taken and the wall's corner.
	for sq, want := range map[grid.Square]bool{
		{Col: 5, Row: 3}: true, {Col: 5, Row: 5}: true, {Col: 2, Row: 2}: true, {Col: 4, Row: 4}: false, {Col: 5, Row: 2}: false,
	} {
		if slices.Contains(got, sq) != want {
			t.Errorf("LandingSquares has %v = %v, want %v", sq, !want, want)
		}
	}
	// A big rider stands beside the mount with its whole space: never over it, a wall or a creature.
	big := LandingSquares(terrain, mount, occ, grid.Mover{Size: grid.SizeLarge})
	for _, sq := range big {
		s := grid.Space{At: sq, Side: 2}
		if s.Overlaps(mount) || s.Has(grid.Square{Col: 6, Row: 6}) || s.Has(grid.Square{Col: 5, Row: 2}) || grid.SpaceRangeSquares(s, mount) != 1 {
			t.Errorf("LandingSquares of a big rider holds %v", sq)
		}
	}
	if !slices.Contains(big, grid.Square{Col: 1, Row: 3}) {
		t.Errorf("LandingSquares of a big rider = %v, want the west side", big)
	}
	far, _ := freeAround(terrain, mount, occ, grid.Mover{Size: grid.SizeMedium}, 2)
	if near := slices.MinFunc(far, NearerLanding(mount, grid.SizeMedium)); !slices.Contains(far, grid.Square{Col: 1, Row: 1}) || near != (grid.Square{Col: 3, Row: 2}) {
		t.Errorf("the nearest of %v is %v, want (3, 2)", far, near)
	}
}

// A creature that comes down with only a far square of its space in an area entered it (SRD 5.1, "Creature Size").
func TestSpaceAFarSquareComingDownEntersTheArea(t *testing.T) {
	t.Parallel()
	at := grid.Square{Col: 2, Row: 2}
	step := Step{From: &at, Path: []grid.Square{at}, Lands: &at, Space: grid.Space{At: at, Side: 2}}
	far := func(sq grid.Square) bool { return sq == grid.Square{Col: 3, Row: 3} }
	if !step.landsIn(far) || !step.Enters(far) || step.SquaresIn(far) != 1 {
		t.Errorf("landsIn %v, Enters %v, SquaresIn %d; want it in once", step.landsIn(far), step.Enters(far), step.SquaresIn(far))
	}
}
