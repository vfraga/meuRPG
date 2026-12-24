package combat

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

func TestFinalArmorClassNeverGoesUnderTheFloor(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		floor int
		parts []int
		want  int
	}{
		{"no floor", 0, []int{12, 5}, 17},
		{"the parts count inside the floor", 16, []int{12, 2}, 16},
		{"a sum above the floor stays", 16, []int{15, 2}, 17},
	} {
		if got := FinalArmorClass(tc.floor, tc.parts...); got != tc.want {
			t.Errorf("%s: FinalArmorClass(%d, %v) = %d, want %d", tc.name, tc.floor, tc.parts, got, tc.want)
		}
	}
}

func TestMinArmorClassIsTheHighestFloor(t *testing.T) {
	t.Parallel()
	mods := []rules.EffectModifier{{Kind: rules.ModifierMinAC, Value: 16}, {Kind: rules.ModifierACBonus, Value: 30}, {Kind: rules.ModifierMinAC, Value: 14}}
	if got := MinArmorClass(mods); got != 16 {
		t.Errorf("MinArmorClass() = %d, want 16", got)
	}
}
