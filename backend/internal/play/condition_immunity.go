package play

import (
	"context"
	"slices"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// A character's sheet can make it immune to conditions (a table's condition_immunity effect): no
// spell, rider, trap or hold puts the condition on it. A creature's or an NPC's immunities come from
// its stat block and ride on its traits the same way (rules.Content.ConditionImmunities); the immunity
// a lasting effect gives (Heroism) is read from the states (combat.ImmuneTo).

// sheetImmuneTo says the traits make the sheet immune to the condition.
func sheetImmuneTo(t link.Traits, condition string) bool {
	return slices.ContainsFunc(t.ConditionImmunities, func(i link.ConditionImmunity) bool {
		return slices.Contains(i.Conditions, condition)
	})
}

// immuneToCondition says the combatant's sheet, or its stat block, makes it immune to the condition.
func (c *combatTx) immuneToCondition(ctx context.Context, who playdb.Combatant, condition string) (bool, error) {
	if condition == "" {
		return false, nil
	}
	sheet, err := c.svc.sheetOf(ctx, c.tx, c.session.CampaignID, who)
	if err != nil {
		return false, err
	}
	return sheetImmuneTo(sheet.Traits, condition), nil
}

// sheetImmunities are the conditions each of the combatants is immune to by its sheet, by combatant.
func (c *combatTx) sheetImmunities(ctx context.Context, targets []playdb.Combatant) (map[string]link.Traits, error) {
	out := make(map[string]link.Traits, len(targets))
	for _, t := range targets {
		sheet, err := c.svc.sheetOf(ctx, c.tx, c.session.CampaignID, t)
		if isCreature(t) && connect.CodeOf(err) == connect.CodeNotFound {
			continue // a creature the content does not know has no stat block to be immune by
		}
		if err != nil {
			return nil, err
		}
		out[t.ID] = sheet.Traits
	}
	return out, nil
}

// A ward (Protection from Evil and Good) keeps off its bearer the conditions that a creature of its types gives. A
// condition the master sets by hand does not come through here.

// wardKeeps says a ward of the target keeps the condition that the source gives off it.
func (s *Service) wardKeeps(ctx context.Context, c *combatTx, source, target playdb.Combatant, conditions ...string) (bool, error) {
	states, err := s.readStates(ctx, c.tx, c.enc.ID)
	if err != nil {
		return false, err
	}
	wards := effectWards(states, target.ID)
	if len(wards) == 0 || len(conditions) == 0 {
		return false, nil
	}
	typ, err := s.typeOfTarget(ctx, c, source)
	_, kept := combat.WardKeeping(wards, typ, conditions...)
	return kept, err
}

// giveConditionFrom is giveCondition for a condition the source gives: a ward of the target may keep it off. A target that
// has the condition already keeps nothing off.
func (s *Service) giveConditionFrom(ctx context.Context, c *combatTx, source, t playdb.Combatant, key string, h *castHit) error {
	if slices.Contains(t.Conditions, key) {
		return nil
	}
	kept, err := s.wardKeeps(ctx, c, source, t, key)
	if err != nil {
		return err
	}
	if kept {
		h.NoEffectWhy = whyWarded // the refusal and its reason, which only the master reads
		return nil
	}
	return s.giveCondition(ctx, c, t, key, h)
}

// effectSaveExtras are the circumstances of an effect's new save that its sheet does not give: advantage after damage
// asks (Riso Histérico, SRD), and against a condition that a creature a ward holds against gave (caster is the zero
// value when the effect does not know its caster).
func (s *Service) effectSaveExtras(ctx context.Context, tx pgx.Tx, campaignID string, states map[string][]playdb.CombatantState, st playdb.CombatantState, caster, target playdb.Combatant, onDamage bool) ([]combat.Source, error) {
	var out []combat.Source
	if onDamage {
		out = append(out, combat.Source{Kind: combat.SourceEffectSave, Effect: combat.ModeAdvantage})
	}
	wards := effectWards(states, target.ID)
	if len(wards) == 0 || caster.ID == "" {
		return out, nil
	}
	sheet, err := s.sheetOf(ctx, tx, campaignID, caster)
	if w, ok := combat.WardKeeping(wards, creatureTypeOf(sheet), st.ConditionKeys...); ok {
		out = append(out, combat.Source{Kind: combat.SourceTargetWard, Effect: combat.ModeAdvantage, Condition: w.Key})
	}
	return out, err
}
