package link

import (
	"slices"
	"strings"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// What a table feature's spell option does to the damage of a spell (the engine's spell_modifier effect).

// damageTypePrefix starts the key of an SRD damage type.
const damageTypePrefix = "damage-type:"

// SwapDamage turns the damage of the swap's types into the picked one.
func (sp *Spell) SwapDamage(m SpellModifier, pick string) {
	for i, d := range sp.Damages {
		if slices.Contains(m.From, d.DamageType) {
			sp.Damages[i].DamageType = pick
		}
	}
}

// AddDamage adds a bonus damage or the extra dice of a higher slot to the spell's damage of the type it names.
func (sp *Spell) AddDamage(m SpellModifier, slotLevel int) {
	switch m.Change {
	case rules.SpellChangeBonusDamage:
		typ := m.BonusType
		if typ == "" {
			typ = sp.Damages[0].DamageType
		}
		if m.Dice > 0 {
			sp.addDie(m, typ)
			return
		}
		if i := slices.IndexFunc(sp.Damages, func(d Dice) bool { return d.DamageType == typ }); i >= 0 {
			sp.Damages[i].Bonus += m.Bonus
			return
		}
		sp.Damages = append(sp.Damages, Dice{Bonus: m.Bonus, DamageType: typ})
	case rules.SpellChangeExtraDice:
		over := slotLevel - sp.Level
		if sp.Level == 0 || over <= 0 {
			return
		}
		i := slices.IndexFunc(sp.Damages, func(d Dice) bool {
			return d.Count > 0 && d.Sides > 0 && (!strings.HasPrefix(m.AppliesTo, damageTypePrefix) || d.DamageType == m.AppliesTo)
		})
		if i >= 0 {
			sp.Damages[i].Count += m.ExtraDice * over
		}
	}
}

// addDie adds the dice of a bonus to the spell. A spell that rolls to hit takes them on its hit; one that does not takes
// them on its damage of that type, or as a damage of their own when it deals none of that type.
func (sp *Spell) addDie(m SpellModifier, typ string) {
	if sp.AttackType == "" && !slices.ContainsFunc(sp.Damages, func(d Dice) bool { return d.DamageType == typ }) {
		sp.Damages = append(sp.Damages, Dice{Count: m.Dice, Sides: m.Sides, DamageType: typ})
		return
	}
	sp.Dies = append(sp.Dies, Die{Key: m.Key, NamePT: m.NamePT, DamageType: typ, Count: m.Dice, Sides: m.Sides})
}
