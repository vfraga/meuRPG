package play

import (
	"strings"

	"connectrpc.com/connect"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/scenariotest"
)

// The acts of the master's steps and the hide and death save acts, which the table of acts holds.

// effectDuration is the duration an act names, as the call takes it; nil is the effect's own default.
func (p *playRun) effectDuration(d *scenariotest.EffectDuration) *playv1.EffectDurationChoice {
	if d == nil {
		return nil
	}
	kind, ok := playv1.EffectDurationKind_value["EFFECT_DURATION_KIND_"+strings.ToUpper(d.Kind)]
	if !ok {
		playFail("the duration %q is no kind of effect duration", d.Kind)
	}
	choice := &playv1.EffectDurationChoice{Kind: playv1.EffectDurationKind(kind), Rounds: int32Of(d.Rounds)}
	if d.Anchor != "" {
		choice.AnchorCombatantId = p.id(d.Anchor)
	}
	return choice
}

// addEffect adds a lasting effect: to combatants in a combat, to characters outside one.
func (p *playRun) addEffect(a scenariotest.ActArgs) {
	if p.encID == "" {
		p.addCharacterEffect(a)
		return
	}
	req := &playv1.AddLastingEffectRequest{
		CampaignId: p.camp, EncounterId: p.encID, IdempotencyKey: newKey(), CatalogKey: a.Key, Duration: p.effectDuration(a.Duration),
	}
	for _, t := range a.Targets {
		req.TargetIds = append(req.TargetIds, p.id(t.Label))
	}
	if a.Caster != "" {
		req.CasterId = p.id(a.Caster)
	}
	_, err := p.master.lasting.AddLastingEffect(p.ctx, connect.NewRequest(req))
	p.refused(err)
}

// addCharacterEffect adds the effect to characters: the effect has no caster there.
func (p *playRun) addCharacterEffect(a scenariotest.ActArgs) {
	if a.Caster != "" {
		playFail("an effect on a character outside a combat has no caster, not %s", a.Caster)
	}
	req := &playv1.AddCharacterEffectRequest{CampaignId: p.camp, IdempotencyKey: newKey(), CatalogKey: a.Key}
	for _, t := range a.Targets {
		req.CharacterIds = append(req.CharacterIds, p.chars[t.Label].GetId())
	}
	if d := a.Duration; d != nil {
		kind, ok := playv1.EffectDurationKind_value["EFFECT_DURATION_KIND_"+strings.ToUpper(d.Kind)]
		if !ok {
			playFail("the duration %q is no kind of effect duration", d.Kind)
		}
		req.DurationKind, req.Seconds = playv1.EffectDurationKind(kind), int32Of(d.Seconds)
	}
	_, err := p.master.lasting.AddCharacterEffect(p.ctx, connect.NewRequest(req))
	p.refused(err)
}

// setDoor paints the door of a square; none clears it.
func (p *playRun) setDoor(a scenariotest.ActArgs) {
	p.inCombat("set_door")
	if a.At == nil {
		playFail("set_door needs at")
	}
	var value int32
	if a.State != "none" {
		var ok bool
		if value, ok = mapsv1.DoorState_value["DOOR_STATE_"+strings.ToUpper(a.State)]; !ok {
			playFail("the door state %q is unknown", a.State)
		}
	}
	p.paint(layerPaint{mapsv1.MapLayer_MAP_LAYER_DOORS, value, [][2]int{*a.At}})
}

// hide rolls the hider's Stealth check in the app, then the master applies it.
func (p *playRun) hide(a scenariotest.ActArgs) {
	p.inCombat("hide")
	res, err := p.caller(a.Who).contests.Hide(p.ctx, connect.NewRequest(&playv1.HideRequest{
		CampaignId: p.camp, EncounterId: p.encID, IdempotencyKey: newKey(), CombatantId: p.id(a.Who), ActionKey: a.Key,
		Roll: &playv1.CheckRollInput{Roll: &playv1.CheckRollInput_RollInApp{RollInApp: true}},
	}))
	if p.refused(err) {
		return
	}
	attempt := res.Msg.GetAttempt()
	p.declineHeldWith(res.Msg.GetHeldRollOffer(), func(answer *playv1.AnswerHeldRollResponse) {
		if h := answer.GetHide().GetAttempt(); h != nil {
			attempt = h
		}
	})
	if attempt == nil {
		playFail("the Stealth check of %s gave no attempt", a.Who)
	}
	p.checks = append(p.checks, ownedRoll[*playv1.CheckRoll]{a.Who, attempt.GetRoll()})
	_, err = p.master.contests.ResolveHide(p.ctx, connect.NewRequest(&playv1.ResolveHideRequest{
		CampaignId: p.camp, EncounterId: p.encID, IdempotencyKey: newKey(), AttemptId: attempt.GetId(),
	}))
	p.refused(err)
}

// deathSave rolls the death save of a character at 0 hit points in the app.
func (p *playRun) deathSave(a scenariotest.ActArgs) {
	p.inCombat("death_save")
	res, err := p.caller(a.Who).combat.RollDeathSave(p.ctx, connect.NewRequest(&playv1.RollDeathSaveRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(a.Who), IdempotencyKey: newKey(),
		Roll: &playv1.RollDeathSaveRequest_RollInApp{RollInApp: true},
	}))
	if p.refused(err) {
		return
	}
	save := res.Msg.GetDeathSave()
	p.declineHeldWith(res.Msg.GetHeldRollOffer(), func(answer *playv1.AnswerHeldRollResponse) {
		if d := answer.GetDeathSave().GetDeathSave(); d != nil {
			save = d
		}
	})
	if save == nil {
		playFail("the death save of %s gave no roll", a.Who)
	}
	p.saves = append(p.saves, ownedRoll[*playv1.DeathSave]{a.Who, save})
}

// setConditionsAct replaces the combatant's conditions with the list.
func (p *playRun) setConditionsAct(a scenariotest.ActArgs) {
	p.inCombat("set_conditions")
	_, err := p.master.combat.SetCombatantConditions(p.ctx, connect.NewRequest(&playv1.SetCombatantConditionsRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(a.Who), IdempotencyKey: newKey(),
		Conditions: &playv1.ConditionList{Keys: a.Conditions},
	}))
	p.refused(err)
}

// adjustVitals is the master's correction of a character's vitals.
func (p *playRun) adjustVitals(a scenariotest.ActArgs) {
	req := vitalsRequest(scenariotest.PartyMember{Label: a.Who, HP: a.HP, TempHP: a.TempHP, Spent: a.Spent})
	if req == nil {
		playFail("adjust_vitals of %s names no hit points, temporary hit points or spent count", a.Who)
	}
	req.CampaignId, req.CharacterId, req.IdempotencyKey = p.camp, p.chars[a.Who].GetId(), newKey()
	req.ExpectedRevision = p.revision(req.CharacterId)
	_, err := p.master.play.AdjustCharacterVitals(p.ctx, connect.NewRequest(req))
	p.refused(err)
}

// spendHitDie spends one hit die of the character, rolled in the app, and keeps what it gave.
func (p *playRun) spendHitDie(a scenariotest.ActArgs) {
	res, err := p.caller(a.Who).resource.SpendHitDice(p.ctx, connect.NewRequest(&playv1.SpendHitDiceRequest{
		CampaignId: p.camp, CharacterId: p.chars[a.Who].GetId(), Faces: int32Of(a.Sides), IdempotencyKey: newKey(),
		Roll: &playv1.SpendHitDiceRequest_RollInApp{RollInApp: true},
	}))
	if p.refused(err) {
		return
	}
	p.hitDie = &ownedRoll[*playv1.SpendHitDiceResponse]{a.Who, res.Msg}
}
