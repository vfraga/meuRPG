package combat

import "github.com/PuraFome/meuRPG/backend/internal/rules"

// FinalArmorClass is the armor class an attack is compared with and a screen shows: the parts
// added up (sheet or beast form, Escudo, the effects, cover), never under floor (Barkskin, SRD
// 5.1; 0 for none). The floor is applied last, to the sum: nothing adds on top of it. A caller
// that may add to the armor class later (Escudo, Parry) keeps the sum without the floor.
func FinalArmorClass(floor int, parts ...int) int {
	sum := 0
	for _, p := range parts {
		sum += p
	}
	return max(sum, floor)
}

// ShownCover is the cover bonus told beside the armor class ac, whose parts add up to sum: none
// when the floor decides the number, since the cover is inside it then.
func ShownCover(sum, ac, bonus int) int {
	if ac > sum {
		return 0
	}
	return bonus
}

// MinArmorClass is the floor the modifiers put under the armor class, 0 for none: the highest
// one, since two castings of the same spell do not combine (SRD 5.1, "Combining Magical
// Effects").
func MinArmorClass(modifiers []rules.EffectModifier) int {
	n := 0
	for _, m := range modifiers {
		if m.Kind == rules.ModifierMinAC {
			n = max(n, m.Value)
		}
	}
	return n
}
