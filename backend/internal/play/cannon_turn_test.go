package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The turn of a creature that acts with its owner's bonus action: it holds none, and the order never stops on it.

func TestCannonTurnPassesFromItsOwnerToTheNextAndNeverStopsOnIt(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.fightWithCannon(t)
	id := f.cannonOf(t, f.master).GetId()
	for who, u := range map[string]*user{"master": f.master, "owner": f.ana} {
		wantCode(t, "EndTurn on the cannon by the "+who, f.endCannonPart(t, u), connect.CodeAborted)
	}
	if got := f.turnStateOf(t, id); got != turnCommanded {
		t.Errorf("turn state after the refused ends = %q, want %q", got, turnCommanded)
	}

	var seen, states []string
	for range 4 {
		e := f.get(t, f.master)
		u := f.master
		if current(e) == cannonOwner {
			u = f.ana
		}
		e = f.mustEndTurn(t, u, e)
		now := f.get(t, f.master)
		seen = append(seen, current(now))
		states = append(states, f.turnStateOf(t, id))
		if byLabel(t, e, "Canhão").GetTurnPartEnded() {
			t.Errorf("turn_part_ended of the cannon = true on %q's turn", current(now))
		}
	}
	if want := []string{"Sálvia", "Toren", "Goblin", cannonOwner}; !slices.Equal(seen, want) {
		t.Errorf("turns = %v, want %v", seen, want)
	}
	if want := []string{turnIdle, turnIdle, turnIdle, turnCommanded}; !slices.Equal(states, want) {
		t.Errorf("the cannon's turn states = %v, want %v", states, want)
	}
}

// An owner alone with the creature is no joint turn.
func TestCannonOwnerAloneIsNoJointTurn(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.fightWithCannon(t)
	for who, u := range map[string]*user{"master": f.master, "owner": f.ana, "other player": f.caio} {
		e := f.get(t, u)
		if got := group(e); got != cannonOwner {
			t.Errorf("%s: group = %q, want %s alone", who, got, cannonOwner)
		}
		for _, c := range e.GetCombatants() {
			if c.GetTurnPartEnded() {
				t.Errorf("%s: %s has turn_part_ended, want false for all", who, c.GetLabel())
			}
		}
	}
}

// In a real joint turn the creature follows its owner's part: ended when the owner's part ends, idle when the turn passes.
func TestCannonFollowsItsOwnersPartInAJointTurn(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.summonBefore(t)
	p := f.cannonPlan(false)
	p.setup, p.players = true, map[string]int32{cannonOwner: 15, "Toren": 15, "Sálvia": 10}
	e := f.start(t, p)
	f.orderTie(t, e, cannonOwner, "Toren")
	e = f.begin(t, e)
	cannon := f.cannonOf(t, f.master).GetId()
	if got := group(e); got != cannonOwner+",Toren" {
		t.Fatalf("group = %q, want %s,Toren (the cannon is not a member)", got, cannonOwner)
	}
	if got := f.turnStateOf(t, cannon); got != turnCommanded {
		t.Errorf("turn state while the owner's part runs = %q, want %q", got, turnCommanded)
	}

	e = f.mustEndPart(t, f.ana, e, cannonOwner)
	if got := f.turnStateOf(t, cannon); got != turnEnded {
		t.Errorf("turn state after the owner's part = %q, want %q", got, turnEnded)
	}
	if !byLabel(t, e, "Canhão").GetTurnPartEnded() || group(e) != cannonOwner+",Toren" {
		t.Errorf("cannon turn_part_ended = %v, group %q; want true and the joint turn still on", byLabel(t, e, "Canhão").GetTurnPartEnded(), group(e))
	}

	e = f.mustEndPart(t, f.caio, e, "Toren")
	if current(e) != "Sálvia" || f.turnStateOf(t, cannon) != turnIdle {
		t.Errorf("after both parts: current %q, turn state %q; want Sálvia and %q", current(e), f.turnStateOf(t, cannon), turnIdle)
	}
}

// A revision that does not know the state "commanded" reads it, after a roll back, as neither idle nor acting: a part that
// ended. The new readers treat it as acting, holding no turn.
func TestCannonCommandedStateToTheTurnHelpers(t *testing.T) {
	t.Parallel()
	enc := playdb.Encounter{Status: statusActive}
	cannon := playdb.Combatant{ID: "cannon", TurnState: turnCommanded}
	cs := []playdb.Combatant{{ID: "owner", TurnState: turnEnded}, cannon}

	for name, got := range map[string]bool{
		"an old revision: acting":    cannon.TurnState == turnActing,
		"an old revision: idle":      cannon.TurnState == turnIdle,
		"holds the turn from others": len(othersActing(cs, "owner")) > 0,
		"is the first acting":        func() bool { _, ok := firstActing(cs); return ok }(),
	} {
		if got {
			t.Errorf("%s = true, want false", name)
		}
	}
	for name, got := range map[string]bool{
		"inTurn":  inTurn(enc, cannon),
		"actsNow": actsNow(enc, cannon),
	} {
		if !got {
			t.Errorf("%s of a commanded creature = false, want true", name)
		}
	}
	if got := turnMembers(cs); len(got) != 2 {
		t.Errorf("turnMembers = %v, want both", got)
	}
}
