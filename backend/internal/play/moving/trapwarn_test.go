package moving

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	maplink "github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

func sq(col, row int) grid.Square { return grid.Square{Col: col, Row: row} }

func pit(id string, at ...grid.Square) maplink.Trap {
	return maplink.Trap{PointID: id, Name: id, OnEnter: true, Squares: at}
}

// A square of a big creature's space warns of the trap it would enter; one it stands in already does not.
func TestMarkTrapOnRouteReadsTheWholeSpace(t *testing.T) {
	t.Parallel()
	from := grid.Space{At: sq(0, 0), Side: 2}
	ahead := TrapsAhead([]maplink.Trap{pit("under", sq(1, 1)), pit("far", sq(3, 1))}, from)
	if len(ahead) != 1 || ahead[0].PointID != "far" {
		t.Fatalf("TrapsAhead = %v, want the far one alone", ahead)
	}
	for _, jump := range []bool{false, true} {
		r := &playv1.ReachableSquare{Col: 2, Row: 0}
		MarkTrapOnRoute(r, ahead, grid.Terrain{}, from, jump)
		if r.GetKnownTrapPointId() != "far" {
			t.Errorf("jump %v: trap %q, want far", jump, r.GetKnownTrapPointId())
		}
	}
}

// The options of a big creature refuse a square whose space holds a creature, and take the surface most of it stands on.
func TestOptionsGoByTheWholeSpace(t *testing.T) {
	t.Parallel()
	g := grid.Grid{Columns: 8, Rows: 4}
	tr := grid.Terrain{Grid: g, Surface: grid.NewSurfaceLayer(g)}
	tr.Surface.Set(0, 0, grid.SurfaceWater)
	occ := grid.OccupantMap{sq(4, 1): {Size: grid.SizeMedium}}
	sp := grid.Speeds{FloorDFt: 300, WaterDFt: 100, ClimbDFt: 300}
	out := Options(tr, sq(0, 0), grid.Mover{Size: grid.SizeLarge, Side: 2}, sp, occ, 1)
	if out.GetMovementLeftDft() != 300 {
		t.Errorf("movement left = %d, want the floor's: one square of four is water", out.GetMovementLeftDft())
	}
	i := slices.IndexFunc(out.GetRefused(), func(r *playv1.RefusedSquare) bool { return r.GetCol() == 3 && r.GetRow() == 0 })
	if i < 0 || out.GetRefused()[i].GetReason() != playv1.MoveRefusal_MOVE_REFUSAL_OCCUPIED {
		t.Errorf("(3, 0), with a creature on its far square, is not refused as occupied: %v", out.GetRefused())
	}
}

// A one-square mover gets the same options whether its side is set or not.
func TestOptionsOfOneSquareDoNotChangeWithTheSide(t *testing.T) {
	t.Parallel()
	r := newDraws(5)
	surfaces := []grid.Surface{grid.SurfaceFloor, grid.SurfaceWater, grid.SurfaceClimb}
	g := grid.Grid{Columns: 9, Rows: 7}
	for n := range 400 {
		tr := grid.Terrain{Grid: g, Walls: grid.NewLayer(g), Difficult: grid.NewLayer(g), Surface: grid.NewSurfaceLayer(g), Doors: grid.NewDoorLayer(g)}
		occ := grid.OccupantMap{}
		for range 8 {
			tr.Walls.Set(r.IntN(9), r.IntN(7), true)
			tr.Difficult.Set(r.IntN(9), r.IntN(7), true)
			tr.Surface.Set(r.IntN(9), r.IntN(7), surfaces[r.IntN(len(surfaces))])
			occ[sq(r.IntN(9), r.IntN(7))] = grid.Occupant{Size: grid.SizeMedium, Hostile: r.IntN(2) == 0}
		}
		from := sq(r.IntN(9), r.IntN(7))
		sp := grid.Speeds{FloorDFt: 300, WaterDFt: 200, ClimbDFt: 150, UsedDFt: r.IntN(100)}
		a := Options(tr, from, grid.Mover{Size: grid.SizeMedium}, sp, occ, 1)
		b := Options(tr, from, grid.Mover{Size: grid.SizeMedium, Side: 1}, sp, occ, 1)
		if !proto.Equal(a, b) {
			t.Fatalf("case %d: options differ:\n%v\n%v", n, a, b)
		}
	}
}

// Every trap on the step of a bigger creature is entered; a creature of one square enters the first alone.
func TestTrapsEnteredByTheStep(t *testing.T) {
	armed := []maplink.Trap{{PointID: "a", Squares: []grid.Square{{Col: 3, Row: 0}}}, {PointID: "b", Squares: []grid.Square{{Col: 3, Row: 1}}}}
	big := StepSpace(grid.Terrain{}, grid.Space{Side: 2}, grid.Square{Col: 6}, grid.Square{Col: 3})
	if big.At != (grid.Square{Col: 2}) {
		t.Fatalf("the step that enters (3, 0) stands at %v, want (2, 0)", big.At)
	}
	if got := TrapsEntered(armed, big); len(got) != 2 {
		t.Errorf("a step of two squares enters %d traps, want both", len(got))
	}
	both := []maplink.Trap{armed[0], {PointID: "c", Squares: armed[0].Squares}}
	if got := TrapsEntered(both, grid.Space{At: grid.Square{Col: 3}}); len(got) != 1 || got[0].PointID != "a" {
		t.Errorf("one square with two traps enters %v, want the first", got)
	}
}
