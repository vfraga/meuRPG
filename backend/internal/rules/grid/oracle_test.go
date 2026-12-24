package grid_test

// The one-square rules for moving, reach, cover and range, written out apart
// from the package and only over its exported API: the reference that
// TestOneSquareAgreesWithTheReference compares the package with.

import "github.com/PuraFome/meuRPG/backend/internal/rules/grid"

type oracle struct{ grid.Terrain }

func oracleRank(s grid.Size) int {
	if s < grid.SizeTiny || s > grid.SizeGargantuan {
		return int(grid.SizeMedium)
	}
	return int(s)
}

func oraclePasses(m grid.Mover, o grid.Occupant) bool {
	d := oracleRank(m.Size) - oracleRank(o.Size)
	return !o.Hostile || d >= 2 || d <= -2 || (m.ThroughLarger && d < 0)
}

func oracleCanEnd(m grid.Mover, o grid.Occupant) bool {
	return oracleRank(m.Size) == int(grid.SizeTiny) && oracleRank(o.Size) == int(grid.SizeTiny) && oraclePasses(m, o)
}

func oracleOccupant(o grid.Occupants, sq grid.Square) (grid.Occupant, bool) {
	if o == nil {
		return grid.Occupant{}, false
	}
	return o.At(sq)
}

func oracleIn(s grid.Set, sq grid.Square) bool { return s != nil && s.Has(sq) }

func (t oracle) door(sq grid.Square) grid.Door { return t.Doors.Get(sq.Col, sq.Row) }

func (t oracle) wall(sq grid.Square) bool {
	return !t.Grid.Contains(sq) || t.Walls.Has(sq) || t.door(sq).BlocksSight()
}

func (t oracle) solidGround(sq grid.Square) bool {
	return !t.Grid.Contains(sq) || t.Walls.Has(sq) || t.NoPass.Has(sq) || t.Cover.Get(sq.Col, sq.Row) == grid.CoverThreeQuarters
}

func (t oracle) solid(sq grid.Square) bool { return t.solidGround(sq) || t.door(sq).BlocksMove() }

func (t oracle) squeezes(sq grid.Square) bool { return t.solid(sq) || t.door(sq) == grid.DoorClosed }

func (t oracle) blocked(s grid.Step) bool {
	return t.solid(s.Square) || (s.Corner && t.squeezes(s.SideA) && t.squeezes(s.SideB))
}

func (t oracle) blockedBy(sq grid.Square) grid.StopReason {
	if t.door(sq) == grid.DoorLocked && !t.solidGround(sq) {
		return grid.StopLocked
	}
	if t.NoPass.Has(sq) && !t.Walls.Has(sq) {
		return grid.StopNoPass
	}
	return grid.StopWall
}

func (t oracle) extraDFt(sq grid.Square, occupied bool, m grid.Mover) int {
	if t.DifficultFor(sq, m) || occupied {
		return grid.DFtPerSquare
	}
	return 0
}

type oracleCount struct{ water, climb int }

func (c *oracleCount) add(sf grid.Surface) {
	switch sf {
	case grid.SurfaceWater:
		c.water++
	case grid.SurfaceClimb:
		c.climb++
	}
}

func (c oracleCount) parts(length, n int) (water, climb int) {
	if n <= 0 {
		return 0, 0
	}
	return (length*c.water + n/2) / n, (length*c.climb + n/2) / n
}

func (c oracleCount) extraDFt(length, n int) (int, grid.Surface) {
	water, climb := c.parts(length, n)
	switch {
	case water == 0 && climb == 0:
		return 0, grid.SurfaceFloor
	case water >= climb:
		return water + climb, grid.SurfaceWater
	}
	return water + climb, grid.SurfaceClimb
}

func oracleCrawl(length int, m grid.Mover) int {
	if m.Crawls && !m.Flier {
		return length
	}
	return 0
}

func (t oracle) unpaidSurface(sq grid.Square, m grid.Mover) grid.Surface {
	if m.Flier || t.Surface == nil {
		return grid.SurfaceFloor
	}
	switch sf := t.Surface.Get(sq.Col, sq.Row); {
	case sf == grid.SurfaceWater && !m.Swims, sf == grid.SurfaceClimb && !m.Climbs:
		return sf
	}
	return grid.SurfaceFloor
}

type oracleCost struct {
	from   grid.Square
	extras int
	paid   oracleCount
	floor  int
	n      int
}

func (l *oracleCost) enter(t oracle, sq grid.Square, occupied bool, m grid.Mover) int {
	l.extras += t.extraDFt(sq, occupied, m)
	l.paid.add(t.unpaidSurface(sq, m))
	l.n++
	length := grid.LengthDFt(l.from, sq)
	surface, _ := l.paid.extraDFt(length, l.n)
	l.floor = max(l.floor, length+l.extras+surface+oracleCrawl(length, m))
	return l.floor
}

func oracleOver(s grid.Speeds, cost int, sf grid.Surface) int {
	return max(s.UsedDFt+cost-s.Limit(sf), 0)
}

func (t oracle) Move(from, to grid.Square, occ grid.Occupants, m grid.Mover) grid.Move {
	return t.walk(from, to, occ, m, false)
}

func (t oracle) Jump(from, to grid.Square, occ grid.Occupants, m grid.Mover) grid.Move {
	return t.walk(from, to, occ, m, true)
}

func (t oracle) walk(from, to grid.Square, occ grid.Occupants, m grid.Mover, clears bool) grid.Move {
	if !t.Grid.Valid() || !t.Grid.Contains(from) || !t.Grid.Contains(to) {
		return grid.Move{Blocked: true, By: grid.StopWall}
	}
	line := grid.Line(from, to)
	length := grid.LengthDFt(from, to)
	res := grid.Move{CostDFt: length, Entered: make([]grid.Square, 0, len(line))}
	var paid oracleCount
	lc := oracleCost{from: from}
	for _, s := range line {
		if by := t.walkStep(&res, s, to, occ, m, clears); by != grid.StopNone {
			return grid.Move{Blocked: true, By: by}
		}
		paid.add(t.unpaidSurface(s.Square, m))
		if m.Speeds != nil && !clears {
			_, occupied := oracleOccupant(occ, s.Square)
			sf := t.Surface.Get(s.Square.Col, s.Square.Row)
			res.OverDFt = max(res.OverDFt, oracleOver(*m.Speeds, lc.enter(t, s.Square, occupied, m), sf))
			res.LeftAfterDFt = m.Speeds.LeftAt(sf) - lc.floor
		}
	}
	if !clears {
		res.SurfaceDFt, res.Surface = paid.extraDFt(length, len(res.Entered))
		_, res.ClimbDFt = paid.parts(length, len(res.Entered))
		res.CrawlDFt = oracleCrawl(length, m)
		res.CostDFt += res.SurfaceDFt + res.CrawlDFt
	}
	res.LeftAfterDFt = max(res.LeftAfterDFt, 0)
	return res
}

func (t oracle) walkStep(res *grid.Move, s grid.Step, to grid.Square, occ grid.Occupants, m grid.Mover, clears bool) grid.StopReason {
	if t.blocked(s) {
		return t.blockedBy(s.Square)
	}
	if t.door(s.Square) == grid.DoorClosed {
		if clears {
			return grid.StopWall
		}
		res.Opens = append(res.Opens, s.Square)
	}
	res.Entered = append(res.Entered, s.Square)
	o, occupied := oracleOccupant(occ, s.Square)
	if !clears {
		res.CostDFt += t.extraDFt(s.Square, occupied, m)
	}
	if occupied && (s.Square == to && !oracleCanEnd(m, o) || s.Square != to && !clears && !oraclePasses(m, o)) {
		return grid.StopOccupied
	}
	return grid.StopNone
}

type oracleUntil struct {
	t        oracle
	from, to grid.Square
	occ      grid.Occupants
	m        grid.Mover
	stopAt   grid.Set
	left     int
	res      grid.Stopped
	entered  []grid.Square
	costs    []int
	reason   grid.StopReason
	cost     oracleCost
}

func (t oracle) MoveUntil(from, to grid.Square, occ grid.Occupants, m grid.Mover, stopAt grid.Set, left int) grid.Stopped {
	if !t.Grid.Valid() || !t.Grid.Contains(from) || !t.Grid.Contains(to) {
		return grid.Stopped{Reached: from, Reason: grid.StopWall}
	}
	line := grid.Line(from, to)
	u := oracleUntil{
		t: t, from: from, to: to, occ: occ, m: m, stopAt: stopAt, left: left,
		res:     grid.Stopped{Reached: from},
		cost:    oracleCost{from: from},
		entered: make([]grid.Square, 0, len(line)),
		costs:   make([]int, 0, len(line)),
	}
	for _, s := range line {
		if u.step(s) {
			break
		}
	}
	u.backUp()
	return u.result()
}

func (u *oracleUntil) step(s grid.Step) bool {
	o, occupied := oracleOccupant(u.occ, s.Square)
	if u.t.blocked(s) {
		u.reason = u.t.blockedBy(s.Square)
		if u.reason == grid.StopLocked {
			u.res.LockedAt = s.Square
		}
		return true
	}
	if occupied && !oraclePasses(u.m, o) {
		u.reason = grid.StopOccupied
		return true
	}
	step := u.cost
	cost := step.enter(u.t, s.Square, occupied, u.m)
	if cost > u.left || (u.m.Speeds != nil && oracleOver(*u.m.Speeds, cost, u.t.Surface.Get(s.Square.Col, s.Square.Row)) > 0) {
		u.reason = grid.StopMovement
		return true
	}
	u.cost = step
	u.entered = append(u.entered, s.Square)
	u.costs = append(u.costs, cost)
	return u.mark(s.Square)
}

func (u *oracleUntil) mark(sq grid.Square) bool {
	if u.res.Marked || !oracleIn(u.stopAt, sq) {
		return false
	}
	u.res.Marked, u.res.MarkedAt = true, sq
	if sq != u.to {
		u.reason = grid.StopMarked
	}
	return true
}

func (u *oracleUntil) backUp() {
	for len(u.entered) > 0 {
		o, ok := oracleOccupant(u.occ, u.entered[len(u.entered)-1])
		if !ok || oracleCanEnd(u.m, o) {
			return
		}
		u.entered, u.costs = u.entered[:len(u.entered)-1], u.costs[:len(u.costs)-1]
		if !u.res.Marked && u.reason != grid.StopLocked {
			u.reason = grid.StopOccupied
		}
	}
}

func (u *oracleUntil) result() grid.Stopped {
	res := u.res
	if res.Marked && u.reason == grid.StopNone {
		u.reason = grid.StopMarked
	}
	if len(u.entered) > 0 {
		res.Reached = u.entered[len(u.entered)-1]
		res.CostDFt = u.costs[len(u.costs)-1]
	}
	res.Reason = u.reason
	res.Entered = u.entered
	for _, sq := range u.entered {
		if u.t.door(sq) == grid.DoorClosed {
			res.Opens = append(res.Opens, sq)
		}
	}
	return res
}

func (t oracle) Reach(from grid.Square, left int, occ grid.Occupants, m grid.Mover) []grid.Reachable {
	if left <= 0 || !t.Grid.Valid() || !t.Grid.Contains(from) {
		return nil
	}
	radius := left/grid.DFtPerSquare + 1
	var out []grid.Reachable
	for row := max(from.Row-radius, 0); row <= min(from.Row+radius, t.Grid.Rows-1); row++ {
		for col := max(from.Col-radius, 0); col <= min(from.Col+radius, t.Grid.Columns-1); col++ {
			sq := grid.Square{Col: col, Row: row}
			if sq == from || grid.LengthDFt(from, sq) > left {
				continue
			}
			if mv := t.Move(from, sq, occ, m); !mv.Blocked && mv.CostDFt <= left && mv.OverDFt == 0 {
				out = append(out, grid.Reachable{Square: sq, CostDFt: mv.CostDFt, SurfaceDFt: mv.SurfaceDFt, Surface: mv.Surface, ClimbDFt: mv.ClimbDFt, CrawlDFt: mv.CrawlDFt, LeftAfterDFt: mv.LeftAfterDFt})
			}
		}
	}
	return out
}

func oracleRangeFt(from, to grid.Square) int {
	dc, dr := to.Col-from.Col, to.Row-from.Row
	n := dc*dc + dr*dr
	r := 0
	for (r+1)*(r+1) <= n {
		r++
	}
	return r * grid.FeetPerSquare
}

func (t oracle) CoverBetween(attacker, target grid.Square, creatures grid.Set) grid.Cover {
	best := grid.CoverNone
	for _, s := range grid.Line(attacker, target) {
		if s.Corner && t.wall(s.SideA) && t.wall(s.SideB) {
			return grid.CoverTotal
		}
		if s.Square == target {
			continue
		}
		if t.wall(s.Square) {
			return grid.CoverTotal
		}
		best = max(best, t.Cover.Get(s.Square.Col, s.Square.Row))
		if oracleIn(creatures, s.Square) {
			best = max(best, grid.CoverHalf)
		}
	}
	return best
}

func oracleLeavesReach(from, to, reactor grid.Square, reachFt int) grid.Reaction {
	inside := func(s grid.Square) bool { return oracleRangeFt(reactor, s) <= reachFt }
	if inside(to) {
		return grid.Reaction{}
	}
	var last grid.Square
	found := inside(from)
	if found {
		last = from
	}
	for _, s := range grid.Line(from, to) {
		if inside(s.Square) {
			last, found = s.Square, true
		}
	}
	return grid.Reaction{Leaves: found, LastInReach: last}
}
