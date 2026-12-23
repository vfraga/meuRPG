package rules

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// A worn item sets an ability score: with the Gauntlets of Ogre Power Strength is 19, and they do
// nothing at 19 or more (SRD 5.1, Magic Items). The score is the higher of the character's own and
// the item's, and the 20 of an increase (Ability Score Improvement) is about the own score only.

const (
	itemHalfFeat  = "feat:meio-talento" + tableSuffix
	itemFixedFeat = "feat:braco-forte" + tableSuffix
	itemCapFeat   = "feat:sangue-gigante" + tableSuffix
)

// itemFeats is a table with a feat that lets the player choose Strength or Dexterity, one that
// raises Strength, and one whose feature raises Strength with 24 as its limit.
func itemFeats(t *testing.T) *Content {
	t.Helper()
	feat := func(key, name string, e Effect) TableFeat {
		return TableFeat{TableEntry: TableEntry{Key: key, NamePT: name}, DescPT: []string{"x"}, Effects: []Effect{e}}
	}
	return withOverlay(t, Overlay{Revision: 1, Feats: []TableFeat{
		feat(itemHalfFeat, "Meio talento", Effect{Type: "ability_increase", Count: 1, From: []string{"str", "dex"}, Value: "1"}),
		feat(itemFixedFeat, "Braço forte", Effect{Type: "ability_increase", Count: 1, From: []string{"str"}, Value: "1"}),
		feat(itemCapFeat, "Sangue de gigante", Effect{Type: "modifier", Target: "score.str", Mode: "add", Value: "4", Cap: 24}),
	}})
}

// itemFighter is a Fighter 3 whose race (lightfoot halfling) gives no Strength, so str is the
// own score of Strength.
func itemFighter(str int) Build {
	b := torenLevelUp()
	b.Race, b.Subrace = "race:halfling", "subrace:lightfoot-halfling"
	b.BaseScores[STR] = str
	return b
}

// withItem is b wearing an item that makes Strength score.
func withItem(t *testing.T, b Build, score int) Build {
	t.Helper()
	b.ItemAbilityScores = map[Ability]int{STR: score}
	return b
}

// takeLevel takes the fighter's next level with ch and checks it.
func takeLevel(t *testing.T, c *Content, before Build, ch LevelUpChoices) (Build, error) {
	t.Helper()
	ch.Class, ch.HitPoints = "class:fighter", LevelUpHitPoints{Average: true}
	after := mustApply(t, c, before, ch)
	return after, CheckLevelUpOf(before, after, ch, c)
}

func wantStrength(t *testing.T, c *Content, b Build, own, item, score int) {
	t.Helper()
	d := Derive(b, c)
	s := abilityOf(d, STR)
	gotOwn, gotItem := s.OwnScore, s.ItemScore
	if gotOwn != own || gotItem != item || s.Score != score {
		t.Errorf("Strength = own %d, item %d, score %d; want %d, %d, %d", gotOwn, gotItem, s.Score, own, item, score)
	}
	if s.Bonus != score-s.Base || s.Modifier != modifier(score) {
		t.Errorf("bonus %+d and modifier %+d over a base of %d, want them to explain %d", s.Bonus, s.Modifier, s.Base, score)
	}
	// Every other number of the sheet reads the total.
	save, want := saveOf(d, STR), modifier(score)
	if save.Proficient {
		want += d.ProficiencyBonus
	}
	if save.Bonus != want {
		t.Errorf("Strength save = %+d, want %+d of a score of %d", save.Bonus, want, score)
	}
	if d.CarryCapacityLb != 15*score {
		t.Errorf("carrying capacity = %d, want 15 times %d", d.CarryCapacityLb, score)
	}
}

func TestAnItemsScoreDoesNotCountAgainstTheCeilingOfAnIncrease(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	t.Run("own 15 with an item of 19, up to 20", func(t *testing.T) {
		t.Parallel()
		b := withItem(t, itemFighter(15), 19)
		wantStrength(t, c, b, 15, 19, 19)
		for _, step := range []struct {
			increase   map[Ability]int
			own, score int
		}{
			{map[Ability]int{STR: 2}, 17, 19},         // level 4
			{nil, 17, 19},                             // level 5
			{map[Ability]int{STR: 2}, 19, 19},         // level 6
			{nil, 19, 19},                             // level 7
			{map[Ability]int{STR: 1, DEX: 1}, 20, 20}, // level 8: the item does nothing
		} {
			after, err := takeLevel(t, c, b, LevelUpChoices{AbilityIncrease: step.increase})
			if err != nil {
				t.Fatalf("level %d with %v: %v", b.Classes[0].Level+1, step.increase, err)
			}
			wantStrength(t, c, after, step.own, 19, step.score)
			b = after
		}
	})
	t.Run("own 15 with an item of 21", func(t *testing.T) {
		t.Parallel()
		after, err := takeLevel(t, c, withItem(t, itemFighter(15), 21), LevelUpChoices{AbilityIncrease: map[Ability]int{STR: 2}})
		if err != nil {
			t.Fatalf("+2 Strength on an own score of 15: %v", err)
		}
		wantStrength(t, c, after, 17, 21, 21)
	})
	t.Run("own 19 with an item of 21", func(t *testing.T) {
		t.Parallel()
		_, err := takeLevel(t, c, withItem(t, itemFighter(19), 21), LevelUpChoices{AbilityIncrease: map[Ability]int{STR: 2}})
		wantRefusal(t, err, LevelUpReasonAbilityAbove20, "full.extra_ability_bonuses.strength")
	})
	// Guard: an own score of 19 takes +1 and no more.
	t.Run("own 19 without an item", func(t *testing.T) {
		t.Parallel()
		_, err := takeLevel(t, c, itemFighter(19), LevelUpChoices{AbilityIncrease: map[Ability]int{STR: 2}})
		wantRefusal(t, err, LevelUpReasonAbilityAbove20, "full.extra_ability_bonuses.strength")
		if _, err := takeLevel(t, c, itemFighter(19), LevelUpChoices{AbilityIncrease: map[Ability]int{STR: 1, DEX: 1}}); err != nil {
			t.Errorf("+1 Strength and +1 Dexterity: %v", err)
		}
	})
}

func TestAFeatThatRaisesAScoreIgnoresTheItemsScore(t *testing.T) {
	t.Parallel()
	c := itemFeats(t)
	for name, increase := range map[string]map[Ability]int{
		"filled by the server": nil,
		"sent":                 {STR: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			after, err := takeLevel(t, c, withItem(t, itemFighter(16), 20), LevelUpChoices{Feat: itemFixedFeat, AbilityIncrease: increase})
			if err != nil {
				t.Fatalf("the feat's +1 on an own score of 16: %v", err)
			}
			wantStrength(t, c, after, 17, 20, 20)
		})
	}
}

func TestTheFeatOfferCapsAnAbilityByItsOwnScore(t *testing.T) {
	t.Parallel()
	c := itemFeats(t)
	capped := func(b Build) bool {
		offer, err := LevelUpOptions(b, "class:fighter", c)
		if err != nil {
			t.Fatal(err)
		}
		return slices.Contains(featOption(t, offer.Feats, itemHalfFeat).Capped, STR)
	}
	raise := LevelUpChoices{Feat: itemHalfFeat, AbilityIncrease: map[Ability]int{STR: 1}}
	t.Run("an item lifts the score to 20", func(t *testing.T) {
		t.Parallel()
		b := withItem(t, itemFighter(16), 20)
		if capped(b) {
			t.Error("Strength is capped with an own score of 16")
		}
		if _, err := takeLevel(t, c, b, raise); err != nil {
			t.Errorf("raising Strength with an own score of 16: %v", err)
		}
	})
	t.Run("the own score is 20 under an item of 21", func(t *testing.T) {
		t.Parallel()
		b := withItem(t, itemFighter(20), 21)
		if !capped(b) {
			t.Error("Strength is not capped with an own score of 20")
		}
		_, err := takeLevel(t, c, b, raise)
		wantRefusal(t, err, LevelUpReasonAbilityAbove20, "full.extra_ability_bonuses.strength")
	})
	// Guard.
	t.Run("the own score is 20", func(t *testing.T) {
		t.Parallel()
		if !capped(itemFighter(20)) {
			t.Error("Strength is not capped with an own score of 20")
		}
		_, err := takeLevel(t, c, itemFighter(20), raise)
		wantRefusal(t, err, LevelUpReasonAbilityAbove20, "full.extra_ability_bonuses.strength")
	})
}

func TestALevelUpCannotChangeTheItemsScore(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for name, tc := range map[string]struct {
		ability Ability
		field   string
		score   int
	}{
		"raised": {STR, "strength", 21}, "lowered": {STR, "strength", 17}, "removed": {STR, "strength", 0},
		"put on another ability": {DEX, "dexterity", 19},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			before := withItem(t, itemFighter(15), 19)
			after, err := takeLevel(t, c, before, LevelUpChoices{AbilityIncrease: map[Ability]int{DEX: 2}})
			if err != nil {
				t.Fatalf("the level that does not touch the item: %v", err)
			}
			after.ItemAbilityScores[tc.ability] = tc.score
			if got := before.ItemAbilityScores; len(got) != 1 || got[STR] != 19 {
				t.Fatalf("writing the item of the new sheet changed the old one's: %v", got)
			}
			wantRefusal(t, CheckLevelUp(before, after, c), LevelUpReasonLocked, "full.item_ability_scores."+tc.field)
		})
	}
}

func TestAnItemsBonusMovedToItsPlaceFreesTheIncrease(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	up := LevelUpChoices{AbilityIncrease: map[Ability]int{STR: 2}}
	// Guard: written in the manual bonus it is part of the own score, 19.
	manual := itemFighter(15)
	manual.ExtraAbilityBonuses = map[Ability]int{STR: 4}
	if got := abilityOf(Derive(manual, c), STR).Score; got != 19 {
		t.Fatalf("Strength = %d, want 19", got)
	}
	_, err := takeLevel(t, c, manual, up)
	wantRefusal(t, err, LevelUpReasonAbilityAbove20, "full.extra_ability_bonuses.strength")

	moved := withItem(t, itemFighter(15), 19)
	wantStrength(t, c, moved, 15, 19, 19)
	after, err := takeLevel(t, c, moved, up)
	if err != nil {
		t.Fatalf("+2 Strength with the bonus in the item's place: %v", err)
	}
	wantStrength(t, c, after, 17, 19, 19)
}

// The item never lowers a score, and a feature that raises one raises the own score alone.
func TestTheScoreIsTheHigherOfTheOwnAndTheItems(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	champion := func(str int) Build { // Primal Champion: Strength +4, up to 24
		b := standard("class:barbarian", 20)
		b.Race = "race:halfling"
		b.BaseScores[STR] = str
		return b
	}
	wantStrength(t, c, withItem(t, itemFighter(15), 10), 15, 10, 15)
	wantStrength(t, c, withItem(t, itemFighter(19), 19), 19, 19, 19)
	wantStrength(t, c, itemFighter(15), 15, 0, 15)
	wantStrength(t, c, withItem(t, champion(16), 21), 20, 21, 21)
	wantStrength(t, c, withItem(t, champion(20), 21), 24, 21, 24)
}

// With no item the score is the own one, however low a penalty takes it.
func TestAScoreUnderZeroWithNoItemStays(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := standard("class:fighter", 1)
	b.Race, b.ExtraAbilityBonuses = "race:gnome", map[Ability]int{CHA: -10}
	if s := abilityOf(Derive(b, c), CHA); s.OwnScore != -2 || s.Score != -2 || s.Bonus != -10 {
		t.Errorf("Charisma = %+v, want the 8 with its penalty of 10", s)
	}
	if got := c.PlacedAbilityPoints(b); got != 0 {
		t.Errorf("PlacedAbilityPoints() = %d, want none", got)
	}
}

// A feature that lifts the ceiling of a score (up to 24 here) lifts it for the increase and
// for a feat. The own score is 17 + 4 = 21.
func TestAFeatureThatLiftsTheCeilingLiftsItForTheIncreaseAndTheFeat(t *testing.T) {
	t.Parallel()
	c := itemFeats(t)
	lifted := func() Build {
		b := itemFighter(17)
		b.Feats = []string{itemCapFeat}
		return b
	}
	offer, err := LevelUpOptions(lifted(), "class:fighter", c)
	if err != nil {
		t.Fatal(err)
	}
	if capped := featOption(t, offer.Feats, itemHalfFeat).Capped; slices.Contains(capped, STR) {
		t.Errorf("capped = %v, want Strength open below 24", capped)
	}
	for name, tc := range map[string]struct {
		ch   LevelUpChoices
		want int
	}{
		"the increase":      {LevelUpChoices{AbilityIncrease: map[Ability]int{STR: 2}}, 23},
		"a feat of choice":  {LevelUpChoices{Feat: itemHalfFeat, AbilityIncrease: map[Ability]int{STR: 1}}, 22},
		"a feat that fills": {LevelUpChoices{Feat: itemFixedFeat}, 22},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			after, err := takeLevel(t, c, lifted(), tc.ch)
			if err != nil {
				t.Fatalf("below the ceiling of 24: %v", err)
			}
			if got := abilityOf(Derive(after, c), STR).Score; got != tc.want {
				t.Errorf("Strength = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestTheItemsScoreIsFromOneToThirty(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for name, tc := range map[string]struct {
		score int
		ok    bool
	}{"-1": {-1, false}, "0, no item": {0, true}, "1": {1, true}, "30": {30, true}, "31": {31, false}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := Validate(withItem(t, itemFighter(15), tc.score), c)
			ve, refused := errors.AsType[*ValidationError](err)
			switch {
			case tc.ok && err != nil:
				t.Errorf("Validate() = %v, want none", err)
			case !tc.ok && (!refused || ve.Field != "full.item_ability_scores.strength"):
				t.Errorf("Validate() = %v, want full.item_ability_scores.strength refused", err)
			}
		})
	}
}

// A sheet that placed a race's "bonuses to your choice" in the manual bonuses keeps them in
// the place of the picks; an item's score never stands for them.
func TestAnItemsScoreDoesNotAnswerARacesOpenBonuses(t *testing.T) {
	t.Parallel()
	race, _, _ := tableMisc() // +2 and +1 to place
	c := withOverlay(t, Overlay{Revision: 1, Races: []TableRace{race}})
	b := choiceBuild(race.Key, "", ClassLevel{Class: "class:fighter", Level: 1})
	asks := func(b Build) bool {
		return slices.ContainsFunc(Derive(b, c).Issues, func(i Issue) bool { return i.Code == IssueRaceBonus })
	}
	open := func(b Build) int {
		n := 0
		for _, g := range c.Choices(b).Groups {
			for _, ch := range g.Choices {
				if strings.HasPrefix(ch.Key, race.Key+textSeparator+"bonus") {
					n += ch.Missing()
				}
			}
		}
		return n
	}
	placed := map[Ability]int{STR: 2, DEX: 1}
	// Guard: the manual bonuses answer them.
	manual := b
	manual.ExtraAbilityBonuses = placed
	if asks(manual) || open(manual) != 0 {
		t.Error("with the bonuses placed by hand the sheet still asks for them")
	}
	b.ItemAbilityScores = map[Ability]int{STR: b.BaseScores[STR] + 2, DEX: b.BaseScores[DEX] + 1}
	if !asks(b) {
		t.Error("with the same scores in the item's place the sheet does not ask for the race's bonuses")
	}
	if open(b) == 0 {
		t.Error("with the same scores in the item's place the race's picks are answered")
	}
}

// The half-elf's reminder of its two +1 is silenced by a manual bonus, not by an item's score.
func TestAnItemsScoreDoesNotSilenceTheHalfElfsReminder(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := choiceBuild("race:half-elf", "", ClassLevel{Class: "class:fighter", Level: 1})
	reminds := func(b Build) bool {
		return slices.ContainsFunc(Derive(b, c).Hints, func(h Hint) bool { return h.Source == "race:half-elf" && h.Mode == "note" })
	}
	if !reminds(b) {
		t.Fatal("a half-elf with nothing picked is not reminded")
	}
	b.ItemAbilityScores = map[Ability]int{STR: 19, DEX: 19}
	if !reminds(b) {
		t.Error("an item's score silences the reminder")
	}
	if got := choiceOf(t, c.Choices(b), AbilityChoiceKey("race:half-elf")).Missing(); got != 2 {
		t.Errorf("%d picks are open, want 2", got)
	}
}

// The half-elf's picks say what they changed of the character's own score, under an item's too.
func TestThePicksOfAHalfElfSayTheOwnScoreUnderAnItem(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := choiceBuild("race:half-elf", "", ClassLevel{Class: "class:fighter", Level: 1})
	for _, a := range []Ability{DEX, CON} {
		b.FeatureChoices = append(b.FeatureChoices, ScopedChoice(AbilityChoiceKey("race:half-elf"), abilityPrefix+string(a)))
	}
	said := choiceOf(t, c.Choices(b), AbilityChoiceKey("race:half-elf")).ResultPT
	b.ItemAbilityScores = map[Ability]int{DEX: 19}
	if got := choiceOf(t, c.Choices(b), AbilityChoiceKey("race:half-elf")).ResultPT; said == "" || got != said {
		t.Errorf("result under the item = %q, want %q", got, said)
	}
}
