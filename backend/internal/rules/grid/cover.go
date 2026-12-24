package grid

// CoverBetween is the cover the target has against an attack from another
// square. The line between the two centers is walked; the best cover
// among the squares it enters counts, leaving out the attacker's own square
// and the target's: a wall on the line is total cover (and so is squeezing
// between two walls), a square of painted cover gives its degree, and a square
// holding another creature gives half. Degrees do not add: the most protective
// one applies (SRD). creatures are the squares of the other creatures, not the
// attacker or the target.
func (t Terrain) CoverBetween(attacker, target Square, creatures Set) Cover {
	return t.lineCover(attacker, target, func(sq Square) bool { return inSet(creatures, sq) })
}

// lineCover is the cover along one line, from one square to another.
func (t Terrain) lineCover(from, to Square, creature func(Square) bool) Cover {
	best := CoverNone
	for _, s := range Line(from, to) {
		// The corner pass of the line enters neither side square; only a squeeze
		// between two walls stops it.
		if s.Corner && t.wall(s.SideA) && t.wall(s.SideB) {
			return CoverTotal
		}
		if s.Square == to {
			continue
		}
		if t.wall(s.Square) {
			return CoverTotal
		}
		best = max(best, t.Cover.Get(s.Square.Col, s.Square.Row))
		if creature(s.Square) {
			best = max(best, CoverHalf)
		}
	}
	return best
}

// Reaction is what an opportunity attack needs to know about a move (SRD): a
// creature that leaves a hostile creature's reach lets it attack.
type Reaction struct {
	// Leaves is true when the mover was inside the reactor's reach at some point
	// of the move, the start included, and ends the move outside it.
	Leaves bool
	// LastInReach is the last square of the move inside the reach, where the
	// mover stays if the attack drops it to 0 hit points. Only meaningful when
	// Leaves is true.
	LastInReach Square
}

// LeavesReach says whether a straight move from one square to another leaves
// the reach of a creature standing on reactor, and the last square of the move
// inside it. The whole line is walked, the start included, so a move that
// passes through the reach (from one side of the reactor to the other) leaves
// it too. The reach is measured as attacks are, in squares between centers
// rounded down times 5 ft (RangeFt), so 5 ft covers all eight neighbors. A move
// that never touches the reach does not trigger, and one that ends inside it
// does not either.
func LeavesReach(from, to, reactor Square, reachFt int) Reaction {
	return SpaceLeavesReach(from, to, 1, Space{At: reactor}, reachFt)
}
