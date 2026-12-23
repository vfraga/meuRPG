package play

import (
	"context"
	"fmt"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/moving"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/zonedef"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Where the zones are looked at: when a creature changes square (a walk, a jump, a push, a shove, the
// master's forced move, a placement), when a turn starts, and when the area itself moves (the caster
// walks with Spirit Guardians, Moonbeam is moved, Cloudkill drifts). A creature that comes into an
// area it was not in, or begins its turn inside, is caught (zones_trigger.go). The lines the catches
// write are held until the change's own event is written, so the log reads the move, then what it
// brought.

// zoneStep is a creature that changed square (moving.Step).
type zoneStep = moving.Step

// currentMark is the turn that runs: the round and the first member of the group on turn.
func currentMark(c *combatTx) string {
	return turnMark(c.enc.Round, conv.OrZero(c.enc.CurrentCombatantID))
}

// zonesAfterSteps looks at the zones for creatures that changed square: the zones of a creature that
// moved follow it when they are centered on it, and the creatures that came into a zone are caught.
func (s *Service) zonesAfterSteps(ctx context.Context, c *combatTx, steps ...zoneStep) error {
	if isTheatre(c.enc) || c.enc.Status != statusActive || len(steps) == 0 {
		return nil
	}
	zs, err := listZones(ctx, c)
	if err != nil || len(zs) == 0 {
		return err
	}
	mark := currentMark(c)
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	for _, st := range withRiders(cs, steps) {
		if err := s.followCaster(ctx, c, zs, st.Who, mark, c.enc.Round); err != nil {
			return err
		}
		for _, z := range zs {
			if err := s.zoneAfterStep(ctx, c, z, st, mark); err != nil {
				return err
			}
		}
	}
	return nil
}

// withRiders adds to the steps the rider of each creature that stepped: it went along on its mount's square, so it entered what the
// mount did (combat_mount.go, carryRider). A creature that has a step of its own keeps it.
func withRiders(cs []playdb.Combatant, steps []zoneStep) []zoneStep {
	out := slices.Clone(steps)
	for _, st := range steps {
		rider := riderOf(cs, st.Who)
		if rider == nil || slices.ContainsFunc(steps, func(o zoneStep) bool { return o.Who == rider.ID }) {
			continue
		}
		along := st
		along.Who = rider.ID
		out = append(out, along)
	}
	return out
}

// zoneAfterStep catches the creature that stepped when the step brought it into the zone.
// Spike Growth hurts it for the squares it crossed instead. A creature that comes down enters an area that lies on the
// ground where it lands (moving.Step.Lands); an area that fills the air held it already.
func (s *Service) zoneAfterStep(ctx context.Context, c *combatTx, z *zone, st zoneStep, mark string) error {
	if !z.def.OnGround() {
		st.Lands = nil
	}
	if z.def.Kind == zonedef.Spikes {
		return s.spikeCatch(ctx, c, z, st)
	}
	if !st.Enters(z.has) {
		return nil
	}
	return s.catchByID(ctx, c, zoneCatch{z: z, why: zoneWhyEnter, mark: mark, round: c.enc.Round}, st.Who)
}

// catchByID catches the creature with the id, as it stands now.
func (s *Service) catchByID(ctx context.Context, c *combatTx, k zoneCatch, id string) error {
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	who, ok := combatantByID(cs, id)
	if !ok {
		return nil
	}
	k.who = who
	return s.catchZone(ctx, c, cs, k)
}

// zoneSquares are the squares a zone covers with its origin at the square, after the walls cut it.
func zoneSquares(z *zone, terrain grid.Terrain, origin grid.Square) []grid.Square {
	area := grid.Area{Shape: z.def.Shape, SizeFt: z.sizeFt()}
	return terrain.OpenArea(origin, area.FromPoint(origin), z.def.Corners)
}

// followCaster moves the zones centered on a combatant that moved to where it stands, and catches the
// creatures the new area reaches that the old one did not.
func (s *Service) followCaster(ctx context.Context, c *combatTx, zs []*zone, ownerID, mark string, round int32) error {
	var mine []*zone
	for _, z := range owned(zs, ownerID) {
		if z.def.Movement == playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_FOLLOWS_CASTER {
			mine = append(mine, z)
		}
	}
	if len(mine) == 0 {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	owner, ok := combatantByID(cs, ownerID)
	if !ok || !placed(owner) {
		return nil
	}
	terrain, err := s.terrainOf(ctx, c.tx, c.session.CampaignID, c.enc)
	if err != nil {
		return fmt.Errorf("read the terrain: %w", err)
	}
	for _, z := range mine {
		if z.origin() == squareOfCombatant(owner) {
			continue
		}
		if err := s.relocate(ctx, c, z, terrain, squareOfCombatant(owner), mark, round); err != nil {
			return err
		}
	}
	return nil
}

// relocate puts a zone with its origin on the square and catches who it now covers and did not before.
func (s *Service) relocate(ctx context.Context, c *combatTx, z *zone, terrain grid.Terrain, origin grid.Square, mark string, round int32) error {
	before := z.in
	if err := z.place(ctx, c, origin, zoneSquares(z, terrain, origin)); err != nil {
		return err
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	for _, who := range cs {
		if !placed(who) || before[squareOfCombatant(who)] || !z.has(squareOfCombatant(who)) {
			continue
		}
		if err := s.catchByID(ctx, c, zoneCatch{z: z, why: zoneWhyEnter, mark: mark, round: round}, who.ID); err != nil {
			return err
		}
	}
	return nil
}

// zonesAtTurnStart is what the start of the turn of ids does to the zones: the ones whose time is out
// end, the ones that drift move, and each creature that starts its turn in a zone is caught.
func (s *Service) zonesAtTurnStart(ctx context.Context, c *combatTx, ids []string, round int32) error {
	if isTheatre(c.enc) || len(ids) == 0 {
		return nil
	}
	zs, err := listZones(ctx, c)
	if err != nil || len(zs) == 0 {
		return err
	}
	if zs, err = s.endZonesOutOfTime(ctx, c, zs, ids, round); err != nil {
		return err
	}
	mark := turnMark(round, ids[0])
	if err := s.driftZones(ctx, c, zs, ids, mark, round); err != nil {
		return err
	}
	return s.catchWhoStarts(ctx, c, zs, ids, mark, round)
}

// endsOn says whether a creature that ends its turn on the square is caught by the zone.
// It is inside the zone, or for a wall also within 10 feet of its damaging side.
func (z *zone) endsOn(sq grid.Square) bool {
	if z.def.Kind == zonedef.Wall {
		return z.hurtsAtEnd(sq)
	}
	return z.has(sq)
}

// zonesAtTurnEnd is what the end of a creature's part of the turn does to the zones.
// Each zone that asks for the creatures that end their turn inside (Grease, Wall of Fire) opens its saving throw or its damage.
func (s *Service) zonesAtTurnEnd(ctx context.Context, c *combatTx, who playdb.Combatant) error {
	if isTheatre(c.enc) || c.enc.Status != statusActive || !placed(who) {
		return nil
	}
	zs, err := listZones(ctx, c)
	if err != nil {
		return err
	}
	mark := currentMark(c) + ":end"
	for _, z := range zs {
		if !z.def.OnTurnEnd || !z.endsOn(squareOfCombatant(who)) {
			continue
		}
		if err := s.catchByID(ctx, c, zoneCatch{z: z, why: zoneWhyEnd, mark: mark, round: c.enc.Round}, who.ID); err != nil {
			return err
		}
	}
	return nil
}

// endZonesOutOfTime ends the zones of the casters that start their turn at or after the round the
// zone's time is out, and returns the zones that are left.
func (s *Service) endZonesOutOfTime(ctx context.Context, c *combatTx, zs []*zone, ids []string, round int32) ([]*zone, error) {
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, err
	}
	var left []*zone
	for _, z := range zs {
		if z.row.EndsRound == nil || round < *z.row.EndsRound || !slices.Contains(ids, z.row.OwnerID) {
			left = append(left, z)
			continue
		}
		if err := c.q.DeleteSpellZone(ctx, z.row.ID); err != nil {
			return nil, fmt.Errorf("end the spell zone: %w", err)
		}
		c.zoneChanged(z)
		if err := s.closeZoneWindows(ctx, c, z.row.ID, endDuration); err != nil {
			return nil, err
		}
		c.queueZone(eventLastingEnded, zoneEvent(z, round, ownerHidden(cs, z), "ended", endDuration))
	}
	return left, nil
}

// driftZones moves the zones that drift, owned by a combatant that starts its turn: they go on away from
// it by a fixed distance, as far as the walls let them.
func (s *Service) driftZones(ctx context.Context, c *combatTx, zs []*zone, ids []string, mark string, round int32) error {
	var drifting []*zone
	for _, id := range ids {
		for _, z := range owned(zs, id) {
			if z.def.Movement == playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_DRIFTS {
				drifting = append(drifting, z)
			}
		}
	}
	if len(drifting) == 0 {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	terrain, err := s.terrainOf(ctx, c.tx, c.session.CampaignID, c.enc)
	if err != nil {
		return fmt.Errorf("read the terrain: %w", err)
	}
	for _, z := range drifting {
		if err := s.drift(ctx, c, z, cs, terrain, mark, round); err != nil {
			return err
		}
	}
	return nil
}

// drift moves one zone away from its caster by the drift distance, as far as the walls let it.
func (s *Service) drift(ctx context.Context, c *combatTx, z *zone, cs []playdb.Combatant, terrain grid.Terrain, mark string, round int32) error {
	owner, ok := combatantByID(cs, z.row.OwnerID)
	if !ok || !placed(owner) {
		return nil
	}
	to := moving.PlanPush(terrain, grid.OccupantMap{}, grid.Mover{Flier: true}, squareOfCombatant(owner), z.origin(), zonedef.DriftFt).To
	if to == z.origin() {
		return nil
	}
	if err := s.relocate(ctx, c, z, terrain, to, mark, round); err != nil {
		return err
	}
	c.queueZone(eventZoneMoved, zoneEvent(z, round, owner.Hidden, "zone_moved", ""))
	return nil
}

// catchWhoStarts catches each creature that starts its turn in a zone.
func (s *Service) catchWhoStarts(ctx context.Context, c *combatTx, zs []*zone, ids []string, mark string, round int32) error {
	for _, id := range ids {
		for _, z := range zs {
			cs, err := listCombatants(ctx, c)
			if err != nil {
				return err
			}
			who, ok := combatantByID(cs, id)
			if !ok || !placed(who) || !z.has(squareOfCombatant(who)) {
				continue
			}
			if err := s.catchZone(ctx, c, cs, zoneCatch{z: z, who: who, why: zoneWhyStart, mark: mark, round: round}); err != nil {
				return err
			}
		}
	}
	return nil
}

// zoneEvent is the event of a zone that ended or moved: the caster, hidden from a player who does not
// see it.
func zoneEvent(z *zone, round int32, hidden bool, change, reason string) actionEvent {
	return actionEvent{
		Round: round, Secret: hidden, Actor: z.row.OwnerID, Key: z.row.SpellKey,
		Lasting: &lastingEvent{Key: z.row.SpellKey, Change: change, Targets: []string{z.row.OwnerID}, Caster: z.row.OwnerID, Reason: reason},
	}
}

// ownerHidden says the caster of the zone is a combatant the players do not see.
func ownerHidden(cs []playdb.Combatant, z *zone) bool {
	o, ok := combatantByID(cs, z.row.OwnerID)
	return !ok || o.Hidden
}

// zonesAfterMove looks at the zones for what a move put on a new square, or down on the ground: the mover, and the
// creature it dragged along.
func (s *Service) zonesAfterMove(ctx context.Context, a *moveAttempt) error {
	comesDown := a.wasAir && !a.target.Airborne
	if !a.squareChanged && !comesDown {
		return nil
	}
	from := squareOfState(a.made.From)
	steps := []zoneStep{{Who: a.target.ID, From: from, Path: moving.PathOf(from, a.to, a.req.walking()), Travels: a.req.walking()}}
	if comesDown {
		// A walk or a jump comes down where it starts; a forced move or a placement, where it puts the creature.
		at := a.to
		if from != nil && (a.req.walking() || a.req.jump != playv1.JumpKind_JUMP_KIND_UNSPECIFIED) {
			at = *from
		}
		steps[0].Lands = &at
	}
	if a.draggedMoved != nil {
		steps = append(steps, zoneStep{Who: a.draggedMoved.ID, From: a.draggedFrom, Path: []grid.Square{squareOfCombatant(*a.draggedMoved)}, Travels: a.req.walking()})
	}
	return s.zonesAfterSteps(ctx, a.c, steps...)
}
