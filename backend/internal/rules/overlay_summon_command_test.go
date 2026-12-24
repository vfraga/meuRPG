package rules

import (
	"testing"
)

// The summon that acts with its owner's bonus action, its command distance and the slot that may pay for a
// feature's summon.

func commandSpell(rangeFt int) Overlay {
	ts := summonSpell()
	ts.Summon.TurnMode, ts.Summon.CommandRangeFt = SummonTurnOwnerBonusAction, rangeFt
	return Overlay{Revision: 1, Creatures: []TableCreature{packLeaderCreature()}, Spells: []TableSpell{ts}}
}

func commandFeature(rangeFt, slotMin int) Overlay {
	return classFeatureSummonOverlay(func(f *TableClassFeature) {
		f.Summon.TurnMode, f.Summon.CommandRangeFt, f.Summon.SlotMinLevel = SummonTurnOwnerBonusAction, rangeFt, slotMin
	})
}

func TestASummonCommandedWithTheOwnersBonusActionIsAccepted(t *testing.T) {
	t.Parallel()
	srd := loadForTest(t)
	for _, tc := range []struct {
		name, spell string
		o           Overlay
		rangeFt     int
		slotMin     int
	}{
		{"a spell with no distance", callOfThePack, commandSpell(0), 0, 0},
		{"a spell with the least distance", callOfThePack, commandSpell(5), 5, 0},
		{"a spell with the most distance", callOfThePack, commandSpell(600), 600, 0},
		{"a feature that no slot pays", FeatureSummonSpellKey(summonerFeatureKey), commandFeature(60, 0), 60, 0},
		{"a feature that a slot of circle 1 pays", FeatureSummonSpellKey(summonerFeatureKey), commandFeature(60, 1), 60, 1},
		{"a feature that a slot of circle 9 pays", FeatureSummonSpellKey(summonerFeatureKey), commandFeature(60, 9), 60, 9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, err := srd.With(tc.o)
			if err != nil {
				t.Fatalf("With() error = %v", err)
			}
			rule, ok := c.SummonRule(tc.spell)
			if !ok || rule.TurnMode != SummonTurnOwnerBonusAction || rule.CommandRangeFt != tc.rangeFt || rule.SlotMinLevel != tc.slotMin {
				t.Errorf("SummonRule = %+v, %v; want the command mode, %d ft. and circle %d", rule, ok, tc.rangeFt, tc.slotMin)
			}
		})
	}
}

func TestTheCommandDistanceAndThePayingSlotAreRefusedWhereTheyDoNotFit(t *testing.T) {
	t.Parallel()
	srd := loadForTest(t)
	spellWith := func(edit func(*TableSummon)) Overlay {
		ts := summonSpell()
		edit(ts.Summon)
		return Overlay{Revision: 1, Creatures: []TableCreature{packLeaderCreature()}, Spells: []TableSpell{ts}}
	}
	for _, tc := range []struct {
		name, field string
		o           Overlay
	}{
		{"a distance of 4", ".summon.command_range_ft", commandSpell(4)},
		{"a distance of 601", ".summon.command_range_ft", commandSpell(601)},
		{"a negative distance", ".summon.command_range_ft", commandSpell(-1)},
		{"a distance with its own initiative", ".summon.command_range_ft", spellWith(func(s *TableSummon) {
			s.TurnMode, s.CommandRangeFt = SummonTurnOwnInitiative, 30
		})},
		{"a distance with the group roll", ".summon.command_range_ft", spellWith(func(s *TableSummon) { s.CommandRangeFt = 30 })},
		{"a paying slot on a spell", ".summon.slot_min_level", spellWith(func(s *TableSummon) { s.SlotMinLevel = 1 })},
		{"a paying circle of 10", ".summon.slot_min_level", commandFeature(0, 10)},
		{"a negative paying circle", ".summon.slot_min_level", commandFeature(0, -1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := srd.With(tc.o)
			if !violatesAt(err, tc.field, ReasonValue) {
				t.Errorf("With() error = %v, want %s at %s", err, ReasonValue, tc.field)
			}
		})
	}
}
