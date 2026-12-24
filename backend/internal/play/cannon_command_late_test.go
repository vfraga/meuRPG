package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A creature commanded with its owner's bonus action comes into a running fight with its owner (#874, #1625): it has
// no initiative to wait for and no first turn of its own, before and after its owner rolls.
func TestCannonCommandLateJoinWaitsForNoRollAndHasNoFirstTurn(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.summonBefore(t)
	e := f.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: f.goblin.GetId()}}, npcRolls: []int{2},
		players: map[string]int32{"Toren": 18},
	})
	f.mustJoinLate(t, e, f.gaia)
	f.wantScreenWaiting(t, "before the owner's roll", cannonOwner)
	f.lateRoll(t, f.ana, cannonOwner, 3)
	f.wantScreenWaiting(t, "after the owner's roll")
	for who, u := range map[string]*user{"the master": f.master, "the owner": f.ana} {
		got := f.get(t, u)
		if ft := byLabel(t, got, cannonOwner).GetFirstTurn(); ft == playv1.FirstTurn_FIRST_TURN_UNSPECIFIED {
			t.Errorf("%s reads no first turn for the owner", who)
		}
		if ft := byLabel(t, got, "Canhão").GetFirstTurn(); ft != playv1.FirstTurn_FIRST_TURN_UNSPECIFIED {
			t.Errorf("%s reads a first turn of the creature: %v", who, ft)
		}
	}
}
