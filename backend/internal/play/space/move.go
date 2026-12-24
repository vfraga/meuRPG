package space

import (
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// ForMove is Occupants for a move that starts with the space start: what the mover already stands on never blocks its
// way out, so a creature whose space overlaps it is passed like a friend. Ending on it stays refused.
func ForMove(start grid.Space, bodies []Body) grid.OccupantMap {
	bodies = slices.Clone(bodies)
	for i := range bodies {
		if bodies[i].Space.Overlaps(start) {
			bodies[i].Hostile = false
		}
	}
	return Occupants(bodies)
}

// CutShort is where a walk of the master's that st stopped ends, with from the mover's space at the start: the last
// stored square entered where he may put it (ForMaster), else the start; and the doors of st that the way there opens.
// A creature of one square is kept out of a bigger creature's space alone.
func CutShort(t grid.Terrain, from grid.Space, st grid.Stopped, bodies []Body, m grid.Mover) (grid.Square, []grid.Square) {
	n := len(st.Entered)
	if from.Side <= 1 { // the master's walk passes the walls
		t = grid.Terrain{Grid: t.Grid}
	}
	for n > 0 && ForMaster(t, from.MoveTo(st.Entered[n-1]), bodies, m) != Fits {
		n--
	}
	to := from.At
	if n > 0 {
		to = st.Entered[n-1]
	}
	held := t.HeldAlong(from, st.Entered[:n]) // a door is open from the step that took its square
	return to, slices.DeleteFunc(slices.Clone(st.Opens), func(sq grid.Square) bool {
		return !slices.ContainsFunc(held, func(s grid.Space) bool { return s.Has(sq) })
	})
}
