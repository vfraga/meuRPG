package critdice

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
)

// A weapon keeps its melee or ranged class when it is thrown (SRD 5.1): a critical hit with a javelin or
// a handaxe, thrown or swung, gets the Savage Attacks die and Brutal Critical's; a dart (a ranged weapon
// with the thrown property) and a longbow get none.
func TestTheExtraCriticalDiceFollowTheWeaponClass(t *testing.T) {
	t.Parallel()
	sheet := link.Sheet{SavageAttacks: true, BrutalCriticalDice: 1}
	for _, c := range []struct {
		name   string
		attack link.Attack
		want   int
	}{
		{"a javelin", link.Attack{Weapon: true, Melee: true, Ability: "str", RangeFt: 30, LongRangeFt: 120, DiceCount: 1, DiceSides: 6}, 1},
		{"a handaxe", link.Attack{Weapon: true, Melee: true, Ability: "str", RangeFt: 20, LongRangeFt: 60, DiceCount: 1, DiceSides: 6}, 1},
		{"a longsword swung", link.Attack{Weapon: true, Melee: true, Ability: "str", RangeFt: 5, DiceCount: 1, DiceSides: 8}, 1},
		{"a dart", link.Attack{Weapon: true, Ability: "dex", Finesse: true, RangeFt: 20, LongRangeFt: 60, DiceCount: 1, DiceSides: 4}, 0},
		{"a longbow", link.Attack{Weapon: true, Ability: "dex", RangeFt: 150, LongRangeFt: 600, DiceCount: 1, DiceSides: 8}, 0},
	} {
		if s, b := SavageDice(kindPlayer, c.attack, sheet, true), BrutalDice(kindPlayer, c.attack, sheet, true); s != c.want || b != c.want {
			t.Errorf("%s = Savage Attacks %d, Brutal Critical %d; want %d each", c.name, s, b, c.want)
		}
	}
}
