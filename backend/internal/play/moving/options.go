package moving

import (
	"math"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

func clamp32(n, lo, hi int) int32 {
	return conv.Int32(min(max(n, lo), hi))
}

// JumpOptions works out where the combatant can land with a long jump (SRD 5.1,
// "Special Types of Movement": each foot cleared costs a foot of movement; the
// distance is the Strength score in feet with a running start, half of it without):
// the squares within the jump's limit that nothing in the way stops (a wall, a door
// that is not open, a creature holding the landing) and that the movement left
// pays for. The running start is the one the combatant really has (what it walked
// just before), as MoveCombatant uses it: the preview never offers a square the move
// would refuse. Its cost is the length of the line, and div is what a foot of it costs (a drag).
func JumpOptions(t grid.Terrain, b Body, from grid.Square, mover grid.Mover, occ grid.OccupantMap, div int) *playv1.GetMoveOptionsResponse {
	sp := b.Speeds()
	left := sp.LeftAt(grid.SurfaceFloor) / div // a jump is on foot: the floor's speed pays for it
	out := &playv1.GetMoveOptionsResponse{MovementLeftDft: clamp32(left, 0, math.MaxInt32), Flier: mover.Flier}
	limit := min(b.LongJumpDFt(combat.HasRunningStart(int(b.RunDFt))), left)
	if limit <= 0 {
		return out
	}
	radius := limit/grid.DFtPerSquare + 1
	for row := max(from.Row-radius, 0); row <= min(from.Row+radius, t.Grid.Rows-1); row++ {
		for col := max(from.Col-radius, 0); col <= min(from.Col+radius, t.Grid.Columns-1); col++ {
			sq := grid.Square{Col: col, Row: row}
			if sq == from || grid.LengthDFt(from, sq) > limit {
				continue
			}
			if mv := t.Jump(from, sq, occ, mover); !mv.Blocked && mv.CostDFt <= left {
				// What is left once it lands is at the speed of the surface it lands on, as the counter will read it.
				landing := grid.Space{At: sq, Side: mover.Side}.Squares()
				leftAfter := sp.LeftAt(grid.SurfaceOn(landing, func(on grid.Square) grid.Surface { return t.Surface.Get(on.Col, on.Row) }))/div - mv.CostDFt
				out.Reachable = append(out.Reachable, &playv1.ReachableSquare{Col: clamp32(col, 0, math.MaxInt32), Row: clamp32(row, 0, math.MaxInt32), CostDft: clamp32(mv.CostDFt, 0, math.MaxInt32), LeftAfterDft: clamp32(leftAfter, 0, math.MaxInt32)})
			}
		}
	}
	return out
}

// Options works out where the combatant can go in one straight move: the
// squares it reaches with what is left of its movement and the squares inside
// that circle that it cannot go to, with the reason. occ is who the mover plans
// around (with the fog of war: the ones it sees), and sp the speeds the move walks at (a readied move's or the turn's).
func Options(t grid.Terrain, from grid.Square, mover grid.Mover, sp grid.Speeds, occ grid.OccupantMap, div int) *playv1.GetMoveOptionsResponse {
	mover = WithSpeeds(mover, sp, div)
	// The lead is what is left at the speed of the surface the mover stands on (on what the viewer knows of it); the circle is the
	// most it has left on any surface, and each square says what is left once it is there.
	under := grid.SurfaceOn(grid.Space{At: from, Side: mover.Side}.Squares(), func(sq grid.Square) grid.Surface { return t.Surface.Get(sq.Col, sq.Row) })
	left := mover.Speeds.LeftAt(under)
	most := MostLeftDFt(*mover.Speeds)
	out := &playv1.GetMoveOptionsResponse{MovementLeftDft: clamp32(left, 0, math.MaxInt32), Flier: mover.Flier}
	var refused []*playv1.RefusedSquare
	reach := t.Judged(from, most, occ, mover, func(sq grid.Square, mv grid.Move) {
		reason := moveRefusalOf(mv, occ, grid.Space{At: sq, Side: mover.Side})
		refused = append(refused, &playv1.RefusedSquare{Col: clamp32(sq.Col, 0, math.MaxInt32), Row: clamp32(sq.Row, 0, math.MaxInt32), Reason: reason})
	})
	for _, r := range reach {
		out.Reachable = append(out.Reachable, &playv1.ReachableSquare{
			Col: clamp32(r.Square.Col, 0, math.MaxInt32), Row: clamp32(r.Square.Row, 0, math.MaxInt32), CostDft: clamp32(r.CostDFt, 0, math.MaxInt32),
			ExtraDft: clamp32(r.SurfaceDFt, 0, math.MaxInt32), SurfaceExtra: surfaceExtraOf(r.Surface), SwimExtraDft: clamp32(r.SurfaceDFt-r.ClimbDFt, 0, math.MaxInt32), ClimbExtraDft: clamp32(r.ClimbDFt, 0, math.MaxInt32), CrawlExtraDft: clamp32(r.CrawlDFt, 0, math.MaxInt32), PathDft: clamp32(r.CostDFt-r.SurfaceDFt-r.CrawlDFt-r.SqueezeDFt, 0, math.MaxInt32),
			SqueezeExtraDft: clamp32(r.SqueezeDFt, 0, math.MaxInt32), EndsSqueezed: r.Squeezed,
			LeftAfterDft: clamp32(r.LeftAfterDFt, 0, math.MaxInt32),
		})
	}
	if most <= 0 {
		return out
	}
	out.Refused = refused
	return out
}

// surfaceExtraOf is the word of a line's swim or climb extra.
func surfaceExtraOf(s grid.Surface) playv1.SurfaceExtra {
	switch s {
	case grid.SurfaceWater:
		return playv1.SurfaceExtra_SURFACE_EXTRA_SWIM
	case grid.SurfaceClimb:
		return playv1.SurfaceExtra_SURFACE_EXTRA_CLIMB
	}
	return playv1.SurfaceExtra_SURFACE_EXTRA_UNSPECIFIED
}

// moveRefusalOf is why a move to the square cannot be made: too costly unless something
// stops it, and then an enemy, an occupant or a wall.
func moveRefusalOf(mv grid.Move, occ grid.OccupantMap, to grid.Space) playv1.MoveRefusal {
	switch {
	case mv.Blocked && mv.By == grid.StopOccupied:
		if to.Any(occ.Has) {
			return playv1.MoveRefusal_MOVE_REFUSAL_OCCUPIED
		}
		return playv1.MoveRefusal_MOVE_REFUSAL_ENEMY
	case mv.Blocked:
		return playv1.MoveRefusal_MOVE_REFUSAL_WALL
	}
	return playv1.MoveRefusal_MOVE_REFUSAL_TOO_COSTLY
}

// JumpLimit fills the limit that applied in a TOO_FAR of a jump.
func JumpLimit(limit int, running bool) func(*playv1.EncounterBlocked) {
	return func(b *playv1.EncounterBlocked) {
		b.JumpLimitDft, b.JumpRunningStart = clamp32(limit, 0, math.MaxInt32), running
	}
}

// RunAfterWalk is the running start after a walk of length: consecutive moves on
// foot add up to it (10 ft just before); a flier's move is no run.
func RunAfterWalk(last, length int, flier bool) int {
	switch {
	case length == 0:
		return last
	case flier:
		return 0
	}
	return last + length
}

// Missing is how much a line costs past what the mover has: past the speed of the surface it is on when it has speeds, and past
// what is left otherwise.
func Missing(mv grid.Move, mover grid.Mover, leftDFt int) int {
	if mover.Speeds != nil {
		return mv.OverDFt
	}
	return max(mv.CostDFt-leftDFt, 0)
}

// DragSquare is the square a dragged creature ends on for a move from origin to to: the
// one before the last square the line enters, or the origin for a one-square move.
func DragSquare(terrain grid.Terrain, origin, to grid.Square, mover grid.Mover) grid.Square {
	entered := terrain.Move(origin, to, grid.OccupantMap{}, mover).Entered
	if len(entered) > 1 {
		return entered[len(entered)-2]
	}
	return origin
}
