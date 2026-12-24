package rules

import (
	"fmt"
	"maps"
	"slices"
	"unicode/utf8"

	"github.com/PuraFome/meuRPG/backend/internal/rules/srd51"
)

// A table creature's own numbers, which are the entry's and depend on no owner: ability scores, speeds, size,
// text actions and Mending dice. An absent one keeps the base's, so a creature with none is the base's.

// The limits of a table creature's own numbers.
const (
	// MaxCreatureScore is the highest ability score an entry may set.
	MaxCreatureScore = 30
	// MaxCreatureSpeedFt is the highest speed an entry may set.
	MaxCreatureSpeedFt = 600
	// MaxCreatureTextActions is the most actions of text alone one creature adds.
	MaxCreatureTextActions = 8
)

var abilityFields = map[Ability]string{
	STR: "strength", DEX: "dexterity", CON: "constitution", INT: "intelligence", WIS: "wisdom", CHA: "charisma",
}

// creatureOwn are the own numbers as the creature's spec keeps them.
type creatureOwn struct {
	scores      map[Ability]int
	speeds      TableCreatureSpeeds
	size        string
	textActions []TableCreatureTextAction
	mendingDice string
}

// writeOn copies the own numbers to r: no resolved value shares a map, a slice or a pointer with the content.
func (o creatureOwn) writeOn(r *ResolvedCreature) {
	r.AbilityScores, r.Speeds, r.Size = maps.Clone(o.scores), o.speeds.clone(), o.size
	r.TextActions, r.MendingDice = slices.Clone(o.textActions), o.mendingDice
}

func (s TableCreatureSpeeds) clone() TableCreatureSpeeds {
	one := func(p *int) *int {
		if p == nil {
			return nil
		}
		return new(*p)
	}
	return TableCreatureSpeeds{WalkFt: one(s.WalkFt), FlyFt: one(s.FlyFt), SwimFt: one(s.SwimFt), ClimbFt: one(s.ClimbFt), BurrowFt: one(s.BurrowFt)}
}

// checkCreatureOwnNumbers checks the own numbers, adding the names of the text actions to used, and returns them.
func checkCreatureOwnNumbers(c *entryErrors, o *TableCreature, used map[string]bool, path string) creatureOwn {
	own := creatureOwn{speeds: o.Speeds.clone(), size: o.Size, textActions: slices.Clone(o.TextActions), mendingDice: o.MendingDice}
	own.scores = checkCreatureScores(c, o, path)
	checkCreatureSpeeds(c, o, path)
	if o.Size != "" && !slices.Contains(creatureSizes, o.Size) {
		c.at(o.Key, path, ".size", ReasonValue, "the size is one of %v", creatureSizes)
	}
	checkCreatureTextActions(c, o, used, path)
	if o.MendingDice != "" && !diceAlone(o.MendingDice) {
		c.at(o.Key, path, ".mending_dice", ReasonValue, "the dice are 1 to %d dice of %v sides, alone, as \"2d6\"", maxCreatureAttackDice, tableDiceSides)
	}
	return own
}

// checkCreatureScores returns the scores that replace the base's, nil for none.
func checkCreatureScores(c *entryErrors, o *TableCreature, path string) map[Ability]int {
	var out map[Ability]int
	for _, a := range AllAbilities() {
		n := o.AbilityScores[a]
		if n == 0 {
			continue
		}
		if n < 1 || n > MaxCreatureScore {
			c.at(o.Key, path, ".ability_scores."+abilityFields[a], ReasonValue, "a score is 0 (the base's) or 1 to %d", MaxCreatureScore)
		}
		if out == nil {
			out = map[Ability]int{}
		}
		out[a] = n
	}
	return out
}

func checkCreatureSpeeds(c *entryErrors, o *TableCreature, path string) {
	s := o.Speeds
	for _, x := range []struct {
		field string
		ft    *int
	}{{"walk_ft", s.WalkFt}, {"fly_ft", s.FlyFt}, {"swim_ft", s.SwimFt}, {"climb_ft", s.ClimbFt}, {"burrow_ft", s.BurrowFt}} {
		if x.ft != nil && (*x.ft < 0 || *x.ft > MaxCreatureSpeedFt) {
			c.at(o.Key, path, ".speeds."+x.field, ReasonValue, "a speed is 0 to %d ft.", MaxCreatureSpeedFt)
		}
	}
}

// checkCreatureTextActions checks the actions of text alone as checkCreatureTraits checks the traits.
func checkCreatureTextActions(c *entryErrors, o *TableCreature, used map[string]bool, path string) {
	if len(o.TextActions) > MaxCreatureTextActions {
		c.at(o.Key, path, ".text_actions", ReasonLimit, "%d actions; the limit is %d per creature", len(o.TextActions), MaxCreatureTextActions)
		return
	}
	for i, a := range o.TextActions {
		at := fmt.Sprintf(".text_actions[%d]", i)
		switch err := checkEntryName(o.Key, a.NamePT); {
		case err != nil:
			c.at(o.Key, path, at+".name_pt", ReasonName, "the name must be 1 to %d characters on one line, without spaces at the ends", MaxNameRunes)
		case slugOf(a.NamePT) == "":
			c.at(o.Key, path, at+".name_pt", ReasonName, "the name must have a letter or a digit from a to z")
		case used[slugOf(a.NamePT)]:
			c.at(o.Key, path, at+".name_pt", ReasonName, "the name is already a trait or an action of the creature")
		default:
			used[slugOf(a.NamePT)] = true
		}
		if n := utf8.RuneCountInString(a.TextPT); n < 1 || n > maxTextRunes {
			c.at(o.Key, path, at+".text_pt", ReasonText, "the text must be 1 to %d characters", maxTextRunes)
		}
	}
}

// diceAlone says whether s is dice with nothing added, as "2d6".
func diceAlone(s string) bool {
	f, ok := ParseDice(s)
	return ok && f.Count >= 1 && f.Count <= maxCreatureAttackDice && slices.Contains(tableDiceSides, f.Sides) &&
		s == fmt.Sprintf("%dd%d", f.Count, f.Sides)
}

// applyOwnNumbers writes the own numbers of r on m, a copy of base. The saves, skills and attacks the stat block
// lists are left as they are; what it does not list is worked out from the scores (monsterAbilities, monsterSkills).
func applyOwnNumbers(m, base *srd51.Monster, r ResolvedCreature) {
	for a, score := range map[Ability]*int{STR: &m.Str, DEX: &m.Dex, CON: &m.Con, INT: &m.Int, WIS: &m.Wis, CHA: &m.Cha} {
		if n := r.AbilityScores[a]; n != 0 {
			*score = n
		}
	}
	if _, listed := base.Skills["skill:perception"]; !listed {
		m.PassivePerception += modifier(m.Wis) - modifier(base.Wis)
	}
	applyOwnSpeeds(m, r.Speeds)
	if r.Size != "" {
		m.Size = r.Size
	}
	if len(r.TextActions) > 0 {
		m.Actions = slices.Clone(m.Actions)
		for _, a := range r.TextActions {
			m.Actions = append(m.Actions, srd51.MonsterAction{Name: a.NamePT, Desc: a.TextPT})
		}
	}
}

func applyOwnSpeeds(m *srd51.Monster, s TableCreatureSpeeds) {
	set := func(to, from *int) {
		if from != nil {
			*to = *from
		}
	}
	set(&m.Speed.Walk, s.WalkFt)
	set(&m.Speed.Fly, s.FlyFt)
	set(&m.Speed.Swim, s.SwimFt)
	set(&m.Speed.Climb, s.ClimbFt)
	set(&m.Speed.Burrow, s.BurrowFt)
	m.Speed.Hover = m.Speed.Hover && m.Speed.Fly > 0
}

// CreatureTextActions are the text actions and the Mending dice of the table creature key, which ask for no owner;
// nothing for any other creature.
func (c *Content) CreatureTextActions(key string) ([]TableCreatureTextAction, string) {
	s, ok := c.c.creatureSpecs[key]
	if !ok {
		return nil, ""
	}
	return slices.Clone(s.own.textActions), s.own.mendingDice
}

// attackMods are the modifiers an attack's ability is told by (monsterAttack): the base's for a table creature with
// scores of its own, whose attacks keep the to-hit and damage of the base.
func (c *content) attackMods(m *srd51.Monster, mods map[Ability]int) map[Ability]int {
	s, ok := c.creatureSpecs[m.Key]
	if !ok || len(s.own.scores) == 0 {
		return mods
	}
	base, ok := c.monsters[s.baseKey]
	if !ok {
		return mods
	}
	out := map[Ability]int{}
	for a, n := range monsterScores(base) {
		out[a] = modifier(n)
	}
	return out
}

// CreatureTextPlans are the actions of text of a table creature as actions of its stat block: keyed like the others,
// with no roll. Nil for any other creature.
func (c *Content) CreatureTextPlans(key string) []ActionPlan {
	texts, _ := c.CreatureTextActions(key)
	var out []ActionPlan
	for _, a := range texts {
		out = append(out, ActionPlan{Key: key + "#" + slugOf(a.NamePT), Name: a.NamePT, NamePT: a.NamePT, Kind: "other", Text: a.TextPT})
	}
	return out
}
