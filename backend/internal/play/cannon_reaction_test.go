package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// A creature its owner's bonus action commands has no reaction (#874), by any road.

func TestCannonHasNoReaction(t *testing.T) {
	t.Parallel()
	s := &Service{}
	c := &combatTx{enc: playdb.Encounter{Status: statusActive}}
	for _, state := range []string{turnIdle, turnCommanded} {
		who := playdb.Combatant{Kind: kindCreature, ActsOnOwnerBonus: true, TurnState: state}
		for name, err := range map[string]error{
			"a reaction":           s.mustReactNow(t.Context(), c, who, false),
			"a reaction offered":   s.mustReactNow(t.Context(), c, who, true),
			"a reaction on a turn": s.mustReactNowOrOnTurn(t.Context(), c, who),
		} {
			wantBlockedBy(t, name+" while "+state, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_CREATURE_CANNOT_ATTACK)
		}
	}
}

func TestCannonMakesNoReactionAttack(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.fightWithCannon(t)
	f.turnOf(t, "Goblin")
	for who, u := range map[string]*user{"master": f.master, "owner": f.ana} {
		_, err := f.attack(t, u, f.get(t, f.master), "Canhão", "attack:slam", "Goblin", func(r *playv1.RollAttackRequest) {
			inAppRoll(r)
			r.AsReaction = true
		})
		if connect.CodeOf(err) != connect.CodeFailedPrecondition {
			t.Fatalf("RollAttack(as_reaction) by the %s error = %v, want it refused", who, err)
		}
		wantBlockedBy(t, "RollAttack(as_reaction) by the "+who, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_CREATURE_CANNOT_ATTACK)
	}
	if f.cannonOf(t, f.master).GetReactionUsed() {
		t.Error("the cannon's reaction is used, want it untouched")
	}
}
