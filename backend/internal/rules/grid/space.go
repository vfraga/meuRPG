package grid

import "slices"

// The space of a creature on the grid: a square block of squares, 1 up to
// Medium, 2 by 2 for Large, 3 for Huge and 4 for Gargantuan (SRD 5.1,
// "Creature Size"). The stored square of a creature is the top-left one.

// Side is the side, in squares, of the space a creature of the size takes. The
// zero value counts as Medium.
func (s Size) Side() int { return max(s.rank()-int(SizeMedium), 0) + 1 }

// Space is the squares a creature takes: Side by Side squares from At, its
// top-left one, to the east and south. A Side of 0 counts as 1. A Space is a
// Set. A creature that squeezes holds only some squares of that block
// (Terrain.Stand); the zero value of what is left out holds them all.
type Space struct {
	At   Square
	Side int
	// off are the squares of the block the space does not hold, a bit for each in reading order.
	off uint16
}

// SpaceOf is the space of a creature of the size whose stored square is at.
func SpaceOf(at Square, size Size) Space { return Space{At: at, Side: size.Side()} }

func (s Space) side() int { return max(s.Side, 1) }

// holds says whether the space holds the i-th square of its block, in reading order.
func (s Space) holds(i int) bool { return s.off&(1<<i) == 0 }

// square is the i-th square of the block, in reading order.
func (s Space) square(i int) Square { return Square{s.At.Col + i%s.side(), s.At.Row + i/s.side()} }

// Whole is the space with every square of its block.
func (s Space) Whole() Space {
	s.off = 0
	return s
}

// offWhere is the squares of the block that out says, a bit for each.
func (s Space) offWhere(out func(Square) bool) (off uint16) {
	n := s.side()
	for i := range n * n {
		if out(s.square(i)) {
			off |= 1 << i
		}
	}
	return off
}

// Off is what the space does not hold, a bit for each square of its block in reading order; 0 holds them all.
func (s Space) Off() uint16 { return s.off }

// WithOff is the space without the squares of off (Off), for a stored value read back.
func (s Space) WithOff(off uint16) Space {
	s.off = off
	return s
}

// Squares are the squares of the space in reading order (row by row).
func (s Space) Squares() []Square {
	n := s.side()
	out := make([]Square, 0, n*n)
	for i := range n * n {
		if s.holds(i) {
			out = append(out, s.square(i))
		}
	}
	return out
}

// SquaresAt are the squares of a space of this side with its stored square on
// each of at, in that order (MoveTo).
func (s Space) SquaresAt(at ...Square) []Square {
	var out []Square
	for _, sq := range at {
		out = append(out, s.MoveTo(sq).Squares()...)
	}
	return out
}

// AnyPair says whether ok holds from some square of a to some square of b. Two
// one-square spaces ask it once.
func AnyPair(a, b Space, ok func(from, to Square) bool) bool {
	to := b.Squares()
	return slices.ContainsFunc(a.Squares(), func(from Square) bool {
		return slices.ContainsFunc(to, func(sq Square) bool { return ok(from, sq) })
	})
}

// Has says whether the square is in the space.
func (s Space) Has(sq Square) bool {
	n := s.side()
	dc, dr := sq.Col-s.At.Col, sq.Row-s.At.Row
	return dc >= 0 && dc < n && dr >= 0 && dr < n && s.holds(dr*n+dc)
}

// Overlaps says whether the two spaces share a square.
func (s Space) Overlaps(o Space) bool {
	dc, dr := Gap(s, o)
	return dc == 0 && dr == 0
}

// MoveTo is the space with its stored square on at. On another square it is
// whole: what it holds there is asked again (Terrain.Stand).
func (s Space) MoveTo(at Square) Space {
	if at != s.At {
		s.At, s.off = at, 0
	}
	return s
}

// Gap is the signed offset from a to b between their nearest squares, 0 on an
// axis where they share a column or a row. Between two one-square spaces it is
// b less a.
func Gap(a, b Space) (dc, dr int) {
	if a.off|b.off != 0 {
		to := b.Nearest(a.Nearest(b.At))
		from := a.Nearest(to)
		for _, sq := range a.Squares() {
			if other := b.Nearest(sq); squared(sq, other) < squared(from, to) {
				from, to = sq, other
			}
		}
		return to.Col - from.Col, to.Row - from.Row
	}
	return axisGap(a.At.Col, a.side(), b.At.Col, b.side()), axisGap(a.At.Row, a.side(), b.At.Row, b.side())
}

// axisGap is Gap on one axis, for the stretches of an and bn squares that start
// at a and b.
func axisGap(a, an, b, bn int) int {
	if d := b - (a + an - 1); d > 0 {
		return d
	}
	if d := b + bn - 1 - a; d < 0 {
		return d
	}
	return 0
}

// squared is the square of the distance between the centers of two squares, in squares.
func squared(a, b Square) int {
	return (a.Col-b.Col)*(a.Col-b.Col) + (a.Row-b.Row)*(a.Row-b.Row)
}

// SpaceRangeSquares is RangeSquares between the nearest squares of two spaces.
func SpaceRangeSquares(a, b Space) int {
	dc, dr := Gap(a, b)
	return RangeSquares(Square{}, Square{dc, dr})
}

// SpaceRangeFt is SpaceRangeSquares in feet.
func SpaceRangeFt(a, b Space) int { return SpaceRangeSquares(a, b) * FeetPerSquare }

// Room says whether a creature has room for its space somewhere.
type Room uint8

// The answers of RoomFor.
const (
	// RoomNone: there is no room, not even squeezing.
	RoomNone Room = iota
	// RoomSqueezed: some square cannot be stood on, but a block one square smaller inside the space can.
	RoomSqueezed
	// RoomFree: every square of the space can be stood on.
	RoomFree
)

// pinched says whether off leaves a two by two space only two squares that
// touch at a corner: what keeps the other two out touches at that corner too,
// and nobody stands between.
func (s Space) pinched(off uint16) bool {
	const rising, falling = 0b1001, 0b0110 // the squares left out, in reading order
	return s.side() == 2 && (off == rising || off == falling)
}

// Stand is the space as a creature stands in it, by the terrain alone: whole
// (RoomFree) when every square of it is Standable. A bigger space that is all
// on the grid and has a block one square smaller inside it that is all
// Standable is squeezed into (SRD 5.1, "Squeezing into a Smaller Space"): it
// then holds every square of it that is Standable (RoomSqueezed). A two by two
// space with only two such squares, touching at a corner, is not squeezed into.
// Else there is no room (RoomNone), and the space is given whole.
func (t Terrain) Stand(s Space) (Space, Room) {
	return t.stand(s, func(sq Square) bool { return !t.Standable(sq) })
}

// Held is the space as a walk holds it on a square: as Stand says, and with no such room as it would be with the closed
// doors open, since the walk that needs their squares opens them (HeldAlong says it for each step of a walk). A space with
// no room there either, and every space on a zero Terrain, is whole.
func (t Terrain) Held(s Space) Space {
	held, room := t.Stand(s)
	if room == RoomNone {
		held, _ = t.stand(s, t.solid)
	}
	return held
}

// stand is Stand with out saying which squares cannot be stood on.
func (t Terrain) stand(s Space, out func(Square) bool) (Space, Room) {
	s = s.Whole()
	off := s.offWhere(out)
	if off == 0 {
		return s, RoomFree
	}
	if s.side() > 1 && t.onGrid(s) && !s.pinched(off) {
		for i := range blocksPerSpace {
			if s.block(i).offWhere(out) == 0 {
				s.off = off
				return s, RoomSqueezed
			}
		}
	}
	return s, RoomNone
}

// onGrid says whether every square of the space is on the grid.
func (t Terrain) onGrid(s Space) bool {
	n := s.side()
	return t.Grid.Contains(s.At) && t.Grid.Contains(Square{s.At.Col + n - 1, s.At.Row + n - 1})
}

// RoomFor is the room the mover has with the space: what Stand says of the
// terrain, and RoomNone when a square it would hold has a creature the mover
// may not end with. A creature never makes it squeeze. Whether the mover may
// squeeze is Mover.Squeezes, which RoomFor does not read. The reason says what
// keeps the space from being free, and is StopNone for RoomFree. With no room
// because of a creature on a square it would hold, it is StopOccupied, even
// when a wall comes first; else it is what the first square keeping the mover
// out, in reading order, is or has.
//
// This is the answer to whether a creature can be put somewhere. A move ends on
// the squares the walk holds there: a closed door it needed is open, and one it
// did without is not held.
func (t Terrain) RoomFor(s Space, occ Occupants, m Mover) (Room, StopReason) {
	stood, room := t.Stand(s)
	if room == RoomNone {
		return RoomNone, t.blockIn(stood, occ, m, false)
	}
	if slices.ContainsFunc(stood.Squares(), func(sq Square) bool {
		o, ok := occupantAt(occ, sq)
		return ok && !m.canEnd(o)
	}) {
		return RoomNone, StopOccupied
	}
	return room, t.blockIn(s.Whole(), nil, m, false)
}

// blockIn says why the space is not free for the mover, or StopNone: its first
// square in reading order that keeps the mover out, by terrain or by a
// creature it may not end with. opens says the mover opens closed doors.
func (t Terrain) blockIn(s Space, occ Occupants, m Mover, opens bool) StopReason {
	n := s.side()
	for i := range n * n {
		if !s.holds(i) {
			continue
		}
		sq := s.square(i)
		if t.solid(sq) || (!opens && !t.Standable(sq)) {
			return t.blockedBy(sq)
		}
		if o, ok := occupantAt(occ, sq); ok && !m.canEnd(o) {
			return StopOccupied
		}
	}
	return StopNone
}

// blocksPerSpace is how many blocks one square smaller a space holds: one in
// each of its corners.
const blocksPerSpace = 4

// block is the block one square smaller in one corner of the space, counted in
// reading order. The space has a Side above 1.
func (s Space) block(i int) Space {
	return Space{At: Square{s.At.Col + i%2, s.At.Row + i/2}, Side: s.side() - 1}
}

// SpaceLeavesReach is LeavesReach for a mover of the given side, whose stored
// square goes from from to to, and a reactor's space: the mover is in reach
// while SpaceRangeFt between the two is at most reachFt. LastInReach is the
// mover's stored square at the last step in reach.
func SpaceLeavesReach(from, to Square, side int, reactor Space, reachFt int) Reaction {
	return Terrain{}.SpaceLeavesReach(from, to, side, reactor, reachFt)
}

// SpaceLeavesReach is SpaceLeavesReach over the terrain: a mover of side above 1 is measured at each step, the last one
// included, with the squares it holds there (HeldAlong), so a door the walk opened is held at its end too.
func (t Terrain) SpaceLeavesReach(from, to Square, side int, reactor Space, reachFt int) Reaction {
	mover := Space{Side: side}
	near := func(held Space) bool { return SpaceRangeFt(reactor, held) <= reachFt }
	if from == to || (side <= 1 && near(mover.MoveTo(to))) || !nearReach(from, to, mover.side(), reactor, reachFt) {
		return Reaction{}
	}
	start := mover.MoveTo(from)
	if side > 1 {
		start = t.Held(start)
	}
	last, found := from, near(start)
	for _, held := range t.HeldAlong(mover.MoveTo(from), LineSquares(from, to)) {
		if near(held) {
			last, found = held.At, true
		}
	}
	if !found || last == to {
		return Reaction{}
	}
	return Reaction{Leaves: true, LastInReach: last}
}

// nearReach says whether the box of the line's two ends holds a stored square
// from which a mover of the side can be in reach: the line stays within that
// box, so when it does not, the line (the cost of a move's whole length) is not
// walked.
func nearReach(from, to Square, side int, reactor Space, reachFt int) bool {
	reach := reachFt / FeetPerSquare
	low, high := side-1+reach, reactor.side()-1+reach
	return max(from.Col, to.Col) >= reactor.At.Col-low && min(from.Col, to.Col) <= reactor.At.Col+high &&
		max(from.Row, to.Row) >= reactor.At.Row-low && min(from.Row, to.Row) <= reactor.At.Row+high
}

// SpaceCover is the cover the target's space has against an attack from the
// attacker's: the LEAST cover among the lines from each square of one to each
// square of the other, each judged as CoverBetween says. The squares of either
// space never count as a creature in between. Spaces that overlap give no
// cover, since a line from a square to itself crosses nothing.
func (t Terrain) SpaceCover(attacker, target Space, creatures Set) Cover {
	other := func(sq Square) bool { return inSet(creatures, sq) && !attacker.Has(sq) && !target.Has(sq) }
	best := CoverTotal
	n, k := attacker.side(), target.side()
	for i := range n * n {
		from := attacker.square(i)
		for j := range k * k {
			if !attacker.holds(i) || !target.holds(j) {
				continue
			}
			best = min(best, t.lineCover(from, target.square(j), other))
			if best == CoverNone {
				return best
			}
		}
	}
	return best
}

// Nearest is the square of the space nearest to sq: sq itself when the space
// has it, else the first in reading order of the nearest ones.
func (s Space) Nearest(sq Square) Square {
	n := s.side()
	if s.off == 0 {
		return Square{min(max(sq.Col, s.At.Col), s.At.Col+n-1), min(max(sq.Row, s.At.Row), s.At.Row+n-1)}
	}
	return slices.MinFunc(s.Squares(), func(a, b Square) int { return squared(a, sq) - squared(b, sq) })
}

// middleOfEdge halves an edge: its middle is half its length along it.
const middleOfEdge = 2

// Edge is the square of the space an area that goes toward d starts from: the
// middle of the edge on that side for a straight direction (the top or left one
// of the two middles of an even side), the corner for a diagonal one; a
// squeezed space starts from its square nearest to that one.
func (s Space) Edge(d Direction) Square {
	n := s.side()
	on := func(dir int) int {
		switch {
		case dir > 0:
			return n - 1
		case dir < 0:
			return 0
		}
		return (n - 1) / middleOfEdge
	}
	return s.Nearest(Square{s.At.Col + on(d.Dx), s.At.Row + on(d.Dy)})
}

// SeeingSquares are the squares of the space that a creature sees and senses from: those joined to its stored square
// inside the space, by steps across an edge, over squares that are no wall for sight (a wall, a closed, locked or secret
// door, off the grid). With the stored square such a wall, the first other square in reading order starts; with all of
// them walls, the stored square alone, as for a space of one square.
func (t Terrain) SeeingSquares(s Space) []Square {
	if s.side() == 1 {
		return []Square{s.At}
	}
	all := s.Squares()
	free := func(sq Square) bool { return !t.wall(sq) }
	start := slices.IndexFunc(all, free)
	if start < 0 {
		return all[:1]
	}
	out := []Square{all[start]}
	for i := 0; i < len(out); i++ {
		at := out[i]
		for _, sq := range []Square{{at.Col + 1, at.Row}, {at.Col - 1, at.Row}, {at.Col, at.Row + 1}, {at.Col, at.Row - 1}} {
			if s.Has(sq) && free(sq) && !slices.Contains(out, sq) {
				out = append(out, sq)
			}
		}
	}
	return out
}

// SpaceWithin says whether the nearest squares of the two spaces are within the
// radius, in squares, center to center in a straight line.
func SpaceWithin(a, b Space, radius int) bool {
	dc, dr := Gap(a, b)
	return dc*dc+dr*dr <= radius*radius
}
