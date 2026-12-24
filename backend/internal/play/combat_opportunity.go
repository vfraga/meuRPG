package play

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"uuid"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/live"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/space"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Opportunity attacks (MR-034, RN-21, question 69). A move
// on foot that leaves the reach of a hostile combatant lands at once, and that
// combatant is offered one attack at the mover (an opportunity_offers row): its
// controller attacks or declines, or the master skips it (the player is
// offline). The mover's turn waits for the answers. The geometry is
// rules/grid's (LeavesReach); this file decides who reacts and keeps the offers.

// The states of an offer (opportunity_offers_state_valid).
const (
	offerPending  = "pending"
	offerAttacked = "attacked"
	offerDeclined = "declined"
	offerSkipped  = "skipped"
	// offerWithdrawn is an offer the master took back before it was answered
	// (WithdrawOpportunity, in a combat without a grid).
	offerWithdrawn = "withdrawn"
)

// candidate is a combatant that could make an opportunity attack, with the
// reach it has and the side of the space it reaches from (0 is one square).
type candidate struct {
	who     playdb.Combatant
	reachFt int
	side    int
	sheet   link.Sheet // the exact list only: the sheet its reach was read from
}

// provoker is a candidate that a move leaves behind, and the square of the line
// where the mover left its reach.
type provoker struct {
	reactor playdb.Combatant
	left    grid.Square
	sheet   link.Sheet
}

// provokedBy filters the candidates down to the ones whose reach the straight
// move of the mover's space to another stored square leaves altogether.
func provokedBy(ground grid.Terrain, cands []candidate, mover grid.Space, to grid.Square) []provoker {
	var out []provoker
	for _, r := range cands {
		if re := ground.SpaceLeavesReach(mover.At, to, mover.Side, ground.Held(grid.Space{At: squareOfCombatant(r.who), Side: r.side}), r.reachFt); re.Leaves {
			out = append(out, provoker{reactor: r.who, left: re.LastInReach, sheet: r.sheet})
		}
	}
	return out
}

// offerOpportunities makes the offers a move that landed provokes, inside the
// move's transaction, and writes an opportunity_offered event for each (IDs and
// the square only). It returns the id the offers share, empty when there is none,
// and the reactors offered an attack (combatant IDs), whom the stream must tell.
// The event is written before the move's own, which is what the undo acts on.
func (s *Service) offerOpportunities(ctx context.Context, c *combatTx, cs []playdb.Combatant, mover playdb.Combatant, from, to grid.Square, jumped bool, draggedID string) (string, []string, error) {
	reactors, err := s.opportunityReactors(ctx, c.tx, c.session.CampaignID, cs, mover, nil, draggedID)
	if err != nil {
		return "", nil, err
	}
	ground, err := s.groundFor(ctx, c, cs...)
	if err != nil {
		return "", nil, err
	}
	provokers := provokedBy(ground, reactors, spaceOf(cs, mover).MoveTo(from), to) // the reach first: the sight is asked of the reactors a move leaves
	if len(provokers) > 0 {
		e, err := s.eyesOf(ctx, c)
		if err != nil {
			return "", nil, err
		}
		provokers = slices.DeleteFunc(provokers, func(p provoker) bool { return !e.seesMover(p.reactor, mover, cs, p.sheet.Senses) }) // mover still stands on from
	}
	if len(provokers) == 0 {
		return "", nil, nil
	}
	moveID := uuid.New().String()
	offered := make([]string, 0, len(provokers))
	for _, p := range provokers {
		offered = append(offered, p.reactor.ID)
		offer, err := c.q.InsertOpportunityOffer(ctx, playdb.InsertOpportunityOfferParams{
			EncounterID: c.enc.ID, MoveID: moveID, MoverID: mover.ID, ReactorID: p.reactor.ID,
			LeftCol: new(clamp32(p.left.Col, 0, math.MaxInt32)), LeftRow: new(clamp32(p.left.Row, 0, math.MaxInt32)), CreatedAt: c.now, Jumped: jumped,
		})
		if err != nil {
			return "", nil, fmt.Errorf("offer the opportunity attack: %w", err)
		}
		if err := insertEvent(ctx, c, eventOpportunityOffered, &c.actorUserID, nil, actionEvent{
			Round: c.enc.Round, Secret: mover.Hidden || p.reactor.Hidden, Actor: mover.ID, Target: p.reactor.ID,
			OfferID: offer.ID, MoveID: moveID, Col: conv.OrZero(offer.LeftCol), Row: conv.OrZero(offer.LeftRow),
		}); err != nil {
			return "", nil, err
		}
	}
	return moveID, offered, nil
}

// publishOffersMade tells who must read the combat again after a move that
// provoked: the master, the mover's player (their turn now waits) and the players
// of the reactors (each one's prompt). No other player gets a hint: an offer of a
// reactor they may not see is not theirs to know about (RN-10, question 69). The
// players' hint carries no revision ("read it again"), as on a map with the fog.
func (s *Service) publishOffersMade(campaignID string, d *encounterData, mover playdb.Combatant, reactorIDs []string) {
	s.send(campaignID, live.Event{Audience: live.Audience{Master: true}, Message: encounterChangedMessage(d.enc)})
	users := []string{}
	if mover.UserID != nil {
		users = append(users, *mover.UserID)
	}
	for _, id := range reactorIDs {
		if r, ok := combatantByID(d.cs, id); ok && r.UserID != nil {
			users = append(users, *r.UserID)
		}
	}
	slices.Sort(users)
	blind := encounterChangedMessage(playdb.Encounter{ID: d.enc.ID, Mode: d.enc.Mode})
	for _, u := range slices.Compact(users) {
		s.send(campaignID, live.Event{Audience: live.Audience{UserID: u}, Message: blind})
	}
}

// mustNotWait refuses, for a player, what the turn cannot do while the mover
// waits: an offer on it nobody answered, or the damage of the attack an offer
// was answered with, still to roll, apply or discard. The wait holds the mover
// and the same player's other combatants in its turn group (a creature of the
// character, RN-21: "o jogador não age"). The master is not stopped here: he can
// act anyway, or skip the offer while its attack does not wait (mustOfferNotBeHeld).
func (s *Service) mustNotWait(ctx context.Context, c *combatTx, who playdb.Combatant) error {
	if err := s.reactionGate(ctx, c); err != nil { // a reaction window holds the whole turn (PM-04)
		return err
	}
	return s.mustNotWaitForOffers(ctx, c, who)
}

// mustNotWaitForOffers is mustNotWait for the opportunity offers alone.
func (s *Service) mustNotWaitForOffers(ctx context.Context, c *combatTx, who playdb.Combatant) error {
	if c.master {
		return nil
	}
	offers, err := c.q.ListWaitingOpportunityOffers(ctx, c.enc.ID)
	if err != nil || len(offers) == 0 {
		if err != nil {
			return fmt.Errorf("list the opportunity offers: %w", err)
		}
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	for _, o := range offers {
		mover, ok := combatantByID(cs, o.MoverID)
		if !ok {
			continue
		}
		mine := mover.ID == who.ID || (inTurn(c.enc, who) && inTurn(c.enc, mover) && who.UserID != nil && mover.UserID != nil && *who.UserID == *mover.UserID)
		if mine {
			return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_OPPORTUNITY_PENDING, "an opportunity attack waits for its answer")
		}
	}
	return nil
}

// mustNotWaitForReadiedOffers holds the end of the turn, the master's too, while an offer waits whose mover is not in
// the turn: one a readied move made (ready_answer.go), which no turn of its own would pass over. As a reaction window
// does, it must be answered within the turn it happened in.
func (s *Service) mustNotWaitForReadiedOffers(ctx context.Context, c *combatTx) error {
	offers, err := c.q.ListWaitingOpportunityOffers(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the opportunity offers: %w", err)
	}
	if len(offers) == 0 {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	for _, o := range offers {
		if mover, ok := combatantByID(cs, o.MoverID); ok && !inTurn(c.enc, mover) {
			return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_OPPORTUNITY_PENDING, "an opportunity attack of a readied move waits for its answer")
		}
	}
	return nil
}

// pruneOffers skips the pending offers nobody can answer any more, after any
// change: the mover is defeated, or the reactor is gone, defeated, down,
// incapacitated or has no reaction left (spent on another offer, or on anything), unless the master confirmed the offer for that.
// A mover is never held by an offer nobody can answer. The question of its attack goes
// with it (pruneQuestions); an attack held for a window stays, and its replay drops it. (A mover or a reactor
// that left the combat takes its offers with it: the foreign keys cascade.)
func (s *Service) pruneOffers(ctx context.Context, c *combatTx) error {
	if c.enc.ID == "" {
		return nil
	}
	pending, err := c.q.ListPendingOpportunityOffers(ctx, c.enc.ID)
	if err != nil || len(pending) == 0 {
		if err != nil {
			return fmt.Errorf("list the opportunity offers: %w", err)
		}
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	byID := combatantsByID(cs)
	c.eyes = nil // the change may have ended an effect or an area since it asked
	for _, o := range pending {
		dead, err := s.nobodyCanAnswer(ctx, c, byID, o)
		if err != nil {
			return err
		}
		if !dead {
			continue
		}
		if _, err := c.q.SetOpportunityOfferState(ctx, playdb.SetOpportunityOfferStateParams{ID: o.ID, State: offerSkipped, AnsweredAt: &c.now}); err != nil {
			return fmt.Errorf("skip an offer nobody can answer: %w", err)
		}
	}
	return nil
}

// nobodyCanAnswer says a pending offer is dead: its mover or reactor is gone or
// defeated, the reactor has no reaction left (and the offer was not confirmed for that) or cannot react or sense the
// mover, or is down.
func (s *Service) nobodyCanAnswer(ctx context.Context, c *combatTx, byID map[string]playdb.Combatant, o playdb.OpportunityOffer) (bool, error) {
	mover, okM := byID[o.MoverID]
	r, okR := byID[o.ReactorID]
	if !okM || !okR || mover.Defeated || r.Defeated || r.EffectNoReaction || cannotReact(r) {
		return true, nil
	}
	if spent, err := spentFor(ctx, c, r, o); err != nil || spent {
		return true, err
	}
	down, err := s.isDown(ctx, c.tx, c.session.CampaignID, r)
	if err != nil || down || !slices.Contains(r.Conditions, "condition:blinded") {
		return down, err
	}
	return s.losesMover(ctx, c, byID, mover, r, o)
}

// spentFor says the reactor's reaction is spent and the master did not confirm the offer for that.
func spentFor(ctx context.Context, c *combatTx, r playdb.Combatant, o playdb.OpportunityOffer) (bool, error) {
	if !r.ReactionUsed || o.ID == c.offered {
		return false, nil
	}
	rules, err := offerRules(ctx, c, o.ID)
	return !slices.Contains(rules, playv1.MasterRule_MASTER_RULE_REACTION_USED), err
}

// losesMover says a blinded reactor no longer senses the mover: it keeps the offer while it still does on the square the
// mover left; what the mover did after it drops none.
func (s *Service) losesMover(ctx context.Context, c *combatTx, byID map[string]playdb.Combatant, mover, r playdb.Combatant, o playdb.OpportunityOffer) (bool, error) {
	if o.LeftCol != nil {
		mover.GridCol, mover.GridRow = o.LeftCol, o.LeftRow
	}
	mover.Hidden = false
	e, err := s.eyesOf(ctx, c)
	if err != nil {
		return false, err
	}
	if o.LeftCol == nil {
		e.fog = nil // the master offered it by hand: he says who left whose reach
	}
	sheet, err := s.sheetOf(ctx, c.tx, c.session.CampaignID, r)
	if connect.CodeOf(err) == connect.CodeNotFound {
		return true, nil // no sheet, no attack
	}
	return !e.seesMover(r, mover, slices.Collect(maps.Values(byID)), sheet.Senses), err
}

// parseOfferID reads an offer's id: one that is not a UUID is invalid_argument.
func parseOfferID(raw string) (string, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return "", connect.NewError(connect.CodeInvalidArgument, errors.New("opportunity_offer_id must be a UUID"))
	}
	return id.String(), nil
}

// errOfferGone is the aborted of an offer that is not there (the move was
// undone, or the turn passed) or was answered already: the screen reads the
// combat again.
func errOfferGone() error {
	return errFinal("that opportunity offer was answered or is gone")
}

// pendingOffer finds the offer inside the change's transaction: aborted when it
// is not there or not pending.
func pendingOffer(ctx context.Context, c *combatTx, id string) (playdb.OpportunityOffer, error) {
	o, err := c.q.GetOpportunityOffer(ctx, playdb.GetOpportunityOfferParams{EncounterID: c.enc.ID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return o, errOfferGone()
	}
	if err != nil {
		return o, fmt.Errorf("find the opportunity offer: %w", err)
	}
	if o.State != offerPending {
		return o, errOfferGone()
	}
	return o, nil
}

// DeclineOpportunity implements playv1connect.CombatServiceHandler.
func (s *Service) DeclineOpportunity(
	ctx context.Context,
	req *connect.Request[playv1.DeclineOpportunityRequest],
) (*connect.Response[playv1.DeclineOpportunityResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	out, err := s.answerOffer(ctx, m, req.Msg.GetEncounterId(), req.Msg.GetOpportunityOfferId(), req.Msg.GetIdempotencyKey(), offerDeclined)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.DeclineOpportunityResponse{Encounter: out}), nil
}

// SkipOpportunity implements playv1connect.CombatServiceHandler.
func (s *Service) SkipOpportunity(
	ctx context.Context,
	req *connect.Request[playv1.SkipOpportunityRequest],
) (*connect.Response[playv1.SkipOpportunityResponse], error) {
	m, err := authz.RequireCampaignRole(ctx, req.Msg.GetCampaignId(), authz.RoleMaster)
	if err != nil {
		return nil, err
	}
	out, err := s.answerOffer(ctx, m, req.Msg.GetEncounterId(), req.Msg.GetOpportunityOfferId(), req.Msg.GetIdempotencyKey(), offerSkipped)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.SkipOpportunityResponse{Encounter: out}), nil
}

// returnToReach is the 0 hit points rule: an opportunity attack that drops the
// mover to 0 hit points leaves it on the square of its line where it left the
// reach. pendingID is the damage that landed. It returns the mover's state
// before it went back (for the event, which the undo puts back), or nil when the
// damage is not an opportunity attack's. blocked says the mover has no room there
// (a combatant, or for a big one no block free of walls, or the edge): it stays where
// it is, and the master's log says so. The caller checked that the damage dropped the mover
// from above 0 to 0.
func (s *Service) returnToReach(ctx context.Context, c *combatTx, pendingID string, mover playdb.Combatant) (back *moveState, blocked bool, err error) {
	o, err := c.q.GetOpportunityOfferByAttack(ctx, playdb.GetOpportunityOfferByAttackParams{EncounterID: c.enc.ID, AttackPendingID: &pendingID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("find the opportunity offer of the attack: %w", err)
	}
	if o.MoverID != mover.ID || !placed(mover) || o.LeftCol == nil || o.LeftRow == nil { // no square: an offer made by hand
		return nil, false, nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, false, err
	}
	free, err := s.roomBack(ctx, c, cs, mover, grid.Square{Col: int(*o.LeftCol), Row: int(*o.LeftRow)})
	if err != nil || !free {
		return nil, err == nil, err
	}
	before := moveStateIn(cs, mover)
	if err := c.q.SetCombatantMove(ctx, playdb.SetCombatantMoveParams{
		ID: mover.ID, GridCol: o.LeftCol, GridRow: o.LeftRow,
		MovementUsedFt: mover.MovementUsedFt, MovementUsedDft: mover.MovementUsedDft, LastMoveDft: mover.LastMoveDft, CoverMark: mover.CoverMark,
	}); err != nil {
		return nil, false, fmt.Errorf("take the mover back to where it left the reach: %w", err)
	}
	if err := carryRider(ctx, c.q, mover.ID); err != nil {
		return nil, false, err
	}
	return before, false, nil
}

// roomBack says whether the mover can stand on at again (space.Back).
func (s *Service) roomBack(ctx context.Context, c *combatTx, cs []playdb.Combatant, mover playdb.Combatant, at grid.Square) (bool, error) {
	to := spaceOf(cs, mover).MoveTo(at)
	var terrain grid.Terrain
	var err error
	if to.Side > 1 {
		terrain, err = s.terrainOf(ctx, c.tx, c.session.CampaignID, c.enc)
	}
	return err == nil && space.Back(terrain, to, bodiesAround(cs, mover), moverOf(mover)), err
}

// squareTaken says whether a standing combatant other than the mover, its rider or its mount is on a square of to.
func squareTaken(cs []playdb.Combatant, mover playdb.Combatant, to grid.Space) bool {
	return slices.ContainsFunc(bodiesAround(cs, mover), func(b space.Body) bool { return b.Space.Overlaps(to) })
}

// publishReturned tells the streams the mover went back, as a move.
func (s *Service) publishReturned(ctx context.Context, campaignID string, d *encounterData, ev actionEvent) {
	if ev.ReturnedFrom == nil {
		return
	}
	if back, ok := combatantByID(d.cs, ev.Target); ok {
		s.publishCombatantMoved(ctx, campaignID, d.enc, back, squareOfState(ev.ReturnedFrom))
		s.positionChanged(ctx, campaignID, d.enc, back, squareOfState(ev.ReturnedFrom))
		s.publishRideAlong(ctx, campaignID, d, back, squareOfState(ev.ReturnedFrom))
	}
}

// offerWaits puts an offer back to pending, with no attack: the undo of its
// answer. An offer that is gone (the combatant left the fight) is skipped.
func offerWaits(ctx context.Context, c *combatTx, offerID string) error {
	if _, err := c.q.SetOpportunityOfferState(ctx, playdb.SetOpportunityOfferStateParams{ID: offerID, State: offerPending}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("put back the opportunity offer: %w", err)
	}
	return nil
}

// putBackMove puts a combatant back where it stood before the 0 hit points rule
// took it to the square it left the reach at: the undo of that damage. A nil
// state (the damage did not move anyone) and a combatant that is gone do nothing.
func putBackMove(ctx context.Context, c *combatTx, id string, st *moveState) error {
	if st == nil || !st.Placed {
		return nil
	}
	if err := c.q.SetCombatantMove(ctx, playdb.SetCombatantMoveParams{
		ID: id, GridCol: &st.Col, GridRow: &st.Row, MovementUsedFt: st.UsedDFt / 10, MovementUsedDft: st.UsedDFt, LastMoveDft: st.LastDFt, CoverMark: coverOrNone(st.Cover),
	}); err != nil {
		return fmt.Errorf("put the mover back: %w", err)
	}
	return carryRiderBack(ctx, c.q, id, st)
}

func coverOrNone(c string) string {
	if c == "" {
		return "none"
	}
	return c
}

// offerTargets says the combatant is one the offer's attack may name: the mover, or the rider that sits on it (SRD 5.1, "Mounted
// Combat": when the mount provokes, the reactor may hit either of the pair).
func offerTargets(cs []playdb.Combatant, o playdb.OpportunityOffer, id string) bool {
	if o.MoverID == id {
		return true
	}
	rider := riderOf(cs, o.MoverID)
	return rider != nil && rider.ID == id
}
