package play

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/coverwire"
	"github.com/PuraFome/meuRPG/backend/internal/play/landing"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/rulewarn"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A teleport spell on a map (SRD 5.1, Misty Step): the cast puts the caster on the square it was given, with no
// movement spent, no opportunity attack and no cover mark. Without a square the master moves the token.
//
// A rider that teleports leaves its mount where it is and lands unmounted (leaveMount): the cast writes the dismount's event
// before its own, and the undo of the cast takes both back.

// teleportEvent is where a teleport put the caster and where it stood.
type teleportEvent struct {
	From *moveState `json:"from,omitempty"`
	Col  int32      `json:"col,omitempty"`
	Row  int32      `json:"row,omitempty"`
	// Mount is the mount the caster rode and left behind, "" for a caster on foot.
	Mount string `json:"mount,omitempty"`
}

// checkTeleport checks the square a teleport spell was given, before anything is spent.
func (f *castFlow) checkTeleport(context.Context) error {
	dest := f.req.GetDestination()
	_, teleports := landing.ReachFt[f.call.spellKey]
	if dest == nil {
		return f.requireDestination(teleports)
	}
	switch {
	case !teleports:
		return connect.NewError(connect.CodeInvalidArgument, errors.New("destination is for a teleport spell"))
	case isTheatre(f.c.enc):
		return connect.NewError(connect.CodeInvalidArgument, errors.New("this combat has no map: there is no square to teleport to"))
	case !inGrid(f.c.enc, dest.GetCol(), dest.GetRow()):
		return connect.NewError(connect.CodeInvalidArgument, errors.New("destination must be a square of the grid"))
	case !placed(f.caster):
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_PLACED, "the caster is not on the map yet")
	}
	to := grid.Square{Col: int(dest.GetCol()), Row: int(dest.GetRow())}
	over := grid.RangeFt(spaceOf(coverPool(f.cs, f.v), f.caster).Nearest(to), to) - landing.ReachFt[f.call.spellKey] // from the space held (RN-10)
	if err := f.squareFree(to, over > 0 && !f.v.mayGoPast()); err != nil {
		return err
	}
	if over > 0 && f.v.mayGoPast() { // after what refuses the master too
		f.c.warn.Note(rulewarn.Break{Rule: playv1.MasterRule_MASTER_RULE_SPELL_RANGE, Breaker: f.caster.ID, MissingFt: clamp32(over, 0, math.MaxInt32)})
	}
	if f.Failed {
		return nil
	}
	f.landing = &to
	return nil
}

// requireDestination refuses a player's cast of a teleport spell on a map that came without a square: only the
// master may leave it out (and then moves the token himself).
func (f *castFlow) requireDestination(teleports bool) error {
	if !teleports || f.v.master || isTheatre(f.c.enc) {
		return nil
	}
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_DESTINATION_REQUIRED, "pick the square to teleport to")
}

// squareFree judges the caster's whole space from the square by the one rule of play/landing: an error refuses the cast
// before anything is spent; a cast that fails is noted in f.Miss. far says the reach holds the caster: the master is
// warned of it instead.
func (f *castFlow) squareFree(to grid.Square, far bool) error {
	// The caster's own size, and no mount of its own: a rider lands without it, so the mount's squares are taken for it.
	s := grid.SpaceOf(to, sizeToGrid[sizeKey(f.caster.Size)])
	alone := f.caster
	alone.MountedOnID = nil
	solid := func(t grid.Terrain) bool {
		return slices.ContainsFunc(s.Squares(), func(sq grid.Square) bool {
			return t.Walls.Has(sq) || s.Side > 1 && t.Grid.Contains(sq) && !t.Standable(sq) // one square lands on a column or a shut door too
		})
	}
	refused, why := landing.Judge(landing.Facts{
		Master: f.v.master, Accepted: f.c.replay != nil,
		Far: far, OffMap: len(s.On(f.terrain.Grid)) < len(s.Squares()),
		Unseen: f.v.sight != nil && slices.ContainsFunc(s.Squares(), func(sq grid.Square) bool { return !f.v.sight.sight.Sees(f.v.userID, sq) }),
		Wall:   solid(f.terrain), KnownWall: solid(planOn(f.v, f.terrain, f.known)),
		Taken: squareTaken(f.cs, alone, s), SeenTaken: squareTaken(coverPool(f.cs, f.v), alone, s), // a hidden creature stands there too
	})
	switch {
	case !refused:
		f.Miss = landing.MissOf(why)
		return nil
	case why == landing.Far:
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TELEPORT_TOO_FAR, "that square is farther than the spell reaches")
	case why == landing.Wall:
		return errWall()
	case why == landing.Creature:
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_SQUARE_OCCUPIED, "another combatant is on that square")
	}
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_DESTINATION_UNAVAILABLE, "that square is not available")
}

// teleport puts the caster on the square the cast chose.
func (f *castFlow) teleport(ctx context.Context) error {
	if f.landing == nil {
		return nil
	}
	col, row := clamp32(f.landing.Col, 0, math.MaxInt32), clamp32(f.landing.Row, 0, math.MaxInt32)
	was := spaceOf(f.cs, f.caster) // a rider's is its mount's, until it leaves the saddle
	inAir := carrierOf(f.cs, f.caster).Airborne
	mount, err := f.leaveMount(ctx, col, row)
	if err != nil {
		return err
	}
	if err := f.c.q.SetCombatantPlace(ctx, playdb.SetCombatantPlaceParams{ID: f.caster.ID, GridCol: &col, GridRow: &row, CoverMark: "none"}); err != nil {
		return fmt.Errorf("teleport the caster: %w", err)
	}
	if err := carryRider(ctx, f.c.q, f.caster.ID); err != nil {
		return err
	}
	f.out.made.Teleport = &teleportEvent{From: moveStateIn(f.cs, f.caster), Col: col, Row: row, Mount: mount}
	moved := f.caster
	moved.GridCol, moved.GridRow, moved.CoverMark = &col, &row, "none"
	landed := []playdb.Combatant{moved}
	if err := f.refreshedConditions(ctx, landed); err != nil { // the trap on the landing square writes them back
		return err
	}
	f.landed = &landed[0]
	from := squareOfCombatant(f.caster)
	// The landing comes into the areas spells keep on the map as a step does (zones_hooks.go).
	step := zoneStep{Who: f.caster.ID, From: &from, Path: []grid.Square{*f.landing}, Was: &was}
	if inAir && mount != "" { // off a mount in the air the teleport sets the rider down: it comes down on the square
		step.Lands = f.landing
	}
	return f.s.zonesAfterSteps(ctx, f.c, step)
}

// leaveMount takes a rider that teleports off its mount and answers the mount's ID, "" for a caster on foot. The rider spends
// no movement and its mount or dismount of the turn stays as it was; the mount's initiative and turn follow as for a dismount,
// and the dismount's event is written here, a secret of the master's when the rider or the mount is hidden (RN-10).
func (f *castFlow) leaveMount(ctx context.Context, col, row int32) (string, error) {
	if f.caster.MountedOnID == nil {
		return "", nil
	}
	cs, err := listCombatants(ctx, f.c)
	if err != nil {
		return "", err
	}
	rider, ok := combatantByID(cs, f.caster.ID)
	mount := ridingOn(cs, rider)
	if !ok || mount == nil {
		return "", nil
	}
	off := rider
	off.GridCol, off.GridRow, off.CoverMark = &col, &row, "none"
	if err := setRiderLink(ctx, f.c.q, off, nil); err != nil {
		return "", err
	}
	if err := f.c.q.SetCombatantAirborne(ctx, playdb.SetCombatantAirborneParams{ID: rider.ID}); err != nil { // the teleport puts it on the ground
		return "", fmt.Errorf("put the rider on the ground: %w", err)
	}
	joined, err := rideInitiative(ctx, f.c, cs, rider, *mount)
	if err != nil {
		return "", err
	}
	made := rideEvent(f.c.enc, rider, *mount, *f.landing, 0, rider.Hidden || mount.Hidden)
	made.Join, made.OnTurn, made.MoveUsed = joined, actsNow(f.c.enc, rider), rider.MountMoveUsed
	if err := insertEvent(ctx, f.c, eventCombatantDismounted, &f.c.actorUserID, nil, made); err != nil {
		return "", err
	}
	f.caster.MountedOnID, f.caster.Airborne = nil, false // what comes next reads a caster on foot, on the ground
	for i := range f.cs {
		if f.cs[i].ID == rider.ID {
			f.cs[i].MountedOnID, f.cs[i].Airborne = nil, false
		}
	}
	return mount.ID, nil
}

// takeBackTeleport goes with the undo of a teleport cast, and does nothing for any other action: the fog follows the caster
// back, and a rider's dismount, the nearest one of the caster before the cast that no undo took back, is taken back too.
func (s *Service) takeBackTeleport(ctx context.Context, c *combatTx, run *undoRun, recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow, ev actionEvent) error {
	if last.Kind != eventSpellCast || ev.Teleport == nil {
		return nil
	}
	run.undoneMove = &actionEvent{Actor: ev.Actor, Col: ev.Teleport.Col, Row: ev.Teleport.Row}
	if ev.Teleport.Mount == "" {
		return nil
	}
	at := slices.IndexFunc(recent, func(e playdb.ListRecentSessionEventsRow) bool { return e.ID == last.ID })
	undone := map[string]bool{}
	for _, older := range recent[at+1:] {
		if older.Kind == eventActionUndone {
			markUndone(undone, older.Payload)
		}
		if older.Kind != eventCombatantDismounted || undone[older.ID] {
			continue
		}
		pe, err := readEvent(older.Payload)
		if err != nil {
			return err
		}
		if pe.Actor == ev.Actor {
			return s.takeBackOlder(ctx, c, run, older, pe)
		}
	}
	return nil
}

// fireTrapOnLanding fires the trap on the square the caster landed on, as a move into it does: the cast's own
// event is written now and the firing is the change's own (so a retry finds it under the idempotency key and an
// undo takes the firing back first, then the cast). The answer is still the cast's: the firing carries its fields.
func (f *castFlow) fireTrapOnLanding(ctx context.Context, made actionEvent) (any, error) {
	if f.landed == nil {
		return made, nil
	}
	th, err := f.s.newTrapHook(ctx, f.c.tx, f.m.CampaignID, f.c.enc, f.cs, f.caster)
	if err != nil {
		return nil, err
	}
	th.landed(*f.landing)
	if kept, ok := f.c.keepRules(made).(actionEvent); ok { // the firing writes the cast's own event, with the rules it went past
		made = kept
	}
	own, err := th.fireAll(ctx, f.c, eventSpellCast, made, f.cs, *f.landed)
	if err != nil || own.Trap == nil {
		return made, err
	}
	f.c.warn = rulewarn.Collector{} // the rules are on the cast's own event: the trap's line has none
	f.out.hook = th
	f.out.made.Trap = own.Trap
	return f.out.made, nil
}

// castTeleportBack puts the caster back where it stood before a teleport.
func (u *undoer) castTeleportBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if ev.Teleport == nil || ev.Teleport.From == nil {
		return nil
	}
	from := ev.Teleport.From
	var col, row *int32
	if from.Placed {
		col, row = &from.Col, &from.Row
	}
	if err := u.c.q.SetCombatantPlace(ctx, playdb.SetCombatantPlaceParams{ID: who.ID, GridCol: col, GridRow: row, CoverMark: coverwire.OrNone(from.Cover)}); err != nil {
		return fmt.Errorf("put back the teleport: %w", err)
	}
	return carryRiderBack(ctx, u.c.q, who.ID, from)
}

// publishTeleport tells the streams and the fog that the caster landed, after the commit.
func (s *Service) publishTeleport(ctx context.Context, campaignID string, d *encounterData, ev actionEvent) {
	if ev.Teleport == nil {
		return
	}
	moved, ok := combatantByID(d.cs, ev.Actor)
	if !ok {
		return
	}
	s.publishCombatantMoved(ctx, campaignID, d.enc, moved, squareOfState(ev.Teleport.From))
	if from := ev.Teleport.From; from != nil && from.Cover != "" && from.Cover != "none" { // the mark is on the combatant: who saw it reads again
		s.publishCoverCleared(ctx, campaignID, d.enc, moved)
	}
	s.positionChanged(ctx, campaignID, d.enc, moved, squareOfState(ev.Teleport.From))
	s.publishRideAlong(ctx, campaignID, d, moved, squareOfState(ev.Teleport.From))
	s.noticeAfterMove(ctx, campaignID, d.enc, d.cs, moved) // a trap near where the caster landed may be noticed, as after a move
}
