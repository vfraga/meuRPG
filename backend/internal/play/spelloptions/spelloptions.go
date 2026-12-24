// Package spelloptions is the cast options a character's table features offer (the engine's spell_modifier effect), over
// plain values: the options that fit a spell, the list the cast sheet shows and what the ones that apply do to the damage.
package spelloptions

import (
	"cmp"
	"math"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/vitalsdiff"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// Facts is what an option reads of a spell: its level and school and the damage types it deals.
type Facts struct {
	level  int
	school string
	types  []string
}

// FactsOfSpell is what the options read of a spell as it is cast.
func FactsOfSpell(sp link.Spell) Facts {
	f := Facts{level: sp.Level, school: sp.School}
	for _, d := range sp.Damages {
		if !slices.Contains(f.types, d.DamageType) {
			f.types = append(f.types, d.DamageType)
		}
	}
	return f
}

// Fits says the modifier is for the spell (rules.SpellModifierFits, which the sheet's cantrip lines read too).
func (f Facts) Fits(m link.SpellModifier) bool {
	return rules.SpellModifierFits(m.AppliesTo, f.level, f.school, f.types)
}

// SwapTypes are the damage types a swap lets the caster pick for the spell: the effect's types, when the spell
// deals damage of one of them, except those it already deals. Nil when the swap does not fit.
func (f Facts) SwapTypes(m link.SpellModifier) []string {
	if m.Change != rules.SpellChangeDamageTypeSwap || !slices.ContainsFunc(f.types, func(t string) bool { return slices.Contains(m.From, t) }) {
		return nil
	}
	var out []string
	for _, t := range m.From {
		if !slices.Contains(f.types, t) {
			out = append(out, t)
		}
	}
	return out
}

// AlwaysOn says the option applies without being ticked.
func AlwaysOn(m link.SpellModifier) bool {
	return rules.SpellModifierAlwaysOn(m.Resource, m.Change)
}

// Tick is an option the caster ticked, with the damage type a swap picked.
type Tick struct {
	Mod  link.SpellModifier
	Pick string
}

// Apply gives the spell what the options that apply do to its damage: the always-on ones and the
// ticked ones, swaps first so the others see the new type.
func Apply(sp link.Spell, mods []link.SpellModifier, ticks []Tick, slotLevel int) link.Spell {
	f := FactsOfSpell(sp)
	sp.Damages = slices.Clone(sp.Damages)
	for _, t := range ticks {
		if t.Mod.Change == rules.SpellChangeDamageTypeSwap && f.Fits(t.Mod) {
			sp.SwapDamage(t.Mod, t.Pick)
		}
	}
	for _, m := range mods {
		if m.Change == rules.SpellChangeDamageTypeSwap || !f.Fits(m) {
			continue
		}
		if !AlwaysOn(m) && !slices.ContainsFunc(ticks, func(t Tick) bool { return t.Mod.Key == m.Key }) {
			continue
		}
		sp.AddDamage(m, slotLevel)
	}
	return sp
}

// FactsOfDetails is what the options read of a spell the rules know: the types its damage can be of.
func FactsOfDetails(det *rules.SpellDetails) Facts {
	f := Facts{level: det.Spell.Level, school: det.Spell.School}
	for _, d := range det.Damage {
		if d.Type != "" && !slices.Contains(f.types, d.Type) {
			f.types = append(f.types, d.Type)
		}
	}
	return f
}

// For lists the options that fit a spell, for the cast sheet.
func For(f Facts, mods []link.SpellModifier, vitals *playv1.CharacterVitals) []*rulesv1.SpellTableOption {
	var out []*rulesv1.SpellTableOption
	for _, m := range mods {
		if !f.Fits(m) {
			continue
		}
		o := &rulesv1.SpellTableOption{
			Key: m.Key, NamePt: m.NamePT, SummaryPt: m.TextPT, Change: m.Change, AlwaysOn: AlwaysOn(m), Resource: m.Resource, Allowed: true,
			DamageTypeKeys: f.SwapTypes(m),
		}
		if m.Change == rules.SpellChangeDamageTypeSwap && len(o.DamageTypeKeys) == 0 {
			continue
		}
		if m.Resource != "" {
			left, _ := vitalsdiff.PoolLeft(vitals, m.Resource)
			o.UsesLeft, o.Cost = max(left, 0), conv.Int32(min(Cost(m), math.MaxInt32))
			if int(left) < Cost(m) {
				o.Allowed, o.DisabledReasonPt = false, "Sem usos do recurso."
			}
		}
		out = append(out, o)
	}
	return out
}

// Cost is how many uses of its resource an option spends: the cost the feature says, at least 1.
func Cost(m link.SpellModifier) int { return max(m.Cost, 1) }

// HasDie says an option of the character adds dice.
func HasDie(mods []link.SpellModifier) bool {
	return slices.ContainsFunc(mods, func(m link.SpellModifier) bool { return m.Dice > 0 })
}

// CantripDies are the dice the always-on options add to the hit of a cantrip that rolls to hit, of the line's damage
// type when the option names none; none when det is nil (the attack is no spell).
func CantripDies(det *rules.SpellDetails, mods []link.SpellModifier, lineType string) []link.Die {
	if det == nil {
		return nil
	}
	f := FactsOfDetails(det)
	var out []link.Die
	for _, m := range mods {
		if m.Change == rules.SpellChangeBonusDamage && m.Dice > 0 && AlwaysOn(m) && f.Fits(m) {
			out = append(out, link.Die{Key: m.Key, NamePT: m.NamePT, DamageType: cmp.Or(m.BonusType, lineType), Count: m.Dice, Sides: m.Sides})
		}
	}
	return out
}
