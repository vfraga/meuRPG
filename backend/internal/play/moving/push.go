package moving

import (
	"math"
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// PushPlan is where a push would end. Short says something stopped it before its whole distance.
type PushPlan struct {
	To    grid.Square
	Short bool
}

// PlanPush works out the push of a creature whose stored square is from, straight away from the source along the gap
// between the two spaces (Mover.Side is the side of the pushed one), by feet: the squares of the straight line
// (Euclidean, 5 ft a square) whose distance from the start is within the feet, up to the first one where its whole
// space cannot go, squeezing where only a smaller space is left. occ holds the other creatures; any of them is in the way, whatever its size or side.
func PlanPush(t grid.Terrain, occ grid.OccupantMap, mover grid.Mover, source grid.Space, from grid.Square, feet int) PushPlan {
	plan := PushPlan{To: from}
	dc, dr := grid.Gap(source, grid.Space{At: from, Side: mover.Side})
	for _, step := range pushLine(dc, dr, from, feet) {
		if grid.LengthDFt(from, step.Square) > feet*10 {
			break
		}
		mv := t.Move(plan.To, step.Square, occ, mover)
		if Bars(mv, t.Held(grid.Space{At: plan.To, Side: mover.Side})) {
			plan.Short = true
			return plan
		}
		plan.To = step.Square
	}
	return plan
}

// Bars says whether the step mv of a forced move, from the space was holds (grid.Terrain.Held), is kept from being taken:
// by what blocks it, or by a shut door it would newly enter. A door already on a square held never stops it.
func Bars(mv grid.Move, was grid.Space) bool {
	return mv.Blocked || slices.ContainsFunc(mv.Opens, func(sq grid.Square) bool { return !was.Has(sq) })
}

// pushLine is the straight line from the pushed creature's square outwards, in the direction (dc, dr), as far as the
// whole squares of the push reach.
func pushLine(dc, dr int, from grid.Square, feet int) []grid.Step {
	norm := math.Hypot(float64(dc), float64(dr))
	if norm == 0 {
		return nil
	}
	n := float64(feet / grid.FeetPerSquare)
	end := grid.Square{Col: from.Col + int(math.Round(float64(dc)/norm*n)), Row: from.Row + int(math.Round(float64(dr)/norm*n))}
	return grid.Line(from, end)
}
