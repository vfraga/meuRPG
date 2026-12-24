package play

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// An effect anchored on the turn of a character that came into a running fight and has no initiative (#1625): that turn
// is not coming, so the effect ends at the latest as the round after its own starts.
func TestLateJoinAnEffectAnchoredOnAWaitingRowDoesNotLastForever(t *testing.T) {
	t.Parallel()
	rolled := int32(12)
	cs := []playdb.Combatant{{ID: "toren", Initiative: &rolled}, {ID: "brisa"}}
	for _, phase := range []string{phaseStartKey, phaseEndKey} {
		rows := []playdb.CombatantState{{ID: "fx", EndsRound: new(int32(2)), EndsCombatantID: new("brisa"), EndsPhase: &phase}}
		if got := effectsEndingAtStart(cs, rows, []string{"toren"}, 2); len(got) != 0 {
			t.Errorf("%s: ends in its own round: %v", phase, got)
		}
		if got := effectsEndingAtStart(cs, rows, []string{"toren"}, 3); len(got) != 1 {
			t.Errorf("%s: in the next round = %v, want it ended", phase, got)
		}
	}
	// Once it has rolled, an effect to the end of its turn waits for that turn.
	cs[1].Initiative = &rolled
	rows := []playdb.CombatantState{{ID: "fx", EndsRound: new(int32(2)), EndsCombatantID: new("brisa"), EndsPhase: new(phaseEndKey)}}
	if got := effectsEndingAtStart(cs, rows, []string{"toren"}, 3); len(got) != 0 {
		t.Errorf("rolled: ended before its turn: %v", got)
	}
}
