package play

import (
	"maps"
	"slices"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/scenariotest"
)

// The acts outside a combat: casts, rests, items, inspiration, game time and the master's steps on characters.
// A character's act is made by its player, the master's steps and the rest by the master.

// cast casts the spell: in a combat on the combatant, outside one on the character.
func (p *playRun) cast(a scenariotest.ActArgs) {
	if p.encID == "" {
		p.castOutside(a)
		return
	}
	p.castInCombat(a)
}

// castOutside casts a spell with no combat; one that takes time waits for confirm_cast.
func (p *playRun) castOutside(a scenariotest.ActArgs) {
	req := &playv1.CastSpellOutsideCombatRequest{
		CampaignId: p.camp, CasterCharacterId: p.chars[a.Who].GetId(), SpellKey: a.Spell, AsRitual: a.AsRitual,
		IdempotencyKey: newKey(), Roll: &playv1.CastSpellOutsideCombatRequest_RollInApp{RollInApp: true},
	}
	if a.Slot != nil {
		req.Slot = &playv1.SpellSlot{Level: int32Of(a.Slot.Level), Pact: a.Slot.Pact}
	}
	for _, t := range a.Targets {
		req.TargetIds = append(req.TargetIds, p.chars[t.Label].GetId())
	}
	res, err := p.caller(a.Who).casting.CastSpellOutsideCombat(p.ctx, connect.NewRequest(req))
	if p.refused(err) {
		return
	}
	if a.Label != "" {
		if p.casts == nil {
			p.casts = map[string]string{}
		}
		p.casts[a.Label] = res.Msg.GetCast().GetId()
	}
}

// confirmCast has the master say the casting time of an earlier cast has passed: the app lets only him.
func (p *playRun) confirmCast(a scenariotest.ActArgs) {
	id, ok := p.casts[a.Cast]
	if !ok {
		playFail("confirm_cast names the cast %q, which no cast labeled", a.Cast)
	}
	_, err := p.master.casting.ConfirmCastTimePassed(p.ctx, connect.NewRequest(&playv1.ConfirmCastTimePassedRequest{
		CampaignId: p.camp, CastId: id, IdempotencyKey: newKey(),
		Roll: &playv1.ConfirmCastTimePassedRequest_RollInApp{RollInApp: true},
	}))
	p.refused(err)
}

// rest is the master's rest for the whole party.
func (p *playRun) rest(a scenariotest.ActArgs) {
	req := &playv1.TakeRestRequest{
		CampaignId: p.camp, Kind: playEnum[playv1.RestKind](playv1.RestKind_value, "REST_KIND_", a.Kind), IdempotencyKey: newKey(),
		WithoutFoodOrDrink: a.WithoutFood, RestoreDawn: a.RestoreDawn,
	}
	for _, label := range slices.Sorted(maps.Keys(a.HitDice)) {
		req.HitDiceChoices = append(req.HitDiceChoices, &playv1.HitDiceChoice{CharacterId: p.chars[label].GetId(), Dice: hitDiceOf(a.HitDice[label])})
	}
	_, err := p.master.resource.TakeRest(p.ctx, connect.NewRequest(req))
	p.refused(err)
}

// hitDiceOf is the dice of a choice written as {"d10": 1}.
func hitDiceOf(dice map[string]int) []*rulesv1.HitDice {
	var out []*rulesv1.HitDice
	for _, die := range slices.Sorted(maps.Keys(dice)) {
		out = append(out, &rulesv1.HitDice{Faces: keyNumber(die, "d"), Count: int32Of(dice[die])})
	}
	return out
}

// slotsBack are the slots of an act written as {"1": 1}, by level.
func slotsBack(slots map[string]int) []*playv1.SpellSlotBack {
	var out []*playv1.SpellSlotBack
	for _, level := range slices.Sorted(maps.Keys(slots)) {
		out = append(out, &playv1.SpellSlotBack{Level: keyNumber(level, ""), Count: int32Of(slots[level])})
	}
	return out
}

func (p *playRun) arcaneRecovery(a scenariotest.ActArgs) {
	_, err := p.caller(a.Who).resource.UseArcaneRecovery(p.ctx, connect.NewRequest(&playv1.UseArcaneRecoveryRequest{
		CampaignId: p.camp, CharacterId: p.chars[a.Who].GetId(), Slots: slotsBack(a.Slots), IdempotencyKey: newKey(),
	}))
	p.refused(err)
}

func (p *playRun) naturalRecovery(a scenariotest.ActArgs) {
	_, err := p.caller(a.Who).resource.UseNaturalRecovery(p.ctx, connect.NewRequest(&playv1.UseNaturalRecoveryRequest{
		CampaignId: p.camp, CharacterId: p.chars[a.Who].GetId(), Slots: slotsBack(a.Slots), IdempotencyKey: newKey(),
	}))
	p.refused(err)
}

// dawn has the master give the party's items their charges back.
func (p *playRun) dawn(scenariotest.ActArgs) {
	_, err := p.master.charges.Dawn(p.ctx, connect.NewRequest(&playv1.DawnRequest{CampaignId: p.camp, IdempotencyKey: newKey()}))
	p.refused(err)
}

// entryOf is the id of the entry of the sheet's magic item of the key.
func (p *playRun) entryOf(label, item string) string {
	for _, m := range p.sheetOf(label).GetMagicItems() {
		if m.GetKey() == item {
			return m.GetId()
		}
	}
	playFail("%s has no magic item %q", label, item)
	return ""
}

func (p *playRun) spendCharges(a scenariotest.ActArgs) {
	_, err := p.caller(a.Who).charges.SpendCharges(p.ctx, connect.NewRequest(&playv1.SpendChargesRequest{
		CampaignId: p.camp, CharacterId: p.chars[a.Who].GetId(), EntryId: p.entryOf(a.Who, a.Item),
		Amount: int32Of(intOf(a.Amount)), IdempotencyKey: newKey(),
	}))
	p.refused(err)
}

func (p *playRun) rollLastCharge(a scenariotest.ActArgs) {
	_, err := p.caller(a.Who).charges.RollLastCharge(p.ctx, connect.NewRequest(&playv1.RollLastChargeRequest{
		CampaignId: p.camp, CharacterId: p.chars[a.Who].GetId(), EntryId: p.entryOf(a.Who, a.Item), IdempotencyKey: newKey(),
		Roll: &playv1.RollLastChargeRequest_RollInApp{RollInApp: true},
	}))
	p.refused(err)
}

func (p *playRun) useConsumable(a scenariotest.ActArgs) {
	req := &playv1.UseConsumableRequest{
		CampaignId: p.camp, CharacterId: p.chars[a.Who].GetId(), EntryId: p.entryOf(a.Who, a.Item), IdempotencyKey: newKey(), RollInApp: true,
	}
	if a.Target != "" {
		req.TargetCharacterId = p.chars[a.Target].GetId()
	}
	_, err := p.caller(a.Who).charges.UseConsumable(p.ctx, connect.NewRequest(req))
	p.refused(err)
}

// inspire has the bard's player give Bardic Inspiration to a character.
func (p *playRun) inspire(a scenariotest.ActArgs) {
	_, err := p.caller(a.Who).resource.GiveBardicInspirationOutside(p.ctx, connect.NewRequest(&playv1.GiveBardicInspirationOutsideRequest{
		CampaignId: p.camp, TargetCharacterId: p.chars[a.Target].GetId(), IdempotencyKey: newKey(),
	}))
	p.refused(err)
}

// advanceTime has the master let game time pass.
func (p *playRun) advanceTime(a scenariotest.ActArgs) {
	_, err := p.master.lasting.AdvanceGameTime(p.ctx, connect.NewRequest(&playv1.AdvanceGameTimeRequest{
		CampaignId: p.camp, IdempotencyKey: newKey(), Seconds: int32Of(a.Seconds),
	}))
	p.refused(err)
}

// attune has the master attune a character to an item, or end it.
func (p *playRun) attune(a scenariotest.ActArgs) {
	if a.Attuned == nil {
		playFail("attune of %s names no attuned", a.Who)
	}
	_, err := p.master.characters.SetAttunement(p.ctx, connect.NewRequest(&charactersv1.SetAttunementRequest{
		CampaignId: p.camp, CharacterId: p.chars[a.Who].GetId(), EntryId: p.entryOf(a.Who, a.Item), Attuned: *a.Attuned,
	}))
	p.refused(err)
}

// endCharacterEffect ends the effect of the key on each target character, by the id the list gives it.
func (p *playRun) endCharacterEffect(a scenariotest.ActArgs) {
	if len(a.Targets) == 0 {
		playFail("end_effect %s names no target", a.Key)
	}
	for _, t := range a.Targets {
		_, err := p.master.lasting.EndLastingEffect(p.ctx, connect.NewRequest(&playv1.EndLastingEffectRequest{
			CampaignId: p.camp, IdempotencyKey: newKey(), EffectId: p.characterEffectID(t.Label, a.Key),
			Scope: playv1.EffectEndScope_EFFECT_END_SCOPE_THIS,
		}))
		if p.refused(err) {
			return
		}
	}
}

// characterEffectID is the id of the effect of the key on the character, as the master lists it.
func (p *playRun) characterEffectID(label, key string) string {
	id := p.chars[label].GetId()
	for _, e := range playCall(p, p.master.lasting.ListCharacterEffects, &playv1.ListCharacterEffectsRequest{CampaignId: p.camp}).GetEffects() {
		if e.GetCharacterId() == id && e.GetSourceKey() == key {
			return e.GetId()
		}
	}
	playFail("%s has no effect %s", label, key)
	return ""
}

// setCharacterExhaustion sets the exhaustion level of a character.
func (p *playRun) setCharacterExhaustion(a scenariotest.ActArgs) {
	_, err := p.master.lasting.SetExhaustion(p.ctx, connect.NewRequest(&playv1.SetExhaustionRequest{
		CampaignId: p.camp, IdempotencyKey: newKey(), Level: int32Of(*a.Level),
		Subject: &playv1.SetExhaustionRequest_CharacterId{CharacterId: p.chars[a.Who].GetId()},
	}))
	p.refused(err)
}
