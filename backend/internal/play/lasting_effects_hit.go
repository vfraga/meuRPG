package play

import (
	"cmp"
	"context"
	"errors"
	"slices"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/effectmods"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// What a spell that adds damage to the caster's hits leaves (#577): the effect rides on the CASTER, not
// on the spell's target. Its row carries the weapon_hit_damage modifier with the dice worked out for the slot
// the cast used (Dice set, PerSlotDice zeroed, as effectmods.DefAtSlot does for a trigger), and the spell's save DC.
// For the trigger marked_target the cast also writes a second row of the same group on the TARGET: a mark with
// no modifier and no condition, as visible to the players as the effect (they read its name and nothing more),
// whose source is the caster. The public mark is on the marked creature alone: the caster's own row is then read by
// the caster's player and the master. An effect that also has what a spell does to its targets (conditions, other
// modifiers) leaves that on them as a row of its own, which is then the mark. The pair is found by the
// group, the key and the source, so it needs no column of its own, ends with the caster's concentration like any
// row it holds, and the undo of the cast (ev.Lasting.Effects) takes both away. A recast ends the old pair first:
// the new concentration ends the old one's rows (concentrate) before this runs.

// applyHitSpell puts the effect of a spell with a weapon_hit_damage in its two places: what the effect does to
// its targets (conditions, the other modifiers) lands on them like any lasting spell, and the hit modifier stays on the
// caster's own row, with the dice worked out for the slot. A marked_target also leaves a mark on its target. One
// concentration holds all the rows, so its end ends them together.
func (s *Service) applyHitSpell(
	ctx context.Context, c *combatTx, cs []playdb.Combatant, sp link.Spell, slotLevel int, caster playdb.Combatant, targs []playdb.Combatant, ability string, def *rules.EffectDef, made *actionEvent,
) error {
	var onTargets []playdb.CombatantState
	if side := effectmods.TargetSide(def); side != nil {
		var err error
		if onTargets, err = s.putLastingOnTargets(ctx, c, cs, sp, slotLevel, caster, targs, ability, side, made); err != nil {
			return err
		}
	} else {
		for i := range made.Hits {
			made.Hits[i].Lasting = lastingApplied
		}
	}
	rows, err := s.putHitRows(ctx, c, cs, sp, slotLevel, caster, targs, def, made, onTargets)
	if err != nil {
		return err
	}
	if made.Lasting == nil {
		made.Lasting = &lastingEvent{Key: sp.Key, Change: "added"}
	}
	for _, r := range rows {
		made.Lasting.Targets = append(made.Lasting.Targets, r.CombatantID)
		made.Lasting.Effects = append(made.Lasting.Effects, r.ID)
	}
	return nil
}

// putHitRows writes the caster's row of the hit modifier and, for a marked_target whose target the effect did not
// reach with a row of its own, the mark.
func (s *Service) putHitRows(
	ctx context.Context, c *combatTx, cs []playdb.Combatant, sp link.Spell, slotLevel int, caster playdb.Combatant, targs []playdb.Combatant, def *rules.EffectDef, made *actionEvent, onTargets []playdb.CombatantState,
) ([]playdb.CombatantState, error) {
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return nil, err
	}
	hits, _ := effectmods.HitModifier(def.Modifiers)
	spec := effectSpec{
		key: sp.Key, sourceKind: "spell", def: def, caster: &caster, group: made.CastID, targets: []playdb.Combatant{caster},
		dur: spellEffectDuration(content, def, sp.Key, caster), concentration: def.Concentration,
		conditions: []string{}, modifiers: effectmods.HitAtSlot(effectmods.OnlyHit(def.Modifiers), slotLevel-sp.Level),
	}
	if sp.CasterDC > 0 {
		spec.dc = new(clamp32(sp.CasterDC, 1, 40))
	}
	rows, err := s.addEffects(ctx, c, cs, spec)
	if err != nil || hits.Trigger != rules.HitTriggerMarkedTarget || len(targs) != 1 {
		return rows, err
	}
	if slices.ContainsFunc(onTargets, func(r playdb.CombatantState) bool { return r.CombatantID == targs[0].ID }) {
		return rows, nil // the effect's own row on the target is the mark
	}
	marks, err := s.addEffects(ctx, c, cs, markSpec(spec, def, targs))
	return append(rows, marks...), err
}

// markSpec is the effect of the mark a marked_target puts on its target: the spell's own clock and group, and
// nothing a player reads but the spell's name (or its player label), as visible as the effect is.
func markSpec(spec effectSpec, def *rules.EffectDef, targs []playdb.Combatant) effectSpec {
	spec.def, spec.targets, spec.dc = nil, targs, nil
	spec.modifiers, spec.conditions = []rules.EffectModifier{}, []string{}
	spec.audience, spec.label = def.Visibility, cmp.Or(def.PlayerLabelPT, def.NamePT)
	return spec
}

// checkHitTargets refuses, before anything is spent, a cast of a marked_target spell that has no one creature to
// mark: it needs exactly one target, and not the caster.
func (f *castFlow) checkHitTargets(ctx context.Context) error {
	content, err := f.s.contentOf(ctx, f.c)
	if err != nil {
		return err
	}
	def, ok := content.CombatSpellEffect(f.sp.Key)
	if !ok {
		return nil
	}
	if hit, has := effectmods.HitModifier(def.Modifiers); !has || hit.Trigger != rules.HitTriggerMarkedTarget {
		return nil
	}
	if len(f.targs) != 1 || f.targs[0].ID == f.caster.ID {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("this spell marks one creature: pick exactly one target, and not the caster"))
	}
	return nil
}

// markedIDOf is the id of the creature the caster's row of a marked_target spell marked, for the caster's player and
// the master; empty for any other effect or reader. It is empty too when the viewer does not see the creature (a hidden
// one, or one the fog hides), so the id never tells a player a creature is there (RN-10). The mark is the row of the
// same casting on the creature (carriesMark), so it needs no column.
func (ev *effectViewer) markedIDOf(f playdb.CombatantState, caster playdb.Combatant) string {
	if hit, ok := effectmods.HitModifier(effectModifiers(f)); !ok || hit.Trigger != rules.HitTriggerMarkedTarget {
		return ""
	}
	if !ev.v.master && !ev.v.owns(caster) {
		return ""
	}
	for id, rows := range statesOf(ev.d.states) {
		target, ok := ev.byID[id]
		if ok && id != f.CombatantID && carriesMark(rows, f) && ev.v.sees(target) {
			return id
		}
	}
	return ""
}

// othersCasterRow says the row is the caster's own of a spell that marks one creature and the viewer does not play the
// caster: such a player reads the mark alone.
func (ev *effectViewer) othersCasterRow(st playdb.CombatantState) bool {
	hit, ok := effectmods.HitModifier(effectModifiers(st))
	return ok && hit.Trigger == rules.HitTriggerMarkedTarget && !ev.v.owns(ev.byID[conv.OrZero(st.SourceID)])
}

// markCaster is the creature that holds the caster's own row of a spell that marks one creature, "" with none among rows.
func markCaster(rows []playdb.CombatantState) string {
	for _, st := range rows {
		if hit, ok := effectmods.HitModifier(effectModifiers(st)); ok && hit.Trigger == rules.HitTriggerMarkedTarget {
			return st.CombatantID
		}
	}
	return ""
}
