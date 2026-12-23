package rules

import (
	"slices"
	"strings"
	"testing"
)

// Tool proficiencies the player picks: the three musical instruments of a bard (SRD 5.1, Bard, "Tools: Three musical
// instruments of your choice"), the kits and vehicles a choice of tools offers (SRD 5.1, "Tools"), and the equipment
// each proficiency names.

const bardToolKey = "class:bard#tool"

var srdInstruments = []string{"bagpipes", "drum", "dulcimer", "flute", "horn", "lute", "lyre", "pan-flute", "shawm", "viol"}

var kitsAndVehicles = []string{
	"proficiency:herbalism-kit", "proficiency:land-vehicles", "proficiency:navigators-tools",
	"proficiency:poisoners-kit", "proficiency:thieves-tools", "proficiency:water-vehicles",
}

func instrumentKeys() []string {
	out := make([]string, len(srdInstruments))
	for i, n := range srdInstruments {
		out[i] = "proficiency:" + n
	}
	return out
}

func sheetListsProficiency(d Derived, key string) bool {
	return slices.ContainsFunc(d.Proficiencies, func(p Proficiency) bool { return p.Key == key })
}

func TestAStartingBardPicksThreeInstruments(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := standard("class:bard", 1)
	ch := choiceOf(t, c.Choices(b), bardToolKey)
	if got := sortedOptionKeys(ch); ch.Picks != 3 || !slices.Equal(got, instrumentKeys()) {
		t.Errorf("picks %d of %v, want 3 of the ten instruments", ch.Picks, got)
	}
	picked := []string{"proficiency:drum", "proficiency:flute", "proficiency:lute"}
	for _, k := range picked {
		b.FeatureChoices = append(b.FeatureChoices, ScopedChoice(bardToolKey, k))
	}
	d := Derive(b, c)
	for _, k := range picked {
		if !sheetListsProficiency(d, k) {
			t.Errorf("proficiencies = %v, want %s", d.Proficiencies, k)
		}
	}
	if got := openOf(d, OpenChoiceTools); got != 0 {
		t.Errorf("open tools = %d, want 0", got)
	}
}

// The open instruments warn like every tool pick: a level-up of the sheet is not refused and does not ask them.
func TestOpenBardInstrumentsWarnAndDoNotStopTheLevelUp(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := sweepBase(t, c, "class:bard", "")
	// The base sheet answers every choice: leave the instruments open.
	b.FeatureChoices = slices.DeleteFunc(b.FeatureChoices, func(k string) bool { return strings.HasPrefix(k, bardToolKey) })
	d := Derive(b, c)
	if got := openOf(d, OpenChoiceTools); got != 3 || !hasIssueAt(d, IssueMissing, choiceKeysField) {
		t.Errorf("open tools = %d, issues %v; want 3 and an issue on the choices", got, d.Issues)
	}
	for _, p := range c.Choices(b).ChoiceProblems(true) {
		if strings.HasSuffix(p.ChoiceKey, toolPickSuffix) {
			t.Errorf("problem %+v, want a warning alone", p)
		}
	}
	o, err := LevelUpOptions(b, "class:bard", c)
	if err != nil {
		t.Fatal(err)
	}
	if offersChoice(o.LateChoices, bardToolKey) {
		t.Errorf("late choices = %+v, want no instruments", o.LateChoices)
	}
	ch := satisfy(t, c, b, "class:bard", "")
	ch.LateChoices = slices.DeleteFunc(ch.LateChoices, func(k string) bool { return strings.HasPrefix(k, bardToolKey) })
	if err := CheckLevelUp(b, mustApply(t, c, b, ch), c); err != nil {
		t.Errorf("CheckLevelUp with the instruments open: %v", err)
	}
}

// Guard: a bard taken as a second class has no three-instrument choice; the multiclass pick asks one.
func TestABardAsASecondClassKeepsTheOneInstrumentPick(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := standard("class:fighter", 1)
	b.BaseScores[CHA] = 14
	o, err := LevelUpOptions(b, "class:bard", c)
	if err != nil {
		t.Fatal(err)
	}
	if mc := o.Multiclass; mc == nil || mc.Instruments == nil || mc.Instruments.Choose != 1 || len(mc.Instruments.From) != 10 {
		t.Errorf("multiclass offer = %+v, want one of the ten instruments", o.Multiclass)
	}
	b.Classes = append(b.Classes, ClassLevel{Class: "class:bard", Level: 1})
	if keys := choiceKeys(c.Choices(b)); slices.Contains(keys, bardToolKey) {
		t.Errorf("choices = %v, want no %s", keys, bardToolKey)
	}
}

func TestTypedInstrumentsAnswerTheBardsChoice(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := standard("class:bard", 1)
	for _, k := range []string{"proficiency:drum", "proficiency:flute", "proficiency:lute"} {
		b.ToolProficiencies = append(b.ToolProficiencies, c.c.proficiencyNamePT(k))
	}
	ch := choiceOf(t, c.Choices(b), bardToolKey)
	if ch.Picks != 3 || ch.Missing() != 0 {
		t.Errorf("picks %d, missing %d; want 3 answered by the typed instruments", ch.Picks, ch.Missing())
	}
	if got := openOf(Derive(b, c), OpenChoiceTools); got != 0 {
		t.Errorf("open tools = %d, want 0", got)
	}
}

func TestAToolChoiceWithNoListOffersKitsAndVehiclesAndNoWeapon(t *testing.T) {
	t.Parallel()
	c := withOverlayOn(t, loadForTest(t), filterBackgroundWith(Effect{Type: "choice", Choice: "tool", Count: 1}))
	ch := choiceOf(t, c.Choices(filterBuild()), filterPickKey())
	want := slices.Clone(kitsAndVehicles)
	for k, p := range c.c.proficiencies {
		if p.Kind == "tool" {
			want = append(want, k)
		}
	}
	slices.Sort(want)
	if got := sortedOptionKeys(ch); !slices.Equal(got, want) {
		t.Errorf("options = %v, want every tool, the kits and the vehicles: %v", got, want)
	}
}

func TestABackgroundToolGroupTakesKitsAndVehicles(t *testing.T) {
	t.Parallel()
	group := BackgroundGroup{Kind: GroupTool, Choose: 1, Options: kitsAndVehicles}
	bg := groupBackground(group)
	c, err := loadForTest(t).With(Overlay{Revision: 1, Backgrounds: []TableBackground{bg}})
	if err != nil {
		t.Fatalf("With: %v, want the group of kits and vehicles accepted", err)
	}
	key := BackgroundGroupKey(bg.Key, group)
	ch := choiceOf(t, c.Choices(groupsBuild(bg)), key)
	if got := sortedOptionKeys(ch); !slices.Equal(got, kitsAndVehicles) {
		t.Errorf("options = %v, want %v", got, kitsAndVehicles)
	}
	for _, k := range kitsAndVehicles {
		if d := Derive(groupsBuild(bg, ScopedChoice(key, k)), c); !sheetListsProficiency(d, k) {
			t.Errorf("proficiencies = %v, want %s", d.Proficiencies, k)
		}
	}
}

// Guard: the dwarf's choice stays the three artisan's tools of the trait.
func TestTheDwarfsToolsStayTheThreeArtisansTools(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	got := sortedOptionKeys(choiceOf(t, c.Choices(pickBuild("race:dwarf", "subrace:hill-dwarf")), ToolPickKey("trait:tool-proficiency")))
	want := []string{"proficiency:brewers-supplies", "proficiency:masons-tools", "proficiency:smiths-tools"}
	if !slices.Equal(got, want) {
		t.Errorf("options = %v, want %v", got, want)
	}
}

func TestTheKitsAreEquipmentWithAPortugueseName(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for _, k := range []string{"equipment:disguise-kit", "equipment:forgery-kit", "equipment:herbalism-kit", "equipment:poisoners-kit"} {
		e := c.c.equipment[k]
		if e == nil || e.Kind != "tool" || c.c.namesPT[k] == "" {
			t.Errorf("%s = %+v, name %q; want a tool with a Portuguese name", k, e, c.c.namesPT[k])
		}
	}
}

// An "equipment-category:" reference is not a piece of equipment.
func TestEveryEquipmentAProficiencyNamesExists(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for _, key := range sortedKeys(c.c.proficiencies) {
		for _, ref := range c.c.proficiencies[key].Refs {
			if strings.HasPrefix(ref, "equipment:") && c.c.equipment[ref] == nil {
				t.Errorf("%s names %s, which has no equipment", key, ref)
			}
		}
	}
}
