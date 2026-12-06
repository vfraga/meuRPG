package play

import (
	"maps"
	"slices"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/scenariotest"
)

// The acts of a combat that move, cast, ready or take an action, and the master's steps on a combat.
// An act that has no form outside a combat fails there.

// inCombat fails an act that has no combat to be played in.
func (p *playRun) inCombat(act string) {
	if p.encID == "" {
		playFail("the act %s needs a combat", act)
	}
}

// playEnum is the member of an enum a word names, as the enum writes it.
func playEnum[E ~int32](values map[string]int32, prefix, word string) E {
	v, ok := values[prefix+playUpper(word)]
	if !ok {
		playFail("%q is no %s", word, prefix)
	}
	return E(v)
}

// castInCombat casts the spell, then rolls and lands the damage of each hit.
func (p *playRun) castInCombat(a scenariotest.ActArgs) {
	if len(a.Targets) > 1 {
		playFail("a cast with several targets is not played")
	}
	u := p.caller(a.Who)
	req := &playv1.CastSpellRequest{
		CampaignId: p.camp, EncounterId: p.encID, CasterId: p.id(a.Who), SpellKey: a.Spell, IdempotencyKey: newKey(),
		Roll: &playv1.CastSpellRequest_RollInApp{RollInApp: true},
	}
	if a.Slot != nil {
		req.Slot = &playv1.SpellSlot{Level: int32Of(a.Slot.Level), Pact: a.Slot.Pact}
	}
	for _, t := range a.Targets {
		req.Targets = append(req.Targets, &playv1.SpellTarget{CombatantId: p.id(t.Label), Darts: int32Of(t.Darts)})
	}
	if a.Origin != nil {
		req.Area = &playv1.CastSpellRequest_Origin{Origin: &playv1.SpellOrigin{Col: int32Of(a.Origin[0]), Row: int32Of(a.Origin[1])}}
	}
	res, err := u.combat.CastSpell(p.ctx, connect.NewRequest(req))
	if p.refused(err) {
		return
	}
	cast := res.Msg
	if cast.GetHeldRollOffer() != nil {
		cast = p.declineHeldCast(cast.GetHeldRollOffer(), cast)
	}
	p.keepCast(a.Who, cast.GetCast())
	p.landCast(u, cast.GetCast().GetPendingDamages())
}

// keepCast keeps the spell attack roll each target of a cast rolled.
// The saving throws are read from the combat log, which shows the master the dice of every target.
func (p *playRun) keepCast(caster string, cast *playv1.SpellCast) {
	for _, t := range cast.GetTargets() {
		if t.GetAttackRoll() != nil {
			p.rolls = append(p.rolls, &playv1.AttackRoll{
				AttackerId: p.id(caster), TargetId: t.GetCombatantId(), D20: t.GetAttackRoll(), Outcome: t.GetOutcome(), Mode: t.GetAttackMode(),
			})
		}
	}
}

// declineHeldCast answers every held roll question of a cast with no and returns the cast the last answer gave.
func (p *playRun) declineHeldCast(offer *playv1.HeldRollOffer, cast *playv1.CastSpellResponse) *playv1.CastSpellResponse {
	p.declineHeldWith(offer, func(answer *playv1.AnswerHeldRollResponse) {
		if r := answer.GetSpellCast(); r != nil {
			cast = r
		}
	})
	return cast
}

// landCast rolls the damage of each pending damage of a cast that an earlier roll did not settle.
func (p *playRun) landCast(u *user, pendings []*playv1.PendingDamage) {
	settled := map[string]bool{}
	for _, pd := range pendings {
		if settled[pd.GetId()] {
			continue
		}
		p.declineReaction(p.labelOf(pd.GetTargetId()), pd)
		for _, id := range p.rollDamage(u, nil, pd) {
			settled[id] = true
		}
	}
}

// move walks, jumps long or jumps high as the combatant's player, then declines each opportunity offer the move made
// that no later step of the side answers.
func (p *playRun) move(a scenariotest.ActArgs) {
	p.inCombat("move")
	req := &playv1.MoveCombatantRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(a.Who), IdempotencyKey: newKey(),
		JumpHeightDft: int32Of(a.HeightDft),
	}
	if a.Jump != "" {
		req.Jump = playEnum[playv1.JumpKind](playv1.JumpKind_value, "JUMP_KIND_", a.Jump)
	}
	if a.To != nil {
		req.Col, req.Row = int32Of(a.To[0]), int32Of(a.To[1])
	} else if a.Jump != "high" {
		playFail("the move of %s names no square", a.Who)
	}
	known := p.offersOf(a.Who)
	_, err := p.caller(a.Who).combat.MoveCombatant(p.ctx, connect.NewRequest(req))
	if p.refused(err) {
		return
	}
	made := p.offersOf(a.Who)
	for _, id := range slices.Sorted(maps.Keys(made)) {
		if _, old := known[id]; !old && !answersOffer(p.later, a.Who, made[id]) {
			p.declineOffer(id, made[id])
		}
	}
}

// answersOffer says whether a later step names the mover and the reactor of an offer to answer it: the reactor's
// decline, the master's skip or the reactor's attack that answers the offer.
func answersOffer(later []scenariotest.Act, mover, reactor string) bool {
	for _, step := range later {
		a := step.Args
		switch step.Name {
		case "decline_opportunity", "skip_opportunity":
			if a.Mover == mover && a.Reactor == reactor {
				return true
			}
		case "attack":
			if a.AnswersOffer == mover && a.Who == reactor {
				return true
			}
		}
	}
	return false
}

// offersOf are the opportunity offers that wait for the mover's label, by id, to the reactor's label.
func (p *playRun) offersOf(mover string) map[string]string {
	out := map[string]string{}
	for _, o := range p.encounter().GetOpportunityOffers() {
		if o.GetMoverLabel() == mover {
			out[o.GetId()] = o.GetReactorLabel()
		}
	}
	return out
}

// declineOffer has the offer's reactor decline it.
func (p *playRun) declineOffer(id, reactor string) {
	playCall(p, p.caller(reactor).combat.DeclineOpportunity, &playv1.DeclineOpportunityRequest{
		CampaignId: p.camp, EncounterId: p.encID, OpportunityOfferId: id, IdempotencyKey: newKey(),
	})
}

// placeAct has the master put a combatant on a square: forced, free and out of turn.
func (p *playRun) placeAct(a scenariotest.ActArgs) {
	p.inCombat("place")
	if a.To == nil {
		playFail("the place of %s names no square", a.Who)
	}
	_, err := p.master.combat.MoveCombatant(p.ctx, connect.NewRequest(&playv1.MoveCombatantRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(a.Who), IdempotencyKey: newKey(),
		Col: int32Of(a.To[0]), Row: int32Of(a.To[1]), Forced: true,
	}))
	p.refused(err)
}

// action takes a standard or feature action, rolled in the app.
func (p *playRun) action(a scenariotest.ActArgs) {
	p.inCombat("action")
	_, err := p.caller(a.Who).combat.TakeAction(p.ctx, connect.NewRequest(&playv1.TakeActionRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(a.Who), ActionKey: a.Key, IdempotencyKey: newKey(),
		Roll: &playv1.TakeActionRequest_RollInApp{RollInApp: true},
	}))
	p.refused(err)
}

// help takes the Help action: for an ally's check or for an attack on a target.
func (p *playRun) help(a scenariotest.ActArgs) {
	p.inCombat("help")
	req := &playv1.HelpRequest{
		CampaignId: p.camp, EncounterId: p.encID, IdempotencyKey: newKey(), CombatantId: p.id(a.Who),
		Kind: playEnum[playv1.HelpKind](playv1.HelpKind_value, "HELP_KIND_", a.Kind), TaskKey: a.Task,
	}
	if a.Ally != "" {
		req.AllyId = p.id(a.Ally)
	}
	if a.Target != "" {
		req.TargetId = p.id(a.Target)
	}
	_, err := p.caller(a.Who).contests.Help(p.ctx, connect.NewRequest(req))
	p.refused(err)
}

// ready readies an action for the trigger.
func (p *playRun) ready(a scenariotest.ActArgs) {
	p.inCombat("ready")
	req := &playv1.ReadyActionRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(a.Who), IdempotencyKey: newKey(), TriggerText: a.Trigger,
		Kind: playEnum[playv1.ReadiedKind](playv1.ReadiedKind_value, "READIED_KIND_", a.Kind), ActionKey: a.Action, SpellKey: a.Spell,
	}
	if a.Target != "" {
		req.TargetCombatantId = p.id(a.Target)
	}
	if a.Slot != nil {
		req.SlotLevel = int32Of(a.Slot.Level)
	}
	_, err := p.caller(a.Who).ready.ReadyAction(p.ctx, connect.NewRequest(req))
	p.refused(err)
}

// readiedOf is the id of the action the combatant holds.
func (p *playRun) readiedOf(label string) string {
	id := p.combatant(label).GetReadied().GetId()
	if id == "" {
		playFail("%s holds no readied action", label)
	}
	return id
}

// fireReadied has the master fire the action the combatant holds: the app lets only the master do it.
func (p *playRun) fireReadied(a scenariotest.ActArgs) {
	p.inCombat("fire_readied")
	_, err := p.master.ready.FireReadied(p.ctx, connect.NewRequest(&playv1.FireReadiedRequest{
		CampaignId: p.camp, EncounterId: p.encID, ReadiedId: p.readiedOf(a.Who), IdempotencyKey: newKey(),
	}))
	p.refused(err)
}

func (p *playRun) cancelReadied(a scenariotest.ActArgs) {
	p.inCombat("cancel_readied")
	_, err := p.caller(a.Who).ready.CancelReadied(p.ctx, connect.NewRequest(&playv1.CancelReadiedRequest{
		CampaignId: p.camp, EncounterId: p.encID, ReadiedId: p.readiedOf(a.Who), IdempotencyKey: newKey(),
	}))
	p.refused(err)
}
