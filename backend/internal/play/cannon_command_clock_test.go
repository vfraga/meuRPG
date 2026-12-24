package play

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The clock of a cast made on a combatant's turn keeps the creature its owner's bonus action commands in that turn.
func TestCannonCommandedStaysInTheTurnOfACastsClock(t *testing.T) {
	t.Parallel()
	enc := playdb.Encounter{Status: statusActive, Round: 1}
	cs := []playdb.Combatant{
		{ID: "owner", Kind: kindPlayer, CharacterID: "pc", TurnState: turnIdle},
		{ID: "cannon", Kind: kindCreature, CharacterID: "pc", ActsOnOwnerBonus: true, TurnState: turnIdle},
		{ID: "other", Kind: kindPlayer, CharacterID: "other", TurnState: turnActing},
	}
	clock := landClockOf(enc, cs, 2, "owner")
	want := map[string]string{"owner": turnActing, "cannon": turnCommanded, "other": turnIdle}
	for _, c := range clock.cs {
		if c.TurnState != want[c.ID] {
			t.Errorf("%s: turn state %q, want %q", c.ID, c.TurnState, want[c.ID])
		}
	}
	if clock.enc.Round != 2 || cs[1].TurnState != turnIdle {
		t.Errorf("round %d, the caller's row %q; want 2 and the rows untouched", clock.enc.Round, cs[1].TurnState)
	}
}
