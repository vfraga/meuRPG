package characters

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The distance typed on a basic sheet decides what an attack the stat block also has is; the block
// fills in only what the sheet does not say.
func TestTheTypedDistanceDecidesForAnAttackOfTheStatBlock(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, monster, attack    string
		typed                    int32
		melee                    bool
		reachFt, rangeFt, longFt int
	}{
		{"a melee one typed at 45 m, with no throw, is ranged", "monster:goblin", "Cimitarra", 150, false, 0, 150, 0},
		{"a ranged one left empty is melee, without the block's long range", "monster:goblin", "Arco curto", 0, true, 0, 0, 0},
		{"a ranged one typed keeps the block's long range", "monster:goblin", "Arco curto", 80, false, 0, 80, 320},
		{"a thrown one typed over 10 ft is melee and thrown", "monster:mage", "Adaga", 20, true, 0, 20, 60},
		{"a thrown one typed at 5 ft stays melee and thrown", "monster:mage", "Adaga", 5, true, 0, 5, 60},
		{"a melee one typed at 10 ft reaches 10 ft", "monster:goblin", "Cimitarra", 10, true, 10, 10, 0},
		{"a thrown one typed at 10 ft reaches 10 ft", "monster:mage", "Adaga", 10, true, 10, 10, 60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			content := loadRules(t)
			d := basicDerived(content, &charactersv1.BasicSheet{MonsterKey: tc.monster, Attacks: []*charactersv1.BasicAttack{{
				Name: tc.attack, DamageDiceCount: 1, DamageDiceSides: 6, DamageType: charactersv1.DamageType_DAMAGE_TYPE_PIERCING, RangeFt: tc.typed,
			}}})
			creature, ok := content.MonsterDerived(tc.monster)
			if _, named := creatureAttackNamed(creature, tc.attack); !ok || !named {
				t.Fatalf("%s has no attack %q, so the case proves nothing: %v", tc.monster, tc.attack, creature.Attacks)
			}
			a := attackNamed(t, d.Attacks, tc.attack)
			if a.Melee != tc.melee || a.ReachFt != tc.reachFt || a.RangeFt != tc.rangeFt || a.LongRangeFt != tc.longFt {
				t.Errorf("melee %v, reach %d, range %d/%d, want %v, %d, %d/%d",
					a.Melee, a.ReachFt, a.RangeFt, a.LongRangeFt, tc.melee, tc.reachFt, tc.rangeFt, tc.longFt)
			}
		})
	}
}

func attackNamed(t *testing.T, attacks []rules.Attack, name string) rules.Attack {
	t.Helper()
	for _, a := range attacks {
		if a.NamePT == name {
			return a
		}
	}
	t.Fatalf("no attack %q in %v", name, attacks)
	return rules.Attack{}
}
