package play

import (
	"context"
	"fmt"
	"slices"
	"strings"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/conditions"
	"github.com/PuraFome/meuRPG/backend/internal/play/damagesteps"
	"github.com/PuraFome/meuRPG/backend/internal/play/effectmods"
	"github.com/PuraFome/meuRPG/backend/internal/play/effecttext"
	"github.com/PuraFome/meuRPG/backend/internal/play/enchant"
	"github.com/PuraFome/meuRPG/backend/internal/play/mirror"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// What a caller reads of the effects that last (RN-10, RN-20): the master everything, the DC
// too. A player reads, on their own character, each effect on it, never the DC of an effect an
// NPC cast; on the other combatants only the labels of the effects the master leaves visible
// (the "Os jogadores veem este efeito" switch); and nothing of an effect the master hides, in
// the order, a wait, the source of an advantage, the log or a count.

// ownerOnlyConditions are the conditions with no sign on the outside, which only the creature's
// player and the master read (effects/combat_effects.json says it; a test keeps the two equal).
var ownerOnlyConditions = []string{"condition:charmed", "condition:deafened", conditionExhaustion, "condition:frightened", "condition:invisible", "condition:poisoned"}

// The line a player reads for what they may not read.
const (
	unseenOrigin  = "De alguém que você não vê"
	otherSourceTx = damagesteps.OtherSource
)

// effectGroup is the rows of one casting of one effect: one for each target.
type effectGroup struct {
	rows []playdb.CombatantState
}

// first is the row that names the group: the lowest id.
func (g effectGroup) first() playdb.CombatantState {
	best := g.rows[0]
	for _, r := range g.rows[1:] {
		if r.ID < best.ID {
			best = r
		}
	}
	return best
}

// groupsOf gathers the rows of the effects into castings, in the order they began.
func groupsOf(rows []playdb.CombatantState) []effectGroup {
	var out []effectGroup
	for _, st := range rows {
		if !isEffect(st) || (st.SpentAt != nil && combat.HasAttackedAdvantage(effectModifiers(st))) { // used up: on no card
			continue
		}
		i := slices.IndexFunc(out, func(g effectGroup) bool {
			f := g.rows[0]
			return conv.OrZero(f.GroupID) == conv.OrZero(st.GroupID) && conv.OrZero(f.SourceKey) == conv.OrZero(st.SourceKey)
		})
		if i < 0 {
			out = append(out, effectGroup{})
			i = len(out) - 1
		}
		out[i].rows = append(out[i].rows, st)
	}
	return out
}

// effectViewer is what builds what a caller reads of the effects of a combat.
type effectViewer struct {
	s       *Service
	m       authz.Membership
	v       combatViewer
	d       *encounterData
	content *rules.Content
	names   func(string) string
	byID    map[string]playdb.Combatant
	// castGroups are the groups of the effects with no source that are casts; nil for the master.
	castGroups map[string]bool
}

func (s *Service) effectViewerFor(ctx context.Context, m authz.Membership, d *encounterData, v combatViewer, names func(string) string) (*effectViewer, error) {
	content, err := s.roster.RulesContent(ctx, nil, m.CampaignID)
	if err != nil {
		return nil, s.dbError(ctx, "read the rules content", err)
	}
	d = d.asTold(v)
	ev := &effectViewer{s: s, m: m, v: v, d: d, content: content, names: names, byID: combatantsByID(d.cs)}
	if !v.readsEveryCaster() {
		if ev.castGroups, err = s.castGroupsOf(ctx, d.states); err != nil {
			return nil, s.dbError(ctx, "find the casts of the effects", err)
		}
	}
	return ev, nil
}

// readsEffect is combatViewer.readsEffect for an effect on a combatant of this combat; the caster's player also reads a
// visible spell on another player character's weapon (casterReads), and only they read a mark's row on the caster (othersCasterRow).
func (ev *effectViewer) readsEffect(st playdb.CombatantState) bool {
	if ev.v.master {
		return true
	}
	target, ok := ev.byID[st.CombatantID]
	return ok && !ev.othersCasterRow(st) && (ev.v.readsEffect(st, target) || ev.casterReads(st))
}

// casterReads says the viewer plays the caster of a spell on another player character's weapon: they read it
// while the master leaves it visible.
func (ev *effectViewer) casterReads(st playdb.CombatantState) bool {
	caster, ok := ev.byID[conv.OrZero(st.SourceID)]
	return ok && st.PlayerVisible && ev.byID[st.CombatantID].Kind == kindPlayer && ev.v.owns(caster) && len(enchant.Bonuses(effectModifiers(st))) > 0
}

// conditionHidden says the viewer may not read a condition of a combatant: one with no outward
// sign, or one only an effect the master hides gives (RN-10).
func (ev *effectViewer) conditionHidden(who playdb.Combatant, cond string) bool {
	if ev.v.master || ev.v.owns(who) {
		return false
	}
	if slices.Contains(who.EffectConditions, cond) && !slices.Contains(manualConditions(who), cond) { // one that stands by itself is read as if no effect gave it
		for _, st := range effectsOn(statesOf(ev.d.states), who.ID) {
			if slices.Contains(st.ConditionKeys, cond) && st.PlayerVisible && st.Audience == "all" && !slices.Contains(ownerOnlyConditions, cond) {
				return false
			}
		}
		return true
	}
	return slices.Contains(ownerOnlyConditions, cond)
}

// decorate fills what the effects add to a combatant the viewer sees: the conditions they may
// read, the labels, the cards and the exhaustion.
func (ev *effectViewer) decorate(p *playv1.Combatant, c playdb.Combatant) {
	if !ev.v.master && !ev.v.owns(c) {
		ev.decorateConditions(p, c)
	}
	if ev.v.master || ev.v.owns(c) {
		p.ExhaustionLevel = c.ExhaustionLevel
	}
	states := statesOf(ev.d.states)
	for _, g := range groupsOf(effectsOn(states, c.ID)) {
		own := g.rows[0] // the row of this combatant (the rows of a group are one for each target)
		if !ev.readsEffect(own) {
			continue
		}
		// The form's clock is no tag: "Na forma de Lobo" (the beast's name) already says it, once (584-02, 584-04).
		if conv.OrZero(own.SourceKey) == wildShapeEffect {
			ev.decorateCard(p, c, own)
			continue
		}
		if label := ev.labelFor(own); label != "" {
			p.EffectLabels = append(p.EffectLabels, &playv1.EffectLabel{EffectId: own.ID, TextPt: label})
		}
		ev.decorateCard(p, c, own)
	}
	if p.Squeezed {
		p.EffectLabels = append(p.EffectLabels, &playv1.EffectLabel{EffectId: squeezedLabelID, TextPt: squeezedLabelPt})
	}
}

// decorateConditions leaves on the combatant only the conditions the viewer may read, and the sources of those.
func (ev *effectViewer) decorateConditions(p *playv1.Combatant, c playdb.Combatant) {
	p.Conditions, p.ConditionNamesPt = nil, nil
	for _, k := range conditions.Listed(c.Conditions) {
		if !ev.conditionHidden(c, k) {
			p.Conditions = append(p.Conditions, k)
			p.ConditionNamesPt = append(p.ConditionNamesPt, ev.names(k))
		}
	}
	p.ConditionSources = slices.DeleteFunc(p.ConditionSources, func(cs *playv1.ConditionSource) bool { return !slices.Contains(p.Conditions, cs.ConditionKey) })
}

// decorateCard puts the card of an effect on its combatant: for the master, its own player and casterReads.
func (ev *effectViewer) decorateCard(p *playv1.Combatant, c playdb.Combatant, own playdb.CombatantState) {
	if !ev.v.master && !ev.v.owns(c) && !ev.casterReads(own) {
		return
	}
	if card := ev.card(effectGroup{rows: []playdb.CombatantState{own}}, c.ID); card != nil && ev.hasCard(own) {
		p.Effects = append(p.Effects, card)
	}
}

// hasCard says an effect has a card of its own: a condition the master only marked is the
// label of the header and no more.
func (ev *effectViewer) hasCard(st playdb.CombatantState) bool {
	return st.SourceKind == nil || *st.SourceKind != "master" || len(effectModifiers(st)) > 0 || st.EndSaveAbility != nil || st.TriggerDice != nil
}

// labelOf is what the others read on a target for an effect: the master's free label, the
// catalog's ("Preso numa teia", "Delineado"), or the names of the conditions it gives.
func (ev *effectViewer) labelOf(st playdb.CombatantState) string {
	if st.PlayerLabel != nil {
		return *st.PlayerLabel
	}
	if def, ok := ev.s.effectDef(ev.content, conv.OrZero(st.SourceKey)); ok && def.PlayerLabelPT != "" {
		return mirror.Label(def.PlayerLabelPT, storedModifiers(st))
	}
	return ev.conditionsLabel(st, func(string) bool { return false })
}

// conditionsLabel is the names of the conditions an effect gives, leaving out the ones hidden reports the reader may not read.
func (ev *effectViewer) conditionsLabel(st playdb.CombatantState, hidden func(string) bool) string {
	var names []string
	for _, k := range st.ConditionKeys {
		if !hidden(k) {
			names = append(names, ev.names(k))
		}
	}
	return strings.Join(names, ", ")
}

// labelFor is the label of an effect as this viewer reads it. A label that is the names of the
// conditions an effect gives leaves out the ones the viewer may not read (RN-10): "Envenenado" is
// the owner's and the master's, so another player reads "Derrubado" alone, or no label at all.
func (ev *effectViewer) labelFor(st playdb.CombatantState) string {
	if st.PlayerLabel != nil || ev.v.master {
		return ev.labelOf(st)
	}
	if def, ok := ev.s.effectDef(ev.content, conv.OrZero(st.SourceKey)); ok && def.PlayerLabelPT != "" {
		return mirror.Label(def.PlayerLabelPT, storedModifiers(st))
	}
	target, ok := ev.byID[st.CombatantID]
	if !ok {
		return ""
	}
	return ev.conditionsLabel(st, func(k string) bool { return ev.conditionHidden(target, k) })
}

// labelForOthers is what the players who do not own the target read, for the master's "Os jogadores veem".
func (ev *effectViewer) labelForOthers(st playdb.CombatantState) string {
	if st.PlayerLabel != nil {
		return *st.PlayerLabel
	}
	if def, ok := ev.s.effectDef(ev.content, conv.OrZero(st.SourceKey)); ok && def.PlayerLabelPT != "" {
		return mirror.Label(def.PlayerLabelPT, storedModifiers(st))
	}
	return ev.conditionsLabel(st, func(k string) bool { return slices.Contains(ownerOnlyConditions, k) })
}

// card builds an effect as the viewer reads it. onTarget is the combatant whose card it is (a
// player's own); empty for the master's table.
func (ev *effectViewer) card(g effectGroup, onTarget string) *playv1.LastingEffect {
	f := g.first()
	key := conv.OrZero(f.SourceKey)
	def, _ := ev.s.effectDef(ev.content, key)
	out := ev.cardHead(f, key, def)
	ev.cardTargets(out, g, onTarget)
	caster, casterSeen := ev.byID[conv.OrZero(f.SourceID)]
	out.Spent = f.SpentAt != nil && ev.readsSpent(f, caster)
	casterSeen = casterSeen && ev.v.sees(caster)
	if casterSeen {
		out.CasterId = caster.ID
	}
	out.OriginPt = ev.originOf(f, caster, casterSeen)
	out.MarkedCombatantId = ev.markedIDOf(f, caster)
	ev.cardModifiers(out, f)
	ev.cardClock(out, f, caster, casterSeen)
	ev.cardSaves(out, f, ev.v.master || (casterSeen && ev.v.owns(caster)) || ev.v.saveDCFor(ev.byID[onTarget]))
	ev.cardNotes(out, f, def)
	if !ev.readsSpent(f, caster) {
		out.TagsPt = slices.DeleteFunc(out.TagsPt, func(t string) bool { return t == effecttext.SpentTagPT })
	}
	if ev.v.master {
		out.PlayerVisible, out.Audience, out.PlayerLabel = f.PlayerVisible, effecttext.AudienceProto(f.Audience), conv.OrZero(f.PlayerLabel)
		out.EndTextPt = ev.endText(f, caster)
		if f.PlayerVisible {
			out.PlayersSeePt = ev.labelForOthers(toldRow(f))
		}
	}
	return out
}

// cardModifiers writes what the effect changes. An aura's mark is not a modifier of the card: its radius and side go to
// the master and the bearer's owner only (RN-10).
func (ev *effectViewer) cardModifiers(out *playv1.LastingEffect, f playdb.CombatantState) {
	for _, m := range storedModifiers(f) {
		if m.Kind == rules.ModifierAura {
			if bearer, ok := ev.byID[f.CombatantID]; ev.v.master || (ok && ev.v.owns(bearer)) {
				out.RadiusFt, out.Affects = clamp32(m.RadiusFt, 0, rules.MaxAuraRadiusFt), m.Affects
			}
			continue
		}
		out.Modifiers = append(out.Modifiers, effecttext.Card(m, ev.names))
	}
}

// readsSpent says the viewer may read that the effect was used up: the master, the caster's player and the player of
// the creature that carries the row; no other player (RN-10: it tells that a hit landed with the spell).
func (ev *effectViewer) readsSpent(f playdb.CombatantState, caster playdb.Combatant) bool {
	return ev.v.master || ev.v.owns(caster) || ev.v.owns(ev.byID[f.CombatantID])
}

// cardHead is the card with what names the effect: the ids, the source, the conditions it gives.
func (ev *effectViewer) cardHead(f playdb.CombatantState, key string, def *rules.EffectDef) *playv1.LastingEffect {
	// The casting's id is the master's: for an effect that came from a cast outside a combat it is
	// that cast's id (RN-10).
	group := f.ID
	if ev.v.master {
		group = conv.OrZero(f.GroupID)
	}
	out := &playv1.LastingEffect{
		Id: f.ID, GroupId: group, EncounterId: f.EncounterID, SourceKey: key, SourceNamePt: ev.names(key),
		Concentration: f.Concentration, ConditionKeys: f.ConditionKeys,
	}
	out.SourceKind = effecttext.SourceKindProto(conv.OrZero(f.SourceKind), len(f.ConditionKeys) > 0 && def == nil)
	if out.SourceNamePt == "" && len(f.ConditionKeys) > 0 {
		out.SourceNamePt = ev.names(f.ConditionKeys[0])
	}
	for _, k := range f.ConditionKeys {
		out.ConditionNamesPt = append(out.ConditionNamesPt, ev.names(k))
	}
	return out
}

// cardTargets names the targets the viewer may read (all of them, or the one of a player's card).
func (ev *effectViewer) cardTargets(out *playv1.LastingEffect, g effectGroup, onTarget string) {
	for _, st := range g.rows {
		if onTarget != "" && st.CombatantID != onTarget {
			continue
		}
		if !ev.readsEffect(st) {
			continue
		}
		out.TargetIds = append(out.TargetIds, st.CombatantID)
		out.TargetLabels = append(out.TargetLabels, ev.byID[st.CombatantID].Label)
	}
}

// cardClock puts the duration of the effect on its card: the kind, where it ends and the text.
func (ev *effectViewer) cardClock(out *playv1.LastingEffect, f playdb.CombatantState, caster playdb.Combatant, casterSeen bool) {
	out.DurationKind = effecttext.DurationKindProto(conv.OrZero(f.DurationKind))
	if e := endsAtOf(f); e.Timed() {
		end := &playv1.EffectEnd{Round: clamp32(e.Round, 0, 1<<20), CombatantId: e.CombatantID, Phase: effecttext.PhaseProto(e.Phase)}
		round := max(ev.d.enc.Round, 1)
		out.EndsAt, out.RoundsLeft = end, new(clamp32(e.RoundsLeft(int(round)), 0, 1<<20))
	}
	out.ClockTextPt = ev.clockText(f, caster, casterSeen)
}

// cardSaves puts the saving throws and the trigger of the effect on its card; the DC is the
// caster's own to read.
func (ev *effectViewer) cardSaves(out *playv1.LastingEffect, f playdb.CombatantState, ownCaster bool) {
	if f.EndSaveAbility != nil {
		out.EndSave = ev.saveProto(*f.EndSaveAbility, combat.PhaseEnd, f.SaveDc, ownCaster)
	}
	if f.StartSaveAbility != nil {
		out.StartSave = ev.saveProto(*f.StartSaveAbility, combat.PhaseStart, f.SaveDc, ownCaster)
	}
	if f.TriggerDice != nil {
		phase := playv1.EffectPhase_EFFECT_PHASE_START
		if triggersAtEnd(f) {
			phase = playv1.EffectPhase_EFFECT_PHASE_END
		}
		out.TurnTrigger = &playv1.EffectTrigger{
			Phase: phase, Dice: *f.TriggerDice, DamageTypeKey: conv.OrZero(f.TriggerDamageType),
			DamageTypePt: ev.names(conv.OrZero(f.TriggerDamageType)), MaxTriggers: conv.OrZero(f.TriggerMaxTriggers),
		}
	}
}

// cardNotes puts the tags, how to break free and what the effect changes on its card.
func (ev *effectViewer) cardNotes(out *playv1.LastingEffect, f playdb.CombatantState, def *rules.EffectDef) {
	if def != nil {
		out.BreakFreeAbility, out.ChangesPt = def.BreakFree, append(out.ChangesPt, def.ChangesPT...)
	}
	if def != nil && !effectmods.IsInert(f.Modifiers) { // a row that gives nothing has no tag to read
		out.TagsPt = append(append(append([]string{}, effectmods.RowTags(def, effectModifiers(f))...), effecttext.ModifierTagsPT(conv.OrZero(f.SourceKey), effectModifiers(f))...), effecttext.SpentTagsPT(f.SpentAt != nil)...)
	}
	if mark, ok := effectmods.MoveMarkOf(effectModifiers(f)); ok { // a mark has no definition to tag it
		out.TagsPt = rules.EffectTagsPT([]rules.EffectModifier{mark})
	}
	for _, k := range f.ConditionKeys {
		if info, ok := ev.content.ConditionInfo(k); ok {
			out.ChangesPt = append(out.ChangesPt, info.ChangesPT...)
		}
	}
	out.ChangesPt = append(out.ChangesPt, effecttext.NarratedNotesPT(conv.OrZero(f.SourceKey), effectModifiers(f))...)
	out.TagsPt = append(out.TagsPt, enchant.TagsPT(effectModifiers(f))...)
	out.ChangesPt = append(out.ChangesPt, enchant.NotesPT(effectModifiers(f), ev.byID[f.CombatantID].Label)...)
}

// originOf says whose it is, without naming a caster the viewer does not see.
func (ev *effectViewer) originOf(f playdb.CombatantState, caster playdb.Combatant, seen bool) string {
	if f.FollowsKey != nil {
		name := ev.names(*f.FollowsKey)
		if seen {
			return fmt.Sprintf("O fim de %s de %s", name, caster.Label)
		}
		return "O fim de " + name
	}
	switch {
	case conv.OrZero(f.SourceKind) == effecttext.SourceItem:
		return "Do item " + ev.names(conv.OrZero(f.SourceKey))
	case f.SourceID == nil && ev.castGroups[conv.OrZero(f.GroupID)]:
		return unseenOrigin
	case conv.OrZero(f.SourceKind) == "master" || f.SourceID == nil:
		return "Do mestre"
	case seen:
		return "De " + caster.Label
	}
	return unseenOrigin
}

// clockText is the clock as a card reads it. A player who does not see the caster reads no name, and no count when the
// clock is anchored on the caster.
func (ev *effectViewer) clockText(f playdb.CombatantState, caster playdb.Combatant, casterSeen bool) string {
	e := endsAtOf(f)
	left := e.RoundsLeft(int(max(ev.d.enc.Round, 1)))
	if conv.OrZero(f.SourceKey) == wildShapeEffect {
		return effecttext.WildShapeLeft(left)
	}
	clock := effecttext.Clock{Kind: conv.OrZero(f.DurationKind), Left: left, Round: e.Round, Turn: "o turno de quem a conjurou"}
	if a, ok := ev.byID[e.CombatantID]; ok && ev.v.sees(a) {
		clock.Turn = "o turno de " + a.Label
	}
	if casterSeen || ev.v.master {
		clock.Caster = caster.Label
	}
	clock.Uncounted = !casterSeen && !ev.v.master && f.SourceID != nil && *f.SourceID == e.CombatantID && conv.OrZero(f.SourceKind) != "master"
	return clock.TextPT()
}

// endText is the master's line of how an effect ends by itself.
func (ev *effectViewer) endText(f playdb.CombatantState, caster playdb.Combatant) string {
	e := endsAtOf(f)
	left := e.RoundsLeft(int(max(ev.d.enc.Round, 1)))
	if conv.OrZero(f.SourceKey) == wildShapeEffect {
		return effecttext.WildShapeLeft(left)
	}
	return effecttext.Clock{Kind: conv.OrZero(f.DurationKind), Left: left, Round: e.Round, Caster: caster.Label}.EndTextPT(ev.byID[e.CombatantID].Label)
}

func (ev *effectViewer) saveProto(ability, phase string, dc *int32, ownCaster bool) *playv1.EffectSave {
	out := &playv1.EffectSave{Ability: ability, AbilityNamePt: ev.names(ability), Phase: effecttext.PhaseProto(phase)}
	if ownCaster {
		out.Dc = dc
	}
	return out
}

// decorateEncounter puts what the effects add on the combatants of a view the viewer reads.
func (s *Service) decorateEffects(ctx context.Context, m authz.Membership, d *encounterData, v combatViewer, names func(string) string, out *playv1.Encounter) error {
	ev, err := s.effectViewerFor(ctx, m, d, v, names)
	if err != nil {
		return err
	}
	for _, p := range out.Combatants {
		c, ok := ev.byID[p.Id]
		if !ok {
			continue
		}
		ev.decorate(p, c)
	}
	return nil
}
