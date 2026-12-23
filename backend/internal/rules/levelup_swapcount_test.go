package rules

import (
	"slices"
	"testing"
)

// With an invocation given up, exactly one comes in for it, beside what the level and its late choices ask, whatever the
// sheet holds past its number: the master may have given one more.

const eldritchSight = "feature:eldritch-invocation-eldritch-sight"

func TestAnInvocationSwapGivesOneForOneWhateverTheSheetHolds(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	cases := map[string]struct {
		level   int
		asked   int // the new invocations the level asks
		extra   bool
		out     string
		in      []string
		refused bool
	}{
		"at the number, one for one":          {5, 0, false, devils, []string{mire}, false},
		"at the number, none taken":           {5, 0, false, devils, nil, true},
		"at the number, two taken":            {5, 0, false, devils, []string{mire, eldritchSight}, true},
		"one past, one for one":               {5, 0, true, devils, []string{mire}, false},
		"one past, none taken":                {5, 0, true, devils, nil, true},
		"one past, two taken":                 {5, 0, true, devils, []string{mire, eldritchSight}, true},
		"one past, a new one and the swap":    {6, 1, true, devils, []string{mire, eldritchSight}, false},
		"one past, the swap's one alone":      {6, 1, true, devils, []string{mire}, true},
		"one past, a new one and no swap":     {6, 1, true, "", []string{mire}, false},
		"at the number, a new one and a swap": {6, 1, false, devils, []string{mire, eldritchSight}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := fiendWith(t, c, tc.level, agonizing, devils, beast)
			if tc.extra {
				b.FeatureChoices = append(b.FeatureChoices, armor)
			}
			if asked := newInvocationsOffered(t, c, b); asked != tc.asked {
				t.Fatalf("the offer asks %d new invocations, want %d", asked, tc.asked)
			}
			ch, after := warlockLevel(t, c, b, tc.out, tc.in...)
			wantSwap(t, CheckLevelUpOf(b, after, ch, c), tc.refused, after, tc.out)
		})
	}
}

// newInvocationsOffered is how many new invocations the warlock's next level asks.
func newInvocationsOffered(t *testing.T, c *Content, b Build) int {
	t.Helper()
	n := 0
	for _, fc := range mustOffer(t, c, b, "class:warlock").FeatureChoices {
		if fc.Feature.Key == invocationsFeature {
			n += fc.Choose
		}
	}
	return n
}

// wantSwap fails unless the swap was refused, or accepted with the invocation given up gone.
func wantSwap(t *testing.T, err error, refused bool, after Build, out string) {
	t.Helper()
	switch {
	case refused:
		wantRefusal(t, err, LevelUpReasonFeatureChoice, "full.feature_choice_keys")
	case err != nil:
		t.Fatalf("CheckLevelUpOf() = %v", err)
	case out != "" && slices.Contains(after.FeatureChoices, out):
		t.Errorf("the given up invocation is still on the sheet: %v", after.FeatureChoices)
	}
}

// An invocation taken past the number is judged like any other.
func TestASwapPastTheNumberStillJudgesTheInvocationTaken(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := fiendWith(t, c, 5, agonizing, devils, beast)
	b.FeatureChoices = append(b.FeatureChoices, armor)
	ch, after := warlockLevel(t, c, b, devils, ascendant)
	wantRefusal(t, CheckLevelUpOf(b, after, ch, c), LevelUpReasonFeatureChoice, "full.feature_choice_keys")
}

func TestAKnownSpellSwapGivesOneForOneWhateverTheSheetHolds(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	past := sorcererFour(t, c)
	past.SpellsKnown = append(past.SpellsKnown, "spell:shatter")
	// The level gives one new spell (fly): the swap's replacement is the second.
	ch, after := takeAs(t, c, past, "class:sorcerer", "spell:burning-hands", "spell:fly", "spell:scorching-ray")
	if err := CheckLevelUpOf(past, after, ch, c); err != nil {
		t.Errorf("one spell past the number, one for one: %v", err)
	}
	ch, after = takeAs(t, c, past, "class:sorcerer", "spell:burning-hands", "spell:fly")
	wantRefusal(t, CheckLevelUpOf(past, after, ch, c), LevelUpReasonSpells, "full.known_spell_keys")
}
