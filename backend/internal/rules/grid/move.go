package grid

import (
	"errors"
	"math"
	"slices"
)

// Set is a set of squares, such as the squares creatures stand on. A Layer is
// one; so is Squares.
type Set interface {
	Has(Square) bool
}

// Squares is a Set made of a short list of squares.
type Squares []Square

// Has says whether the square is in the list.
func (s Squares) Has(sq Square) bool { return slices.Contains(s, sq) }

func inSet(s Set, sq Square) bool { return s != nil && s.Has(sq) }

// Size is a creature's size, in the SRD's order. The zero value means "not
// said" and counts as Medium.
type Size uint8

// The sizes of the SRD, smallest to largest.
const (
	SizeTiny Size = iota + 1
	SizeSmall
	SizeMedium
	SizeLarge
	SizeHuge
	SizeGargantuan
)

// rank is the position of the size in the order, 1 (Tiny) to 6 (Gargantuan).
func (s Size) rank() int {
	if s < SizeTiny || s > SizeGargantuan {
		return int(SizeMedium)
	}
	return int(s)
}

// Occupant is who stands in a square, as far as moving through it goes: the
// largest creature there, and whether any of them is hostile to the mover.
type Occupant struct {
	Size    Size
	Hostile bool
	// Once, when not zero, names a creature that costs once in a walk: the first of its squares a step newly takes
	// costs as any occupied square does, and its other squares cost as if nobody were on them. Zero costs on every
	// square.
	Once uint16
}

// charge says whether a creature on the squares a step newly takes costs: one charged on every square, or one
// charged once that is not in met. It returns met with those of the second kind the step takes, never writing over
// what another step was given.
func charge(o Occupants, squares []Square, met []uint16) (bool, []uint16) {
	costs, out := false, slices.Clip(met)
	for _, sq := range squares {
		held, ok := occupantAt(o, sq)
		switch {
		case !ok:
		case held.Once == 0:
			costs = true
		case !slices.Contains(met, held.Once):
			costs, out = true, append(out, held.Once)
		}
	}
	return costs, out
}

// Occupants says who stands where. The caller builds it for one mover: it
// leaves the mover out, says who is hostile to it, and leaves out the
// creatures the mover does not see when it plans a move.
type Occupants interface {
	// At is the occupant of a square, and false for an empty one.
	At(Square) (Occupant, bool)
}

// OccupantMap is an Occupants made of a map.
type OccupantMap map[Square]Occupant

// Has says whether anyone is on the square.
func (m OccupantMap) Has(sq Square) bool {
	_, ok := m[sq]
	return ok
}

// At is the occupant of the square.
func (m OccupantMap) At(sq Square) (Occupant, bool) {
	o, ok := m[sq]
	return o, ok
}

func occupantAt(o Occupants, sq Square) (Occupant, bool) {
	if o == nil {
		return Occupant{}, false
	}
	return o.At(sq)
}

// Terrain is what a move runs over: the grid and its layers. Any layer may be
// nil (none painted). A square outside the grid is a wall.
type Terrain struct {
	Grid Grid
	// Walls block movement, sight and light.
	Walls *Layer
	// Difficult is the terrain that costs 5 ft more for each square entered.
	Difficult *Layer
	// ZoneDifficult is the difficult terrain the areas spells keep on the ground make (Grease, Entangle, Spike Growth):
	// it costs the same as Difficult, but a mover that ignores the map's difficult terrain (Mover.IgnoresMapDifficult)
	// still pays it.
	ZoneDifficult *Layer
	// ZoneAir is the difficult terrain of the areas that fill their volume (Web): everyone pays it, a flier too.
	ZoneAir *Layer
	// Cover is the painted cover: three-quarters squares block movement
	// like a wall (but not sight or light), half-cover squares can be crossed.
	Cover *CoverLayer
	// Doors are the doors (RN-26): a closed one is crossed by opening it (Move
	// and MoveUntil say which), a locked, barred or secret one blocks the move,
	// and closed, locked and secret ones are walls for cover (and, through
	// SightWalls, for sight and light).
	Doors *DoorLayer
	// NoPass are the squares nobody walks into (the master's "can't pass" layer): they block
	// movement like a wall, but not sight or light, and are not standable.
	NoPass *Layer
	// Surface is what the master painted as water (swum) or a surface climbed: a creature
	// without the matching speed pays 1 extra foot per foot of a move over it (Mover).
	Surface *SurfaceLayer
}

// ErrBadGrid is returned for a grid a map cannot have, or a layer sized for
// another grid than the one it is used with: the bytes of a layer mean nothing
// on a different grid, so it is refused instead of being misread.
var ErrBadGrid = errors.New("grid: the grid is not valid, or a layer is sized for another grid")

// Validate checks that the grid is valid and that every layer present is sized
// for it. Call it once when the terrain is put together from stored layers;
// the methods below assume it passed.
func (t Terrain) Validate() error {
	if !t.Grid.Valid() {
		return ErrBadGrid
	}
	if t.bitLayersMismatch() || (t.Cover != nil && t.Cover.Grid() != t.Grid) || (t.Doors != nil && t.Doors.Grid() != t.Grid) || (t.Surface != nil && t.Surface.Grid() != t.Grid) {
		return ErrBadGrid
	}
	return nil
}

// bitLayersMismatch says whether a one-bit layer present is sized for another grid than the terrain's.
func (t Terrain) bitLayersMismatch() bool {
	return (t.Walls != nil && t.Walls.Grid() != t.Grid) || (t.Difficult != nil && t.Difficult.Grid() != t.Grid) ||
		(t.ZoneDifficult != nil && t.ZoneDifficult.Grid() != t.Grid) ||
		(t.ZoneAir != nil && t.ZoneAir.Grid() != t.Grid) || (t.NoPass != nil && t.NoPass.Grid() != t.Grid)
}

// SightWalls is what stops sight and light on the terrain: the walls and the
// closed, locked and secret doors.
func (t Terrain) SightWalls() *Layer { return SightWalls(t.Walls, t.Doors) }

// door is the door on a square.
func (t Terrain) door(sq Square) Door { return t.Doors.Get(sq.Col, sq.Row) }

// wall says whether a square is a wall for cover: it blocks sight and light.
// A closed, locked or secret door counts as one.
func (t Terrain) wall(sq Square) bool {
	return !t.Grid.Contains(sq) || t.Walls.Has(sq) || t.door(sq).BlocksSight()
}

// solidGround says whether a square blocks movement whatever its door: a wall,
// or a square of three-quarters cover.
func (t Terrain) solidGround(sq Square) bool {
	return !t.Grid.Contains(sq) || t.Walls.Has(sq) || t.NoPass.Has(sq) || t.Cover.Get(sq.Col, sq.Row) == CoverThreeQuarters
}

// solid says whether a square blocks movement: a wall, a square of
// three-quarters cover, or a door that does not open by walking into it
// (locked, barred, secret). A closed door does not: the move opens it.
func (t Terrain) solid(sq Square) bool {
	return t.solidGround(sq) || t.door(sq).BlocksMove()
}

// Standable says whether a creature can stand on the square: it is on the grid
// and is neither a wall, a square of three-quarters cover (a column) nor a door
// that is shut (closed, locked, barred or secret; an open door is floor). Whoever
// else stands there is the caller's to check.
func (t Terrain) Standable(sq Square) bool {
	d := t.door(sq)
	return !t.solidGround(sq) && !d.BlocksSight() && !d.BlocksMove()
}

// Mover says how a creature moves. A flier ignores the difficult terrain of the ground, not the one that fills the air
// (Terrain.ZoneAir); walls stop everyone, and another creature's space still costs. Size decides whether it may pass a
// hostile creature and whether it may share a square; Side is the space it takes on the map.
type Mover struct {
	Flier bool
	// IgnoresMapDifficult skips the difficult terrain painted on the map, not the one a spell makes.
	IgnoresMapDifficult bool
	// ThroughLarger lets the mover pass a hostile creature larger than itself (Halfling Nimbleness).
	ThroughLarger bool
	// Swims and Climbs say the mover has a swimming or a climbing speed (SRD 5.1, "Climbing, Swimming, and
	// Crawling"): a creature without it pays 1 extra foot per foot over water or a climbed surface. A flier pays
	// neither.
	Swims, Climbs bool
	// Crawls says the mover crawls (it is prone and on foot): 1 extra foot per foot of the line, on top of the
	// other extras, which the SRD adds (a crawl over difficult terrain costs 3 per foot, not 4).
	Crawls bool
	// Speeds, when set, are the speeds the mover has on each surface and what it spent this turn (SRD 5.1, "Using Different
	// Speeds"): a step is allowed while what was spent plus the move's cost up to it is within the speed of the surface it is on.
	// Nil leaves the limit to the caller's own `left`.
	Speeds *Speeds
	Size   Size
	// Side is the side, in squares, of the space the mover takes (Size.Side); 0 or 1 is one square. The squares of a move
	// are then the mover's stored ones: the top-left square of its space.
	Side int
	// Squeezes says the mover may squeeze into a space one size smaller than its own (SRD 5.1, "Squeezing into a
	// Smaller Space"), on the way and where it ends; see RoomFor. A jump never squeezes.
	Squeezes bool
	// ThroughWalls says only the doors and the edge of the grid stop the mover, as the master's free move: a step that the
	// walls allow is judged as any walk's, so that only a door in its way opens or stops it, and one that they do not goes on.
	ThroughWalls bool
}

// Speeds are a mover's speeds, in tenths of a foot, on the surfaces a move can enter, and what it already spent this turn. Switching
// from one to another subtracts the spent from the new speed; a speed with nothing left cannot be used. A mover without a swimming
// (climbing) speed has the floor speed as its limit in water (on a climbable surface) and pays the extra foot there.
type Speeds struct {
	// UsedDFt is the movement spent this turn, at any speed.
	UsedDFt int
	// FloorDFt, WaterDFt and ClimbDFt are the total speed on the floor (walking, or flying for a flier), in water (swimming) and on a
	// climbable surface (climbing).
	FloorDFt, WaterDFt, ClimbDFt int
}

// Limit is the total speed on a surface.
func (s Speeds) Limit(sf Surface) int {
	switch sf {
	case SurfaceWater:
		return s.WaterDFt
	case SurfaceClimb:
		return s.ClimbDFt
	}
	return s.FloorDFt
}

// LeftAt is what the mover can still move on a surface: its speed there less what was spent, never below 0.
func (s Speeds) LeftAt(sf Surface) int { return max(s.Limit(sf)-s.UsedDFt, 0) }

// over is how far a cost (counted from the start of the move) goes past the speed of the surface it ends on; 0 when it fits.
func (s Speeds) over(cost int, sf Surface) int { return max(s.UsedDFt+cost-s.Limit(sf), 0) }

// passes says whether the mover can move through an occupied square: always
// through a creature that is not hostile, and through a hostile one only when
// the two are at least two sizes apart, either way (SRD), or the hostile one is
// larger and the mover has ThroughLarger (Halfling Nimbleness).
func (m Mover) passes(o Occupant) bool {
	d := m.Size.rank() - o.Size.rank()
	return !o.Hostile || d >= 2 || d <= -2 || (m.ThroughLarger && d < 0)
}

// canEnd says whether the mover may end its move in an occupied square: never,
// except a Tiny creature in a square that holds only Tiny creatures it can
// pass (SRD: four Tiny creatures fit in a square).
func (m Mover) canEnd(o Occupant) bool {
	return m.Size.rank() == int(SizeTiny) && o.Size.rank() == int(SizeTiny) && m.passes(o)
}

// lengthDFt is the distance between the centers of two squares in tenths of a
// foot, exact to the nearest tenth: 5 ft a square, so a diagonal neighbor is
// 70,7 tenths of ft... that is 7,07 ft, 71 here. The square root of an integer
// times 50 is never exactly half a tenth, so the rounding has no ties.
func lengthDFt(from, to Square) int {
	dc, dr := to.Col-from.Col, to.Row-from.Row
	return int(math.Round(math.Sqrt(float64(dc*dc+dr*dr)) * DFtPerSquare))
}

// squeezes says whether a square closes one side of a corner step, the way it
// does for sight (Sight.Clear): whatever blocks movement, and also a closed door,
// which a move opens only by entering its square, not by slipping past its corner.
func (t Terrain) squeezes(sq Square) bool {
	return t.solid(sq) || t.door(sq) == DoorClosed
}

// Move is the result of one straight move.
type Move struct {
	// Blocked is true when the move cannot be made. Nothing else is
	// meaningful then.
	Blocked bool
	// By says what blocked it: StopWall for a wall, a square of
	// three-quarters cover or a squeeze, StopOccupied for a creature in the
	// way.
	By StopReason
	// CostDFt is the cost in tenths of a foot: the length of the line plus 50
	// for each step that enters difficult terrain or another creature's space,
	// the destination included, and 50 for each squeezed step.
	CostDFt int
	// Entered are the squares the line enters, in order, the destination last: for a bigger mover, its stored square at
	// each step.
	Entered []Square
	// Opens are the closed doors the move enters, in order, and for a bigger
	// mover those that every way of making a step needs: the move opens
	// them (RN-26). Planning with this move opens nothing; the caller that really
	// moves does.
	Opens []Square
	// SurfaceDFt is the part of CostDFt that swimming or climbing adds , and Surface which of the two
	// it mostly is (water when they tie).
	SurfaceDFt int
	Surface    Surface
	// ClimbDFt is the part of SurfaceDFt that climbing adds; the rest of it is the swim. A line over water and then
	// over a climbable surface pays both and says so.
	ClimbDFt int
	// CrawlDFt is the part of CostDFt that crawling adds.
	CrawlDFt int
	// OverDFt is, for a mover with Speeds, how far the line goes past the speed of the surface of its worst square (a step on
	// the floor after the swim is held to the walking speed); 0 when every step fits. LeftAfterDFt is what the mover has left at
	// the speed of the surface it ends on. Both are 0 without Speeds, where the caller compares CostDFt with its own left.
	OverDFt, LeftAfterDFt int
	// SqueezeDFt is the part of CostDFt that squeezing adds.
	SqueezeDFt int
	// Squeezed says the mover ends squeezed.
	Squeezed bool
}

// Move is the cost of a straight move from one square to another: the
// distance between the centers, exact to the nearest tenth of a foot, plus
// 5 ft for each square the line enters that is difficult terrain or holds a
// creature (the SRD counts another creature's space as difficult terrain,
// hostile or not; one named by Occupant.Once costs once in the walk, on the first of its squares). A flier pays no extra for the ground's difficult terrain; it
// pays for the areas that fill the air (ZoneAir, Web).
//
// The move is blocked by a wall, a square of three-quarters cover, a squeeze
// between two of them, a locked, barred or secret door, a hostile creature the mover cannot pass (it can only
// when the two are two sizes apart, or with ThroughLarger when the other is larger), and by ending in a square another
// creature holds (a Tiny creature may share a square with another Tiny one).
//
// A mover of Side above 1 takes its stored square along the line, and these
// rules judge the squares its space newly enters at each step: any of them
// solid blocks, and the step costs 5 ft more once when any of them is
// difficult or occupied. A corner step needs no squeeze rule of
// its own, since the space enters both squares beside its leading corner. Its whole final
// space must end clear of solid squares and of creatures it may not share
// with.
//
// A mover that Squeezes takes a step, or ends, squeezed where its space has a
// solid square and a block one square smaller inside it has none, reached
// from such a block of the step before. It then holds every other square of its
// space, a step that ends so costs 5 ft more, and only terrain makes it
// squeeze: a creature on a square it takes is judged as for a whole space. A
// space with a square off the grid is never squeezed into, nor is a two by two
// space with only two squares free of solid ground that touch at a corner, so
// no run of moves takes such a mover between the two walls of a corner; one
// that already stands so walks out from either square.
// A closed door is a wall to such a step when that leaves a way to make it: it
// stays shut and is not held. The doors that every way needs open, or all of
// them when any would do. A bigger mover that does not squeeze opens every
// closed door of the space it takes.
// When no block will do, By is a locked door that closes one it could reach,
// else what the first solid square is, a lock only when nothing else is solid.
func (t Terrain) Move(from, to Square, occ Occupants, m Mover) Move {
	return t.walk(from, to, occ, m, false)
}

// Jump is the cost of a long jump between two squares: the length of the line,
// with no extra for difficult terrain or creatures on the way (the jumper
// clears them). It cannot cross a wall or a square of three-quarters cover,
// nor a door that is not open (a jumper cannot open one on the way), and it
// cannot end in a square another creature holds.
func (t Terrain) Jump(from, to Square, occ Occupants, m Mover) Move {
	m.Squeezes = false
	return t.walk(from, to, occ, m, true)
}

func (t Terrain) walk(from, to Square, occ Occupants, m Mover, clears bool) Move {
	if !t.Grid.Valid() || !t.Grid.Contains(from) || !t.Grid.Contains(to) {
		return Move{Blocked: true, By: StopWall}
	}
	if m.ThroughWalls && m.Side <= 1 {
		t = t.doorsOnly()
	}
	line := Line(from, to)
	length := lengthDFt(from, to)
	res := Move{CostDFt: length, Entered: make([]Square, 0, len(line))}
	way := occ
	if clears {
		way = nil // a jump clears the creatures on the way; where it ends is judged apart
	}
	var paid surfaceCount
	held := m.space(to)
	var by StopReason
	if m.Side <= 1 {
		paid, by = t.walkOne(&res, line, from, way, m, clears)
	} else {
		paid, held, by = t.walkSpace(&res, line, t.pace(from, way, m), clears)
	}
	if by != StopNone {
		return Move{Blocked: true, By: by}
	}
	if by := t.endBlock(held, occ, m); by != StopNone && len(line) > 0 {
		return Move{Blocked: true, By: by}
	}
	res.Squeezed = held.off != 0
	if !clears { // a jump clears what is on the way: no swim, no climb, no crawl
		res.SurfaceDFt, res.Surface = paid.extraDFt(length, len(res.Entered))
		_, res.ClimbDFt = paid.parts(length, len(res.Entered))
		res.CrawlDFt = crawlDFt(length, m)
		res.CostDFt += res.SurfaceDFt + res.CrawlDFt
	}
	res.LeftAfterDFt = max(res.LeftAfterDFt, 0)
	return res
}

// walkOne takes a one-square mover along the line, adding to res, and returns
// the surfaces it paid for and what blocks the move, or StopNone. It does
// without a pace, which a move of every square of Reach cannot afford.
func (t Terrain) walkOne(res *Move, line []Step, from Square, way Occupants, m Mover, clears bool) (surfaceCount, StopReason) {
	var paid surfaceCount
	var met []uint16
	lc := lineCost{from: from}
	for _, s := range line {
		occupied, by := t.oneStep(s, way, m)
		if by != StopNone {
			return paid, by
		}
		res.Entered = append(res.Entered, s.Square)
		gains := res.Entered[len(res.Entered)-1:]
		if occupied {
			occupied, met = charge(way, gains, met)
		}
		res.Opens = t.opened(res.Opens, gains)
		if clears && len(res.Opens) > 0 {
			return paid, StopWall
		}
		sf := t.unpaidSurface(s.Square, m)
		paid.add(sf)
		if !clears {
			res.charge(&lc, t.extraDFt(gains, occupied, m), sf, t.Surface.Get(s.Square.Col, s.Square.Row), s.Square, m)
		}
	}
	return paid, StopNone
}

// walkSpace is walkOne for a bigger mover; it also gives the space the mover
// holds at the end of the line.
func (t Terrain) walkSpace(res *Move, line []Step, p pace, clears bool) (surfaceCount, Space, StopReason) {
	var paid surfaceCount
	lc := lineCost{from: p.at}
	for _, s := range line {
		tr := p.tread(s)
		if tr.by != StopNone {
			return paid, p.held, tr.by
		}
		if !clears {
			res.Opens = tr.opens
		} else if len(t.opened(nil, tr.entered)) > 0 {
			return paid, p.held, StopWall // a jumper opens no door
		}
		p.take(tr)
		res.Entered = append(res.Entered, tr.Square)
		if tr.footing.squeezed {
			res.SqueezeDFt += DFtPerSquare
		}
		sf := t.unpaidUnder(tr, p.m)
		paid.add(sf)
		if !clears {
			res.charge(&lc, t.treadExtraDFt(tr, p.m), sf, t.surfaceUnder(tr), tr.Square, p.m)
		}
	}
	return paid, p.held, StopNone
}

// charge adds to the move what a step to the stored square at costs on top of
// the line, over the surface sf it pays for and on the surface under.
func (r *Move) charge(lc *lineCost, extra int, sf, under Surface, at Square, m Mover) {
	r.CostDFt += extra
	if m.Speeds != nil {
		r.OverDFt = max(r.OverDFt, m.Speeds.over(lc.add(extra, sf, at, m), under))
		r.LeftAfterDFt = m.Speeds.LeftAt(under) - lc.floor
	}
}

// lineCost is the cost of a straight move up to each step, as it grows along the line: the length to the center of the stored
// square, the extras of the steps (difficult terrain, creatures, squeezing), the swim's and the climb's share, and the crawl. Move and MoveUntil
// both count with it, so what is planned and what really happens cannot differ. The cost never goes down along the line.
type lineCost struct {
	from   Square
	extras int
	paid   surfaceCount
	floor  int // the cost up to the last square entered
	n      int
}

// enter counts the next step of the line and returns the cost of the move up to it.
func (l *lineCost) enter(t Terrain, tr *tread, m Mover) int {
	return l.add(t.treadExtraDFt(tr, m), t.unpaidUnder(tr, m), tr.after.At, m)
}

// add counts one step, to the stored square at, with what it costs on top of
// the line and the surface it pays for.
func (l *lineCost) add(extra int, sf Surface, at Square, m Mover) int {
	l.extras += extra
	l.paid.add(sf)
	l.n++
	length := lengthDFt(l.from, at)
	surface, _ := l.paid.extraDFt(length, l.n)
	l.floor = max(l.floor, length+l.extras+surface+crawlDFt(length, m))
	return l.floor
}

// surfaceCount counts the squares (or, for a move, the steps) that make the mover swim or climb without the speed for it.
type surfaceCount struct{ water, climb int }

func (c *surfaceCount) add(sf Surface) {
	switch sf {
	case SurfaceWater:
		c.water++
	case SurfaceClimb:
		c.climb++
	}
}

// extraDFt is the extra cost of swimming and climbing for a line of length that enters n squares, 1 extra foot per
// foot (SRD 5.1): the length times the share of the squares entered that are swum or climbed, and the surface that
// is most of it. A line over water from end to end costs twice its length.
func (c surfaceCount) extraDFt(length, n int) (int, Surface) {
	water, climb := c.parts(length, n)
	switch {
	case water == 0 && climb == 0:
		return 0, SurfaceFloor
	case water >= climb:
		return water + climb, SurfaceWater
	}
	return water + climb, SurfaceClimb
}

// parts is the extra of swimming and of climbing apart, as extraDFt adds them.
func (c surfaceCount) parts(length, n int) (water, climb int) {
	if n <= 0 {
		return 0, 0
	}
	return (length*c.water + n/2) / n, (length*c.climb + n/2) / n
}

// crawlDFt is the extra a crawling mover pays: 1 foot per foot of the line.
func crawlDFt(length int, m Mover) int {
	if m.Crawls && !m.Flier {
		return length
	}
	return 0
}

// unpaidSurface is the surface of a square when it makes the mover swim or climb at the SRD's extra cost: water
// for a mover with no swimming speed, a climbed surface for one with no climbing speed, never for a flier.
func (t Terrain) unpaidSurface(sq Square, m Mover) Surface {
	if m.Flier || t.Surface == nil {
		return SurfaceFloor
	}
	switch sf := t.Surface.Get(sq.Col, sq.Row); {
	case sf == SurfaceWater && !m.Swims, sf == SurfaceClimb && !m.Climbs:
		return sf
	}
	return SurfaceFloor
}

// blockedBy is why a square that blocks movement stops a move: a locked door
// on open ground says so, anything else is a wall.
func (t Terrain) blockedBy(sq Square) StopReason {
	if t.door(sq) == DoorLocked && !t.solidGround(sq) {
		return StopLocked
	}
	if t.NoPass.Has(sq) && !t.Walls.Has(sq) {
		return StopNoPass
	}
	return StopWall
}

// DifficultFor says whether the square is difficult terrain for the mover: what fills the air is, for everyone; the
// ground's is not for a flier, and of it the map's own is not for a mover that ignores it, but a spell's area is.
func (t Terrain) DifficultFor(sq Square, m Mover) bool {
	return t.ZoneAir.Has(sq) || (!m.Flier && ((!m.IgnoresMapDifficult && t.Difficult.Has(sq)) || t.ZoneDifficult.Has(sq)))
}

// extraDFt is what a step costs on top of the line: 5 ft when a square it newly enters is difficult terrain
// (DifficultFor) or the step meets a creature, once even if several things count as it (SRD): rubble and a creature
// standing on it.
func (t Terrain) extraDFt(entered []Square, occupied bool, m Mover) int {
	if occupied || slices.ContainsFunc(entered, func(sq Square) bool { return t.DifficultFor(sq, m) }) {
		return DFtPerSquare
	}
	return 0
}

// StopReason says why a move was blocked or ended early.
type StopReason string

// The reasons a move ends early.
const (
	// StopNone: the mover reached the destination.
	StopNone StopReason = ""
	// StopWall: the next square is a wall, a square of three-quarters cover or
	// a squeeze between two of them.
	StopWall StopReason = "wall"
	// StopNoPass: the next square is marked "can't pass" (and is not a wall).
	StopNoPass StopReason = "no_pass"
	// StopLocked: the next square is a locked door (RN-26).
	StopLocked StopReason = "locked"
	// StopMarked: the mover entered a square of the stop set (a trap's area)
	// and stops there.
	StopMarked StopReason = "marked"
	// StopOccupied: a creature is in the way and cannot be passed, or the mover
	// cannot end in the square one holds, so it stops before.
	StopOccupied StopReason = "occupied"
	// StopMovement: the next square would cost more than the movement left. The
	// player planned the move on what the character sees, so the server stops
	// the mover here instead of refusing, which would tell what is hidden.
	StopMovement StopReason = "movement"
)

// Stopped is where a move really ended.
type Stopped struct {
	// Reached is the last square the mover really got to and ends in: the
	// start when it could not take a single step.
	Reached Square
	// CostDFt is what the move really cost up to Reached, in tenths of a foot,
	// and never more than the movement left.
	CostDFt int
	// Reason is why it ended before the destination, or StopNone.
	Reason StopReason
	// Entered are the squares it really entered up to Reached, Reached last: for a bigger mover, its stored square at each
	// step.
	Entered []Square
	// Marked says the mover entered a square of the stop set (a trap's area)
	// and MarkedAt is the first one: the trap fires there, even when the mover
	// cannot end its move in that square (a creature stands in it) and so
	// Reached is an earlier square.
	Marked   bool
	MarkedAt Square
	// Opens are the closed doors the mover really entered (up to Reached), in
	// order, and for a bigger mover those that every way of making a step
	// needed: the move opens them (RN-26).
	Opens []Square
	// LockedAt is the locked door that stopped the move, when Reason is
	// StopLocked: the square the step right after Reached would enter.
	LockedAt Square
}

// MoveUntil is the move as it really happens when the mover may not know all
// that is on the way (the fog of war, and a trap's area). The player
// plans the move with what the character sees (Move on what it sees), and the
// server runs the plan here with what is really there: the move follows the
// line and ends
//
//   - before the first wall, square of three-quarters cover, squeeze, barred or
//     secret door, and before a locked door (StopLocked: the mover walked up to
//     it and could not open it);
//   - before a hostile creature it cannot pass;
//   - before the first square it cannot afford with the movement left (left,
//     in tenths of a foot; pass math.MaxInt for no limit, as for the master),
//     because hidden rubble may have made the real move dearer than the plan;
//   - at the first square of stopAt, which it enters (the trap fires there);
//   - on the last square it may end in, when the destination (or a stopAt
//     square) holds a creature it may not share the square with. Marked and
//     MarkedAt still say the trap square was entered, so the trap fires.
//
// The cost is from the start to the center of Reached plus 5 ft for each
// square of difficult terrain (for a flier, only one of ZoneAir) or holding a creature it
// entered, once per square (a creature named by Occupant.Once once in all). It never goes down along the line, so what the
// mover can afford is a stretch from the start. A start or a destination
// outside the grid gives a move that never leaves the start.
//
// For a mover of Side above 1 (see Move), Reached and Entered are stored
// squares, MarkedAt and LockedAt the square of its space that hit the trap or
// the door (a trap fires for any square the space newly enters, squeezed or
// not), and it backs up to the last place it may end in: with its whole space,
// or, for one that Squeezes, squeezed where the terrain lets it stand only so.
func (t Terrain) MoveUntil(from, to Square, occ Occupants, m Mover, stopAt Set, left int) Stopped {
	if !t.Grid.Valid() || !t.Grid.Contains(from) || !t.Grid.Contains(to) {
		return Stopped{Reached: from, Reason: StopWall}
	}
	if m.ThroughWalls && m.Side <= 1 {
		t = t.doorsOnly()
	}
	line := Line(from, to)
	u := untilWalk{
		t: t, to: to, occ: occ, m: m, stopAt: stopAt, left: left,
		res:     Stopped{Reached: from},
		cost:    lineCost{from: from},
		pace:    t.pace(from, occ, m),
		entered: make([]Square, 0, len(line)),
		trail:   make([]footprint, 0, len(line)),
	}
	for _, s := range line {
		if u.step(s) {
			break
		}
	}
	u.backUp()
	return u.result()
}

// untilWalk is one MoveUntil on its way along the line.
type untilWalk struct {
	t       Terrain
	to      Square
	occ     Occupants
	m       Mover
	stopAt  Set
	left    int
	res     Stopped
	entered []Square
	trail   []footprint // one for each entered square
	reason  StopReason
	cost    lineCost // what the steps taken so far cost
	pace    pace
}

// footprint is what one step taken leaves behind, in case the move ends there.
type footprint struct {
	cost  int      // the cost of the move up to the step
	opens []Square // the doors opened up to the step
	held  Space    // the space the mover holds after it
}

// step takes one step along the line, or stops before it, and says whether
// the move ends there.
func (u *untilWalk) step(s Step) bool {
	tr := u.pace.tread(s)
	if tr.by != StopNone {
		u.reason = tr.by
		if tr.by == StopLocked {
			u.res.LockedAt = tr.hit
		}
		return true
	}
	next := u.cost
	cost := next.enter(u.t, tr, u.m)
	if !u.affords(cost, tr) {
		u.reason = StopMovement
		return true
	}
	u.cost = next
	u.pace.take(tr)
	u.entered = append(u.entered, s.Square)
	u.trail = append(u.trail, footprint{cost: cost, opens: tr.opens, held: tr.after})
	return u.mark(tr.stride)
}

// affords says whether the movement left, and the speeds, pay for the cost of
// the move up to the step.
func (u *untilWalk) affords(cost int, tr *tread) bool {
	return cost <= u.left && (u.m.Speeds == nil || u.m.Speeds.over(cost, u.t.surfaceUnder(tr)) == 0)
}

// mark stops the move on the first step that enters a square of the stop set
// (the trap fires there); on the destination the move simply ends.
func (u *untilWalk) mark(st stride) bool {
	if u.res.Marked || u.stopAt == nil {
		return false
	}
	i := slices.IndexFunc(st.entered, u.stopAt.Has)
	if i < 0 {
		return false
	}
	u.res.Marked, u.res.MarkedAt = true, st.entered[i]
	if st.Square != u.to {
		u.reason = StopMarked
	}
	return true
}

// backUp takes the mover back to the last square it may end in: it never
// ends in a square it may not share, nor with part of its space in a solid one
// unless it squeezed its way there.
func (u *untilWalk) backUp() {
	for n := len(u.entered); n > 0; n = len(u.entered) {
		by := u.t.endBlock(u.trail[n-1].held, u.occ, u.m)
		if by == StopNone {
			return
		}
		u.entered, u.trail = u.entered[:n-1], u.trail[:n-1]
		if !u.res.Marked && u.reason != StopLocked { // the lock is the better answer
			u.reason = by
		}
	}
}

// result is where the move ended, what it cost and the doors it opened.
func (u *untilWalk) result() Stopped {
	res := u.res
	if res.Marked && u.reason == StopNone {
		u.reason = StopMarked // the destination is in the area too
	}
	if n := len(u.entered); n > 0 {
		res.Reached = u.entered[n-1]
		res.CostDFt = u.trail[n-1].cost
		if opened := u.trail[n-1].opens; len(opened) > 0 {
			res.Opens = opened
		}
	}
	res.Reason = u.reason
	res.Entered = u.entered
	return res
}

// Reachable is a square a mover can get to in one straight move, and what the
// move costs.
type Reachable struct {
	Square  Square
	CostDFt int
	// SurfaceDFt is the part of the cost that swimming or climbing adds, and Surface which it is (see Move).
	SurfaceDFt int
	Surface    Surface
	// ClimbDFt is the part of SurfaceDFt that climbing adds (see Move).
	ClimbDFt int
	// CrawlDFt is the part that crawling adds.
	CrawlDFt int
	// SqueezeDFt is the part that squeezing adds.
	SqueezeDFt int
	// Squeezed says the mover ends squeezed there.
	Squeezed bool
	// LeftAfterDFt is what the mover has left at the speed of the surface the square is on, when its Speeds are set (see Move).
	LeftAfterDFt int
}

// Reach is every square the mover can get to from one square with movement
// left tenths of a foot, in one straight move: a circle, shrunk by
// difficult terrain and creatures on the way, and cut by walls, columns and
// hostile creatures. The start is not in the list, and neither is a square
// the mover may not end in. The list is in reading order (row by row), so it
// is the same every time.
func (t Terrain) Reach(from Square, left int, occ Occupants, m Mover) []Reachable {
	return t.Judged(from, left, occ, m, nil)
}

// Judged is Reach that also gives refused, when not nil, every other square within left of the start with the move to
// it as judged here, in the same order, so that nobody judges it again.
func (t Terrain) Judged(from Square, left int, occ Occupants, m Mover, refused func(Square, Move)) []Reachable {
	if !t.Surface.painted() {
		t.Surface = nil // nothing to tally at each step
	}
	if left <= 0 || !t.Grid.Valid() || !t.Grid.Contains(from) {
		return nil
	}
	// The cost is never below the length, so no square further than the
	// movement left is worth a line.
	radius := left/DFtPerSquare + 1
	var out []Reachable
	for row := max(from.Row-radius, 0); row <= min(from.Row+radius, t.Grid.Rows-1); row++ {
		for col := max(from.Col-radius, 0); col <= min(from.Col+radius, t.Grid.Columns-1); col++ {
			sq := Square{col, row}
			if sq == from || lengthDFt(from, sq) > left {
				continue
			}
			if mv := t.Move(from, sq, occ, m); !mv.Blocked && mv.CostDFt <= left && mv.OverDFt == 0 {
				out = append(out, Reachable{Square: sq, CostDFt: mv.CostDFt, SurfaceDFt: mv.SurfaceDFt, Surface: mv.Surface, ClimbDFt: mv.ClimbDFt, CrawlDFt: mv.CrawlDFt, SqueezeDFt: mv.SqueezeDFt, Squeezed: mv.Squeezed, LeftAfterDFt: mv.LeftAfterDFt})
			} else if refused != nil {
				refused(sq, mv)
			}
		}
	}
	return out
}

// RangeSquares is the distance between two squares for an attack or a spell:
// the straight distance between the centers, counted in squares and rounded
// down. A diagonal neighbor is 1 square away, so a reach of 5 ft works on all
// eight sides; 4 squares diagonally is 5 squares. Only movement uses the exact
// line.
func RangeSquares(from, to Square) int {
	dc, dr := to.Col-from.Col, to.Row-from.Row
	n := dc*dc + dr*dr
	r := int(math.Sqrt(float64(n)))
	// Sqrt of a float is exact for the sizes of a grid, but settle the
	// boundary with integers anyway.
	for r*r > n {
		r--
	}
	for (r+1)*(r+1) <= n {
		r++
	}
	return r
}

// RangeFt is RangeSquares in feet: what an attack's reach or a spell's range
// is compared with.
func RangeFt(from, to Square) int {
	return RangeSquares(from, to) * FeetPerSquare
}
