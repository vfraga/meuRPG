package characters

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The Green Hag casts at will alone: no slot and no use a day, so it has no reaction casting, and still its bonus.
func TestAnAtWillOnlyInnateCasterHasASpellAttackBonus(t *testing.T) {
	t.Parallel()
	srd, err := rules.LoadSRD()
	if err != nil {
		t.Fatalf("LoadSRD: %v", err)
	}
	got := creatureReactionStats(srd, "monster:green-hag")
	if got.SpellAttackBonus == nil || *got.SpellAttackBonus != 4 {
		t.Errorf("green hag SpellAttackBonus = %v, want 4", deref(got.SpellAttackBonus))
	}
}

// A full sheet shows one bonus: the first casting class's, else that of a granted spell with an ability, else none.
func TestTheSpellAttackBonusOfAFullSheet(t *testing.T) {
	t.Parallel()
	pending := rules.GrantedSpell{AbilityPending: true}
	granted := rules.GrantedSpell{Ability: rules.CHA, AttackBonus: 5}
	for name, tt := range map[string]struct {
		d    rules.Derived
		want int32 // 0: unset
	}{
		"multiclass, the first class's": {d: rules.Derived{
			Spellcasting:  []rules.Spellcasting{{Class: "class:cleric", AttackBonus: 6}, {Class: "class:wizard", AttackBonus: 4}},
			GrantedSpells: []rules.GrantedSpell{granted},
		}, want: 6},
		"granted spells alone":      {d: rules.Derived{GrantedSpells: []rules.GrantedSpell{granted}}, want: 5},
		"the ability not chosen":    {d: rules.Derived{GrantedSpells: []rules.GrantedSpell{pending}}},
		"the first ability pending": {d: rules.Derived{GrantedSpells: []rules.GrantedSpell{pending, granted}}, want: 5},
		"casts nothing":             {},
	} {
		got := fullReactionStats(tt.d, &charactersv1.FullSheet{}).SpellAttackBonus
		switch {
		case tt.want == 0 && got != nil:
			t.Errorf("%s: SpellAttackBonus = %d, want unset", name, *got)
		case tt.want != 0 && (got == nil || *got != tt.want):
			t.Errorf("%s: SpellAttackBonus = %v, want %d", name, got, tt.want)
		}
	}
}

func deref(n *int32) any {
	if n == nil {
		return "unset"
	}
	return *n
}
