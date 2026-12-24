package play

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/moving"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/space"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// placement picks the squares of the combatants that come to a map without one (moving.Placement).
type placement = moving.Placement

// newPlacement is the placement over cs: the spaces they take, and among them the player's characters'. center is the
// middle of the fight: the battle point when the combat came from one on this very map, else nil.
func newPlacement(terrain grid.Terrain, cs []playdb.Combatant, center *grid.Square) *placement {
	var occupied, party []grid.Space
	for _, c := range cs {
		if !placed(c) {
			continue
		}
		sp := spaceOf(cs, c)
		occupied = append(occupied, sp)
		if c.Kind == kindPlayer {
			party = append(party, sp)
		}
	}
	return moving.NewPlacement(terrain, occupied, party, center)
}

// roomAt says whether the whole space of who is free with its stored square on at: on the map, no square of it
// that cannot be stood on and no other standing creature of cs it may not share a square with.
func roomAt(t grid.Terrain, cs []playdb.Combatant, who playdb.Combatant, at grid.Square) bool {
	room, _ := t.RoomFor(spreadOf(cs, who, true).MoveTo(at), space.Occupants(bodiesAround(cs, who)), moverOf(who))
	return room == grid.RoomFree
}

// bodiesAround are the other standing creatures of cs on the map, as who finds them: a mount and its rider are one.
// gone are the ones that leave with it (what it drags).
func bodiesAround(cs []playdb.Combatant, who playdb.Combatant, gone ...playdb.Combatant) []space.Body {
	var out []space.Body
	for _, o := range cs {
		leaves := slices.ContainsFunc(gone, func(g playdb.Combatant) bool { return o.ID == g.ID || samePair(o, g) })
		if o.ID != who.ID && !samePair(o, who) && !leaves && !o.Defeated && placed(o) {
			out = append(out, space.Body{ID: o.ID, Space: spaceOf(cs, o), Size: sizeToGrid[sizeKey(o.Size)], Hostile: o.Side != who.Side})
		}
	}
	return out
}

// mustHaveRoom refuses the master a square where the space of the one moved passes the edge of the map, has no block
// one size smaller free of walls, or covers, on a square that is no wall, a creature it may not share with. One that
// stays where it stands is never refused.
func (a *moveAttempt) mustHaveRoom() error {
	if placed(a.target) && (grid.Square{Col: int(a.col), Row: int(a.row)}) == squareOfCombatant(a.target) {
		return nil
	}
	s := spreadOf(a.cs, a.target, true).MoveTo(grid.Square{Col: int(a.col), Row: int(a.row)})
	side := func(b *playv1.EncounterBlocked) { b.SpaceSquares = spaceSquares(a.target.Size) }
	bodies := a.roomBodies()
	switch space.ForMaster(a.terrain, s, bodies, moverOf(a.target)) {
	case space.OffMap:
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_SPACE_OFF_MAP, "the creature would pass the edge of the map", side)
	case space.Wall:
		return errWall(side) // nobody stands in a wall, and a creature in one is seen by no player
	case space.Taken:
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_SQUARE_OCCUPIED, "another combatant is on that square", side, func(b *playv1.EncounterBlocked) {
			if s.Side > 1 { // the master alone comes here
				b.CombatantIds = space.Standing(s, bodies)
			}
		})
	}
	return nil
}

// roomBodies are the creatures that may keep the one moved out of a square: not the one the move drags away with it.
func (a *moveAttempt) roomBodies() []space.Body {
	var dragged []playdb.Combatant
	if a.dragging && a.req.carries() && placed(a.target) { // as dragAlong moves it
		dragged = []playdb.Combatant{a.dragged}
	}
	return bodiesAround(a.cs, a.target, dragged...)
}

// placementFor reads what the placement needs in the transaction: the terrain, the
// battle point the combat came from, and who stands where in cs.
func (s *Service) placementFor(ctx context.Context, c *combatTx, cs []playdb.Combatant) (*placement, error) {
	terrain, err := s.terrainOf(ctx, c.tx, c.session.CampaignID, c.enc)
	if err != nil {
		return nil, err
	}
	var center *grid.Square
	if c.enc.MapPointID != nil && c.enc.MapID != nil {
		point, err := s.maps.BattlePoint(ctx, c.tx, c.session.CampaignID, *c.enc.MapPointID)
		switch {
		case connect.CodeOf(err) == connect.CodeNotFound: // the master took the point away: the middle of the map
		case err != nil:
			return nil, fmt.Errorf("read the battle point: %w", err)
		case point.MapID == *c.enc.MapID: // a fight on another map is not where the point is
			col, row := squareOf(link.Grid{Columns: int32(terrain.Grid.Columns), Rows: int32(terrain.Grid.Rows)}, point.XBP, point.YBP) //nolint:gosec // a grid is at most 200 by 400
			center = &grid.Square{Col: int(col), Row: int(row)}
		}
	}
	return newPlacement(terrain, cs, center), nil
}

// placeUnplaced puts every NPC of the combat that has no square on one, by the
// placement rule, so a combat on a map never starts with creatures off it. One the
// map has no room for stays off it. It returns the combatants as
// they are afterwards.
func (s *Service) placeUnplaced(ctx context.Context, c *combatTx, cs []playdb.Combatant) ([]playdb.Combatant, error) {
	if isTheatre(c.enc) || !slices.ContainsFunc(cs, func(o playdb.Combatant) bool { return o.Kind == kindNPC && !placed(o) }) {
		return cs, nil
	}
	p, err := s.placementFor(ctx, c, cs)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(cs)
	for i, o := range out {
		if o.Kind != kindNPC || placed(o) {
			continue
		}
		sq, ok := p.Next(spreadOf(out, o, true).Side)
		if !ok {
			continue
		}
		col, row := clamp32(sq.Col, 0, math.MaxInt32), clamp32(sq.Row, 0, math.MaxInt32)
		if err := c.q.SetCombatantMove(ctx, playdb.SetCombatantMoveParams{
			ID: o.ID, GridCol: &col, GridRow: &row,
			MovementUsedFt: o.MovementUsedFt, MovementUsedDft: o.MovementUsedDft, LastMoveDft: o.LastMoveDft, CoverMark: o.CoverMark,
		}); err != nil {
			return nil, fmt.Errorf("place a combatant: %w", err)
		}
		out[i].GridCol, out[i].GridRow = &col, &row
	}
	return out, nil
}

// errNoRoom is the refusal for a placement on a map with no square left.
func errNoRoom() error {
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_FREE_SQUARE, "there is no free square on the map")
}

// errWall is the refusal for a master's move or placement onto a wall.
func errWall(edit ...func(*playv1.EncounterBlocked)) error {
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WALL_ON_SQUARE, "that square is a wall", edit...)
}

var errAlreadyPlaced = connect.NewError(connect.CodeInvalidArgument, errors.New("the combatant is already on the map"))
