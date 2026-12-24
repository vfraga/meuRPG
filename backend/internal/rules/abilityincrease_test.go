package rules

import (
	"maps"
	"reflect"
	"slices"
	"testing"
)

// The Ability Score Improvement a class reached and nothing paid is an open choice (#1704).

const (
	druidASI1   = "feature:druid-ability-score-improvement-1"
	druidASI2   = "feature:druid-ability-score-improvement-2"
	fighterASI1 = "feature:fighter-ability-score-improvement-1"
	fighterASI2 = "feature:fighter-ability-score-improvement-2"
)

// increaseBuild is a human of the class at the level: every ability one above the base score.
func increaseBuild(cl ...ClassLevel) Build {
	b := standard(cl[0].Class, cl[0].Level)
	b.Classes = cl
	return b
}

func druidOf(level int) Build { return increaseBuild(ClassLevel{Class: "class:druid", Level: level}) }

// increaseChoices are the increase choices of the set, in its order.
func increaseChoices(s ChoiceSet) []Choice {
	var out []Choice
	for _, g := range s.Groups {
		for _, ch := range g.Choices {
			if ch.Kind == ChoiceKindAbilityIncrease {
				out = append(out, ch)
			}
		}
	}
	return out
}

// owed is what is missing in each increase choice, by key.
func owed(s ChoiceSet) map[string]int {
	out := map[string]int{}
	for _, ch := range increaseChoices(s) {
		if ch.Missing() > 0 {
			out[ch.Key] = ch.Missing()
		}
	}
	return out
}

func owns(d Derived) map[Ability]int {
	out := map[Ability]int{}
	for _, a := range d.Abilities {
		out[a.Ability] = a.OwnScore
	}
	return out
}

func openIncrease(d Derived) int {
	for _, o := range d.OpenChoices {
		if o.Kind == OpenChoiceAbilityIncrease {
			return o.Missing
		}
	}
	return 0
}

func TestADruidOfLevel4HasOneIncreaseOpen(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	got := increaseChoices(c.Choices(druidOf(4)))
	if len(got) != 1 {
		t.Fatalf("increase choices = %+v, want one", got)
	}
	ch := got[0]
	if ch.Key != druidASI1 || ch.Picks != 2 || ch.Missing() != 2 || ch.Level != 4 || ch.PaidPT != "" ||
		ch.LabelPT != "Incremento no Valor de Habilidade (Druida, nível 4)" {
		t.Errorf("choice = %+v", ch)
	}
	if len(ch.Options) != 6 {
		t.Fatalf("options = %+v, want the six abilities", ch.Options)
	}
	str := ch.Options[0] // Strength: 15 and the human's +1
	want := ChoiceOption{Key: "ability:str", NamePT: "Força", Score: 16, Room: 2, ScoreModifiers: []int{3, 3, 4}}
	if !reflect.DeepEqual(str, want) {
		t.Errorf("strength = %+v, want %+v", str, want)
	}
	if n := openIncrease(Derive(druidOf(4), c)); n != 2 {
		t.Errorf("open increase points = %d, want 2", n)
	}
}

func TestWhatPaysAnIncrease(t *testing.T) {
	t.Parallel()
	c := tableFeats(t)
	half := "feat:meio-talento" + tableSuffix
	free := "feat:livre" + tableSuffix
	full := map[Ability]int{STR: 19, DEX: 19, CON: 19, INT: 19, WIS: 19, CHA: 19}
	oneLeft := maps.Clone(full)
	oneLeft[CHA] = 18
	tests := []struct {
		name string
		edit func(*Build)
		lv   int
		want map[string]int
		paid []string // PaidPT of the increase choices, in order
	}{
		{"level 3 owes nothing", nil, 3, map[string]int{}, nil},
		{"level 8 owes two increases", nil, 8, map[string]int{druidASI1: 2, druidASI2: 2}, []string{"", ""}},
		{"+2 pays", func(b *Build) { b.ExtraAbilityBonuses = map[Ability]int{WIS: 2} }, 4, map[string]int{}, []string{"Sabedoria +2"}},
		{"one point is owed", func(b *Build) { b.ExtraAbilityBonuses = map[Ability]int{WIS: 1} }, 4, map[string]int{druidASI1: 1}, []string{"Sabedoria +1"}},
		{
			"the points pay the levels in order", func(b *Build) { b.ExtraAbilityBonuses = map[Ability]int{CON: 1, WIS: 2} }, 8,
			map[string]int{druidASI2: 1},
			[]string{"Constituição +1 e Sabedoria +1", "Sabedoria +1"},
		},
		{"a negative bonus pays and owes nothing", func(b *Build) { b.ExtraAbilityBonuses = map[Ability]int{STR: -4} }, 4, map[string]int{druidASI1: 2}, []string{""}},
		{"an item's score pays nothing", func(b *Build) { b.ItemAbilityScores = map[Ability]int{CON: 19} }, 4, map[string]int{druidASI1: 2}, []string{""}},
		{"a feat in place of the increase pays its own level", func(b *Build) {
			b.Feats, b.FeatSlots = []string{free}, map[string]string{free: druidASI1}
		}, 8, map[string]int{druidASI2: 2}, []string{""}},
		{"what the feat wrote does not pay another", func(b *Build) {
			b.Feats, b.FeatSlots = []string{half}, map[string]string{half: druidASI1}
			b.ExtraAbilityBonuses = map[Ability]int{STR: 1}
		}, 8, map[string]int{druidASI2: 2}, []string{""}},
		{"a feat the master added pays nothing", func(b *Build) { b.Feats = []string{free} }, 4, map[string]int{druidASI1: 2}, []string{""}},
		{"every ability at 20 leaves nothing to ask", func(b *Build) { b.BaseScores = full }, 4, map[string]int{}, nil},
		{"never more than the room left", func(b *Build) { b.BaseScores = oneLeft }, 8, map[string]int{druidASI1: 1}, []string{""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := druidOf(tt.lv)
			if tt.edit != nil {
				tt.edit(&b)
			}
			checkIncreases(t, c, b, tt.want, tt.paid)
		})
	}
}

// checkIncreases compares what b owes by choice, and what its manual bonuses pay in each.
func checkIncreases(t *testing.T, c *Content, b Build, want map[string]int, wantPaid []string) {
	t.Helper()
	set := c.Choices(b)
	if got := owed(set); !maps.Equal(got, want) {
		t.Errorf("owed = %v, want %v", got, want)
	}
	var paid []string
	total := 0
	for _, ch := range increaseChoices(set) {
		paid = append(paid, ch.PaidPT)
		total += ch.Missing()
	}
	if !slices.Equal(paid, wantPaid) {
		t.Errorf("paid = %q, want %q", paid, wantPaid)
	}
	if got := openIncrease(Derive(b, c)); got != total {
		t.Errorf("Derive's open points = %d, want %d", got, total)
	}
}

func TestPlacedRacePointsPayTheRaceFirst(t *testing.T) {
	t.Parallel()
	race, sub, bg := tableMisc() // +2 and +1 to the player's choice
	c := withOverlay(t, Overlay{Races: []TableRace{race}, Subraces: []TableSubrace{sub}, Backgrounds: []TableBackground{bg}})
	b := druidOf(4)
	b.Race = race.Key
	b.ExtraAbilityBonuses = map[Ability]int{STR: 2, DEX: 1}
	if got := owed(c.Choices(b)); !maps.Equal(got, map[string]int{druidASI1: 2}) {
		t.Errorf("race placed by hand: owed = %v, want the whole increase", got)
	}
	b.ExtraAbilityBonuses = map[Ability]int{STR: 2, DEX: 1, WIS: 2}
	if got := owed(c.Choices(b)); len(got) != 0 {
		t.Errorf("race and increase placed by hand: owed = %v, want nothing", got)
	}
	// With the race's points picked, the manual ones pay the increase.
	b.ExtraAbilityBonuses = map[Ability]int{STR: 2}
	b.FeatureChoices = []string{ScopedChoice(BonusChoiceKey(race.Key, 2), abilityValue(CON)), ScopedChoice(BonusChoiceKey(race.Key, 1), abilityValue(INT))}
	if got := owed(c.Choices(b)); len(got) != 0 {
		t.Errorf("race picked: owed = %v, want nothing", got)
	}
}

func TestEachClassOwesItsOwnIncreases(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := increaseBuild(ClassLevel{Class: "class:fighter", Level: 6}, ClassLevel{Class: "class:druid", Level: 4})
	var keys, labels []string
	for _, ch := range increaseChoices(c.Choices(b)) {
		keys, labels = append(keys, ch.Key), append(labels, ch.LabelPT)
	}
	if !slices.Equal(keys, []string{fighterASI1, fighterASI2, druidASI1}) {
		t.Errorf("keys = %v", keys)
	}
	if len(labels) == 3 && labels[1] != "Incremento no Valor de Habilidade (Guerreiro, nível 6)" {
		t.Errorf("labels = %v", labels)
	}
	b.ExtraAbilityBonuses = map[Ability]int{STR: 2, CON: 2}
	if got := owed(c.Choices(b)); !maps.Equal(got, map[string]int{druidASI1: 2}) {
		t.Errorf("owed = %v, want the druid's", got)
	}
}

func TestATableClassOwesItsIncreases(t *testing.T) {
	t.Parallel()
	srd := loadForTest(t)
	tc := genClass(srd, genKinds[0])
	c := withOverlayOn(t, srd, Overlay{Classes: []TableClass{tc}, Subclasses: genSubclasses(tc)})
	b := increaseBuild(ClassLevel{Class: tc.Key, Level: 4})
	got := increaseChoices(c.Choices(b))
	if len(got) != 1 || got[0].Missing() != 2 {
		t.Errorf("increase choices = %+v, want one of 2 points", got)
	}
}

func TestAnAbilityNearItsLimit(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := druidOf(4)
	b.BaseScores = map[Ability]int{STR: 18, DEX: 19, CON: 13, INT: 12, WIS: 10, CHA: 8}
	opts := increaseChoices(c.Choices(b))[0].Options
	if str := opts[0]; str.Score != 19 || str.Room != 1 || str.Blocked() {
		t.Errorf("an ability at 19 = %+v", str)
	}
	if dex := opts[1]; dex.Score != 20 || dex.Room != 0 || dex.ReasonPT != "Já está em 20." {
		t.Errorf("an ability at 20 = %+v", dex)
	}
}

func TestLayingAbilityIncreases(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	at19 := druidOf(4)
	at19.BaseScores = map[Ability]int{STR: 18, DEX: 14, CON: 13, INT: 12, WIS: 10, CHA: 8}
	onePoint := druidOf(4)
	onePoint.ExtraAbilityBonuses = map[Ability]int{WIS: 1}
	pick := func(key string, options ...string) IncreasePick {
		return IncreasePick{ChoiceKey: key, Options: options}
	}
	tests := []struct {
		name  string
		b     Build
		picks []IncreasePick
		want  map[Ability]int // the manual bonuses after
		code  string          // the problem, "" for none
	}{
		{"one ability takes both points", druidOf(4), []IncreasePick{pick(druidASI1, "ability:wis")}, map[Ability]int{WIS: 2}, ""},
		{"two abilities take one each", druidOf(4), []IncreasePick{pick(druidASI1, "ability:wis", "ability:con")}, map[Ability]int{WIS: 1, CON: 1}, ""},
		{"the second level starts where the first left", druidOf(8), []IncreasePick{pick(druidASI2, "ability:str"), pick(druidASI1, "ability:str")}, map[Ability]int{STR: 4}, ""},
		{"one point owed", onePoint, []IncreasePick{pick(druidASI1, "ability:con")}, map[Ability]int{WIS: 1, CON: 1}, ""},
		{"two keys for one point", onePoint, []IncreasePick{pick(druidASI1, "ability:con", "ability:str")}, map[Ability]int{WIS: 1}, ChoiceProblemNotOffered},
		{"+2 on an ability at 19", at19, []IncreasePick{pick(druidASI1, "ability:str")}, nil, ChoiceProblemNotOffered},
		{"+1 on an ability at 19", at19, []IncreasePick{pick(druidASI1, "ability:str", "ability:con")}, map[Ability]int{STR: 1, CON: 1}, ""},
		{"the same ability twice", druidOf(4), []IncreasePick{pick(druidASI1, "ability:con", "ability:con")}, nil, ChoiceProblemNotOffered},
		{"no option", druidOf(4), []IncreasePick{pick(druidASI1)}, nil, ChoiceProblemNotOffered},
		{"not an ability", druidOf(4), []IncreasePick{pick(druidASI1, "feat:grappler")}, nil, ChoiceProblemNotOffered},
		{"a level that owes nothing", druidOf(4), []IncreasePick{pick(druidASI2, "ability:con")}, nil, ChoiceProblemNotOpen},
		{"the same choice twice", druidOf(8), []IncreasePick{pick(druidASI1, "ability:con"), pick(druidASI1, "ability:wis")}, map[Ability]int{CON: 2}, ChoiceProblemNotOpen},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			before := maps.Clone(tt.b.ExtraAbilityBonuses)
			laid, problems := c.LayAbilityIncreases(tt.b, tt.picks)
			want := tt.want
			if want == nil {
				want = before
			}
			if !maps.Equal(laid.ExtraAbilityBonuses, want) {
				t.Errorf("manual bonuses = %v, want %v", laid.ExtraAbilityBonuses, want)
			}
			if !maps.Equal(tt.b.ExtraAbilityBonuses, before) || !slices.Equal(laid.FeatureChoices, tt.b.FeatureChoices) {
				t.Errorf("the build given or the feature choices changed")
			}
			checkIncreaseProblems(t, problems, tt.code)
		})
	}
}

func checkIncreaseProblems(t *testing.T, problems []ChoiceProblem, want string) {
	t.Helper()
	code := ""
	if len(problems) > 0 {
		code = problems[0].Code
		if problems[0].Field != "full.extra_ability_bonuses" {
			t.Errorf("field = %q", problems[0].Field)
		}
	}
	if code != want {
		t.Errorf("problems = %+v, want %q", problems, want)
	}
}

// The preview's choices and the save end in the same six numbers.
func TestThePreviewAndTheSaveGiveTheSameScores(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := druidOf(8)
	picks := []IncreasePick{{ChoiceKey: druidASI1, Options: []string{"ability:wis"}}, {ChoiceKey: druidASI2, Options: []string{"ability:wis", "ability:con"}}}
	set, problems := c.ChoicesWithPicks(b, picks)
	if len(problems) != 0 {
		t.Fatalf("problems = %+v", problems)
	}
	shown := owns(Derive(b, c))
	chs := increaseChoices(set)
	if len(chs) != 2 {
		t.Fatalf("increase choices = %+v", chs)
	}
	for i, ch := range chs {
		if ch.Missing() != 0 || ch.Picks != 2 || len(ch.Picked) != len(picks[i].Options) || ch.ResultPT == "" {
			t.Errorf("choice %d = %+v", i, ch)
		}
		for _, k := range ch.Picked {
			shown[Ability(k[len(abilityPrefix):])] += ch.Picks / len(ch.Picked)
		}
	}
	// The second choice starts from what the first left.
	if wis := chs[1].Options[4]; wis.Score != 13 {
		t.Errorf("wisdom before the second choice = %d, want 13", wis.Score)
	}
	if want := "Sabedoria 11 → 13."; chs[0].ResultPT != want {
		t.Errorf("result = %q, want %q", chs[0].ResultPT, want)
	}
	laid, _ := c.LayAbilityIncreases(b, picks)
	if saved := owns(Derive(laid, c)); !maps.Equal(shown, saved) {
		t.Errorf("preview %v, save %v", shown, saved)
	}
}

func TestAnOpenIncreaseIsAMissingChoice(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	problems := c.Choices(druidOf(4)).ChoiceProblems(true)
	i := slices.IndexFunc(problems, func(p ChoiceProblem) bool { return p.ChoiceKey == druidASI1 })
	if i < 0 || problems[i].Code != ChoiceProblemMissing || problems[i].Field != "full.extra_ability_bonuses" {
		t.Errorf("problems = %+v, want the increase missing", problems)
	}
}

// The level-up stays as it was: an increase left behind stops no level.
func TestALevelUpIsNotRefusedForAMissingIncrease(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for _, level := range []int{3, 4, 7, 8} {
		before := increaseBuild(ClassLevel{Class: "class:fighter", Level: level})
		before.FeatureChoices = []string{"feature:fighter-fighting-style-defense"}
		before.SkillProficiencies = []string{"skill:acrobatics", "skill:perception"}
		if level >= 3 {
			before.Classes[0].Subclass = "subclass:champion"
		}
		after := before.clone()
		after.Classes[0].Level++
		if err := CheckLevelUp(before, after, c); err != nil {
			t.Errorf("level %d to %d: %v", level, level+1, err)
		}
		wantNoIncreaseOffered(t, c, before)
	}
}

// wantNoIncreaseOffered fails when the level-up of the fighter offers an increase among its choices.
func wantNoIncreaseOffered(t *testing.T, c *Content, before Build) {
	t.Helper()
	offer, err := LevelUpOptions(before, "class:fighter", c)
	if err != nil {
		t.Fatalf("LevelUpOptions: %v", err)
	}
	for _, g := range slices.Concat(offer.LateChoices, offer.NewChoices) {
		for _, ch := range g.Choices {
			if ch.Kind == ChoiceKindAbilityIncrease {
				t.Errorf("level %d offers %s among the choices", before.Classes[0].Level, ch.Key)
			}
		}
	}
}
