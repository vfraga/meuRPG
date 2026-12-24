package rules

import (
	"slices"
	"strings"
)

// This file is the public surface of package rules: the types other modules
// build and read, and the four entry points (LoadSRD, Validate, Derive and
// the Content methods). It changes only by adding things, so the characters
// module can depend on it.

// Ability is one of the six ability scores, by its SRD index.
type Ability string

// The six abilities.
const (
	STR Ability = "str"
	DEX Ability = "dex"
	CON Ability = "con"
	INT Ability = "int"
	WIS Ability = "wis"
	CHA Ability = "cha"
)

// AllAbilities returns the six abilities in the order of the official sheet.
func AllAbilities() []Ability {
	return []Ability{STR, DEX, CON, INT, WIS, CHA}
}

// Limits that Validate enforces on a Build. The characters module shows the
// same numbers in its error messages.
const (
	// MinScore and MaxScore bound a base ability score (the 5e maximum for
	// any creature is 30).
	MinScore = 1
	MaxScore = 30
	// MaxNormalScore is the highest score an Ability Score Improvement reaches;
	// only a feature that says so (Primal Champion) takes a score higher.
	MaxNormalScore = 20
	// MaxLevel is the highest total character level.
	MaxLevel = 20
	// MaxManualBonus bounds each of Build.ExtraAbilityBonuses, in both
	// directions (-10..+10): ability score improvements (+2 up to five
	// times) and the increases a race lets the player choose go there.
	MaxManualBonus = 10
	// MaxCustomNameLength bounds the free-text names in a Build
	// (ClassLevel.CustomSubclassName, Build.CustomBackgroundName), in
	// characters.
	MaxCustomNameLength = 40
	// CustomBackgroundSkillCount is how many skills a custom background
	// grants. It mirrors the two skills of every SRD background.
	CustomBackgroundSkillCount = 2
	// CustomBackgroundKey and CustomBackgroundFeatureKey are what a custom
	// background's feature says it comes from and is on the sheet
	// (Feature.Source and Feature.Key). They are no content: nothing resolves
	// them, and a table key always ends in "@mesa".
	CustomBackgroundKey        = "background:custom"
	CustomBackgroundFeatureKey = "background-feature:custom"
	// CustomBackgroundProficiencyCount is how many tools or languages a custom
	// background grants in total, in any mix: SRD 5.1 "Customizing a Background"
	// (two skills, two tool proficiencies or languages, a feature, equipment).
	CustomBackgroundProficiencyCount = 2
	// MaxCustomFeatureTextLength and MaxCustomEquipmentLength bound the free text
	// of a custom background's feature and equipment, in characters.
	MaxCustomFeatureTextLength = 1000
	MaxCustomEquipmentLength   = 500
	// MaxListLength bounds the lists of keys that have no limit of their
	// own (Build.FeatureChoices), so a write can never make Derive do
	// unbounded work.
	MaxListLength = 100
	// Limits of each list, the same as the FullSheet proto's.
	MaxClasses        = 12
	MaxSkillKeys      = 18 // SkillProficiencies, Expertise, and at most 2 custom background skills
	MaxWeapons        = 20
	MaxCarried        = MaxWeapons + 2 // the armor, the shield and the weapons
	MaxCantrips       = 30
	MaxKnownSpells    = 200
	MaxPreparedSpells = 100
	// MaxHitPointRolls is one roll per level after the first, and MaxRoll
	// the largest hit die (d12). A roll above its own class's die is only
	// an Issue.
	MaxHitPointRolls = MaxLevel - 1
	MaxRoll          = 12
)

// Build is what the player chose: the part of the sheet that the rules read.
// Every choice is a stable content key, never free text: "race:gnome",
// "subrace:rock-gnome", "class:wizard", "subclass:evocation",
// "background:acolyte", "skill:arcana", "equipment:leather-armor",
// "spell:fire-bolt". Derived numbers are never part of a Build; Derive
// computes them on every read (ADR-0008).
type Build struct {
	// BaseScores are the scores before any bonus, 1..30 each. All six are
	// required.
	BaseScores map[Ability]int
	// Race is required; Subrace is optional and must belong to Race.
	Race    string
	Subrace string
	// Classes holds one entry per class, in the order they were taken; the
	// first one is the starting class (saving throws, level-1 hit points).
	// The UI offers one class, but the engine handles more.
	Classes []ClassLevel
	// Background is an SRD background key. Leave it empty for a custom
	// background: CustomBackgroundName plus CustomBackgroundSkills (the
	// table's own background, such as a Sage, in its own words). With
	// neither, the sheet shows an Issue.
	Background             string
	CustomBackgroundName   string
	CustomBackgroundSkills []string
	// The rest of a custom background (SRD 5.1 "Customizing a Background"):
	// CustomBackgroundProficiencies are two tool proficiency keys
	// ("proficiency:thieves-tools") or language keys ("language:elvish") in any
	// mix, CustomBackgroundFeatureName and CustomBackgroundFeature the feature
	// the player writes (a name and a text), CustomBackgroundEquipment the
	// equipment as text. Derive applies the first three; the equipment is shown.
	CustomBackgroundProficiencies []string
	CustomBackgroundFeatureName   string
	CustomBackgroundFeature       string
	CustomBackgroundEquipment     string
	// SkillProficiencies are the skills the player chose (from the class,
	// or from anywhere the table allows). Background and race skills are
	// added by Derive and need not be repeated here.
	SkillProficiencies []string
	// DailyPicks are the skills and tools the player picked for today (TableEffect.daily_choice), and
	// ShortRested says a short rest was taken since the last long rest (a proficiency that lasts until
	// a short rest is spent). Both are stored on the sheet and written by SetDailyChoice and the rests.
	DailyPicks  []DailyPick `json:",omitempty"`
	ShortRested bool        `json:",omitempty"`
	// Expertise doubles the proficiency bonus of these skills (Rogue,
	// Bard). Derive flags an expertise the build is not entitled to as an
	// Issue, never as an error.
	Expertise []string
	// ExtraAbilityBonuses are manual bonuses (-10..+10): the increases a
	// race lets the player choose (the half-elf's two +1), an Ability Score
	// Improvement or a feat. The sheet shows them as "manual".
	ExtraAbilityBonuses map[Ability]int
	// ItemAbilityScores are the scores worn magic items give (the Gauntlets of
	// Ogre Power's Strength 19), each 1 to 30; 0 or absent is no item. The score of
	// an ability is the higher of the character's own and the item's.
	ItemAbilityScores map[Ability]int `json:",omitempty"`
	// Size is the size the player picked among the ones the race offers (Small or
	// Medium); empty is the race's own Size. A size the race does not offer is an
	// Issue and the race's own counts.
	Size string
	// HitPoints says how levels after the first add hit points.
	HitPoints HitPoints
	// Armor is the body armor the sheet lists, or empty. Shield says whether
	// the sheet lists a shield. Carried says which of them are not equipped.
	Armor  string
	Shield bool
	// MageArmor says Mage Armor is on the character right now (SRD 5.1, Mage
	// Armor): while it wears no armor, its base AC is 13 + its Dexterity modifier
	// when that is better than the other bases. It is a spell that lasts a while,
	// not a part of the sheet, so the caller sets it from the game session and
	// the sheet never stores it.
	MageArmor bool
	// Weapons are the weapons the sheet lists, for its attacks (equipped ones only).
	Weapons []string
	// Carried lists the armor, the shield (shieldKey) and the weapons of the
	// sheet that are carried, not equipped: they count for no armor class,
	// attack or property. Empty means all are equipped; the field is left out
	// of a Build's JSON when empty.
	Carried []string `json:",omitempty"`
	// WeaponMarks say which of the Weapons is silvered, adamantine or magical (at most
	// MaxWeapons, one per weapon, each setting something).
	WeaponMarks []WeaponMark
	// ItemBonuses give a magic bonus (+1 to +3) to the armor, the shield or a weapon of the sheet.
	// There are at most MaxCarried, one per piece.
	// A bonus counts only while the piece is equipped and, when it asks for attunement, attuned.
	ItemBonuses []ItemBonus `json:",omitempty"`
	// MagicItems are the catalog magic items of the sheet that are no +N gear (at most MaxMagicItems; a key may repeat, each copy is an entry).
	// A listed item gives its effects (effects/item_effects.json) while it is active: attuned when it asks for attunement.
	// A listed item counts as worn. The sheet shows them and counts the attuned ones toward MaxAttunements.
	MagicItems []SheetMagicItem `json:",omitempty"`
	// CharacterID is the id of the character the build is of; the infusion records are judged against it (infusion.go).
	// The loader sets it with Infusions; a build with no records needs none.
	CharacterID string `json:",omitempty"`
	// Infusions are the live infusion records of the character as holder (infusion.go). The loader sets them; the sheet
	// never stores them.
	Infusions []InfusionRecord `json:",omitempty"`
	// NotPlayerCharacter says the sheet is an NPC's: the cast options of table features (SpellModifiers) are a
	// player's character's, so nothing adds them to its attack lines. The zero value is a player's sheet.
	NotPlayerCharacter bool `json:",omitempty"`
	// Cantrips are level-0 spells. SpellsKnown is the list of spells the
	// character knows (the wizard's spellbook, the sorcerer's known
	// spells). SpellsPrepared are the prepared ones, for classes that
	// prepare.
	Cantrips       []string
	SpellsKnown    []string
	SpellsPrepared []string
	// FeatureChoices are the options chosen for features and traits that
	// offer them: a fighting style ("feature:fighter-fighting-style-defense"),
	// a dragon ancestry ("trait:draconic-ancestry-red"), an eldritch
	// invocation. Derive applies an option only while the build has the
	// feature or trait it belongs to.
	FeatureChoices []string
	// FeatureChoiceText is the free text some choices take, by "<choice
	// key>#<n>": the two humanoid races of a Favored Enemy. The engine keeps the
	// text and never reads it (choicegroups.go).
	FeatureChoiceText map[string]string

	// ToolProficiencies are the tool proficiencies the sheet lists as free text.
	// Derive does not read them; the guided level-up adds the musical instrument
	// that taking a Bard level as a later class gives.
	ToolProficiencies []string
	// Languages are the languages the player adds, as free text. Derive counts them against the languages the
	// race, its traits and the background let the player pick, to say how many picks are open.
	Languages []string
	// Feats are the feats the character took (an optional rule of the game, MR-025):
	// "feat:grappler" or a table's "feat:<slug>@mesa". Derive treats each like a
	// feature: its effects apply and the sheet lists it. The abilities a feat
	// raises are in ExtraAbilityBonuses, like an Ability Score Improvement's.
	Feats []string
	// ActiveStates are the keys of the states that are on for the character right now
	// (State.Key). Like MageArmor, they belong to the game session: the caller sets them and the
	// sheet never stores them. A key that no state effect of the sheet defines is ignored.
	ActiveStates []string `json:",omitempty"`
	// FeatSlots says, for a feat taken in place of an Ability Score Improvement, the
	// feature of that improvement it replaced ("feature:fighter-ability-score-improvement-1"):
	// the sheet lists the feat at that level and not the improvement. A feat the master added
	// has none.
	FeatSlots map[string]string
}

// ClassLevel is one class of a Build and its level in that class.
type ClassLevel struct {
	// Class is a class key, such as "class:wizard".
	Class string
	// Subclass is an SRD subclass key of this class, or empty.
	Subclass string
	// CustomSubclassName names a subclass that is not in the SRD (the
	// table's own content). It is shown as text and has no effects. At
	// most one of Subclass and CustomSubclassName is set.
	CustomSubclassName string
	// Level is 1..20.
	Level int
}

// HitPointMethod says how levels after the first add hit points.
type HitPointMethod int

const (
	// HitPointsFixed takes the hit die's fixed average (half the die plus
	// one) for every level after the first. It is the zero value.
	HitPointsFixed HitPointMethod = iota
	// HitPointsRolled uses the player's rolls, from HitPoints.Rolls.
	HitPointsRolled
)

// HitPoints says how the maximum hit points grow. The first character level
// always takes the starting class's hit die maximum.
type HitPoints struct {
	Method HitPointMethod
	// Rolls are the hit die results for character levels 2, 3, ..., in
	// the order of Build.Classes (all levels of the first class, then the
	// next class). Validate takes 1..12; a roll above the die of its level,
	// or a missing roll, uses the fixed average and becomes an Issue.
	Rolls []int
}

// Content is the loaded rules content: the SRD 5.1 snapshot merged with the
// hand-written effects, with every formula already compiled. It is
// immutable after LoadSRD and safe for concurrent use.
type Content struct {
	c       *content
	refused []Refused
	stored  []Refused
}

// Refused is a stored entry that the content was built without, and the first
// thing the engine found wrong with it.
type Refused struct {
	Key     string
	Field   string
	Reason  string
	Message string
}

// WithRefused returns a content that shares c's data and reports refused as the
// entries it was built without.
func (c *Content) WithRefused(refused []Refused) *Content {
	return &Content{c: c.c, refused: refused, stored: c.stored}
}

// WithStored returns a content that shares c's data and reports stored as the issues of the entries it loaded
// with a part left out (StoredIssues).
func (c *Content) WithStored(stored []Refused) *Content {
	return &Content{c: c.c, refused: c.refused, stored: stored}
}

// Stored lists, in key order, the issues of the entries the content loaded with a part of them left out: the master
// reads them on the entry, and no player does.
func (c *Content) Stored() []Refused { return slices.Clone(c.stored) }

// Refused lists the stored entries the content was built without that the master still has to fix, in key order.
// An entry the master archived is not listed, nor is what it took with it.
// It is empty for a content built from every entry.
func (c *Content) Refused() []Refused { return slices.Clone(c.refused) }

// LoadSRD loads the embedded SRD 5.1 snapshot and effects, checks them and
// compiles every formula. Call it once at startup and fail fast on error:
// an error here is a bug in the embedded data, never a user's input.
func LoadSRD() (*Content, error) {
	return loadSRD()
}

// Version identifies the content, "srd51@<commit12>+fx.<n>", with
// "+mesa.<revision>" added by With for a campaign's own content. It changes
// whenever the SRD snapshot, the effects or the table's content change.
func (c *Content) Version() string {
	return c.c.version
}

// Archived says whether the table retired a content key: sheets that have it
// still resolve, but it is not a new choice (ADR-0018). Always false for the SRD.
func (c *Content) Archived(key string) bool {
	return c.c.archived[key]
}

// Catalog lists what the editor can offer, with Portuguese names. The
// returned slices are shared and must not be modified.
func (c *Content) Catalog() Catalog {
	return c.c.catalog
}

// NamePT returns the Portuguese name of any content key ("class:wizard" is
// "Mago"), falling back to the SRD's English name, or "" for an unknown key.
func (c *Content) NamePT(key string) string {
	return c.c.namePT(key)
}

// ProficiencyNamePT returns the Portuguese name of a proficiency key
// ("proficiency:lute" is "Alaúde"; an armor or a weapon category is named as the
// sheet names it), or the SRD's English name when there is none.
func (c *Content) ProficiencyNamePT(key string) string {
	return c.c.proficiencyNamePT(key)
}

// Conditions returns the SRD's conditions ("condition:poisoned", "Envenenado"),
// sorted by key. The combat lets the master mark them as labels (RN-22).
func (c *Content) Conditions() []NamedKey {
	var out []NamedKey
	for key := range c.c.named {
		if strings.HasPrefix(key, "condition:") {
			out = append(out, NamedKey{Key: key, NamePT: c.c.namePT(key)})
		}
	}
	slices.SortFunc(out, func(a, b NamedKey) int { return strings.Compare(a.Key, b.Key) })
	return out
}

// StandardActions returns the actions every creature has (Attack, Dash...),
// in the order of effects/standard_actions.json. A basic sheet, which is not
// derived, takes them from here, so the combat offers the same ten to
// everyone. The caller gets a copy.
func (c *Content) StandardActions() []Action {
	return slices.Clone(c.c.standardActions)
}

// Summary names a Build's race and classes for a list row, without the
// work of Derive.
func (c *Content) Summary(b Build) Summary {
	return summarize(b, c.c)
}

// Summary is what a list of characters shows.
type Summary struct {
	// RaceNamePT is the subrace's name when there is one ("Gnomo das
	// Rochas"), else the race's; empty for an unknown race.
	RaceNamePT string
	// ClassSummaryPT is each known class and its level, such as "Mago 3"
	// or "Guerreiro 2 / Mago 1".
	ClassSummaryPT string
	TotalLevel     int
}

// Validate checks the structure of a Build before it is written: scores
// 1..30, levels 1..20, keys that exist and belong together, list sizes. It
// returns a *ValidationError naming the field (never echoing the value), or
// nil. Choices that are only unusual (a spell off the class list, too many
// skills) are not errors: Derive reports them as Issues, because the app is
// an assistant, not a judge.
func Validate(b Build, c *Content) error {
	return validate(b, c.c)
}

// Derive computes the sheet's numbers from a Build. It never fails, so a
// stored sheet always opens: unknown keys, missing data or a formula that
// breaks become Issues and the rest is still computed.
func Derive(b Build, c *Content) Derived {
	return derive(b, c.c)
}

// ValidationError is what Validate returns. Field is the path of the
// sheet field, with the CharacterSheet proto's field names, such as
// "full.base_scores.intelligence" or "full.classes[0].level".
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// Catalog lists the content the editor offers. Every entry has a stable
// Key, the SRD's English Name and our Portuguese NamePT.
type Catalog struct {
	ContentVersion string
	// Attribution is the exact CC-BY-4.0 notice the SRD 5.1 requires.
	Attribution string
	// Abilities are the six abilities, in AllAbilities order. Every other
	// list is sorted by NamePT.
	Abilities   []AbilityEntry
	Races       []RaceEntry
	Subraces    []SubraceEntry
	Classes     []ClassEntry
	Subclasses  []SubclassEntry
	Backgrounds []BackgroundEntry
	Skills      []SkillEntry
	Armor       []ArmorEntry
	Weapons     []WeaponEntry
	Spells      []SpellEntry
	// ChallengeRatings are the SRD's 34 ratings with their XP, in order.
	ChallengeRatings []ChallengeRating
	// LevelXP is the XP that reaches each level: LevelXP[0] is level 1 (0 XP), the
	// last is level 20.
	LevelXP []int
	// Languages, Proficiencies and DamageTypes name the SRD's keys a table entry
	// points at, sorted by Portuguese name (the master's effect menu carries the
	// same names; a player has no menu).
	Languages, Proficiencies, DamageTypes []NamedEntry
}

// NamedEntry is a key and its Portuguese name.
type NamedEntry struct {
	Key, NamePT string
	// Kind is what the key names: "tool", "armor", "weapon", "skill",
	// "saving-throw", "language" or "other" (the SRD's proficiency kinds, and a
	// language); empty for a damage type.
	Kind string
}

// AbilityEntry names an ability.
type AbilityEntry struct {
	Ability Ability
	// Name is the English name ("Intelligence"), NamePT the Portuguese one
	// ("Inteligência") and AbbreviationPT its short form ("INT").
	Name, NamePT, AbbreviationPT string
}

// Spell preparation, as in ClassEntry.SpellPreparation.
const (
	// PreparationKnown: the class knows a fixed number of spells (bard,
	// ranger, sorcerer, warlock) and uses Build.SpellsKnown.
	PreparationKnown = "known"
	// PreparationPrepared: the class prepares from its whole list (cleric,
	// druid, paladin) and uses Build.SpellsPrepared.
	PreparationPrepared = "prepared"
	// PreparationSpellbook: the class prepares from its spellbook (wizard)
	// and uses both lists: SpellsKnown is the spellbook.
	PreparationSpellbook = "spellbook"
)

// RaceEntry is a race in the Catalog.
type RaceEntry struct {
	Key, Name, NamePT string
	SpeedFt           int
	Size              string
	AbilityBonuses    map[Ability]int
	// Subraces are the keys of this race's subraces.
	Subraces []string
	// ChoiceBonuses are the ability bonuses the player places on abilities of
	// their choice (a table race's "+2 and +1 to your choice"), largest first;
	// nil for an SRD race (the half-elf's choice is in the SRD data).
	ChoiceBonuses []int
	// ChoiceBonusSets are alternative sets of such bonuses (the player picks one); nil for the
	// races that have a single set or none. Sizes are the sizes the player picks one from; nil
	// for the races that have only Size.
	ChoiceBonusSets [][]int  `json:",omitempty"`
	Sizes           []string `json:",omitempty"`
	// SkillProficiencies are the skills its traits give (the half-orc's
	// Intimidation), which the player does not choose.
	SkillProficiencies []string
	// Archived says the table has retired it: sheets that have it keep it,
	// but it is not offered as a new choice. Every Archived below is the same.
	Archived bool
	// Off says the master switched it off for the players (RN-23): they never
	// receive it, and a sheet that has it keeps it. Every Off below is the same.
	Off bool
}

// SubraceEntry is a subrace in the Catalog.
type SubraceEntry struct {
	Key, Name, NamePT string
	// Race is the key of the parent race.
	Race           string
	AbilityBonuses map[Ability]int
	// SkillProficiencies are the skills its traits give, besides the race's.
	SkillProficiencies []string
	// ReplacesTraitKeys are the traits of the parent race the subrace replaces, and
	// ReplacedSkillProficiencies the skills of the race's catalog entry that go with them.
	ReplacesTraitKeys          []string `json:",omitempty"`
	ReplacedSkillProficiencies []string `json:",omitempty"`
	// ReplacesAbilityBonuses says the race's ability bonuses, fixed and placed, are gone.
	ReplacesAbilityBonuses bool `json:",omitempty"`
	Archived               bool
	Off                    bool
}

// ClassEntry is a class in the Catalog.
type ClassEntry struct {
	Key, Name, NamePT string
	// HitDie is the die size: 6 for d6.
	HitDie       int
	SavingThrows []Ability
	// SkillChoices is how many skills the class lets the player choose,
	// from SkillOptions.
	SkillChoices int
	SkillOptions []string
	// SpellcastingAbility is empty for classes that do not cast at level 1
	// or later (fighter, rogue and barbarian have no SRD caster subclass).
	SpellcastingAbility Ability
	// PreparesSpells is true for classes that prepare from a list (cleric,
	// druid, paladin, wizard) and false for classes that know spells.
	PreparesSpells bool
	// SpellcastingLevel is the class level at which spellcasting starts (1,
	// or 2 for paladin and ranger), or 0.
	SpellcastingLevel int
	// SpellPreparation is PreparationKnown, PreparationPrepared or
	// PreparationSpellbook, or empty for a class that never casts.
	SpellPreparation string
	// SubclassLevel is the class level at which the subclass is chosen.
	SubclassLevel int
	// MaxSpellLevelByLevel[n-1] is the highest spell level the class can
	// cast at class level n (index 0 is level 1, index 19 is level 20), or 0
	// when it has no leveled spells yet. Nil for a class that never casts.
	MaxSpellLevelByLevel []int
	// Subclasses are the keys of this class's subclasses, the table's
	// included.
	Subclasses []string
	Archived   bool
	Off        bool
	// SpellListFrom is the class whose spell list a table class reuses, or empty
	// (its own list: the spells that name it).
	SpellListFrom string
}

// SubclassEntry is a subclass in the Catalog.
type SubclassEntry struct {
	Key, Name, NamePT string
	// Class is the key of the parent class.
	Class    string
	Archived bool
	Off      bool
	// AlwaysPrepared are the spells it always has prepared from a class level
	// (without the ones that depend on a feature's choice).
	AlwaysPrepared []SubclassSpellRef
	// Casting is set for a subclass that casts on its own (a third caster, the
	// table's only): the web editor and the server read the numbers from it.
	Casting *SubclassCasting
}

// SubclassSpellRef is a spell a subclass always prepares from a class level.
type SubclassSpellRef struct {
	Spell      string
	ClassLevel int
}

// SubclassCasting is how a third caster's subclass casts.
type SubclassCasting struct {
	// Kind is CastingThird.
	Kind    string
	Ability Ability
	// Preparation is PreparationKnown or PreparationPrepared.
	Preparation string
	// SpellList is the class whose list it casts from, and StartLevel the class
	// level casting starts at.
	SpellList  string
	StartLevel int
	// MaxSpellLevelByLevel[n-1] is the highest spell level at class level n (0
	// before it casts), as ClassEntry's.
	MaxSpellLevelByLevel []int
}

// BackgroundEntry is a background in the Catalog.
type BackgroundEntry struct {
	Key, Name, NamePT  string
	SkillProficiencies []string
	// EquipmentPT is a table background's equipment text; empty for the SRD's.
	EquipmentPT string
	Archived    bool
	Off         bool
}

// SkillEntry is a skill in the Catalog.
type SkillEntry struct {
	Key, Name, NamePT string
	Ability           Ability
}

// ArmorEntry is a body armor in the Catalog. The shield is not listed: it
// is Build.Shield.
type ArmorEntry struct {
	Key, Name, NamePT string
	// Category is "light", "medium" or "heavy".
	Category string
	BaseAC   int
	// DexBonus says whether the dexterity modifier is added, and
	// MaxDexBonus caps it (0 means no cap).
	DexBonus            bool
	MaxDexBonus         int
	StrMinimum          int
	StealthDisadvantage bool
}

// WeaponEntry is a weapon in the Catalog.
type WeaponEntry struct {
	Key, Name, NamePT string
	// Category is "simple" or "martial"; Range is "melee" or "ranged".
	Category string
	Range    string
	// Damage is the dice, such as "1d8", and DamageType a key such as
	// "damage-type:slashing". TwoHandedDamage is set for versatile weapons.
	Damage          string
	DamageType      string
	TwoHandedDamage string
	// Properties are keys such as "weapon-property:finesse".
	Properties []string
	// NormalRangeFt and LongRangeFt are the range of ranged and thrown
	// weapons, 0 otherwise.
	NormalRangeFt int
	LongRangeFt   int
	// Archived and Off mark a table weapon the master retired or switched off for the players; the SRD's never are.
	Archived, Off bool
}

// SpellEntry is a spell in the Catalog.
type SpellEntry struct {
	Key, Name, NamePT string
	// Level is 0 for a cantrip.
	Level int
	// School is a key such as "school:evocation", and SchoolNamePT its
	// Portuguese name.
	School        string
	SchoolNamePT  string
	Classes       []string
	Ritual        bool
	Concentration bool
	// CastingTime is here, and not only in SpellDetails, because "Sua
	// vez" groups a character's spells by it (package combat).
	CastingTime CastingTime
	// Archived says the table retired the spell (see RaceEntry.Archived); the
	// tag keeps it out of the sheet's JSON, which the golden pins.
	Archived bool `json:",omitempty"`
	// Off says the master switched the spell off for the players (see
	// RaceEntry.Off); kept out of the sheet's JSON the same way.
	Off bool `json:",omitempty"`
}

// ProficiencyLevel says how much of the proficiency bonus a roll adds.
type ProficiencyLevel int

const (
	// ProficiencyNone adds nothing.
	ProficiencyNone ProficiencyLevel = iota
	// ProficiencyHalf adds half, rounded down (Jack of All Trades).
	ProficiencyHalf
	// ProficiencyFull adds the proficiency bonus.
	ProficiencyFull
	// ProficiencyExpertise adds twice the proficiency bonus.
	ProficiencyExpertise
)

// Derived is the computed sheet: everything the official character sheet
// shows that follows from the Build. The characters module maps it to
// rules.v1.DerivedSheet.
type Derived struct {
	// DailyChoices are the skill and tool choices the player makes again after each rest.
	DailyChoices []DailyChoice `json:",omitempty"`
	// RestBound says the sheet has a proficiency that lasts until a short rest (Build.ShortRested matters to it).
	RestBound bool `json:",omitempty"`
	// StatBlockConditionImmunities are the condition keys a creature's stat block lists as immune
	// ("condition:poisoned"); empty for a character. Content.ConditionImmunities lists them with the stat block.
	StatBlockConditionImmunities []string `json:",omitempty"`
	// ItemEffects are the keys of the active magic items that have effects, in the order of the sheet, each once.
	// Content.Resistances and Content.ConditionImmunities list them after the features.
	ItemEffects []string `json:",omitempty"`
	// FeatPicks are the valid picks of the named choices of the feats the sheet applies and
	// that read one (picks.go), by choice key ("feat:x@mesa#ability") to the stored value
	// ("ability:dex"). Content.Resistances reads them for the effects that name a pick.
	FeatPicks map[string]string `json:",omitempty"`
	// ContentVersion is Content.Version() at the time of Derive.
	ContentVersion string
	// RaceNamePT and SubraceNamePT name the race and subrace, and
	// BackgroundNamePT the SRD background or the custom one's name as
	// typed. Each is empty when the Build has none (or an unknown key).
	RaceNamePT       string
	SubraceNamePT    string
	BackgroundNamePT string
	// BackgroundEquipmentPT is the background's equipment as text: a table
	// background's (RN-23) or a custom one's. Empty for an SRD background, which
	// the SRD data does not carry.
	BackgroundEquipmentPT string
	// Classes are the Build's known classes, in Build order, with names.
	Classes []DerivedClass
	// Abilities has the six abilities, in AllAbilities order.
	Abilities []AbilityScore
	// TotalLevel is the sum of all class levels.
	TotalLevel       int
	ProficiencyBonus int
	// SavingThrows has the six saves, in AllAbilities order.
	SavingThrows []SavingThrow
	// Skills has all 18 skills, sorted by NamePT.
	Skills               []Skill
	PassivePerception    int
	PassiveInvestigation int
	PassiveInsight       int
	// HitDieMinimum is the least hit points a hit die spent on a short rest gives back (the hitdie.minimum
	// modifier), 0 when nothing sets one.
	HitDieMinimum int
	// CarryCapacityLb is the carrying capacity in pounds: 15 times the Strength score, times the factor of
	// the size (rounded down), then the carry.capacity modifiers, 0 to MaxCarryCapacityLb.
	CarryCapacityLb int
	// DamageReductions are the flat reductions of weapon damage the features give, one per feature and kind.
	DamageReductions []DamageReduction `json:",omitempty"`
	Initiative       int
	// ArmorClass is the best AC with the worn armor and shield, and
	// ArmorClassDescription says in Portuguese how it was computed, such as
	// "Sem armadura" or "Armadura de couro + escudo".
	ArmorClass            int
	ArmorClassDescription string
	// ShieldIdle says the build carries a shield that adds nothing to ArmorClass
	// because a two-handed weapon is on the sheet.
	ShieldIdle bool
	// ItemModifiers lists, with their source, the magic bonuses of the gear (Build.ItemBonuses), then what the magic
	// items add, then the spell focus lines: the counting ones and the ones that add nothing now. The sheet's numbers
	// already include the counting ones.
	ItemModifiers []ItemModifier `json:",omitempty"`
	// Infusions has one entry per Build.Infusions record, in its order: what the sheet's infusion block reads.
	Infusions []InfusionStatus `json:",omitempty"`
	// InfusionHosts has one entry per feature of the character that holds infusions: the limit of live ones and how
	// many valid records use it.
	InfusionHosts []InfusionHostStatus `json:",omitempty"`
	// Gear lists (DeriveGear fills it; Derive leaves it empty, as it is the sheet's projection alone that reads it) the armor, the shield and the weapons the sheet lists, equipped or carried, by the catalog's
	// names, in the order armor, shield, weapons (see GearPiece).
	Gear []GearPiece
	// ArmorCategory is the worn armor's category: "none", "light", "medium" or
	// "heavy" (a shield is separate). Rage gives its benefits only without heavy armor.
	ArmorCategory string
	// ArmorUntrained says which worn piece the character is not proficient with.
	ArmorUntrained ArmorUntrained
	HitPointsMax   int
	// HitPointsFromEffects is HitPointsMax minus what the hit dice and the
	// Constitution modifier give (with the floor of one per level): what the
	// "hp.max" effects add. It is negative for an effect that subtracts and 0
	// for a creature or a beast form.
	HitPointsFromEffects int
	// HitDice has one entry per die size, largest first.
	HitDice     []HitDice
	SpeedWalkFt int
	// Size is the character's size: the race's, or the one the player picked among the
	// ones it offers ("Small", "Medium"...); empty without a race.
	Size string `json:",omitempty"`
	// The other speeds, in feet, 0 for none: a character has one only from a
	// table's speed.fly, speed.swim, speed.climb or speed.burrow modifier (no SRD
	// race has one); a creature (or a druid in Wild Shape) may fly, swim, climb or
	// burrow. Hover says a flying creature hovers.
	SpeedFlyFt, SpeedSwimFt, SpeedClimbFt, SpeedBurrowFt int
	Hover                                                bool
	// BreathesWater says a table's breathes_water effect applies.
	BreathesWater bool
	Senses        []Sense
	// NextLevelXP is the XP that reaches TotalLevel+1, or 0 at level 20.
	// The sheet compares it with the XP the player has to show "Pode subir
	// de nível" (RN-12).
	NextLevelXP int
	// Spellcasting has one entry per casting class, in Build order.
	Spellcasting []Spellcasting
	// SpellSlots are the slots per spell level, index 0 is the 1st level;
	// it always has 9 entries. Warlock pact slots are in PactMagic.
	SpellSlots []int
	// PactMagic is nil unless the build has warlock levels.
	PactMagic *PactMagic
	// Spells are the character's cantrips and spells (the Build's lists
	// plus the subclass's always-prepared spells), cantrips first, then by
	// level and NamePT.
	Spells []CharacterSpell
	// PreparedSpellsCounted is how many of the picked prepared spells count against the number the
	// classes prepare.
	PreparedSpellsCounted int `json:",omitempty"`
	// GrantedSpells are the spells the character's traits, feats and features grant
	// (granted_spell effects), by level and name; see GrantedSpell.
	GrantedSpells []GrantedSpell
	// Attacks are the carried weapons (Kind "weapon") and the cantrips
	// that deal damage (Kind "spell").
	Attacks []Attack
	// Resources are the use-limited features the character has, and Actions
	// the actions features grant (Second Wind is a bonus action that spends
	// the "second_wind" resource). StandardActions are the ones everyone
	// has (Attack, Dash...). All three feed package combat's TurnOptions.
	Resources       []Resource
	Actions         []Action
	StandardActions []Action
	// States are the temporary states the character's features define and may switch on
	// (state.go), with the ones that are on marked. Each has an action in Actions that
	// starts it and, while it is on, ends it.
	States []State `json:",omitempty"`
	// Hooks are the on_event effects of the character (the owner's alone), in the
	// order of its features; HooksFor picks the ones of an event (hooks.go).
	Hooks []EventHook `json:",omitempty"`
	// Maneuvers are the dice the character's table options add to a roll
	// (superiority_die effects), with the die's sides worked out for the level.
	Maneuvers []Maneuver
	// ExtraDamages are the damage the character's table features add to a weapon hit
	// once per turn (extra_damage effects), with the amount worked out.
	ExtraDamages []ExtraDamage
	// PowerAttacks are the trades of a penalty on the attack roll for flat damage that the character's table
	// features offer (power_attack effects).
	PowerAttacks []PowerAttack `json:",omitempty"`
	// SpellModifiers are the cast options the character's table features offer
	// (spell_modifier effects), worked out for the character.
	SpellModifiers []SpellModifier `json:",omitempty"`
	// UnactedAdvantage and SurprisedCritical are the keys of the features whose ambush effects
	// give advantage against a creature that has not had its turn yet, and make a hit on a surprised
	// creature a critical hit; empty for none.
	UnactedAdvantage, SurprisedCritical string `json:",omitempty"`
	// Rerolls are the reroll effects of the character, in the order of the effects (rolleffects.go).
	Rerolls []RerollRule `json:",omitempty"`
	// RollMinimums are the roll_minimum effects of the character, in the order of the effects (rolleffects.go).
	RollMinimums []RollMinimum `json:",omitempty"`
	// Auras are the aura effects that hold, one for each feature (effectaura.go).
	Auras []FeatureAura `json:",omitempty"`
	// Flags are the flags of the flag effects that hold, sorted and without repeats (effectflags.go).
	Flags []string `json:",omitempty"`
	// AttacksPerAction is how many attacks the Attack action makes: 1, or
	// the extra_attack effect's count (Extra Attack: 2 at level 5), or a
	// creature's Multiattack count.
	AttacksPerAction int
	// CriticalRange is the lowest natural d20 that is a critical hit with a
	// weapon attack: 20, or 19 with Improved Critical and 18 with Superior
	// Critical; the lowest of those and of the critical_range modifiers (15 at
	// the least).
	CriticalRange int
	// SpellCriticalRange is the same for a spell attack roll: 20, or the lowest of the critical_range
	// modifiers whose scope is spell or both (15 at the least). The SRD features never lower it.
	SpellCriticalRange int
	// BrutalCriticalDice is how many extra weapon damage dice a melee critical
	// hit rolls (the barbarian's Brutal Critical: 1, 2 or 3), 0 without it.
	BrutalCriticalDice int
	// SongOfRestSides is the die of the bard's Song of Rest (6, 8, 10 or 12), 0
	// without it: during a short rest, a creature that hears the song and spends
	// hit dice regains one extra die of this size (see SongOfRestFor).
	SongOfRestSides int
	// WildShape is what the character's Wild Shape allows, nil without it
	// (the most permissive of its wild_shape effects).
	WildShape *WildShapeRule
	// TableRecoveries are the ways the character takes expended spell slots back after a
	// rest, from its slot_recovery effects (the SRD's own Arcane Recovery is not one).
	TableRecoveries []TableSlotRecovery `json:",omitempty"`
	// SavageAttacks says the character has the half-orc's Savage Attacks: a critical
	// hit with a melee weapon attack rolls one more of the weapon's damage dice.
	SavageAttacks bool
	// ReliableTalent says the character has the rogue's Reliable Talent: on an
	// ability check that adds the proficiency bonus, a d20 of 9 or lower counts
	// as 10.
	ReliableTalent bool
	// TwoWeaponFighting says the character has the fighting style: the damage
	// of the bonus action attack keeps the ability modifier.
	TwoWeaponFighting bool
	// SpellAttackRangeMultiplier, SpellAttackIgnoresCover, RangedWeaponIgnoresCover and
	// RangedWeaponNoLongRangeDisadvantage are what the character's ranged_attack effects
	// add up to (a table feat; rangedattack.go). SpellAttackRangeMultiplier is the
	// largest range multiplier of a spell that needs an attack roll (2 or 3; 0 without
	// one, see SpellRangeFt); SpellAttackIgnoresCover says half and three-quarters cover
	// give no AC bonus against its ranged spell attacks, and RangedWeaponIgnoresCover
	// the same against its ranged weapon attacks (a thrown weapon at range too);
	// RangedWeaponNoLongRangeDisadvantage says those weapon attacks have no
	// disadvantage beyond the normal range. Total cover still blocks every attack.
	SpellAttackRangeMultiplier          int  `json:",omitempty"`
	SpellAttackIgnoresCover             bool `json:",omitempty"`
	RangedWeaponIgnoresCover            bool `json:",omitempty"`
	RangedWeaponNoLongRangeDisadvantage bool `json:",omitempty"`
	// SpellRanges is the range in feet that the `range.spell.<spell>` modifiers give a
	// spell of the character, by spell key (Eldritch Spear: Eldritch Blast, 300), before
	// any range multiplier. SpellReachFt reads it.
	SpellRanges map[string]int `json:"-"`
	// SaveActions are a creature's actions that ask for a saving throw
	// (a breath, a bite that knocks prone), with their DC. Empty for a
	// character.
	SaveActions []SaveAction
	// Features are the class, subclass, race and background features and
	// traits up to the character's level.
	Features []Feature
	// Languages are the languages the race grants, such as
	// {"language:common", "Comum"}. The ones the player chooses are free
	// text on the sheet.
	Languages     []NamedKey
	Proficiencies []Proficiency
	// Hints are situational bonuses the engine shows but does not apply
	// (ADR-0008: "vantagem se a fonte for mágica").
	Hints []Hint
	// BreathWeapon is the dragonborn's breath weapon once the dragon ancestry is
	// picked; nil for the others.
	BreathWeapon *BreathWeapon `json:",omitempty"`
	// Resistances are the damage types the character resists because of its race,
	// its trait choices (the dragonborn's ancestry, the tiefling's fire, the dwarf's poison)
	// and its active magic items, each damage type once.
	Resistances []ChoiceResistance `json:",omitempty"`
	// OpenChoices are the choices the sheet still lacks, each with how many
	// are missing: skills, cantrips, spells known and spells prepared. A
	// sheet with none is complete.
	OpenChoices []OpenChoice
	// Notices are what the sheet tells and does not ask the player to fix: an issue that is no problem of the sheet, such as
	// IssueShieldIdle. They are left out of Issues, so no validation, no level-up check and no list of pending problems sees
	// them; the sheet stores their identity and a changed table entry is told with them (AllIssues).
	Notices []Issue `json:",omitempty"`
	// Issues are problems found while deriving: unknown keys, unusual
	// choices, a broken formula. They never stop the sheet from opening.
	Issues []Issue
}

// DerivedClass is one of the character's classes, with names.
type DerivedClass struct {
	// ClassKey and NamePT name the class ("class:wizard", "Mago").
	ClassKey, NamePT string
	Level            int
	// SubclassNamePT is the SRD subclass's name or the custom subclass's
	// name as typed, or empty.
	SubclassNamePT string
}

// CharacterSpell is a spell on the sheet.
type CharacterSpell struct {
	Spell SpellEntry
	// Prepared says whether it can be cast today: every cantrip, every
	// spell of a class that knows its spells, the prepared list and the
	// subclass's always-prepared spells. A cantrip that only a grant gives
	// (the high elf's) is not prepared: the grant casts it.
	Prepared bool
	// FromBook says the spell is one of the two rituals of the warlock's Book of
	// Ancient Secrets: known, outside the numbers of the class and cast only as a
	// ritual, unless the warlock has the spell another way.
	FromBook bool `json:",omitempty"`
	// WarlockList says the spell is on the character's warlock list, the class's own or the patron's
	// expanded list. It is set only on a sheet with the Book of Ancient Secrets, which casts the
	// warlock spells the character knows as rituals.
	WarlockList bool `json:",omitempty"`
	// AlwaysPrepared says a subclass always prepares the spell at its class level, also when the
	// player picked it too: it does not count against the prepared limit.
	AlwaysPrepared bool `json:",omitempty"`
	// AlwaysPreparedSourcePT is the Portuguese name of that subclass, the first in the sheet's class
	// order when two give the spell.
	AlwaysPreparedSourcePT string `json:",omitempty"`
}

// NamedKey is a content key with its Portuguese name.
type NamedKey struct {
	Key, NamePT string
}

// AbilityScore is one ability on the sheet.
type AbilityScore struct {
	Ability Ability
	NamePT  string
	// Base is the Build's score. RaceBonus comes from the race and the
	// subrace, ManualBonus from Build.ExtraAbilityBonuses, and Bonus is
	// their sum.
	Base        int
	RaceBonus   int
	ManualBonus int
	Bonus       int
	// Score is Base + Bonus, the higher of OwnScore and ItemScore, and Modifier is
	// floor((Score - 10) / 2).
	Score    int
	Modifier int
	// OwnScore is the character's score without any item: Base, RaceBonus,
	// ManualBonus and the features that raise it. ItemScore is the score a worn item
	// gives, 0 when none does.
	OwnScore  int `json:"-"`
	ItemScore int `json:",omitempty"`
	// ceiling is the highest OwnScore an increase may reach: 20, or the limit of a
	// feature that raises the score.
	ceiling int
}

// ownAndCeiling is the character's own score of the ability, without what an item
// gives, and the highest an increase may take it: 20, or the limit of a feature
// that raises it (SRD 5.1, Ability Score Improvement).
func (s AbilityScore) ownAndCeiling() (own, ceiling int) {
	return s.OwnScore, max(s.ceiling, MaxNormalScore)
}

// itemLift is what a worn item's score lifts the ability over the character's own
// score: 0 with no item, or with one that is not higher.
func (s AbilityScore) itemLift() int {
	if s.ItemScore == 0 {
		return 0
	}
	return max(0, s.ItemScore-s.OwnScore)
}

// SavingThrow is one saving throw on the sheet.
type SavingThrow struct {
	Ability    Ability
	NamePT     string
	Proficient bool
	Bonus      int
}

// Skill is one skill on the sheet.
type Skill struct {
	Key, NamePT string
	Ability     Ability
	Proficiency ProficiencyLevel
	Bonus       int
	// UntilRest is the rest ("short_rest" or "long_rest") a proficiency the player picked for the day lasts
	// until; empty for a lasting one.
	UntilRest string `json:",omitempty"`
}

// DailyPick is the answer to a daily choice: the choice's id (an owner's key, "#" and the effect's number),
// the skill or tool picked and the rest that ends it.
type DailyPick struct{ ChoiceID, Key, Until, Signature string }

// DailyChoice is a daily choice of a skill or a tool the character has, picked or waiting. Options is empty
// when any is allowed.
type DailyChoice struct {
	ID, OwnerNamePT, Kind, UntilRest string
	// Signature is what the choice is (its kind, duration and options): a pick made for another one does not fit.
	Signature string
	Options   []string
	Picked    string
}

// HitDice is a pool of hit dice of one size: Count d Die.
type HitDice struct {
	Die   int
	Count int
}

// Sense is a special sense, such as darkvision.
type Sense struct {
	// Key is "darkvision", "blindsight", "tremorsense", "truesight" or "devils-sight".
	Key, NamePT string
	RangeFt     int
	// Source is the key of what grants it, such as "trait:darkvision".
	Source string
	// NeedsHearing marks a blindsight that a deafened creature loses (Echolocation, Blind Senses).
	NeedsHearing bool `json:",omitempty"`
}

// Spellcasting is what one casting class gives.
type Spellcasting struct {
	// Class is the class key, and ClassNamePT its Portuguese name.
	Class       string
	ClassNamePT string
	Ability     Ability
	SaveDC      int
	AttackBonus int
	// CantripsKnown is the class table's number of cantrips.
	CantripsKnown int
	// PreparesSpells tells which of the next two numbers applies:
	// PreparedMax for classes that prepare, SpellsKnownMax for the others.
	PreparesSpells bool
	PreparedMax    int
	SpellsKnownMax int
	// Spellbook is true for a class that keeps a spellbook (Wizard): the sheet's spells
	// that are not prepared are in the book.
	Spellbook bool
	// MaxSpellLevel is the highest spell level this class alone could cast
	// (0 when it only knows cantrips).
	MaxSpellLevel int
	// Ritual says whether the class casts rituals.
	Ritual bool
	// SpellList is the class whose spell list this caster reads: the class
	// itself, or the class a third caster's subclass casts from (a table
	// subclass of the Fighter that casts from the wizard's list says
	// "class:wizard"). A spell is on it when the spell's classes (SpellEntry.Classes)
	// name SpellList; combat picks the caster of a spell with it, not with Class.
	SpellList string
}

// PactMagic is the warlock's pact slots, apart from the other slots.
type PactMagic struct {
	SlotLevel int
	Slots     int
}

// WeaponMark says a carried weapon is silvered, adamantine or magical (the sheet's
// full.weapon_marks). A valid mark names a weapon of Build.Weapons and sets at least
// one of the three.
type WeaponMark struct {
	Weapon                        string
	Silvered, Adamantine, Magical bool
}

// ItemBonus is the magic bonus of one piece of the sheet's gear (Build.ItemBonuses). Key
// is the armor, ShieldKey or a weapon of Build.Weapons; Bonus is 1 to 3. A piece that
// RequiresAttunement adds its bonus only when it is Attuned.
type ItemBonus struct {
	Key                string
	Bonus              int
	RequiresAttunement bool
	Attuned            bool
	// ItemKey is the catalog item (an `item:*` key that is no family) the piece is, or "". With it, RequiresAttunement
	// comes from the catalog.
	ItemKey string
}

// SheetMagicItem is a catalog magic item the sheet holds (Build.MagicItems): Key is an `item:*` key that is
// not a family, ID is the entry's id on the sheet and Attuned says the character is attuned to it.
type SheetMagicItem struct {
	Key     string
	Attuned bool
	ID      string
}

// ItemModifier is one line of Derived.ItemModifiers: what a magic piece or a magic item adds to one number
// of the sheet, and where it comes from. Target is "ac", "attack:<weapon key>",
// "damage:<weapon key>", "save.all", "initiative", "skill.all" (the same number on every skill) or "spell_attack"
// (SpellAttackTarget, a spell focus).
// One that adds nothing now is listed with Counts false and the reason in ReasonPT.
type ItemModifier struct {
	Target       string
	Value        int
	SourceKey    string
	SourceNamePT string
	Counts       bool
	ReasonPT     string
	// InfusionNamePT and InfusionID name the infusion record the line comes from; both are empty when the line
	// comes from the piece itself.
	InfusionNamePT string `json:",omitempty"`
	InfusionID     string `json:",omitempty"`
}

// Grip says how a versatile weapon is held, from the gear on the sheet.
type Grip string

// The grips of a versatile weapon. A line of any other weapon has no grip.
const (
	GripNone           Grip = ""
	GripOneHandShield  Grip = "one_hand_shield"  // a shield is equipped
	GripOneHandWeapon  Grip = "one_hand_weapon"  // another weapon is equipped
	GripOneHandDueling Grip = "one_hand_dueling" // nothing else is in hand, and the Dueling style keeps it in one
	GripTwoHands       Grip = "two_hands"        // nothing else is in hand, and no style asks for one hand
)

// InBothHands says the weapon is wielded with two hands: a two-handed weapon, or a versatile one held
// in both hands. Great Weapon Fighting rerolls the damage of such a melee weapon.
func (a Attack) InBothHands() bool {
	return a.TwoHanded || a.Grip == GripTwoHands
}

// DamageBonus is a fixed damage of a type other than the attack line's, which a table feature (Key, named NamePT)
// adds to each hit of it. A critical hit does not double it.
type DamageBonus struct {
	Key, NamePT, DamageType, DamageTypeNamePT string
	Amount                                    int
}

// Attack is one line of the sheet's attacks: a weapon or an attack cantrip.
type Attack struct {
	// Grip is how a versatile weapon is held; the attack rolls the dice of its grip.
	Grip Grip
	// Key is the weapon or spell key; Name is the SRD's English name and
	// NamePT ours.
	Key, Name, NamePT string
	// Kind is "weapon" or "spell".
	Kind    string
	Ability Ability
	// AttackBonus is added to the d20. For a spell that asks for a saving
	// throw instead, it is 0 and SaveDC and SaveAbility are set.
	AttackBonus int
	SaveDC      int
	SaveAbility Ability
	// Damage is dice plus modifier, such as "1d8+3", and DamageType a key
	// such as "damage-type:slashing". VersatileDamage is the two-handed
	// damage of a versatile weapon.
	Damage           string
	DamageType       string
	DamageTypeNamePT string
	VersatileDamage  string
	// DamageNotePT says the damage includes a bonus that holds only under a
	// condition the sheet cannot check (Dueling: no other weapon in hand), with
	// the condition; empty otherwise.
	DamageNotePT string
	// DamageDice and VersatileDice are Damage and VersatileDamage as
	// numbers, for the combat functions. Both are zero when the weapon has
	// no damage dice.
	DamageDice    DiceFormula
	VersatileDice DiceFormula
	Proficient    bool
	// RangeFt is the reach or normal range, LongRangeFt the long range.
	RangeFt     int
	LongRangeFt int
	// ReachFt is the melee reach a weapon rule or a pseudo-weapon gives the line (RangeFt is at
	// least this, and an attack on the actor's own turn reaches that far); 0 when the line has the
	// usual 5 ft. The rules that count 5 ft (an opportunity attack, a hostile creature next to a
	// ranged attacker) keep counting it.
	ReachFt int `json:",omitempty"`
	// Melee is true for a weapon the SRD lists as a melee weapon, thrown or not
	// (a dagger, a spear, a handaxe), and false for a ranged weapon and a spell:
	// an opportunity attack needs a melee weapon.
	Melee bool
	// Thrown is true for a weapon with the Arremesso (thrown) property, melee or ranged: its RangeFt and LongRangeFt are then
	// the throwing range. A weapon of ammunition has the same two numbers and is not thrown.
	Thrown bool `json:",omitempty"`
	// Beams is how many attack rolls the attack makes in one action, each with
	// its own damage roll: 4 for Eldritch Blast at character level 17. It is 1
	// for every other attack, and 0 for a weapon.
	Beams int
	// SpellDice is the plain dice a cantrip rolls at the character's level ("3d8"),
	// without the damage modifier; empty for a weapon and for a creature's attack.
	SpellDice string
	// DamageBonuses are the fixed damages of other types a cantrip's hit also deals; the one of the line's own
	// type is in Damage and DamageDice.
	DamageBonuses []DamageBonus `json:",omitempty"`
	// Light is a melee weapon with the light property: the only kind of
	// Two-Weapon Fighting (the attack and the bonus action attack).
	Light bool
	// Finesse and TwoHanded are the weapon properties of the same names: Sneak
	// Attack takes a finesse or a ranged weapon, and Great Weapon Fighting a melee
	// one in both hands (InBothHands). False for a spell and a creature's attack.
	Finesse, TwoHanded bool
	// Properties are the weapon's property keys ("weapon-property:heavy"), for the effects that choose
	// weapons by them (power_attack). A pseudo-weapon line, a natural attack, the unarmed strike and a
	// spell have none.
	Properties []string `json:",omitempty"`
	// Carried says the line is a weapon the sheet carries (not an unarmed strike, a natural weapon, a
	// pseudo-weapon, an improvised line or a spell), and Mundane that no magic is on it yet: a mark, a bonus,
	// an infusion or a rule. A spell cast on a weapon reads both.
	Carried bool `json:"-"`
	Mundane bool `json:"-"`
	// MartialArts says the Martial Arts bonus action unarmed strike goes with
	// this attack: the unarmed strike, and a monk weapon, while the monk wears
	// no armor and no shield.
	MartialArts bool
	// AbilityMod is the ability modifier inside Damage, which the bonus action
	// attack of Two-Weapon Fighting leaves out when it is positive.
	AbilityMod int
	// Magical says the attack's damage is magical, for the resistances and
	// immunities to nonmagical attacks: true for a spell, and for a creature's
	// weapon attack when its stat block has the trait "Magic Weapons", "Angelic Weapons" or "Hellish Weapons"; for a weapon of
	// a character, when the sheet's mark or a weapon_rule says so (weaponMarks), and for
	// the unarmed strike, when a weapon_rule says so or it has Ki-Empowered Strikes.
	Magical bool `json:",omitempty"`
	// MagicBonus is the part of AttackBonus and of the damage modifier that is the weapon's counting magic bonus
	// (0 to MaxItemBonus), the value of its "attack:<key>" and "damage:<key>" item modifiers; 0 when none counts and for
	// every line that is not a character's weapon.
	MagicBonus int `json:",omitempty"`
	// Silvered and Adamantine say the attack's weapon is of that material, for the
	// resistances and immunities to nonmagical attacks that exempt it. A character's
	// weapon has them from the sheet's mark or a weapon_rule (weaponMarks), and the unarmed
	// strike from a weapon_rule; a creature's attack has neither.
	Silvered   bool `json:",omitempty"`
	Adamantine bool `json:",omitempty"`
	// AmmunitionKey is the key of the ammunition a character's ranged weapon fires ("equipment:arrow"); empty for
	// every other line. The combat spends a piece of it for each attack roll made with the line.
	AmmunitionKey string `json:",omitempty"`
	// InfusionNamePT is the Portuguese name of the valid infusion on the weapon, or "".
	InfusionNamePT string `json:",omitempty"`
	// Improvised says the line is the melee use of a weapon that is not made for it (a bow used as a club), keyed
	// "<weapon key>:melee": 1d4 plus Strength with no proficiency. It spends no ammunition.
	Improvised bool `json:",omitempty"`
	// Notes is the rest of a creature's action, as the SRD wrote it (in
	// English): the damage parts after the first, a saving throw, a rider.
	// The engine rolls the to-hit and the first damage part; the master reads
	// the rest here. Empty for a character's weapon or cantrip.
	Notes string
}

// SaveAction is a creature's action that asks for a saving throw: a dragon's
// breath, or the Strength save of a wolf's bite.
type SaveAction struct {
	// Key is "<creature key>#<action>", such as "monster:wolf#bite", the
	// same key as the Attack of an action that also attacks.
	Key, Name string
	Ability   Ability
	DC        int
	// OnSuccess is "none", "half" or "other".
	OnSuccess string
	// Usage is the SRD's limit ("Recharge 5-6", "3/day"), or "".
	Usage string
	// Text is the SRD's text of the action, in English.
	Text string
}

// Feature is a class, subclass, race, subrace or background feature or
// trait that the character has.
type Feature struct {
	// Key is the feature or trait key, such as "feature:arcane-recovery"
	// or "trait:darkvision".
	Key, Name, NamePT string
	// Source is the key that grants it (a class, subclass, race, subrace
	// or background), and Level the class level at which it comes (0 for
	// race and background traits). SourcePT says it in Portuguese, such as
	// "Mago 1" or "Gnomo".
	Source   string
	Level    int
	SourcePT string
	// Description is the SRD text, in English (ADR-0008); for a table feature, the table's own
	// Portuguese.
	Description []string
	// DescriptionPT is our Portuguese translation of Description (effects/features_pt.json and
	// its siblings), one paragraph per English one; for a table feature it is the same text.
	// Empty while DescriptionPTMissing. DescriptionPTOnly says the text exists only in
	// Portuguese (a table feature): there is no English to offer.
	DescriptionPT                           []string `json:"-"`
	DescriptionPTMissing, DescriptionPTOnly bool     `json:"-"`
	// SummaryPT is the rule in one line, in Portuguese, for an option the player
	// picked (a fighting style, an invocation); empty for the others.
	SummaryPT string `json:",omitempty"`
	// OptionOfPT is, for an option the character picked, the Portuguese name of the feature, trait or feat that
	// offers it ("Truques de lâmina"); empty for the other features.
	OptionOfPT string `json:"-"`
	// OptionOfKey is the key of that feature, trait or feat: two of them can have one name (the Fighter's and the
	// Paladin's "Estilo de Luta"); empty for the other features.
	OptionOfKey string `json:"-"`
}

// Proficiency is an armor, weapon or tool proficiency.
type Proficiency struct {
	// Kind is "armor", "weapon", "tool" or "other".
	Kind        string
	Key, NamePT string
}

// Hint is a situational bonus or roll mode: the sheet shows it, and the
// master or the action decides when it applies.
type Hint struct {
	// Source is the feature or trait key that gives it.
	Source string
	// Target is what it affects, such as "save.int" or "skill:history".
	// When a hint covers several targets (Gnome Cunning: INT, WIS and CHA
	// saves), Target is the first and Targets lists them all.
	Target  string
	Targets []string
	// Mode is "advantage", "disadvantage", "bonus" or "note"; Value is set
	// for "bonus" (the total, such as History +8 for Artificer's Lore).
	Mode  string
	Value int
	// Tags are the conditions, such as "against:magic".
	Tags []string
	// AgainstCondition is, for a roll mode on saving throws, the condition key the
	// saves are against ("condition:frightened"); empty for the others.
	AgainstCondition string `json:",omitempty"`
	// TextPT is a ready-to-show sentence in Portuguese.
	TextPT string
}

// The kinds of OpenChoice.
const (
	OpenChoiceSkills         = "skills"
	OpenChoiceCantrips       = "cantrips"
	OpenChoiceSpellsKnown    = "spells_known"
	OpenChoiceSpellsPrepared = "spells_prepared"
	// OpenChoiceExpertise is a skill still to double (the rogue's and the bard's Expertise), OpenChoiceTools a tool
	// proficiency a trait lets the player pick and the sheet does not list, OpenChoiceLanguages a language the race, a
	// trait or the background lets the player pick and the sheet does not list.
	OpenChoiceExpertise = "expertise"
	OpenChoiceTools     = "tools"
	OpenChoiceLanguages = "languages"
	// OpenChoiceAbilityIncrease is an Ability Score Improvement still owed; Missing is in points.
	OpenChoiceAbilityIncrease = "ability_score_improvement"
)

// OpenChoice is a choice the character's class gives and the sheet has not
// made yet.
type OpenChoice struct {
	// Kind is one of the OpenChoice constants.
	Kind string
	// Missing is how many picks are left, at least 1.
	Missing int
}

// Issue is a problem Derive found. Code is stable (see the Issue* codes),
// Field points at the sheet field when it applies, as a path with the
// CharacterSheet proto's field names ("full.classes[0].subclass_key"), and
// Message is Portuguese text for the sheet.
//
// Keys are the table's content keys (RN-23, "...@mesa") the issue depends on:
// the entry at Field, and the entries whose numbers the problem is about (the
// classes for a skill count, the race for a bonus to place). The server blames a
// change of a table entry only for the issues that list its key.
type Issue struct {
	Code    string
	Field   string
	Message string
	Keys    []string `json:",omitempty"`
	// ChangeMessage is the sentence for "A classe mudou" (RN-23): the same problem
	// as a change of the table's entry reads, without the entry's name ("agora dá 2
	// perícias no nível 1; esta ficha tem 3."; see ChangeSubject). Only an issue tied to a table entry
	// (Keys) has one, and only for the common changes of a class: the skill count,
	// the cantrips, the known and the prepared spells, the level of the subclass,
	// the multiclass prerequisite and an option that is no longer offered. The
	// others tell it with Message.
	ChangeMessage string `json:",omitempty"`
	// ChangeSubject is the class or subclass key ChangeMessage is about ("agora dá
	// 2 perícias..." is what that entry gives). The sentence names it only when it
	// is the entry that changed; for any other it is told without a name. Empty
	// when ChangeMessage is not about one entry.
	ChangeSubject string `json:",omitempty"`
	// Lost is what a lost feat or option asks and the character lacks (IssueFeatPrerequisite,
	// IssueOptionPrerequisite): the sentence a reader gets is Lost.SentencePT, with the character's
	// name and, for the master, the hidden conditions named. Message is that sentence for nobody in
	// particular, with no hidden name; the sheet stores neither (known issues hold the issue's ID). Never
	// in JSON: it may name a hidden entry.
	Lost *LostPrerequisite `json:"-"`
	// Named is the sentence the master reads in place of Message when Message names nobody: an issue about an entry the
	// players may not read tells them a sentence without it. Empty when Message is for every reader. Never in JSON.
	Named string `json:"-"`
	// Idle is what a notice of the code IssueShieldIdle says: the weapon that takes both hands and the armor class with and
	// without the shield. Only on a notice (Derived.Notices). Never in JSON.
	Idle *ShieldIdle `json:"-"`
	// past is how far a count of options or of spells known is past its number, on the issue that says so: checkNewIssues
	// reads it. Never in JSON.
	past countPast
}

// countPast is how many entries a list holds past its number; of names the pool of options, where one field holds
// several counts.
type countPast struct {
	of string
	n  int
}

// Issue codes.
const (
	// IssueUnknownKey: a key in the Build is not in the content (for
	// example, a newer snapshot removed it).
	IssueUnknownKey = "unknown_key"
	// IssueSkillCount: more or fewer chosen skills than the class allows.
	IssueSkillCount = "skill_count"
	// IssueExpertise: expertise in a skill without proficiency, or more
	// expertise than the features give.
	IssueExpertise = "expertise"
	// IssueChoiceCount: more options picked for a feature than it allows
	// (two fighting styles at Fighter 1), or the same option picked twice.
	IssueChoiceCount = "choice_count"
	// IssueSpellNotOnList: a spell that is not on any of the build's class
	// lists.
	IssueSpellNotOnList = "spell_not_on_list"
	// IssueSpellCount: more cantrips, known or prepared spells than the
	// class allows.
	IssueSpellCount = "spell_count"
	// IssueSpellLevel: a spell above the highest level the build can cast.
	IssueSpellLevel = "spell_level"
	// IssueSubclassLevel: a subclass chosen before the class level that
	// grants it.
	IssueSubclassLevel = "subclass_level"
	// IssueMulticlass: a multiclass prerequisite is not met.
	IssueMulticlass = "multiclass_prerequisite"
	// IssueHitPointRolls: fewer or more hit point rolls than levels.
	IssueHitPointRolls = "hit_point_rolls"
	// IssueFeatPrerequisite: a feat the character took whose prerequisite it no longer
	// meets; the feat does not apply until it does again (SRD 5.1, Feats).
	IssueFeatPrerequisite = "feat_prerequisite"
	// IssueOptionPrerequisite: an option the character picked whose prerequisite it no longer meets (a class
	// level, a Pact Boon, a spell or other options); the pick stays on the sheet.
	IssueOptionPrerequisite = "option_prerequisite"
	// IssuePickFit: a skill, an expertise or a tool pick that no list the character chooses from takes, though the
	// count is right. Only the master reads it, and it blocks nothing: the picks count and give what they give.
	IssuePickFit = "pick_fit"
	// IssueArmorProficiency: armor or a shield without the proficiency.
	IssueArmorProficiency = "armor_proficiency"
	// IssueScoreAbove20: the character's own score above 20, or above the limit of a
	// feature that raises it. An item's score is not the character's own.
	IssueScoreAbove20 = "score_above_20"
	// IssueFormula: an effect's formula failed at run time and was
	// skipped.
	IssueFormula = "formula"
	// IssueMissing: something the sheet needs is missing (no race, no
	// class).
	IssueMissing = "missing"
	// IssueLevel: the total level is above 20; Derive computes level 20.
	IssueLevel = "level"
	// IssueRaceBonus: a table race lets the player place ability bonuses of
	// their choice (Catalog's RaceEntry.ChoiceBonuses) and the sheet's manual
	// bonuses do not cover them.
	IssueRaceBonus = "race_bonus"
	// IssueRaceSize: the sheet picks a size the race does not offer.
	IssueRaceSize = "race_size"
)

// WildShapeRule is what a character's wild_shape effects add up to: the challenge rating
// limit ("1/4", "2"; NoFly and NoSwim leave out the beasts with those speeds), the uses of
// the Wild Shape resource one change of form costs and whether the beast's attacks count
// as magical.
type WildShapeRule struct {
	MaxCR         string
	NoFly, NoSwim bool
	Cost          int
	Magical       bool
}
