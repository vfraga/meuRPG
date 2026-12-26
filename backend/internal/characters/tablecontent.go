package characters

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/characters/charactersdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// This file is the table's own content between its three shapes (MR-025, RN-23,
// ADR-0018): the typed messages of rules/v1/table_content.proto (what the editors
// send and read), the protojson stored in campaign_content.data, and the
// rules.Overlay the engine adds to the SRD. The messages map one to one onto the
// Overlay's fields, so this is renaming, with the one thing the server adds: the
// keys.

// Limits the server checks before the rules engine does (ADR-0018, section 9);
// the engine checks the 300 entries and the 60 features itself.
const (
	// MaxTableEntryBytes is the most protojson a table entry's data may take.
	MaxTableEntryBytes = 64 * 1024
)

// Reasons of a TableContentViolation that the server raises itself. The engine's
// are rules.Reason*.
const (
	reasonImmutable = "immutable"
	reasonSizeLimit = "size_limit"
)

// tableKinds describes the kinds of table content: the key prefix, the proto kind and the
// feature prefix of what the kind holds.
var tableKinds = []struct {
	prefix string
	kind   rulesv1.TableContentKind
}{
	{"class", rulesv1.TableContentKind_TABLE_CONTENT_KIND_CLASS},
	{"subclass", rulesv1.TableContentKind_TABLE_CONTENT_KIND_SUBCLASS},
	{"race", rulesv1.TableContentKind_TABLE_CONTENT_KIND_RACE},
	{"subrace", rulesv1.TableContentKind_TABLE_CONTENT_KIND_SUBRACE},
	{"background", rulesv1.TableContentKind_TABLE_CONTENT_KIND_BACKGROUND},
	{"spell", rulesv1.TableContentKind_TABLE_CONTENT_KIND_SPELL},
	{"feat", rulesv1.TableContentKind_TABLE_CONTENT_KIND_FEAT},
	{"option", rulesv1.TableContentKind_TABLE_CONTENT_KIND_OPTION},
	{"classfeature", rulesv1.TableContentKind_TABLE_CONTENT_KIND_CLASS_FEATURE},
	{"creature", rulesv1.TableContentKind_TABLE_CONTENT_KIND_CREATURE},
	{"weapon", rulesv1.TableContentKind_TABLE_CONTENT_KIND_WEAPON},
}

func kindPrefix(k rulesv1.TableContentKind) string {
	for _, tk := range tableKinds {
		if tk.kind == k {
			return tk.prefix
		}
	}
	return ""
}

func kindOfPrefix(prefix string) rulesv1.TableContentKind {
	for _, tk := range tableKinds {
		if tk.prefix == prefix {
			return tk.kind
		}
	}
	return rulesv1.TableContentKind_TABLE_CONTENT_KIND_UNSPECIFIED
}

// keyKind is the kind a table key is of ("class:x@mesa" is "class").
func keyKind(key string) string {
	prefix, _, _ := strings.Cut(key, ":")
	return prefix
}

// tableBody is the typed message of one entry. It is what the stored data is the
// protojson of.
type tableBody interface {
	proto.Message
	GetNamePt() string
}

// newBody makes an empty body of a kind.
func newBody(kind rulesv1.TableContentKind) tableBody {
	switch kind {
	case rulesv1.TableContentKind_TABLE_CONTENT_KIND_CLASS:
		return &rulesv1.TableClass{}
	case rulesv1.TableContentKind_TABLE_CONTENT_KIND_SUBCLASS:
		return &rulesv1.TableSubclass{}
	case rulesv1.TableContentKind_TABLE_CONTENT_KIND_RACE:
		return &rulesv1.TableRace{}
	case rulesv1.TableContentKind_TABLE_CONTENT_KIND_SUBRACE:
		return &rulesv1.TableSubrace{}
	case rulesv1.TableContentKind_TABLE_CONTENT_KIND_BACKGROUND:
		return &rulesv1.TableBackground{}
	case rulesv1.TableContentKind_TABLE_CONTENT_KIND_SPELL:
		return &rulesv1.TableSpell{}
	case rulesv1.TableContentKind_TABLE_CONTENT_KIND_FEAT:
		return &rulesv1.TableFeat{}
	case rulesv1.TableContentKind_TABLE_CONTENT_KIND_OPTION:
		return &rulesv1.TableOption{}
	case rulesv1.TableContentKind_TABLE_CONTENT_KIND_CLASS_FEATURE:
		return &rulesv1.TableClassFeature{}
	case rulesv1.TableContentKind_TABLE_CONTENT_KIND_CREATURE:
		return &rulesv1.TableCreature{}
	case rulesv1.TableContentKind_TABLE_CONTENT_KIND_WEAPON:
		return &rulesv1.TableWeapon{}
	}
	return nil
}

// setBody puts a body in the oneof of an entry.
func setBody(e *rulesv1.TableEntry, b tableBody) {
	switch v := b.(type) {
	case *rulesv1.TableClass:
		e.Body = &rulesv1.TableEntry_TableClass{TableClass: v}
	case *rulesv1.TableSubclass:
		e.Body = &rulesv1.TableEntry_TableSubclass{TableSubclass: v}
	case *rulesv1.TableRace:
		e.Body = &rulesv1.TableEntry_TableRace{TableRace: v}
	case *rulesv1.TableSubrace:
		e.Body = &rulesv1.TableEntry_TableSubrace{TableSubrace: v}
	case *rulesv1.TableBackground:
		e.Body = &rulesv1.TableEntry_TableBackground{TableBackground: v}
	case *rulesv1.TableSpell:
		e.Body = &rulesv1.TableEntry_TableSpell{TableSpell: v}
	case *rulesv1.TableFeat:
		e.Body = &rulesv1.TableEntry_TableFeat{TableFeat: v}
	case *rulesv1.TableOption:
		e.Body = &rulesv1.TableEntry_TableOption{TableOption: v}
	case *rulesv1.TableClassFeature:
		e.Body = &rulesv1.TableEntry_TableClassFeature{TableClassFeature: v}
	case *rulesv1.TableCreature:
		e.Body = &rulesv1.TableEntry_TableCreature{TableCreature: v}
	case *rulesv1.TableWeapon:
		e.Body = &rulesv1.TableEntry_TableWeapon{TableWeapon: v}
	}
}

// bodyFields are the eleven oneof getters of a write request.
type bodyFields interface {
	GetTableClass() *rulesv1.TableClass
	GetTableSubclass() *rulesv1.TableSubclass
	GetTableRace() *rulesv1.TableRace
	GetTableSubrace() *rulesv1.TableSubrace
	GetTableBackground() *rulesv1.TableBackground
	GetTableSpell() *rulesv1.TableSpell
	GetTableFeat() *rulesv1.TableFeat
	GetTableOption() *rulesv1.TableOption
	GetTableClassFeature() *rulesv1.TableClassFeature
	GetTableCreature() *rulesv1.TableCreature
	GetTableWeapon() *rulesv1.TableWeapon
}

// bodyOf is the body a request carries, with the kind it gives, or nil.
func bodyOf(r bodyFields) (tableBody, rulesv1.TableContentKind) {
	switch {
	case r.GetTableClass() != nil:
		return r.GetTableClass(), rulesv1.TableContentKind_TABLE_CONTENT_KIND_CLASS
	case r.GetTableSubclass() != nil:
		return r.GetTableSubclass(), rulesv1.TableContentKind_TABLE_CONTENT_KIND_SUBCLASS
	case r.GetTableRace() != nil:
		return r.GetTableRace(), rulesv1.TableContentKind_TABLE_CONTENT_KIND_RACE
	case r.GetTableSubrace() != nil:
		return r.GetTableSubrace(), rulesv1.TableContentKind_TABLE_CONTENT_KIND_SUBRACE
	case r.GetTableBackground() != nil:
		return r.GetTableBackground(), rulesv1.TableContentKind_TABLE_CONTENT_KIND_BACKGROUND
	case r.GetTableSpell() != nil:
		return r.GetTableSpell(), rulesv1.TableContentKind_TABLE_CONTENT_KIND_SPELL
	case r.GetTableFeat() != nil:
		return r.GetTableFeat(), rulesv1.TableContentKind_TABLE_CONTENT_KIND_FEAT
	case r.GetTableOption() != nil:
		return r.GetTableOption(), rulesv1.TableContentKind_TABLE_CONTENT_KIND_OPTION
	case r.GetTableClassFeature() != nil:
		return r.GetTableClassFeature(), rulesv1.TableContentKind_TABLE_CONTENT_KIND_CLASS_FEATURE
	case r.GetTableCreature() != nil:
		return r.GetTableCreature(), rulesv1.TableContentKind_TABLE_CONTENT_KIND_CREATURE
	case r.GetTableWeapon() != nil:
		return r.GetTableWeapon(), rulesv1.TableContentKind_TABLE_CONTENT_KIND_WEAPON
	}
	return nil, rulesv1.TableContentKind_TABLE_CONTENT_KIND_UNSPECIFIED
}

// bodyField is the name of the body's field in a request, for violations: "table_" and the kind's prefix, except
// for a class feature, whose key prefix ("classfeature") is not the field's name ("table_class_feature").
func bodyField(kind rulesv1.TableContentKind) string {
	if kind == rulesv1.TableContentKind_TABLE_CONTENT_KIND_CLASS_FEATURE {
		return "table_class_feature"
	}
	return "table_" + kindPrefix(kind)
}

// entryRow is a stored entry with its body decoded.
type entryRow struct {
	row  charactersdb.CampaignContent
	kind rulesv1.TableContentKind
	body tableBody
}

// decodeRow reads a stored entry. The error never carries the data, which holds
// what the master wrote.
func decodeRow(row charactersdb.CampaignContent) (entryRow, error) {
	kind := kindOfPrefix(row.Kind)
	body := newBody(kind)
	if body == nil {
		return entryRow{}, fmt.Errorf("%w: the kind of table entry %s", errCorruptDocument, row.ContentKey)
	}
	if err := loadJSON.Unmarshal(row.Data, body); err != nil {
		return entryRow{}, fmt.Errorf("%w: table entry %s", errCorruptDocument, row.ContentKey)
	}
	return entryRow{row: row, kind: kind, body: body}, nil
}

// overlayIndex says, for each kind's slice of an Overlay, which entry is at each
// index, so an OverlayError's "classes[2]" names an entry.
type overlayIndex map[string][]entryRow

// overlayFromEntries turns entries into the engine's Overlay, in the order
// given, and remembers which entry is at which index.
func overlayFromEntries(entries []entryRow, revision int) (rules.Overlay, overlayIndex) {
	o := rules.Overlay{Revision: revision}
	idx := overlayIndex{}
	for _, e := range entries {
		te := rules.TableEntry{
			Key: e.row.ContentKey, NamePT: e.row.NamePt, Archived: e.row.ArchivedAt != nil, Revision: int(e.row.Revision), ChangedAt: e.row.UpdatedAt,
		}
		switch b := e.body.(type) {
		case *rulesv1.TableClass:
			o.Classes = append(o.Classes, tableClassOf(te, b))
			idx["classes"] = append(idx["classes"], e)
		case *rulesv1.TableSubclass:
			o.Subclasses = append(o.Subclasses, tableSubclassOf(te, b))
			idx["subclasses"] = append(idx["subclasses"], e)
		case *rulesv1.TableRace:
			o.Races = append(o.Races, tableRaceOf(te, b))
			idx["races"] = append(idx["races"], e)
		case *rulesv1.TableSubrace:
			o.Subraces = append(o.Subraces, rules.TableSubrace{
				TableEntry: te, Race: b.GetRaceKey(), AbilityBonuses: tableScoresOf(b.GetAbilityBonuses()), Traits: tableFeaturesOf(b.GetTraits()),
				ReplacesTraitKeys: b.GetReplacesTraitKeys(), ReplacesAbilityBonuses: b.GetReplacesAbilityBonuses(),
			})
			idx["subraces"] = append(idx["subraces"], e)
		case *rulesv1.TableBackground:
			o.Backgrounds = append(o.Backgrounds, rules.TableBackground{
				TableEntry: te, Skills: b.GetSkills(), Tools: b.GetTools(), LanguageChoices: int(b.GetLanguageChoices()),
				EquipmentPT: b.GetEquipmentPt(), Feature: tableFeatureOf(b.GetFeature()), Groups: backgroundGroupsOf(b.GetGroups()),
			})
			idx["backgrounds"] = append(idx["backgrounds"], e)
		case *rulesv1.TableSpell:
			o.Spells = append(o.Spells, tableSpellOf(te, b))
			idx["spells"] = append(idx["spells"], e)
		case *rulesv1.TableFeat:
			o.Feats = append(o.Feats, tableFeatOf(te, b))
			idx["feats"] = append(idx["feats"], e)
		case *rulesv1.TableOption:
			o.Options = append(o.Options, tableOptionOf(te, b))
			idx["options"] = append(idx["options"], e)
		case *rulesv1.TableClassFeature:
			o.ClassFeatures = append(o.ClassFeatures, rules.TableClassFeature{
				TableEntry: te, DescPT: b.GetDescPt(), Class: b.GetClassKey(), Level: int(b.GetLevel()),
				Replaces: b.GetReplacesFeatureKey(), Effects: tableEffectsOf(b.GetEffects()), Summon: tableSummonOf(b.GetSummon()),
			})
			idx["class_features"] = append(idx["class_features"], e)
		case *rulesv1.TableCreature:
			o.Creatures = append(o.Creatures, tableCreatureOf(te, b))
			idx["creatures"] = append(idx["creatures"], e)
		case *rulesv1.TableWeapon:
			o.Weapons = append(o.Weapons, tableWeaponOf(te, b))
			idx["weapons"] = append(idx["weapons"], e)
		}
	}
	return o, idx
}

// tableWeaponOf is the engine's weapon of a stored one.
func tableWeaponOf(te rules.TableEntry, b *rulesv1.TableWeapon) rules.TableWeapon {
	category := ""
	switch b.GetCategory() {
	case rulesv1.WeaponCategory_WEAPON_CATEGORY_SIMPLE:
		category = "simple"
	case rulesv1.WeaponCategory_WEAPON_CATEGORY_MARTIAL:
		category = "martial"
	}
	return rules.TableWeapon{
		TableEntry: te, DescPT: b.GetDescPt(), Category: category, Ranged: b.GetRanged(), Damage: b.GetDamage(), DamageType: b.GetDamageType(),
		TwoHandedDamage: b.GetTwoHandedDamage(), Properties: b.GetProperties(), NormalRangeFt: int(b.GetNormalRangeFt()), LongRangeFt: int(b.GetLongRangeFt()),
		WeightOz: int(b.GetWeightOz()), PriceCP: int(b.GetPriceCp()), TwoHandedSince: int(b.GetTwoHandedSinceRevision()),
	}
}

// tableCreatureOf is the engine's creature of a stored one.
func tableCreatureOf(te rules.TableEntry, b *rulesv1.TableCreature) rules.TableCreature {
	c := rules.TableCreature{
		TableEntry: te, BaseKey: b.GetBaseKey(), HitPoints: int(b.GetHitPoints()), ArmorClass: int(b.GetArmorClass()),
		DamageBonus:      int(b.GetDamageBonus()),
		HitPointsFormula: b.GetHitPointsFormula(), ArmorClassFormula: b.GetArmorClassFormula(),
		DamageBonusFormula: b.GetDamageBonusFormula(), AttackBonusFormula: b.GetAttackBonusFormula(),
		AbilityScores: tableScoresOf(b.GetAbilityScores()), Speeds: tableSpeedsOf(b.GetSpeeds()), Size: tableSizeOf(b.GetSize()),
		MendingDice: b.GetMendingDice(),
	}
	for _, a := range b.GetTextActions() {
		c.TextActions = append(c.TextActions, rules.TableCreatureTextAction{NamePT: a.GetNamePt(), TextPT: a.GetTextPt()})
	}
	for _, t := range b.GetTraits() {
		c.Traits = append(c.Traits, rules.TableCreatureTrait{NamePT: t.GetNamePt(), TextPT: t.GetTextPt()})
	}
	for _, m := range b.GetDamageMods() {
		c.DamageMods = append(c.DamageMods, rules.TableCreatureDamageMod{Kind: m.GetKind(), DamageTypes: m.GetDamageTypes(), Qualifier: m.GetQualifier()})
	}
	for _, a := range b.GetAttacks() {
		c.Attacks = append(c.Attacks, rules.TableCreatureAttack{
			NamePT: a.GetNamePt(), Melee: a.GetMelee(), ReachFt: int(a.GetReachFt()), RangeFt: int(a.GetRangeFt()), LongRangeFt: int(a.GetLongRangeFt()),
			DiceCount: int(a.GetDiceCount()), DiceSides: int(a.GetDiceSides()), DamageBonus: a.GetDamageBonus(), DamageType: a.GetDamageType(), ToHit: a.GetToHit(),
			HitRider: tableHitRiderOf(a.GetHitRider()),
		})
	}
	return c
}

// tableSpeedsOf keeps an unset speed unset: 0 is a speed.
func tableSpeedsOf(s *rulesv1.TableCreatureSpeeds) rules.TableCreatureSpeeds {
	if s == nil {
		return rules.TableCreatureSpeeds{}
	}
	one := func(p *int32) *int {
		if p == nil {
			return nil
		}
		return new(int(*p))
	}
	return rules.TableCreatureSpeeds{WalkFt: one(s.WalkFt), FlyFt: one(s.FlyFt), SwimFt: one(s.SwimFt), ClimbFt: one(s.ClimbFt), BurrowFt: one(s.BurrowFt)}
}

// tableSizeOf is the SRD's size word, "" for unspecified; a number that is no size is "unknown", which the engine refuses.
func tableSizeOf(s rulesv1.CreatureSize) string {
	word, ok := creatureSizeWord(s)
	if !ok {
		return "unknown"
	}
	return word
}

var abilityFromProto = func() map[rulesv1.Ability]rules.Ability {
	m := map[rulesv1.Ability]rules.Ability{}
	for a, p := range abilityToProto {
		m[p] = a
	}
	return m
}()

func tableAbilitiesOf(in []rulesv1.Ability) []rules.Ability {
	var out []rules.Ability
	for _, a := range in {
		out = append(out, abilityFromProto[a]) // an unknown one is "": the engine refuses it
	}
	return out
}

// tableScoresOf drops the zeros: an ability the message does not give is not in the map.
func tableScoresOf(s *rulesv1.AbilityScores) map[rules.Ability]int {
	if s == nil {
		return nil
	}
	out := map[rules.Ability]int{}
	for a, n := range abilityMap(s) {
		if n != 0 {
			out[a] = n
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func tableClassOf(te rules.TableEntry, b *rulesv1.TableClass) rules.TableClass {
	c := rules.TableClass{
		TableEntry: te, HitDie: int(b.GetHitDie()), SavingThrows: tableAbilitiesOf(b.GetSavingThrows()),
		SkillChoose: int(b.GetSkillChoose()), SkillFrom: b.GetSkillFrom(), Proficiencies: b.GetProficiencies(),
		Minimums: tableScoresOf(b.GetMinimums()), AnyOf: tableScoresOf(b.GetAnyOf()),
		MulticlassProficiencies: b.GetMulticlassProficiencies(), MulticlassSkillChoose: int(b.GetMulticlassSkillChoose()),
		SubclassLevel: int(b.GetSubclassLevel()),
	}
	for _, l := range b.GetAsiLevels() {
		c.ASILevels = append(c.ASILevels, int(l))
	}
	if cs := b.GetCasting(); cs != nil {
		c.Casting = *tableCastingOf(cs)
	}
	for _, l := range b.GetLevels() {
		c.Levels = append(c.Levels, rules.TableClassLevel{
			ProfBonus: int(l.GetProfBonus()), Features: tableFeaturesOf(l.GetFeatures()),
			TableLevel: tableLevelOf(l.GetCantripsKnown(), l.GetSpellsKnown(), l.GetSlots()),
		})
	}
	return c
}

func tableCastingOf(c *rulesv1.TableCasting) *rules.TableCasting {
	return &rules.TableCasting{
		Kind: c.GetKind(), Ability: abilityFromProto[c.GetAbility()], Preparation: c.GetPreparation(), ListFrom: c.GetListFrom(),
		PreparedMax: c.GetPreparedMax(), StartLevel: int(c.GetStartLevel()), Ritual: c.GetRitual(),
		SRDSpells: c.GetSrdSpellKeys(),
	}
}

// tableLevelOf is a row's casting columns. Slots has nine entries or none; the
// engine refuses a row whose slots are not nine counts, so a different length
// is padded or cut here and caught by slotsLength first.
func tableLevelOf(cantrips, spells int32, slots []int32) rules.TableLevel {
	l := rules.TableLevel{CantripsKnown: int(cantrips), SpellsKnown: int(spells)}
	for i := 0; i < len(slots) && i < len(l.Slots); i++ {
		l.Slots[i] = int(slots[i])
	}
	return l
}

func tableSubclassOf(te rules.TableEntry, b *rulesv1.TableSubclass) rules.TableSubclass {
	s := rules.TableSubclass{TableEntry: te, Class: b.GetClassKey(), Level: int(b.GetLevel()), DescPT: b.GetDescPt(), SpellsExpanded: b.GetSpellsExpanded()}
	for _, l := range b.GetLevels() {
		s.Levels = append(s.Levels, rules.TableSubclassLevel{
			Level: int(l.GetLevel()), Features: tableFeaturesOf(l.GetFeatures()),
			TableLevel: tableLevelOf(l.GetCantripsKnown(), l.GetSpellsKnown(), l.GetSlots()),
		})
	}
	if c := b.GetCasting(); c != nil {
		s.Casting = tableCastingOf(c)
	}
	for _, ap := range b.GetAlwaysPrepared() {
		s.AlwaysPrepared = append(s.AlwaysPrepared, rules.TableAlwaysPrepared{ClassLevel: int(ap.GetClassLevel()), Spell: ap.GetSpellKey()})
	}
	return s
}

func tableRaceOf(te rules.TableEntry, b *rulesv1.TableRace) rules.TableRace {
	r := rules.TableRace{
		TableEntry: te, Size: b.GetSize(), SpeedFt: int(b.GetSpeedFt()), AbilityBonuses: tableScoresOf(b.GetAbilityBonuses()),
		DarkvisionFt: int(b.GetDarkvisionFt()), Languages: b.GetLanguages(), LanguageChoices: int(b.GetLanguageChoices()),
		Traits: tableFeaturesOf(b.GetTraits()),
	}
	for _, n := range b.GetChoiceBonuses() {
		r.ChoiceBonuses = append(r.ChoiceBonuses, int(n))
	}
	for _, set := range b.GetChoiceBonusSets() {
		r.ChoiceBonusSets = append(r.ChoiceBonusSets, intsOf(set.GetBonuses()))
	}
	r.Sizes = b.GetSizes()
	return r
}

func tableFeaturesOf(in []*rulesv1.TableFeature) []rules.TableFeature {
	var out []rules.TableFeature
	for _, f := range in {
		out = append(out, tableFeatureOf(f))
	}
	return out
}

func tableFeatureOf(f *rulesv1.TableFeature) rules.TableFeature {
	return rules.TableFeature{
		Key: f.GetKey(), NamePT: f.GetNamePt(), DescPT: f.GetDescPt(), Effects: tableEffectsOf(f.GetEffects()),
		Options: tableFeaturesOf(f.GetOptions()), Summon: tableSummonOf(f.GetSummon()), Prerequisite: optionPrerequisiteOf(f.GetPrerequisite()),
		SwapLevels: featureSwapLevelsOf(f.GetSwapLevels()),
		Infusion:   tableInfusionOf(f.GetInfusion()), InfusionRule: tableInfusionRuleOf(f.GetInfusionRule()),
	}
}

// featureSwapLevelsOf is the engine's swap levels of a stored feature's; the zero value for none.
func featureSwapLevelsOf(s *rulesv1.FeatureSwapLevels) rules.FeatureSwapLevels {
	return rules.FeatureSwapLevels{Levels: intsOf(s.GetLevels()), EveryLevel: s.GetEveryLevel()}
}

// optionPrerequisiteOf is the engine's prerequisite of a stored option's.
func optionPrerequisiteOf(p *rulesv1.OptionPrerequisite) rules.TableOptionPrerequisite {
	return rules.TableOptionPrerequisite{
		ClassKey: p.GetClassLevel().GetClassKey(), ClassLevel: int(p.GetClassLevel().GetLevel()), RequiresOptions: p.GetRequiresOptionKeys(),
		RequiresPact: p.GetRequiresPact(), RequiresSpell: p.GetRequiresSpellKey(),
	}
}

func tableEffectsOf(in []*rulesv1.TableEffect) []rules.Effect {
	var out []rules.Effect
	for _, e := range in {
		out = append(out, tableEffectOf(e))
	}
	return out
}

// tableHitRiderOf is the engine's hit_rider of a creature's attack, nil for none.
func tableHitRiderOf(e *rulesv1.TableEffect) *rules.Effect {
	if e == nil {
		return nil
	}
	out := tableEffectOf(e)
	return &out
}

// tableEffectOf is the engine's effect of a stored one.
func tableEffectOf(e *rulesv1.TableEffect) rules.Effect {
	return rules.Effect{
		Type: e.GetType(), Target: e.GetTarget(), Mode: e.GetMode(), Value: e.GetValue(), When: e.GetWhen(), Tags: e.GetTags(),
		Proficiency: e.GetProficiency(), Level: e.GetLevel(), Roll: e.GetRoll(), Targets: e.GetTargets(),
		Sense: e.GetSense(), RangeFt: int(e.GetRangeFt()), Resource: e.GetResource(), Max: e.GetMax(), Recharge: e.GetRecharge(),
		Choice: e.GetChoice(), Count: int(e.GetCount()), From: e.GetFrom(), Economy: e.GetEconomy(), Applies: e.GetApplies(), Ability: e.GetAbility(),
		Spells: e.GetSpells(), TextPT: e.GetTextPt(),
		IgnoreCover: e.GetIgnoreCover(), RangeMultiplier: int(e.GetRangeMultiplier()), NoLongRangeDisadvantage: e.GetNoLongRangeDisadvantage(),
		Except: e.GetExcept(), While: e.GetWhile(), OnlyProficient: e.GetOnlyProficient(),
		Spell: e.GetSpell(), FromLevel: e.GetFromLevel(), Uses: e.GetUses(), AlsoWithSlot: e.GetAlsoWithSlot(), RitualOnly: e.GetRitualOnly(), CountsAsKnown: e.GetCountsAsKnown(),
		NoMaterialComponents: e.GetNoMaterialComponents(), UsesCost: int(e.GetUsesCost()), CastLevel: int(e.GetCastLevel()), Duration: e.GetDuration(), DailyChoice: e.GetDailyChoice(),
		Cost: e.GetCost(), CostMax: e.GetCostMax(), ValuePerPoint: e.GetValuePerPoint(), Heal: e.GetHeal(), TempHP: e.GetTempHp(),
		Event: e.GetEvent(), Restore: e.GetRestore(), HealPercentMax: int(e.GetHealPercentMax()),
		StateName: e.GetStateName(), DurationRounds: e.GetDurationRounds(), EndsOn: e.GetEndsOn(),
		WeaponName: e.GetWeaponName(), AttackAbility: e.GetAttackAbility(), DamageAbility: e.GetDamageAbility(),
		AttackBonus: int(e.GetAttackBonus()), DamageBonus: int(e.GetDamageBonus()), ReachFt: int(e.GetReachFt()),
		AttackName: e.GetAttackName(), DamageDice: e.GetDamageDice(),
		Line: e.GetLine(), LongRangeFt: int(e.GetLongRangeFt()),
		ForcedMove: e.GetForcedMove(), ForcedMoveFt: int(e.GetForcedMoveFt()), SaveAbility: e.GetSaveAbility(),
		HitEffect: tableSpellEffectOf(e.GetHitEffect()), Lasts: e.GetLasts(),
		Magical: e.GetMagical(), Silvered: e.GetSilvered(), Adamantine: e.GetAdamantine(),
		MaxCR: e.GetMaxCr(), MaxCRFrom: e.GetMaxCrFrom(), FormCost: e.GetFormCost(), MagicalAttacks: e.GetMagicalAttacks(), NoFly: e.GetNoFly(), NoSwim: e.GetNoSwim(),
		GivesSlot: e.GetGivesSlot(), SpendsSlot: e.GetSpendsSlot(), RecoverMaxLevel: e.GetRecoverMaxLevel(), RecoverLevels: e.GetRecoverLevels(),
		Rolls: e.GetRolls(), AtMost: int(e.GetAtMost()), Name: e.GetName(), Set: e.GetSet(), Cap: int(e.GetCap()),
		Dice: e.GetDice(), DiceSides: int(e.GetDiceSides()), DamageType: e.GetDamageType(), Weapon: e.GetWeapon(),
		Frequency: e.GetFrequency(), NoCritDoubling: e.GetNoCritDoubling(),
		AppliesTo: e.GetAppliesTo(), SpellChange: e.GetSpellChange(),
		DamageTypes: e.GetDamageTypes(), Kind: e.GetKind(), Conditions: e.GetConditions(), AgainstCondition: e.GetAgainstCondition(),
		Flag: e.GetFlag(), Use: featureUseOf(e.GetUse()), Aura: tableSpellEffectOf(e.GetAura()),
		AttackPenalty: int(e.GetAttackPenalty()), WeaponProperties: e.GetWeaponProperties(),
		Filter: choiceFilterOf(e.GetFilter()), FromFeature: e.GetFromFeature(),
	}
}

// choiceFilterOf is the filter of a choice, nil for none.
func choiceFilterOf(m *rulesv1.TableChoiceFilter) *rules.ChoiceFilter {
	if m == nil {
		return nil
	}
	return &rules.ChoiceFilter{ProficiencyKinds: m.GetProficiencyKinds()}
}

// featureUseOf is the use a grant_action declares, nil for none. An unset enum is the rules' default (""), and a
// number this build does not know is "unknown", which the rules refuse at its field.
func featureUseOf(m *rulesv1.FeatureUse) *rules.FeatureUse {
	if m == nil {
		return nil
	}
	u := &rules.FeatureUse{LimitScope: enumOrUnknown(useScopeOf, m.GetLimitScope()), LimitUses: m.GetLimitUses(), ChoiceLabel: m.GetChoiceLabel()}
	if t := m.GetTargets(); t != nil {
		u.Targets = &rules.FeatureTargets{Min: int(t.GetMin()), Max: int(t.GetMax()), Who: enumOrUnknown(featureWhoOf, t.GetWho()), RangeFt: int(t.GetRangeFt())}
	}
	for _, c := range m.GetChoices() {
		u.Choices = append(u.Choices, rules.FeatureChoice{Key: c.GetKey(), TextPT: c.GetTextPt()})
	}
	if a := m.GetApplies(); a != nil {
		u.Applies = &rules.FeatureApplies{Heal: a.GetHeal(), TempHP: a.GetTempHp(), Effect: tableSpellEffectOf(a.GetEffect()), EffectRounds: int(a.GetEffectRounds())}
	}
	if t := m.GetTrigger(); t != nil {
		u.Trigger = &rules.FeatureTrigger{RangeFt: int(t.GetRangeFt())}
		for _, k := range t.GetKinds() {
			// Every kind is a moment: the unspecified one is "unknown" too, which the rules refuse at its place.
			word, ok := featureTriggerKindOf[k]
			if !ok {
				word = "unknown"
			}
			u.Trigger.Kinds = append(u.Trigger.Kinds, word)
		}
	}
	return u
}

// tableFeatOf is the engine's feat of a stored one.
func tableFeatOf(te rules.TableEntry, b *rulesv1.TableFeat) rules.TableFeat {
	p := b.GetPrerequisite()
	return rules.TableFeat{
		TableEntry: te, DescPT: b.GetDescPt(), Effects: tableEffectsOf(b.GetEffects()), Options: tableFeaturesOf(b.GetOptions()),
		Prerequisite: rules.FeatPrerequisite{
			Minimums: tableScoresOf(p.GetMinimums()), AnyOf: tableScoresOf(p.GetAnyOf()), Proficiency: p.GetProficiencyKey(),
			Spellcasting: p.GetSpellcasting(), Race: p.GetRaceKey(), Level: int(p.GetLevel()),
			Races: p.GetRaces(), Size: p.GetSize(), LacksFeature: p.GetLacksFeatureKey(),
			ClassKey: p.GetClassLevel().GetClassKey(), ClassLevel: int(p.GetClassLevel().GetLevel()), RequiresOptions: p.GetRequiresOptionKeys(),
			RequiresPact: p.GetRequiresPact(), RequiresSpell: p.GetRequiresSpellKey(),
		},
	}
}

// tableOptionOf is the engine's option of a stored one.
func tableOptionOf(te rules.TableEntry, b *rulesv1.TableOption) rules.TableOption {
	return rules.TableOption{
		TableEntry: te, DescPT: b.GetDescPt(), Set: b.GetSet(), OfferedBy: b.GetOfferedBy(), Effects: tableEffectsOf(b.GetEffects()),
		Prerequisite: optionPrerequisiteOf(b.GetPrerequisite()), Infusion: tableInfusionOf(b.GetInfusion()),
	}
}

var (
	castUnitOf = map[rulesv1.CastingTimeUnit]string{
		rulesv1.CastingTimeUnit_CASTING_TIME_UNIT_ACTION:       rules.CastAction,
		rulesv1.CastingTimeUnit_CASTING_TIME_UNIT_BONUS_ACTION: rules.CastBonusAction,
		rulesv1.CastingTimeUnit_CASTING_TIME_UNIT_REACTION:     rules.CastReaction,
		rulesv1.CastingTimeUnit_CASTING_TIME_UNIT_MINUTE:       rules.CastMinute,
		rulesv1.CastingTimeUnit_CASTING_TIME_UNIT_HOUR:         rules.CastHour,
	}
	rangeKindOf = map[rulesv1.SpellRangeKind]string{
		rulesv1.SpellRangeKind_SPELL_RANGE_KIND_SELF:      rules.RangeSelf,
		rulesv1.SpellRangeKind_SPELL_RANGE_KIND_TOUCH:     rules.RangeTouch,
		rulesv1.SpellRangeKind_SPELL_RANGE_KIND_RANGED:    rules.RangeRanged,
		rulesv1.SpellRangeKind_SPELL_RANGE_KIND_SIGHT:     rules.RangeSight,
		rulesv1.SpellRangeKind_SPELL_RANGE_KIND_UNLIMITED: rules.RangeUnlimited,
		rulesv1.SpellRangeKind_SPELL_RANGE_KIND_SPECIAL:   rules.RangeSpecial, // the engine refuses it
	}
	durationKindOf = map[rulesv1.SpellDurationKind]string{
		rulesv1.SpellDurationKind_SPELL_DURATION_KIND_INSTANTANEOUS:   rules.DurationInstantaneous,
		rulesv1.SpellDurationKind_SPELL_DURATION_KIND_TIMED:           rules.DurationTimed,
		rulesv1.SpellDurationKind_SPELL_DURATION_KIND_UNTIL_DISPELLED: rules.DurationUntilDispelled,
		rulesv1.SpellDurationKind_SPELL_DURATION_KIND_SPECIAL:         rules.DurationSpecial, // the engine refuses it
	}
	durationUnitOf = map[rulesv1.SpellDurationUnit]string{
		rulesv1.SpellDurationUnit_SPELL_DURATION_UNIT_ROUND:  rules.DurationRound,
		rulesv1.SpellDurationUnit_SPELL_DURATION_UNIT_MINUTE: rules.DurationMinute,
		rulesv1.SpellDurationUnit_SPELL_DURATION_UNIT_HOUR:   rules.DurationHour,
		rulesv1.SpellDurationUnit_SPELL_DURATION_UNIT_DAY:    rules.DurationDay,
	}
	targetKindOf = map[rulesv1.TableSpellTargetKind]string{
		rulesv1.TableSpellTargetKind_TABLE_SPELL_TARGET_KIND_CREATURE:  rules.TargetCreature,
		rulesv1.TableSpellTargetKind_TABLE_SPELL_TARGET_KIND_CREATURES: rules.TargetCreatures,
		rulesv1.TableSpellTargetKind_TABLE_SPELL_TARGET_KIND_AREA:      rules.TargetArea,
		rulesv1.TableSpellTargetKind_TABLE_SPELL_TARGET_KIND_SELF:      rules.TargetSelf,
	}
	zoneTriggerOf = map[rulesv1.TableZoneTrigger]string{
		rulesv1.TableZoneTrigger_TABLE_ZONE_TRIGGER_START_OF_TURN: rules.ZoneStartOfTurn,
		rulesv1.TableZoneTrigger_TABLE_ZONE_TRIGGER_FIRST_ENTRY:   rules.ZoneFirstEntry,
		rulesv1.TableZoneTrigger_TABLE_ZONE_TRIGGER_BOTH:          rules.ZoneBoth,
	}
	effectAppliesOf = map[rulesv1.TableEffectApplies]string{
		rulesv1.TableEffectApplies_TABLE_EFFECT_APPLIES_ALL:         "all",
		rulesv1.TableEffectApplies_TABLE_EFFECT_APPLIES_FAILED_SAVE: "failed_save",
		rulesv1.TableEffectApplies_TABLE_EFFECT_APPLIES_HIT:         "hit",
	}
	auraAffectsOf = map[rulesv1.TableAuraAffects]string{
		rulesv1.TableAuraAffects_TABLE_AURA_AFFECTS_SELF:    rules.AuraAffectsSelf,
		rulesv1.TableAuraAffects_TABLE_AURA_AFFECTS_ALLIES:  rules.AuraAffectsAllies,
		rulesv1.TableAuraAffects_TABLE_AURA_AFFECTS_ENEMIES: rules.AuraAffectsEnemies,
	}
	useScopeOf = map[rulesv1.UseScope]string{
		rulesv1.UseScope_USE_SCOPE_TURN:   rules.UseScopeTurn,
		rulesv1.UseScope_USE_SCOPE_ROUND:  rules.UseScopeRound,
		rulesv1.UseScope_USE_SCOPE_COMBAT: rules.UseScopeCombat,
	}
	featureTriggerKindOf = map[rulesv1.FeatureTriggerKind]string{
		rulesv1.FeatureTriggerKind_FEATURE_TRIGGER_KIND_ENEMY_STARTS_TURN_WITHIN: rules.FeatureTriggerStartsTurn,
		rulesv1.FeatureTriggerKind_FEATURE_TRIGGER_KIND_ENEMY_MOVES_WITHIN:       rules.FeatureTriggerMoves,
	}
	featureWhoOf = map[rulesv1.FeatureTargetWho]string{
		rulesv1.FeatureTargetWho_FEATURE_TARGET_WHO_SELF:  rules.FeatureWhoSelf,
		rulesv1.FeatureTargetWho_FEATURE_TARGET_WHO_ALLY:  rules.FeatureWhoAlly,
		rulesv1.FeatureTargetWho_FEATURE_TARGET_WHO_ENEMY: rules.FeatureWhoEnemy,
		rulesv1.FeatureTargetWho_FEATURE_TARGET_WHO_ANY:   rules.FeatureWhoAny,
	}
	effectAudienceOf = map[rulesv1.TableEffectAudience]string{
		rulesv1.TableEffectAudience_TABLE_EFFECT_AUDIENCE_PUBLIC: rules.EffectVisibilityPublic,
		rulesv1.TableEffectAudience_TABLE_EFFECT_AUDIENCE_OWNER:  rules.EffectVisibilityOwner,
	}
	effectRollOf = map[rulesv1.TableEffectRollKind]string{
		rulesv1.TableEffectRollKind_TABLE_EFFECT_ROLL_KIND_ATTACK: rules.RollAppliesAttack,
		rulesv1.TableEffectRollKind_TABLE_EFFECT_ROLL_KIND_SAVE:   rules.RollAppliesSave,
		rulesv1.TableEffectRollKind_TABLE_EFFECT_ROLL_KIND_CHECK:  rules.RollAppliesCheck,
	}
	resistanceKindOf = map[rulesv1.TableResistanceKind]string{
		rulesv1.TableResistanceKind_TABLE_RESISTANCE_KIND_RESIST:     rules.ResistanceKindResist,
		rulesv1.TableResistanceKind_TABLE_RESISTANCE_KIND_IMMUNE:     rules.ResistanceKindImmune,
		rulesv1.TableResistanceKind_TABLE_RESISTANCE_KIND_VULNERABLE: rules.ResistanceKindVulnerable,
	}
	effectModifierKindOf = map[rulesv1.TableEffectModifierKind]string{
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_ROLL_DIE:            rules.ModifierRollDie,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_AC_BONUS:            rules.ModifierACBonus,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_SPEED_ADD:           rules.ModifierSpeedAdd,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_SPEED_MULTIPLIER:    rules.ModifierSpeedMultiplier,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_CHECK_BONUS:         rules.ModifierCheckBonus,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_SAVE_ADVANTAGE:      rules.ModifierSaveAdvantage,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_CHECK_ADVANTAGE:     rules.ModifierCheckAdvantage,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_ATTACK_DISADVANTAGE: rules.ModifierAttackDisadvantage,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_ROLL_BONUS:          rules.ModifierRollBonus,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_TEMP_HP:             rules.ModifierTempHP,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_RESISTANCE:          rules.ModifierResistance,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_ATTACK_ADVANTAGE:    rules.ModifierAttackAdvantage,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_SAVE_DISADVANTAGE:   rules.ModifierSaveDisadvantage,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_CHECK_DISADVANTAGE:  rules.ModifierCheckDisadvantage,
		rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_WEAPON_HIT_DAMAGE:   rules.ModifierWeaponHitDamage,
	}
	summonTurnOf = map[rulesv1.TableSummonTurnMode]string{
		rulesv1.TableSummonTurnMode_TABLE_SUMMON_TURN_MODE_OWN_INITIATIVE:     rules.SummonTurnOwnInitiative,
		rulesv1.TableSummonTurnMode_TABLE_SUMMON_TURN_MODE_OWNER_ROLL_GROUP:   rules.SummonTurnOwnerRollGroup,
		rulesv1.TableSummonTurnMode_TABLE_SUMMON_TURN_MODE_AFTER_OWNER:        rules.SummonTurnAfterOwner, // the engine refuses it
		rulesv1.TableSummonTurnMode_TABLE_SUMMON_TURN_MODE_OWNER_BONUS_ACTION: rules.SummonTurnOwnerBonusAction,
	}
	summonRoleOf = map[rulesv1.TableSummonRole]string{
		rulesv1.TableSummonRole_TABLE_SUMMON_ROLE_COMPANION: rules.SummonRoleCompanion,
		rulesv1.TableSummonRole_TABLE_SUMMON_ROLE_MOUNT:     rules.SummonRoleMount, // the engine refuses it
	}
	summonReplacesOf = map[rulesv1.TableSummonReplaces]string{
		rulesv1.TableSummonReplaces_TABLE_SUMMON_REPLACES_NONE:        rules.SummonReplacesNone,
		rulesv1.TableSummonReplaces_TABLE_SUMMON_REPLACES_SAME_SUMMON: rules.SummonReplacesSame,
	}
	shapeOf = map[rulesv1.TableAreaShape]string{
		rulesv1.TableAreaShape_TABLE_AREA_SHAPE_CONE:     rules.ShapeCone,
		rulesv1.TableAreaShape_TABLE_AREA_SHAPE_CUBE:     rules.ShapeCube,
		rulesv1.TableAreaShape_TABLE_AREA_SHAPE_CYLINDER: rules.ShapeCylinder,
		rulesv1.TableAreaShape_TABLE_AREA_SHAPE_LINE:     rules.ShapeLine,
		rulesv1.TableAreaShape_TABLE_AREA_SHAPE_SPHERE:   rules.ShapeSphere,
	}
	saveSuccessOf = map[rulesv1.SpellSaveSuccess]string{
		rulesv1.SpellSaveSuccess_SPELL_SAVE_SUCCESS_NONE:  "none",
		rulesv1.SpellSaveSuccess_SPELL_SAVE_SUCCESS_HALF:  "half",
		rulesv1.SpellSaveSuccess_SPELL_SAVE_SUCCESS_OTHER: "other", // the engine refuses it
	}
)

func tableSpellOf(te rules.TableEntry, b *rulesv1.TableSpell) rules.TableSpell {
	t := b.GetTarget()
	s := rules.TableSpell{
		TableEntry: te, Level: int(b.GetLevel()), School: b.GetSchoolKey(),
		CastingTime: tableCastingTimeOf(b.GetCastingTime()),
		Range:       rules.TableRange{Kind: rangeKindOf[b.GetRange().GetKind()], DistanceFt: int(b.GetRange().GetDistanceFt())},
		Duration:    tableDurationOf(b.GetDuration()),
		Components: rules.TableComponents{
			Verbal: b.GetComponents().GetVerbal(), Somatic: b.GetComponents().GetSomatic(),
			Material: b.GetComponents().GetMaterial(), MaterialPT: b.GetComponents().GetMaterialPt(),
		},
		Concentration: b.GetConcentration(), Ritual: b.GetRitual(), Classes: b.GetClassKeys(),
		DescPT: b.GetDescPt(), HigherLevelPT: b.GetHigherLevelPt(),
		Target: rules.SpellTarget{
			Kind: targetKindOf[t.GetKind()], Count: int(t.GetCount()), PerSlotLevel: int(t.GetPerSlotLevel()),
			Shape: shapeOf[t.GetShape()], SizeFt: int(t.GetSizeFt()),
		},
		Attack: b.GetAttack(),
	}
	if sv := b.GetSave(); sv != nil {
		s.Save = &rules.SpellSave{Ability: abilityFromProto[sv.GetAbility()], OnSuccess: saveSuccessOf[sv.GetOnSuccess()]}
	}
	for _, d := range b.GetDamage() {
		s.Damage = append(s.Damage, rules.TableSpellDamage{
			Type: d.GetDamageTypeKey(), Dice: d.GetDice(), PerSlotLevel: d.GetPerSlotLevel(), PerTier: d.GetPerTier(),
		})
	}
	if z := b.GetZone(); z != nil {
		s.Zone = &rules.TableSpellZone{Trigger: zoneTriggerOf[z.GetTrigger()], FollowsCaster: z.GetFollowsCaster()}
	}
	if h := b.GetHeal(); h != nil {
		s.Heal = &rules.TableSpellHeal{Dice: h.GetDice(), PerSlotLevel: h.GetPerSlotLevel(), AddsModifier: h.GetAddsModifier()}
	}
	s.Summon = tableSummonOf(b.GetSummon())
	s.Effect = tableSpellEffectOf(b.GetEffect())
	s.WeaponAttack = tableWeaponAttackOf(b.GetWeaponAttack())
	return s
}

// tableWeaponAttackOf is the weapon attack of a table spell's body, nil for none.
func tableWeaponAttackOf(m *rulesv1.TableSpellWeaponAttack) *rules.TableSpellWeaponAttack {
	if m == nil {
		return nil
	}
	damage := func(d *rulesv1.TableSpellTierDamage) rules.TableSpellTierDamage {
		return rules.TableSpellTierDamage{Type: d.GetDamageTypeKey(), Dice: d.GetDice(), PerTier: d.GetPerTier(), AddsModifier: d.GetAddsModifier()}
	}
	w := &rules.TableSpellWeaponAttack{}
	if h := m.GetHit(); h != nil {
		d := damage(h)
		w.Hit = &d
	}
	if s := m.GetSecond(); s != nil {
		w.Second = &rules.TableSpellSecondCreature{Damage: damage(s.GetDamage()), WithinFt: int(s.GetWithinFt())}
	}
	if h := m.GetOnMove(); h != nil {
		d := damage(h)
		w.OnMove = &d
	}
	return w
}

// tableSpellEffectOf is the lasting effect of a table spell's body, nil for none. An unset enum is the rules'
// default (""), and a number this build does not know is "unknown", which the rules refuse at its field. The
// modifier's kind has no default: unset reaches the rules as "" and is refused there.
func tableSpellEffectOf(m *rulesv1.TableSpellEffect) *rules.TableSpellEffect {
	if m == nil {
		return nil
	}
	e := &rules.TableSpellEffect{
		Applies: enumOrUnknown(effectAppliesOf, m.GetApplies()), Conditions: m.GetConditions(),
		PlayerLabelPT: m.GetPlayerLabelPt(), Visibility: enumOrUnknown(effectAudienceOf, m.GetVisibility()),
	}
	if a := m.GetAura(); a != nil {
		// An unset side is "": the rules refuse it at effect.aura.affects.
		e.Aura = &rules.SpellAura{RadiusFt: int(a.GetRadiusFt()), Affects: enumOrUnknown(auraAffectsOf, a.GetAffects())}
	}
	for _, x := range m.GetModifiers() {
		mod := rules.EffectModifier{
			Kind: enumOrUnknown(effectModifierKindOf, x.GetKind()), Die: int(x.GetDie()), Sign: int(x.GetSign()), Value: int(x.GetValue()),
			Abilities: x.GetAbilities(), Conditions: x.GetConditions(), Skill: x.GetSkill(),
			ResistanceKind: enumOrUnknown(resistanceKindOf, x.GetResistanceKind()), DamageTypes: x.GetDamageTypes(),
			Trigger: enumOrUnknown(hitTriggerOf, x.GetTrigger()), Dice: int(x.GetDice()), PerSlotDice: int(x.GetPerSlotDice()),
			MaxDice: int(x.GetMaxDice()), DamageType: x.GetDamageType(), Save: x.GetSave(), OnFailConditions: x.GetOnFailConditions(),
			ConditionDuration: enumOrUnknown(hitConditionDurationOf, x.GetConditionDuration()),
			ValueAbility:      x.GetValueAbility(), ValueMin: int(x.GetValueMin()), ExceptSource: x.GetExceptSource(),
			SpellAttacks: x.GetSpellAttacks(),
		}
		for _, r := range x.GetAppliesTo() {
			w := enumOrUnknown(effectRollOf, r)
			if w == "" {
				w = "unknown" // an unset roll is not "no roll": the rules refuse it at applies_to
			}
			mod.AppliesTo = append(mod.AppliesTo, w)
		}
		e.Modifiers = append(e.Modifiers, mod)
	}
	return e
}

// tableCastingTimeOf is how long a table spell, or a feature's summon, takes.
func tableCastingTimeOf(m *rulesv1.TableSpellCastingTime) rules.TableCastingTime {
	return rules.TableCastingTime{Unit: castUnitOf[m.GetUnit()], Amount: int(m.GetAmount()), TriggerPT: m.GetTriggerPt()}
}

// tableDurationOf is how long a table spell, or a feature's summon, lasts.
func tableDurationOf(m *rulesv1.TableSpellDuration) rules.TableDuration {
	return rules.TableDuration{Kind: durationKindOf[m.GetKind()], Amount: int(m.GetAmount()), Unit: durationUnitOf[m.GetUnit()], UpTo: m.GetUpTo()}
}

// enumOrUnknown is the rules' word for an enum value whose zero is the default (""): a number the map does not
// know is "unknown", which the rules refuse, and not the default.
func enumOrUnknown[K ~int32](words map[K]string, k K) string {
	if k == 0 {
		return ""
	}
	if w, ok := words[k]; ok {
		return w
	}
	return "unknown"
}

// tableSummonOf is the summon of a table spell's body, nil for none.
func tableSummonOf(m *rulesv1.TableSummon) *rules.TableSummon {
	if m == nil {
		return nil
	}
	return &rules.TableSummon{
		CreatureKeys: m.GetCreatureKeys(), Count: m.GetCount(), CountPerSlotLevel: int(m.GetCountPerSlotLevel()),
		TurnMode: enumOrUnknown(summonTurnOf, m.GetTurnMode()), Role: enumOrUnknown(summonRoleOf, m.GetRole()), MaxLive: int(m.GetMaxLive()),
		Replaces: enumOrUnknown(summonReplacesOf, m.GetReplaces()), ResourceKey: m.GetResourceKey(), ResourceCost: int(m.GetResourceCost()),
		CastingTime: tableCastingTimeOf(m.GetCastingTime()), Duration: tableDurationOf(m.GetDuration()), Concentration: m.GetConcentration(),
		CommandRangeFt: int(m.GetCommandRangeFt()), SlotMinLevel: int(m.GetSlotMinLevel()),
	}
}

// slotsLength refuses a slots list that is not nine counts or none: the engine's
// row has nine, and padding a short list would hide a typo.
func slotsLength(field string, slots []int32) *rulesv1.TableContentViolation {
	if n := len(slots); n != 0 && n != 9 {
		return &rulesv1.TableContentViolation{
			Field: field, Reason: rules.ReasonTable, Message: fmt.Sprintf("the spell slots are nine counts (1st to 9th circle) or none, not %d", n),
		}
	}
	return nil
}

// checkShape checks what the messages cannot say for themselves and the engine
// never sees: the lengths of the slots lists.
func checkShape(body tableBody) []*rulesv1.TableContentViolation {
	var out []*rulesv1.TableContentViolation
	add := func(v *rulesv1.TableContentViolation) {
		if v != nil {
			out = append(out, v)
		}
	}
	switch b := body.(type) {
	case *rulesv1.TableClass:
		for i, l := range b.GetLevels() {
			add(slotsLength(fmt.Sprintf("table_class.levels[%d].slots", i), l.GetSlots()))
		}
	case *rulesv1.TableSubclass:
		for i, l := range b.GetLevels() {
			add(slotsLength(fmt.Sprintf("table_subclass.levels[%d].slots", i), l.GetSlots()))
		}
	}
	return out
}

// storedData is the protojson that goes in campaign_content.data.
func storedData(body tableBody) ([]byte, error) {
	return storeJSON.Marshal(body)
}

// entryToProto is the TableEntry of a stored entry. inUse is the number of
// characters using it, or -1 when the caller may not see it.
func entryToProto(e entryRow, inUse int) *rulesv1.TableEntry {
	out := &rulesv1.TableEntry{
		Key: e.row.ContentKey, Kind: e.kind, NamePt: e.row.NamePt, Archived: e.row.ArchivedAt != nil,
		Revision: e.row.Revision, CreatedAt: timestamppb.New(e.row.CreatedAt), UpdatedAt: timestamppb.New(e.row.UpdatedAt),
		ArchivedAt: timestamp(e.row.ArchivedAt),
	}
	if inUse > 0 {
		out.CharactersUsing = i32(inUse)
	}
	setBody(out, e.body)
	return out
}

// violationsOf turns what With returned into the violations of a refusal. entry is
// the key of the entry being written ("" for the whole content): an error in it is
// reported at the body's own field names ("table_class.levels[4]..."), and one in
// another entry names that entry's key (a write can break another entry, such as a
// spell list a class reuses).
func violationsOf(err error, idx overlayIndex, entry string) []*rulesv1.TableContentViolation {
	oe, ok := asOverlayError(err)
	if !ok {
		return []*rulesv1.TableContentViolation{{Reason: rules.ReasonOverlay, Message: err.Error()}}
	}
	// An entry with several things wrong comes back with every one of them (MR-025):
	// the editor marks each field at once.
	var out []*rulesv1.TableContentViolation
	for _, o := range oe.Violations() {
		out = append(out, violationOf(o, idx, entry))
	}
	return out
}

// violationOf is one overlay error as the API's violation: the path of the field
// in the request's body, and the key when the entry is not the one being written.
func violationOf(oe *rules.OverlayError, idx overlayIndex, entry string) *rulesv1.TableContentViolation {
	v := &rulesv1.TableContentViolation{Reason: oe.Reason, Message: oe.Message}
	if v.Reason == "" {
		v.Reason = rules.ReasonValue
	}
	m := overlayPath.FindStringSubmatch(oe.Field)
	if m == nil {
		v.Field = oe.Field
		return v
	}
	n, _ := strconv.Atoi(m[2])
	list := idx[m[1]]
	if n < 0 || n >= len(list) {
		v.Field = oe.Field
		return v
	}
	e := list[n]
	v.Field = bodyField(e.kind) + m[3]
	if e.row.ContentKey != entry {
		v.Key = e.row.ContentKey
	}
	return v
}

// overlayPath splits "classes[2].levels[4]" into the kind's list, the index and
// the rest.
var overlayPath = regexp.MustCompile(`^(classes|subclasses|races|subraces|backgrounds|spells|feats|options|class_features|creatures|weapons)\[(\d+)\](.*)$`)

// slugify makes the slug of a key from a Portuguese name: lower case, without
// accents, the rest of it a-z0-9 joined by hyphens, at most rules.MaxSlugLength.
func slugify(name string) string {
	var b strings.Builder
	hyphen := true // no leading hyphen
	for _, r := range strings.ToLower(name) {
		if plain, ok := accents[r]; ok {
			r = plain
		}
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			hyphen = false
		case !hyphen:
			b.WriteByte('-')
			hyphen = true
		}
	}
	return strings.Trim(truncate(b.String(), rules.MaxSlugLength), "-")
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

var accents = func() map[rune]rune {
	m := map[rune]rune{}
	for plain, with := range map[rune]string{
		'a': "áàâãäå", 'e': "éèêë", 'i': "íìîï", 'o': "óòôõö", 'u': "úùûü", 'c': "ç", 'n': "ñ", 'y': "ýÿ",
	} {
		for _, r := range with {
			m[r] = plain
		}
	}
	return m
}()

// reservedStemWords are the words a slug may not have (rules.checkTableKey):
// joined, they stop being the engine's words.
var reservedStemWords = []string{"magical-secrets", "wild-shape", "ability-score-improvement"}

// safeSlug makes a slug the engine accepts: not empty, without a reserved word
// and not ending in "spellcasting".
func safeSlug(slug, fallback string) string {
	if slug == "" {
		slug = fallback
	}
	for _, w := range reservedStemWords {
		slug = strings.ReplaceAll(slug, w, strings.ReplaceAll(w, "-", ""))
	}
	if slug == "spellcasting" || strings.HasSuffix(slug, "-spellcasting") {
		slug += "-x"
	}
	return slug
}

// uniqueSlug is slug, or slug-2, slug-3... the first the taken set does not
// have, within the engine's length limit. It adds the result to taken.
func uniqueSlug(slug string, taken map[string]bool) string {
	candidate := slug
	for n := 2; taken[candidate]; n++ {
		suffix := "-" + strconv.Itoa(n)
		candidate = strings.TrimRight(truncate(slug, rules.MaxSlugLength-len(suffix)), "-") + suffix
	}
	taken[candidate] = true
	return candidate
}

// entryKey is the key of a new entry: "<kind>:<slug>@mesa", the slug made from
// the name and unique among the campaign's keys (archived entries included).
func entryKey(kind rulesv1.TableContentKind, body tableBody, rows []charactersdb.CampaignContent) string {
	prefix := kindPrefix(kind)
	// An option's key names its set ("option:<set>:<slug>@mesa"): the slug is unique within the set.
	scope := prefix + ":"
	if o, ok := body.(*rulesv1.TableOption); ok {
		scope += o.GetSet() + ":"
	}
	taken := map[string]bool{}
	for _, r := range rows {
		if rest, ok := strings.CutPrefix(r.ContentKey, scope); ok {
			taken[strings.TrimSuffix(rest, "@mesa")] = true
		}
	}
	return scope + uniqueSlug(safeSlug(slugify(body.GetNamePt()), prefix), taken) + "@mesa"
}

func asOverlayError(err error) (*rules.OverlayError, bool) {
	var oe *rules.OverlayError
	return oe, errors.As(err, &oe)
}

func slugOfStoredKey(key string) string {
	_, rest, _ := strings.Cut(key, ":")
	return strings.TrimSuffix(rest, "@mesa")
}

// checkFeatureCount refuses a body with more features than the rules engine
// allows (rules.MaxTableFeatures per class or subclass, rules.MaxTraits per
// race or subrace), before any work is done on them: a body inside the request
// limit can hold far more than that. The engine checks again, with the entry's
// path, when the entry is compiled.
func checkFeatureCount(kind rulesv1.TableContentKind, body tableBody) []*rulesv1.TableContentViolation {
	limit, what := rules.MaxTableFeatures, "features"
	if feat, ok := body.(*rulesv1.TableFeat); ok {
		if n := len(feat.GetOptions()); n > rules.MaxFeatureOptions {
			return []*rulesv1.TableContentViolation{{
				Field: bodyField(kind) + ".options", Reason: rules.ReasonLimit,
				Message: fmt.Sprintf("%d options; the limit is %d", n, rules.MaxFeatureOptions),
			}}
		}
		return nil
	}
	switch body.(type) {
	case *rulesv1.TableRace, *rulesv1.TableSubrace:
		limit, what = rules.MaxTraits, "traits"
	}
	n := 0
	for _, g := range featureGroups(body) {
		n += len(g.features)
	}
	if n <= limit {
		return nil
	}
	return []*rulesv1.TableContentViolation{{
		Field: bodyField(kind), Reason: rules.ReasonLimit,
		Message: fmt.Sprintf("%d %s; the limit is %d", n, what, limit),
	}}
}

// featureKeys gives every feature of a body its key (ADR-0018, section 1): a
// feature that has one keeps it, if it is one the entry had; a new one gets a key
// made from its name; an empty one at a level where the stored entry has a feature
// of the same name takes that one's key (an editor that did not send it back must
// not lose the choices sheets made). old is the stored body, or nil for a new
// entry. It returns a violation for a key the entry never had, which would let a
// request claim another entry's feature.
func featureKeys(entryKey string, body, old tableBody) []*rulesv1.TableContentViolation {
	return assignFeatureKeys(entryKey, body, old, false)
}

// importFeatureKeys is featureKeys for an entry of a content pack: a feature key the
// stored entry does not have is kept when it is the kind of key the server makes for
// this entry (its start is the entry's own stem), because a pack carries the keys the
// sheets of the campaign it came from made their choices on. The engine still refuses a
// key that another entry or feature of the campaign already has.
func importFeatureKeys(entryKey string, body, old tableBody) []*rulesv1.TableContentViolation {
	return assignFeatureKeys(entryKey, body, old, true)
}

func assignFeatureKeys(entryKey string, body, old tableBody, foreign bool) []*rulesv1.TableContentViolation {
	a := &keyAssigner{entryKey: entryKey, taken: map[string]bool{}, owned: map[string]bool{}, slugs: map[string]bool{}, byName: map[string]string{}, foreign: foreign}
	a.collectOld(old)
	a.collectOldFeat(entryKey, old)
	var out []*rulesv1.TableContentViolation
	a.violations = &out
	switch b := body.(type) {
	case *rulesv1.TableClass:
		for i, l := range b.GetLevels() {
			a.assign(fmt.Sprintf("table_class.levels[%d]", i), "feature:", featureStem("class", entryKey), i+1, l.GetFeatures())
		}
	case *rulesv1.TableSubclass:
		for i, l := range b.GetLevels() {
			a.assign(fmt.Sprintf("table_subclass.levels[%d]", i), "feature:", featureStem("subclass", entryKey), int(l.GetLevel()), l.GetFeatures())
		}
	case *rulesv1.TableRace:
		a.assign("table_race", "trait:", featureStem("race", entryKey), 0, b.GetTraits())
	case *rulesv1.TableSubrace:
		a.assign("table_subrace", "trait:", featureStem("subrace", entryKey), 0, b.GetTraits())
	case *rulesv1.TableBackground:
		if f := b.GetFeature(); f != nil {
			a.assign("table_background", "background-feature:", featureStem("background", entryKey), 0, []*rulesv1.TableFeature{f})
		}
	case *rulesv1.TableFeat:
		a.assignIn("table_feat.options", "feature:", featureStem("feat", entryKey), optionScope(entryKey), b.GetOptions())
	}
	return out
}

// featureStem is the start of the keys of an entry's features: the kind, a short
// part of the entry's slug, a short hash of the whole entry key and "--" (which a
// slug never has, so the stem and the feature's own slug cannot run together). The
// hash is what keeps two entries whose long names share a beginning from making
// the same feature keys, and the short slug leaves room for the feature's name
// inside the engine's 60 characters.
func featureStem(kind, entryKey string) string {
	sum := sha256.Sum256([]byte(entryKey))
	slug := strings.TrimRight(truncate(slugOfStoredKey(entryKey), 16), "-")
	return kind + "-" + slug + "-" + hex.EncodeToString(sum[:3]) + "--"
}

type keyAssigner struct {
	entryKey string
	taken    map[string]bool // keys in use by this entry's features
	owned    map[string]bool // keys the stored entry has
	// slugs holds the slug of every key in taken and owned, kept as keys are
	// added, so a new feature's slug is checked without a pass over them all.
	slugs      map[string]bool
	byName     map[string]string
	violations *[]*rulesv1.TableContentViolation
	// foreign lets a key the stored entry does not have stay when it has the entry's own
	// stem (a content pack's).
	foreign bool
}

// featureGroups lists the (level, features) groups of a body, in order.
func featureGroups(body tableBody) []struct {
	level    int
	features []*rulesv1.TableFeature
} {
	type group = struct {
		level    int
		features []*rulesv1.TableFeature
	}
	var out []group
	switch b := body.(type) {
	case *rulesv1.TableClass:
		for i, l := range b.GetLevels() {
			out = append(out, group{i + 1, l.GetFeatures()})
		}
	case *rulesv1.TableSubclass:
		for _, l := range b.GetLevels() {
			out = append(out, group{int(l.GetLevel()), l.GetFeatures()})
		}
	case *rulesv1.TableRace:
		out = append(out, group{0, b.GetTraits()})
	case *rulesv1.TableSubrace:
		out = append(out, group{0, b.GetTraits()})
	case *rulesv1.TableBackground:
		if f := b.GetFeature(); f != nil {
			out = append(out, group{0, []*rulesv1.TableFeature{f}})
		}
	}
	return out
}

func (a *keyAssigner) collectOld(old tableBody) {
	if old == nil {
		return
	}
	for _, g := range featureGroups(old) {
		for _, f := range g.features {
			a.owned[f.GetKey()] = true
			a.slugs[slugOfStoredKey(f.GetKey())] = true
			a.byName[strconv.Itoa(g.level)+"\x00"+f.GetNamePt()] = f.GetKey()
			for _, o := range f.GetOptions() {
				a.owned[o.GetKey()] = true
				a.slugs[slugOfStoredKey(o.GetKey())] = true
				a.byName[optionScope(f.GetKey())+"\x00"+o.GetNamePt()] = o.GetKey()
			}
		}
	}
}

// collectOldFeat is collectOld for the option list of a feat, which has no features: its options
// are looked up in the scope of the entry's own key.
func (a *keyAssigner) collectOldFeat(entryKey string, old tableBody) {
	feat, ok := old.(*rulesv1.TableFeat)
	if !ok {
		return
	}
	for _, o := range feat.GetOptions() {
		a.owned[o.GetKey()] = true
		a.slugs[slugOfStoredKey(o.GetKey())] = true
		a.byName[optionScope(entryKey)+"\x00"+o.GetNamePt()] = o.GetKey()
	}
}

// take marks key as in use by the entry's features.
func (a *keyAssigner) take(key string) {
	a.taken[key] = true
	a.slugs[slugOfStoredKey(key)] = true
}

// assign sets the keys of one group of features. Keys already on the features
// are claimed first, so a new one never takes a slug an existing one has.
func (a *keyAssigner) assign(path, prefix, stem string, level int, features []*rulesv1.TableFeature) {
	a.assignIn(path+".features", prefix, stem, strconv.Itoa(level), features)
	// The options of a feature get their keys once the feature has its own, in
	// their own scope (a name repeated in two features' lists is not the same option).
	for i, f := range features {
		if len(f.GetOptions()) > 0 {
			a.assignOptions(fmt.Sprintf("%s.features[%d]", path, i), prefix, stem, f)
		}
	}
}

func optionScope(featureKey string) string { return "option\x00" + featureKey }

// assignOptions is assign for the option list of one feature.
func (a *keyAssigner) assignOptions(path, prefix, stem string, f *rulesv1.TableFeature) {
	a.assignIn(path+".options", prefix, stem, optionScope(f.GetKey()), f.GetOptions())
}

// assignIn sets the keys of one list of features, whose old names are looked up in scope:
// first the keys the features came with are claimed, then the others get theirs.
func (a *keyAssigner) assignIn(path, prefix, stem, scope string, features []*rulesv1.TableFeature) {
	for i, f := range features {
		if f.GetKey() != "" {
			a.claim(path, i, prefix+stem, f.GetKey())
		}
	}
	// Then the features without a key, once every key sent is claimed: a key sent but
	// refused stays as it is.
	for _, f := range features {
		if f.GetKey() == "" {
			a.keyNew(prefix, stem, scope, f)
		}
	}
}

// claim takes a key a feature came with: one the stored entry has, or, from a pack, one with
// the entry's own start. Any other is refused, at the path of the i-th feature.
func (a *keyAssigner) claim(path string, i int, start, key string) {
	if !a.owned[key] && a.foreign && strings.HasPrefix(key, start) {
		a.owned[key] = true // the pack's key: from here on it is the entry's
		a.take(key)
		return
	}
	if !a.owned[key] {
		*a.violations = append(*a.violations, &rulesv1.TableContentViolation{
			Field: fmt.Sprintf("%s[%d].key", path, i), Reason: reasonImmutable,
			Message: "a feature key is made by the server; send back only the ones the entry has",
		})
		return
	}
	a.take(key)
}

// keyNew gives a feature without a key the key its name had in the stored entry, when no
// other feature took it, or a new one made from its name.
func (a *keyAssigner) keyNew(prefix, stem, scope string, f *rulesv1.TableFeature) {
	if k := a.byName[scope+"\x00"+f.GetNamePt()]; k != "" && !a.taken[k] {
		f.Key = k
		a.take(k)
		return
	}
	slug := slugify(f.GetNamePt())
	full := strings.Trim(truncate(stem+safeSlug(slug, "feature"), rules.MaxSlugLength), "-")
	f.Key = prefix + uniqueSlug(safeSlug(full, "feature"), a.slugs) + "@mesa" // marks the slug in a.slugs
	a.take(f.Key)
}

// parentHidden says whether an entry's required parent (a subclass's class, a
// subrace's race) is hidden from the players: retired or switched off.
func parentHidden(e entryRow, hidden func(string) bool) bool {
	switch b := e.body.(type) {
	case *rulesv1.TableSubclass:
		return hidden(b.GetClassKey())
	case *rulesv1.TableSubrace:
		return hidden(b.GetRaceKey())
	}
	return false
}

// forPlayer is a copy of an entry for a player (RN-23): no hidden key (retired or
// switched off, the SRD's too) in any reference of its body (the classes of a
// spell, the list a casting reads from, the spells an effect grants or a subclass
// always prepares).
//
// A table spell's effect goes without the label the other players read (the master's choice; the players read it only
// on the creatures, as the combat shows them) and without its aura. Who sees the effect stays: it is PUBLIC or OWNER,
// names nobody, and a player who reads the spell may know whether the table sees its effect.
//
// A table spell's summon goes without the table creatures the player holds none of, and without its count
// and limits: a player who casts the spell reads the creatures and the count from GetSummonOptions.
func forPlayer(e entryRow, hidden func(string) bool, held map[string]bool) entryRow {
	if hidden == nil && !summons(e.body) && !effectKeepsItsSecrets(e.body) && !carriesInfusions(e.body) {
		return e // nothing is hidden: the entry goes as it is
	}
	if hidden == nil {
		hidden = func(string) bool { return false }
	}
	body := proto.Clone(e.body).(tableBody)
	playerView{hidden: hidden, held: held}.strip(body)
	stripHitLabels(body.ProtoReflect())
	e.body = body
	return e
}

// effectKeepsItsSecrets says the body carries what a player does not read: the label of the other players and the
// aura (the radius and the side) of a spell's effect, or the label of a hit_rider's.
func effectKeepsItsSecrets(body tableBody) bool {
	if sp, ok := body.(*rulesv1.TableSpell); ok {
		return sp.GetEffect().GetPlayerLabelPt() != "" || sp.GetEffect().GetAura() != nil
	}
	return hasHitLabel(body.ProtoReflect())
}

// summons says the body brings creatures: a spell with a summon, or an entry with a feature that has one.
func summons(body tableBody) bool {
	hasSummon := func(fs []*rulesv1.TableFeature) bool {
		return slices.ContainsFunc(fs, func(f *rulesv1.TableFeature) bool { return f.GetSummon() != nil })
	}
	switch b := body.(type) {
	case *rulesv1.TableSpell:
		return b.GetSummon() != nil
	case *rulesv1.TableClass:
		return slices.ContainsFunc(b.GetLevels(), func(l *rulesv1.TableClassLevel) bool { return hasSummon(l.GetFeatures()) })
	case *rulesv1.TableSubclass:
		return slices.ContainsFunc(b.GetLevels(), func(l *rulesv1.TableSubclassLevel) bool { return hasSummon(l.GetFeatures()) })
	case *rulesv1.TableRace:
		return hasSummon(b.GetTraits())
	case *rulesv1.TableSubrace:
		return hasSummon(b.GetTraits())
	case *rulesv1.TableBackground:
		return b.GetFeature().GetSummon() != nil
	case *rulesv1.TableClassFeature:
		return b.GetSummon() != nil
	}
	return false
}

// playerView takes the hidden keys out of a body a player receives.
type playerView struct {
	hidden func(string) bool
	// held are the table creatures the player's characters hold.
	held map[string]bool
}

// strip takes the hidden keys out of body, in place, by its kind.
func (v playerView) strip(body tableBody) {
	switch b := body.(type) {
	case *rulesv1.TableClass:
		v.stripClass(b)
	case *rulesv1.TableSubclass:
		v.stripSubclass(b)
	case *rulesv1.TableRace:
		v.dropEffects(b.GetTraits())
	case *rulesv1.TableSubrace:
		v.dropEffects(b.GetTraits())
		b.ReplacesTraitKeys = v.visible(b.ReplacesTraitKeys)
	case *rulesv1.TableBackground:
		if b.GetFeature() != nil {
			v.dropEffects([]*rulesv1.TableFeature{b.GetFeature()})
		}
	case *rulesv1.TableSpell:
		b.ClassKeys = v.visible(b.ClassKeys)
		v.stripSummon(b.GetSummon())
		if b.GetEffect() != nil {
			b.Effect.PlayerLabelPt = "" // the label is the master's; who sees the effect (visibility) stays
			b.Effect.Aura = nil         // the radius and the side are the master's: a player reads them only on a creature they own
		}
	case *rulesv1.TableFeat:
		v.stripFeat(b)
	case *rulesv1.TableOption:
		v.stripOption(b)
	case *rulesv1.TableClassFeature:
		b.Effects = v.readableLines(b.GetEffects())
		v.dropEffects([]*rulesv1.TableFeature{{Effects: b.GetEffects(), Summon: b.GetSummon()}})
		if v.hidden(b.GetReplacesFeatureKey()) {
			b.ReplacesFeatureKey = "" // a feature the players do not see is not named to them
		}
	}
}

// stripSummon makes a table spell's or a feature's summon what a player may read: the fields named in playerSummonFields
// and nothing else, and of the creature keys the table creatures a character of the player holds (an SRD creature stays).
// The player casts from GetSummonOptions, so the rest of the summon (the count, its growth, the limit, the turn mode,
// the role, what is replaced, the cost and the timing) is the master's; a field the message gets later stays hidden
// until it is named in the map.
func (v playerView) stripSummon(m *rulesv1.TableSummon) {
	if m == nil {
		return
	}
	m.CreatureKeys = slices.DeleteFunc(m.GetCreatureKeys(), func(k string) bool { return rules.IsTableKey(k) && !v.held[k] })
	from := proto.Clone(m).ProtoReflect()
	proto.Reset(m)
	to := m.ProtoReflect()
	fields := to.Descriptor().Fields()
	for i := range fields.Len() {
		fd := fields.Get(i)
		switch {
		case !playerSummonFields[string(fd.Name())] || !from.Has(fd):
		case fd.IsList(): // a list is appended: Set takes only a list this message made
			list, src := to.Mutable(fd).List(), from.Get(fd).List()
			for j := range src.Len() {
				list.Append(src.Get(j))
			}
		default:
			to.Set(fd, from.Get(fd))
		}
	}
}

// playerSummonFields are the fields of a TableSummon a player reads: stripSummon copies these and no other.
var playerSummonFields = map[string]bool{"creature_keys": true}

// stripOption takes the hidden keys out of an option: its effects, what it requires and the feature that offers it.
func (v playerView) stripOption(b *rulesv1.TableOption) {
	if v.hidden(b.GetOfferedBy()) {
		b.OfferedBy = "" // a feature the players do not see is not named to them
	}
	b.Effects = v.readableLines(b.GetEffects())
	v.dropEffects([]*rulesv1.TableFeature{{Effects: b.GetEffects()}})
	v.stripOptionPrerequisite(b.GetPrerequisite())
	b.Infusion = nil // the infusion data is the master's and the sheet's, as a feature's
}

// stripOptionPrerequisite takes the hidden keys out of what an option asks for.
func (v playerView) stripOptionPrerequisite(p *rulesv1.OptionPrerequisite) {
	if p == nil {
		return
	}
	p.RequiresOptionKeys = v.visible(p.RequiresOptionKeys)
	if v.hidden(p.GetRequiresPact()) {
		p.RequiresPact = ""
	}
	if v.hidden(p.GetRequiresSpellKey()) {
		p.RequiresSpellKey = ""
	}
	if p.GetClassLevel() != nil && v.hidden(p.GetClassLevel().GetClassKey()) {
		p.ClassLevel = nil
	}
}

// stripClass takes the hidden keys out of a class: its casting list and its features.
func (v playerView) stripClass(b *rulesv1.TableClass) {
	v.casting(b.GetCasting())
	for _, l := range b.GetLevels() {
		v.dropEffects(l.GetFeatures())
	}
}

// stripSubclass takes the hidden keys out of a subclass: its casting list, the spells it
// always prepares and its features.
func (v playerView) stripSubclass(b *rulesv1.TableSubclass) {
	v.casting(b.GetCasting())
	b.AlwaysPrepared = slices.DeleteFunc(b.AlwaysPrepared, func(ap *rulesv1.TableAlwaysPrepared) bool { return v.hidden(ap.GetSpellKey()) })
	for _, l := range b.GetLevels() {
		v.dropEffects(l.GetFeatures())
	}
}

// clearReadMarks zeroes what only a read sets (the marks and the name of the lacked feature), so a
// round trip never stores it.
func clearReadMarks(body tableBody) {
	if feat, ok := body.(*rulesv1.TableFeat); ok && feat.GetPrerequisite() != nil {
		p := feat.Prerequisite
		p.LacksHidden, p.LacksFeatureNamePt, p.RacesHidden = false, "", false
	}
}

// nameLackedFeature fills, on a read, the Portuguese name of the feature a feat asks not to have.
func nameLackedFeature(body tableBody, c *rules.Content) {
	if feat, ok := body.(*rulesv1.TableFeat); ok && feat.GetPrerequisite().GetLacksFeatureKey() != "" {
		feat.Prerequisite.LacksFeatureNamePt = c.NamePT(feat.Prerequisite.LacksFeatureKey)
	}
}

// stripFeat takes the hidden keys out of a feat: its effects and the race it asks for.
func (v playerView) stripFeat(b *rulesv1.TableFeat) {
	b.Effects = v.readableLines(b.GetEffects())
	v.dropEffects([]*rulesv1.TableFeature{{Effects: b.GetEffects(), Options: b.GetOptions()}})
	if p := b.GetPrerequisite(); p != nil {
		asked := len(p.Races) > 0 || p.GetRaceKey() != ""
		if v.hidden(p.GetRaceKey()) {
			p.RaceKey = "" // a race or subrace the players do not see is not named to them
		}
		p.Races = v.visible(p.Races)
		p.RacesHidden = asked && p.GetRaceKey() == "" && len(p.Races) == 0
		if v.hidden(p.GetLacksFeatureKey()) {
			p.LacksFeatureKey = "" // nor a feature the players do not see
			p.LacksHidden = true
		}
		p.RequiresOptionKeys = v.visible(p.RequiresOptionKeys)
		if v.hidden(p.GetRequiresPact()) {
			p.RequiresPact = ""
		}
		if v.hidden(p.GetRequiresSpellKey()) {
			p.RequiresSpellKey = ""
		}
		if p.GetClassLevel() != nil && v.hidden(p.GetClassLevel().GetClassKey()) {
			p.ClassLevel = nil
		}
	}
}

// visible is keys without the hidden ones, in place.
func (v playerView) visible(keys []string) []string {
	return slices.DeleteFunc(keys, func(k string) bool { return v.hidden(k) })
}

// readableLines is effects without those whose `line` names a spell or weapon the player may not read, in place. The
// whole effect goes: without its line it would read as one of every hit.
func (v playerView) readableLines(effects []*rulesv1.TableEffect) []*rulesv1.TableEffect {
	return slices.DeleteFunc(effects, func(ef *rulesv1.TableEffect) bool { return ef.GetLine() != "" && v.hidden(ef.GetLine()) })
}

// dropEffects takes the hidden spells and choices out of the effects of the features and of
// their options, and the effects of a hidden line.
func (v playerView) dropEffects(fs []*rulesv1.TableFeature) {
	for _, f := range fs {
		v.stripSummon(f.GetSummon())
		// The infusion data is the master's and the sheet's: a player reads the infusions through the character.
		f.Infusion, f.InfusionRule = nil, nil
		f.Effects = v.readableLines(f.GetEffects())
		for _, ef := range f.GetEffects() {
			ef.Spells = v.visible(ef.Spells)
			ef.From = v.visible(ef.From)
			if v.hidden(ef.Spell) {
				ef.Spell = "" // a granted spell the players do not see is not named to them
			}
			if v.hidden(ef.FromFeature) {
				ef.FromFeature = "" // nor the feature whose options a choice offers
			}
		}
		v.stripOptionPrerequisite(f.GetPrerequisite())
		v.dropEffects(f.GetOptions())
	}
}

// casting forgets the list a casting reads from when that class is hidden.
func (v playerView) casting(c *rulesv1.TableCasting) {
	if c != nil && v.hidden(c.GetListFrom()) {
		c.ListFrom = ""
	}
}

// intsOf is the int32s as ints.
func intsOf(in []int32) []int {
	out := make([]int, len(in))
	for i, n := range in {
		out[i] = int(n)
	}
	return out
}

// backgroundGroupsOf reads the "this or that" groups of a table background.
func backgroundGroupsOf(in []*rulesv1.TableBackgroundGroup) []rules.BackgroundGroup {
	kinds := map[rulesv1.TableBackgroundGroupKind]string{
		rulesv1.TableBackgroundGroupKind_TABLE_BACKGROUND_GROUP_KIND_SKILL:     rules.GroupSkill,
		rulesv1.TableBackgroundGroupKind_TABLE_BACKGROUND_GROUP_KIND_TOOL:      rules.GroupTool,
		rulesv1.TableBackgroundGroupKind_TABLE_BACKGROUND_GROUP_KIND_EQUIPMENT: rules.GroupEquipment,
	}
	out := make([]rules.BackgroundGroup, 0, len(in))
	for _, g := range in {
		out = append(out, rules.BackgroundGroup{Kind: kinds[g.GetKind()], Choose: int(g.GetChoose()), Options: g.GetOptions(), SetNames: g.GetGamingSetNames()})
	}
	return out
}
