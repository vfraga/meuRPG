package grid

import "slices"

// What an area that stays on the map reads of a space: it is in the area when any of its squares is, and a space that
// travels takes all of them along (SRD 5.1, "Areas of Effect").

// Any says whether ok holds for some square of the space.
func (s Space) Any(ok func(Square) bool) bool { return slices.ContainsFunc(s.Squares(), ok) }

// On are the squares of the space that are on g. A grid with no size keeps them all.
func (s Space) On(g Grid) []Square {
	if g.Columns <= 0 || g.Rows <= 0 {
		return s.Squares()
	}
	return slices.DeleteFunc(s.Squares(), func(sq Square) bool { return !g.Contains(sq) })
}

// Enters says whether the space came to hold a square in, its stored square going from from (nil: it was not on the
// map) through each of path.
func (s Space) Enters(from *Square, path []Square, in func(Square) bool) bool {
	return s.EntersAfter(s.Before(from), path, in)
}

// Before is the space with its stored square on from, or nil for one that was not on the map.
func (s Space) Before(from *Square) *Space {
	if from == nil {
		return nil
	}
	was := s.MoveTo(*from)
	return &was
}

// EntersAfter is Enters for a space that took was's squares before the first step: a rider that mounts or gets off
// takes another number of squares than it did.
func (s Space) EntersAfter(was *Space, path []Square, in func(Square) bool) bool {
	for _, sq := range path {
		next := s.MoveTo(sq)
		if next.Any(in) && (was == nil || !was.Any(in)) {
			return true
		}
		was = &next
	}
	return false
}

// Crossed is the number of steps of the straight line from from to the last square of path on which the space holds a
// square in, 0 with no line to walk. A step counts once, whatever number of its squares are in.
func (s Space) Crossed(from *Square, path []Square, in func(Square) bool) int {
	if from == nil || len(path) == 0 {
		return 0
	}
	n := 0
	for _, sq := range LineSquares(*from, path[len(path)-1]) {
		if s.MoveTo(sq).Any(in) {
			n++
		}
	}
	return n
}

// LineSquares are the squares of the steps of Line.
func LineSquares(from, to Square) []Square {
	steps := Line(from, to)
	out := make([]Square, len(steps))
	for i, st := range steps {
		out[i] = st.Square
	}
	return out
}
