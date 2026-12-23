package rules

import (
	"slices"
	"testing"
)

// The own score is what must stay at 20 or under: above it the sheet has a notice, whatever score
// an item gives.

func aboveTwenty(d Derived) bool {
	return slices.ContainsFunc(d.Issues, func(i Issue) bool {
		return i.Code == IssueScoreAbove20 && i.Field == "full.base_scores.strength"
	})
}

// orcFighter is a half-orc Fighter (Strength +2) with base 18 and this manual bonus.
func orcFighter(level, manual int) Build {
	b := torenLevelUp()
	b.Race, b.Classes[0].Level = "race:half-orc", level
	b.BaseScores[STR] = 18
	b.ExtraAbilityBonuses = map[Ability]int{STR: manual}
	return b
}

// humanFighter is a human Fighter 1 (Strength +1) with this base and this item's score.
func humanFighter(t *testing.T, base, item int) Build {
	t.Helper()
	b := torenLevelUp()
	b.Classes = []ClassLevel{{Class: "class:fighter", Level: 1}}
	b.BaseScores[STR] = base
	b.ItemAbilityScores = map[Ability]int{STR: item}
	return b
}

func TestAScoreAboveTwentyIsReportedByTheOwnScore(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	cases := map[string]struct {
		build func(t *testing.T) Build
		want  bool
	}{
		"a manual bonus does not silence it": {func(*testing.T) Build { return orcFighter(1, 1) }, true},
		"the same +1 in the item's place": {func(t *testing.T) Build {
			t.Helper()
			b := orcFighter(1, 0)
			b.ItemAbilityScores = map[Ability]int{STR: 21}
			return b
		}, false},
		"own 20 and an item of 22": {func(t *testing.T) Build { t.Helper(); return humanFighter(t, 19, 22) }, false},
		"own 21 and an item of 23": {func(t *testing.T) Build { t.Helper(); return humanFighter(t, 20, 23) }, true},
		"own 21 and an item of 19": {func(t *testing.T) Build { t.Helper(); return humanFighter(t, 20, 19) }, true},
		// Guard: the feature's own limit is the ceiling.
		"Primal Champion up to 24": {func(*testing.T) Build {
			b := standard("class:barbarian", 20)
			b.BaseScores[STR] = 20
			return b
		}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := Derive(tc.build(t), c)
			if got := aboveTwenty(d); got != tc.want {
				t.Errorf("reported = %v, want %v (Strength %d)", got, tc.want, abilityOf(d, STR).Score)
			}
		})
	}
}

// The notice is only a notice: the sheet is saved, and a level that does not touch the
// ability is taken.
func TestTheScoreNoticeDoesNotRefuseASaveOrALevel(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := orcFighter(3, 1)
	if !aboveTwenty(Derive(b, c)) {
		t.Error("the own score of 21 is not reported")
	}
	if err := Validate(b, c); err != nil {
		t.Errorf("Validate() = %v", err)
	}
	if _, err := takeLevel(t, c, b, LevelUpChoices{AbilityIncrease: map[Ability]int{DEX: 2}}); err != nil {
		t.Errorf("a level that raises Dexterity: %v", err)
	}
}
