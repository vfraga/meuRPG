package moving

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	maplink "github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// corridor5 is a 10 by 10 grid whose row 6 is a wall: a Large creature on row 5 holds row 5 alone.
func corridor5() grid.Terrain {
	g := grid.Grid{Columns: 10, Rows: 10}
	walls := grid.NewLayer(g)
	for col := range g.Columns {
		walls.Set(col, 4, true)
		walls.Set(col, 6, true)
	}
	return grid.Terrain{Grid: g, Walls: walls}
}

// A zone or a trap behind the wall of the corridor is not entered by a squeezed step.
func TestASqueezedStepEntersOnlyTheSquaresItHolds(t *testing.T) {
	t.Parallel()
	from := sq(0, 5)
	step := Step{From: &from, Path: []grid.Square{sq(1, 5), sq(2, 5)}, Travels: true, Space: grid.Space{At: sq(2, 5), Side: 2}, Ground: corridor5()}
	behind := func(at grid.Square) bool { return at == sq(2, 6) }
	ahead := func(at grid.Square) bool { return at == sq(3, 5) }
	if step.Enters(behind) || step.SquaresIn(behind) != 0 {
		t.Error("the step entered an area behind the wall")
	}
	if !step.Enters(ahead) || step.SquaresIn(ahead) != 1 {
		t.Error("the step did not enter the area in the corridor")
	}
}

func TestASqueezedRouteWarnsOfTheTrapsOnTheSquaresItHolds(t *testing.T) {
	t.Parallel()
	from := grid.Space{At: sq(0, 5), Side: 2}
	ahead := []maplink.Trap{pit("behind", sq(2, 6)), pit("ahead", sq(4, 5))}
	r := &playv1.ReachableSquare{Col: 3, Row: 5}
	MarkTrapOnRoute(r, ahead, corridor5(), from, false)
	if r.GetKnownTrapPointId() != "ahead" {
		t.Errorf("trap = %q, want ahead", r.GetKnownTrapPointId())
	}
	if s := StepSpace(corridor5(), from, sq(3, 5), sq(2, 5)); !slices.Equal(s.Squares(), []grid.Square{sq(1, 5), sq(2, 5)}) {
		t.Errorf("the step space = %v", s.Squares())
	}
}

// The options say what squeezing adds and where the creature would end squeezed, and the parts add up to the cost.
func TestOptionsSayTheSqueeze(t *testing.T) {
	t.Parallel()
	body := Body{WalkFt: 40, Size: grid.SizeLarge}
	m := body.Mover()
	m.Side = 2
	out := Options(corridor5(), sq(0, 5), m, body.Speeds(), grid.OccupantMap{}, 1)
	i := slices.IndexFunc(out.GetReachable(), func(r *playv1.ReachableSquare) bool { return r.GetCol() == 2 && r.GetRow() == 5 })
	if i < 0 {
		t.Fatalf("(2, 5) is not reachable: %v", out.GetReachable())
	}
	r := out.GetReachable()[i]
	if !r.GetEndsSqueezed() || r.GetSqueezeExtraDft() != 100 || r.GetCostDft() != 200 {
		t.Errorf("(2, 5) = %v, want 200 with 100 of squeeze, ending squeezed", r)
	}
	for _, r := range out.GetReachable() {
		if r.GetPathDft()+r.GetSwimExtraDft()+r.GetClimbExtraDft()+r.GetCrawlExtraDft()+r.GetSqueezeExtraDft() != r.GetCostDft() {
			t.Errorf("the parts of %v do not add up", r)
		}
	}
}
