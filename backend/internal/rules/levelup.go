package rules

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/PuraFome/meuRPG/backend/internal/rules/srd51"
)

// The guided level-up (MR-040, RN-01, RN-12). Until the full level-up
// exists, a character that can level up may change its locked sheet, but
// only to add what the next level of one of its classes gives. Three pure
// functions say what that is:
//
//   - LevelUpOptions: what the next level of a class gives, for the screens;
//   - ApplyLevelUp: the Build that the player's choices make;
//   - CheckLevelUp: refuses every difference between the two Builds that the
//     level does not allow.
//
// Like the rest of the package they use no database, clock or randomness:
// the hit die is rolled elsewhere and passed in.

// Reasons of a LevelUpError. They are stable codes: the app maps each one to
// its own Portuguese copy, so nobody parses Message.
const (
	// LevelUpReasonClass: not exactly one class of the character, one level up,
	// or one new class at its first level, last in the list (multiclassing).
	LevelUpReasonClass = "class"
	// LevelUpReasonMulticlassPrerequisite: the new class asks for an ability the
	// character does not have at 13 (SRD 5.1, "Multiclassing", "Prerequisites").
	// ClassKey is the new class, and Ability, Minimum and Have the missing score.
	LevelUpReasonMulticlassPrerequisite = "multiclass_prerequisite"
	// LevelUpReasonMulticlassPrerequisiteCurrent: a class the character already has
	// asks for an ability the character does not have at 13, which closes every new
	// class to it. ClassKey is the class the character has.
	LevelUpReasonMulticlassPrerequisiteCurrent = "multiclass_prerequisite_current"
	// LevelUpReasonProficiencyChoice: not exactly the skill the new class's
	// multiclass proficiencies let the player choose, or one that is not on the
	// class's list or that the character already has.
	LevelUpReasonProficiencyChoice = "proficiency_choice"
	// LevelUpReasonInstrumentChoice: not exactly the musical instrument the bard's
	// multiclass proficiencies let the player choose, or one the character already
	// has.
	LevelUpReasonInstrumentChoice = "instrument_choice"
	// LevelUpReasonMaxLevel: the character is already level 20.
	LevelUpReasonMaxLevel = "max_level"
	// LevelUpReasonLocked: a field the level does not change (name, race, base
	// scores, equipment...) is different. Field says which.
	LevelUpReasonLocked = "locked_field"
	// LevelUpReasonAbilityNotDue: an ability increase at a level that has none.
	LevelUpReasonAbilityNotDue = "ability_not_due"
	// LevelUpReasonAbilityShape: the increase is not +2 in one ability or +1 in two.
	LevelUpReasonAbilityShape = "ability_shape"
	// LevelUpReasonAbilityAbove20: the increase takes an ability above its ceiling (20, or a
	// feature's limit).
	LevelUpReasonAbilityAbove20 = "ability_above_20"
	// LevelUpReasonFeat: a feat at a level that has no Ability Score Improvement, a
	// feat removed or more than one, or a feat the content does not have.
	LevelUpReasonFeat = "feat"
	// LevelUpReasonFeatPrerequisite: the character does not meet the feat's
	// prerequisite.
	LevelUpReasonFeatPrerequisite = "feat_prerequisite"
	// LevelUpReasonHitPoints: the new hit points entry is missing, outside 1 to
	// the hit die, or the earlier levels changed.
	LevelUpReasonHitPoints = "hit_points"
	// LevelUpReasonSubclass: a subclass that is not due, or is due and is missing.
	LevelUpReasonSubclass = "subclass"
	// LevelUpReasonCantrips: not exactly the new cantrips the level gives, or one
	// was removed.
	LevelUpReasonCantrips = "cantrips"
	// LevelUpReasonSpells: not exactly the new known (or spellbook) spells the
	// level gives, or one was removed.
	LevelUpReasonSpells = "spells"
	// LevelUpReasonPrepared: a prepared spell was removed, or one was added by a
	// class that does not prepare.
	LevelUpReasonPrepared = "prepared"
	// LevelUpReasonFeatureChoice: not exactly the options the new features offer.
	LevelUpReasonFeatureChoice = "feature_choice"
	// LevelUpReasonLateChoice: a choice an earlier level left open (a fighting
	// style the sheet never picked) is still open.
	LevelUpReasonLateChoice = "late_choice"
	// LevelUpReasonSkills: not exactly the skills the new level lets the player
	// choose.
	LevelUpReasonSkills = "skills"
	// LevelUpReasonExpertise: not exactly the expertise the new level gives.
	LevelUpReasonExpertise = "expertise"
	// LevelUpReasonSheetIssue: the new sheet has a problem the old one did not
	// (a spell off the class list or above the circle, too many prepared
	// spells...). Code is the Issue code and Field the Issue's field.
	LevelUpReasonSheetIssue = "sheet_issue"
)

// LevelUpError is what ApplyLevelUp, LevelUpOptions and CheckLevelUp return
// for something the level does not allow. Field names the sheet field with
// the CharacterSheet proto's field names ("full.base_scores.strength"), and
// Reason is one of the LevelUpReason* codes.
type LevelUpError struct {
	Field  string
	Reason string
	// Code is the Issue code for LevelUpReasonSheetIssue, and ChoiceProblemPrerequisite for a
	// LevelUpReasonFeatureChoice whose pick does not meet its prerequisite.
	Code string
	// Message is English text for logs and tests, never for the app.
	Message string
	// ClassKey, Ability, Minimum and Have say which multiclass prerequisite is not
	// met (the two LevelUpReasonMulticlassPrerequisite reasons). Have is the
	// character's final score, Minimum the score the class asks for.
	ClassKey string
	Ability  Ability
	Minimum  int
	Have     int
}

func (e *LevelUpError) Error() string {
	return e.Field + ": " + e.Reason + ": " + e.Message
}

func refuse(field, reason, format string, args ...any) *LevelUpError {
	return &LevelUpError{Field: field, Reason: reason, Message: fmt.Sprintf(format, args...)}
}

// LevelUpCodeNegativeBonus is the Code of the refusal of an increase on an ability with a
// negative manual bonus.
const LevelUpCodeNegativeBonus = "negative_bonus"

// BlockedAbility is an ability a level-up's increase cannot raise, and why.
type BlockedAbility struct {
	Ability  Ability
	ReasonPT string
}

// LevelUpOffer is what one class's next level gives, in data the screens
// can draw. Everything the player chooses is in the "to choose" part; the
// rest is automatic and only shown.
type LevelUpOffer struct {
	// Class is the class key and ClassNamePT its name. FromLevel and ToLevel
	// are its levels, and TotalFrom and TotalTo the character's.
	Class       string
	ClassNamePT string
	FromLevel   int
	ToLevel     int
	TotalFrom   int
	TotalTo     int
	// NewClass says the character does not have the class yet: the level is its
	// first (FromLevel 0), and Multiclass says what taking it as a later class
	// gives and asks for.
	NewClass   bool
	Multiclass *MulticlassOffer

	// HitDie is the class's die (8 for a d8) and HitPointAverage the fixed
	// gain: half the die plus one, before the Constitution modifier.
	HitDie          int
	HitPointAverage int

	// To choose.

	// AbilityScoreImprovement says this level has one: +2 in one ability or
	// +1 in two, none above 20 or a feature's higher limit. When the table plays with feats (an optional
	// rule), the player may take a feat from Feats in its place.
	AbilityScoreImprovement bool
	// BlockedAbilities are the abilities that take no point of this level's increase, each
	// with why (a negative manual bonus); empty at a level without one.
	BlockedAbilities []BlockedAbility `json:",omitempty"`
	// Feats are the feats of the content with whether the character qualifies at
	// the new level, at a level with an Ability Score Improvement; empty at the
	// others. The server leaves them out when the table does not use feats.
	Feats []FeatOption
	// SubclassDue says the class picks its subclass now, from Subclasses.
	SubclassDue bool
	Subclasses  []LevelUpSubclass
	// Cantrips is how many new cantrips to add, from the class's list.
	Cantrips int
	// Spells is how many new spells to add: to the spellbook (wizard) or to
	// the spells known (bard, ranger, sorcerer, warlock). SpellsKind says
	// which (PreparationSpellbook or PreparationKnown), "" for none.
	Spells     int
	SpellsKind string
	// SpellList is the class key whose list the new spells come from, and
	// MaxSpellLevel the highest circle they may have. Both are empty/zero
	// when the class casts nothing at the new level.
	SpellList     string
	MaxSpellLevel int
	// AnyClassSpells is how many of Spells may come from any class's list, not
	// only SpellList's: the Bard's Magical Secrets (levels 10, 14 and 18).
	// They must still be of a circle the class can cast.
	AnyClassSpells int
	// Prepares says the class prepares spells. PreparedMax is the maximum
	// now, and PreparedMaxAfter the one with the new level and the
	// abilities as they are; an ability increase can raise it, so the
	// screens ask PreviewLevelUp for the final number.
	Prepares         bool
	PreparedMax      int
	PreparedMaxAfter int
	// FeatureChoices are the options the features of the new level offer
	// (a fighting style, a metamagic), for the class's own features and,
	// when the subclass is already chosen, the subclass's.
	FeatureChoices []LevelUpFeatureChoice
	// SkillChoices and ExpertiseChoices are how many new skills and
	// expertise the new level lets the player pick (the Bard's Lore
	// college, the Rogue's Expertise).
	SkillChoices     int
	ExpertiseChoices int
	// SkillSources are the lists the new skills come from: the sources of the sheet after the level that the sheet before did
	// not have (levelSkillSources).
	SkillSources []LevelSkillSource
	// SkillsAllowed and ExpertiseAllowed are the skills and the expertise a new pick may be on in the sheet after the level
	// (for a multiclass, with the new class), without the subclass the level is due to pick: LevelPickKeys.
	SkillsAllowed, ExpertiseAllowed []string
	// LateChoices are the choices an earlier level left open (a sheet written
	// before they were asked, or saved with one skipped): the level up asks for
	// them first and refuses without them. NewChoices are the new level's choices
	// that are not feature options (a favored enemy, a terrain, a Mystic Arcanum),
	// which FeatureChoices does not carry.
	LateChoices []ChoiceGroup
	NewChoices  []ChoiceGroup
	// CanSwapInvocation says the class is the Warlock's and the sheet has an
	// invocation to swap: one may be replaced at each level (SRD 5.1, Warlock,
	// Eldritch Invocations).
	CanSwapInvocation bool
	// InvocationSwap is that swap: the invocations the sheet has, the ones it may take at the new level and the
	// ones it cannot, with why. Zero where there is nothing to give up.
	InvocationSwap SwapGroup
	// invocationSwapWithoutPickSwaps is InvocationSwap at a table that does not play with the swap rule, where the
	// rule's swap of the Pact Boon changes it; nil where it does not (WithoutPickSwaps).
	invocationSwapWithoutPickSwaps *SwapGroup
	// KnownSpellSwap is the swap of one known spell, at each level of a class that knows its spells: the spells of the
	// class the sheet may give up and the ones it may take. Zero where there is no such swap.
	KnownSpellSwap SwapGroup
	// ExpandedSpells are the spells the patron's expanded list adds to the class's list, of a level the class casts at
	// the new level and not known yet.
	ExpandedSpells []string
	// PickSwaps are the groups of picks the level may swap one in, at a level with an
	// Ability Score Improvement. The rules always list them; the server leaves them out
	// unless the table plays with the swap rule.
	PickSwaps []SwapGroup
	// FeatureSwaps are the groups of picks of a table feature's options the level may swap one in: one group for
	// each class or subclass feature that allows a swap at this class level (FeatureSwapLevels), with the feature's
	// key as the group. They are listed at any level, whatever the table's swap rule.
	FeatureSwaps []SwapGroup

	// Automatic.

	// ProficiencyBonusBefore and After; SlotsBefore and After are the
	// spell slots per circle (index 0 is the 1st circle); PactBefore and
	// After are the warlock's pact slots, nil for none.
	ProficiencyBonusBefore int
	ProficiencyBonusAfter  int
	SlotsBefore            [9]int
	SlotsAfter             [9]int
	PactBefore             *PactMagic
	PactAfter              *PactMagic
	// NewFeatures are the class features the level gives by name.
	NewFeatures []NamedKey
	// MasterAdds are the features of the level whose choice the guided level-up
	// does not cover, which the master adds in the sheet editor. It is empty
	// today (see masterAdds): the level-up asks for them all.
	MasterAdds []NamedKey
}

// LevelUpSubclass is a subclass the player may pick, with the options its
// features at the new level offer.
type LevelUpSubclass struct {
	Key, NamePT    string
	FeatureChoices []LevelUpFeatureChoice
	// What this subclass adds to the level's counts: cantrips (the Land
	// Druid's bonus cantrip), skills (the College of Lore's three) and
	// expertise. The top-level counts of the offer leave them out until the
	// subclass is chosen.
	Cantrips, SkillChoices, ExpertiseChoices int
	// SkillSources are the lists the subclass's skills come from: those of the sheet after the level with the subclass that
	// the level without it lacks.
	SkillSources []LevelSkillSource
	// SkillsAllowed and ExpertiseAllowed are as LevelUpOffer's, for the sheet after the level with the subclass.
	SkillsAllowed, ExpertiseAllowed []string
	// Spells is how many spells a third caster's subclass adds (known ones, with
	// SpellsKind PreparationKnown); the table's subclass that casts is the only one.
	Spells     int
	SpellsKind string
	// SpellList is the class whose list those spells come from, and
	// MaxSpellLevel the highest circle they may have (zero values for a subclass
	// that does not cast).
	SpellList     string
	MaxSpellLevel int
	// Prepares says a third caster's subclass prepares its spells, and
	// PreparedMaxAfter is how many it may prepare at the new level once chosen.
	Prepares         bool
	PreparedMaxAfter int
	// Archived says the table retired this subclass (see RaceEntry.Archived):
	// the screen does not offer it as a new choice.
	Archived bool
	// Off says the master switched this subclass off for the players (RN-23): its own
	// switch. The offer is for a character that has the class, so an off class does
	// not hide it.
	Off bool
	// ExpandedSpells are as LevelUpOffer's, with this subclass as the patron, but with the ones the sheet knows too: the
	// class is often new, so what is known came from another one.
	ExpandedSpells []string
}

// LevelUpFeatureChoice is "choose Choose of Options" for a feature gained
// at the new level. Subclass is the key of the subclass the feature belongs
// to, or empty for a class feature.
type LevelUpFeatureChoice struct {
	Feature  NamedKey
	Subclass string
	Choose   int
	Options  []NamedKey
	// Blocked are the options the character cannot take now (an invocation whose
	// prerequisite is unmet), with the reason; they are not in Options.
	Blocked []LevelUpBlockedOption
}

// LevelUpBlockedOption is an option that stays on the screen, with why it cannot be
// taken.
type LevelUpBlockedOption struct {
	Key, NamePT, ReasonPT string
}

// LevelUpChoices is what the player chose for one level up, in content
// keys. The lists hold only what is new, never the whole sheet.
type LevelUpChoices struct {
	// Class is the class key that gains the level.
	Class string
	// AbilityIncrease is +2 in one ability or +1 in two; empty for none. With a
	// Feat, it is the increase the feat gives (its ability_increase effect), or
	// empty when it gives none.
	AbilityIncrease map[Ability]int
	// Feat is the feat taken in place of the Ability Score Improvement, or empty.
	Feat string
	// Subclass is the subclass key, when one is due.
	Subclass string
	// The new cantrips, known (or spellbook) spells and prepared spells.
	Cantrips []string
	Spells   []string
	Prepared []string
	// FeatureChoices are the new options, SkillProficiencies the new skills
	// and Expertise the new expertise.
	FeatureChoices     []string
	SkillProficiencies []string
	Expertise          []string
	// LateChoices are the picks of the choices an earlier level left open, and
	// FeatureChoiceText the free text some picks take (Build.FeatureChoiceText).
	LateChoices       []string
	FeatureChoiceText map[string]string
	// SwapInvocation is an Eldritch Invocation the warlock gives up for another
	// from FeatureChoices (one at each level of the class).
	SwapInvocation string
	// SwapKnownSpell is a known spell of the class given up for another one in Spells, which then holds the level's new
	// spells and that one (one at each level of a class that knows its spells).
	SwapKnownSpell string
	// Swap is one pick given up for another of the same group, at a level with an
	// Ability Score Improvement (the table's rule); zero for none.
	Swap PickSwap
	// FeatureSwaps are the swaps of a table feature's options, at most one for each feature (the group is the
	// feature's key): the pick given up and the option of the feature's pool taken in its place.
	FeatureSwaps []PickSwap
	// HitPoints is the gain of this level.
	HitPoints LevelUpHitPoints
	// Instrument is the musical instrument (a proficiency key) that taking the Bard
	// as a later class lets the player pick; the sheet lists its name among the
	// tool proficiencies.
	Instrument string
}

// LevelUpHitPoints is the hit points of the new level: the fixed average,
// or a die result (rolled in the app or typed from a physical die, which
// the rules cannot tell apart).
type LevelUpHitPoints struct {
	Average bool
	// Roll is the die result, 1 to the hit die; ignored with Average.
	Roll int
}

// clone copies a Build deeply, so the level-up never changes the caller's.
func (b Build) clone() Build {
	b.BaseScores = maps.Clone(b.BaseScores)
	b.ExtraAbilityBonuses = maps.Clone(b.ExtraAbilityBonuses)
	b.ItemAbilityScores = maps.Clone(b.ItemAbilityScores)
	b.Classes = slices.Clone(b.Classes)
	b.CustomBackgroundSkills = slices.Clone(b.CustomBackgroundSkills)
	b.CustomBackgroundProficiencies = slices.Clone(b.CustomBackgroundProficiencies)
	b.SkillProficiencies = slices.Clone(b.SkillProficiencies)
	b.Expertise = slices.Clone(b.Expertise)
	b.Weapons = slices.Clone(b.Weapons)
	b.Carried = slices.Clone(b.Carried)
	b.WeaponMarks = slices.Clone(b.WeaponMarks)
	b.ItemBonuses = slices.Clone(b.ItemBonuses)
	b.MagicItems = slices.Clone(b.MagicItems)
	b.Cantrips = slices.Clone(b.Cantrips)
	b.SpellsKnown = slices.Clone(b.SpellsKnown)
	b.SpellsPrepared = slices.Clone(b.SpellsPrepared)
	b.FeatureChoices = slices.Clone(b.FeatureChoices)
	b.FeatureChoiceText = maps.Clone(b.FeatureChoiceText)
	b.ToolProficiencies = slices.Clone(b.ToolProficiencies)
	b.Languages = slices.Clone(b.Languages)
	b.Feats = slices.Clone(b.Feats)
	b.FeatSlots = maps.Clone(b.FeatSlots)
	b.HitPoints.Rolls = slices.Clone(b.HitPoints.Rolls)
	return b
}

func (b Build) totalLevel() int {
	n := 0
	for _, cl := range b.Classes {
		n += cl.Level
	}
	return n
}

// levelUpClass finds the class that gains the level, and refuses a class the
// content does not have, or a character at level 20. A class the character does
// not have is a new class (multiclassing): the index is past the last class, and
// the class must pass the prerequisites (see multiclassAllowed).
func levelUpClass(b Build, classKey string, c *content) (int, *LevelUpError) {
	idx := slices.IndexFunc(b.Classes, func(cl ClassLevel) bool { return cl.Class == classKey })
	if _, known := c.classes[classKey]; !known {
		return 0, refuse("full.classes", LevelUpReasonClass, "no such class")
	}
	if idx < 0 {
		if lerr := c.multiclassAllowed(b, classKey); lerr != nil {
			return 0, lerr
		}
		return len(b.Classes), nil
	}
	if b.totalLevel() >= MaxLevel || b.Classes[idx].Level >= MaxLevel {
		return 0, refuse(fmt.Sprintf("full.classes[%d].level", idx), LevelUpReasonMaxLevel, "the character is already level %d", MaxLevel)
	}
	return idx, nil
}

// LevelUpOptions says what the next level of class classKey gives a
// character built as before. A class the character does not have is a new
// class at its level 1, if the character meets the prerequisites (the
// LevelUpReasonMulticlassPrerequisite refusals); it refuses a class the content does
// not have (LevelUpReasonClass) and a character at level 20 (LevelUpReasonMaxLevel).
func LevelUpOptions(before Build, classKey string, c *Content) (LevelUpOffer, error) {
	o, err := levelUpOptions(before, classKey, c.c)
	if err != nil {
		return LevelUpOffer{}, err
	}
	return o, nil
}

func levelUpOptions(b Build, classKey string, c *content) (LevelUpOffer, *LevelUpError) {
	idx, lerr := levelUpClass(b, classKey, c)
	if lerr != nil {
		return LevelUpOffer{}, lerr
	}
	var sub *srd51.Subclass
	if idx < len(b.Classes) {
		sub = c.subclasses[b.Classes[idx].Subclass]
	}
	o, _ := levelUpOptionsWith(b, idx, classKey, c, sub)
	return o, nil
}

// levelUpOptionsWith is levelUpOptions as if the class had subclass sub at the
// new level: the counts of the top level then include what that subclass
// gives. CheckLevelUp calls it with the subclass the new sheet chose, so the
// options and the check read the same numbers; the options themselves call it
// with the subclass the character already has, and give each candidate
// subclass its own part (LevelUpSubclass).
func levelUpOptionsWith(b Build, idx int, classKey string, c *content, sub *srd51.Subclass) (LevelUpOffer, *LevelUpError) {
	// idx past the last class is a class the character does not have: its first level.
	newClass := idx >= len(b.Classes)
	cl := ClassLevel{Class: classKey}
	if !newClass {
		cl = b.Classes[idx]
	}
	class := c.classes[classKey]
	newLevel := cl.Level + 1

	// The level with nothing chosen yet: what follows from the level alone.
	bare := bareLevelUp(b, idx, classKey, newLevel, sub)
	dBefore, dBare := derive(b, c), derive(bare, c)

	o := LevelUpOffer{
		Class: classKey, ClassNamePT: c.namePT(classKey),
		FromLevel: cl.Level, ToLevel: newLevel, TotalFrom: b.totalLevel(), TotalTo: b.totalLevel() + 1,
		HitDie: class.HitDie, HitPointAverage: class.HitDie/2 + 1,
		ProficiencyBonusBefore: dBefore.ProficiencyBonus, ProficiencyBonusAfter: dBare.ProficiencyBonus,
		PactBefore: dBefore.PactMagic, PactAfter: dBare.PactMagic,
		NewClass: newClass,
	}
	if newClass {
		o.Multiclass = c.multiclassOffer(b, dBefore, bare, classKey)
	}
	copy(o.SlotsBefore[:], dBefore.SpellSlots)
	copy(o.SlotsAfter[:], dBare.SpellSlots)

	row := c.classLevels[classKey][newLevel-1]
	o.AbilityScoreImprovement = isASILevel(row)
	if o.AbilityScoreImprovement {
		o.Feats = featOptions(bare, c)
		o.BlockedAbilities = blockedByNegativeBonus(b)
		o.PickSwaps = c.swapGroups(b, classKey)
		if classKey == classWarlock {
			// The warlock's own swap of an invocation is another rule.
			o.PickSwaps = slices.DeleteFunc(o.PickSwaps, func(g SwapGroup) bool { return g.Group == SwapGroupInvocation })
		}
	}

	o.FeatureSwaps = c.featureSwapGroups(b, classKey, sub, newLevel, newClass)

	// Features the level adds, by name; and the ones the guided flow does not
	// cover, which the master adds in the editor.
	o.NewFeatures = newClassFeatures(dBefore, dBare, classKey)
	classFeatures, subFeatures := c.levelFeatures(classKey, sub, newLevel)
	o.addFeatureNotes(c, slices.Concat(classFeatures, subFeatures))

	// What the class gives, and the subclass when it is already chosen.
	gains := c.levelGains(classKey, sub, newLevel)
	o.FeatureChoices = c.namedChoices(bare, gains.choices)
	o.SkillChoices, o.ExpertiseChoices = c.levelAsk(b, bare)
	o.splitMulticlassAsk()
	o.SkillSources = c.levelSkillSources(b, bare)
	o.SkillsAllowed, o.ExpertiseAllowed = c.levelPickKeys(bare, o.multiclassSkills(), o.SkillChoices)

	// A subclass that is due: each candidate's own part. It is read before the
	// spells below, so a third caster's part compares with counts still at zero.
	if subclassDue(cl, class, newLevel) {
		o.addSubclasses(c, b, idx, class, sub)
	}

	o.addSpells(c, dBefore, dBare, sub, gains.cantrips)
	o.addMagicalSecrets(sub, subFeatures)
	o.ExpandedSpells = c.expandedSpells(b, patronOf(bare, o.Class, c), o.MaxSpellLevel)
	o.KnownSpellSwap = c.knownSpellSwap(b, bare, idx, dBefore, o)

	// The choices the engine asks: the ones an earlier level left open, and the new
	// level's that are not feature options.
	o.askChoices(c, b, bare, classKey)
	return o, nil
}

// bareLevelUp is b with the class one level higher (a new class added at
// newLevel) and nothing chosen; with sub as its subclass when it has none, since
// a third caster casts through its subclass and the level with the subclass
// chosen has its casting numbers.
func bareLevelUp(b Build, idx int, classKey string, newLevel int, sub *srd51.Subclass) Build {
	bare := b.clone()
	if idx >= len(b.Classes) {
		bare.Classes = append(bare.Classes, ClassLevel{Class: classKey, Level: newLevel})
	} else {
		bare.Classes[idx].Level = newLevel
	}
	if sub != nil && bare.Classes[idx].Subclass == "" {
		bare.Classes[idx].Subclass = sub.Key
	}
	return bare
}

// subclassDue says the class picks its subclass at newLevel: it has none yet, nor
// a custom one the master set.
func subclassDue(cl ClassLevel, class *srd51.Class, newLevel int) bool {
	return cl.Subclass == "" && cl.CustomSubclassName == "" && class.SubclassLevel == newLevel
}

// newClassFeatures are the features of the class that the sheet at the new level
// has and the sheet before did not, by name.
func newClassFeatures(dBefore, dBare Derived, classKey string) []NamedKey {
	had := map[string]bool{}
	for _, f := range dBefore.Features {
		had[f.Key] = true
	}
	var out []NamedKey
	for _, f := range dBare.Features {
		if !had[f.Key] && f.Source == classKey {
			out = append(out, NamedKey{Key: f.Key, NamePT: f.NamePT})
		}
	}
	return out
}

// addFeatureNotes reads the features of the new level: the ones the master adds in
// the editor, and the Bard's Magical Secrets of the SRD.
func (o *LevelUpOffer) addFeatureNotes(c *content, features []string) {
	for _, fk := range features {
		if masterAdds[fk] {
			o.MasterAdds = append(o.MasterAdds, NamedKey{Key: fk, NamePT: c.namePT(fk)})
		}
		// Only the Bard's own feature counts here; the Lore feature is added by
		// addMagicalSecrets.
		if s, beyondKnown := magicalSecretsOf(fk); s > 0 && beyondKnown == 0 {
			o.AnyClassSpells = s
		}
	}
}

// addSubclasses lists the subclasses the class may pick at the new level, each
// with its own part of the level, sorted by name.
func (o *LevelUpOffer) addSubclasses(c *content, b Build, idx int, class *srd51.Class, sub *srd51.Subclass) {
	o.SubclassDue = true
	var base levelAsked
	base.skills, base.expertise = c.levelAsk(b, bareLevelUp(b, idx, o.Class, o.ToLevel, nil))
	for _, key := range class.Subclasses {
		if s, ok := c.subclasses[key]; ok {
			o.Subclasses = append(o.Subclasses, o.subclassPart(c, b, idx, s, sub, base))
		}
	}
	slices.SortFunc(o.Subclasses, func(a, b LevelUpSubclass) int { return comparePT(a.NamePT, b.NamePT) })
}

// subclassPart is what candidate subclass s adds to the level: its feature
// choices and counts and, for a third caster when no subclass is assumed (sub
// nil), its casting numbers.
func (o *LevelUpOffer) subclassPart(c *content, b Build, idx int, s, sub *srd51.Subclass, base levelAsked) LevelUpSubclass {
	key := s.Key
	g := c.subclassGains(s, o.ToLevel)
	with := bareLevelUp(b, idx, o.Class, o.ToLevel, s)
	skills, expertise := c.levelAsk(b, with)
	ls := LevelUpSubclass{
		Key: key, NamePT: c.namePT(key), Archived: c.archived[key], Off: c.off[key], FeatureChoices: c.namedChoices(bareLevelUp(b, idx, o.Class, o.ToLevel, s), g.choices),
		Cantrips: g.cantrips, SkillChoices: max(skills-base.skills, 0), ExpertiseChoices: max(expertise-base.expertise, 0), SkillSources: c.levelSkillSources(bareLevelUp(b, idx, o.Class, o.ToLevel, nil), with),
	}
	ls.SkillsAllowed, ls.ExpertiseAllowed = c.pickKeys(with)
	if cast := spellcastingOf(derive(with, c), o.Class); cast != nil && s.ExpandedList {
		ls.ExpandedSpells = c.expandedSpells(Build{}, key, cast.MaxSpellLevel)
	}
	if _, third := c.subCasting[key]; third && sub == nil {
		// A third caster's table starts with the subclass: what it adds to
		// the level's counts is the difference with the class alone.
		with, _ := levelUpOptionsWith(b, idx, o.Class, c, s)
		ls.Cantrips += max(with.Cantrips-o.Cantrips, 0)
		ls.Spells, ls.SpellsKind = max(with.Spells-o.Spells, 0), with.SpellsKind
		ls.SpellList, ls.MaxSpellLevel = with.SpellList, with.MaxSpellLevel
		ls.Prepares, ls.PreparedMaxAfter = with.Prepares, with.PreparedMaxAfter
	}
	return ls
}

// spellbookSpellsPerLevel is how many spells a Wizard adds to the spellbook at
// each level after the first (SRD 5.1, Wizard, "The Book").
const spellbookSpellsPerLevel = 2

// addSpells fills the spells of the level: the difference between the class's
// rows (or the spellbook's two per level), plus the cantrips the features add.
func (o *LevelUpOffer) addSpells(c *content, dBefore, dBare Derived, sub *srd51.Subclass, extraCantrips int) {
	before, after := spellcastingOf(dBefore, o.Class), spellcastingOf(dBare, o.Class)
	if after == nil {
		o.Cantrips = extraCantrips
		return
	}
	cast, _ := c.castingFor(o.Class, sub)
	o.SpellList, o.MaxSpellLevel = cast.list, after.MaxSpellLevel
	oldCantrips, oldKnown := 0, 0
	if before != nil {
		oldCantrips, oldKnown = before.CantripsKnown, before.SpellsKnownMax
		o.PreparedMax = before.PreparedMax
	}
	o.Cantrips = max(after.CantripsKnown-oldCantrips, 0) + extraCantrips
	o.Spells, o.SpellsKind = newSpellsOf(preparation(cast.effect), o.NewClass, before != nil, after.SpellsKnownMax-oldKnown)
	o.Prepares = after.PreparesSpells
	o.PreparedMaxAfter = after.PreparedMax
}

// newSpellsOf is how many spells the level adds, and to what: a Wizard taken as a
// later class starts its spellbook (SRD 5.1, Wizard, "Spellbook"), one that
// already casts adds two, and a class that knows its spells adds the growth of
// its known spells (knownGain).
func newSpellsOf(kind string, newClass, casts bool, knownGain int) (int, string) {
	switch kind {
	case PreparationSpellbook:
		switch {
		case newClass:
			return wizardStartingSpells, PreparationSpellbook
		case casts:
			return spellbookSpellsPerLevel, PreparationSpellbook
		}
	case PreparationKnown:
		return max(knownGain, 0), PreparationKnown
	}
	return 0, ""
}

// addMagicalSecrets adds the College of Lore's Additional Magical Secrets (SRD 5.1,
// Bard, Lore): two more spells of any class, outside the number the Bard knows. The
// spells of any class never exceed the spells the level gives.
func (o *LevelUpOffer) addMagicalSecrets(sub *srd51.Subclass, subFeatures []string) {
	if sub != nil && slices.Contains(subFeatures, "feature:additional-magical-secrets") {
		o.Spells += secretsPerFeature
		o.SpellsKind = PreparationKnown
		o.AnyClassSpells += secretsPerFeature
	}
	o.AnyClassSpells = min(o.AnyClassSpells, o.Spells)
}

// askChoices fills what the choice engine asks of the level: the choices an earlier
// level left open (b is the sheet before), the new level's that are not feature
// options (bare is the sheet at the new level), the options that cannot be taken yet
// and whether an invocation may be swapped. For a class the character does not have
// yet, bare holds its level 1, so its first-level choices are asked here.
func (o *LevelUpOffer) askChoices(c *content, b, bare Build, classKey string) {
	asked, atNewLevel := c.choiceSet(b), c.choiceSet(bare)
	o.LateChoices = pendingGroups(asked)
	o.NewChoices = newScopedGroups(asked, atNewLevel)
	for i := range o.FeatureChoices {
		o.FeatureChoices[i] = blockOptions(o.FeatureChoices[i], atNewLevel)
	}
	o.CanSwapInvocation = classKey == classWarlock && slices.ContainsFunc(b.FeatureChoices, c.isInvocation)
	if o.CanSwapInvocation {
		boonAsked := slices.ContainsFunc(o.FeatureChoices, func(fc LevelUpFeatureChoice) bool { return fc.Feature.Key == pactBoonKey })
		boonSwapped := slices.ContainsFunc(o.PickSwaps, func(g SwapGroup) bool { return g.Group == SwapGroupPactBoon })
		boonOpen := boonAsked && !slices.ContainsFunc(b.FeatureChoices, c.isPactBoon)
		o.InvocationSwap = c.invocationSwap(b, atNewLevel, boonOpen || boonSwapped)
		if boonSwapped {
			plain := c.invocationSwap(b, atNewLevel, boonOpen)
			o.invocationSwapWithoutPickSwaps = &plain
		}
	}
}

// WithoutPickSwaps makes the offer the one of a table that does not play with the swap rule: no PickSwaps, and the
// invocation swap as the sheet's own Pact Boon leaves it.
func (o *LevelUpOffer) WithoutPickSwaps() {
	o.PickSwaps = nil
	if o.invocationSwapWithoutPickSwaps != nil {
		o.InvocationSwap = *o.invocationSwapWithoutPickSwaps
	}
}

// blockOptions moves the options of a due choice that the sheet at the new level
// cannot take (an invocation whose prerequisite is unmet) from Options to Blocked.
func blockOptions(fc LevelUpFeatureChoice, atNewLevel ChoiceSet) LevelUpFeatureChoice {
	reasons := blockedReasons(fc.Feature.Key, atNewLevel)
	var takable []NamedKey
	for _, o := range fc.Options {
		if reason, blocked := reasons[o.Key]; blocked {
			fc.Blocked = append(fc.Blocked, LevelUpBlockedOption{Key: o.Key, NamePT: o.NamePT, ReasonPT: reason})
			continue
		}
		takable = append(takable, o)
	}
	fc.Options = takable
	return fc
}

// blockedReasons are the options of the choice with this key that the sheet at the
// new level cannot take, with why; only plain options (whose key is the one stored).
func blockedReasons(choiceKey string, atNewLevel ChoiceSet) map[string]string {
	reasons := map[string]string{}
	addBlockedReasons(reasons, optionsOfChoice(choiceKey, atNewLevel))
	return reasons
}

// optionsOfChoice are the options of the choice with this key in the set.
func optionsOfChoice(choiceKey string, s ChoiceSet) []ChoiceOption {
	var out []ChoiceOption
	for _, g := range s.Groups {
		for _, ch := range g.Choices {
			if ch.Key == choiceKey {
				out = append(out, ch.Options...)
			}
		}
	}
	return out
}

// addBlockedReasons adds to reasons the plain options that carry a reason.
func addBlockedReasons(reasons map[string]string, options []ChoiceOption) {
	for _, o := range options {
		if o.ReasonPT != "" && o.Key == o.Stored {
			reasons[o.Key] = o.ReasonPT
		}
	}
}

// invocationSwap is the warlock's swap of one invocation: the ones the sheet has, and the ones it does not, parted by
// whether the sheet at the new level meets what they ask (atNewLevel). Where the Pact Boon is open at the level
// (boonOpen: the level asks for it and the sheet has none, or the table's rule offers it for a swap), an invocation
// that lacks only a boon is in the pool: the level's check judges it with the boon sent.
func (c *content) invocationSwap(b Build, atNewLevel ChoiceSet, boonOpen bool) SwapGroup {
	g := SwapGroup{Group: SwapGroupInvocation, NamePT: swapGroupNames[SwapGroupInvocation]}
	c.fillChoiceGroup(&g, b)
	blocked := blockOptions(LevelUpFeatureChoice{Feature: NamedKey{Key: invocationsFeature}, Options: g.Pool}, atNewLevel).Blocked
	if boonOpen {
		wanting := c.wantingOnlyBoon(atNewLevel)
		blocked = slices.DeleteFunc(blocked, func(o LevelUpBlockedOption) bool { return wanting[o.Key] })
	}
	g.Pool = slices.DeleteFunc(g.Pool, func(n NamedKey) bool {
		return slices.ContainsFunc(blocked, func(o LevelUpBlockedOption) bool { return o.Key == n.Key })
	})
	g.Blocked = blocked
	return g
}

// wantingOnlyBoon are the invocations whose every unmet prerequisite is a Pact Boon.
func (c *content) wantingOnlyBoon(atNewLevel ChoiceSet) map[string]bool {
	other := func(p OptionPrerequisite) bool {
		return !p.Met && (p.Kind != PrerequisiteFeature || !c.isPactBoon(p.Key))
	}
	out := map[string]bool{}
	for _, opt := range optionsOfChoice(invocationsFeature, atNewLevel) {
		if !slices.ContainsFunc(opt.Prerequisites, other) {
			out[opt.Key] = true
		}
	}
	return out
}

// isPactBoon says whether a key is one of the Warlock's Pact Boons, the SRD's or the table's.
func (c *content) isPactBoon(key string) bool {
	f := c.features[key]
	return f != nil && f.Parent == pactBoonKey
}

// isInvocation says whether a key is one of the Warlock's Eldritch Invocations.
func (c *content) isInvocation(key string) bool {
	inv := c.features[invocationsFeature]
	return inv != nil && slices.Contains(inv.Options, key)
}

// pendingGroups keeps, of a ChoiceSet, the choices with selections left to make.
func pendingGroups(s ChoiceSet) []ChoiceGroup {
	var out []ChoiceGroup
	for _, g := range s.Groups {
		var open []Choice
		for _, ch := range g.Choices {
			if ch.Missing() > 0 && !ch.Advisory && ch.Kind != ChoiceKindAbilityIncrease {
				open = append(open, ch)
			}
		}
		if len(open) > 0 {
			g.Choices = open
			out = append(out, g)
		}
	}
	return out
}

// newScopedGroups keeps the choices the new level adds (not in before) whose picks
// are not plain feature options: the options of LevelUpOffer.FeatureChoices, and the
// bonus cantrips of LevelUpOffer.Cantrips, are asked there.
func newScopedGroups(before, after ChoiceSet) []ChoiceGroup {
	had := map[string]bool{}
	for _, g := range before.Groups {
		for _, ch := range g.Choices {
			had[ch.Key] = true
		}
	}
	var out []ChoiceGroup
	for _, g := range after.Groups {
		var fresh []Choice
		for _, ch := range g.Choices {
			if had[ch.Key] || ch.Missing() == 0 || ch.plain || ch.viaCantrips || ch.Advisory || ch.Kind == ChoiceKindAbilityIncrease {
				continue
			}
			fresh = append(fresh, ch)
		}
		if len(fresh) > 0 {
			g.Choices = fresh
			out = append(out, g)
		}
	}
	return out
}

// spellcastingOf finds a class's casting numbers, or nil.
func spellcastingOf(d Derived, classKey string) *Spellcasting {
	for i := range d.Spellcasting {
		if d.Spellcasting[i].Class == classKey {
			return &d.Spellcasting[i]
		}
	}
	return nil
}

// isASILevel says whether a class table row has an Ability Score
// Improvement.
// asiFeatureKey is the Ability Score Improvement feature of a class row, or "".
func asiFeatureKey(row *srd51.Level) string {
	if row == nil {
		return ""
	}
	for _, k := range row.Features {
		if strings.Contains(k, "-ability-score-improvement-") {
			return k
		}
	}
	return ""
}

// fixedIncrease is what a feat that raises every ability it lists adds to a sheet: its value
// to each, and no more than the room left under the ability's ceiling.
func fixedIncrease(inc *FeatIncrease, d Derived) map[Ability]int {
	out := map[Ability]int{}
	room := increaseRoom(d)
	for _, a := range inc.From {
		if n := min(inc.Value, room[a]); n > 0 {
			out[a] = n
		}
	}
	return out
}

func isASILevel(row *srd51.Level) bool {
	return row != nil && slices.ContainsFunc(row.Features, func(k string) bool {
		return strings.Contains(k, "-ability-score-improvement-")
	})
}

// masterAdds are the features that ask the player for a choice the guided
// level-up cannot ask for. It lists them (LevelUpOffer.MasterAdds) and the
// master adds them in the editor (RN-12). The set is empty: the choice engine asks
// for them all (choicegroups.go).
var masterAdds = map[string]bool{}

// invocationsFeature is the Warlock's Eldritch Invocations. How many the
// character knows comes from the class table (invocations_known), level by
// level, not from the feature, which only exists at level 2.
const invocationsFeature = "feature:eldritch-invocations"

// levelFeatures lists the keys of the features that a class, and a subclass
// when it has one, gain at a class level. Class features come first.
func (c *content) levelFeatures(classKey string, sub *srd51.Subclass, level int) (classFeatures, subclassFeatures []string) {
	if rows := c.classLevels[classKey]; level >= 1 && level <= len(rows) {
		classFeatures = rows[level-1].Features
	}
	if sub != nil {
		if row := c.subclassLevels[sub.Key][level]; row != nil {
			subclassFeatures = row.Features
		}
	}
	return classFeatures, subclassFeatures
}

// dueChoice is "choose choose of options" for a feature gained at a level.
type dueChoice struct {
	feature  string
	subclass string
	choose   int
	options  []string
}

// levelGains is what a set of features asks the player to choose.
type levelGains struct {
	choices  []dueChoice
	cantrips int
}

func (g levelGains) plus(o levelGains) levelGains {
	return levelGains{choices: slices.Concat(g.choices, o.choices), cantrips: g.cantrips + o.cantrips}
}

// levelAsked is how many skills and how much expertise a sheet asks.
type levelAsked struct{ skills, expertise int }

// levelAsk is how many skills and how much expertise the level asks: what the sheet after the level (bare, nothing chosen
// at the level) may pick in all, as the sheet reads it (skillAllowance, with the picks held counted), less what the sheet
// before had: its own allowance or, when it holds more picks than that, the picks it holds. A level never asks for less
// than none. Both sheets are judged as the sheet's derive does, without the feats and options they lose.
func (c *content) levelAsk(before, bare Build) (skills, expertise int) {
	x := c.deriverFor(bare)
	allowed, expertiseAllowed := x.skillAllowance()
	was := c.deriverFor(before)
	wasSkills, wasExpertise := was.skillAllowance()
	heldSkills := map[string]bool{}
	for _, k := range before.SkillProficiencies {
		if _, ok := c.skills[k]; ok && !was.automaticSkills[k] {
			heldSkills[k] = true
		}
	}
	heldExpertise := map[string]bool{}
	for _, k := range before.Expertise {
		if _, ok := c.skills[k]; ok {
			heldExpertise[k] = true
		}
	}
	return max(allowed-max(wasSkills, len(heldSkills)), 0), max(expertiseAllowed-max(wasExpertise, len(heldExpertise)), 0)
}

// splitMulticlassAsk gives the multiclass pick of a new class the part of the level's skills it can take, and leaves the
// rest to the level's own choices.
func (o *LevelUpOffer) splitMulticlassAsk() {
	if o.Multiclass == nil || o.Multiclass.Skills == nil {
		return
	}
	pick := min(o.Multiclass.Skills.Choose, o.SkillChoices)
	o.Multiclass.Skills.Choose = pick
	o.SkillChoices -= pick
}

// multiclassSkills is the class's skill pick when the level adds a class whose row gives one, nil otherwise.
func (o *LevelUpOffer) multiclassSkills() *MulticlassPick {
	if o.Multiclass == nil {
		return nil
	}
	return o.Multiclass.Skills
}

// featureGains reads the choices of the features with these keys: their
// options (the feature's options_choose or, for one that does not say how
// many, the hand-written choice effect's count; a feature with neither is not
// enforced), and the extra cantrips. The skills and the expertise a level asks are read from the sheet's sources (levelAsk).
func (c *content) featureGains(keys []string, subclass string) levelGains {
	var g levelGains
	for _, fk := range keys {
		if f := c.features[fk]; f != nil {
			c.addFeatureGains(&g, fk, f, subclass)
		}
	}
	return g
}

// addFeatureGains adds to g what feature f (key fk) asks the player to choose.
func (c *content) addFeatureGains(g *levelGains, fk string, f *srd51.Feature, subclass string) {
	choose := f.OptionsChoose
	for _, e := range c.effects[fk] {
		if e.Type == "choice" {
			choose = g.addChoiceEffect(fk, e, choose)
		}
	}
	if fk != invocationsFeature && len(f.Options) > 0 && choose > 0 {
		g.choices = append(g.choices, dueChoice{feature: fk, subclass: subclass, choose: choose, options: f.Options})
	}
}

// addChoiceEffect adds a choice effect of feature fk to g, and returns how many
// of the feature's options to choose: the data's count, or the effect's when the
// data says none.
func (g *levelGains) addChoiceEffect(fk string, e *Effect, choose int) int {
	switch e.Choice {
	case "feature":
		if choose == 0 {
			choose = e.Count
		}
	case "cantrip":
		g.cantrips += e.Count
	}
	return choose
}

// classGains is featureGains for a class level, plus the invocations the
// class table adds at that level.
func (c *content) classGains(classKey string, level int) levelGains {
	classFeatures, _ := c.levelFeatures(classKey, nil, level)
	g := c.featureGains(classFeatures, "")
	if rows := c.classLevels[classKey]; level >= 1 && level <= len(rows) {
		now, before := invocationsKnown(rows[level-1]), 0
		if level > 1 {
			before = invocationsKnown(rows[level-2])
		}
		if f := c.features[invocationsFeature]; f != nil && now > before && len(f.Options) > 0 {
			g.choices = append(g.choices, dueChoice{feature: invocationsFeature, choose: now - before, options: f.Options})
		}
	}
	return g
}

// levelGains is classGains plus, when the class has subclass sub, subclassGains.
func (c *content) levelGains(classKey string, sub *srd51.Subclass, level int) levelGains {
	gains := c.classGains(classKey, level)
	if sub != nil {
		gains = gains.plus(c.subclassGains(sub, level))
	}
	return gains
}

// subclassGains is featureGains for a subclass's features at a class level.
func (c *content) subclassGains(sub *srd51.Subclass, level int) levelGains {
	_, subFeatures := c.levelFeatures("", sub, level)
	return c.featureGains(subFeatures, sub.Key)
}

// invocationsKnown reads the class table's invocations_known column.
func invocationsKnown(row *srd51.Level) int {
	var cs struct {
		Known int `json:"invocations_known"`
	}
	if len(row.ClassSpecific) == 0 || json.Unmarshal(row.ClassSpecific, &cs) != nil {
		return 0
	}
	return cs.Known
}

// namedChoices is the due choices with names, leaving out the options the
// character already has. b is the sheet at the new level, with nothing chosen yet: a choice that offers another feature's
// options asks for the picks the sheet's own choices ask of it (the share of its pool, as choiceSet deals it).
func (c *content) namedChoices(b Build, due []dueChoice) []LevelUpFeatureChoice {
	var out []LevelUpFeatureChoice
	// An option is taken once, whichever feature offered it: the Defense style of
	// the Paladin is the Fighter's Defense (SRD 5.1, Fighter, "Fighting Style").
	taken := map[string]bool{}
	var sheet *ChoiceSet
	for _, k := range b.FeatureChoices {
		if f := c.features[k]; f != nil {
			taken[f.Name] = true
		}
	}
	for _, d := range due {
		fc := LevelUpFeatureChoice{Feature: NamedKey{Key: d.feature, NamePT: c.namePT(d.feature)}, Subclass: d.subclass, Choose: d.choose}
		fc.Choose = c.dueChoose(b, d, &sheet) // the offer asks for no more than a player may pick
		for _, o := range c.visibleOptions(b, d.feature, d.options) {
			if f := c.features[o]; f != nil && taken[f.Name] {
				continue
			}
			if !slices.Contains(b.FeatureChoices, o) {
				fc.Options = append(fc.Options, NamedKey{Key: o, NamePT: c.namePT(o)})
			}
		}
		out = append(out, fc)
	}
	return out
}

// dueChoose is how many picks the offer asks for the due choice d. A choice that offers another feature's options asks
// what the sheet's own choice of the feature asks (sheet is the choices of b, read once for the offer).
func (c *content) dueChoose(b Build, d dueChoice, sheet **ChoiceSet) int {
	if c.fromFeature[d.feature] == "" {
		return c.requiredOptionPicks(b, d.feature, d.choose, d.options)
	}
	if *sheet == nil {
		set := c.choiceSet(b)
		*sheet = &set
	}
	if ch, ok := (*sheet).choiceOfFeature(d.feature); ok {
		return ch.Missing()
	}
	return c.requiredOptionPicks(b, d.feature, d.choose, d.options)
}

// rollDice lists the hit die of each entry of HitPoints.Rolls (character
// levels 2, 3...), in Build.Classes order.
func rollDice(b Build, c *content) []int {
	var dice []int
	first := true
	for _, cl := range b.Classes {
		class := c.classes[cl.Class]
		for range cl.Level {
			if first {
				first = false
				continue
			}
			die := 0
			if class != nil {
				die = class.HitDie
			}
			dice = append(dice, die)
		}
	}
	return dice
}

// oldRolls are the rolls of the earlier levels as the Build stands: its own
// when it rolls (a missing one is the average), the averages otherwise.
func oldRolls(b Build, c *content) []int {
	dice := rollDice(b, c)
	out := make([]int, len(dice))
	for i, die := range dice {
		out[i] = die/2 + 1
		if b.HitPoints.Method == HitPointsRolled && i < len(b.HitPoints.Rolls) {
			out[i] = b.HitPoints.Rolls[i]
		}
	}
	return out
}

// rollIndex is where the new level's roll goes in HitPoints.Rolls: after
// every earlier level of the class that gains it and of the classes before it.
func rollIndex(b Build, classIdx int) int {
	n := 0
	// A class the character does not have yet (classIdx past the last) goes after all.
	for _, cl := range b.Classes[:min(classIdx+1, len(b.Classes))] {
		n += cl.Level
	}
	return n - 1
}

// ApplyLevelUp returns the Build that the choices make from before: the
// class one level higher, or a class the character does not have at level 1
// (last in the list), and the choices added to it. It never judges the
// choices (CheckLevelUp does); it only refuses a class the content does not
// have (LevelUpReasonClass), the prerequisites of a new class and level 20
// (LevelUpReasonMaxLevel).
//
// The hit points follow the sheet's method. With the fixed average the Build
// stays as it is; a rolled value switches a fixed sheet to rolled, filling
// the earlier levels with their averages so nothing else changes, and an
// average on a rolled sheet adds the average as a roll.
func ApplyLevelUp(before Build, ch LevelUpChoices, c *Content) (Build, error) {
	idx, lerr := levelUpClass(before, ch.Class, c.c)
	if lerr != nil {
		return Build{}, lerr
	}
	after := before.clone()
	if idx == len(after.Classes) {
		after.Classes = append(after.Classes, ClassLevel{Class: ch.Class})
	}
	cl := &after.Classes[idx]
	cl.Level++
	if ch.Subclass != "" {
		cl.Subclass = ch.Subclass
	}
	// The picks come first: a feature one of them brings may raise the ceiling of the increase.
	applyPicks(&after, ch, c.c)
	addAbilityIncrease(&after, applyFeat(&after, ch, cl.Level, c.c))
	if ch.Feat != "" {
		after.Feats = append(after.Feats, ch.Feat)
	}
	return applyHitPoints(after, before, ch, idx, c.c), nil
}

// applyFeat records the feat taken (ch.Feat) in the slot of the class's Ability
// Score Improvement at classLevel, and returns the ability increase of the level:
// the player's, or the feat's own for a feat that raises every ability it lists
// and nothing was sent.
func applyFeat(after *Build, ch LevelUpChoices, classLevel int, c *content) map[Ability]int {
	increase := ch.AbilityIncrease
	f, ok := c.feats[ch.Feat]
	if !ok || ch.Feat == "" {
		return increase
	}
	if after.FeatSlots == nil {
		after.FeatSlots = map[string]string{}
	}
	after.FeatSlots[ch.Feat] = asiFeatureKey(c.classLevels[ch.Class][classLevel-1])
	// A feat that raises every ability it lists has nothing to choose: the increase is
	// the feat's own, stopping at the ability's ceiling (SRD 5.1, Ability Score Improvement).
	if e := c.featEntry(f); len(increase) == 0 && e.Increase != nil && e.Increase.Count == len(e.Increase.From) {
		increase = fixedIncrease(e.Increase, derive(*after, c))
	}
	return increase
}

// addAbilityIncrease adds an ability increase to the sheet's extra bonuses.
func addAbilityIncrease(after *Build, increase map[Ability]int) {
	for a, v := range increase {
		if after.ExtraAbilityBonuses == nil {
			after.ExtraAbilityBonuses = map[Ability]int{}
		}
		after.ExtraAbilityBonuses[a] += v
	}
}

// applyPicks adds the player's picks to the sheet: spells, options (giving up the
// swapped invocation first), their texts, skills, expertise and the instrument.
func applyPicks(after *Build, ch LevelUpChoices, c *content) {
	after.Cantrips = append(after.Cantrips, ch.Cantrips...)
	if ch.SwapKnownSpell != "" {
		after.SpellsKnown = slices.DeleteFunc(after.SpellsKnown, func(k string) bool { return k == ch.SwapKnownSpell })
	}
	after.SpellsKnown = append(after.SpellsKnown, ch.Spells...)
	after.SpellsPrepared = append(after.SpellsPrepared, ch.Prepared...)
	applySwap(after, ch.Swap)
	for _, s := range ch.FeatureSwaps {
		applyFeatureSwap(after, s)
	}
	if ch.SwapInvocation != "" && ch.Class == classWarlock {
		after.FeatureChoices = slices.DeleteFunc(after.FeatureChoices, func(k string) bool { return k == ch.SwapInvocation || ownPick(ch.SwapInvocation, k) })
	}
	after.FeatureChoices = append(after.FeatureChoices, ch.LateChoices...)
	after.FeatureChoices = append(after.FeatureChoices, ch.FeatureChoices...)
	if len(ch.FeatureChoiceText) > 0 {
		if after.FeatureChoiceText == nil {
			after.FeatureChoiceText = map[string]string{}
		}
		maps.Copy(after.FeatureChoiceText, ch.FeatureChoiceText)
	}
	after.SkillProficiencies = append(after.SkillProficiencies, ch.SkillProficiencies...)
	after.Expertise = append(after.Expertise, ch.Expertise...)
	if name := c.proficiencyNamePT(ch.Instrument); ch.Instrument != "" && name != "" {
		after.ToolProficiencies = append(after.ToolProficiencies, name)
	}
}

// applyHitPoints stores the hit points of the new level (see ApplyLevelUp): the
// class at index idx gains it.
func applyHitPoints(after, before Build, ch LevelUpChoices, idx int, c *content) Build {
	die := c.classes[ch.Class].HitDie
	value := ch.HitPoints.Roll
	if ch.HitPoints.Average {
		value = die/2 + 1
	}
	if before.HitPoints.Method == HitPointsFixed && ch.HitPoints.Average {
		return after // nothing to store: the average is what Fixed means
	}
	rolls := oldRolls(before, c)
	i := rollIndex(before, idx)
	after.HitPoints = HitPoints{Method: HitPointsRolled, Rolls: slices.Insert(rolls, min(i, len(rolls)), value)}
	return after
}

// CheckLevelUp refuses any difference between before and after that one
// level of one class does not allow, with the first refusal's field and
// reason. The only allowed differences are:
//
//   - exactly one existing class gains exactly one level;
//   - the ability increase, only at an Ability Score Improvement level: +2 in
//     one ability or +1 in two, none above its ceiling (20, or a feature's limit),
//     as extra_ability_bonuses; or, in
//     its place, one feat the character qualifies for, with the increase the feat
//     gives (whether the table uses feats is the server's to check);
//   - the new level's hit points, in 1 to the hit die, with the earlier
//     levels unchanged (a fixed sheet that rolls takes their averages);
//   - exactly the new cantrips, known or spellbook spells the level gives, and
//     any new prepared spells, with none removed but the cantrip or the known
//     spell a swap gives up; a new known or spellbook spell is of a level the
//     class that levels casts;
//   - the subclass when it is due, the options the new features offer, and the
//     skills and expertise the new level lets the player choose.
//
// Anything else differs is refused: name, race, base scores, equipment,
// weapons, the other classes... (RN-01: the rest stays locked). A sheet that
// ends with a problem the old one did not have (a spell off the class list,
// too many prepared spells) is refused as LevelUpReasonSheetIssue.
func CheckLevelUp(before, after Build, c *Content) error {
	if err := checkLevelUp(before, after, sentSwaps{}, c.c); err != nil {
		return err
	}
	return nil
}

// CheckLevelUpOf is CheckLevelUp for a sheet that ApplyLevelUp made from the choices ch: a pick the new sheet lost is
// excused only by a swap of a table feature's options that ch sent for it (or by the warlock's invocation swap), not
// by one the offer merely allows. An invocation ch gives up must be one the new sheet no longer has.
func CheckLevelUpOf(before, after Build, ch LevelUpChoices, c *Content) error {
	if ch.SwapInvocation != "" && ch.Class != classWarlock {
		return refuse(levelUpChoicesField, LevelUpReasonFeatureChoice, "an option was removed")
	}
	if err := checkLevelUp(before, after, sentSwaps{known: true, swaps: ch.FeatureSwaps, invocation: ch.SwapInvocation, knownSpell: ch.SwapKnownSpell}, c.c); err != nil {
		return err
	}
	return nil
}

// sentSwaps are the swaps a request sent: those of a table feature's options, the invocation the warlock gives up and
// the known spell given up.
// Without known, the check does not know what was sent and takes any swap the offer allows.
type sentSwaps struct {
	known      bool
	swaps      []PickSwap
	invocation string
	knownSpell string
}

// spellLetGo says which known spell the level lets go, and whether that agrees with the ones the new sheet lost (gone):
// the one the request sent, which must be one the offer lists and the only one gone. Without known, one lost spell that
// the offer lists is taken as the swap.
func (s sentSwaps) spellLetGo(gone []string, offer SwapGroup) (swapped, ok bool) {
	give := s.knownSpell
	if !s.known && len(gone) == 1 {
		give = gone[0]
	}
	if give == "" {
		return false, len(gone) == 0
	}
	listed := slices.ContainsFunc(offer.Picks, func(n NamedKey) bool { return n.Key == give })
	return true, listed && slices.Equal(gone, []string{give})
}

// groups are the feature groups of the offer that removals may be excused by.
func (s sentSwaps) groups(offered []SwapGroup) []SwapGroup {
	if !s.known {
		return offered
	}
	var out []SwapGroup
	for _, sw := range s.swaps {
		out = append(out, SwapGroup{Group: sw.Group, Picks: []NamedKey{{Key: sw.From}}})
	}
	return out
}

func checkLevelUp(before, after Build, sent sentSwaps, c *content) *LevelUpError {
	// One class, one level. A class added at level 1 is checked as if the
	// character had it at level 0.
	ext, tools, newClass, lerr := checkNewClass(before, after, c)
	if lerr != nil {
		return lerr
	}
	idx, lerr := levelUpClassOf(ext, after, c)
	if lerr != nil {
		return lerr
	}
	classKey := ext.Classes[idx].Class
	class := c.classes[classKey]
	newLevel := ext.Classes[idx].Level + 1

	if lerr := checkLocked(before, tools); lerr != nil {
		return lerr
	}
	dBefore, dAfter := derive(before, c), derive(after, c)
	if lerr := checkLevelUpIncrease(before, after, c.classLevels[classKey][newLevel-1], c); lerr != nil {
		return lerr
	}
	if lerr := checkHitPoints(ext, after, idx, class.HitDie, c); lerr != nil {
		return lerr
	}
	_, lerr = c.checkNewClassTools(before, after, dBefore, classKey, newClass)
	if lerr != nil {
		return lerr
	}

	// The subclass, then what depends on it.
	sub, lerr := checkSubclass(ext.Classes[idx], after.Classes[idx], idx, class, c)
	if lerr != nil {
		return lerr
	}
	if lerr := checkDuplicates(duplicatesOf(before, after, newClass)); lerr != nil {
		return lerr
	}
	// The same numbers the options give: the class's, and the chosen
	// subclass's, which are not in the options' top level while it is due.
	offer, _ := levelUpOptionsWith(before, idx, classKey, c, sub)
	swap, swapped := swapOf(before, after, offer)
	swaps := levelSwaps{pick: swap, picked: swapped, features: sent.groups(offer.FeatureSwaps), invocation: sent.invocation, invocationsAsked: invocationsAsked(offer)}
	offOwnList, lerr := checkSpells(before, after, offer, offer.SpellList, swapped && swap.Group == SwapGroupCantrip, sent, c)
	if lerr != nil {
		return lerr
	}

	// Options, skills and expertise.
	if lerr := checkLevelUpChoices(before, after, classKey, swaps, c); lerr != nil {
		return lerr
	}
	if lerr := c.checkLevelUpSkills(before, after, offer); lerr != nil {
		return lerr
	}
	if lerr := checkNewIssues(before, after, dBefore, dAfter, offOwnList, sent.knownSpell != ""); lerr != nil {
		return lerr
	}
	return c.checkNewSpellLevels(before, after, offer.MaxSpellLevel)
}

// checkNewSpellLevels refuses a new known or spellbook spell, the level's own or the one a swap takes, of a level above
// the ones the class that levels casts at the new level: on a multiclass sheet the slots may go higher (SRD 5.1,
// Multiclassing, "Spellcasting").
func (c *content) checkNewSpellLevels(before, after Build, maxLevel int) *LevelUpError {
	news, _ := added(before.SpellsKnown, after.SpellsKnown)
	if slices.ContainsFunc(news, func(k string) bool { s := c.spells[k]; return s != nil && s.Level > maxLevel }) {
		return refuse("full.known_spell_keys", LevelUpReasonSpells, "a new spell is of level %d at most", maxLevel)
	}
	return nil
}

// checkNewClass checks a class added at level 1, when after has one more class
// than before: one the content has, not one the character already has, and whose
// prerequisites are met. It returns the sheet before with the class at level 0
// (or before itself) and the sheet after with the tools of before, since the
// instrument of the Bard's table is checked on its own.
func checkNewClass(before, after Build, c *content) (ext, tools Build, newClass bool, lerr *LevelUpError) {
	newKey, newClass := newClassOf(before, after)
	if !newClass {
		return before, after, false, nil
	}
	field := fmt.Sprintf("full.classes[%d].class_key", len(before.Classes))
	if _, known := c.classes[newKey]; !known {
		return before, after, true, refuse(field, LevelUpReasonClass, "no such class")
	}
	if slices.ContainsFunc(before.Classes, func(cl ClassLevel) bool { return cl.Class == newKey }) {
		return before, after, true, refuse(field, LevelUpReasonClass, "the class is listed twice")
	}
	if lerr := c.multiclassAllowed(before, newKey); lerr != nil {
		return before, after, true, lerr
	}
	tools = after
	tools.ToolProficiencies = before.ToolProficiencies
	return withNewClass(before, newKey), tools, true, nil
}

// checkLevelUpIncrease checks the feat and the ability increase of the level,
// whose class table row is row.
func checkLevelUpIncrease(before, after Build, row *srd51.Level, c *content) *LevelUpError {
	asi := isASILevel(row)
	feat, lerr := checkFeat(before, after, c, asi)
	if lerr != nil {
		return lerr
	}
	return checkAbilities(before, after, asi, feat, c)
}

// checkNewClassTools checks, for a new class, the instrument its multiclass
// proficiencies let the player pick, and returns its multiclass offer; nil for a
// class the character already has.
func (c *content) checkNewClassTools(before, after Build, dBefore Derived, classKey string, newClass bool) (*MulticlassOffer, *LevelUpError) {
	if !newClass {
		return nil, nil
	}
	bare := after.clone()
	bare.ToolProficiencies = before.ToolProficiencies
	mc := c.multiclassOffer(before, dBefore, bare, classKey)
	if lerr := c.checkMulticlassTools(mc, before.ToolProficiencies, after.ToolProficiencies); lerr != nil {
		return nil, lerr
	}
	return mc, nil
}

// checkSubclass checks the subclass of the class at index idx, bcl before and acl
// after: chosen when it is due, one of the class, and unchanged otherwise. It
// returns the subclass after, or nil.
func checkSubclass(bcl, acl ClassLevel, idx int, class *srd51.Class, c *content) (*srd51.Subclass, *LevelUpError) {
	due := subclassDue(bcl, class, bcl.Level+1)
	field := fmt.Sprintf("full.classes[%d]", idx)
	switch {
	case acl.CustomSubclassName != bcl.CustomSubclassName:
		return nil, refuse(field+".custom_subclass_name", LevelUpReasonSubclass, "a custom subclass is the master's to set")
	case due && acl.Subclass == "":
		return nil, refuse(field+".subclass_key", LevelUpReasonSubclass, "the subclass is chosen at this level")
	case due && c.subclasses[acl.Subclass] == nil, due && c.subclasses[acl.Subclass].Class != bcl.Class:
		return nil, refuse(field+".subclass_key", LevelUpReasonSubclass, "not a subclass of the class")
	case !due && acl.Subclass != bcl.Subclass:
		return nil, refuse(field+".subclass_key", LevelUpReasonSubclass, "the subclass is not chosen at this level")
	}
	return c.subclasses[acl.Subclass], nil
}

// duplicatesOf is the sheet whose lists checkDuplicates reads: after, with the
// skills of before when the class is new, since a skill picked twice, or one the
// character already has, is then the refusal of the multiclass pick
// (checkMulticlassSkills).
func duplicatesOf(before, after Build, newClass bool) Build {
	dups := after
	if newClass {
		dups.SkillProficiencies = before.SkillProficiencies
	}
	return dups
}

// checkLevelUpSkills checks the new skills (the multiclass pick of a new class, as the offer splits it from the level's other
// skills: splitMulticlassAsk) and the new expertise against what the offer of the level asks, and that the sheet's sources
// place the new picks.
func (c *content) checkLevelUpSkills(before, after Build, offer LevelUpOffer) *LevelUpError {
	wantSkills, wantExpertise := offer.SkillChoices, offer.ExpertiseChoices
	got, removedSkills := added(before.SkillProficiencies, after.SkillProficiencies)
	switch {
	case removedSkills:
		return refuse(skillsField, LevelUpReasonSkills, "a skill was removed")
	case offer.Multiclass != nil:
		if lerr := c.checkMulticlassSkills(offer.Multiclass, got, wantSkills); lerr != nil {
			return lerr
		}
	case len(got) != wantSkills:
		return refuse(skillsField, LevelUpReasonSkills, "the new level lets the player choose %d skills", wantSkills)
	}
	got, removed := added(before.Expertise, after.Expertise)
	if removed || len(got) != wantExpertise {
		return refuse(expertiseField, LevelUpReasonExpertise, "the new level gives %d expertise", wantExpertise)
	}
	return c.checkNewPicksPlaced(before, after)
}

// checkNewPicksPlaced refuses a new skill or expertise that the sources of the sheet after cannot place with the others.
func (c *content) checkNewPicksPlaced(before, after Build) *LevelUpError {
	if c.unlisted {
		return nil // the master's pick no list places is saved, and the fit issue tells it
	}
	x, xs := c.deriverFor(after), c.deriverFor(before)
	field, key, found := c.unplacedNewSkillPick(x, xs, before, after)
	switch {
	case !found:
		return nil
	case strings.HasPrefix(field, skillsField):
		return refuse(skillsField, LevelUpReasonSkills, "no choice of the new level lets the player choose %s", key)
	}
	return refuse(expertiseField, LevelUpReasonExpertise, "no choice of the new level lets the player double %s", key)
}

// checkNewIssues refuses the first problem the sheet after has and the sheet
// before did not: it must not end up with one. A pool of options past its
// number, and the spells known where one is swapped (knownSwapped), are new
// only further past it. A problem of an entry of a list is known by the key of
// the entry, not by its place (issueIdentity). Magical Secrets spells
// (offOwnList, by the fields of the sheet after) are off the class list on
// purpose. The fit issue is the master's advisory and is never one.
func checkNewIssues(before, after Build, dBefore, dAfter Derived, offOwnList map[string]bool, knownSwapped bool) *LevelUpError {
	had, past := map[string]bool{}, map[string]int{}
	for _, is := range dBefore.Issues {
		had[issueIdentity(is, before)] = true
		if is.past.n > 0 {
			id := countIdentity(is)
			past[id] = max(past[id], is.past.n)
		}
	}
	for _, is := range dAfter.Issues {
		if is.Code == IssueSpellNotOnList && offOwnList[is.Field] || is.Code == IssuePickFit {
			continue // the master's fit issue never blocks a level: a new pick is judged by checkNewPicksPlaced
		}
		if is.past.n > 0 && is.past.n <= past[countIdentity(is)] && (is.Code == IssueChoiceCount || knownSwapped) {
			continue // no further past its number than the sheet was
		}
		if !had[issueIdentity(is, after)] {
			return &LevelUpError{Field: is.Field, Reason: LevelUpReasonSheetIssue, Code: is.Code, Message: is.Message}
		}
	}
	return nil
}

// countIdentity is what a count past its number is known by: not by its sentence, which holds the numbers.
func countIdentity(is Issue) string { return is.Code + "|" + is.Field + "|" + is.past.of }

// issueIdentity is Issue.ID with the place of an entry of the sheet b replaced by the entry's key, in the lists a level
// up may take an entry out of: a swap moves the later entries, and their problems are the same ones.
func issueIdentity(is Issue, b Build) string {
	list, rest, indexed := strings.Cut(is.Field, "[")
	if indexed && is.Lost == nil && is.Idle == nil { // those two are told apart without the place already
		var keys []string
		switch list {
		case "full.cantrip_keys":
			keys = b.Cantrips
		case "full.known_spell_keys":
			keys = b.SpellsKnown
		case "full.feature_choice_keys":
			keys = b.FeatureChoices
		}
		place, tail, _ := strings.Cut(rest, "]")
		if i, err := strconv.Atoi(place); err == nil && i >= 0 && i < len(keys) {
			is.Field = list + "[" + keys[i] + "]" + tail
		}
	}
	return is.ID()
}

// checkLevelUpChoices checks the picks of the choice engine against the new level: the
// sheet that comes out has every choice made (the level's own and the ones an
// earlier level left open), takes nothing a choice does not offer and nothing whose
// prerequisite is unmet, and loses no pick, but for one Eldritch Invocation the
// warlock swaps (SRD 5.1, Warlock, Eldritch Invocations: "when you gain a level in
// this class, you can choose one of the invocations you know and replace it with
// another invocation that you could learn at that level").
func checkLevelUpChoices(before, after Build, classKey string, swaps levelSwaps, c *content) *LevelUpError {
	if lerr := checkRemovedChoices(before, after, classKey, swaps, c); lerr != nil {
		return lerr
	}
	for k, v := range before.FeatureChoiceText {
		if after.FeatureChoiceText[k] != v {
			return refuse("full.feature_choice_text", LevelUpReasonLocked, "a text already written does not change")
		}
	}
	if lerr := checkChoiceProblems(c.choiceSet(before), c.choiceSet(after), before.FeatureChoices, openedByPick(before, after)); lerr != nil {
		return lerr
	}
	return checkInvocationSwapped(before, after, swaps, c)
}

// invocationsAsked is how many new Eldritch Invocations the offer asks: the new level's and the ones an earlier level
// left open.
func invocationsAsked(offer LevelUpOffer) int {
	n := 0
	for _, fc := range offer.FeatureChoices {
		if fc.Feature.Key == invocationsFeature {
			n += fc.Choose
		}
	}
	for _, g := range offer.LateChoices {
		for _, ch := range g.Choices {
			if ch.FeatureKey == invocationsFeature {
				n += ch.Missing()
			}
		}
	}
	return n
}

// checkInvocationSwapped refuses an invocation given up with none in its place: the sheet gains that one beside the
// ones the level asks, also when it held more than its number. More than that is refused by the count.
func checkInvocationSwapped(before, after Build, swaps levelSwaps, c *content) *LevelUpError {
	if swaps.invocation == "" {
		return nil
	}
	news, _ := added(before.FeatureChoices, after.FeatureChoices)
	gained := len(slices.DeleteFunc(news, func(k string) bool { return !c.isInvocation(k) }))
	if want := swaps.invocationsAsked + 1; gained < want {
		return refuse(levelUpChoicesField, LevelUpReasonFeatureChoice, "%d invocations come in at this level, got %d", want, gained)
	}
	return nil
}

// openedByPick are the plain options the new sheet picked that the sheet before did not have:
// the choices they open (the Pact of the Tome's cantrips, the Book of Ancient Secrets' rituals)
// may stay open at this level, and the next level asks them as late choices.
func openedByPick(before, after Build) map[string]bool {
	opened := map[string]bool{}
	for _, k := range after.FeatureChoices {
		if _, _, scoped := SplitScopedChoice(k); !scoped && !slices.Contains(before.FeatureChoices, k) {
			opened[k] = true
		}
	}
	return opened
}

// levelUpChoicesField is the sheet field of the choice engine's picks.
const levelUpChoicesField = "full.feature_choice_keys"

// levelSwaps are the swaps a level may make, as the offer lists them: the one pick the table's rule swaps (swapOf finds it
// on the new sheet) and the groups of the table features' options, each of which takes in one removal.
type levelSwaps struct {
	pick     PickSwap
	picked   bool
	features []SwapGroup
	// invocation is the one the request gives up, or "".
	invocation string
	// invocationsAsked is how many new invocations the level and its late choices ask.
	invocationsAsked int
}

// excuses says the swap of the table's rule gives up the pick k.
func (s levelSwaps) excuses(k string) bool {
	return s.picked && s.pick.Group != SwapGroupCantrip && (s.pick.From == k || ownPick(s.pick.From, k))
}

// checkRemovedChoices refuses a pick of before that after lost, but for the one the table's rule swaps, one for each
// group of a table feature's options and one Eldritch Invocation a warlock swaps. An invocation the request gives up
// and the sheet did not lose (one it lacked, or took back) is refused too.
func checkRemovedChoices(before, after Build, classKey string, swaps levelSwaps, c *content) *LevelUpError {
	var gone []string
	for _, k := range before.FeatureChoices {
		if !slices.Contains(after.FeatureChoices, k) && !swaps.excuses(k) {
			gone = append(gone, k)
		}
	}
	gone = slices.DeleteFunc(slices.Clone(gone), func(k string) bool { return ownedByAnyOf(gone, k) })
	gone = unmatchedRemovals(gone, swaps.features)
	notGiven := swaps.invocation != "" && !slices.Contains(gone, swaps.invocation)
	if notGiven || len(gone) > 1 || (len(gone) == 1 && (classKey != classWarlock || !c.isInvocation(gone[0]))) {
		return refuse(levelUpChoicesField, LevelUpReasonFeatureChoice, "an option was removed")
	}
	return nil
}

// checkChoiceProblems refuses the first problem of the sheet after's choices that
// the sheet before did not have: a choice left open (a late one, which an earlier
// level left open, or a new one), an unmet prerequisite or an option not offered.
// A pick of a pool of options is judged by its key (unmetPoolPicks): the sheet after
// may hold one without its prerequisite only where the sheet before already did.
// A choice that a plain option picked at this level opens (opened) may stay open:
// the next level asks it as a late choice.
func checkChoiceProblems(setBefore, setAfter ChoiceSet, stored []string, opened map[string]bool) *LevelUpError {
	had, lacked := map[string]bool{}, map[string]bool{}
	for _, p := range setBefore.ChoiceProblems(false) {
		had[p.Code+"|"+p.ChoiceKey+"|"+p.OptionKey] = true
	}
	for _, p := range setBefore.unmetPoolPicks() {
		lacked[p.OptionKey] = true
	}
	late := map[string]bool{}
	for _, p := range setBefore.Pending() {
		late[p.ChoiceKey] = true
	}
	opens := openedChoices(setBefore, setAfter, opened)
	past, pastAfter := overflowSizes(setBefore), overflowSizes(setAfter)
	for _, p := range slices.Concat(setAfter.unmetPoolPicks(), setAfter.ChoiceProblemsSince(stored, true)) {
		// An increase left behind stops no level: checkAbilities judges only what this level raised.
		if p.Code == ChoiceProblemMissing && (p.increase || opens[p.ChoiceKey]) || p.Code == ChoiceProblemPrerequisite && lacked[p.OptionKey] {
			continue
		}
		if p, excused := pastNotNew(p, past, pastAfter, setBefore, setAfter); !excused {
			if lerr := refuseChoiceProblem(p, late, had, setBefore); lerr != nil {
				return lerr
			}
		}
	}
	return nil
}

// unmetPoolPicks are the picks of the pools of options that the sheet cannot take, among the ones their choice takes and
// past them: Choice.Unmet lists only the former, and which side a pick falls on follows from the order of the sheet.
func (s ChoiceSet) unmetPoolPicks() []ChoiceProblem {
	var out []ChoiceProblem
	for _, g := range s.Groups {
		for _, ch := range g.Choices {
			if !ch.plain {
				continue
			}
			for _, k := range slices.Concat(ch.Picked, ch.Overflow) {
				if s.blocks(ch.Key, k) {
					out = append(out, ch.unmet(k))
				}
			}
		}
	}
	return out
}

// pastNotNew says the problem p of an overflow is no problem of the level: the pool holds no more past its number than
// the sheet had. A new pick it holds that cannot be taken is returned as one without its prerequisite.
func pastNotNew(p ChoiceProblem, past, pastAfter map[string]int, setBefore, setAfter ChoiceSet) (ChoiceProblem, bool) {
	if p.pool == "" || pastAfter[p.pool] > past[p.pool] {
		return p, false
	}
	if !setAfter.blocks(p.ChoiceKey, p.OptionKey) || setBefore.holds(p.ChoiceKey, p.OptionKey) {
		return p, true
	}
	p.Code = ChoiceProblemPrerequisite
	return p, false
}

// refuseChoiceProblem is choiceProblemRefusal over what the sheet before had, with the code only for a pick made at
// this level.
func refuseChoiceProblem(p ChoiceProblem, late, had map[string]bool, setBefore ChoiceSet) *LevelUpError {
	lerr := choiceProblemRefusal(p, late[p.ChoiceKey], had[p.Code+"|"+p.ChoiceKey+"|"+p.OptionKey])
	if lerr != nil && setBefore.holds(p.ChoiceKey, p.OptionKey) {
		lerr.Code = ""
	}
	return lerr
}

// overflowSizes is how many picks each pool holds past its number.
func overflowSizes(set ChoiceSet) map[string]int {
	out := map[string]int{}
	for _, p := range set.ChoiceProblems(false) {
		if p.pool != "" {
			out[p.pool]++
		}
	}
	return out
}

// holds says the sheet already had this pick of the choice: one of a feature's options is held by whichever choice of
// the pool took it, any other by its own choice.
func (s ChoiceSet) holds(choiceKey, option string) bool {
	return slices.ContainsFunc(s.Groups, func(g ChoiceGroup) bool {
		return slices.ContainsFunc(g.Choices, func(ch Choice) bool {
			return (ch.plain || ch.Key == choiceKey) && (slices.Contains(ch.Picked, option) || slices.Contains(ch.Overflow, option))
		})
	})
}

// blocks says the choice offers the option as one that cannot be taken.
func (s ChoiceSet) blocks(choiceKey, option string) bool {
	return slices.ContainsFunc(optionsOfChoice(choiceKey, s), func(o ChoiceOption) bool { return o.Key == option && o.Blocked() })
}

// openedChoices are the choices of the new sheet that the sheet before did not ask and that a plain option
// picked at this level opens.
func openedChoices(setBefore, setAfter ChoiceSet, opened map[string]bool) map[string]bool {
	asked := map[string]bool{}
	for _, g := range setBefore.Groups {
		for _, ch := range g.Choices {
			asked[ch.Key] = true
		}
	}
	out := map[string]bool{}
	for _, g := range setAfter.Groups {
		for _, ch := range g.Choices {
			if !asked[ch.Key] && opened[ch.FeatureKey] {
				out[ch.Key] = true
			}
		}
	}
	return out
}

// choiceProblemRefusal is the refusal of one problem of the new sheet's choices,
// or nil for one the sheet already had. late says the choice was left open by an
// earlier level.
func choiceProblemRefusal(p ChoiceProblem, late, had bool) *LevelUpError {
	name := p.LabelPT // a feat's pick has no key a reader knows
	if name == "" {
		name = p.ChoiceKey
	}
	switch {
	case p.Code == ChoiceProblemMissing && late:
		return refuse(levelUpChoicesField, LevelUpReasonLateChoice, "%s was left open by an earlier level and is still open", name)
	case p.Code == ChoiceProblemMissing:
		return refuse(levelUpChoicesField, LevelUpReasonFeatureChoice, "%s needs %d options, got %d", name, p.Required, p.Picked)
	case had:
		// A problem the sheet already had is not the level's.
		return nil
	case p.Code == ChoiceProblemPrerequisite:
		e := refuse(levelUpChoicesField, LevelUpReasonFeatureChoice, "%s does not meet its prerequisite", p.OptionKey)
		e.Code = p.Code
		return e
	default:
		return refuse(levelUpChoicesField, LevelUpReasonFeatureChoice, "an option the new features do not offer")
	}
}

// levelUpClassOf finds the class that gained one level, and refuses any
// other change to the classes: another class, a class added or removed.
func levelUpClassOf(before, after Build, c *content) (int, *LevelUpError) {
	const field = "full.classes"
	if len(before.Classes) != len(after.Classes) {
		return 0, refuse(field, LevelUpReasonClass, "a class was added or removed")
	}
	idx := -1
	for i := range before.Classes {
		b, a := before.Classes[i], after.Classes[i]
		switch {
		case a.Class != b.Class:
			return 0, refuse(fmt.Sprintf("%s[%d].class_key", field, i), LevelUpReasonClass, "a class changed")
		case a.Level == b.Level:
		case a.Level == b.Level+1 && idx < 0:
			idx = i
		default:
			return 0, refuse(fmt.Sprintf("%s[%d].level", field, i), LevelUpReasonClass, "exactly one class gains exactly one level")
		}
	}
	if idx < 0 {
		return 0, refuse(field, LevelUpReasonClass, "no class gained a level")
	}
	if _, lerr := levelUpClass(before, before.Classes[idx].Class, c); lerr != nil {
		return 0, lerr
	}
	return idx, nil
}

// changedScore is the field of the first base or item score that differs, or "".
func changedScore(before, after Build) string {
	for _, a := range AllAbilities() {
		if before.BaseScores[a] != after.BaseScores[a] {
			return "full.base_scores." + protoAbility[a]
		}
		if before.ItemAbilityScores[a] != after.ItemAbilityScores[a] {
			return "full.item_ability_scores." + protoAbility[a]
		}
	}
	return ""
}

// checkLocked refuses a difference in anything the level does not touch.
func checkLocked(before, after Build) *LevelUpError {
	locked := func(field string) *LevelUpError {
		return refuse(field, LevelUpReasonLocked, "the sheet is locked: only the master changes this")
	}
	if field := changedScore(before, after); field != "" {
		return locked(field)
	}
	switch {
	case before.Race != after.Race:
		return locked("full.race_key")
	case before.Subrace != after.Subrace:
		return locked("full.subrace_key")
	case before.Background != after.Background:
		return locked("full.background_key")
	case before.CustomBackgroundName != after.CustomBackgroundName,
		!slices.Equal(before.CustomBackgroundSkills, after.CustomBackgroundSkills),
		!slices.Equal(before.CustomBackgroundProficiencies, after.CustomBackgroundProficiencies),
		before.CustomBackgroundFeatureName != after.CustomBackgroundFeatureName,
		before.CustomBackgroundFeature != after.CustomBackgroundFeature,
		before.CustomBackgroundEquipment != after.CustomBackgroundEquipment:
		return locked("full.custom_background")
	case before.Armor != after.Armor:
		return locked("full.armor_key")
	case before.Shield != after.Shield:
		return locked("full.shield")
	case !slices.Equal(before.Weapons, after.Weapons):
		return locked("full.weapon_keys")
	case !slices.Equal(before.Carried, after.Carried):
		return locked("full.carried_keys")
	case !slices.Equal(before.WeaponMarks, after.WeaponMarks):
		return locked("full.weapon_marks")
	case !sameItemBonuses(before.ItemBonuses, after.ItemBonuses):
		return locked("full.item_bonuses")
	case !sameMagicItems(before.MagicItems, after.MagicItems):
		return locked("full.magic_items")
	case !slices.Equal(before.ToolProficiencies, after.ToolProficiencies):
		return locked("full.tool_proficiencies")
	}
	return nil
}

// added returns the entries of after that before does not have, and whether
// after dropped any entry of before.
func added(before, after []string) (fresh []string, removed bool) {
	for _, k := range before {
		if !slices.Contains(after, k) {
			removed = true
		}
	}
	for _, k := range after {
		if !slices.Contains(before, k) {
			fresh = append(fresh, k)
		}
	}
	return fresh, removed
}

// checkFeat checks the feat of the new level: at most one, only at an Ability Score
// Improvement level, one the content has, and one the character qualifies for
// with the level gained and before the feat's own ability increase. It returns the
// feat taken, or nil.
func checkFeat(before, after Build, c *content, asi bool) (*FeatEntry, *LevelUpError) {
	const field = "full.feat_keys"
	fresh, removed := added(before.Feats, after.Feats)
	switch {
	case removed:
		return nil, refuse(field, LevelUpReasonFeat, "a feat was removed")
	case len(fresh) == 0:
		return nil, nil
	case len(fresh) > 1:
		return nil, refuse(field, LevelUpReasonFeat, "one feat in place of one Ability Score Improvement")
	case !asi:
		return nil, refuse(field, LevelUpReasonFeat, "this level has no Ability Score Improvement")
	}
	f, ok := c.feats[fresh[0]]
	if !ok {
		return nil, refuse(field, LevelUpReasonFeat, "not a feat of the content")
	}
	// A feat the sheet already has, picked through a choice, is not taken twice.
	if slices.ContainsFunc(derive(before, c).Features, func(ft Feature) bool { return ft.Key == fresh[0] }) {
		return nil, refuse(field, LevelUpReasonFeat, "the character already has this feat")
	}
	entry := c.featEntry(f)
	// The prerequisite is judged on the sheet with the level gained and without the
	// feat and what it raises, as the guided level-up offered it.
	pre := withoutIncrease(before, after)
	if unmet := c.unmetPrerequisite(entry, pre, derive(pre, c)); len(unmet) > 0 {
		return nil, refuse(field, LevelUpReasonFeatPrerequisite, "the character does not meet the prerequisite of the feat (%s)", unmet[0].Kind)
	}
	return &entry, nil
}

// withoutIncrease is the new sheet without the level's ability increase and feat: what the
// prerequisite of a feat and the room of an increase are judged on.
func withoutIncrease(before, after Build) Build {
	pre := after.clone()
	pre.Feats, pre.ExtraAbilityBonuses = slices.Clone(before.Feats), maps.Clone(before.ExtraAbilityBonuses)
	return pre
}

// checkAbilities checks the ability increase: only at an ASI level, +2 in one
// ability or +1 in two, and none above its ceiling. With a feat taken in its place the
// increase is the feat's own: its ability_increase effect's count of different
// abilities from its list with its value each, and nothing when it has none.
func checkAbilities(before, after Build, asi bool, feat *FeatEntry, c *content) *LevelUpError {
	const field = "full.extra_ability_bonuses"
	raised, total, lerr := abilityIncrease(before, after)
	if lerr != nil {
		return lerr
	}
	if total == 0 && (feat == nil || feat.Increase == nil) {
		return nil
	}
	if !asi {
		return refuse(field, LevelUpReasonAbilityNotDue, "this level has no Ability Score Improvement")
	}
	room := increaseRoom(derive(withoutIncrease(before, after), c))
	switch {
	case feat != nil && feat.Increase == nil:
		return refuse(field, LevelUpReasonAbilityShape, "the feat gives no ability increase")
	case feat != nil:
		return checkFeatIncrease(feat.Increase, before, after, room)
	case total != abilityScoreImprovementPoints:
		return refuse(field, LevelUpReasonAbilityShape, "+2 in one ability or +1 in two")
	}
	for _, a := range raised {
		if before.ExtraAbilityBonuses[a] < 0 {
			e := refuse(field+"."+protoAbility[a], LevelUpReasonAbilityShape, negativeBonusPT)
			e.Code = LevelUpCodeNegativeBonus
			return e
		}
	}
	return checkRaisedWithinRoom(raised, before, after, room)
}

func blockedByNegativeBonus(b Build) []BlockedAbility {
	var out []BlockedAbility
	for _, a := range AllAbilities() {
		if b.ExtraAbilityBonuses[a] < 0 {
			out = append(out, BlockedAbility{Ability: a, ReasonPT: negativeBonusPT})
		}
	}
	return out
}

// maxAbilityStep is the most one ability goes up in one level.
const maxAbilityStep = 2

// abilityIncrease reads the increase from before to after: the abilities raised
// and the points in all. It refuses an ability lowered or raised by more than 2,
// and an ability the rules do not know.
func abilityIncrease(before, after Build) (raised []Ability, total int, lerr *LevelUpError) {
	const field = "full.extra_ability_bonuses"
	for _, a := range AllAbilities() {
		d := after.ExtraAbilityBonuses[a] - before.ExtraAbilityBonuses[a]
		switch {
		case d < 0 || d > maxAbilityStep:
			return nil, 0, refuse(field+"."+protoAbility[a], LevelUpReasonAbilityShape, "an ability goes up by 1 or 2 at most")
		case d > 0:
			raised = append(raised, a)
			total += d
		}
	}
	for a := range after.ExtraAbilityBonuses {
		if _, ok := abilityIndex[a]; !ok {
			return nil, 0, refuse(field, LevelUpReasonAbilityShape, "an unknown ability")
		}
	}
	return raised, total, nil
}

// checkRaisedWithinRoom refuses an ability raised by more than the room it has (see increaseRoom).
func checkRaisedWithinRoom(raised []Ability, before, after Build, room map[Ability]int) *LevelUpError {
	for _, a := range raised {
		if after.ExtraAbilityBonuses[a]-before.ExtraAbilityBonuses[a] > room[a] {
			return refuse("full.extra_ability_bonuses."+protoAbility[a], LevelUpReasonAbilityAbove20, "an ability score cannot pass its limit")
		}
	}
	return nil
}

// checkHitPoints checks the hit points of the new level: the new entry is in
// 1 to the die, and the earlier levels are as they were.
func checkHitPoints(before, after Build, classIdx, die int, c *content) *LevelUpError {
	const field = "full.hit_points"
	if before.HitPoints.Method == HitPointsFixed && after.HitPoints.Method == HitPointsFixed {
		if !slices.Equal(before.HitPoints.Rolls, after.HitPoints.Rolls) {
			return refuse(field+".rolls", LevelUpReasonHitPoints, "the rolls of a fixed sheet do not change")
		}
		return nil
	}
	if after.HitPoints.Method != HitPointsRolled {
		return refuse(field+".method", LevelUpReasonHitPoints, "a sheet that rolls its hit points keeps rolling")
	}
	old := oldRolls(before, c)
	i := rollIndex(before, classIdx)
	rolls := after.HitPoints.Rolls
	if len(rolls) != len(old)+1 || i > len(old) {
		return refuse(field+".rolls", LevelUpReasonHitPoints, "one new roll for the new level")
	}
	if got := slices.Delete(slices.Clone(rolls), i, i+1); !slices.Equal(got, old) {
		return refuse(field+".rolls", LevelUpReasonHitPoints, "the earlier levels do not change")
	}
	if rolls[i] < 1 || rolls[i] > die {
		return refuse(fmt.Sprintf("%s.rolls[%d]", field, i), LevelUpReasonHitPoints, "the roll is 1 to %d", die)
	}
	return nil
}

// checkSpells checks the new cantrips, known or spellbook spells, and
// prepared spells against what the level gives. It also returns the sheet
// fields of the new known spells that are off the class's list, which the
// Bard's Magical Secrets allow (up to offer.AnyClassSpells of them).
func checkSpells(before, after Build, offer LevelUpOffer, list string, swapCantrip bool, sent sentSwaps, c *content) (map[string]bool, *LevelUpError) {
	newKnown, lerr := checkSpellCounts(before, after, offer, swapCantrip, sent)
	if lerr != nil {
		return nil, lerr
	}
	offList := map[string]bool{}
	patron := patronOf(after, offer.Class, c)
	for i, key := range after.SpellsKnown {
		if slices.Contains(newKnown, key) && c.offList(key, list, patron) {
			offList[fmt.Sprintf("full.known_spell_keys[%d]", i)] = true
		}
	}
	if len(offList) > offer.AnyClassSpells {
		return nil, refuse("full.known_spell_keys", LevelUpReasonSpells, "only %d of the new spells may come from another class's list", offer.AnyClassSpells)
	}
	return offList, nil
}

// checkSpellCounts checks the counts of the new cantrips, known (or spellbook)
// spells and prepared spells, with none removed but for what a swap lets go, and returns the new known ones (with a
// known spell swapped, the one taken too).
func checkSpellCounts(before, after Build, offer LevelUpOffer, swapCantrip bool, sent sentSwaps) ([]string, *LevelUpError) {
	newCantrips, removed := added(before.Cantrips, after.Cantrips)
	want := offer.Cantrips
	if swapCantrip {
		// One cantrip given up for another (the table's swap rule): one gone, one more new.
		var gone int
		for _, k := range before.Cantrips {
			if !slices.Contains(after.Cantrips, k) {
				gone++
			}
		}
		removed, want = gone != 1, want+1
	}
	if removed || len(newCantrips) != want {
		return nil, refuse("full.cantrip_keys", LevelUpReasonCantrips, "the level gives %d new cantrips, none removed", offer.Cantrips)
	}
	newKnown, _ := added(before.SpellsKnown, after.SpellsKnown)
	gone, _ := added(after.SpellsKnown, before.SpellsKnown)
	swapSpell, agrees := sent.spellLetGo(gone, offer.KnownSpellSwap)
	wantKnown := offer.Spells
	if swapSpell {
		wantKnown++
	}
	if !agrees || len(newKnown) != wantKnown {
		return nil, refuse("full.known_spell_keys", LevelUpReasonSpells, "the level gives %d new spells, none removed", offer.Spells)
	}
	newPrepared, removed := added(before.SpellsPrepared, after.SpellsPrepared)
	if removed || (len(newPrepared) > 0 && !offer.Prepares) {
		return nil, refuse("full.prepared_spell_keys", LevelUpReasonPrepared, "prepared spells are only added by a class that prepares, none removed")
	}
	return newKnown, nil
}

// patronOf is the subclass of the class classKey whose expanded list (The Fiend)
// is part of the warlock's list for the sheet, or "".
func patronOf(b Build, classKey string, c *content) string {
	patron := ""
	for _, cl := range b.Classes {
		if sub := c.subclasses[cl.Subclass]; cl.Class == classKey && sub != nil && sub.ExpandedList {
			patron = sub.Key
		}
	}
	return patron
}

// expandedSpells are the spells of the patron's expanded list (see patronOf) up to maxLevel that b does not know. None
// for no patron.
func (c *content) expandedSpells(b Build, patron string, maxLevel int) []string {
	if patron == "" {
		return nil
	}
	var out []string
	for _, k := range c.sortedSpellKeys() {
		s := c.spells[k]
		if s.Level >= 1 && s.Level <= maxLevel && slices.Contains(s.Subclasses, patron) && !slices.Contains(b.SpellsKnown, k) {
			out = append(out, k)
		}
	}
	return out
}

// offList says a spell the content has is on neither the list nor the patron's
// expanded list.
func (c *content) offList(key, list, patron string) bool {
	s := c.spells[key]
	return s != nil && !c.onList(s, list) && (patron == "" || !slices.Contains(s.Subclasses, patron))
}

// checkDuplicates refuses a key twice in any list of the new sheet.
func checkDuplicates(b Build) *LevelUpError {
	for _, l := range []struct {
		field, reason string
		keys          []string
	}{
		{"full.cantrip_keys", LevelUpReasonCantrips, b.Cantrips},
		{"full.known_spell_keys", LevelUpReasonSpells, b.SpellsKnown},
		{"full.prepared_spell_keys", LevelUpReasonPrepared, b.SpellsPrepared},
		{"full.feature_choice_keys", LevelUpReasonFeatureChoice, b.FeatureChoices},
		{"full.feat_keys", LevelUpReasonFeat, b.Feats},
		{skillsField, LevelUpReasonSkills, b.SkillProficiencies},
		{expertiseField, LevelUpReasonExpertise, b.Expertise},
	} {
		seen := map[string]bool{}
		for i, k := range l.keys {
			if seen[k] {
				return refuse(fmt.Sprintf("%s[%d]", l.field, i), l.reason, "the same entry twice")
			}
			seen[k] = true
		}
	}
	return nil
}

// checkFeatIncrease checks the increase a feat gave. A feat that raises every ability it lists
// raises each by its value, no more than the room under its ceiling (nothing on an ability
// already there). A feat that lets the player choose raises as many different abilities of its
// list as it asks, or as many as still have room when fewer do, each by its value and none above
// its ceiling (SRD 5.1, Ability Score Improvement: an ability score cannot be raised above 20 by
// it). The room is read from the character's own score, never from an item's.
func checkFeatIncrease(inc *FeatIncrease, before, after Build, room map[Ability]int) *LevelUpError {
	const field = "full.extra_ability_bonuses"
	delta := func(a Ability) int { return after.ExtraAbilityBonuses[a] - before.ExtraAbilityBonuses[a] }
	for _, a := range AllAbilities() {
		if delta(a) != 0 && !slices.Contains(inc.From, a) {
			return refuse(field+"."+protoAbility[a], LevelUpReasonAbilityShape, "the feat raises only the abilities it lists")
		}
	}
	if inc.Count == len(inc.From) {
		return checkFixedFeatIncrease(inc, room, delta)
	}
	return checkChosenFeatIncrease(inc, room, delta)
}

// checkFixedFeatIncrease checks the increase of a feat that raises every ability
// it lists: each by its value, no more than the room under its ceiling.
func checkFixedFeatIncrease(inc *FeatIncrease, room map[Ability]int, delta func(Ability) int) *LevelUpError {
	for _, a := range inc.From {
		if want := max(min(inc.Value, room[a]), 0); delta(a) != want {
			return refuse("full.extra_ability_bonuses."+protoAbility[a], LevelUpReasonAbilityShape, "the feat raises %s by %d, to its limit at most", protoAbility[a], want)
		}
	}
	return nil
}

// checkChosenFeatIncrease checks the increase of a feat that lets the player
// choose: as many different abilities of its list as it asks (or as still have
// room), each by its value and none above its ceiling.
func checkChosenFeatIncrease(inc *FeatIncrease, room map[Ability]int, delta func(Ability) int) *LevelUpError {
	const field = "full.extra_ability_bonuses"
	open, picked := 0, 0
	for _, a := range inc.From {
		if inc.Value <= room[a] {
			open++
		}
		switch d := delta(a); {
		case d == 0:
		case d != inc.Value:
			return refuse(field+"."+protoAbility[a], LevelUpReasonAbilityShape, "the feat raises each ability it picks by %d", inc.Value)
		case d > room[a]:
			return refuse(field+"."+protoAbility[a], LevelUpReasonAbilityAbove20, "an ability score cannot pass its limit")
		default:
			picked++
		}
	}
	if picked != min(inc.Count, open) {
		return refuse(field, LevelUpReasonAbilityShape, "the feat raises %d different abilities by %d each", min(inc.Count, open), inc.Value)
	}
	return nil
}
