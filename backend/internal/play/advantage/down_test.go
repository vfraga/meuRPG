package advantage

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

func TestDownMakesTheCreatureUnconsciousAndLeavesItsConditionsAlone(t *testing.T) {
	t.Parallel()
	all := [2]string{"condition:prone"}
	cr := combat.Creature{Conditions: all[:1]}
	got := Down(cr, true)
	if !slices.Equal(got.Conditions, []string{"condition:prone", "condition:unconscious"}) || !combat.AutoFailsSave(got, "dex") {
		t.Errorf("a creature down reads %v", got.Conditions)
	}
	if len(cr.Conditions) != 1 || all[1] != "" {
		t.Errorf("the stored conditions changed: %v", all)
	}
	if up := Down(cr, false); combat.AutoFailsSave(up, "dex") {
		t.Errorf("a creature that is up reads %v", up.Conditions)
	}
}
