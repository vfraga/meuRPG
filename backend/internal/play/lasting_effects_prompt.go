package play

import (
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/play/effecttext"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
	"github.com/PuraFome/meuRPG/backend/internal/play/against"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// The question of a reaction window of kind EFFECT_SAVE, for whoever answers it (RN-22): the
// ability of the saving throw, the bonus, how the d20 rolls and what a pass does. The DC is
// read by the master, the caster's own player and, when the table shows the DC of a save, the
// roller's own player (RN-10, RN-20, RN-24). Of an effect the reader may not read (readsEffect) they get the ability
// and "Outra fonte" (effecttext.UnreadPrompt).

// effectOf finds the effect row an effect window is about, in the combat as the view reads it.
func (wv *windowView) effectOf(t windowTrigger) (playdb.CombatantState, bool) {
	i := slices.IndexFunc(wv.d.states, func(st playdb.CombatantState) bool { return st.ID == t.Effect && isEffect(st) })
	if i < 0 {
		return playdb.CombatantState{}, false
	}
	return wv.d.states[i], true
}

func (wv *windowView) effectSavePrompt(w playdb.ReactionWindow, reactor *playdb.Combatant, out *playv1.ReactionWindow) error {
	t := windowTriggerOf(w)
	if t.Zone != "" {
		return wv.zoneSavePrompt(w, reactor, out)
	}
	st, ok := wv.effectOf(t)
	p := &playv1.EffectSavePrompt{EffectId: t.Effect, HandedToMaster: t.Handed, Skippable: wv.v.master, Phase: effecttext.PhaseProto(t.Phase)}
	if !ok {
		out.Prompt = &playv1.ReactionWindow_EffectSave{EffectSave: p}
		return nil
	}
	key := conv.OrZero(st.SourceKey)
	ability := conv.OrZero(st.EndSaveAbility)
	if t.Phase == combat.PhaseStart {
		ability = conv.OrZero(st.StartSaveAbility)
	}
	p.SourceNamePt, p.Ability, p.AbilityNamePt = wv.names(key), ability, wv.names(ability)
	var on playdb.Combatant
	if reactor != nil {
		on = *reactor
	}
	unread := !wv.v.readsEffect(st, on)
	caster, casterKnown := wv.byID[conv.OrZero(st.SourceID)]
	if wv.v.readsEffectDC(caster, casterKnown, reactor) {
		dc := conv.OrZero(st.SaveDc)
		if dc == 0 {
			dc = defaultEffectDC
		}
		p.Dc = &dc
	}
	content, err := wv.s.roster.RulesContent(wv.ctx, nil, wv.m.CampaignID)
	if err != nil {
		return wv.s.dbError(wv.ctx, "read the rules content", err)
	}
	def, _ := wv.s.effectDef(content, key)
	p.TextPt = effecttext.SaveQuestion(def, t.Phase == combat.PhaseStart, p.AbilityNamePt, wv.names)
	effecttext.SetSkip(p, effecttext.SkipByRule(def, t.Phase == combat.PhaseStart), wv.v.owns(on), isCreature(on))
	if reactor != nil {
		extras, err := wv.s.effectSaveExtras(wv.ctx, nil, wv.m.CampaignID, wv.statesAtRoll(), st, caster, *reactor, t.OnDamage)
		if err != nil {
			return wv.s.dbError(wv.ctx, "read the circumstances of the save", err)
		}
		if err := wv.reactorSave(p, w.ID, *reactor, ability, against.EffectSave(key, def), extras, unread); err != nil {
			return err
		}
	}
	if unread {
		effecttext.UnreadPrompt(p)
	}
	out.Prompt = &playv1.ReactionWindow_EffectSave{EffectSave: p}
	return nil
}

// reactorSave fills the part of an effect's save prompt that is the reactor's: the bonus, the mode with the
// reasons for it (the racial advantages against what the effect is among them), the automatic failure and the dice.
func (wv *windowView) reactorSave(p *playv1.EffectSavePrompt, windowID string, reactor playdb.Combatant, ability string, against []string, extras []combat.Source, unread bool) error {
	save, err := wv.s.saveOf(wv.ctx, nil, wv.m.CampaignID, reactor, ability)
	if err != nil {
		return wv.s.dbError(wv.ctx, "read a saving throw", err)
	}
	states := wv.statesAtRoll()
	save = withRollBonus(save, states, reactor.ID, ability)
	p.Modifier, p.BonusKnown = conv.Int32(save.Bonus), save.Known
	sheet, err := wv.s.sheetOf(wv.ctx, nil, wv.m.CampaignID, reactor)
	if err != nil {
		return wv.s.dbError(wv.ctx, "read the sheet", err)
	}
	creature, _, err := wv.s.saveCreature(wv.ctx, nil, wv.m.CampaignID, reactor, wv.sun, states, sheet.Traits)
	if err != nil {
		return wv.s.dbError(wv.ctx, "read the circumstances of the save", err)
	}
	scene := combat.SaveScene{Creature: creature, Ability: ability, EffectVisible: true, Against: against}
	sources, hide := combat.SaveMode(scene), wv.v.hidesSource(states, reactor)
	if unread {
		scene.Against = nil
		hide = advantage.HideWhatItIs(hide, combat.SaveMode(scene))
	}
	sources = append(sources, extras...)
	p.Mode = advantage.ModeKey(combat.Resolve(sources))
	for _, src := range advantage.ShownSourcesHiding(sources, wv.names, hide) {
		p.ModeSourcesPt = append(p.ModeSourcesPt, src.GetTextPt())
	}
	waiting := wv.s.waitingSaves(wv.ctx, wv.m.CampaignID, reactor.CharacterID, heldEffectSave)
	if p.AutoFail, err = stillFails(combat.AutoFailsSave(creature, ability), waiting, windowID); err != nil {
		return wv.s.dbError(wv.ctx, "find the waiting roll of the save", err)
	}
	p.ExtraDice = wv.v.extraDice(effectDiceFor(states, reactor.ID, rules.RollAppliesSave), wv.names)
	return nil
}

// effectSaveWait adds a window of kind EFFECT_SAVE to the line the caller reads: "Esperando o
// mestre" for an NPC or for an effect the caller may not read, "Esperando o teste de Brisa" for a
// player's character they see (RN-10: never which NPC, never which effect).
func (wv *windowView) effectSaveWait(w playdb.ReactionWindow, reactor *playdb.Combatant, answers bool, wait *reaction.Wait) {
	if wv.v.master {
		if reactor != nil && reactor.Kind == kindPlayer {
			wait.EffectSavers = append(wait.EffectSavers, reactor.Label)
		} else {
			wait.Self = true
		}
		return
	}
	if answers {
		return
	}
	t := windowTriggerOf(w)
	st, ok := wv.effectOf(t)
	readable := ok && st.PlayerVisible && st.Audience == "all"
	if t.Zone != "" { // a zone is read by who sees its caster
		owner, found := wv.byID[t.Actor]
		readable = found && wv.v.sees(owner)
	}
	if reactor != nil && reactor.Kind == kindPlayer && wv.v.sees(*reactor) && readable {
		wait.EffectSavers = append(wait.EffectSavers, reactor.Label)
		return
	}
	wait.Master = true
}
