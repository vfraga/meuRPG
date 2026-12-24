package grid

import "slices"

// The doors in the way of a bigger creature (RN-26): a door opens, or stops the
// walk, only when the step cannot be made without its square. A door in the wall
// the creature goes by stays shut, and its square is not held.

// doorsOnly is the terrain with nothing on it but its doors.
func (t Terrain) doorsOnly() Terrain { return Terrain{Grid: t.Grid, Doors: t.Doors} }

// shut says whether the square is solid or a closed door that the walk has not opened.
func (p *pace) shut(sq Square) bool { return p.t.solid(sq) || p.closed(sq) }

// closed says whether the square is a closed door that the walk has not opened.
func (p *pace) closed(sq Square) bool {
	return p.t.door(sq) == DoorClosed && !slices.Contains(p.opens, sq)
}

// makeWay finds how a mover that squeezes takes the step, and fills it: with the doors shut, whole or squeezed; else with
// the doors opened that every way of making it needs; else, when any of several doors would do, with all of them opened,
// so that it is as wide as it can be. With no way, the step is refused.
func (p *pace) makeWay(tr *tread) {
	if (!p.squeezed && !slices.ContainsFunc(tr.entered, p.shut)) || p.fits(tr, p.shut) {
		return
	}
	doors := slices.DeleteFunc(tr.after.Squares(), func(sq Square) bool { return p.t.solid(sq) || !p.closed(sq) })
	needed := slices.DeleteFunc(slices.Clone(doors), func(door Square) bool {
		_, _, ok := p.way(tr, func(sq Square) bool { return sq == door || p.t.solid(sq) })
		return ok
	})
	for _, open := range [][]Square{needed, doors} {
		if len(open) > 0 && p.fits(tr, func(sq Square) bool { return p.shut(sq) && !slices.Contains(open, sq) }) {
			tr.opens = append(slices.Clip(p.opens), open...)
			return
		}
	}
	if !p.m.ThroughWalls || !p.throughWalls(tr) {
		p.refuse(tr)
	}
}

// way is how the step can be taken when out says the squares the mover cannot be on: the squares of the new space it then
// leaves out, none for a whole one, and the blocks one square smaller it can be in. ok is false when it cannot: the space
// has to be all on the grid and not pinched, and a block free of those squares reached from a block of the step before.
func (p *pace) way(tr *tread, out func(Square) bool) (off uint16, blocks uint8, ok bool) {
	off = tr.after.offWhere(out)
	if off == 0 {
		return 0, 0, !p.slipsThrough(tr.stride)
	}
	if !p.t.onGrid(tr.after) || tr.after.pinched(off) {
		return off, 0, false
	}
	for i := range blocksPerSpace {
		if b := tr.after.block(i); p.reaches(tr.before, b) && b.offWhere(out) == 0 {
			blocks |= 1 << i
		}
	}
	return off, blocks, blocks != 0
}

// fits takes the step by way, when there is one, and says so.
func (p *pace) fits(tr *tread, out func(Square) bool) bool {
	off, blocks, ok := p.way(tr, out)
	if ok {
		tr.footing = footing{squeezed: off != 0, blocks: blocks}
		tr.hold(tr.after.WithOff(off))
	}
	return ok
}

// hold makes the space the one the step ends with.
func (tr *tread) hold(s Space) {
	tr.after = s
	tr.entered = slices.DeleteFunc(tr.entered, func(sq Square) bool { return !s.Has(sq) })
}

// throughWalls takes the step of a mover that walls do not stop (Mover.ThroughWalls), and says whether it judged it: it
// does not when only doors keep the mover out. Where a smaller block can stand, no door is in its way. Else its whole
// space opens the closed doors, and a door that does not open stops it before it takes its square: one it does not hold
// yet, even when its block already covered it.
func (p *pace) throughWalls(tr *tread) bool {
	if _, _, ok := p.way(tr, p.t.solidGround); ok {
		return false
	}
	stood, room := p.t.stand(tr.after, p.shut)
	if room == RoomNone {
		doors := p.t.doorsOnly()
		for _, sq := range tr.after.Squares() {
			if doors.solid(sq) && !tr.before.Has(sq) {
				tr.hit, tr.by = sq, doors.blockedBy(sq)
				return true
			}
		}
		tr.opens = p.t.openedUnder(p.opens, tr.after)
	}
	tr.footing = p.standing(tr.after)
	tr.hold(stood)
	return true
}

// HeldAlong are the spaces a creature that squeezes holds with its stored square on each of path, the steps of a walk
// from from (LineSquares): as the walk itself holds them, a door it opens included, and as Held says where it cannot go. On
// a zero Terrain, and for one square, they are from's space moved along.
func (t Terrain) HeldAlong(from Space, path []Square) []Space {
	out := make([]Space, 0, len(path))
	if from.side() == 1 || !t.Grid.Valid() {
		for _, at := range path {
			out = append(out, from.MoveTo(at))
		}
		return out
	}
	p := t.pace(from.At, nil, Mover{Side: from.Side, Squeezes: true})
	for _, at := range path {
		tr := p.tread(Step{Square: at})
		if tr.by != StopNone {
			tr.after = p.t.Held(p.m.space(at))
			tr.footing = p.standing(tr.after)
		}
		p.take(tr)
		out = append(out, p.held)
	}
	return out
}
