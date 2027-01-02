// Package statblock reads the actions of a stat block over plain values: the one an attack of an NPC's basic sheet was made
// from, its name and the action as the spell machinery reads it.
package statblock

import (
	"slices"
	"strings"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// MaxAttackName is the longest attack name a basic sheet keeps (characters.maxAttackNameLength): the
// name of a sheet attack made from a stat block action is the action's, cut to it.
const MaxAttackName = 40

// ByCutName finds the attack action that a basic sheet's attack is made from: the one whose name, cut to
// the length a basic sheet keeps, is the attack's. When several share the cut name, the one whose numbers are
// the attack's. Actions the numbers do not tell apart match none (a limit or a rider is never taken from the
// wrong one), and ambiguous says that at least one of them is limited.
func ByCutName(p *rules.MonsterPlan, at link.Attack) (plan rules.ActionPlan, ambiguous, ok bool) {
	var found []rules.ActionPlan
	for _, a := range p.Actions {
		if a.Attack != nil && cutName(a.NamePT) == at.Name {
			found = append(found, a)
		}
	}
	if len(found) > 1 {
		found = slices.DeleteFunc(found, func(a rules.ActionPlan) bool { return !sameNumbers(a, at) })
		if len(found) > 1 {
			return rules.ActionPlan{}, slices.ContainsFunc(found, func(a rules.ActionPlan) bool { return a.Usage.Limited() }), false
		}
	}
	if len(found) != 1 {
		return rules.ActionPlan{}, false, false
	}
	return found[0], false, true
}

// sameNumbers says the sheet's attack has the numbers of the action: the attack bonus, the first damage part
// and the range as basicAttackOf writes them.
func sameNumbers(a rules.ActionPlan, at link.Attack) bool {
	if a.Attack == nil || len(a.Damage) == 0 {
		return false
	}
	d := a.Damage[0]
	return a.Attack.Bonus == at.ToHit && d.Dice.Count == at.DiceCount && d.Dice.Sides == at.DiceSides &&
		d.Dice.Bonus == at.DiceBonus && d.TypeKey == at.DamageType && sheetRangeOf(a.Attack) == at.RangeFt
}

// sheetRangeOf is the range a basic sheet writes for the attack: the range of a ranged or thrown attack, else
// the reach, and 0 for a melee attack at the normal reach.
func sheetRangeOf(a *rules.ActionAttack) int {
	reach := a.ReachFt
	if a.RangeFt > 0 {
		reach = a.RangeFt
	}
	if a.Melee && reach <= normalReachFt {
		return 0
	}
	return min(reach, maxPlanRangeFt)
}

// normalReachFt is the reach of a melee attack a basic sheet writes as range 0; maxPlanRangeFt the longest
// range it keeps (characters.maxRangeFt).
const (
	normalReachFt  = 5
	maxPlanRangeFt = 600
)

// cutName cuts an action's name to the length a basic sheet keeps.
func cutName(name string) string {
	if r := []rune(name); len(r) > MaxAttackName {
		return string(r[:MaxAttackName])
	}
	return name
}

// Name is the action's name in Portuguese, or its English name when the content has no translation.
func Name(plan rules.ActionPlan) string {
	if plan.NamePT != "" {
		return plan.NamePT
	}
	return plan.Name
}

// diceOfPlan is a damage part of an action as the spell machinery rolls it.
func diceOfPlan(d rules.ActionDamage) link.Dice {
	return link.Dice{Count: d.Dice.Count, Sides: d.Dice.Sides, Bonus: d.Dice.Bonus, DamageType: d.TypeKey}
}

// Spell is the action as the spell machinery reads it: the save and the damage it governs, and the
// area. A save "other" (the text's own effect) is read as none: the engine knows no other. The key is the
// action's, so that the pending damages it opens say where they come from.
// Limitation: every action is spent as an action; the plan does not say whether a stat block action costs a
// bonus action or a reaction.
func Spell(plan rules.ActionPlan) link.Spell {
	sp := link.Spell{Key: plan.Key, Name: Name(plan), Economy: rules.EconomyAction, RangeKind: rules.RangeSelf, Nonmagical: plan.Attack == nil || !plan.Attack.Spell}
	if sv := plan.Save; sv != nil {
		sp.SaveAbility, sp.SaveDC, sp.CasterDC = string(sv.Ability), sv.DC, sv.DC
		sp.SaveOnSuccess = sv.OnSuccess
		if sp.SaveOnSuccess != "half" {
			sp.SaveOnSuccess = "none"
		}
		for _, d := range sv.Damage {
			sp.Damages = append(sp.Damages, diceOfPlan(d))
		}
	}
	if plan.RangeFt > 0 {
		sp.RangeKind, sp.RangeFt = rules.RangeRanged, plan.RangeFt
	}
	if a := plan.Area; a != nil {
		sp.Area, sp.AreaSizeFt, sp.AreaWidthFt = true, a.SizeFt, a.WidthFt
		sp.AreaShape = a.Shape
		switch a.Shape {
		case rules.AreaRadius:
			sp.AreaShape = rules.AreaSphere
		case rules.AreaSphere, rules.AreaCylinder:
			sp.RangeKind, sp.RangeFt = rules.RangeRanged, maxPlanPointFt
		}
	}
	return sp
}

// maxPlanPointFt is how far from the creature the point of a sphere or cylinder may be: the stat block
// words the distance in its text, and the master places the point.
const maxPlanPointFt = 120

// NameActions writes on each pending damage the name its attack_key stands for: a stat block action's (the key
// holds a "#"), a table spell's ("spell:...@mesa", a mark's damage), the spell's of a cantrip made with a weapon
// ("<spell>@mesa@<weapon>") or, for the master, an SRD spell's. The key is the viewer's, so a row whose key is kept
// back from the viewer has no name here either. The content is read once, and only when some row needs it.
func NameActions(rows []*playv1.PendingDamage, master bool, content func() (*rules.Content, error)) error {
	var c *rules.Content
	for _, p := range rows {
		spell, _, made := strings.Cut(p.GetAttackKey(), "@mesa@")
		own := strings.HasPrefix(p.GetAttackKey(), "spell:") && (master || strings.HasSuffix(p.GetAttackKey(), "@mesa"))
		if !made && !own && !strings.Contains(p.GetAttackKey(), "#") {
			continue
		}
		if c == nil {
			var err error
			if c, err = content(); err != nil {
				return err
			}
		}
		if made {
			p.ActionNamePt = c.NamePT(spell + "@mesa")
		} else if own {
			p.ActionNamePt = c.NamePT(p.GetAttackKey())
		} else if plan, ok := c.MonsterActionPlan(p.GetAttackKey()); ok {
			p.ActionNamePt = Name(plan)
		}
	}
	return nil
}

// ActionName is the name of the key among the attacks, the actions and the feature
// actions of a sheet, in that order; found says the sheet has the key.
func ActionName(sheet link.Sheet, key string) (name string, found bool) {
	for _, a := range sheet.Attacks {
		if a.Key == key {
			return a.Name, true
		}
	}
	for _, a := range sheet.Actions {
		if a.Key == key {
			return a.Name, true
		}
	}
	for _, a := range sheet.FeatureActions {
		if a.Key == key {
			return a.Name, true
		}
	}
	return "", false
}
