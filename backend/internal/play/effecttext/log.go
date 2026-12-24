package effecttext

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// LogChange is what a line of the log of an effect says happened, by the word its event keeps.
var LogChange = map[string]playv1.CombatLogEffectChange{
	"added":      playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_ADDED,
	"ended":      playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_ENDED,
	"duration":   playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_DURATION_CHANGED,
	"saved":      playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_SAVED,
	"failed":     playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_SAVE_FAILED,
	"damage":     playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_DAMAGE,
	"skipped":    playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_SAVE_SKIPPED,
	"temp_hp":    playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_TEMP_HP,
	"zone_moved": playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_ZONE_MOVED,
}

// ModifierKind maps the kinds of modifier a card shows.
var ModifierKind = map[string]playv1.EffectModifierKind{
	rules.ModifierRollDie:           playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_ROLL_DIE,
	rules.ModifierACBonus:           playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_AC_BONUS,
	rules.ModifierSpeedMultiplier:   playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_SPEED_MULTIPLIER,
	rules.ModifierSaveAdvantage:     playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_SAVE_ADVANTAGE,
	rules.ModifierExtraAction:       playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_EXTRA_ACTION,
	rules.ModifierNoMove:            playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_NO_MOVE,
	rules.ModifierNoAction:          playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_NO_ACTION,
	rules.ModifierNoReaction:        playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_NO_REACTION,
	rules.ModifierRollBonus:         playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_ROLL_BONUS,
	rules.ModifierTempHP:            playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_TEMP_HP,
	rules.ModifierResistance:        playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_RESISTANCE,
	rules.ModifierAttackAdvantage:   playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_ATTACK_ADVANTAGE,
	rules.ModifierSaveDisadvantage:  playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_SAVE_DISADVANTAGE,
	rules.ModifierCheckDisadvantage: playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_CHECK_DISADVANTAGE,
	rules.ModifierWeaponHitDamage:   playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_WEAPON_HIT_DAMAGE,
	rules.ModifierNoHealing:         playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_NO_HEALING,
	rules.ModifierAttackedAdvantage: playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_ATTACKED_ADVANTAGE,

	rules.ModifierAttackedDisadvantage: playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_ATTACKED_DISADVANTAGE,
	rules.ModifierDuplicates:           playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_DUPLICATES,
	rules.ModifierWeaponBonus:          playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_WEAPON_BONUS,
	rules.ModifierMinAC:                playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_MIN_AC,
	rules.ModifierClimbAsWalk:          playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_CLIMB_AS_WALK,
}
