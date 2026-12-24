package traprolls

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

func TestOnlyTheFirstAttackAtACreatureTakesItsSpentAdvantage(t *testing.T) {
	t.Parallel()
	if got := AfterFirst(combat.Creature{}); got != nil {
		t.Errorf("AfterFirst of a plain creature = %+v, want nil", got)
	}
	got := AfterFirst(combat.Creature{AttackedAdvantage: "spell:guiding-bolt"})
	if got == nil || got.Mode != combat.ModeNormal || len(got.Sources) != 0 {
		t.Errorf("AfterFirst = %+v, want a normal roll with no sources", got)
	}
}
