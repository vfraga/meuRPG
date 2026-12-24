package play

import (
	"context"
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The creature type in the spells (SRD 5.1, RN-02, RN-10).
// The spells of the table spellTypeRules (rules/combat) read a target's type.
// The type is the sheet's Traits.CreatureType, and creatureTypeOf is the one place that reads it.
// A character and a creature with no type entry have none, and are as they ever were.

// creatureTypeOf is the SRD creature type of a sheet ("undead"), empty when it has none.
func creatureTypeOf(sheet link.Sheet) string {
	return sheet.Traits.CreatureType
}

// typeOfTarget is the SRD creature type of a combatant ("undead"), empty when it has none.
func (s *Service) typeOfTarget(ctx context.Context, c *combatTx, t playdb.Combatant) (string, error) {
	sheet, err := s.sheetOf(ctx, c.tx, c.session.CampaignID, t)
	if err != nil {
		return "", err
	}
	return creatureTypeOf(sheet), nil
}

// noLifeMagic says why the spell does nothing to the target ("" when it may) when it has no effect on undead or constructs
// (combat.LifeMagicNoEffect): the slot is spent anyway, a player is told only that nothing happened and the master reads the reason (combat.CauseUndeadConstruct.Why()).
func (s *Service) noLifeMagic(ctx context.Context, c *combatTx, spellKey string, t playdb.Combatant) (string, error) {
	typ, err := s.typeOfTarget(ctx, c, t)
	if err != nil || !combat.LifeMagicNoEffect(spellKey, typ) {
		return "", err
	}
	return combat.CauseUndeadConstruct.Why(), nil
}

// cannotHear says the target of a spell that needs hearing (combat.SpellNeedsHearing) is deafened or inside a Silence: the
// only rule that reads the Silence's deafness, which is a view (withSilenceDeaf) for every other.
func (s *Service) cannotHear(ctx context.Context, c *combatTx, spellKey string, t playdb.Combatant) (bool, error) {
	if !combat.SpellNeedsHearing(spellKey) {
		return false, nil
	}
	zs, err := listZones(ctx, c)
	if err != nil {
		return false, err
	}
	cs, err := mountsOf(ctx, c.q, c.enc.ID, t, silencing(zs))
	return slices.Contains(t.Conditions, conditionDeafened) || silencedBy(zs, boardOf(c.enc), cs, t), err
}

// spellTypeRule is the rule the target's creature type and hearing give the spell (combat.SpellTypeRule), the one that may
// stop the save before the roll: a spell it stops leaves the hit with no effect and the master's reason.
func (s *Service) spellTypeRule(ctx context.Context, c *combatTx, sp link.Spell, target playdb.Combatant, sheet link.Sheet, hit *castHit) (combat.TypeRule, error) {
	deaf, err := s.cannotHear(ctx, c, sp.Key, target)
	if err != nil {
		return combat.TypeRule{}, err
	}
	rule := combat.SpellTypeRule(sp.Key, creatureTypeOf(sheet), deaf)
	if rule.NoEffect {
		hit.Lasting, hit.NoEffectWhy = lastingNoEffect, rule.Cause.Why()
	}
	return rule, nil
}
