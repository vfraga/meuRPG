package effecttext

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

func clamp(n, lo, hi int) int32 { return conv.Int32(min(max(n, lo), hi)) }

// rollKindProto maps the rolls a modifier touches.
var rollKindProto = map[string]playv1.EffectRollKind{
	rules.RollAppliesAttack: playv1.EffectRollKind_EFFECT_ROLL_KIND_ATTACK,
	rules.RollAppliesSave:   playv1.EffectRollKind_EFFECT_ROLL_KIND_SAVE,
	rules.RollAppliesCheck:  playv1.EffectRollKind_EFFECT_ROLL_KIND_CHECK,
}

// ModifierProto is a modifier as an effect's card shows it.
func ModifierProto(m rules.EffectModifier) *playv1.EffectModifier {
	out := &playv1.EffectModifier{
		Kind: ModifierKind[m.Kind], Die: clamp(m.Die, 0, 100), Sign: clamp(m.Sign, -1, 1), Value: clamp(m.Value, -1000, 1000),
		Abilities: m.Abilities, AllowedActions: m.Allowed, MaxWeaponAttacks: clamp(m.MaxWeaponAttacks, 0, 10),
		ResistanceKind: m.ResistanceKind, DamageTypes: m.DamageTypes, WeaponKey: m.WeaponKey, WeaponNamePt: m.WeaponNamePT,
	}
	if m.Kind == rules.ModifierOnMoveDamage { // the dice: die is the faces, value how many
		out.Value, out.DamageTypes = clamp(m.Dice, 0, 100), []string{m.DamageType}
	}
	for _, a := range m.AppliesTo {
		if k, ok := rollKindProto[a]; ok {
			out.AppliesTo = append(out.AppliesTo, k)
		}
	}
	return out
}

// Card is a modifier of an effect's card, with the details of a weapon_hit_damage: what the caster's own card
// reads. The mark a marked_target leaves on its target carries no modifier, so no other player is ever given
// these numbers.
func Card(m rules.EffectModifier, names func(string) string) *playv1.EffectModifier {
	out := ModifierProto(m)
	if m.Kind != rules.ModifierWeaponHitDamage {
		return out
	}
	out.Hit = &playv1.WeaponHitDamage{
		Trigger: m.Trigger, Die: clamp(m.Die, 0, 100), Dice: clamp(m.Dice, 0, 100), PerSlotDice: clamp(m.PerSlotDice, 0, 100),
		MaxDice: clamp(m.MaxDice, 0, 100), DamageTypeKey: m.DamageType, Save: m.Save, ConditionKeys: m.OnFailConditions,
		ConditionDuration: m.ConditionDuration, SpellAttacks: m.SpellAttacks,
	}
	if m.DamageType != "" {
		out.Hit.DamageTypePt = names(m.DamageType)
	}
	for _, k := range m.OnFailConditions {
		out.Hit.ConditionNamesPt = append(out.Hit.ConditionNamesPt, names(k))
	}
	return out
}
