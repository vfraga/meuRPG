package play

import (
	"context"
	"fmt"
	"math"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/moving"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Moving a grappled creature (SRD 5.1, "Moving a Grappled Creature"): when the grappler
// moves it drags the creature it holds along, and its speed is halved, unless the creature is
// two or more sizes smaller. A walk and a long jump drag; a high jump moves nobody. A move that drags costs twice its length, which is the half
// speed: with 9 m of speed, 4.5 m of path fit. The server works out where the dragged creature
// ends (moving.Drag), and refuses the move when it has no room (NO_ROOM_TO_DRAG). The dragged
// creature spends nothing and provokes nothing: it is moved without its own movement, action or
// reaction.

// draggedBy is the creature a grappler holds, when the hold still holds.
func (s *Service) draggedBy(ctx context.Context, q *playdb.Queries, cs []playdb.Combatant, grappler playdb.Combatant) (playdb.Combatant, bool, error) {
	holds, err := q.ListHolds(ctx, grappler.EncounterID)
	if err != nil {
		return playdb.Combatant{}, false, fmt.Errorf("list the holds: %w", err)
	}
	for _, h := range holds {
		if h.GrapplerID != grappler.ID {
			continue
		}
		if g, ok := combatantByID(cs, h.GrappledID); ok && isGrappled(g) && !g.Defeated && placed(g) {
			return g, true, nil
		}
	}
	return playdb.Combatant{}, false, nil
}

// dragRoom says whether the space a dragged creature would take with its stored square on sq is free: no other creature
// is there, as far as the viewer knows (the whole table for the real move).
func dragRoom(cs []playdb.Combatant, grappler, dragged playdb.Combatant, sq grid.Square, v *combatViewer) bool {
	room := spaceOf(cs, dragged).MoveTo(sq)
	if v != nil {
		cs = coverPool(cs, *v)
	}
	return !slices.ContainsFunc(cs, func(o playdb.Combatant) bool {
		return o.ID != grappler.ID && o.ID != dragged.ID && !samePair(o, dragged) && (!samePair(o, grappler) || spaceOf(cs, grappler).Side <= 1) && !o.Defeated && placed(o) && spaceOf(cs, o).Overlaps(room)
	})
}

// dragRoomError is the refusal of a drag onto a taken square, nil when there is
// room. When every creature on the square is unseen by the viewer it is the walk's
// generic refusal, so the drag does not tell a player that something unseen
// stands there (RN-10).
func dragRoomError(cs []playdb.Combatant, grappler, dragged playdb.Combatant, sq grid.Square, v combatViewer) error {
	if dragRoom(cs, grappler, dragged, sq, nil) {
		return nil
	}
	if dragRoom(cs, grappler, dragged, sq, &v) {
		return errMoveBlocked()
	}
	return errContest(playv1.ContestBlockedReason_CONTEST_BLOCKED_REASON_NO_ROOM_TO_DRAG, "there is no room to leave the creature")
}

// dragTo moves the creature a grappler drags to sq, in the move's
// transaction, and returns it as it stands now. The master's cover mark clears, as for any
// move; the movement, the action and the reaction of the dragged creature stay as they were.
func (s *Service) dragTo(ctx context.Context, c *combatTx, v combatViewer, cs []playdb.Combatant, grappler, dragged playdb.Combatant, sq grid.Square) (playdb.Combatant, error) {
	if err := dragRoomError(cs, grappler, dragged, sq, v); err != nil {
		return dragged, err
	}
	col, row := clamp32(sq.Col, 0, math.MaxInt32), clamp32(sq.Row, 0, math.MaxInt32)
	if err := c.q.SetCombatantPlace(ctx, playdb.SetCombatantPlaceParams{ID: dragged.ID, GridCol: &col, GridRow: &row, CoverMark: "none"}); err != nil {
		return dragged, fmt.Errorf("drag the creature: %w", err)
	}
	if err := carryRider(ctx, c.q, dragged.ID); err != nil {
		return dragged, err
	}
	if err := s.mountPushed(ctx, c, dragged.ID); err != nil { // a mount a grappler drags owes its rider a save (combat_mount_save.go)
		return dragged, err
	}
	dragged.GridCol, dragged.GridRow, dragged.CoverMark = &col, &row, "none"
	now, err := s.standingNow(ctx, c, []playdb.Combatant{dragged})
	if err != nil {
		return dragged, err
	}
	return now[0], nil
}

// dragPlace is where the creature the mover holds ends: chosen on what the mover's caller sees. A square it may not really
// end on is the walk's generic refusal, with no other square chosen (RN-10); dragTo refuses the taken one.
func (s *Service) dragPlace(ctx context.Context, a *moveAttempt) (grid.Square, error) {
	known, err := a.c.sight.knownTerrain(ctx, a.c.tx, a.v)
	if err != nil {
		return grid.Square{}, err
	}
	d := moving.DragOf(planOn(a.v, a.terrain, known), spaceOf(a.cs, a.target), spaceOf(a.cs, a.dragged), moverOf(a.target))
	d.Real, d.To, d.PassesWalls = a.terrain, a.to, a.passesWalls
	sq, ok := d.Place(a.req.walking(), func(sq grid.Square) bool { return dragRoom(a.cs, a.target, a.dragged, sq, &a.v) })
	switch {
	case !ok:
		return sq, errContest(playv1.ContestBlockedReason_CONTEST_BLOCKED_REASON_NO_ROOM_TO_DRAG, "there is no room to leave the creature")
	case !d.MayLeave(sq, a.req.walking()):
		return sq, errMoveBlocked()
	}
	return sq, nil
}

// jumpOptionsWithDrag is moving.JumpOptions for a combatant that may drag the creature it holds: the jumps the movement
// left pays at the drag's cost, each square saying where the dragged creature would end. A jump that would take a rider off
// its mount is offered nowhere. It says whether the drag halves what is left, which holds with a creature the caller does
// not see too.
func (s *Service) jumpOptionsWithDrag(ctx context.Context, plan grid.Terrain, cs []playdb.Combatant, who playdb.Combatant, mover grid.Mover, v combatViewer) (*playv1.GetMoveOptionsResponse, bool, error) {
	dragged, dragging, err := s.draggedBy(ctx, s.queries, cs, who)
	if err != nil {
		return nil, false, err
	}
	halves, div := dragging && combat.DragHalvesSpeed(who.Size, dragged.Size), 1
	if halves {
		div = slowedFoot
	}
	from := squareOfCombatant(who)
	out := moving.JumpOptions(plan, bodyOf(who), from, mover, occupantsFor(cs, who, v), div)
	if !dragging || !v.sees(dragged) {
		return out, halves, nil // the halving holds, but what it drags is not theirs to know
	}
	out.DraggingCombatantId, out.DraggingHalved = dragged.ID, halves
	if mount := ridingOn(cs, dragged); mount != nil && v.sees(*mount) {
		out.Reachable = nil
		return out, halves, nil
	}
	free := func(sq grid.Square) bool { return dragRoom(cs, who, dragged, sq, &v) }
	moving.DragOf(plan, spaceOf(cs, who), spaceOf(cs, dragged), mover).Say(out, false, free)
	return out, halves, nil
}

// moveOptionsWithDrag is moving.Options for a combatant that may drag the creature it holds: the
// movement left is the path that fits at half speed, and each square says where the dragged
// creature would end (a square with no room for it is refused). A combatant that drags nobody
// gets moving.Options as it is.
func (s *Service) moveOptionsWithDrag(ctx context.Context, plan grid.Terrain, cs []playdb.Combatant, o moverOption, mover grid.Mover, v combatViewer) (*playv1.GetMoveOptionsResponse, bool, error) {
	who, sp := o.who, o.speeds()
	occ := occupantsFor(cs, who, v)
	dragged, dragging, err := s.draggedBy(ctx, s.queries, cs, who)
	// moving.Options reads the movement left: the path that fits is what is left divided by what the move multiplies the
	// cost by, which a drag at half speed doubles. (A crawl is in the cost itself, grid.Mover.Crawls.)
	halves, div := err == nil && dragging && combat.DragHalvesSpeed(who.Size, dragged.Size), 1
	if halves {
		div = slowedFoot
	}
	from := squareOfCombatant(who)
	out := moving.Options(plan, from, mover, sp, occ, div)
	if err != nil || !dragging || !v.sees(dragged) {
		return out, halves, err // the halving holds, but what it drags is not theirs to know
	}
	out.DraggingCombatantId, out.DraggingHalved = dragged.ID, halves
	free := func(sq grid.Square) bool { return dragRoom(cs, who, dragged, sq, &v) }
	moving.DragOf(plan, spaceOf(cs, who), spaceOf(cs, dragged), mover).Say(out, true, free)
	return out, halves, nil
}
