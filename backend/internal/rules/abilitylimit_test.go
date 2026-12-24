package rules

import (
	"math/rand/v2"
	"testing"
)

// RN-24 and #1704: a player's edit of a draft is refused only when it takes the sheet further over the
// limit of placed points than the stored sheet is; an improvement that was owed and is made by hand in
// the same edit does not count.

const wizardASI1 = "feature:wizard-ability-score-improvement-1"

// limitWizard is a human wizard of the level: Strength 16 of the character's own.
func limitWizard(level int, manual map[Ability]int, itemStrength int) Build {
	b := standard("class:wizard", level)
	b.ExtraAbilityBonuses = manual
	if itemStrength > 0 {
		b.ItemAbilityScores = map[Ability]int{STR: itemStrength}
	}
	return b
}

// limitGrappler is b with the feat, taken in place of the improvement of level 4 when slot is true.
func limitGrappler(b Build, slot bool) Build {
	b.Feats = []string{"feat:grappler"}
	if slot {
		b.FeatSlots = map[string]string{"feat:grappler": wizardASI1}
	}
	return b
}

func TestRN24_AnEditGoesFurtherOverTheLimit(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	halfElf := func(manual map[Ability]int) Build {
		b := limitWizard(1, manual, 0)
		b.Race = "race:half-elf"
		return b
	}
	two := map[Ability]int{DEX: 2}
	withFeat := limitGrappler(limitWizard(4, nil, 19), false)
	cases := []struct {
		name         string
		stored, next Build
		further      bool
	}{
		{"made, then an item of the master: nothing of the points changes", limitWizard(4, two, 19), limitWizard(4, two, 19), false},
		{"owed under an item: made in the edit", limitWizard(4, nil, 19), limitWizard(4, two, 19), false},
		{"1 more by hand", limitWizard(4, two, 19), limitWizard(4, map[Ability]int{DEX: 2, CON: 1}, 19), true},
		{"a higher score of the item", limitWizard(4, two, 19), limitWizard(4, two, 20), true},
		{"level 3 with an item goes to 4 and makes the improvement", limitWizard(3, nil, 19), limitWizard(4, two, 19), false},
		{"a half-elf within the limit places a point past it", halfElf(nil), halfElf(map[Ability]int{STR: 1}), true},
		{"owed and no item: 4 by hand", limitWizard(4, nil, 0), limitWizard(4, map[Ability]int{DEX: 2, CON: 2}, 0), true},
		{"owed and no item: 2 by hand", limitWizard(4, nil, 0), limitWizard(4, two, 0), false},
		{"two owed at level 8, down to 3 with 4 by hand", limitWizard(8, nil, 0), limitWizard(3, map[Ability]int{DEX: 2, CON: 2}, 0), true},
		{"a feat takes the slot and 2 more are placed by hand", withFeat, limitGrappler(limitWizard(4, two, 19), true), true},
		{"a feat takes the slot", withFeat, limitGrappler(limitWizard(4, nil, 19), true), false},
		{"already over, a penalty", limitWizard(4, two, 19), limitWizard(4, map[Ability]int{DEX: 2, WIS: -1}, 19), false},
		{"under an item: 1 by hand on its ability", limitWizard(4, two, 19), limitWizard(4, map[Ability]int{DEX: 2, STR: 1}, 19), true},
		{"under an item: 4 by hand on its ability", limitWizard(4, two, 19), limitWizard(4, map[Ability]int{DEX: 2, STR: 4}, 19), true},
		{"the item dropped and its lift placed by hand", limitWizard(4, two, 19), limitWizard(4, map[Ability]int{DEX: 2, CON: 3}, 0), true},
		{"the item dropped alone", limitWizard(4, two, 19), limitWizard(4, two, 0), false},
		{"after the item was dropped, its lift placed by hand", limitWizard(4, two, 0), limitWizard(4, map[Ability]int{DEX: 2, CON: 3}, 0), true},
	}
	for _, tc := range cases {
		if got := c.GoesFurtherOverAbilityLimit(tc.stored, tc.next); got != tc.further {
			t.Errorf("%s: further = %t, want %t", tc.name, got, tc.further)
		}
	}
}

// limitDice is a repeatable source: the same sheets on every run.
type limitDice struct{ src *rand.PCG }

// below is a number from 0 to n-1.
func (d limitDice) below(n int) int { return int(d.src.Uint64()>>33) % n }

// randomLimitSheet is a level 4 or 8 wizard with random manual bonuses and, for two abilities, random item scores.
func randomLimitSheet(r limitDice, level int) Build {
	manual := map[Ability]int{}
	for _, a := range AllAbilities() {
		if r.below(3) == 0 {
			manual[a] = r.below(6) - 1
		}
	}
	b := limitWizard(level, manual, 0)
	b.ItemAbilityScores = map[Ability]int{}
	for _, a := range []Ability{STR, DEX} {
		if r.below(2) == 0 {
			b.ItemAbilityScores[a] = 14 + r.below(10)
		}
	}
	return b
}

// Over a chain of accepted edits of a draft that keeps its levels, race and feats, the positive manual
// bonuses never pass what the race and the improvements let the player place, or what the first sheet
// already passed it by, plus the improvements made.
func TestRN24_AChainOfEditsNeverPlacesMorePointsByHand(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	r := limitDice{rand.NewPCG(24, 1704)}
	for chain := range 60 {
		level := 4 + 4*r.below(2)
		sheet := randomLimitSheet(r, level)
		first := PositiveManualBonus(sheet) - c.FreeAbilityPoints(sheet)
		owedFirst, _ := c.c.increasePoints(sheet)
		for step := range 60 {
			next := randomLimitSheet(r, level)
			// Most edits change one thing only: the manual bonuses or the items.
			switch r.below(3) {
			case 0:
				next.ExtraAbilityBonuses = sheet.ExtraAbilityBonuses
			case 1:
				next.ItemAbilityScores = sheet.ItemAbilityScores
			}
			if c.GoesFurtherOverAbilityLimit(sheet, next) {
				continue
			}
			sheet = next
			owed, _ := c.c.increasePoints(sheet)
			over := PositiveManualBonus(sheet) - c.FreeAbilityPoints(sheet)
			if bound := max(0, first+max(0, owedFirst-owed)); over > bound {
				t.Fatalf("chain %d, step %d: %d points past the limit by hand, want at most %d", chain, step, over, bound)
			}
		}
	}
}
