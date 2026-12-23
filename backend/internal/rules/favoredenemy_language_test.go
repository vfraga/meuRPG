package rules

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// The language picked with a ranger's favored enemy is one the character speaks (SRD 5.1, Ranger, Favored Enemy:
// "you also learn one language of your choice that is spoken by your favored enemies"). The pick is stored as
// "<feature key>#language=<language key>".

var enemyFeatures = []string{"feature:favored-enemy-1-type", "feature:favored-enemy-2-types", "feature:favored-enemy-3-enemies"}

// enemyLanguages are the language picks of the ranger's enemies, in order.
func enemyLanguages(values ...string) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = ScopedChoice(LanguagePickKey(enemyFeatures[i]), v)
	}
	return out
}

func rangerOf(race, subrace string, level int, picks ...string) Build {
	return choiceBuild(race, subrace, ClassLevel{Class: "class:ranger", Level: level}, append(picks, ScopedChoice(enemyFeatures[0], "creature-type:giant"))...)
}

func countKey(keys []string, key string) int {
	n := 0
	for _, k := range keys {
		if k == key {
			n++
		}
	}
	return n
}

func TestTheFavoredEnemyLanguagesAreOnTheSheet(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	all := []string{"language:giant", "language:draconic", "language:sylvan"}
	for _, tc := range []struct {
		name    string
		level   int
		picks   []string
		want    []string
		without []string
	}{
		{"the first enemy at level 1", 1, all[:1], all[:1], nil},
		{"the second enemy at level 6, with the first", 6, all[:2], all[:2], nil},
		{"all three at level 14", 14, all, all, nil},
		{"level 13 has no third enemy", 13, all, all[:2], all[2:]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := languageKeys(Derive(rangerOf("race:human", "", tc.level, enemyLanguages(tc.picks...)...), c))
			for _, k := range tc.want {
				if countKey(got, k) != 1 {
					t.Errorf("languages = %v, want %s once", got, k)
				}
			}
			for _, k := range tc.without {
				if slices.Contains(got, k) {
					t.Errorf("languages = %v, want no %s", got, k)
				}
			}
		})
	}
}

// The "no language" row holds what must stay unchanged.
func TestAFavoredEnemyAddsItsLanguageAndNoneAddsNothing(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	before := languageKeys(Derive(rangerOf("race:human", "", 1), c))
	for _, tc := range []struct {
		name  string
		pick  string
		added []string
	}{
		{"Giant is added", "language:giant", []string{"language:giant"}},
		{"guard: no language adds nothing", LanguageNone, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := languageKeys(Derive(rangerOf("race:human", "", 1, enemyLanguages(tc.pick)...), c))
			want := slices.Concat(before, tc.added)
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("languages = %v, want %v", got, want)
			}
		})
	}
}

// The language of the enemy is one more: the languages the race and the background let the player pick stay open.
func TestTheFavoredEnemyLanguageLeavesTheOtherPicksOpen(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for _, tc := range []struct {
		name, background string
		open             int
	}{{"human and acolyte", "background:acolyte", 3}, {"human alone", "", 1}} {
		b := rangerOf("race:human", "", 1, enemyLanguages("language:giant")...)
		b.Background, b.CustomBackgroundName, b.Languages = tc.background, "Soldado", nil
		d := Derive(b, c)
		if countKey(languageKeys(d), "language:giant") != 1 || openOf(d, OpenChoiceLanguages) != tc.open {
			t.Errorf("%s: languages = %v with %d open, want Giant and %d open", tc.name, languageKeys(d), openOf(d, OpenChoiceLanguages), tc.open)
		}
	}
}

func TestAFavoredEnemyLanguageTheRaceGivesIsListedOnce(t *testing.T) {
	t.Parallel()
	got := languageKeys(Derive(rangerOf("race:elf", "subrace:high-elf", 6, enemyLanguages("language:elvish", "language:giant")...), loadForTest(t)))
	if countKey(got, "language:elvish") != 1 || countKey(got, "language:giant") != 1 {
		t.Errorf("languages = %v, want Elvish and Giant once each", got)
	}
}

// rangerAcolyte is a human acolyte ranger of this level with the free language picks of both still open.
func rangerAcolyte(level int, picks ...string) Build {
	b := rangerOf("race:human", "", level, picks...)
	b.Background, b.CustomBackgroundName, b.Languages = "background:acolyte", "", nil
	return b
}

func giantBlocked(t *testing.T, c *Content, b Build, choice string) bool {
	t.Helper()
	return pickOption(t, choiceOf(t, c.Choices(b), choice), "language:giant").Blocked()
}

// RN-33: a pick is never a language the character already has, and the favored enemy's is one.
func TestAFavoredEnemyLanguageIsNotOfferedToTheFreePicks(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	s := c.Choices(rangerAcolyte(1, enemyLanguages("language:giant")...))
	for _, key := range []string{LanguagePickKey("race:human"), LanguagePickKey("background:acolyte")} {
		o := pickOption(t, choiceOf(t, s, key), "language:giant")
		if !o.Blocked() || o.ReasonPT != "Você já fala este idioma." {
			t.Errorf("%s: Giant blocked %v, %q", key, o.Blocked(), o.ReasonPT)
		}
	}
	if pickOption(t, choiceOf(t, s, LanguagePickKey(enemyFeatures[0])), "language:giant").Blocked() {
		t.Error("the favored enemy's own pick is blocked")
	}
}

func TestALanguagePickTheSheetHoldsStaysBesideTheFavoredEnemys(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	human := LanguagePickKey("race:human")
	b := rangerAcolyte(1, append(enemyLanguages("language:giant"), ScopedChoice(human, "language:giant"))...)
	if giantBlocked(t, c, b, human) {
		t.Error("the held pick is blocked")
	}
	if !giantBlocked(t, c, b, LanguagePickKey("background:acolyte")) {
		t.Error("the other pick still offers Giant")
	}
	if problems := c.Choices(b).ChoiceProblems(false); len(problems) != 0 {
		t.Errorf("problems = %+v", problems)
	}
	d, without := Derive(b, c), Derive(rangerAcolyte(1, ScopedChoice(human, "language:giant")), c)
	if len(d.Issues) != len(without.Issues) || countKey(languageKeys(d), "language:giant") != 1 {
		t.Errorf("languages %v, issues %v", languageKeys(d), d.Issues)
	}
}

func TestNoLanguageOfTheEnemyAndAnEnemyNotReachedBlockNothing(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for _, picks := range [][]string{enemyLanguages(LanguageNone), enemyLanguages(LanguageNone, "language:giant")} {
		if giantBlocked(t, c, rangerAcolyte(1, picks...), LanguagePickKey("race:human")) {
			t.Errorf("Giant is blocked with %v", picks)
		}
	}
}

// A pick is one the stored sheet held only when it did: the enemy's language picked now in a free choice is refused,
// as Common, which the race gives, is.
func TestANewFreePickOfTheEnemysLanguageIsRefusedAtTheLevelUpAsCommonIs(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	before := rangerOf("race:human", "", 1, enemyLanguages("language:giant")...)
	for _, owner := range []string{"race:human", "background:acolyte"} {
		for _, language := range []string{"language:common", "language:giant"} {
			t.Run(owner+" "+language, func(t *testing.T) {
				t.Parallel()
				ch := rangerLevel(t, c, before, ScopedChoice(LanguagePickKey(owner), language))
				err := CheckLevelUpOf(before, mustApply(t, c, before, ch), ch, c)
				wantRefusal(t, err, LevelUpReasonFeatureChoice, "full.feature_choice_keys")
				var refusal *LevelUpError
				if errors.As(err, &refusal) && refusal.Code != ChoiceProblemPrerequisite {
					t.Errorf("code = %q, want %q", refusal.Code, ChoiceProblemPrerequisite)
				}
			})
		}
	}
}

func TestAFreePickOfTheEnemysLanguageTheSheetHeldPasses(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	human := ScopedChoice(LanguagePickKey("race:human"), "language:giant")
	held := rangerOf("race:human", "", 1, append(enemyLanguages("language:giant"), human)...)
	ch := rangerLevel(t, c, held)
	if err := CheckLevelUpOf(held, mustApply(t, c, held, ch), ch, c); err != nil {
		t.Errorf("the pick already held: %v", err)
	}
	// The race's pick held and the enemy's Giant chosen later.
	open := rangerOf("race:human", "", 1, human)
	ch = rangerLevel(t, c, open, enemyLanguages("language:giant")...)
	if err := CheckLevelUpOf(open, mustApply(t, c, open, ch), ch, c); err != nil {
		t.Errorf("the enemy's language chosen after the race's: %v", err)
	}
}

// rangerLevel is the ranger's next level with these late picks as its only language picks.
func rangerLevel(t *testing.T, c *Content, b Build, picks ...string) LevelUpChoices {
	t.Helper()
	ch := satisfy(t, c, b, "class:ranger", "")
	ch.LateChoices = append(slices.DeleteFunc(ch.LateChoices, func(k string) bool { return strings.Contains(k, languagePickSuffix) }), picks...)
	return ch
}
