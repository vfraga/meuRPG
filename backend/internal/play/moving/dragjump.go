package moving

import (
	"cmp"
	"math"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// squareBehind is the square before the last one of the line from from to to: from itself for a line of one square.
func squareBehind(from, to grid.Square) grid.Square {
	if line := grid.Line(from, to); len(line) > 1 {
		return line[len(line)-2].Square
	}
	return from
}

// CanLeave says whether a long jump from from to to may leave the creature it drags on sq: a creature can stand there, and
// sq is the square behind the landing or a step from the landing reaches it.
func CanLeave(t grid.Terrain, from, to, sq grid.Square, mover grid.Mover) bool {
	return sq != to && t.Standable(sq) && (sq == squareBehind(from, to) || !t.Move(to, sq, grid.OccupantMap{}, mover).Blocked)
}

// JumpDragSquare is the square a creature dragged by a long jump from from to to ends on: the one behind the landing, else
// another one touching the landing, dry before water, then nearest to where the jump began, then in reading order. free says
// whether no creature holds a square, as far as the viewer knows. It reports false when there is none.
func JumpDragSquare(t grid.Terrain, from, to grid.Square, mover grid.Mover, free func(grid.Square) bool) (grid.Square, bool) {
	fits := func(sq grid.Square) bool { return CanLeave(t, from, to, sq, mover) && free(sq) }
	wet := func(sq grid.Square) bool { return t.Surface.Get(sq.Col, sq.Row) == grid.SurfaceWater }
	if behind := squareBehind(from, to); fits(behind) && !wet(behind) {
		return behind, true
	}
	var dry, water []grid.Square
	for dc := -1; dc <= 1; dc++ {
		for dr := -1; dr <= 1; dr++ {
			switch sq := (grid.Square{Col: to.Col + dc, Row: to.Row + dr}); {
			case !fits(sq):
			case wet(sq):
				water = append(water, sq)
			default:
				dry = append(dry, sq)
			}
		}
	}
	for _, found := range [][]grid.Square{dry, water} {
		if len(found) > 0 {
			return slices.MinFunc(found, grid.NearerTo(from)), true
		}
	}
	return grid.Square{}, false
}

// Drag is a grappler's move with the creature it holds (SRD 5.1, "Moving a Grappled Creature"). Between two creatures of
// one square the dragged one takes DragSquare or JumpDragSquare. With a bigger one it ends beside the grappler's new space,
// apart from it, where its whole space can be stood in, else where it can squeeze.
type Drag struct {
	// Plan is the terrain the square is chosen on, what the mover's caller knows; Real is the one there is.
	Plan, Real grid.Terrain
	// From and To are the grappler's stored squares.
	From, To grid.Square
	// Mover is the grappler, its Side the side of its space.
	Mover grid.Mover
	// At is the stored square of the dragged creature and Side the side of its space.
	At   grid.Square
	Side int
	// PassesWalls says the walk goes through walls, as the master's free walk does (grid.Mover.ThroughWalls).
	PassesWalls bool
}

// DragOf is the drag of the grappler's space by of the creature held, planned on t; the caller sets To, and Real where it
// is not t.
func DragOf(t grid.Terrain, by, held grid.Space, mover grid.Mover) Drag {
	mover.Side = by.Side
	return Drag{Plan: t, Real: t, From: by.At, Mover: mover, At: held.At, Side: held.Side}
}

// Place is Walk or Jump.
func (d Drag) Place(walking bool, free func(grid.Square) bool) (grid.Square, bool) {
	if walking {
		return d.Walk(free)
	}
	return d.Jump(free)
}

// Say is SayDragged with where this drag ends for each square.
func (d Drag) Say(out *playv1.GetMoveOptionsResponse, walking bool, free func(grid.Square) bool) {
	SayDragged(out, func(to grid.Square) (grid.Square, bool) {
		d.To = to
		return d.Place(walking, free)
	})
}

func (d Drag) single() bool { return d.Mover.Side <= 1 && d.Side <= 1 }

func (d Drag) grappler() grid.Space { return grid.Space{At: d.To, Side: max(d.Mover.Side, 1)} }

// Walk is the stored square the creature dragged by a walk ends on, free saying whether no creature keeps it from a
// square, as far as the viewer knows. It reports false when there is no room. A bigger pair's creature ends on the side the
// grappler came from, in the place nearest to right behind it.
func (d Drag) Walk(free func(grid.Square) bool) (grid.Square, bool) {
	if d.single() {
		sq := DragSquare(d.Real, d.From, d.To, d.Mover)
		return sq, free(sq)
	}
	d.Plan = d.opened(d.Plan)
	ideal, back := d.behind()
	behind := func(sq grid.Square) bool { return !d.cameFrom(sq, back) }
	whole, smaller := d.beside(free)
	found := firstOf(slices.DeleteFunc(whole, behind), slices.DeleteFunc(smaller, behind))
	if len(found) == 0 {
		return grid.Square{}, false
	}
	return slices.MinFunc(found, grid.NearerTo(ideal)), true
}

// Jump is Walk for a long jump: right behind the landing when that is dry, else any place beside it, dry before water, then
// nearest to where the jump began, then in reading order.
func (d Drag) Jump(free func(grid.Square) bool) (grid.Square, bool) {
	if d.single() {
		return JumpDragSquare(d.Plan, d.From, d.To, d.Mover, free)
	}
	ideal, _ := d.behind()
	found := firstOf(d.beside(free))
	wet := func(sq grid.Square) bool {
		on := grid.Space{At: sq, Side: d.Side}.Squares()
		return grid.SurfaceOn(on, func(at grid.Square) grid.Surface { return d.Plan.Surface.Get(at.Col, at.Row) }) == grid.SurfaceWater
	}
	if slices.Contains(found, ideal) && !wet(ideal) {
		return ideal, true
	}
	nearest := func(sq grid.Square) grid.Square { return grid.Space{At: sq, Side: d.Side}.Nearest(d.From) }
	order := func(a, b grid.Square) int {
		return cmp.Or(cmp.Compare(boolRank(wet(a)), boolRank(wet(b))), cmp.Compare(squaredDistance(d.From, nearest(a)), squaredDistance(d.From, nearest(b))), cmp.Compare(a.Row, b.Row), cmp.Compare(a.Col, b.Col))
	}
	if len(found) == 0 {
		return grid.Square{}, false
	}
	return slices.MinFunc(found, order), true
}

// MayLeave says whether the dragged creature may really end on sq, the one Walk or Jump chose.
func (d Drag) MayLeave(sq grid.Square, walking bool) bool {
	switch {
	case !d.single() && walking:
		return d.reaches(d.opened(d.Real), sq) != grid.RoomNone
	case !d.single():
		return d.reaches(d.Real, sq) != grid.RoomNone
	case walking:
		return true
	}
	return CanLeave(d.Real, d.From, d.To, sq, d.Mover)
}

// opened is t with the closed doors the grappler's walk from From to To opens read as open.
func (d Drag) opened(t grid.Terrain) grid.Terrain {
	walker := d.Mover
	walker.ThroughWalls = d.PassesWalls
	return t.WithOpened(t.Move(d.From, d.To, grid.OccupantMap{}, walker).Opens)
}

func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

func squaredDistance(a, b grid.Square) int {
	return (a.Col-b.Col)*(a.Col-b.Col) + (a.Row-b.Row)*(a.Row-b.Row)
}

// behind is the place right behind the grappler's new space, against its last step, and that step. Across the step the
// creature keeps to where it was, as far as it still touches the grappler.
func (d Drag) behind() (ideal, step grid.Square) {
	before := squareBehind(d.From, d.To)
	step = grid.Square{Col: d.To.Col - before.Col, Row: d.To.Row - before.Row}
	side := d.grappler().Side
	axis := func(to, dir, own int) int {
		switch {
		case dir > 0:
			return to - d.Side
		case dir < 0:
			return to + side
		}
		return min(max(own, to-d.Side+1), to+side-1)
	}
	return grid.Square{Col: axis(d.To.Col, step.Col, d.At.Col), Row: axis(d.To.Row, step.Row, d.At.Row)}, step
}

// cameFrom says whether the creature on sq is wholly behind the grappler's new space on an axis of its last step.
func (d Drag) cameFrom(sq, step grid.Square) bool {
	past := func(at, to, dir int) bool {
		return (dir > 0 && at+d.Side <= to) || (dir < 0 && at >= to+d.grappler().Side)
	}
	return past(sq.Col, d.To.Col, step.Col) || past(sq.Row, d.To.Row, step.Row)
}

// beside are the stored squares around the grappler's new space where the dragged creature can be left, in reading order:
// the ones for its whole space, and the ones it would squeeze into.
func (d Drag) beside(free func(grid.Square) bool) (whole, smaller []grid.Square) {
	side := d.grappler().Side
	for row := d.To.Row - d.Side; row <= d.To.Row+side; row++ {
		for col := d.To.Col - d.Side; col <= d.To.Col+side; col++ {
			switch sq := (grid.Square{Col: col, Row: row}); {
			case !free(sq):
			case d.reaches(d.Plan, sq) == grid.RoomFree:
				whole = append(whole, sq)
			case d.reaches(d.Plan, sq) == grid.RoomSqueezed:
				smaller = append(smaller, sq)
			}
		}
	}
	return whole, smaller
}

// reaches says the room the dragged creature has on sq on t, apart from the grappler's new space, with a step from a
// square of that space to one of those it would hold: RoomNone when it cannot be left there.
func (d Drag) reaches(t grid.Terrain, sq grid.Square) grid.Room {
	held, room := t.Stand(grid.Space{At: sq, Side: d.Side})
	by := d.grappler()
	if room == grid.RoomNone || held.Overlaps(by) {
		return grid.RoomNone
	}
	step := d.Mover
	step.Side = 1
	if !grid.AnyPair(t.Held(by), held, func(from, to grid.Square) bool {
		return max(from.Col-to.Col, to.Col-from.Col, from.Row-to.Row, to.Row-from.Row) == 1 && !t.Move(from, to, grid.OccupantMap{}, step).Blocked
	}) {
		return grid.RoomNone
	}
	return room
}

// SayDragged fills where the dragged creature ends for each square of a move's options, as place works it out, and refuses
// the squares that have no room for it.
func SayDragged(out *playv1.GetMoveOptionsResponse, place func(to grid.Square) (grid.Square, bool)) {
	reachable := out.Reachable[:0]
	for _, r := range out.Reachable {
		sq, ok := place(grid.Square{Col: int(r.Col), Row: int(r.Row)})
		if !ok {
			out.Refused = append(out.Refused, &playv1.RefusedSquare{Col: r.Col, Row: r.Row, Reason: playv1.MoveRefusal_MOVE_REFUSAL_NO_ROOM_TO_DRAG})
			continue
		}
		r.DraggedTo = &playv1.DraggedSquare{Col: clamp32(sq.Col, 0, math.MaxInt32), Row: clamp32(sq.Row, 0, math.MaxInt32)}
		reachable = append(reachable, r)
	}
	out.Reachable = reachable
}
