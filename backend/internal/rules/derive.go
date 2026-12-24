package rules

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/PuraFome/meuRPG/backend/internal/rules/formula"
	"github.com/PuraFome/meuRPG/backend/internal/rules/srd51"
)

// deriver holds the work of one Derive call. It is used once and thrown
// away; nothing in it outlives the call, and nothing is shared between
// calls except the read-only content.
type deriver struct {
	// b is the Build derived; equip() blanks its Armor and Shield when they are carried,
	// so they are the equipped ones.
	b Build
	c *content
	d *Derived
	// sheetArmor is the armor key of the sheet, equipped or carried (equip() blanks it in b when carried).
	sheetArmor string

	// classes are the Build's classes that exist in the content, in Build
	// order; the first is the starting class.
	classes []ownedClass
	race    *srd51.Race
	subrace *srd51.Subrace

	scores map[Ability]int
	mods   map[Ability]int
	prof   int

	// armor is the worn body armor, or nil; armorCategory is "none" when
	// there is none.
	armor         *srd51.Armor
	armorCategory string

	// tuned are the attack lines the weapon rules were asked about (tuneWeapon), once per key.
	tuned []weaponFacts

	// active are the effects of everything the character has, in a stable
	// order.
	active []activeEffect
	// proficient holds every proficiency key the character has, such as
	// "proficiency:light-armor".
	proficient map[string]bool
	// skillLevel is each skill's proficiency, and automaticSkills the
	// skills the race, background or effects gave (not the player's
	// choice). Both are set by skills().
	skillLevel      map[string]ProficiencyLevel
	automaticSkills map[string]bool

	// owned are the keys of the features, traits, feats and background the sheet has, set by collectEffects;
	// pickedLanguages and pickedTools are the picks that give a language or a tool (proficiency_picks.go); pickedTools
	// holds the ones no placement takes too, which count and give their proficiency.
	owned                        map[string]bool
	pickedLanguages, pickedTools []proficiencyPick
	// unplacedTools are the tool picks of pickedTools that the placement in the owner's choices leaves out (pickfit.go).
	unplacedTools []proficiencyPick
	// groups are the picks of the background's groups (background_groups.go), read once; groupTyped are the labels of the
	// typed gaming sets they gave.
	groups     []groupPick
	groupsRead bool
	groupTyped []string

	// inactiveFeats are the feats the character took and no longer meets the prerequisite
	// of: the sheet lists them but their effects do not apply.
	inactiveFeats map[string]bool
	// lost are those feats and the options lost the same way, with what each lacks.
	lost map[string]*LostPrerequisite

	env *formula.Env
	// activeKeys are the keys of the states that are on (Build.ActiveStates that a state effect
	// of the sheet defines), and whenStates the keys the condition being asked reads by name:
	// active("name") answers from them (gate.go).
	activeKeys map[string]bool
	whenStates map[string]string
	// conditions caches each effect's `when` result: the character does
	// not change during one Derive, and a broken condition must report one
	// Issue, not one per use.
	conditions map[*Effect]bool
	daily      *dailyPicks
	// appliedTagged are the tagged modifiers the engine applied to an attack, so
	// no Hint repeats them.
	appliedTagged map[*Effect]bool

	// original is the Build as it came, before equip (infusion.go); lines are its infusion records read against the
	// content. infused names the gear key of each valid gear record, bonusFrom holds the ones that became an item bonus,
	// and foci are the valid spell focus records: focusBonus is the best one that counts.
	original   Build
	lines      []infusionLine
	infused    map[string]infusionLine
	bonusFrom  map[string]infusionLine
	foci       []infusionLine
	focusBonus int
}

type ownedClass struct {
	key      string
	class    *srd51.Class
	level    int
	subclass *srd51.Subclass
	// customSubclass is the typed name of a subclass outside the content.
	customSubclass string
	index          int // position in Build.Classes, for Issue fields
}

type activeEffect struct {
	owner  string // the feature, trait or background key
	effect *Effect
	// id is the owner's key, "#" and the effect's number in it: what a daily choice is answered by.
	id string
}

func derive(b Build, c *content) Derived {
	d, _ := deriveRounds(b, c)
	d.Notices = c.shieldIdleNotices(b, d)
	points := 0
	for _, due := range c.increasesDue(b, d.Abilities) {
		points += due.missing
	}
	if points > 0 {
		d.OpenChoices = append(d.OpenChoices, OpenChoice{Kind: OpenChoiceAbilityIncrease, Missing: points})
	}
	return d
}

// deriveRounds is derive and the number of times it made the sheet: one for a sheet that loses nothing, and one more
// for each pass that finds an entry lost.
//
// A character that loses a feat's prerequisite cannot use the feat until it has the prerequisite again (SRD 5.1,
// Feats), and the same holds for an option. What the character has is judged with everything in place, and the sheet is
// made again without the entries that no longer fit; the entries judged over that sheet may fit no more either (the
// feat that gave the Strength another asks), so the judgement is repeated until nothing new is lost. An entry once lost
// stays lost, so each pass loses at least one of the entries the sheet has and the repeat ends.
func deriveRounds(b Build, c *content) (Derived, int) {
	d, lost, rounds := c.settleLost(b)
	if len(lost) == 0 {
		return d, rounds
	}
	// What the character has is said over the sheet as it ends up, without the lost entries: the numbers the reader sees.
	for i, is := range d.Issues {
		if is.Lost != nil {
			d.Issues[i].Lost = c.retold(is.Lost, b, d)
			d.Issues[i].Message = d.Issues[i].Lost.SentencePT("", false)
		}
	}
	return d, rounds
}

// settleLost makes the sheet of b without the feats and options whose prerequisite it no longer meets, repeating the
// judgement until nothing new is lost. It returns that sheet, the lost entries by key, and the number of times it made
// the sheet. A character without feats or picks loses nothing.
func (c *content) settleLost(b Build) (Derived, map[string]*LostPrerequisite, int) {
	d := deriveWith(b, c, nil)
	if len(b.Feats) == 0 && len(b.FeatureChoices) == 0 {
		return d, nil, 1
	}
	var lost map[string]*LostPrerequisite
	rounds := 1
	for range len(b.Feats) + len(b.FeatureChoices) + len(c.pickedChoiceFeats(b, ownedBy(b, d))) {
		if !c.addNewlyLost(&lost, b, d) {
			break
		}
		d = deriveWith(b, c, lost)
		rounds++
	}
	return d, lost, rounds
}

// addNewlyLost judges the feats and the options of b over the sheet d and adds to *lost the ones not in it yet, each
// with what it lacks on d. It says whether it added any.
func (c *content) addNewlyLost(lost *map[string]*LostPrerequisite, b Build, d Derived) bool {
	added := false
	for _, judged := range []map[string]*LostPrerequisite{c.lostFeats(b, d), c.lostOptions(b, d)} {
		for k, l := range judged {
			if _, ok := (*lost)[k]; ok {
				continue
			}
			if *lost == nil {
				*lost = map[string]*LostPrerequisite{}
			}
			(*lost)[k] = l
			added = true
		}
	}
	return added
}

// deriveWith is derive with the feats and options in lost (by key) listed but not applied; each is told with what
// it lacks as the sheet with them in place had it.
func deriveWith(b Build, c *content, lost map[string]*LostPrerequisite) Derived {
	return *deriverOf(b, c, lost).d
}

// deriverOf is the deriver of deriveWith after it has made the sheet.
func deriverOf(b Build, c *content, lost map[string]*LostPrerequisite) *deriver {
	d := &Derived{ContentVersion: c.version}
	var inactive map[string]bool
	for k := range lost {
		if inactive == nil {
			inactive = map[string]bool{}
		}
		inactive[k] = true
	}
	x := &deriver{b: b, c: c, d: d, proficient: map[string]bool{}, conditions: map[*Effect]bool{}, appliedTagged: map[*Effect]bool{}, inactiveFeats: inactive, lost: lost}

	x.original, x.lines = b, c.infusionLines(b, true, lost)
	x.equip()
	x.applyInfusions()
	x.resolve()
	x.resolveArmor()
	x.names()
	x.abilities()
	x.levelAndProficiency()
	x.collectEffects()
	x.collectActiveStates()
	x.buildEnv()
	x.abilityEffects()
	x.proficiencies()
	x.savingThrows()
	x.skills()
	x.armorClass()
	x.hitPoints()
	x.speedAndSenses()
	x.languages()
	x.grantedSpells()
	x.spellcasting()
	x.rangedAttacks()
	x.spellRanges()
	x.attacks()
	x.itemModifiers()
	x.infusionStatuses()
	x.resourcesAndActions()
	x.cantripOptions() // after the options are worked out: they need the resources
	x.effectHints()
	x.choiceEffects()
	x.checkChoices()
	x.checkOptionPrerequisites()
	x.dropReplacedTiers()
	// Only an issue tied to a table entry is ever blamed on a change.
	for i := range d.Issues {
		if len(d.Issues[i].Keys) == 0 {
			d.Issues[i].ChangeMessage, d.Issues[i].ChangeSubject = "", ""
		}
	}
	return x
}

// dropReplacedTiers takes out of Features the lower tiers that a higher one
// the character has replaces, so the sheet lists a scaling feature once, at
// its current tier. It runs last: the lower tier's effects, choices and
// options are all counted before it goes.
func (x *deriver) dropReplacedTiers() {
	replaced := map[string]bool{}
	for _, a := range x.active {
		if a.effect.Type == "replaces" {
			replaced[a.effect.Replaces] = true
		}
	}
	if len(replaced) == 0 {
		return
	}
	x.d.Features = slices.DeleteFunc(x.d.Features, func(f Feature) bool { return replaced[f.Key] })
}

// issue records a problem on the sheet.
func (x *deriver) issue(code, field, format string, args ...any) {
	x.d.Issues = append(x.d.Issues, Issue{Code: code, Field: field, Message: fmt.Sprintf(format, args...), Keys: x.issueKeys(code, field)})
}

// lostIssue records the issue of a lost feat or option: its Message names nobody and no hidden entry, and Issue.Lost
// tells the sentence to each reader.
func (x *deriver) lostIssue(code, field string, l *LostPrerequisite) {
	x.d.Issues = append(x.d.Issues, Issue{Code: code, Field: field, Message: l.SentencePT("", false), Keys: x.issueKeys(code, field), Lost: l})
}

// issueChange records an issue and, when it is tied to a table entry, the
// sentence "A classe mudou" tells it with (Issue.ChangeMessage).
func (x *deriver) issueChange(code, field, subject, change, message string) {
	x.d.Issues = append(x.d.Issues, Issue{Code: code, Field: field, Message: message, Keys: x.issueKeys(code, field), ChangeMessage: change, ChangeSubject: subject})
}

// countedPast records, on the issue just raised, how far its count is past the number.
func (x *deriver) countedPast(of string, n int) {
	x.d.Issues[len(x.d.Issues)-1].past = countPast{of: of, n: n}
}

// countPT writes a count with its noun in Portuguese: "1 perícia", "2 perícias".
func countPT(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// tieToOfferers ties the last issue (an SRD option the sheet no longer has the
// feature for) to the table entries whose features offer options of the same SRD
// set: the entry where that option set comes from. An entry that has nothing to do
// with the option is never blamed (a table subclass of another class), and the
// returned key is the first of them, for the sentence.
func (x *deriver) tieToOfferers(parent string) string {
	if len(x.c.entryRevision) == 0 || parent == "" {
		return ""
	}
	last := &x.d.Issues[len(x.d.Issues)-1]
	first := ""
	for _, a := range x.active {
		entry := x.offeringEntry(a)
		if entry == "" || !x.offersOptionOf(a.effect, parent) {
			continue
		}
		if !slices.Contains(last.Keys, entry) {
			last.Keys = append(last.Keys, entry)
		}
		if first == "" {
			first = entry
		}
	}
	slices.Sort(last.Keys)
	return first
}

// offeringEntry is the table class or subclass whose table feature a has a
// feature choice from, or "" when a is no such choice.
func (x *deriver) offeringEntry(a activeEffect) string {
	e := a.effect
	if e.Type != "choice" || e.Choice != "feature" || !isTableKey(a.owner) {
		return ""
	}
	f := x.c.features[a.owner]
	if f == nil {
		return ""
	}
	entry := f.Class
	if f.Subclass != "" {
		entry = f.Subclass
	}
	if !isTableKey(entry) {
		return ""
	}
	return entry
}

// offersOptionOf says whether a feature choice offers an option of the SRD set
// under parent.
func (x *deriver) offersOptionOf(e *Effect, parent string) bool {
	return slices.ContainsFunc(e.From, func(from string) bool {
		of := x.c.features[from]
		return of != nil && x.optionParent(from, of.Parent) == parent
	})
}

// issueKeys are the table keys an issue depends on (Issue.Keys): the key at the
// field it points at, and, by what the code is about, the keys whose content the
// problem is computed from. A formula that failed at run time may come from any
// feature of the build, so it depends on all the table keys it has.
func (x *deriver) issueKeys(code, field string) []string {
	if len(x.c.entryRevision) == 0 {
		return nil // the SRD content or a table with nothing: no key to blame
	}
	all := BuildKeys(x.b)
	seen := map[string]bool{}
	var out []string
	add := func(key string) {
		if isTableKey(key) && !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	for _, kf := range all {
		if kf.Field == field {
			add(kf.Key)
		}
	}
	g := issueGroupsOf(code)
	for _, kf := range all {
		if g.covers(kf.Field) {
			add(kf.Key)
		}
	}
	slices.Sort(out)
	return out
}

// issueGroups are which fields of the sheet the numbers behind an issue code
// come from.
type issueGroups struct {
	classes, race, background, spells bool
}

// issueGroupsOf is the groups of an issue code; a code not listed has none.
func issueGroupsOf(code string) issueGroups {
	switch code {
	case IssueSkillCount, IssueExpertise, IssuePickFit, IssueMulticlass, IssueSubclassLevel, IssueArmorProficiency:
		return issueGroups{classes: true, race: true, background: true}
	case IssueSpellCount, IssueSpellLevel, IssueSpellNotOnList, IssueHitPointRolls, IssueLevel:
		return issueGroups{classes: true}
	case IssueRaceBonus, IssueRaceSize:
		return issueGroups{race: true}
	case IssueFormula:
		return issueGroups{classes: true, race: true, background: true, spells: true}
	}
	return issueGroups{}
}

// covers says whether a field of BuildKeys is in one of the groups.
func (g issueGroups) covers(field string) bool {
	switch {
	case g.classes && (strings.Contains(field, ".classes[") || field == "full.classes"):
		return true
	case g.race && (field == "full.race_key" || field == "full.subrace_key"):
		return true
	case g.background && field == "full.background_key":
		return true
	}
	return g.spells && (strings.Contains(field, "_spell_keys[") || strings.Contains(field, "cantrip_keys["))
}

// resolve looks up the race, subrace and classes, turning unknown keys into
// Issues so the rest of Derive can rely on what it finds.
func (x *deriver) resolve() {
	x.resolveRace()
	if len(x.b.Classes) == 0 {
		x.issue(IssueMissing, "full.classes", "Escolha uma classe.")
	}
	seen := map[string]bool{}
	for i, cl := range x.b.Classes {
		x.resolveClass(i, cl, seen)
	}
}

// resolveRace looks up the race and the subrace.
func (x *deriver) resolveRace() {
	c := x.c
	switch r, ok := c.races[x.b.Race]; {
	case x.b.Race == "":
		x.issue(IssueMissing, "full.race_key", "Escolha uma raça.")
	case !ok:
		x.issue(IssueUnknownKey, "full.race_key", "A raça escolhida não existe no conteúdo %s.", c.version)
	default:
		x.race = r
		x.pickSize()
	}
	if x.b.Subrace == "" {
		return
	}
	s, ok := c.subraces[x.b.Subrace]
	switch {
	case !ok:
		x.issue(IssueUnknownKey, "full.subrace_key", "A sub-raça escolhida não existe no conteúdo %s.", c.version)
	case x.race == nil || s.Race != x.race.Key:
		x.issue(IssueUnknownKey, "full.subrace_key", "A sub-raça não é da raça escolhida.")
	default:
		x.subrace = s
	}
}

// pickSize sets the character's size: the race's own, or the one the player picked among the
// sizes the race offers. A size the race does not offer is an issue, and the race's own counts.
func (x *deriver) pickSize() {
	x.d.Size = x.race.Size
	pick := x.b.Size
	if pick == "" {
		return
	}
	switch offered := x.c.raceSizes[x.race.Key]; {
	case slices.Contains(offered, pick):
		x.d.Size = pick
	case len(offered) == 0:
		x.issue(IssueRaceSize, "full.size", "%s não tem escolha de tamanho.", x.c.namePT(x.race.Key))
	default:
		x.issue(IssueRaceSize, "full.size", "%s: escolha um destes tamanhos: %s.", x.c.namePT(x.race.Key), strings.Join(x.c.sizeNamesPT(offered), " ou "))
	}
}

// sizeNamesPT are the sizes in Portuguese, in the order given.
func (c *content) sizeNamesPT(sizes []string) []string {
	out := make([]string, len(sizes))
	for i, s := range sizes {
		out[i] = sizeNamePT[s]
	}
	return out
}

// resolveClass looks up the i-th class of the Build and its subclass, and
// adds it to x.classes unless it is unknown or already seen.
func (x *deriver) resolveClass(i int, cl ClassLevel, seen map[string]bool) {
	c := x.c
	field := fmt.Sprintf("full.classes[%d]", i)
	class, ok := c.classes[cl.Class]
	if !ok {
		x.issue(IssueUnknownKey, field+".class_key", "A classe escolhida não existe no conteúdo %s.", c.version)
		return
	}
	if seen[cl.Class] {
		x.issue(IssueUnknownKey, field+".class_key", "A classe %s aparece duas vezes.", c.namePT(cl.Class))
		return
	}
	seen[cl.Class] = true
	level := min(max(cl.Level, 1), MaxLevel)
	oc := ownedClass{key: cl.Class, class: class, level: level, index: i, customSubclass: cl.CustomSubclassName}
	if cl.Subclass != "" {
		oc.subclass = x.resolveSubclass(field, cl.Subclass, oc)
	}
	x.classes = append(x.classes, oc)
}

// resolveSubclass looks up a class's subclass: nil with an Issue when it is not
// of the class; the subclass, with an Issue, when the class level is below the
// one that chooses it.
func (x *deriver) resolveSubclass(field, key string, oc ownedClass) *srd51.Subclass {
	c := x.c
	sub, ok := c.subclasses[key]
	switch {
	case !ok || sub.Class != oc.key:
		x.issue(IssueUnknownKey, field+".subclass_key", "A subclasse escolhida não é de %s.", c.namePT(oc.key))
		return nil
	case oc.level < oc.class.SubclassLevel:
		x.issueChange(IssueSubclassLevel, field+".subclass_key", oc.key,
			fmt.Sprintf("agora escolhe a subclasse no nível %d; esta ficha tem nível %d nela.", oc.class.SubclassLevel, oc.level),
			fmt.Sprintf("%s escolhe a subclasse no nível %d.", c.namePT(oc.key), oc.class.SubclassLevel))
	}
	return sub
}

// startingClass is the key of the class the character began with, "" with no class.
func (x *deriver) startingClass() string {
	if len(x.classes) == 0 {
		return ""
	}
	return x.classes[0].key
}

// levelAndProficiency sets the total level and the proficiency bonus.
func (x *deriver) levelAndProficiency() {
	total := 0
	for _, oc := range x.classes {
		total += oc.level
	}
	if total > MaxLevel {
		x.issue(IssueLevel, "full.classes", "O nível total passa de %d; os cálculos usam %d.", MaxLevel, MaxLevel)
		total = MaxLevel
	}
	x.d.TotalLevel = total
	x.d.NextLevelXP, _ = x.c.nextLevelXP(total) // 0 at level 20
	// The proficiency bonus follows the total character level: +2 at levels
	// 1-4, +3 at 5-8, and so on (the same column in every class table).
	x.prof = 2 + (max(total, 1)-1)/4
	if len(x.classes) > 0 {
		if row := x.c.classLevels[x.classes[0].key][max(total, 1)-1]; row.ProfBonus > 0 {
			x.prof = row.ProfBonus
		}
	}
	x.d.ProficiencyBonus = x.prof
}

// collectEffects gathers everything the character has (race and subrace
// traits, background, class and subclass features up to each class level,
// and the chosen options), in a stable order. It fills Derived.Features
// on the way.
// The race's traits come first, minus those the subrace replaces, then the subrace's
// own traits, and last the picked options (col.options).
func (x *deriver) collectEffects() {
	col := &collector{x: x, owned: map[string]bool{}}
	col.raceTraits(x.race)
	col.subraceTraits(x.subrace)
	col.background()
	col.classFeatures()
	col.feats()
	x.choiceFeats(col.owned, col.add, col.feature)
	col.options()
	col.items()
	x.owned = col.owned
}

// collector is the state collectEffects works with: the keys the character owns,
// so far, and the deriver the effects and the features go to.
type collector struct {
	x     *deriver
	owned map[string]bool
}

// add makes the effects of a feature, trait or feat active, once.
func (col *collector) add(key string) {
	if col.owned[key] {
		return
	}
	col.owned[key] = true
	col.addEffects(key)
}

// addEffects makes the effects of key active.
func (col *collector) addEffects(key string) {
	var picks map[string]string
	for i, e := range col.x.c.effects[key] {
		id := key + "#" + strconv.Itoa(i)
		if len(e.picks) > 0 {
			// An effect of a feat that reads a pick applies with the pick written out, or not at all.
			if picks == nil {
				picks = col.x.featPicks(key)
			}
			r, ok := col.x.c.resolvePicks(e, picks)
			if !ok {
				continue
			}
			e = r
		}
		if e.Duration == DurationShortRest && e.Type == "proficiency" {
			col.x.d.RestBound = true
		}
		col.x.active = append(col.x.active, activeEffect{owner: key, effect: e, id: id})
	}
}

// featPicks are the picks of the named choices of a feat the sheet applies, by name.
// The valid ones are also kept in Derived.FeatPicks.
func (x *deriver) featPicks(owner string) map[string]string {
	picks := x.c.pickValues(x.b.FeatureChoices, owner)
	for name, v := range picks {
		if x.d.FeatPicks == nil {
			x.d.FeatPicks = map[string]string{}
		}
		x.d.FeatPicks[PickChoiceKey(owner, name)] = v
	}
	return picks
}

// feature lists a feature on the sheet.
func (col *collector) feature(key, name, source string, level int, desc []string) {
	x := col.x
	x.d.Features = append(x.d.Features, Feature{
		Key: key, Name: name, NamePT: x.c.namePT(key), Source: source, Level: level,
		SourcePT: x.sourcePT(source, level), Description: x.c.withSwapLine(key, source, level, desc), SummaryPT: x.optionSummary(key),
	}.withTextPT(x.c))
}

// raceTraits adds the race and the traits of it the subrace does not replace.
func (col *collector) raceTraits(r *srd51.Race) {
	if r != nil {
		col.traitsOf(r.Key, col.x.raceTraitKeys())
	}
}

func (col *collector) subraceTraits(r *srd51.Subrace) {
	if r != nil {
		col.traitsOf(r.Key, r.Traits)
	}
}

// raceTraitKeys are the traits the character has from the race: all of them, but those
// the subrace replaces.
func (x *deriver) raceTraitKeys() []string {
	if x.race == nil {
		return nil
	}
	if x.subrace == nil || len(x.subrace.ReplacesTraitKeys) == 0 {
		return x.race.Traits
	}
	return slices.DeleteFunc(slices.Clone(x.race.Traits), func(k string) bool {
		return slices.Contains(x.subrace.ReplacesTraitKeys, k)
	})
}

// traitsOf adds a race or a subrace and the traits of it the content has.
func (col *collector) traitsOf(source string, traits []string) {
	col.add(source)
	for _, t := range traits {
		if tr, ok := col.x.c.traits[t]; ok {
			col.add(t)
			col.feature(t, tr.Name, source, 0, tr.Desc)
		}
	}
}

// background adds the background's feature, or the player's own background, or
// the issue that there is none.
func (col *collector) background() {
	x := col.x
	bg, ok := x.c.backgrounds[x.b.Background]
	switch {
	case ok:
		col.add(bg.Key)
		col.add(bg.Feature.Key)
		col.feature(bg.Feature.Key, bg.Feature.Name, bg.Key, 0, bg.Feature.Desc)
	case x.b.Background != "":
		x.issue(IssueUnknownKey, "full.background_key", "O antecedente escolhido não existe no conteúdo %s.", x.c.version)
	case x.customBackground():
		col.customBackgroundFeature()
	default:
		x.issue(IssueMissing, "full.background_key", "Escolha um antecedente.")
	}
}

// customBackgroundFeature lists the feature of the player's own background (SRD
// 5.1 "Customizing a Background"): it is the player's text, like a table
// background's text feature.
func (col *collector) customBackgroundFeature() {
	x := col.x
	if x.b.CustomBackgroundFeatureName == "" && x.b.CustomBackgroundFeature == "" {
		return
	}
	var desc []string
	if x.b.CustomBackgroundFeature != "" {
		desc = []string{x.b.CustomBackgroundFeature}
	}
	x.d.Features = append(x.d.Features, Feature{
		Key: CustomBackgroundFeatureKey, Name: x.b.CustomBackgroundFeatureName, NamePT: x.b.CustomBackgroundFeatureName,
		Source: CustomBackgroundKey, SourcePT: x.b.CustomBackgroundName, Description: desc,
	})
}

// classFeatures adds each class and subclass and their features up to the level
// of the class.
func (col *collector) classFeatures() {
	x := col.x
	replacedByFeat := map[string]bool{}
	hasFeat := make(map[string]struct{}, len(x.b.Feats))
	for _, f := range x.b.Feats {
		hasFeat[f] = struct{}{}
	}
	for feat, slot := range x.b.FeatSlots {
		if _, ok := hasFeat[feat]; ok {
			replacedByFeat[slot] = true
		}
	}
	for _, oc := range x.classes {
		// The effects of a class itself (the bard's three instruments) are the starting class's: a later class gives
		// its multiclass proficiencies alone.
		if oc.key == x.startingClass() {
			col.add(oc.key)
		} else {
			col.owned[oc.key] = true
		}
		if oc.subclass != nil {
			col.add(oc.subclass.Key)
		}
		for lvl := 1; lvl <= oc.level; lvl++ {
			col.classLevel(oc, lvl, replacedByFeat)
		}
	}
}

// classLevel adds the features a class, and its subclass, give at one level.
func (col *collector) classLevel(oc ownedClass, lvl int, replacedByFeat map[string]bool) {
	c := col.x.c
	for _, fk := range c.classLevels[oc.key][lvl-1].Features {
		if replacedByFeat[fk] {
			continue // a feat was taken in its place
		}
		col.levelFeature(fk, oc.key, lvl)
	}
	if oc.subclass == nil {
		return
	}
	row := c.subclassLevels[oc.subclass.Key][lvl]
	if row == nil {
		return
	}
	for _, fk := range row.Features {
		col.levelFeature(fk, oc.subclass.Key, lvl)
	}
}

// levelFeature adds a feature of a class or a subclass, when the content has it.
func (col *collector) levelFeature(key, source string, level int) {
	if f, ok := col.x.c.features[key]; ok {
		col.add(key)
		col.feature(key, f.Name, source, level, f.Desc)
	}
}

// feats adds the feats the character took, which apply like features. A key the
// content does not have is an issue, not a failure: the sheet still opens.
func (col *collector) feats() {
	x := col.x
	for i, key := range x.b.Feats {
		f, ok := x.c.feats[key]
		if !ok {
			x.issue(IssueUnknownKey, fmt.Sprintf("full.feat_keys[%d]", i), "O talento escolhido não existe no conteúdo %s.", x.c.version)
			continue
		}
		if x.inactiveFeats[key] {
			x.lostIssue(IssueFeatPrerequisite, fmt.Sprintf("full.feat_keys[%d]", i), x.lost[key])
		} else {
			col.add(key)
		}
		col.feature(key, f.Name, key, 0, f.Desc)
		col.featSlot(key)
	}
}

// featSlot says, on the feat just listed, where it was taken: in place of an
// Ability Score Improvement.
func (col *collector) featSlot(key string) {
	x := col.x
	slot, ok := x.b.FeatSlots[key]
	if !ok {
		return
	}
	if sf := x.c.features[slot]; sf != nil {
		last := &x.d.Features[len(x.d.Features)-1]
		last.Level, last.SourcePT = sf.Level, fmt.Sprintf("Talento · %s %d", x.c.namePT(sf.Class), sf.Level)
	}
}

// options adds the chosen options. They count only while their parent feature or
// trait is owned, so a fighting style disappears with the fighter levels.
func (col *collector) options() {
	x := col.x
	pickedNames := map[string]bool{}
	for i, key := range x.b.FeatureChoices {
		field := fmt.Sprintf("full.feature_choice_keys[%d]", i)
		switch {
		case x.c.choiceValueOK(key):
			// A pick of the choice engine (choicegroups.go), which checks it.
		case strings.HasPrefix(key, featureKeyPrefix), strings.HasPrefix(key, OptionKeyPrefix):
			col.featureOption(field, key, pickedNames)
		case strings.HasPrefix(key, "trait:"):
			col.traitOption(field, key)
		default:
			x.issue(IssueUnknownKey, field, "A opção escolhida não existe no conteúdo %s.", x.c.version)
		}
	}
}

// featureOption adds the option of a feature the character picked, or says why it
// does not count.
func (col *collector) featureOption(field, key string, pickedNames map[string]bool) {
	x := col.x
	f, ok := x.c.features[key]
	if !ok {
		x.issue(IssueUnknownKey, field, "A opção escolhida não existe no conteúdo %s.", x.c.version)
		return
	}
	parent := x.optionParent(key, f.Parent)
	if parent == "" || !col.owned[parent] {
		// A table feature may offer an SRD option (a fighting style).
		parent = x.offeredParent(key, col.owned)
	}
	if parent == "" || !col.owned[parent] {
		if feat := x.lostOfferer(key, f); feat != "" {
			col.lostOffered(field, key, f, feat, pickedNames)
			return
		}
		col.optionNotOffered(field, key, f)
		return
	}
	// An option can be taken once: the same style from a second class
	// (Defense from the fighter and the paladin) is not a second one.
	if pickedNames[f.Name] {
		x.issue(IssueChoiceCount, field, "%s já foi escolhida: ela vale uma vez só.", x.c.namePT(key))
		return
	}
	pickedNames[f.Name] = true
	if !x.inactiveFeats[key] { // an option whose prerequisite is lost stays listed and does not apply
		col.add(key)
	}
	col.feature(key, f.Name, parent, x.featureLevel(parent), f.Desc)
	col.offeredBy(parent)
}

// lostOfferer is the lost feat (or option) whose choice offers the option key, or "": the pick is not one nothing offers,
// its feat is there and does not apply.
func (x *deriver) lostOfferer(key string, f *srd51.Feature) string {
	for _, p := range append([]string{x.optionParent(key, f.Parent)}, x.c.offerers(key)...) {
		if p != "" && x.inactiveFeats[p] {
			return p
		}
	}
	return ""
}

// lostOffered lists the option of a lost feat and says it is lost: it stays on the sheet, gives nothing, and reads as an
// option that needs its feat (board 580-05).
func (col *collector) lostOffered(field, key string, f *srd51.Feature, feat string, pickedNames map[string]bool) {
	x := col.x
	pickedNames[f.Name] = true
	col.feature(key, f.Name, feat, 0, f.Desc)
	col.offeredBy(feat)
	x.lostIssue(IssueOptionPrerequisite, field, x.c.lostOffered(key, feat))
	x.tieToOwners(&x.d.Issues[len(x.d.Issues)-1], key)
}

// offeredBy marks the feature just listed as an option of parent: its row reads "Opção de <parent>" (board 580-05).
func (col *collector) offeredBy(parent string) {
	last := &col.x.d.Features[len(col.x.d.Features)-1]
	last.OptionOfPT = col.x.c.namePT(parent)
	last.OptionOfKey = parent
}

// optionNotOffered is the issue of a pick that nothing on the sheet offers, tied
// to the table entry that used to offer it, when there is one.
func (col *collector) optionNotOffered(field, key string, f *srd51.Feature) {
	x := col.x
	c := x.c
	named, change := fmt.Sprintf("%s não vale para este personagem.", c.namePT(key)), fmt.Sprintf("a escolha %s não vale mais: nada na ficha oferece essa opção.", c.namePT(key))
	x.issueChange(IssueUnknownKey, field, "", change, named)
	last := &x.d.Issues[len(x.d.Issues)-1]
	if c.hidden(key) {
		// The entry is one the players may not read: the sentence names it for the master alone (Issue.Named).
		last.Named, last.Message = named, "Uma opção não vale para este personagem."
		last.ChangeMessage = "uma das escolhas não vale mais: nada na ficha oferece essa opção."
	}
	if entry := x.tieToOfferers(x.optionParent(key, f.Parent)); entry != "" {
		last = &x.d.Issues[len(x.d.Issues)-1]
		last.ChangeSubject = entry
		last.ChangeMessage = fmt.Sprintf("agora não oferece a escolha %s; ela não vale mais nesta ficha.", c.namePT(key))
		if last.Named != "" {
			last.ChangeMessage = "agora não oferece uma das escolhas; ela não vale mais nesta ficha."
		}
	}
}

// traitOption adds the option of a trait the character picked, when the trait
// that offers it is owned.
func (col *collector) traitOption(field, key string) {
	x := col.x
	t, ok := x.c.traits[key]
	if !ok || t.Parent == "" || !col.owned[t.Parent] {
		x.issue(IssueUnknownKey, field, "A opção escolhida não vale para este personagem.")
		return
	}
	col.add(key)
	col.feature(key, t.Name, t.Parent, 0, t.Desc)
	col.offeredBy(t.Parent)
}

// optionSummary is the one-line rule of a chosen option, or "".
func (x *deriver) optionSummary(key string) string {
	ch := x.c.choices
	if ch == nil {
		return ""
	}
	if a, ok := ch.ancestryByTrait[key]; ok {
		return fmt.Sprintf("%s · %s · teste de %s", x.c.namePT(a.DamageType), breathShapePT(a), x.c.namePT(a.Save))
	}
	if a, ok := ch.ancestryByFeature[key]; ok {
		return x.c.namePT(a.DamageType)
	}
	return ch.summaries[key]
}

// sourcePT says where a feature comes from, in Portuguese: "Mago 1",
// "Evocação (Mago 2)", "Gnomo".
func (x *deriver) sourcePT(source string, level int) string {
	c := x.c
	switch {
	case strings.HasPrefix(source, "feat:"):
		return "Talento"
	case strings.HasPrefix(source, "class:"):
		return fmt.Sprintf("%s %d", c.namePT(source), level)
	case strings.HasPrefix(source, "subclass:"):
		if sub, ok := c.subclasses[source]; ok {
			return fmt.Sprintf("%s (%s %d)", c.namePT(source), c.namePT(sub.Class), level)
		}
	case strings.HasPrefix(source, featureKeyPrefix), strings.HasPrefix(source, "trait:"):
		// An option: say where its parent comes from.
		for _, f := range x.d.Features {
			if f.Key == source {
				return f.SourcePT
			}
		}
	}
	return c.namePT(source)
}

// featureLevel is the level at which the character got an owned feature,
// or 0 for traits.
func (x *deriver) featureLevel(key string) int {
	for _, f := range x.d.Features {
		if f.Key == key {
			return f.Level
		}
	}
	return 0
}

// names fills the display names of the race, background and classes.
func (x *deriver) names() {
	c := x.c
	if x.race != nil {
		x.d.RaceNamePT = c.namePT(x.race.Key)
	}
	if x.subrace != nil {
		x.d.SubraceNamePT = c.namePT(x.subrace.Key)
	}
	if _, ok := c.backgrounds[x.b.Background]; ok {
		x.d.BackgroundNamePT = c.namePT(x.b.Background)
		x.d.BackgroundEquipmentPT = x.groupEquipment(c.bgEquipment[x.b.Background])
	} else if x.b.Background == "" {
		x.d.BackgroundNamePT = x.b.CustomBackgroundName
		x.d.BackgroundEquipmentPT = x.b.CustomBackgroundEquipment
	}
	for _, oc := range x.classes {
		dc := DerivedClass{ClassKey: oc.key, NamePT: c.namePT(oc.key), Level: oc.level, SubclassNamePT: oc.customSubclass}
		if oc.subclass != nil {
			dc.SubclassNamePT = c.namePT(oc.subclass.Key)
		}
		x.d.Classes = append(x.d.Classes, dc)
	}
}

// optionParent finds the feature that offers option key. 5e-database marks
// most options with a parent; a few (such as metamagic-twinned-spell) are
// only listed in their parent's options.
func (x *deriver) optionParent(key, parent string) string {
	if parent != "" {
		return parent
	}
	return x.c.optionParents[key]
}

// offeredParent finds the table feature the character owns that offers option
// key, or "".
func (x *deriver) offeredParent(key string, owned map[string]bool) string {
	for _, p := range x.c.offerers(key) {
		if owned[p] {
			return p
		}
	}
	return ""
}

// buildEnv gives formulas their view of the character.
func (x *deriver) buildEnv() {
	levels := map[string]int{}
	for _, oc := range x.classes {
		levels[strings.TrimPrefix(oc.key, "class:")] = oc.level
	}
	x.env = &formula.Env{
		Level:      func() int { return x.d.TotalLevel },
		ClassLevel: func(class string) int { return levels[class] },
		Mod:        func(a string) int { return x.mods[Ability(a)] },
		Score:      func(a string) int { return x.scores[Ability(a)] },
		Prof:       func() int { return x.prof },
		Armor:      func() string { return x.armorCategory },
		Shield:     x.shieldWielded,
		Active:     func(name string) bool { return x.stateOn(x.whenStates[name]) },
		SpeedWalk:  func() int { return x.d.SpeedWalkFt },
	}
}

// applies says whether an active effect's condition holds. A broken
// condition becomes an Issue and the effect is skipped.
func (x *deriver) applies(a activeEffect) bool {
	if a.effect.Type == "proficiency" && a.effect.Duration == DurationShortRest && x.b.ShortRested {
		return false // lasts until a short rest, and one was taken since the last long rest
	}
	// A resistance holds in a state through Content.Resistances, which asks gateOpen itself.
	if a.effect.Type != "resistance" && !x.gateOpen(a) {
		return false
	}
	if a.effect.when == nil {
		return true
	}
	if ok, cached := x.conditions[a.effect]; cached {
		return ok
	}
	x.whenStates = a.effect.whenStates
	ok, err := a.effect.when.Bool(x.env)
	if err != nil {
		x.issue(IssueFormula, "", "Um efeito de %s foi ignorado: a condição falhou.", x.c.namePT(a.owner))
		ok = false
	}
	x.conditions[a.effect] = ok
	return ok
}

// value runs a modifier's formula. ok is false when it fails (an Issue is
// recorded).
func (x *deriver) value(a activeEffect) (int, bool) {
	n, err := a.effect.value.Int(x.env)
	if err != nil {
		x.issue(IssueFormula, "", "Um efeito de %s foi ignorado: a fórmula falhou.", x.c.namePT(a.owner))
		return 0, false
	}
	return n, true
}

// modifiers applies every untagged modifier for target to base, in order:
// set replaces, max keeps the larger, add adds.
func (x *deriver) modifiers(target string, base int) int {
	return x.modifiersOf("", target, base)
}

// modifiersOf is modifiers limited to the effects of one owner; an empty owner is every owner.
func (x *deriver) modifiersOf(owner, target string, base int) int {
	for _, a := range x.active {
		e := a.effect
		if e.Type != "modifier" || e.Target != target || len(e.Tags) > 0 || (owner != "" && a.owner != owner) || !x.applies(a) {
			continue
		}
		v, ok := x.value(a)
		if !ok {
			continue
		}
		switch e.Mode {
		case "set":
			base = v
		case "max":
			base = max(base, v)
		case "add":
			base += v
		}
	}
	return base
}

// hasHandler says whether an active effect names this handler.
func (x *deriver) hasHandler(name string) bool {
	for _, a := range x.active {
		if a.effect.Type == "handler" && a.effect.Handler == name {
			return true
		}
	}
	return false
}

// customBackground says the sheet has a background of the player's own: no
// background key, and any of its parts filled in.
func (x *deriver) customBackground() bool {
	b := x.b
	return b.Background == "" && (b.CustomBackgroundName != "" || len(b.CustomBackgroundSkills) > 0 || x.customBackgroundStarted())
}

// customBackgroundStarted says any of the parts SRD 5.1 "Customizing a
// Background" adds to the name and the skills (the tools or languages, the
// feature, the equipment) is filled in: the sheet was written by an editor that
// knows them.
func (x *deriver) customBackgroundStarted() bool {
	b := x.b
	return len(b.CustomBackgroundProficiencies) > 0 || b.CustomBackgroundFeatureName != "" || b.CustomBackgroundFeature != "" || b.CustomBackgroundEquipment != ""
}
