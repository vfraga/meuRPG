package play

import (
	"context"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/reach"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// opportunityOffers lists the pending offers as the caller may see them (RN-10,
// RN-20): the master all, with names; a player the offers of the reactors they
// control (to answer) and the ones on a combatant of theirs, the reactor named
// only when they see it. Nobody else gets any.
func (s *Service) opportunityOffers(ctx context.Context, m authz.Membership, d *encounterData, v combatViewer) ([]*playv1.OpportunityOffer, error) {
	if d.enc.Status != statusActive {
		return nil, nil
	}
	pending, err := s.queries.ListPendingOpportunityOffers(ctx, d.enc.ID)
	if err != nil {
		return nil, s.dbError(ctx, "list the opportunity offers", err)
	}
	var out []*playv1.OpportunityOffer
	for _, o := range pending {
		if offer, ok := s.offerForViewer(ctx, m, d, v, o); ok {
			out = append(out, offer)
		}
	}
	return out, nil
}

// offerForViewer is one pending offer as v reads it, or false when it is not v's
// to know.
func (s *Service) offerForViewer(ctx context.Context, m authz.Membership, d *encounterData, v combatViewer, o playdb.OpportunityOffer) (*playv1.OpportunityOffer, bool) {
	mover, ok1 := combatantByID(d.cs, o.MoverID)
	reactor, ok2 := combatantByID(d.cs, o.ReactorID)
	// The mover is judged on the square it left: a retreating NPC the player saw
	// leave still has the offer for their reactor, though they do not see it now.
	var ground grid.Terrain
	if ok1 {
		ground = s.groundNow(ctx, m.CampaignID, d.enc, spreadOf(nil, mover, false))
		mover = offerMoverFor(ground, d.cs, v, mover, o)
	}
	if !ok1 || !ok2 || !v.seesAtOffer(ground, mover, o) {
		return nil, false
	}
	answers := v.master || v.owns(reactor)
	if !answers && !v.owns(mover) {
		return nil, false
	}
	offer := &playv1.OpportunityOffer{Id: o.ID, MoverId: mover.ID, MoverLabel: mover.Label, ForYou: answers}
	if o.Jumped {
		offer.Jump = playv1.JumpKind_JUMP_KIND_LONG
	}
	if v.sees(reactor) {
		offer.ReactorId, offer.ReactorLabel = reactor.ID, reactor.Label
	}
	if answers {
		offer.LeftCol, offer.LeftRow = conv.OrZero(o.LeftCol), conv.OrZero(o.LeftRow)
		offer.ByHand = o.LeftCol == nil
		offer.Attacks = s.reactorMeleeAttacks(ctx, m.CampaignID, reactor)
	}
	return offer, true
}

// reactorMeleeAttacks are the melee attacks the reactor could answer with; a sheet that
// cannot be read lists none.
func (s *Service) reactorMeleeAttacks(ctx context.Context, campaignID string, reactor playdb.Combatant) []*playv1.OpportunityAttack {
	sheet, err := s.sheetOf(ctx, nil, campaignID, reactor)
	if err != nil {
		return nil
	}
	var out []*playv1.OpportunityAttack
	for _, a := range sheet.Attacks {
		if reach.Opportunity(a) {
			out = append(out, &playv1.OpportunityAttack{Key: a.Key, NamePt: a.Name})
		}
	}
	return out
}

// markProvokes fills, on each square a move can reach, the reactors it would let
// attack, for the squares the caller's screen warns about. Only reactors the
// viewer sees (RN-10): a hidden one is never named. Nothing off the mover's turn
// (a placement offers nothing) and nothing after Disengage. Only the master's warning
// asks who senses the mover: a player's tells nothing of senses, hides or invisibility.
func (s *Service) markProvokes(ctx context.Context, m authz.Membership, enc playdb.Encounter, cs []playdb.Combatant, who playdb.Combatant, v combatViewer, f *fogSight, ground grid.Terrain, out *playv1.GetMoveOptionsResponse) error {
	if !actsNow(enc, who) || len(out.Reachable) == 0 {
		return nil
	}
	reactors, err := s.opportunityReactors(ctx, nil, m.CampaignID, cs, who, &v, out.DraggingCombatantId)
	if err != nil || len(reactors) == 0 {
		return err
	}
	if v.exact() {
		e, err := readEyes(ctx, s.queries, enc, f)
		if err != nil {
			return err
		}
		reactors = slices.DeleteFunc(reactors, func(r candidate) bool { return !e.seesMover(r.who, who, cs, r.sheet.Senses) })
	}
	for _, r := range out.Reachable {
		for _, p := range provokedBy(ground, reactors, spaceOf(cs, who), grid.Square{Col: int(r.Col), Row: int(r.Row)}) {
			r.ProvokesReactorIds = append(r.ProvokesReactorIds, p.reactor.ID)
		}
	}
	return nil
}

// offerMoverFor is the mover of an offer as the viewer reads it: a mount the player does not see leaves them its rider, when they see that
// (RN-10), so the offer is the rider's.
func offerMoverFor(ground grid.Terrain, cs []playdb.Combatant, v combatViewer, mover playdb.Combatant, o playdb.OpportunityOffer) playdb.Combatant {
	if v.seesAtOffer(ground, mover, o) {
		return mover
	}
	if rider := riderOf(cs, mover.ID); rider != nil && v.seesAtOffer(ground, *rider, o) {
		return *rider
	}
	return mover
}
