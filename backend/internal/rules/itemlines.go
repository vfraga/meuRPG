package rules

import (
	"cmp"
	"slices"
	"strings"
)

// The sheet's lines of its magic items: what each item adds to the armor class, the saving throws, the initiative, the
// skills and the damage of an attack, and why one adds nothing.

// skillAllTarget is the target of the line of an item that adds the same number to every skill.
const skillAllTarget = "skill.all"

// The reasons an item's line adds nothing.
const (
	reasonItemAttunement = "Pede sintonização."
	reasonItemCondition  = "Não vale agora."
	reasonItemCopy       = "Outra cópia do item já conta."
)

// itemNumber is what one item adds to one number: value over the effects whose condition holds, idle over the others,
// with the sentence of the condition that does not hold.
type itemNumber struct {
	value, idle  int
	holds, found bool
	why          string
}

// itemNumber reads the untagged add modifiers of the item for target.
func (x *deriver) itemNumber(key, target string) itemNumber {
	var n itemNumber
	for _, e := range x.c.effects[key] {
		if e.Type != "modifier" || e.Mode != "add" || e.Target != target || len(e.Tags) > 0 {
			continue
		}
		a := activeEffect{owner: key, effect: e}
		v, ok := x.value(a)
		if !ok {
			continue
		}
		n.found = true
		if x.applies(a) {
			n.value, n.holds = n.value+v, true
			continue
		}
		n.idle, n.why = n.idle+v, e.TextPT
	}
	return n
}

// skillsNumber is the number the item adds to every skill; found is false when the skills differ.
func (x *deriver) skillsNumber(key string) itemNumber {
	var all itemNumber
	for i, skill := range x.c.skillOrder {
		n := x.itemNumber(key, "skill."+strings.TrimPrefix(skill, "skill:"))
		if i == 0 {
			all = n
		}
		if n != all {
			return itemNumber{}
		}
	}
	return all
}

// magicItemLines are the lines of the sheet's magic items, in the order of the sheet. A line counts when Derive added
// its number: the item is active, its condition holds and no earlier copy of it counts.
func (x *deriver) magicItemLines() []ItemModifier {
	var out []ItemModifier
	counted := map[string]bool{}
	for _, it := range x.b.MagicItems {
		active := x.c.itemActive(it)
		copied := active && counted[it.Key]
		counted[it.Key] = counted[it.Key] || active
		for _, l := range x.itemNumbers(it.Key) {
			out = append(out, x.magicItemLine(it.Key, l.target, l.number, active, copied))
		}
	}
	return out
}

// targetNumber is what one item adds to the number of a target.
type targetNumber struct {
	target string
	number itemNumber
}

// itemNumbers are the numbers the item adds to: the fixed targets, then the damage of each attack line its weapon
// rules choose.
func (x *deriver) itemNumbers(key string) []targetNumber {
	var out []targetNumber
	for _, target := range []string{"ac", "save.all", "initiative"} {
		out = append(out, targetNumber{target, x.itemNumber(key, target)})
	}
	out = append(out, targetNumber{skillAllTarget, x.skillsNumber(key)})
	for _, f := range x.tuned {
		out = append(out, targetNumber{"damage:" + f.key, x.itemDamage(key, f)})
	}
	return slices.DeleteFunc(out, func(t targetNumber) bool { return !t.number.found })
}

// itemDamage is the damage bonus the item's weapon rules give the attack line, chosen as tuneWeapon chooses them.
func (x *deriver) itemDamage(key string, f weaponFacts) itemNumber {
	var n itemNumber
	for _, e := range x.c.effects[key] {
		if e.Type != "weapon_rule" || e.DamageBonus == 0 || !e.matchesWeapon(f) {
			continue
		}
		n.found = true
		if x.applies(activeEffect{owner: key, effect: e}) {
			n.value, n.holds = n.value+e.DamageBonus, true
			continue
		}
		n.idle, n.why = n.idle+e.DamageBonus, e.TextPT
	}
	return n
}

// magicItemLine is one line, with the first reason that keeps it from counting.
func (x *deriver) magicItemLine(key, target string, n itemNumber, active, copied bool) ItemModifier {
	name := x.c.namePT(key)
	if name == "" {
		name = key
	}
	m := ItemModifier{Target: target, Value: n.value, SourceKey: key, SourceNamePT: name}
	if !n.holds {
		m.Value = n.idle
	}
	switch {
	case !active:
		m.ReasonPT = reasonItemAttunement
	case !n.holds:
		m.ReasonPT = cmp.Or(n.why, reasonItemCondition)
	case copied:
		m.ReasonPT = reasonItemCopy
	default:
		m.Counts = true
	}
	return m
}
