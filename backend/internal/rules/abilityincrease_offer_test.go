package rules

import (
	"errors"
	"testing"
)

// The level-up says why an ability with a negative manual bonus takes no increase, in the
// offer and in its refusal (#1704).

func TestALevelUpOfferNamesTheAbilitiesThatTakeNoIncrease(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	before := torenLevelUp()
	before.ExtraAbilityBonuses = map[Ability]int{INT: -2, STR: 1}
	before.Classes[0].Level = 3
	o, err := LevelUpOptions(before, before.Classes[0].Class, c)
	if err != nil {
		t.Fatal(err)
	}
	want := []BlockedAbility{{Ability: INT, ReasonPT: negativeBonusPT}}
	if len(o.BlockedAbilities) != 1 || o.BlockedAbilities[0] != want[0] {
		t.Errorf("blocked = %v, want %v", o.BlockedAbilities, want)
	}
}

func TestARefusedIncreaseOnANegativeBonusHasItsOwnCode(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	before := torenLevelUp()
	before.ExtraAbilityBonuses = map[Ability]int{INT: -2}
	after := before.clone()
	after.Classes[0].Level++
	after.ExtraAbilityBonuses[INT] = 0
	le, ok := errors.AsType[*LevelUpError](CheckLevelUp(before, after, c))
	if !ok || le.Code != LevelUpCodeNegativeBonus {
		t.Errorf("error = %+v, want code %q", le, LevelUpCodeNegativeBonus)
	}
}
