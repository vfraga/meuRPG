package play

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/effectmods"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/steed"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// What a spell that lasts leaves on its targets (RN-22): Bênção, Perdição, Velocidade,
// Imobilizar Pessoa, Riso Histérico, Fogo das Fadas and Teia (SRD 5.1). The cast rolls the
// saving throw of the spell; this puts the effect on the targets it took
// hold of, with the duration of the spell on the clock (one minute is 10 rounds, counted to
// the start of the caster's turn) and the caster's concentration holding it. The rider of an
// instantaneous spell (Zombaria Viciosa's disadvantage) has a clock of its own, on its target's
// next turn.

// The outcomes of a spell's effect on a target, as a cast event keeps them.
const (
	lastingApplied  = "applied"
	lastingNoEffect = "no_effect"
)

// Why a spell had no effect on a target: only the master reads it (RN-20: a player reads
// "A magia não teve efeito." and never why).
const (
	whyNotHumanoid = "alvo não é humanoide"
	whyImmune      = "o alvo é imune à condição"
	whyWarded      = "o alvo está protegido contra este tipo de criatura"
	whyTooSimple   = "a Inteligência do alvo é 4 ou menos"
	whyWearsArmor  = "o alvo veste armadura"
	whyNotBeast    = "alvo não é uma fera"
	whyTooClever   = "a Inteligência do alvo é %d ou mais"
)

// applyLastingSpell puts the effect of a spell on the targets it took hold of. targs and
// made.Hits are in the same order. A spell without an effect that lasts does nothing here.
func (s *Service) applyLastingSpell(
	ctx context.Context, c *combatTx, cs []playdb.Combatant, sp link.Spell, slotLevel int, caster playdb.Combatant, targs []playdb.Combatant, ability string, made *actionEvent,
) error {
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return err
	}
	def, ok := content.CombatSpellEffect(sp.Key)
	if !ok || len(targs) == 0 || len(made.Hits) != len(targs) {
		return nil
	}
	def = content.PickedEffect(def, sp.PickedCondition)
	_, onHit := hitEffectOf(content, sp.Key)
	if onHit && len(sp.Damages) > 0 { // the hits put it where they stand (attack_hit_effect.go)
		reportHitEffects(c, sp.Key, made)
		return nil
	}
	for i := range made.Hits { // with no damage of its own, a hit that opened one for what the caster adds puts it too
		made.Hits[i].byHit = onHit && made.Hits[i].Pending != ""
	}
	if _, hits := effectmods.HitModifier(def.Modifiers); hits { // the damage it adds to the caster's hits (lasting_effects_hit.go)
		return s.applyHitSpell(ctx, c, cs, sp, slotLevel, caster, targs, ability, def, made)
	}
	_, err = s.putLastingOnTargets(ctx, c, cs, sp, slotLevel, caster, targs, ability, def, made)
	reportHitEffects(c, sp.Key, made)
	return err
}

// putLastingOnTargets puts the effect on the targets it takes hold of, and returns the rows it made.
func (s *Service) putLastingOnTargets(
	ctx context.Context, c *combatTx, cs []playdb.Combatant, sp link.Spell, slotLevel int, caster playdb.Combatant, targs []playdb.Combatant, ability string, def *rules.EffectDef, made *actionEvent,
) ([]playdb.CombatantState, error) {
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return nil, err
	}
	taken, err := s.spellHolds(ctx, c, content, def, ability, caster, targs, made)
	if err != nil || len(taken) == 0 {
		return nil, err
	}
	def = effectmods.DefAtCast(def, sp, slotLevel)
	dur := spellEffectDuration(content, def, sp.Key, caster)
	if taken = c.stillRunning(cs, dur, &caster, taken, made); len(taken) == 0 {
		return nil, nil
	}
	var dc *int32
	if sp.CasterDC > 0 {
		dc = new(clamp32(sp.CasterDC, 1, 40))
	}
	made.Lasting = &lastingEvent{Key: sp.Key, Change: "added"}
	// An effect that sets a base armor class (Mage Armor) is worked out for each target, and does
	// not take hold of a creature that wears armor.
	opts, err := s.castOptsOf(ctx, c, def, ability, caster.CharacterID)
	if err != nil {
		return nil, err
	}
	groups, mods, err := s.spellEffectGroups(ctx, c, def, taken, opts)
	if err != nil {
		return nil, err
	}
	prior, err := s.priorTempClaims(ctx, c, sp.Key, made.CastID)
	if err != nil {
		return nil, err
	}
	var rows []playdb.CombatantState
	for i, g := range groups {
		spec := effectSpec{
			key: sp.Key, sourceKind: "spell", def: def, caster: &caster, group: groupOf(def, made.CastID), targets: g, dur: dur,
			concentration: def.Concentration, dc: dc, modifiers: mods[i],
		}
		spec.asFeature()
		made1, err := s.addEffects(ctx, c, cs, spec)
		if err != nil {
			return nil, err
		}
		rows = append(rows, made1...)
	}
	for _, r := range rows {
		made.Lasting.Targets = append(made.Lasting.Targets, r.CombatantID)
		made.Lasting.Effects = append(made.Lasting.Effects, r.ID)
	}
	return rows, s.giveEffectTempHP(ctx, c, cs, rows, targs, made, prior)
}

// giveEffectTempHP gives the temporary hit points a temp_hp modifier of the effect gives each target it
// took hold of. The pool is not added to: the target keeps the larger (SRD 5.1, "Temporary Hit Points").
// The row then keeps, as its temp_hp, the pool it set, or no temp_hp when it raised nothing, so the end
// of the effect clears only what this effect put there (never a pool from False Life or another effect),
// and it reads it from its own row, not from the catalog. The effect that raised the pool last owns it:
// the temp_hp claim of the other effects on the target is dropped.
func (s *Service) giveEffectTempHP(ctx context.Context, c *combatTx, cs []playdb.Combatant, rows []playdb.CombatantState, targs []playdb.Combatant, made *actionEvent, prior map[string]int) error {
	for _, r := range rows {
		mods := effectModifiers(r)
		if combat.TempHP(mods) <= 0 {
			continue
		}
		i := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == r.CombatantID })
		j := slices.IndexFunc(targs, func(o playdb.Combatant) bool { return o.ID == r.CombatantID })
		pool := 0 // not given here (i or j not found): the end has nothing of this effect to take back
		if i >= 0 && j >= 0 {
			var err error
			if pool, err = s.giveRowTempHP(ctx, c, cs[i], r, mods, made, j, prior[r.CombatantID]); err != nil {
				return err
			}
		}
		if err := s.setClaim(ctx, c, r, mods, pool); err != nil {
			return err
		}
	}
	return nil
}

// giveRowTempHP gives one row's temporary hit points and returns the pool the row claims. When nothing was
// raised a recast of the same spell keeps the claim of the cast it replaced (inherited).
func (s *Service) giveRowTempHP(ctx context.Context, c *combatTx, who playdb.Combatant, r playdb.CombatantState, mods []rules.EffectModifier, made *actionEvent, hit, inherited int) (int, error) {
	t, err := s.readFxTarget(ctx, c, who)
	if err != nil {
		return 0, err
	}
	amount := combat.TempHP(mods)
	if amount <= t.temp {
		return inherited, nil
	}
	return amount, s.takeOverTempHP(ctx, c, t, r, amount, made, hit)
}

// priorTempClaims are the temp_hp claims, by combatant, of the effects of the same spell another casting left:
// the recast replaces them (dropSameSpell) and inherits what they claimed.
func (s *Service) priorTempClaims(ctx context.Context, c *combatTx, key, group string) (map[string]int, error) {
	all, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the effects: %w", err)
	}
	out := map[string]int{}
	for _, o := range all {
		if conv.OrZero(o.SourceKey) == key && conv.OrZero(o.GroupID) != group {
			out[o.CombatantID] = max(out[o.CombatantID], combat.TempHPClaim(effectModifiers(o)))
		}
	}
	return out, nil
}

func (s *Service) setClaim(ctx context.Context, c *combatTx, r playdb.CombatantState, mods []rules.EffectModifier, pool int) error {
	if err := c.q.SetLastingEffectModifiers(ctx, playdb.SetLastingEffectModifiersParams{ID: r.ID, Modifiers: effectmods.ClaimedTempHP(mods, pool)}); err != nil {
		return fmt.Errorf("keep the temporary hit points the effect gave: %w", err)
	}
	return nil
}

// takeOverTempHP raises the pool of the target to amount and takes the temp_hp claim off its other effects.
func (s *Service) takeOverTempHP(ctx context.Context, c *combatTx, t fxTarget, r playdb.CombatantState, amount int, made *actionEvent, hit int) error {
	var given castHit
	v, err := s.giveTempHP(ctx, c, t, amount, &given)
	if err != nil {
		return err
	}
	if v != nil {
		c.told = append(c.told, v)
	}
	if made.Hits[hit].Restore == nil {
		made.Hits[hit].Restore, made.Hits[hit].DeathBefore = given.Restore, given.DeathBefore
	}
	all, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the effects: %w", err)
	}
	for _, o := range all {
		if o.CombatantID != r.CombatantID || o.ID == r.ID || combat.TempHPClaim(effectModifiers(o)) == 0 {
			continue
		}
		made.Hits[hit].Claims = append(made.Hits[hit].Claims, claimBack{ID: o.ID, Mods: o.Modifiers})
		if err := c.q.SetLastingEffectModifiers(ctx, playdb.SetLastingEffectModifiersParams{ID: o.ID, Modifiers: effectmods.ClaimedTempHP(effectModifiers(o), 0)}); err != nil {
			return fmt.Errorf("drop the claim of an older effect: %w", err)
		}
	}
	return nil
}

// creatureKindsOf is the kind of creature an NPC was made from, by character, for the spells
// that pick a type.
func (s *Service) creatureKindsOf(ctx context.Context, c *combatTx, targs []playdb.Combatant) (map[string]string, error) {
	kinds := map[string]string{}
	var ids []string
	for _, t := range targs {
		if t.CharacterID != "" && t.MonsterKey == nil {
			ids = append(ids, t.CharacterID)
		}
	}
	if len(ids) == 0 {
		return kinds, nil
	}
	chars, err := s.roster.CombatCharacters(ctx, c.tx, c.session.CampaignID, ids)
	if err != nil {
		return nil, err
	}
	for _, ch := range chars {
		kinds[ch.ID] = ch.MonsterKey
	}
	return kinds, nil
}

// spellHolds are the targets an effect of a spell takes hold of: the ones it may affect (their kind of creature, the
// conditions they are immune to) and, for a base armor class, the ones that wear no armor. The hits say which.
func (s *Service) spellHolds(ctx context.Context, c *combatTx, content *rules.Content, def *rules.EffectDef, ability string, caster playdb.Combatant, targs []playdb.Combatant, made *actionEvent) ([]playdb.Combatant, error) {
	kinds, err := s.creatureKindsOf(ctx, c, targs)
	if err != nil {
		return nil, err
	}
	states, err := s.readStates(ctx, c.tx, c.enc.ID)
	if err != nil {
		return nil, err
	}
	sheets, err := c.sheetImmunities(ctx, targs)
	if err != nil {
		return nil, err
	}
	taken := s.markSpellHits(content, def, states, kinds, sheets, targs, made)
	if taken, err = s.dropWarded(ctx, c, def, caster, targs, taken, made); err != nil {
		return nil, err
	}
	return s.dropWithoutHold(ctx, c, def, ability, caster, targs, taken, made)
}

// markSpellHits says, on each hit, whether the effect took hold of its target, and returns the
// targets it took hold of.
func (s *Service) markSpellHits(content *rules.Content, def *rules.EffectDef, states map[string][]playdb.CombatantState, kinds map[string]string, sheets map[string]link.Traits, targs []playdb.Combatant, made *actionEvent) []playdb.Combatant {
	var taken []playdb.Combatant
	for i, t := range targs {
		hit := &made.Hits[i]
		if def.Applies == rules.EffectAppliesPool && hit.Fx != fxAffected {
			continue // the pool did not reach it, or passed it over
		}
		if why := s.whyNoHold(content, def, states, kinds, sheets, t); why != "" {
			hit.Lasting, hit.NoEffectWhy = lastingNoEffect, why
			continue
		}
		// The spell asks a saving throw and holds the ones that failed it.
		if def.Applies == "failed_save" && (hit.Save == nil || hit.Save.Saved) {
			continue
		}
		// The spell makes an attack roll and holds the ones it hit.
		if def.Applies == "hit" && hit.Outcome != outcomeHit && hit.Outcome != outcomeCrit || hit.byHit {
			continue
		}
		hit.Lasting = lastingApplied
		taken = append(taken, t)
	}
	return taken
}

// whyNoHold says why the effect takes no hold of the target by what it is: its stat block (noEffectWhy) or an
// immunity of its sheet or of an effect it holds. "" when it may.
func (s *Service) whyNoHold(content *rules.Content, def *rules.EffectDef, states map[string][]playdb.CombatantState, kinds map[string]string, sheets map[string]link.Traits, t playdb.Combatant) string {
	key := conv.OrZero(t.MonsterKey)
	if key == "" {
		key = kinds[t.CharacterID]
	}
	if why := beyondLimit(content, def, key, sheets[t.ID]); why != "" {
		return why
	}
	if why := s.noEffectWhy(content, def, key, sheets[t.ID].Intelligence); why != "" {
		return why
	}
	if i := slices.IndexFunc(def.Conditions, func(k string) bool {
		return combat.ImmuneTo(effectModsOf(states, t.ID), k) || sheetImmuneTo(sheets[t.ID], k)
	}); i >= 0 {
		return whyImmuneTo(def.Conditions[i])
	}
	return ""
}

// beyondLimit says why the target is outside the effect's own limits (Animal Friendship: a beast of Intelligence 3 or
// less), "" when it is not. A character with no stat block and no creature type is not a beast.
func beyondLimit(content *rules.Content, def *rules.EffectDef, monsterKey string, traits link.Traits) string {
	creature, _ := content.CreatureByKey(monsterKey)
	kind := cmp.Or(creature.Type, traits.CreatureType)
	switch {
	case def.TargetType == rules.TargetTypeBeast && !strings.EqualFold(kind, rules.TargetTypeBeast):
		return whyNotBeast
	case def.MaxIntelligence > 0 && steed.Intelligence(traits.Intelligence, creature.Abilities) > def.MaxIntelligence:
		return fmt.Sprintf(whyTooClever, def.MaxIntelligence+1)
	}
	return ""
}

// dropWithoutHold takes out of the targets an effect that sets a base armor class cannot take hold
// of (Mage Armor on a creature that wears armor, SRD 5.1) and marks their hits "no effect".
func (s *Service) dropWithoutHold(ctx context.Context, c *combatTx, def *rules.EffectDef, ability string, caster playdb.Combatant, targs, taken []playdb.Combatant, made *actionEvent) ([]playdb.Combatant, error) {
	if !hasBaseAC(def) {
		return taken, nil
	}
	opts, err := s.castOptsOf(ctx, c, def, ability, caster.CharacterID)
	if err != nil {
		return nil, err
	}
	var kept []playdb.Combatant
	for _, t := range taken {
		_, ok, err := s.modifiersForTarget(ctx, c, def, t, opts)
		if err != nil {
			return nil, err
		}
		if ok {
			kept = append(kept, t)
			continue
		}
		i := slices.IndexFunc(targs, func(o playdb.Combatant) bool { return o.ID == t.ID })
		made.Hits[i].Lasting, made.Hits[i].NoEffectWhy = lastingNoEffect, whyWearsArmor
	}
	return kept, nil
}

// dropWarded takes out of the targets those whose ward keeps off a condition of the spell that the caster gives, and
// marks their hits "no effect".
func (s *Service) dropWarded(ctx context.Context, c *combatTx, def *rules.EffectDef, caster playdb.Combatant, targs, taken []playdb.Combatant, made *actionEvent) ([]playdb.Combatant, error) {
	var kept []playdb.Combatant
	for _, t := range taken {
		warded, err := s.wardKeeps(ctx, c, caster, t, def.Conditions...)
		if err != nil {
			return nil, err
		}
		if !warded {
			kept = append(kept, t)
			continue
		}
		i := slices.IndexFunc(targs, func(o playdb.Combatant) bool { return o.ID == t.ID })
		made.Hits[i].Lasting, made.Hits[i].NoEffectWhy = lastingNoEffect, whyWarded
	}
	return kept, nil
}

// spellEffectDuration is how long the effect of a spell lasts.
func spellEffectDuration(content *rules.Content, def *rules.EffectDef, spellKey string, caster playdb.Combatant) durationSpec {
	rounds := content.SpellEffectRounds(spellKey)
	switch {
	case def.Duration != nil:
		// The rider of an instantaneous spell keeps its own clock (Zombaria Viciosa: until the end
		// of the target's next turn). With no anchor (Ray of Frost anchors on the caster), endsOf
		// anchors it on each target, at the target's next turn: this round when it has not acted yet, the next when it has.
		d := durationSpec{Kind: def.Duration.Kind, Rounds: conv.Int32(def.Duration.Rounds)}
		if def.Duration.Anchor == rules.EffectAnchorCaster {
			d.Anchor = caster.ID
		}
		return d
	case rounds > 0:
		return durationSpec{Kind: rules.EffectDurationRounds, Rounds: int32(rounds), Anchor: caster.ID} //nolint:gosec // 10 rounds a minute
	case def.Concentration:
		return durationSpec{Kind: rules.EffectDurationConcentration}
	}
	return durationSpec{Kind: rules.EffectDurationUntilDismissed}
}

// groupOf is the group of an effect of a cast: the cast's, or one of its own for each creature (per_target).
func groupOf(def *rules.EffectDef, castID string) string {
	if def.PerTarget {
		return "" // addEffects makes one
	}
	return castID
}

// spellEffectGroups are the targets that get the effect together, each group with the modifiers
// it gets: all of them, or one by one for an effect that sets a base armor class.
func (s *Service) spellEffectGroups(ctx context.Context, c *combatTx, def *rules.EffectDef, taken []playdb.Combatant, opts castOpts) ([][]playdb.Combatant, [][]rules.EffectModifier, error) {
	common, _, err := s.modifiersFor(ctx, c, def, "", opts)
	if err != nil {
		return nil, nil, err
	}
	if def.PerTarget {
		var groups [][]playdb.Combatant
		var mods [][]rules.EffectModifier
		for _, t := range taken {
			groups, mods = append(groups, []playdb.Combatant{t}), append(mods, common)
		}
		return groups, mods, nil
	}
	if !hasBaseAC(def) {
		return [][]playdb.Combatant{taken}, [][]rules.EffectModifier{common}, nil
	}
	var groups [][]playdb.Combatant
	var mods [][]rules.EffectModifier
	for _, t := range taken {
		m, ok, err := s.modifiersForTarget(ctx, c, def, t, opts)
		if err != nil {
			return nil, nil, err
		}
		if ok {
			groups, mods = append(groups, []playdb.Combatant{t}), append(mods, m)
		}
	}
	return groups, mods, nil
}

// noEffectWhy says why a spell takes no hold of a target, "" when it may: a spell that picks a
// humanoid (Imobilizar Pessoa), a condition the creature is immune to, a creature too simple for
// Riso Histérico (SRD 5.1: an Intelligence score of 4 or less). A creature's own score (a steed has at least 6) is read when the sheet
// knows it, and the stat block's otherwise.
func (s *Service) noEffectWhy(content *rules.Content, def *rules.EffectDef, monsterKey string, score int) string {
	if monsterKey == "" {
		return ""
	}
	creature, known := content.CreatureByKey(monsterKey)
	if !known {
		return ""
	}
	if def.TargetType == rules.TargetTypeHumanoid && !combat.IsHumanoid(creature.Type) {
		return whyNotHumanoid
	}
	if i := slices.IndexFunc(def.Conditions, func(k string) bool { return immuneCreature(creature, k) }); i >= 0 {
		return whyImmuneTo(def.Conditions[i])
	}
	if def.Key == "spell:hideous-laughter" && steed.TooSimple(score, creature.Abilities) {
		return whyTooSimple
	}
	return ""
}

// whyImmuneTo is the reason of a creature immune to the condition; being charmed has its own words.
func whyImmuneTo(condition string) string {
	if condition == "condition:charmed" {
		return combat.PoolWhyCharmImmune
	}
	return whyImmune
}

// immuneCreature says the creature is immune to the condition.
func immuneCreature(creature rules.Creature, condition string) bool {
	return slices.ContainsFunc(creature.ConditionImmunities, func(n rules.NamedKey) bool { return n.Key == condition })
}

// abilityChoiceOf checks the ability a spell is cast for: Enhance Ability needs one of the six
// (SRD 5.1: Bull's Strength, Cat's Grace, Bear's Endurance, Fox's Cunning, Owl's Wisdom, Eagle's
// Splendor); any other spell takes none and ignores it.
func (s *Service) abilityChoiceOf(ctx context.Context, c *combatTx, spellKey, ability string) (string, error) {
	asks, err := s.spellAsksAbility(ctx, c, spellKey)
	if err != nil || !asks {
		return "", err
	}
	if !slices.Contains(effectAbilities, ability) {
		return "", connect.NewError(connect.CodeInvalidArgument, errors.New("ability_key must be one of str, dex, con, int, wis or cha for this spell"))
	}
	return ability, nil
}

// spellAsksAbility says the spell's effect holds an ability the caster chooses (Enhance Ability).
func (s *Service) spellAsksAbility(ctx context.Context, c *combatTx, spellKey string) (bool, error) {
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return false, err
	}
	def, ok := content.CombatSpellEffect(spellKey)
	return ok && slices.ContainsFunc(def.Modifiers, func(m rules.EffectModifier) bool { return m.Choose }), nil
}

// effectAbilities are the abilities an effect may be chosen for.
var effectAbilities = []string{"str", "dex", "con", "int", "wis", "cha"}
