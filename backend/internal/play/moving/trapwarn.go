package moving

import (
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	maplink "github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// TrapsAhead are the traps that fire on entering an area the mover, with the space from, does not stand in.
func TrapsAhead(known []maplink.Trap, from grid.Space) []maplink.Trap {
	var ahead []maplink.Trap
	for _, t := range known {
		if t.OnEnter && len(t.Squares) > 0 && !from.Any(t.Covers) {
			ahead = append(ahead, t)
		}
	}
	return ahead
}

// MarkTrapOnRoute names on a reachable square the first trap of ahead (TrapsAhead) that a square the mover holds on the
// way (ground.HeldAlong) runs into on the straight move there; a jump runs into a trap only where it lands.
func MarkTrapOnRoute(r *playv1.ReachableSquare, ahead []maplink.Trap, ground grid.Terrain, from grid.Space, jump bool) {
	to := grid.Square{Col: int(r.GetCol()), Row: int(r.GetRow())}
	path := []grid.Space{ground.Held(from.MoveTo(to))}
	if !jump {
		path = ground.HeldAlong(from, grid.LineSquares(from.At, to))
	}
	for _, held := range path {
		for _, sq := range held.Squares() {
			if i := slices.IndexFunc(ahead, func(t maplink.Trap) bool { return t.Covers(sq) }); i >= 0 {
				r.KnownTrapPointId, r.KnownTrapName = ahead[i].PointID, ahead[i].Name
				return
			}
		}
	}
}

// TrapsEntered are the traps whose area has a square of s, where a creature came: for a space of one square the first
// alone, else every one of them.
func TrapsEntered(armed []maplink.Trap, s grid.Space) []maplink.Trap {
	var out []maplink.Trap
	for _, t := range armed {
		if s.Any(t.Covers) {
			out = append(out, t)
			if s.Side <= 1 {
				break
			}
		}
	}
	return out
}

// StepSpace is the space at the first step of the line from from's stored square to to that holds at.
func StepSpace(ground grid.Terrain, from grid.Space, to, at grid.Square) grid.Space {
	for _, s := range ground.HeldAlong(from, grid.LineSquares(from.At, to)) {
		if s.Has(at) {
			return s
		}
	}
	return grid.Space{At: at}
}
