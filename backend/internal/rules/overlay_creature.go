package rules

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/PuraFome/meuRPG/backend/internal/rules/srd51"
)

// The table's creatures: an entry "creature:<slug>@mesa" is an SRD creature with a few
// adjustments: its hit points, its armor class, a damage bonus on its attacks and extra traits (text
// only). The entry becomes a creature of the clone, by its own key, so the creature list and sheet,
// giving it to a character, combat and "Criar NPC" read it where they read an SRD creature
// (MonsterDerived, CreatureByKey). Summoning spells, Wild Shape and the encounter tools offer SRD
// creatures only. The base is never written: the adjusted stat block is a copy.

// CreatureKeyPrefix starts the key of a table creature.
const CreatureKeyPrefix = "creature:"

// The limits of a table creature's adjustments.
const (
	// MaxCreatureHitPoints and MaxCreatureArmorClass bound the values that replace the base's.
	MaxCreatureHitPoints  = 9999
	MaxCreatureArmorClass = 40
	// MinCreatureDamageBonus and MaxCreatureDamageBonus bound the bonus added to each attack's damage.
	MinCreatureDamageBonus = -10
	MaxCreatureDamageBonus = 30
	// MaxCreatureTraits is the most traits one creature adds.
	MaxCreatureTraits = 10
	// MaxCreatureDamageMods is the most resistance, immunity and vulnerability entries one creature adds.
	MaxCreatureDamageMods = 12
)

// The kinds of a TableCreatureDamageMod.
const (
	DamageModResist     = "resist"
	DamageModImmune     = "immune"
	DamageModVulnerable = "vulnerable"
)

// damageModQualifiers maps the qualifier words of a table creature (underscores) to the SRD's
// (srd51.Qualifier*, hyphens). It is the only place the two spellings meet.
var damageModQualifiers = map[string]string{
	"nonmagical":                   srd51.QualifierNonmagical,
	"nonmagical_unless_silvered":   srd51.QualifierNonmagicalUnlessSilvered,
	"nonmagical_unless_adamantine": srd51.QualifierNonmagicalUnlessAdamantine,
}

// damageModNotes are the SRD's English notes of each qualifier.
var damageModNotes = map[string]string{
	srd51.QualifierNonmagical:                 "from nonmagical attacks",
	srd51.QualifierNonmagicalUnlessSilvered:   "from nonmagical weapons that aren't silvered",
	srd51.QualifierNonmagicalUnlessAdamantine: "from nonmagical weapons that aren't adamantine",
}

// physicalDamageTypes are the damage types a qualifier may limit.
var physicalDamageTypes = []string{"damage-type:bludgeoning", "damage-type:piercing", "damage-type:slashing"}

// TableCreatureDamageMod is a resistance, immunity or vulnerability entry of a table creature.
// Kind is DamageMod*; Qualifier is "" or a key of damageModQualifiers.
type TableCreatureDamageMod struct {
	Kind        string
	DamageTypes []string
	Qualifier   string
}

// TableCreature is an SRD creature (BaseKey) with adjustments. A zero HitPoints or ArmorClass keeps
// the base's; DamageBonus 0 adds nothing.
type TableCreature struct {
	TableEntry
	BaseKey     string
	HitPoints   int
	ArmorClass  int
	DamageBonus int
	Traits      []TableCreatureTrait
	// DamageMods are added to the base's vulnerabilities, resistances and immunities.
	DamageMods []TableCreatureDamageMod
	// The formulas of the creature's numbers, of its owner (see ResolveCreature): empty keeps the
	// static value (HitPoints, ArmorClass, DamageBonus) or the base's (the attack bonus).
	// slot() is legal in each. Attacks are the creature's own attack actions (at most MaxCreatureAttacks).
	HitPointsFormula, ArmorClassFormula, DamageBonusFormula, AttackBonusFormula string
	Attacks                                                                     []TableCreatureAttack
	// AbilityScores are the scores (1 to 30) that replace the base's: an absent or zero one keeps it.
	AbilityScores map[Ability]int
	Speeds        TableCreatureSpeeds
	// Size is an SRD size word ("Large"); "" keeps the base's.
	Size string
	// TextActions are the actions the app does not roll, at most 8.
	TextActions []TableCreatureTextAction
	// MendingDice is the hit points Mending gives back, dice alone ("2d6"); "" states none.
	MendingDice string
}

// TableCreatureSpeeds are the speeds in feet (0 to 600) that replace the base's; nil keeps the base's.
type TableCreatureSpeeds struct {
	WalkFt, FlyFt, SwimFt, ClimbFt, BurrowFt *int
}

// TableCreatureTextAction is an action that is a name and a text, which the app does not roll.
type TableCreatureTextAction struct {
	NamePT string
	TextPT string
}

// TableCreatureTrait is a trait added to a table creature: a name and a text. The app does not read the text;
// the names that take effect are listed at readTraitNames.
type TableCreatureTrait struct {
	NamePT string
	TextPT string
}

// addCreature registers a table creature: it checks the adjustments, derives the stat block from the
// base's and puts it in the clone's creatures.
func (b *overlayBuilder) addCreature(o *TableCreature, path string) error {
	var c entryErrors
	key := o.Key
	base, ok := b.base.monsters[o.BaseKey]
	if !ok {
		c.at(key, path, ".base_key", ReasonReference, "the creature %q does not exist in the SRD", o.BaseKey)
	}
	if o.HitPoints != 0 && (o.HitPoints < 1 || o.HitPoints > MaxCreatureHitPoints) {
		c.at(key, path, ".hit_points", ReasonValue, "the hit points are 0 (the base's) or 1 to %d", MaxCreatureHitPoints)
	}
	if o.ArmorClass != 0 && (o.ArmorClass < 1 || o.ArmorClass > MaxCreatureArmorClass) {
		c.at(key, path, ".armor_class", ReasonValue, "the armor class is 0 (the base's) or 1 to %d", MaxCreatureArmorClass)
	}
	if o.DamageBonus < MinCreatureDamageBonus || o.DamageBonus > MaxCreatureDamageBonus {
		c.at(key, path, ".damage_bonus", ReasonValue, "the damage bonus is %d to %d", MinCreatureDamageBonus, MaxCreatureDamageBonus)
	}
	used := usedCreatureNames(base)
	checkCreatureTraits(&c, o, used, path)
	b.checkCreatureDamageMods(&c, o, path)
	spec := b.checkCreatureFormulas(&c, o, used, path)
	spec.own = checkCreatureOwnNumbers(&c, o, used, path)
	if err := c.err(); err != nil {
		return err
	}
	b.register(o.TableEntry)
	m, ok := ApplyResolved(base, spec.resolve(nil, 0, true))
	if !ok {
		return ovErr(key, "the creature's attacks cannot be written").at(path+".attacks", ReasonValue)
	}
	plan, err := b.n.planOf(m)
	if err != nil {
		return ovErr(key, "%v", err).at(path, ReasonValue)
	}
	b.ownCreatures()
	n := b.n
	n.monsters[key] = m
	n.creatureSpecs[key] = spec
	n.monsterPlans[key] = plan
	if v, ok := n.attacksPerAction[o.BaseKey]; ok {
		n.attacksPerAction[key] = v
	}
	n.monsterEntries = append(n.monsterEntries, n.creatureEntry(key, m))
	n.creatureOf[key] = CreatureTableEntry{Key: key, NamePT: o.NamePT, BaseKey: o.BaseKey, Archived: o.Archived}
	return nil
}

// readTraitNames are the names a table trait is refused, ignoring case. A table trait takes effect as the SRD's when
// it is named, exactly so, Angelic Weapons, Hellish Weapons, Devil's Sight, Echolocation or Blind Senses (creatures.go),
// or when its name has, in any case, the words of Pack Tactics, Magic Resistance, Sunlight Sensitivity,
// Sunlight Weakness or Evasion (characters/combattraits.go). Any other table trait is text only.
var readTraitNames = []string{magicWeaponsTrait, "Spellcasting", "Innate Spellcasting"}

// usedCreatureNames are the slugs of the base's special abilities and actions: a trait or an attack of
// the table creature may not repeat them, nor each other.
func usedCreatureNames(base *srd51.Monster) map[string]bool {
	used := map[string]bool{}
	if base != nil {
		for _, a := range base.SpecialAbilities {
			used[slugOf(a.Name)] = true
		}
		for _, a := range base.Actions {
			used[slugOf(a.Name)] = true
		}
	}
	return used
}

// checkCreatureTraits checks the traits: their number, their names (one line, 1 to 80 characters, each
// with a slug of its own that the base's abilities and actions do not use, as the slug is part of the
// key of the feature on the sheet) and their texts (1 to 4000 characters).
func checkCreatureTraits(c *entryErrors, o *TableCreature, used map[string]bool, path string) {
	if len(o.Traits) > MaxCreatureTraits {
		c.at(o.Key, path, ".traits", ReasonLimit, "%d traits; the limit is %d per creature", len(o.Traits), MaxCreatureTraits)
		return
	}
	for i, t := range o.Traits {
		at := fmt.Sprintf(".traits[%d]", i)
		switch err := checkEntryName(o.Key, t.NamePT); {
		case err != nil:
			c.at(o.Key, path, at+".name_pt", ReasonName, "the name must be 1 to %d characters on one line, without spaces at the ends", MaxNameRunes)
		case slugOf(t.NamePT) == "":
			c.at(o.Key, path, at+".name_pt", ReasonName, "the name must have a letter or a digit from a to z")
		case slices.ContainsFunc(readTraitNames, func(n string) bool { return strings.EqualFold(n, t.NamePT) }):
			c.at(o.Key, path, at+".name_pt", ReasonName, "the name %q is one the engine reads, not a text", t.NamePT)
		case used[slugOf(t.NamePT)]:
			c.at(o.Key, path, at+".name_pt", ReasonName, "the name is already a trait or an action of the creature")
		default:
			used[slugOf(t.NamePT)] = true
		}
		if n := utf8.RuneCountInString(t.TextPT); n < 1 || n > maxTextRunes {
			c.at(o.Key, path, at+".text_pt", ReasonText, "the text must be 1 to %d characters", maxTextRunes)
		}
	}
}

// checkCreatureDamageMods checks the entries: their number, their kind, their damage types (SRD keys, each
// once, at least 1) and their qualifier (only resist or immune, only physical damage types).
func (b *overlayBuilder) checkCreatureDamageMods(c *entryErrors, o *TableCreature, path string) {
	if len(o.DamageMods) > MaxCreatureDamageMods {
		c.at(o.Key, path, ".damage_mods", ReasonLimit, "%d entries; the limit is %d per creature", len(o.DamageMods), MaxCreatureDamageMods)
		return
	}
	for i, m := range o.DamageMods {
		at := fmt.Sprintf(".damage_mods[%d]", i)
		kindOK := slices.Contains([]string{DamageModResist, DamageModImmune, DamageModVulnerable}, m.Kind)
		if !kindOK {
			c.at(o.Key, path, at+".kind", ReasonValue, "the kind is %q, %q or %q", DamageModResist, DamageModImmune, DamageModVulnerable)
		}
		if len(m.DamageTypes) == 0 {
			c.at(o.Key, path, at+".damage_types", ReasonValue, "name at least 1 damage type")
		}
		physical, typesOK := b.checkDamageModTypes(c, o, path, at, m)
		// The qualifier is judged only against a valid kind and valid damage types, so one bad entry is one violation.
		if m.Qualifier == "" || !kindOK || !typesOK {
			continue
		}
		checkDamageModQualifier(c, o, path, at, m, physical)
	}
}

// checkDamageModTypes checks the damage types of one entry (SRD keys, each once). It returns whether all of
// them are physical and whether all of them are SRD damage types.
func (b *overlayBuilder) checkDamageModTypes(c *entryErrors, o *TableCreature, path, at string, m TableCreatureDamageMod) (physical, typesOK bool) {
	seen := map[string]bool{}
	physical, typesOK = true, true
	for j, t := range m.DamageTypes {
		ta := fmt.Sprintf("%s.damage_types[%d]", at, j)
		if dt, found := b.base.named[t]; !found || dt == nil || !strings.HasPrefix(t, "damage-type:") {
			c.at(o.Key, path, ta, ReasonReference, "damage type %q is not in the SRD", truncateRunes(t, 40))
			typesOK = false
		} else if seen[t] {
			c.at(o.Key, path, ta, ReasonValue, "the damage type %q is already in this entry", truncateRunes(t, 40))
		}
		seen[t] = true
		physical = physical && slices.Contains(physicalDamageTypes, t)
	}
	return physical, typesOK
}

// checkDamageModQualifier checks the qualifier of one entry (a known one, only on a resistance or an
// immunity, only for physical damage types).
func checkDamageModQualifier(c *entryErrors, o *TableCreature, path, at string, m TableCreatureDamageMod, physical bool) {
	switch _, known := damageModQualifiers[m.Qualifier]; {
	case !known:
		c.at(o.Key, path, at+".qualifier", ReasonValue, "the qualifier is empty, \"nonmagical\", \"nonmagical_unless_silvered\" or \"nonmagical_unless_adamantine\"")
	case m.Kind != DamageModResist && m.Kind != DamageModImmune:
		c.at(o.Key, path, at+".qualifier", ReasonValue, "only a resistance or an immunity has a qualifier")
	case !physical:
		c.at(o.Key, path, at+".qualifier", ReasonValue, "a qualifier is for bludgeoning, piercing and slashing damage only")
	}
}

// srdDamageMods writes the entries as the SRD writes a stat block's, to be added to its lists.
func srdDamageMods(mods []TableCreatureDamageMod) (vulnerable, resist, immune []srd51.MonsterDamageMod) {
	for _, m := range mods {
		q := damageModQualifiers[m.Qualifier]
		e := srd51.MonsterDamageMod{Types: slices.Clone(m.DamageTypes), Qualifier: q, Note: damageModNotes[q]}
		switch m.Kind {
		case DamageModResist:
			resist = append(resist, e)
		case DamageModImmune:
			immune = append(immune, e)
		case DamageModVulnerable:
			vulnerable = append(vulnerable, e)
		}
	}
	return vulnerable, resist, immune
}

// addDiceBonus writes dice ("2d4+2", "1d6", "5") with n more added: "2d4+2" and 3 is "2d4+5". A flat
// damage stops at 0 ("1" and -10 is "0"; rolled dice are floored at 0 by combat.DamageTotal). Dice
// that cannot be read, or that end in "+MOD", are returned as they are.
func addDiceBonus(dice string, n int) string {
	f, ok := ParseDice(dice)
	if !ok || f.AddsModifier {
		return dice
	}
	f.Bonus += n
	if f.Count == 0 {
		return strconv.Itoa(max(f.Bonus, 0)) // a flat damage is never below 0
	}
	out := fmt.Sprintf("%dd%d", f.Count, f.Sides)
	switch {
	case f.Bonus > 0:
		out += "+" + strconv.Itoa(f.Bonus)
	case f.Bonus < 0:
		out += strconv.Itoa(f.Bonus)
	}
	return out
}

// ownCreatures copies the maps the creatures go into, once, so the base content's are never written.
func (b *overlayBuilder) ownCreatures() {
	if b.creaturesOwned {
		return
	}
	b.creaturesOwned = true
	n := b.n
	n.monsters = maps.Clone(n.monsters)
	n.monsterPlans = maps.Clone(n.monsterPlans)
	n.attacksPerAction = maps.Clone(n.attacksPerAction)
	n.monsterEntries = slices.Clone(n.monsterEntries)
	n.creatureSpecs = maps.Clone(n.creatureSpecs)
}

// sortCreatures puts the creature list back in the order of the Portuguese names, after the table's
// creatures joined it.
func (b *overlayBuilder) sortCreatures() {
	if b.creaturesOwned {
		sortPT(b.n.monsterEntries, func(e CreatureEntry) string { return e.NamePT })
	}
}

// CreatureTableEntry is a table creature as the content lists it.
type CreatureTableEntry struct {
	Key, NamePT, BaseKey string
	Archived, Off        bool
}

// Creatures lists the table's creatures, sorted by Portuguese name.
func (c *Content) Creatures() []CreatureTableEntry {
	x := c.c
	out := make([]CreatureTableEntry, 0, len(x.creatureOf))
	for _, k := range sortedKeys(x.creatureOf) {
		e := x.creatureOf[k]
		e.Archived, e.Off = x.archived[k], x.off[k]
		out = append(out, e)
	}
	slices.SortStableFunc(out, func(a, b CreatureTableEntry) int { return strings.Compare(a.NamePT, b.NamePT) })
	return out
}
