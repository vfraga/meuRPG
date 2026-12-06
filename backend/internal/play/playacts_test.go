package play

import (
	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/scenariotest"
)

// The acts of the play scenarios' runner, by name.
// An act of a character is made by its player.
// An act of a creature and every master's step is made by the master.
// An act the table lacks fails its scenario.
var playActs = map[string]func(*playRun, scenariotest.ActArgs){
	"attack":              (*playRun).attack,
	"cast":                (*playRun).cast,
	"move":                (*playRun).move,
	"place":               (*playRun).placeAct,
	"stand_up":            (*playRun).standUp,
	"action":              (*playRun).action,
	"hide":                (*playRun).hide,
	"help":                (*playRun).help,
	"ready":               (*playRun).ready,
	"fire_readied":        (*playRun).fireReadied,
	"cancel_readied":      (*playRun).cancelReadied,
	"end_turn":            (*playRun).endTurn,
	"death_save":          (*playRun).deathSave,
	"adjust_hit_points":   (*playRun).adjustHitPoints,
	"adjust_vitals":       (*playRun).adjustVitals,
	"apply_damage":        (*playRun).applyDamage,
	"discard_damage":      (*playRun).discardDamage,
	"set_conditions":      (*playRun).setConditionsAct,
	"set_exhaustion":      (*playRun).setExhaustionAct,
	"add_effect":          (*playRun).addEffect,
	"end_effect":          (*playRun).endEffect,
	"set_door":            (*playRun).setDoor,
	"set_hidden":          (*playRun).setHidden,
	"set_cover":           (*playRun).setCover,
	"offer_opportunity":   (*playRun).offerOpportunity,
	"decline_opportunity": (*playRun).declineOpportunity,
	"skip_opportunity":    (*playRun).skipOpportunity,
	"reveal_hider":        (*playRun).revealHider,
	"confirm_death":       (*playRun).confirmDeath,
	"set_side":            (*playRun).setSide,
	"undo":                (*playRun).undo,
	"spend_hit_die":       (*playRun).spendHitDie,
	"confirm_cast":        (*playRun).confirmCast,
	"rest":                (*playRun).rest,
	"arcane_recovery":     (*playRun).arcaneRecovery,
	"natural_recovery":    (*playRun).naturalRecovery,
	"dawn":                (*playRun).dawn,
	"spend_charges":       (*playRun).spendCharges,
	"roll_last_charge":    (*playRun).rollLastCharge,
	"use_consumable":      (*playRun).useConsumable,
	"inspire":             (*playRun).inspire,
	"advance_time":        (*playRun).advanceTime,
	"attune":              (*playRun).attune,
}

// runAct plays an act and leaves its result in p.actErr: nil for accepted, the refusal otherwise.
func (p *playRun) runAct(a scenariotest.Act) {
	act, ok := playActs[a.Name]
	if !ok {
		playFail("the runner does not play act %s", a.Name)
	}
	p.actErr = nil
	act(p, a.Args)
}

// caller is the user an act of a label is made as: the character's player, or the master.
func (p *playRun) caller(label string) *user {
	if u, ok := p.players[label]; ok {
		return u
	}
	return p.master
}

// refused records the result of a call and says whether it was a refusal.
// The result of an act is its first refusal: a link accepted after it does not clear it.
func (p *playRun) refused(err error) bool {
	if err != nil && p.actErr == nil {
		p.actErr = err
	}
	return err != nil
}

// attack rolls the attack in the app, then the damage of a hit and, for a character's target, its landing.
func (p *playRun) attack(a scenariotest.ActArgs) {
	p.inCombat("attack")
	u := p.caller(a.Who)
	req := &playv1.RollAttackRequest{
		CampaignId: p.camp, EncounterId: p.encID, AttackerId: p.id(a.Who), AttackKey: a.Weapon, TargetId: p.id(a.Target),
		IdempotencyKey: newKey(), Roll: &playv1.RollAttackRequest_RollInApp{RollInApp: true},
		AsReaction: a.AsReaction || a.AnswersOffer != "", ModeReason: a.Reason,
	}
	if a.RollMode != "" {
		req.RollMode = playv1.RollMode(playv1.RollMode_value["ROLL_MODE_"+playUpper(a.RollMode)])
	}
	if a.AnswersOffer != "" {
		req.OpportunityOfferId = p.offerID(a.AnswersOffer, a.Who)
	}
	res, err := u.combat.RollAttack(p.ctx, connect.NewRequest(req))
	if p.refused(err) {
		return
	}
	resp := p.declineHeld(res.Msg.GetHeldRollOffer(), res.Msg)
	p.rolls = append(p.rolls, resp.GetRoll())
	if pd := resp.GetPendingDamage(); pd != nil {
		p.declineReaction(p.labelOf(pd.GetTargetId()), pd)
		p.rollDamage(u, a.Extras, pd)
	}
}

// declineReaction answers a hit that waits for the target's reaction with no.
func (p *playRun) declineReaction(target string, pd *playv1.PendingDamage) {
	if pd.GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_REACTION {
		return
	}
	playCall(p, p.caller(target).combat.DeclineReaction, &playv1.DeclineReactionRequest{
		CampaignId: p.camp, EncounterId: p.encID, PendingDamageId: pd.GetId(), IdempotencyKey: newKey(),
	})
}

// offerID is the opportunity offer the mover's move made to the reactor.
func (p *playRun) offerID(mover, reactor string) string {
	for _, o := range p.encounter().GetOpportunityOffers() {
		if o.GetMoverLabel() == mover && o.GetReactorLabel() == reactor {
			return o.GetId()
		}
	}
	playFail("no opportunity offer of %s to %s", mover, reactor)
	return ""
}

// rollDamage rolls the damage of a hit with the extras alone, and applies each damage that waits for the master.
// It returns the ids of the damages the roll settled.
func (p *playRun) rollDamage(u *user, extras []scenariotest.Extra, pd *playv1.PendingDamage) []string {
	req := &playv1.RollDamageRequest{
		CampaignId: p.camp, EncounterId: p.encID, PendingDamageId: pd.GetId(), IdempotencyKey: newKey(),
		Roll: &playv1.RollDamageRequest_RollInApp{RollInApp: true}, ExtrasChosen: true, SelectedExtras: selectedExtras(extras),
	}
	res, err := u.combat.RollDamage(p.ctx, connect.NewRequest(req))
	if p.refused(err) {
		return nil
	}
	var settled []string
	for _, d := range append([]*playv1.PendingDamage{res.Msg.GetPendingDamage()}, res.Msg.GetCastPendingDamages()...) {
		settled = append(settled, d.GetId())
		p.applyIfRolled(d)
	}
	return settled
}

// applyIfRolled has the master apply a rolled damage that waits for him.
func (p *playRun) applyIfRolled(d *playv1.PendingDamage) {
	if d.GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED {
		return
	}
	_, err := p.master.combat.ApplyPendingDamage(p.ctx, connect.NewRequest(&playv1.ApplyPendingDamageRequest{
		CampaignId: p.camp, EncounterId: p.encID, PendingDamageId: d.GetId(), IdempotencyKey: newKey(),
	}))
	p.refused(err)
}

func selectedExtras(extras []scenariotest.Extra) []*playv1.SelectedExtra {
	out := []*playv1.SelectedExtra{}
	for _, e := range extras {
		x := &playv1.SelectedExtra{Key: e.Key}
		if e.Slot != nil {
			x.SlotLevel, x.Pact = int32Of(e.Slot.Level), e.Slot.Pact
		}
		out = append(out, x)
	}
	return out
}

// declineHeld answers every held roll question with no and returns the attack the last answer gave, or the one given.
func (p *playRun) declineHeld(offer *playv1.HeldRollOffer, attack *playv1.RollAttackResponse) *playv1.RollAttackResponse {
	p.declineHeldWith(offer, func(answer *playv1.AnswerHeldRollResponse) {
		if r := answer.GetAttack(); r != nil {
			attack = r
		}
	})
	return attack
}

// declineHeldWith answers every held roll question with no and gives each answer to take, to read the roll from its result.
func (p *playRun) declineHeldWith(offer *playv1.HeldRollOffer, take func(*playv1.AnswerHeldRollResponse)) {
	for offer != nil {
		p.h.afterThePlayersChance()
		req := &playv1.AnswerHeldRollRequest{CampaignId: p.camp, HoldId: offer.GetHoldId(), IdempotencyKey: newKey()}
		declineInto(req, offer)
		answer := playCall(p, p.master.resource.AnswerHeldRoll, req)
		p.held++
		take(answer)
		offer = answer.GetNext()
	}
}

// declineInto sets the answer that uses nothing, for the question of the offer.
func declineInto(req *playv1.AnswerHeldRollRequest, offer *playv1.HeldRollOffer) {
	switch offer.GetQuestion().(type) {
	case *playv1.HeldRollOffer_Lucky:
		req.Answer = &playv1.AnswerHeldRollRequest_Lucky{Lucky: &playv1.LuckyAnswer{}}
		return
	case *playv1.HeldRollOffer_Die:
		req.Answer = &playv1.AnswerHeldRollRequest_Die{Die: &playv1.DieAnswer{}}
		return
	case *playv1.HeldRollOffer_Indomitable:
		req.Answer = &playv1.AnswerHeldRollRequest_Indomitable{Indomitable: &playv1.IndomitableAnswer{}}
		return
	case *playv1.HeldRollOffer_StrokeOfLuck:
		req.Answer = &playv1.AnswerHeldRollRequest_StrokeOfLuck{StrokeOfLuck: &playv1.StrokeOfLuckAnswer{}}
		return
	case *playv1.HeldRollOffer_Reroll:
		req.Answer = &playv1.AnswerHeldRollRequest_Reroll{Reroll: &playv1.RerollAnswer{}}
		return
	case *playv1.HeldRollOffer_CuttingWords:
		req.Answer = &playv1.AnswerHeldRollRequest_CuttingWords{CuttingWords: &playv1.CuttingWordsAnswer{}}
		return
	}
	playFail("the runner cannot decline the held roll %v", offer.GetKind())
}

func (p *playRun) standUp(a scenariotest.ActArgs) {
	p.inCombat("stand_up")
	_, err := p.caller(a.Who).combat.StandUp(p.ctx, connect.NewRequest(&playv1.StandUpRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(a.Who), IdempotencyKey: newKey(),
	}))
	p.refused(err)
}

func (p *playRun) endTurn(a scenariotest.ActArgs) {
	p.inCombat("end_turn")
	_, err := p.caller(a.Who).combat.EndTurn(p.ctx, connect.NewRequest(&playv1.EndTurnRequest{
		CampaignId: p.camp, EncounterId: p.encID, IdempotencyKey: newKey(), ExpectedCombatantId: p.id(a.Who),
	}))
	p.refused(err)
}
