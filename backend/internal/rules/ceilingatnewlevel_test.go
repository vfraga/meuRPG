package rules

import (
	"slices"
	"testing"
)

const ceilingSub = "subclass:sangue" + tableSuffix

// ceilingContent is a table whose Fighter subclass gives, at level 4 (an Ability Score
// Improvement), +1 Strength with 24 as its limit; with no subclass, only the two +1 feats.
func ceilingContent(t *testing.T) *Content {
	t.Helper()
	feat := func(key, name string, from []string) TableFeat {
		return TableFeat{
			TableEntry: TableEntry{Key: key, NamePT: name}, DescPT: []string{"x"},
			Effects: []Effect{{Type: "ability_increase", Count: 1, From: from, Value: "1"}},
		}
	}
	return withOverlay(t, Overlay{
		Revision: 1,
		Feats:    []TableFeat{feat(itemHalfFeat, "Meio talento", []string{"str", "dex"}), feat(itemFixedFeat, "Braço forte", []string{"str"})},
		Subclasses: []TableSubclass{{
			TableEntry: TableEntry{Key: ceilingSub, NamePT: "Sangue antigo"}, Class: "class:fighter",
			Levels: []TableSubclassLevel{{Level: 4, Features: []TableFeature{{
				Key: "feature:sangue-antigo" + tableSuffix, NamePT: "Sangue antigo", DescPT: []string{"x"},
				Effects: []Effect{{Type: "modifier", Target: "score.str", Mode: "add", Value: "1", Cap: 24}},
			}}}},
		}},
	})
}

// The ceiling of an increase is the one of the sheet at the new level: a feature the level brings
// raises it for the offer, for the feat's increase and for the improvement alike.
func TestTheCeilingOfAnIncreaseIsTheNewLevels(t *testing.T) {
	t.Parallel()
	c := ceilingContent(t)

	t.Run("a feature of the level leaves room", func(t *testing.T) {
		t.Parallel()
		b := itemFighter(20)
		b.Classes[0].Subclass = ceilingSub
		offer := mustOffer(t, c, b, "class:fighter")
		if o := featOption(t, offer.Feats, itemHalfFeat); slices.Contains(o.Capped, STR) {
			t.Errorf("capped = %v, want Strength open", o.Capped)
		}
		if _, err := takeLevel(t, c, b, LevelUpChoices{Feat: itemHalfFeat, AbilityIncrease: map[Ability]int{STR: 1}}); err != nil {
			t.Errorf("the +1 feat: %v", err)
		}
		after, err := takeLevel(t, c, b, LevelUpChoices{Feat: itemFixedFeat})
		if err != nil {
			t.Fatalf("the feat that raises Strength: %v", err)
		}
		if got := abilityOf(Derive(after, c), STR).Score; got != 22 {
			t.Errorf("Strength = %d, want 22: 20, the feature's 1 and the feat's 1", got)
		}
	})

	t.Run("without the feature the ceiling is 20", func(t *testing.T) {
		t.Parallel()
		b := itemFighter(20)
		offer := mustOffer(t, c, b, "class:fighter")
		if o := featOption(t, offer.Feats, itemHalfFeat); !slices.Contains(o.Capped, STR) {
			t.Errorf("capped = %v, want Strength capped", o.Capped)
		}
		_, err := takeLevel(t, c, b, LevelUpChoices{Feat: itemHalfFeat, AbilityIncrease: map[Ability]int{STR: 1}})
		wantRefusal(t, err, LevelUpReasonAbilityAbove20, "full.extra_ability_bonuses.strength")
	})

	// 22 with the manual bonus, 23 with the feature: one point of room under 24.
	t.Run("the improvement has the same room", func(t *testing.T) {
		t.Parallel()
		b := itemFighter(20)
		b.Classes[0].Subclass = ceilingSub
		b.ExtraAbilityBonuses = map[Ability]int{STR: 2}
		_, err := takeLevel(t, c, b, LevelUpChoices{AbilityIncrease: map[Ability]int{STR: 2}})
		wantRefusal(t, err, LevelUpReasonAbilityAbove20, "full.extra_ability_bonuses.strength")
	})
}
