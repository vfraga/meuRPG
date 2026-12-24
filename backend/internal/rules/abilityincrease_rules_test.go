package rules

import (
	"errors"
	"maps"
	"slices"
	"testing"
)

const negativeBonusReason = "Tem bônus manual negativo. Tire-o antes de aumentar."

// sequence is a small repeatable generator (splitmix64) for the sheets of the property test.
type sequence struct{ state uint64 }

func (d *sequence) IntN(n int) int {
	d.state += 0x9e3779b97f4a7c15
	z := d.state
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return int(((z ^ z>>31) & 0x7fffffff)) % n
}

func (d *sequence) Shuffle(n int, swap func(i, j int)) {
	for i := n - 1; i > 0; i-- {
		swap(i, d.IntN(i+1))
	}
}

// propertyContent has a table race of each kind and the feats that raise an ability.
func propertyContent(t *testing.T) (*Content, []string) {
	t.Helper()
	race := func(slug string, sets ...[]int) TableRace {
		r := TableRace{
			TableEntry: TableEntry{Key: "race:" + slug + tableSuffix, NamePT: "Raça " + slug},
			Size:       "Medium", SpeedFt: 30, Languages: []string{"language:common"},
		}
		if len(sets) == 1 {
			r.ChoiceBonuses = sets[0]
		} else {
			r.ChoiceBonusSets = sets
		}
		return r
	}
	races := []TableRace{
		race("dois-um", []int{2, 1}), race("grupos", []int{2, 1}, []int{1, 1, 1}),
		race("grupos-ao-contrario", []int{1}, []int{2, 2}), race("um", []int{1}), race("um-um", []int{1, 1}),
	}
	keys := []string{"race:human", "race:half-elf"}
	for _, r := range races {
		keys = append(keys, r.Key)
	}
	feat := func(slug string, count int, from ...string) TableFeat {
		return TableFeat{
			TableEntry: TableEntry{Key: "feat:" + slug + tableSuffix, NamePT: slug}, DescPT: []string{"Texto."},
			Effects: []Effect{{Type: "ability_increase", Count: count, From: from, Value: "1"}},
		}
	}
	feats := []TableFeat{feat("forca-destreza", 1, "str", "dex"), feat("constituicao", 1, "con"), feat("mente", 1, "int", "con")}
	c, err := loadForTest(t).With(Overlay{Revision: 1, Races: races, Feats: feats})
	if err != nil {
		t.Fatalf("With() error = %v", err)
	}
	return c, keys
}

// randomSheet is a sheet of a random race, classes, race picks, manual bonuses and feat.
func randomSheet(r *sequence, c *Content, races []string) Build {
	classes := [][]ClassLevel{
		{{Class: "class:druid", Level: 4}},
		{{Class: "class:druid", Level: 8}},
		{{Class: "class:druid", Level: 12}},
		{{Class: "class:fighter", Level: 6}},
		{{Class: "class:fighter", Level: 4}, {Class: "class:druid", Level: 4}},
		{{Class: "class:fighter", Level: 8}, {Class: "class:druid", Level: 4}},
	}[r.IntN(6)]
	b := standard(classes[0].Class, classes[0].Level)
	b.Classes = slices.Clone(classes)
	b.Race = races[r.IntN(len(races))]
	for _, a := range AllAbilities() {
		b.BaseScores[a] = []int{8, 10, 14, 17, 18, 19}[r.IntN(6)]
	}
	if r.IntN(2) == 0 {
		b.FeatureChoices = randomRacePicks(r, c, b.Race)
	}
	b.ExtraAbilityBonuses = map[Ability]int{}
	for _, a := range AllAbilities() {
		if v := []int{0, 0, 0, 0, 1, 2, -2, 9}[r.IntN(8)]; v != 0 {
			b.ExtraAbilityBonuses[a] = v
		}
	}
	if r.IntN(3) == 0 {
		feat := []string{"forca-destreza", "constituicao", "mente"}[r.IntN(3)]
		key := "feat:" + feat + tableSuffix
		slot := c.c.increaseLevels(b)[0].feature
		b.Feats, b.FeatSlots = []string{key}, map[string]string{key: slot}
	}
	return b
}

// randomRacePicks takes a set of the race and fills its choices, or nothing for a race without them.
func randomRacePicks(r *sequence, c *Content, race string) []string {
	abilities := AllAbilities()
	r.Shuffle(len(abilities), func(i, j int) { abilities[i], abilities[j] = abilities[j], abilities[i] })
	sets := c.c.raceBonusSets(race)
	if len(sets) == 0 {
		if race != "race:half-elf" {
			return nil
		}
		key := AbilityChoiceKey(race)
		return []string{ScopedChoice(key, abilityValue(abilities[0])), ScopedChoice(key, abilityValue(abilities[1]))}
	}
	set := r.IntN(len(sets))
	var out []string
	if len(sets) > 1 {
		out = append(out, ScopedChoice(BonusSetChoiceKey(race), bonusSetValue(set)))
	}
	for i, v := range sets[set] {
		out = append(out, ScopedChoice(BonusChoiceKey(race, v), abilityValue(abilities[i])))
	}
	return out
}

// randomPicks answers some of the open increases with options that have room, in any order.
func randomPicks(r *sequence, set ChoiceSet) []IncreasePick {
	var out []IncreasePick
	left := map[string]int{} // the room the picks before this one left
	for _, ch := range increaseChoices(set) {
		if ch.Missing() == 0 || r.IntN(5) == 0 {
			continue
		}
		n := 1
		if ch.Missing() == 2 {
			n = 1 + r.IntN(2)
		}
		var open []ChoiceOption
		for _, o := range ch.Options {
			if o.Room-left[o.Key] >= ch.Missing()/n {
				open = append(open, o)
			}
		}
		if len(open) < n {
			continue
		}
		r.Shuffle(len(open), func(i, j int) { open[i], open[j] = open[j], open[i] })
		p := IncreasePick{ChoiceKey: ch.Key}
		for _, o := range open[:n] {
			p.Options = append(p.Options, o.Key)
			left[o.Key] += ch.Missing() / n
		}
		out = append(out, p)
	}
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

// previewAndSaved are what the preview and the save say is missing: each of the race's choices by key, and the
// increases in all, under "increases" (the saved sheet has nothing to say which level a pick was for).
func previewAndSaved(s ChoiceSet) map[string]int {
	out := map[string]int{"increases": 0}
	for _, g := range s.Groups {
		for _, ch := range g.Choices {
			switch {
			case ch.Kind == ChoiceKindAbilityIncrease:
				out["increases"] += ch.Missing()
			case g.Origin == ChoiceOriginRace:
				out[ch.Key] = ch.Missing()
			}
		}
	}
	return out
}

// Whatever the preview calls done, the save takes, with the same six numbers.
func TestWhatThePreviewCallsDoneTheSaveTakes(t *testing.T) {
	t.Parallel()
	c, races := propertyContent(t)
	for seed := range uint64(600) {
		r := &sequence{state: seed<<32 | 1704}
		b := randomSheet(r, c, races)
		checkPreviewAndSave(t, c, b, randomPicks(r, c.Choices(b)), seed)
		if t.Failed() {
			t.FailNow()
		}
	}
}

// checkPreviewAndSave compares the preview of the picks with the saved sheet that has them.
func checkPreviewAndSave(t *testing.T, c *Content, b Build, picks []IncreasePick, seed uint64) {
	t.Helper()
	preview, problems := c.ChoicesWithPicks(b, picks)
	if len(problems) > 0 {
		return // the picks were not laid: the preview refuses them
	}
	laid, refused := c.LayAbilityIncreases(b, picks)
	saved, shownMissing := previewAndSaved(c.Choices(laid)), previewAndSaved(preview)
	// Nothing open in the preview: nothing open saved. Something open: the save is refused, as a player's sheet with a
	// choice open or as an increase saved before the race's bonuses.
	if open, after := sumOfMissing(shownMissing), sumOfMissing(saved)+len(refused); (open == 0) != (after == 0) {
		t.Errorf("seed %d: preview %v, save %v, refused %v\nbuild %+v\npicks %+v", seed, shownMissing, saved, refused, b, picks)
	}
	// The picks are never read as the race's bonuses: its choices are those of the sheet without them.
	before := c.Choices(b)
	for key, missing := range previewAndSaved(before) {
		if key != "increases" && shownMissing[key] != missing {
			t.Errorf("seed %d: %s misses %d with the picks and %d without\nbuild %+v\npicks %+v", seed, key, shownMissing[key], missing, b, picks)
		}
	}
	shown := owns(Derive(b, c))
	for _, ch := range increaseChoices(preview) {
		for _, k := range ch.Picked {
			shown[Ability(k[len(abilityPrefix):])] += choiceMisses(before, ch.Key) / len(ch.Picked)
		}
	}
	if got := owns(Derive(laid, c)); !maps.Equal(shown, got) {
		t.Errorf("seed %d: preview %v, save %v\nbuild %+v\npicks %+v", seed, shown, got, b, picks)
	}
}

func sumOfMissing(m map[string]int) int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}

// choiceMisses is what the choice with the key misses.
func choiceMisses(s ChoiceSet, key string) int {
	for _, g := range s.Groups {
		for _, ch := range g.Choices {
			if ch.Key == key {
				return ch.Missing()
			}
		}
	}
	return 0
}

// The preview computes a race placed by hand from the sheet's own bonuses, never from the picks laid on them.
func TestTheLaidPicksAreNotARacePlacedByHand(t *testing.T) {
	t.Parallel()
	c, _ := propertyContent(t)
	b := druidOf(8)
	b.Race = "race:dois-um" + tableSuffix
	set, problems := c.ChoicesWithPicks(b, []IncreasePick{
		{ChoiceKey: druidASI1, Options: []string{"ability:str"}}, {ChoiceKey: druidASI2, Options: []string{"ability:wis"}},
	})
	if len(problems) != 0 {
		t.Fatalf("problems = %+v", problems)
	}
	if n := choiceMisses(set, BonusChoiceKey(b.Race, 2)); n != 1 {
		t.Errorf("the race's +2 misses %d, want 1", n)
	}
	// The increases picked are done; the race stays a choice of its own.
	if got := owed(set); len(got) != 0 {
		t.Errorf("owed with the race open = %v, want nothing", got)
	}
}

// Saved before the race's bonuses, an increase would be read as them: the save refuses it, unless they come with it.
func TestAnIncreaseIsNotSavedBeforeTheRacesBonuses(t *testing.T) {
	t.Parallel()
	c, _ := propertyContent(t)
	b := druidOf(4)
	b.Race = "race:dois-um" + tableSuffix
	picks := []IncreasePick{{ChoiceKey: druidASI1, Options: []string{"ability:str"}}}
	_, problems := c.LayAbilityIncreases(b, picks)
	checkIncreaseProblems(t, problems, ChoiceProblemRaceFirst)
	if len(problems) > 0 && problems[0].LabelPT != "Escolha antes os bônus da raça." {
		t.Errorf("reason = %q", problems[0].LabelPT)
	}
	b.FeatureChoices = append(b.FeatureChoices,
		ScopedChoice(BonusChoiceKey(b.Race, 2), "ability:dex"), ScopedChoice(BonusChoiceKey(b.Race, 1), "ability:con"))
	_, problems = c.LayAbilityIncreases(b, picks)
	checkIncreaseProblems(t, problems, "")
}

// What a feat is taken to have written is the least it can have: its count less its abilities at the ceiling.
func TestAFeatTakesOnlyTheLeastItCanHaveWritten(t *testing.T) {
	t.Parallel()
	c, _ := propertyContent(t)
	feat := "feat:forca-destreza" + tableSuffix
	b := increaseBuild(ClassLevel{Class: "class:fighter", Level: 6})
	b.BaseScores[STR] = 17
	b.Feats, b.FeatSlots = []string{feat}, map[string]string{feat: fighterASI2}
	b.ExtraAbilityBonuses = map[Ability]int{STR: 2, DEX: 1}
	if got := owed(c.Choices(b)); len(got) != 0 {
		t.Errorf("owed = %v, want nothing: Strength is at 20", got)
	}
}

// An ability with a negative manual bonus takes no increase (the feat may write there).
func TestNoIncreaseOnAnAbilityWithANegativeBonus(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := druidOf(4)
	b.ExtraAbilityBonuses = map[Ability]int{INT: -2}
	o := increaseChoices(c.Choices(b))[0].Options[3]
	if o.Room != 0 || o.ReasonPT != negativeBonusReason {
		t.Errorf("intelligence = %+v", o)
	}
	_, problems := c.LayAbilityIncreases(b, []IncreasePick{{ChoiceKey: druidASI1, Options: []string{"ability:int"}}})
	checkIncreaseProblems(t, problems, ChoiceProblemNotOffered)
	b.ExtraAbilityBonuses = map[Ability]int{STR: -1, DEX: -1, CON: -1, INT: -1, WIS: -1, CHA: -1}
	if got := owed(c.Choices(b)); len(got) != 0 {
		t.Errorf("all six off: owed = %v, want nothing", got)
	}
}

func TestAFeatOnACursedAbilityTakesNothingElse(t *testing.T) {
	t.Parallel()
	c, _ := propertyContent(t)
	mind := "feat:mente" + tableSuffix
	b := increaseBuild(ClassLevel{Class: "class:fighter", Level: 6})
	b.Feats, b.FeatSlots = []string{mind}, map[string]string{mind: fighterASI2}
	b.ExtraAbilityBonuses = map[Ability]int{INT: -2, CON: 2}
	if got := owed(c.Choices(b)); len(got) != 0 {
		t.Errorf("owed = %v, want nothing", got)
	}
}

func TestALevelUpRefusesAnIncreaseOnANegativeBonus(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	before := torenLevelUp()
	before.ExtraAbilityBonuses = map[Ability]int{INT: -2}
	after := before.clone()
	after.Classes[0].Level++
	after.ExtraAbilityBonuses[INT] = 0
	err := CheckLevelUp(before, after, c)
	wantRefusal(t, err, LevelUpReasonAbilityShape, "full.extra_ability_bonuses.intelligence")
	if le, _ := errors.AsType[*LevelUpError](err); le.Message != negativeBonusReason {
		t.Errorf("message = %q", le.Message)
	}
}

// A feat that found every ability it could raise at 20 wrote nothing the levels paid: a spent point is not asked again.
func TestAFeatAtTheCeilingDoesNotTakeASpentPoint(t *testing.T) {
	t.Parallel()
	c, _ := propertyContent(t)
	for _, feat := range []string{"feat:forca-destreza" + tableSuffix, "feat:constituicao" + tableSuffix} {
		b := increaseBuild(ClassLevel{Class: "class:fighter", Level: 6})
		b.BaseScores = map[Ability]int{STR: 17, DEX: 19, CON: 19, INT: 10, WIS: 10, CHA: 10}
		b.Feats, b.FeatSlots = []string{feat}, map[string]string{feat: fighterASI2}
		b.ExtraAbilityBonuses = map[Ability]int{STR: 2}
		if got := owed(c.Choices(b)); len(got) != 0 {
			t.Errorf("%s: owed = %v, want nothing", feat, got)
		}
	}
}

func TestPaidNamesWhatPaidTheIncreaseNotTheFeat(t *testing.T) {
	t.Parallel()
	c, _ := propertyContent(t)
	feat := "feat:forca-destreza" + tableSuffix
	b := increaseBuild(ClassLevel{Class: "class:fighter", Level: 6})
	b.Feats, b.FeatSlots = []string{feat}, map[string]string{feat: fighterASI2}
	b.ExtraAbilityBonuses = map[Ability]int{STR: 2, DEX: 1}
	checkIncreases(t, c, b, map[string]int{}, []string{"Força +2"})
}

// The room of an ability ends at the largest manual bonus too.
func TestTheRoomStopsAtTheLargestManualBonus(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := increaseBuild(ClassLevel{Class: "class:fighter", Level: 12}, ClassLevel{Class: "class:druid", Level: 8})
	b.BaseScores[STR] = 3
	b.ExtraAbilityBonuses = map[Ability]int{STR: MaxManualBonus - 1}
	chs := increaseChoices(c.Choices(b))
	last := chs[len(chs)-1]
	if last.Missing() == 0 || last.Options[0].Room != 1 {
		t.Fatalf("choice = %+v", last)
	}
	b.ExtraAbilityBonuses[STR] = MaxManualBonus
	// Ten points of Strength pay five levels; the sixth takes another ability.
	chs = increaseChoices(c.Choices(b))
	if o := chs[len(chs)-1].Options[0]; o.Room != 0 || o.ReasonPT != "O bônus manual já está em +10." {
		t.Errorf("strength = %+v", o)
	}
}
