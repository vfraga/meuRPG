// Package effectmods works out the modifiers and the definition of a catalog effect as one cast makes them, over plain values:
// the weapon_hit_damage of a spell (the caster's share and the targets'), the dice a slot level adds and the claim on the temporary
// hit points an effect set.
package effectmods

import (
	"encoding/json"
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/play/enchant"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// HitModifier is the weapon_hit_damage modifier of an effect's modifiers.
func HitModifier(mods []rules.EffectModifier) (rules.EffectModifier, bool) {
	i := slices.IndexFunc(mods, func(m rules.EffectModifier) bool { return m.Kind == rules.ModifierWeaponHitDamage })
	if i < 0 {
		return rules.EffectModifier{}, false
	}
	return mods[i], true
}

// HitDiceAt is the dice a weapon_hit_damage rolls when cast levelsAbove slot levels above the spell's own: Dice
// and PerSlotDice for each level, up to MaxDice when it has one.
func HitDiceAt(m rules.EffectModifier, levelsAbove int) int {
	n := m.Dice + m.PerSlotDice*max(levelsAbove, 0)
	if m.MaxDice > 0 {
		n = min(n, m.MaxDice)
	}
	return n
}

// HitAtSlot is the modifiers with each weapon_hit_damage worked out for the slot: its Dice set to what the
// slot gives and its PerSlotDice zeroed, so the row says what to roll. The given modifiers are not changed.
func HitAtSlot(mods []rules.EffectModifier, levelsAbove int) []rules.EffectModifier {
	out := slices.Clone(mods)
	for i, m := range out {
		if m.Kind == rules.ModifierWeaponHitDamage {
			out[i].Dice, out[i].PerSlotDice = HitDiceAt(m, levelsAbove), 0
		}
	}
	return out
}

// WithoutHit is the modifiers that are not a weapon_hit_damage: what a spell with both kinds of block puts
// on its targets (the hit modifier is the caster's alone).
func WithoutHit(mods []rules.EffectModifier) []rules.EffectModifier {
	return slices.DeleteFunc(slices.Clone(mods), func(m rules.EffectModifier) bool { return m.Kind == rules.ModifierWeaponHitDamage })
}

// OnlyHit is the weapon_hit_damage modifiers: what the caster's own row carries.
func OnlyHit(mods []rules.EffectModifier) []rules.EffectModifier {
	return slices.DeleteFunc(slices.Clone(mods), func(m rules.EffectModifier) bool { return m.Kind != rules.ModifierWeaponHitDamage })
}

// TargetSide is the effect a spell with a weapon_hit_damage leaves on its targets: the effect without the hit
// modifier, nil when nothing else is left (a spell that only adds damage to the caster's hits).
func TargetSide(def *rules.EffectDef) *rules.EffectDef {
	rest := WithoutHit(def.Modifiers)
	if len(rest) == 0 && len(def.Conditions) == 0 {
		return nil
	}
	cast := *def
	cast.Modifiers, cast.TagsPT = rest, rules.EffectTagsPT(rest)
	return &cast
}

// RowTags are the tags of the effect for one of its rows when the effect has a weapon_hit_damage: the caster's
// row reads the damage it adds to its hits, any other row what the spell does to its creature, never the damage.
func RowTags(def *rules.EffectDef, mods []rules.EffectModifier) []string {
	if _, has := HitModifier(def.Modifiers); !has {
		return def.TagsPT
	}
	if _, ownsHit := HitModifier(mods); ownsHit {
		return rules.EffectTagsPT(OnlyHit(def.Modifiers))
	}
	return rules.EffectTagsPT(WithoutHit(def.Modifiers))
}

// ClaimedTempHP is the modifiers with the claim on their temp_hp set to the pool the effect set (none when pool is 0).
// The modifier's value stays the spell's own number, which the card shows.
func ClaimedTempHP(mods []rules.EffectModifier, pool int) []byte {
	out := slices.Clone(mods)
	for i := range out {
		if out[i].Kind == rules.ModifierTempHP {
			out[i].Claim, out[i].Unclaimed = pool, pool == 0
		}
	}
	body, _ := json.Marshal(out)
	return body
}

// DefAtSlot is the effect as a cast levelsAbove slot levels above the spell's own makes it: the
// damage of its trigger grows (Acid Arrow's later damage), and so does the bonus it puts on a weapon (Magic Weapon). The catalog's entry is not changed.
func DefAtSlot(def *rules.EffectDef, levelsAbove int) *rules.EffectDef {
	if slices.ContainsFunc(def.Modifiers, isWeaponBonus) {
		return weaponAtSlot(def, levelsAbove)
	}
	if def.Trigger == nil || def.Trigger.PerSlotLevel == "" || levelsAbove < 1 {
		return def
	}
	cast, trigger := *def, *def.Trigger
	trigger.Dice = trigger.DiceAt(levelsAbove)
	cast.Trigger = &trigger
	return &cast
}

func isWeaponBonus(m rules.EffectModifier) bool { return m.Kind == rules.ModifierWeaponBonus }

// weaponAtSlot is a weapon bonus at the slot.
func weaponAtSlot(def *rules.EffectDef, levelsAbove int) *rules.EffectDef {
	cast := *def
	cast.Modifiers = slices.Clone(def.Modifiers)
	for i, m := range cast.Modifiers {
		if isWeaponBonus(m) {
			cast.Modifiers[i].Value = enchant.BonusAt(levelsAbove)
		}
	}
	return &cast
}

// DefAtCast is the effect as this cast puts it: at its slot, and on the weapon it was cast on.
func DefAtCast(def *rules.EffectDef, sp link.Spell, slotLevel int) *rules.EffectDef {
	def = DefAtSlot(def, slotLevel-sp.Level)
	if sp.WeaponKey == "" {
		return def
	}
	cast := *def
	cast.Modifiers = slices.Clone(def.Modifiers)
	for i, m := range cast.Modifiers {
		if isWeaponBonus(m) {
			cast.Modifiers[i].WeaponKey, cast.Modifiers[i].WeaponNamePT = sp.WeaponKey, sp.WeaponName
		}
	}
	return &cast
}
