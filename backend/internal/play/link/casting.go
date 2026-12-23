package link

import (
	"slices"
	"strings"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The reads casting outside a combat needs from the characters module (SRD 5.1,
// "Spellcasting"). Like the rest of this package they are plain types: the module
// that fills them and the one that reads them never import each other.

// CastSlot is a free spell slot a spell can be cast with.
type CastSlot struct {
	// Level is the slot's level, Pact says it is a pact magic slot, and Free how many
	// slots of this kind are free.
	Level int
	Pact  bool
	Free  int
}

// HealFeatures are the features of the healer that change a healing spell (the Life
// Domain: Disciple of Life, Blessed Healer and Supreme Healing).
type HealFeatures struct {
	Disciple, Blessed, Supreme bool
}

// Effects a spell can have that the server applies, as OutsideSpell.Effect says.
const (
	// EffectNarrated: the server applies nothing; the log records the cast.
	EffectNarrated = "narrated"
	// EffectHeal: the spell restores hit points (dice, or a fixed amount for Heal).
	EffectHeal = "heal"
	// EffectTempHP: the spell gives temporary hit points (False Life).
	EffectTempHP = "temp_hp"
	// EffectMaxHP: the spell raises the hit point maximum (Aid).
	EffectMaxHP = "max_hp"
	// EffectArmorClass: the spell sets the base armor class (Mage Armor).
	EffectArmorClass = "armor_class"
	// EffectSummon: the spell brings creatures.
	EffectSummon = "summon"
)

// OutsideSpell is a spell as a character casts it outside a combat: what the sheet
// says about it, the ways to cast it, how long it takes and lasts, and what the
// server applies. Spell is the same resolution a combat uses (CombatRoster.CombatSpell),
// at the slot level asked for.
type OutsideSpell struct {
	Spell Spell
	// Known, Prepared and CanRitual are what the sheet says about the spell; Ritual
	// is whether it carries the ritual tag.
	Known, Prepared, CanRitual, Ritual bool
	// CanCast says the spell can be cast the normal way: a cantrip, or a prepared
	// spell with a free slot, listed in Slots.
	CanCast bool
	Slots   []CastSlot
	// CastMinutes is how long casting takes (0: an action, a bonus action or a reaction)
	// and RitualMinutes how long the ritual version takes.
	CastMinutes, RitualMinutes int
	// Lasts says the spell stays after the cast; DurationSeconds is its timed duration
	// (0 when it has none to count) and RestEnds the rest that ends it by its length
	// ("short", "long" or "").
	Lasts           bool
	DurationSeconds int
	RestEnds        string
	// Effect is one of the Effect* constants.
	Effect string
	// Healing are the healer's features.
	Healing HealFeatures
	// NPC says the caster is an NPC: outside a combat no slot of its is counted.
	NPC bool
	// Grants are the granted_spell effects that give the spell (empty when none does).
	Grants []OutsideGrant
	// FeatureSummon says the spell is the summon of a table feature: only its grant casts it.
	FeatureSummon bool
}

// GrantedRitual says a grant casts the spell as a ritual.
func (o OutsideSpell) GrantedRitual() bool {
	return slices.ContainsFunc(o.Grants, func(g OutsideGrant) bool { return g.RitualOnly })
}

// GrantedWithoutSlot says a grant casts the spell with no slot, not as a ritual.
func (o OutsideSpell) GrantedWithoutSlot() bool {
	return slices.ContainsFunc(o.Grants, func(g OutsideGrant) bool { return !g.RitualOnly })
}

// HasFreeSlot says the caster has a free slot of this level and kind (pact or not).
func (o OutsideSpell) HasFreeSlot(level int, pact bool) bool {
	return slices.ContainsFunc(o.Slots, func(sl CastSlot) bool { return sl.Level == level && sl.Pact == pact })
}

// OutsideGrant is a way to cast a spell the character has from a granted_spell effect: with
// no slot, spending a use of Resource unless AtWill. RitualOnly limits it to the ritual way;
// AlsoWithSlot lets a spell slot cast it too. Ready says a cast works now (an at-will grant,
// or a use left). The spell attack bonus and the save DC come with GrantedCombatSpell.
type OutsideGrant struct {
	Source, SourcePT string
	AtWill           bool
	Resource         string
	UsesLeft         int
	Cost             int
	NoMaterial       bool
	AlsoWithSlot     bool
	RitualOnly       bool
	Ready            bool
	CastLevel        int // the level a cast with no slot has (0 for a cantrip): see combat.SpellGrant
}

// LevelOr is the level a cast of the spell through the grant has with no slot: the grant's cast level, or the
// spell's own level when the grant sets none or there is no grant (a nil g).
func (g *OutsideGrant) LevelOr(own int) int {
	if g == nil {
		return own
	}
	return max(g.CastLevel, own)
}

// GrantIndex is the place among the spell's grants of the one a casting finishes through: the grant of that source
// when there is one, or (for a casting that remembers none) the first that casts it the way the casting is, as a
// ritual or not. It is -1 when there is none.
func (o OutsideSpell) GrantIndex(source string, ritual bool) int {
	return slices.IndexFunc(o.Grants, func(g OutsideGrant) bool {
		return g.RitualOnly == ritual && (source == "" || g.Source == source)
	})
}

// SourceOf is the source of the grant a cast goes through: "" when there is no grant (a nil g).
func (g *OutsideGrant) SourceOf() string {
	if g == nil {
		return ""
	}
	return g.Source
}

// ScorchingRays is how many rays Scorching Ray makes at a slot level: 3 at its own level, one more for each level above.
func (sp Spell) ScorchingRays(slotLevel int) int {
	const baseRays = 3
	return baseRays + max(slotLevel-sp.Level, 0)
}

// GrantCastLevel is the level a cast made with no slot has when it is not the spell's own: the grant's cast level,
// else 0. A cast with a slot (noSlot false) or at the spell's own level has none to keep.
func GrantCastLevel(noSlot bool, level, own int) int {
	if !noSlot || level == own {
		return 0
	}
	return level
}

// MageArmor is what Mage Armor would do for a character: Wears says it wears armor (the
// spell asks for a creature that does not), AC the armor class it would have with the
// spell on it. Applies is false for a character with no sheet to work it out from (an
// NPC with a basic sheet).
type MageArmor struct {
	Applies bool
	Wears   bool
	AC      int
}

// SelfOnly says the spell reaches the caster alone: Self, and not an area that
// comes out of the caster (Mãos Flamejantes) or picks a creature at a ReachFt.
func (sp Spell) SelfOnly() bool {
	return sp.CasterOnly || (sp.RangeKind == rules.RangeSelf && !sp.Area && sp.ReachFt == 0)
}

// MaxTargetsAt is how many targets a spell takes at a slot level for a player:
// 0 means any number. An area takes any; a spell that says how many it takes (a
// table spell's target, or an SRD spell's worked out by the rules) takes that many
// and the extra ones of each slot level above its own, one attack roll for each
// when it is a spell attack (Raio Ardente a ray for each target); one that says
// nothing takes one, and one more for each level when the text says "an
// additional creature".
func (sp Spell) MaxTargetsAt(slotLevel int) int {
	switch {
	case sp.SelfOnly():
		return 0
	case sp.Key == MagicMissile:
		return sp.DartsAt(slotLevel) // a dart each, at most
	case sp.Key == ScorchingRay:
		return sp.ScorchingRays(slotLevel)
	case sp.Area:
		return 0
	case sp.TargetCount > 0:
		// What the spell says itself (a table spell's target, or an SRD spell's
		// worked out from its text): a spell attack takes that many too, one roll
		// for each.
		return sp.TargetCount + sp.TargetPerLevel*max(slotLevel-sp.Level, 0)
	case sp.AttackType != "":
		return 1
	case sp.ExtraTargetPerLevel:
		return 1 + max(slotLevel-sp.Level, 0)
	}
	return 1
}

// DartsAt is how many darts a slot level makes for the spell: Magic Missile's
// 3 + (level - 1), 0 for any other spell.
func (sp Spell) DartsAt(slotLevel int) int {
	if sp.Key != MagicMissile {
		return 0
	}
	return combat.MissileDarts(slotLevel)
}

const (
	// MagicMissile and ScorchingRay are the spells that share darts or rays among the targets.
	MagicMissile = "spell:magic-missile"
	// ScorchingRay is the SRD spell that shoots one ray at each target, as Magic Missile shoots darts.
	ScorchingRay = "spell:scorching-ray"
)

// Fits says the maneuver goes on a roll of the kind: a check of the skill and the ability (its targets,
// when it lists any), a save of the ability (its ability, when it names one), the initiative or a weapon attack.
func (m Maneuver) Fits(applies, skillKey, ability string) bool {
	if m.Applies != applies {
		return false
	}
	switch applies {
	case rules.ManeuverCheck:
		return len(m.Targets) == 0 || slices.ContainsFunc(m.Targets, func(t string) bool {
			return t == "check."+ability || (strings.HasPrefix(skillKey, "skill:") && t == "skill."+strings.TrimPrefix(skillKey, "skill:"))
		})
	case rules.ManeuverSave:
		return m.Ability == "" || m.Ability == ability
	case rules.ManeuverAttack:
		return true // any weapon attack; the attack roll refuses a spell attack and an NPC attacker (checkManeuver)
	}
	return true
}
