package play

import (
	"maps"
	"slices"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/scenariotest"
)

// The master's steps on a combat that the first table of master acts does not hold.

// adjustHitPoints is the master's change of a creature's hit points.
func (p *playRun) adjustHitPoints(a scenariotest.ActArgs) {
	p.inCombat("adjust_hit_points")
	req := &playv1.AdjustCombatantHitPointsRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(a.Who), IdempotencyKey: newKey(), HitPointsTemporary: int32Ptr(a.Temp),
	}
	switch {
	case a.Damage != nil:
		req.Change = &playv1.AdjustCombatantHitPointsRequest_Damage{Damage: int32Of(*a.Damage)}
	case a.Heal != nil:
		req.Change = &playv1.AdjustCombatantHitPointsRequest_Heal{Heal: int32Of(*a.Heal)}
	case a.Set != nil:
		req.Change = &playv1.AdjustCombatantHitPointsRequest_HitPoints{HitPoints: int32Of(*a.Set)}
	default:
		playFail("adjust_hit_points of %s names no damage, heal or set", a.Who)
	}
	_, err := p.master.combat.AdjustCombatantHitPoints(p.ctx, connect.NewRequest(req))
	p.refused(err)
}

// pendingOn is the one damage on the target that has not landed or been dropped, as the master reads it.
// Two such damages, or a turn that cannot be read, fail the run.
func (p *playRun) pendingOn(target string) *playv1.PendingDamage {
	want := p.id(target)
	found := map[string]*playv1.PendingDamage{}
	for _, label := range slices.Sorted(maps.Keys(p.ids)) {
		res := playCall(p, p.master.combat.GetTurnOptions, &playv1.GetTurnOptionsRequest{
			CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(label),
		})
		for _, pd := range res.GetPendingDamages() {
			if pd.GetTargetId() == want && waiting(pd.GetStatus()) {
				found[pd.GetId()] = pd
			}
		}
	}
	if len(found) != 1 {
		playFail("%d damages wait on %s, want one", len(found), target)
	}
	return found[slices.Sorted(maps.Keys(found))[0]]
}

func waiting(s playv1.PendingDamageStatus) bool {
	switch s {
	case playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL,
		playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED,
		playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_REACTION:
		return true
	}
	return false
}

// applyDamage applies the damage that waits on the target: its rolled amount, or the master's number.
func (p *playRun) applyDamage(a scenariotest.ActArgs) {
	p.inCombat("apply_damage")
	_, err := p.master.combat.ApplyPendingDamage(p.ctx, connect.NewRequest(&playv1.ApplyPendingDamageRequest{
		CampaignId: p.camp, EncounterId: p.encID, PendingDamageId: p.pendingOn(a.Target).GetId(), IdempotencyKey: newKey(), Amount: int32Ptr(a.Amount),
	}))
	p.refused(err)
}

func (p *playRun) discardDamage(a scenariotest.ActArgs) {
	p.inCombat("discard_damage")
	_, err := p.master.combat.DiscardPendingDamage(p.ctx, connect.NewRequest(&playv1.DiscardPendingDamageRequest{
		CampaignId: p.camp, EncounterId: p.encID, PendingDamageId: p.pendingOn(a.Target).GetId(), IdempotencyKey: newKey(),
	}))
	p.refused(err)
}

// setExhaustionAct sets the exhaustion level of a combatant.
func (p *playRun) setExhaustionAct(a scenariotest.ActArgs) {
	if a.Level == nil {
		playFail("set_exhaustion of %s names no level", a.Who)
	}
	if p.encID == "" {
		p.setCharacterExhaustion(a)
		return
	}
	_, err := p.master.lasting.SetExhaustion(p.ctx, connect.NewRequest(&playv1.SetExhaustionRequest{
		CampaignId: p.camp, EncounterId: p.encID, IdempotencyKey: newKey(), Level: int32Of(*a.Level),
		Subject: &playv1.SetExhaustionRequest_CombatantId{CombatantId: p.id(a.Who)},
	}))
	p.refused(err)
}

// endEffect ends the lasting effect of the key on each target.
func (p *playRun) endEffect(a scenariotest.ActArgs) {
	if p.encID == "" {
		p.endCharacterEffect(a)
		return
	}
	if len(a.Targets) == 0 {
		playFail("end_effect %s names no target", a.Key)
	}
	for _, t := range a.Targets {
		id := p.effectIDOf(t.Label, a.Key)
		_, err := p.master.lasting.EndLastingEffect(p.ctx, connect.NewRequest(&playv1.EndLastingEffectRequest{
			CampaignId: p.camp, EncounterId: p.encID, IdempotencyKey: newKey(), EffectId: id,
			Scope: playv1.EffectEndScope_EFFECT_END_SCOPE_THIS,
		}))
		if p.refused(err) {
			return
		}
	}
}

// effectIDOf is the id of the effect of the key on the combatant.
func (p *playRun) effectIDOf(label, key string) string {
	for _, e := range p.combatant(label).GetEffects() {
		if e.GetSourceKey() == key {
			return e.GetId()
		}
	}
	playFail("%s has no effect %s", label, key)
	return ""
}

func (p *playRun) setHidden(a scenariotest.ActArgs) {
	p.inCombat("set_hidden")
	if a.Hidden == nil {
		playFail("set_hidden of %s names no hidden", a.Who)
	}
	_, err := p.master.combat.SetCombatantHidden(p.ctx, connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(a.Who), IdempotencyKey: newKey(), Hidden: *a.Hidden,
	}))
	p.refused(err)
}

func (p *playRun) setCover(a scenariotest.ActArgs) {
	p.inCombat("set_cover")
	_, err := p.master.combat.SetCombatantCover(p.ctx, connect.NewRequest(&playv1.SetCombatantCoverRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(a.Who), IdempotencyKey: newKey(),
		Cover: playEnum[playv1.CoverDegree](playv1.CoverDegree_value, "COVER_DEGREE_", a.Degree),
	}))
	p.refused(err)
}

func (p *playRun) setSide(a scenariotest.ActArgs) {
	p.inCombat("set_side")
	_, err := p.master.combat.SetCombatantSide(p.ctx, connect.NewRequest(&playv1.SetCombatantSideRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(a.Who), IdempotencyKey: newKey(),
		Side: playEnum[playv1.CombatantSide](playv1.CombatantSide_value, "COMBATANT_SIDE_", a.Side),
	}))
	p.refused(err)
}

// offerOpportunity has the master make an opportunity offer by hand.
func (p *playRun) offerOpportunity(a scenariotest.ActArgs) {
	p.inCombat("offer_opportunity")
	_, err := p.master.combat.OfferOpportunity(p.ctx, connect.NewRequest(&playv1.OfferOpportunityRequest{
		CampaignId: p.camp, EncounterId: p.encID, IdempotencyKey: newKey(), MoverId: p.id(a.Mover), ReactorId: p.id(a.Reactor),
	}))
	p.refused(err)
}

// declineOpportunity has the reactor's player decline the offer the mover's move made to it.
func (p *playRun) declineOpportunity(a scenariotest.ActArgs) {
	p.inCombat("decline_opportunity")
	_, err := p.caller(a.Reactor).combat.DeclineOpportunity(p.ctx, connect.NewRequest(&playv1.DeclineOpportunityRequest{
		CampaignId: p.camp, EncounterId: p.encID, OpportunityOfferId: p.offerID(a.Mover, a.Reactor), IdempotencyKey: newKey(),
	}))
	p.refused(err)
}

// skipOpportunity has the master skip the offer the mover's move made to the reactor.
func (p *playRun) skipOpportunity(a scenariotest.ActArgs) {
	p.inCombat("skip_opportunity")
	_, err := p.master.combat.SkipOpportunity(p.ctx, connect.NewRequest(&playv1.SkipOpportunityRequest{
		CampaignId: p.camp, EncounterId: p.encID, OpportunityOfferId: p.offerID(a.Mover, a.Reactor), IdempotencyKey: newKey(),
	}))
	p.refused(err)
}

func (p *playRun) revealHider(a scenariotest.ActArgs) {
	p.inCombat("reveal_hider")
	_, err := p.master.contests.RevealHider(p.ctx, connect.NewRequest(&playv1.RevealHiderRequest{
		CampaignId: p.camp, EncounterId: p.encID, IdempotencyKey: newKey(), CombatantId: p.id(a.Who),
	}))
	p.refused(err)
}

func (p *playRun) confirmDeath(a scenariotest.ActArgs) {
	p.inCombat("confirm_death")
	_, err := p.master.combat.ConfirmDeath(p.ctx, connect.NewRequest(&playv1.ConfirmDeathRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(a.Who), IdempotencyKey: newKey(),
	}))
	p.refused(err)
}

// undo takes back the last action the log says can be undone.
func (p *playRun) undo(scenariotest.ActArgs) {
	p.inCombat("undo")
	log := playCall(p, p.master.combat.ListCombatLog, &playv1.ListCombatLogRequest{CampaignId: p.camp, EncounterId: p.encID})
	_, err := p.master.combat.UndoLastAction(p.ctx, connect.NewRequest(&playv1.UndoLastActionRequest{
		CampaignId: p.camp, EncounterId: p.encID, ExpectedEventId: log.GetUndoableEventId(), IdempotencyKey: newKey(),
	}))
	p.refused(err)
}
