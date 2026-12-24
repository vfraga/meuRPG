package rules

import (
	"slices"
	"testing"
)

// The fields of the spells that hold a creature: condition_choice (Blindness/Deafness), save_abilities and a negative
// ac_bonus (Slow) and a creatures target with no count (Pass without Trace).

func TestLoadCombatEffectsRefusesAChoiceAndASaveAbilityItCannotRead(t *testing.T) {
	t.Parallel()
	conds := allConditionsJSON("")
	choice := func(list, more string) string {
		return `"spell:bless":{"applies":"failed_save","condition_choice":[` + list + `]` + more + `}`
	}
	bonus := func(more string) string {
		return `"spell:bless":{"modifiers":[{"kind":"roll_bonus","value":-2,` + more + `}]}`
	}
	two := `"condition:blinded","condition:deafened"`
	good := map[string]string{
		"a choice":              choice(two, ""),
		"a Dexterity-only save": bonus(`"applies_to":["save"],"save_abilities":["dex"]`),
		"a smaller armor class": `"spell:bless":{"modifiers":[{"kind":"ac_bonus","value":-2}]}`,
	}
	for name, spells := range good {
		if err := combatEffectsFixture().loadCombatEffects(fixtureFile(conds, spells, `"effect:x":{"visibility":"public"}`)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	bad := map[string]string{
		"a choice of one":                choice(`"condition:blinded"`, ""),
		"the same condition twice":       choice(`"condition:blinded","condition:blinded"`, ""),
		"a choice that is no condition":  choice(`"condition:blinded","condition:bored"`, ""),
		"a choice beside a condition":    choice(two, `,"conditions":["condition:prone"]`),
		"a choice without a save":        `"spell:bless":{"applies":"all","condition_choice":[` + two + `]}`,
		"save abilities on attacks":      bonus(`"applies_to":["save","attack"],"save_abilities":["dex"]`),
		"save abilities of no ability":   bonus(`"applies_to":["save"],"save_abilities":["luck"]`),
		"save abilities on another kind": `"spell:bless":{"modifiers":[{"kind":"ac_bonus","value":1,"save_abilities":["dex"]}]}`,
		"an armor class bonus of zero":   `"spell:bless":{"modifiers":[{"kind":"ac_bonus"}]}`,
	}
	for name, spells := range bad {
		if err := combatEffectsFixture().loadCombatEffects(fixtureFile(conds, spells, `"effect:x":{"visibility":"public"}`)); err == nil {
			t.Errorf("%s: the loader accepted it", name)
		}
	}
}

func TestATableSpellCannotTakeArmorClassAway(t *testing.T) {
	t.Parallel()
	if spellModifierRefusal(EffectModifier{Kind: ModifierACBonus, Value: -2}, false) == nil {
		t.Error("a table spell's ac_bonus of -2 was accepted")
	}
}

func TestACreaturesTargetWithNoCountNeedsItsReach(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		in   spellTargetOverride
		good bool
	}{
		"a reach alone":     {spellTargetOverride{Kind: TargetCreatures, ReachFt: 30}, true},
		"no reach":          {spellTargetOverride{Kind: TargetCreatures}, false},
		"a reach of 7 ft":   {spellTargetOverride{Kind: TargetCreatures, ReachFt: 7}, false},
		"more for a slot":   {spellTargetOverride{Kind: TargetCreatures, ReachFt: 30, PerSlotLevel: 1}, false},
		"closeness":         {spellTargetOverride{Kind: TargetCreatures, ReachFt: 30, WithinFt: 5, WithinOf: WithinEach}, false},
		"a count and reach": {spellTargetOverride{Kind: TargetCreatures, Count: 3, ReachFt: 30}, false},
	} {
		if msg := checkSpellTarget(tc.in); (msg == "") != tc.good {
			t.Errorf("%s: %q", name, msg)
		}
	}
}

func TestThePickedEffectGivesTheConditionAndItsAudience(t *testing.T) {
	t.Parallel()
	content := loadForTest(t)
	def, ok := content.CombatSpellEffect("spell:blindness-deafness")
	if !ok {
		t.Fatal("Blindness/Deafness has no effect")
	}
	for key, visibility := range map[string]string{"condition:blinded": EffectVisibilityPublic, "condition:deafened": EffectVisibilityOwner} {
		got := content.PickedEffect(def, key)
		if !slices.Equal(got.Conditions, []string{key}) || got.Visibility != visibility {
			t.Errorf("%s: conditions %v, visibility %q", key, got.Conditions, got.Visibility)
		}
	}
	if content.PickedEffect(def, "condition:prone") != def || len(def.Conditions) != 0 {
		t.Error("another condition changed the effect, or the catalog's was written")
	}
}

func TestATableSpellCannotLimitARollBonusToSaveAbilities(t *testing.T) {
	t.Parallel()
	m := EffectModifier{Kind: ModifierRollBonus, Value: 2, AppliesTo: []string{RollAppliesSave}, SaveAbilities: []string{"dex"}}
	if spellModifierRefusal(m, false) == nil {
		t.Error("a table spell's save_abilities was accepted")
	}
}
