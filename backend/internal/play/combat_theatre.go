package play

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"uuid"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/moving"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/reach"
)

// The combat without a grid, the "teatro da mente" (MR-025, RN-25, ADR-0017).
//
// A combat has a mode, chosen when it starts and never changed (encounters.mode).
// In `grid` mode (what every combat was) the server knows where everybody stands.
// In `theatre` mode it knows nothing about places: no combatant ever has a square
// (grid_col and grid_row stay NULL), the encounter has no map and a grid of 0 by 0,
// and the server measures no player's reach, range or distance (the master judges them, save a player's mark of a target as beyond reach,
// which refuses the cast: reach.MarkHolds). Movement is a number (SpendMovement); the opportunity attack is something the master offers.
//
// The paths that read positions each know the mode, and say so where they do:
// RollAttack and CastSpell skip the measured reach checks, the target lists carry no
// distance and no "too far", GetMoveOptions answers empty, MoveCombatant, the traps
// and the placement of summoned creatures are refused or left out. This file has
// the new calls and the helpers the others share.

// The two modes as the table stores them (encounters_mode_valid).
const (
	modeGrid    = "grid"
	modeTheatre = "theatre"
)

// isTheatre says the combat is played without a grid.
func isTheatre(e playdb.Encounter) bool { return e.Mode == modeTheatre }

// modeProto is a combat's mode as the API says it. A combat that says none (a
// zero value, which no stored combat is) is a grid one.
func modeProto(mode string) playv1.EncounterMode {
	if mode == modeTheatre {
		return playv1.EncounterMode_ENCOUNTER_MODE_THEATRE
	}
	return playv1.EncounterMode_ENCOUNTER_MODE_GRID
}

// errTheatreOnly is the refusal of what only a combat without a grid has.
func errTheatreOnly() error {
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_THEATRE_ONLY,
		"this is for a combat without a map: on a map, move on it")
}

// errNeedsAMap is the refusal of what a combat without a grid cannot have: it has
// no squares.
func errNeedsAMap() error {
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NEEDS_A_MAP,
		"this needs a map: a combat without one has no squares")
}

// modeOfStart works out the mode a new combat is played in: the one the request
// chose, or, when it chose none, the table's rule "combate com mapa" (RN-24), read
// in the caller's transaction (tx). Without the rule's source, every combat is on a
// map.
func (s *Service) modeOfStart(ctx context.Context, tx pgx.Tx, campaignID string, asked playv1.EncounterMode) (string, error) {
	switch asked {
	case playv1.EncounterMode_ENCOUNTER_MODE_GRID:
		return modeGrid, nil
	case playv1.EncounterMode_ENCOUNTER_MODE_THEATRE:
		return modeTheatre, nil
	case playv1.EncounterMode_ENCOUNTER_MODE_UNSPECIFIED:
	}
	if s.defaults == nil {
		return modeGrid, nil
	}
	without, err := s.defaults.CombatWithoutMap(ctx, tx, campaignID)
	if err != nil {
		return "", fmt.Errorf("read the table's rule for combat: %w", err)
	}
	if without {
		return modeTheatre, nil
	}
	return modeGrid, nil
}

// theatreRunning says the session has a combat without a grid that is not ended.
// A trap, a door or a fog belongs to a map, and while such a combat is on the table
// nothing of the map's happens (RN-25), whichever map is current.
func theatreRunning(ctx context.Context, q *playdb.Queries, sessionID string) (bool, error) {
	enc, err := q.GetLatestEncounter(ctx, sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("find the session's combat: %w", err)
	}
	return enc.Status != statusEnded && isTheatre(enc), nil
}

// keySeen says the session's history already holds an event written under the key:
// a retry then gets the stored answer, whatever the table is like now.
func keySeen(ctx context.Context, q *playdb.Queries, sessionID, key string) (bool, error) {
	_, err := q.GetSessionEventByIdempotencyKey(ctx, playdb.GetSessionEventByIdempotencyKeyParams{GameSessionID: sessionID, IdempotencyKey: &key})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// spendCall is what SpendMovement reads from its request before the change.
type spendCall struct {
	m                  authz.Membership
	key, encID, combID string
	req                *playv1.SpendMovementRequest
	hash               *string
}

// spendRun is what the change of SpendMovement leaves for after the commit.
type spendRun struct {
	hidden, onTurn bool
}

// readSpendCall reads and checks the request. The refusals come in the order of the checks below.
func readSpendCall(ctx context.Context, req *playv1.SpendMovementRequest) (spendCall, error) {
	m, key, encID, err := memberCall(ctx, req.GetCampaignId(), req.GetIdempotencyKey(), req.GetEncounterId())
	if err != nil {
		return spendCall{}, err
	}
	combID, err := parseCombatID(req.GetCombatantId(), "combatant")
	if err != nil {
		return spendCall{}, err
	}
	if why := moving.SpendProblem(req, maxSpendFt, maxJumpDFt); why != "" {
		return spendCall{}, connect.NewError(connect.CodeInvalidArgument, errors.New(why))
	}
	return spendCall{m: m, key: key, encID: encID, combID: combID, req: req, hash: idem.Hash(req)}, nil
}

// SpendMovement implements playv1connect.CombatServiceHandler.
func (s *Service) SpendMovement(
	ctx context.Context,
	req *connect.Request[playv1.SpendMovementRequest],
) (*connect.Response[playv1.SpendMovementResponse], error) {
	if err := refuseConfirmed(ctx, req.Msg); err != nil {
		return nil, err
	}
	call, err := readSpendCall(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	var run spendRun
	res, err := s.write(ctx, combatWrite{m: call.m, key: call.key, hash: call.hash, kind: eventCombatantMoved, encounterID: call.encID}, func(c *combatTx) (any, error) {
		return s.spendWrite(ctx, c, call, &run)
	})
	if err != nil {
		return nil, s.dbError(ctx, "spend movement", err)
	}
	out, err := s.finish(ctx, call.m, res, func(ctx context.Context, d *encounterData) {
		s.publishEncounterChanged(ctx, call.m.CampaignID, d.enc)
		if run.onTurn {
			s.publishLogChanged(ctx, call.m.CampaignID, d.enc.ID, !run.hidden)
		}
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.SpendMovementResponse{Encounter: out, MovementLeftDft: movementLeftFromEncounter(out, call.combID)}), nil
}

// movementLeftFromEncounter is what is left, from the combatant as the caller reads it: a replay answers
// with what is left now, as every read does.
func movementLeftFromEncounter(out *playv1.Encounter, combatantID string) int32 {
	if i := slices.IndexFunc(out.GetCombatants(), func(c *playv1.Combatant) bool { return c.GetId() == combatantID }); i >= 0 {
		return out.GetCombatants()[i].GetMovementLeftDft()
	}
	return 0
}

// spendWrite is the change of SpendMovement: find the combatant, check the turn, spend.
func (s *Service) spendWrite(ctx context.Context, c *combatTx, call spendCall, run *spendRun) (any, error) {
	if err := notEnded(c.enc); err != nil {
		return nil, err
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, err
	}
	v := c.viewer(call.m, cs)
	target, err := findCombatant(cs, call.combID, v)
	if err != nil {
		return nil, err
	}
	if err := v.mayAct(target); err != nil {
		return nil, err
	}
	if !isTheatre(c.enc) {
		return nil, errTheatreOnly() // on a map, the movement is a move on it
	}
	if c.enc.Status != statusActive {
		return nil, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_ACTIVE, "the combat is not running")
	}
	run.onTurn = actsNow(c.enc, target)
	if err := s.mustBeFreeToMove(ctx, c, v, target, run.onTurn); err != nil {
		return nil, err
	}
	var ord order
	if !v.placesFreely(run.onTurn) { // the master's spend off turn is no act of the creature's
		if ord, err = s.checkOrder(ctx, c, v, cs, target, true); err != nil {
			return nil, err
		}
	}
	return s.spendTheatreFeet(ctx, c, v, target, call.req, run, func(ev *actionEvent) error {
		if err := c.settleRules(ctx, target.ID, call.req.GetConfirmedRules()); err != nil {
			return err
		}
		return giveOrder(ctx, c, cs, target, ord, ev)
	})
}

// mustBeFreeToMove refuses a player whose turn it is not, and anyone on turn while a held
// action or an opportunity attack waits for its answer.
func (s *Service) mustBeFreeToMove(ctx context.Context, c *combatTx, v combatViewer, target playdb.Combatant, onTurn bool) error {
	if v.master {
		if onTurn {
			return s.mustNotHold(ctx, c)
		}
		return nil
	}
	// RN-21: a player moves only on their own turn, and not while an
	// opportunity attack on them waits for its answer.
	if !onTurn {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_YOUR_TURN, "it is not your turn")
	}
	if err := s.mustNotHold(ctx, c); err != nil {
		return err
	}
	return s.mustNotWait(ctx, c, target)
}

// spendTheatreFeet takes the feet, or the jump, from the movement the turn has, writes the combatant's movement and the
// combatant_moved event. A player's jump is held to its limit and a Prone creature does not make it.
func (s *Service) spendTheatreFeet(ctx context.Context, c *combatTx, v combatViewer, target playdb.Combatant, req *playv1.SpendMovementRequest, run *spendRun, give func(*actionEvent) error) (any, error) {
	spend, last, jump := bodyOf(target).SpendOf(req), target.LastMoveDft, jumpKeys[req.GetJump()]
	if jump != "" {
		if err := standUpRefusal(target, v); err != nil {
			return nil, err
		}
		if !v.mayJumpPastLimit() && spend.CostDFt > spend.LimitDFt {
			return nil, tooFar(spend.CostDFt-spend.LimitDFt, moving.JumpLimit(spend.LimitDFt, req.GetJumpRunningStart()))
		}
		last = 0 // a jump ends the running start
	}
	// Never more than the movement the turn has (speed, Dash): the same limit a
	// move on a map has, for the master too. The path is not judged.
	if left := mostLeftDFt(target, grid.SurfaceFloor); spend.CostDFt > left { // no map: the better of walking and flying
		return nil, tooFar(spend.CostDFt - left)
	}
	var ordered actionEvent
	if err := give(&ordered); err != nil {
		return nil, err
	}
	used := int(target.MovementUsedDft) + spend.CostDFt
	if err := c.q.SetCombatantMove(ctx, playdb.SetCombatantMoveParams{
		ID: target.ID, GridCol: nil, GridRow: nil,
		MovementUsedFt: clamp32(used/10, 0, math.MaxInt32), MovementUsedDft: clamp32(used, 0, math.MaxInt32),
		LastMoveDft: last, CoverMark: target.CoverMark, // nobody moved on a map: the master's cover mark stays
	}); err != nil {
		return nil, fmt.Errorf("spend the movement: %w", err)
	}
	if err := touch(ctx, c); err != nil {
		return nil, err
	}
	c.characterID = &target.CharacterID
	run.hidden = target.Hidden
	// A combatant_moved event, so the log, the undo and the combat's history
	// treat the spent movement as the move it is: how far it went and what it
	// had walked before, which the undo puts back. There is no square.
	made := actionEvent{
		Round: c.enc.Round, Secret: target.Hidden, Actor: target.ID, OnTurn: run.onTurn, From: moveStateOf(target),
		CostFt: clamp32(spend.CostDFt/10, 0, math.MaxInt32), CostDFt: clamp32(spend.CostDFt, 0, math.MaxInt32),
		DistanceFt: clamp32(spend.DistanceDFt/10, 0, math.MaxInt32), DistanceDFt: clamp32(spend.DistanceDFt, 0, math.MaxInt32),
		Jump: jump, HeightDFt: clamp32(spend.HeightDFt, 0, math.MaxInt32),
		JumpRunning: jump == jumpLong && req.GetJumpRunningStart(), LandingDifficult: req.GetLandingDifficult(),
		Order: ordered.Order,
	}
	if jump == "" && spend.CostDFt != spend.DistanceDFt { // written when the movement spent is not the distance
		made.SpentDFt, made.Crawling = made.CostDFt, spend.Crawls
	}
	return made, nil
}

// maxSpendFt is the most a call spends: 600 ft, twice the largest speed a
// combatant has, so a typo cannot overflow the arithmetic.
const maxSpendFt = 600

// offerCall is what OfferOpportunity reads from its request before the change.
type offerCall struct {
	m                              authz.Membership
	key, encID, moverID, reactorID string
	hash                           *string
	confirmed                      []playv1.MasterRule
}

// offerRun is what the change of OfferOpportunity leaves for after the commit.
type offerRun struct {
	made  actionEvent
	mover playdb.Combatant
}

// readOfferCall reads and checks the request. The refusals come in the order of the checks below.
func readOfferCall(ctx context.Context, req *playv1.OfferOpportunityRequest) (offerCall, error) {
	m, key, encID, err := masterCall(ctx, req.GetCampaignId(), req.GetIdempotencyKey(), req.GetEncounterId())
	if err != nil {
		return offerCall{}, err
	}
	moverID, err := parseCombatID(req.GetMoverId(), "combatant")
	if err != nil {
		return offerCall{}, err
	}
	reactorID, err := parseCombatID(req.GetReactorId(), "combatant")
	if err != nil {
		return offerCall{}, err
	}
	if moverID == reactorID {
		return offerCall{}, connect.NewError(connect.CodeInvalidArgument, errors.New("a combatant cannot leave its own reach"))
	}
	return offerCall{m: m, key: key, encID: encID, moverID: moverID, reactorID: reactorID, hash: idem.Hash(req), confirmed: req.GetConfirmedRules()}, nil
}

// OfferOpportunity implements playv1connect.CombatServiceHandler.
func (s *Service) OfferOpportunity(
	ctx context.Context,
	req *connect.Request[playv1.OfferOpportunityRequest],
) (*connect.Response[playv1.OfferOpportunityResponse], error) {
	call, err := readOfferCall(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	var run offerRun
	res, err := s.write(ctx, combatWrite{m: call.m, key: call.key, hash: call.hash, kind: eventOpportunityOffered, encounterID: call.encID}, func(c *combatTx) (any, error) {
		return s.offerWrite(ctx, c, call, &run)
	})
	if err != nil {
		return nil, s.dbError(ctx, "offer an opportunity attack", err)
	}
	out, err := s.finish(ctx, call.m, res, func(_ context.Context, d *encounterData) {
		s.publishOffersMade(call.m.CampaignID, d, run.mover, []string{call.reactorID})
	})
	if err != nil {
		return nil, err
	}
	ev, err := resultEvent(res, run.made)
	if err != nil {
		return nil, s.dbError(ctx, "read the offer", err)
	}
	return connect.NewResponse(&playv1.OfferOpportunityResponse{Encounter: out, OpportunityOfferId: ev.OfferID}), nil
}

// offerWrite is the change of OfferOpportunity: the combat must be a running one (with or
// without a grid), the parties must be fit for the offer, and the offer is written.
func (s *Service) offerWrite(ctx context.Context, c *combatTx, call offerCall, run *offerRun) (any, error) {
	if err := notEnded(c.enc); err != nil {
		return nil, err
	}
	if c.enc.Status != statusActive {
		return nil, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_ACTIVE, "the combat is not running")
	}
	reactor, err := s.offerParties(ctx, c, call, run)
	if err != nil {
		return nil, err
	}
	pending, err := c.q.ListPendingOpportunityOffers(ctx, c.enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the opportunity offers: %w", err)
	}
	mover := run.mover
	if slices.ContainsFunc(pending, func(o playdb.OpportunityOffer) bool { return o.MoverID == mover.ID && o.ReactorID == reactor.ID }) {
		return nil, errNoOpportunity("the same offer already waits")
	}
	if err := c.settleRules(ctx, reactor.ID, call.confirmed); err != nil {
		return nil, err
	}
	return s.insertOffer(ctx, c, mover, reactor, run)
}

// offerParties finds the mover (kept in the run) and the reactor, as the master sees them,
// and checks that the mover is on turn and the reactor may be offered the attack.
func (s *Service) offerParties(ctx context.Context, c *combatTx, call offerCall, run *offerRun) (playdb.Combatant, error) {
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return playdb.Combatant{}, err
	}
	master := combatViewer{master: true}
	if run.mover, err = findCombatant(cs, call.moverID, master); err != nil {
		return playdb.Combatant{}, err
	}
	reactor, err := findCombatant(cs, call.reactorID, master)
	if err != nil {
		return playdb.Combatant{}, err
	}
	// The offer is made on the mover's turn, like the offers a move makes.
	if !actsNow(c.enc, run.mover) {
		return playdb.Combatant{}, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_YOUR_TURN, "the mover is not on turn")
	}
	if err := s.checkReactor(ctx, c, cs, reactor, run.mover); err != nil {
		return playdb.Combatant{}, err
	}
	return reactor, nil
}

// insertOffer writes the offer, touches the combat and fills the event of the run.
func (s *Service) insertOffer(ctx context.Context, c *combatTx, mover, reactor playdb.Combatant, run *offerRun) (any, error) {
	moveID := uuid.New().String()
	offer, err := c.q.InsertOpportunityOffer(ctx, playdb.InsertOpportunityOfferParams{
		EncounterID: c.enc.ID, MoveID: moveID, MoverID: mover.ID, ReactorID: reactor.ID, CreatedAt: c.now, // no square: nobody left one
	})
	if err != nil {
		return nil, fmt.Errorf("offer the opportunity attack: %w", err)
	}
	c.offered = offer.ID
	if err := touch(ctx, c); err != nil {
		return nil, err
	}
	c.characterID = &reactor.CharacterID
	// ByHand: an undo never takes the offer back (it is withdrawn), and it
	// closes the chain of what can be undone, which a move's offers do not.
	run.made = actionEvent{
		Round: c.enc.Round, Secret: mover.Hidden || reactor.Hidden, Actor: mover.ID, Target: reactor.ID,
		OfferID: offer.ID, MoveID: moveID, ByHand: true,
	}
	return run.made, nil
}

// errNoOpportunity is the refusal of an offer that cannot be made now.
func errNoOpportunity(msg string) error {
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_OPPORTUNITY, msg)
}

// checkReactor says whether the reactor may be offered an opportunity attack on the
// mover, by the rules a move's offers follow (opportunityReactors): hostile to the
// mover, awake, with its reaction (an NPC's spent one is noted for the warning), able to attack with it and holding
// a melee attack, not surprised; and a mover that is still there to be attacked (not defeated,
// not hidden, not after the Disengage action). The reactor must sense the mover, the ranges
// counting on a map; it does not look at reach, light, walls or fog: the master says who left whose reach.
func (s *Service) checkReactor(ctx context.Context, c *combatTx, cs []playdb.Combatant, reactor, mover playdb.Combatant) error {
	switch {
	case mover.Defeated:
		return errNoOpportunity("the mover is defeated")
	case mover.Hidden:
		return errNoOpportunity("the mover is hidden") // a player is never offered an attack on what they do not see (RN-10)
	case mover.Disengaged:
		return errNoOpportunity("the mover took the Disengage action")
	case reactor.Defeated:
		return errNoOpportunity("the reactor is defeated")
	case reactor.Side == mover.Side:
		return errNoOpportunity("the reactor is not hostile to the mover")
	case cannotReact(reactor), reactor.EffectNoReaction:
		return errNoOpportunity("the reactor cannot react now")
	}
	// An NPC's attack is the master's to make past a spent reaction (#1260); a player's answer is theirs.
	if err := c.takeSpent(reactor.Kind == kindNPC, reactor, "the reaction is used"); err != nil {
		return err
	}
	if err := mayReact(reactor); err != nil {
		return err
	}
	down, err := s.isDown(ctx, c.tx, c.session.CampaignID, reactor)
	if err != nil {
		return err
	}
	if down {
		return errNoOpportunity("the reactor is down")
	}
	surprised, err := s.surprisedReactor(ctx, c.tx, c.session.CampaignID, reactor) // no reaction until its first turn ends (SRD 5.1, "Surprise")
	if err != nil {
		return err
	}
	if surprised {
		return errNoOpportunity("the reactor is surprised")
	}
	sheet, err := s.sheetOf(ctx, c.tx, c.session.CampaignID, reactor)
	if err != nil {
		return err
	}
	if reach.Melee(sheet.Attacks) == 0 {
		return errNoOpportunity("the reactor has no melee attack")
	}
	return s.refuseUnsensed(ctx, c, cs, reactor, mover, sheet.Senses)
}

// refuseUnsensed refuses the offer of a reactor that does not sense the mover: ranges count on a map, light and walls do not.
func (s *Service) refuseUnsensed(ctx context.Context, c *combatTx, cs []playdb.Combatant, r, mover playdb.Combatant, senses link.Senses) error {
	e, err := s.eyesOf(ctx, c)
	if e.fog = nil; err == nil && !e.seesMover(r, mover, cs, senses) {
		return errNoOpportunity("the reactor cannot react now")
	}
	return err
}

// WithdrawOpportunity implements playv1connect.CombatServiceHandler.
func (s *Service) WithdrawOpportunity(
	ctx context.Context,
	req *connect.Request[playv1.WithdrawOpportunityRequest],
) (*connect.Response[playv1.WithdrawOpportunityResponse], error) {
	m, err := authz.RequireCampaignRole(ctx, req.Msg.GetCampaignId(), authz.RoleMaster)
	if err != nil {
		return nil, err
	}
	out, err := s.answerOffer(ctx, m, req.Msg.GetEncounterId(), req.Msg.GetOpportunityOfferId(), req.Msg.GetIdempotencyKey(), offerWithdrawn)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.WithdrawOpportunityResponse{Encounter: out}), nil
}
