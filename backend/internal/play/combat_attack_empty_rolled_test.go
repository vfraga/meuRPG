package play

import (
	"testing"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// Whether a hit had something to roll is settled at the hit: a Net's damage rolled with its extra left out is a rolled 0,
// read and settled as any other (#1034). These tests need the database (MEURPG_TEST_DATABASE_URL), but for the first.

const (
	stillToRoll = playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL
	rolledNet   = playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED
	appliedNet  = playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED
)

func TestEmptyHit_ARolledDamageIsNone(t *testing.T) {
	t.Parallel()
	hit := playdb.PendingDamage{ID: "p", Parts: mustJSON([]partRecord{{Key: netKey, Available: true}})}
	if !emptyHit(hit) {
		t.Error("a hit with nothing to roll is not an empty hit")
	}
	zero := int32(0)
	hit.Amount = &zero
	if emptyHit(hit) {
		t.Error("a damage rolled to 0 is an empty hit")
	}
}

// netRolledToZero is Pensantus's Net on Brisa rolled with the extra left out: the answer has the 0, waiting for the master.
func netRolledToZero(t *testing.T) (*giantTable, *playv1.Encounter, string) {
	t.Helper()
	g, e := netFight(t, "Pensantus")
	p := g.throwNet(t, g.ana, e, "Pensantus", true)
	g.wantZero(t, g.mustDamage(t, g.ana, e, p.GetId(), marking()), rolledNet)
	return g, e, p.GetId()
}

// wantZero fails unless the roll's answer has a damage of 0 in this status.
func (g *giantTable) wantZero(t *testing.T, res *playv1.RollDamageResponse, want playv1.PendingDamageStatus) {
	t.Helper()
	if p := res.GetPendingDamage(); p == nil || p.GetAmount() != 0 || p.GetStatus() != want {
		t.Errorf("the answer's damage = %v, want a 0 in %v", p, want)
	}
}

// masterReadsOpen is how many damages of Pensantus's the master may settle.
func (g *giantTable) masterReadsOpen(t *testing.T) int {
	t.Helper()
	return len(g.mustOptions(t, g.master, g.get(t, g.master), "Pensantus").GetPendingDamages())
}

func TestNet_WithTheExtraLeftOutWaitsForTheMaster(t *testing.T) {
	t.Parallel()
	for name, apply := range map[string]bool{"applied": true, "discarded": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g, e, id := netRolledToZero(t)
			readers := g.readersOfBrisa(g.caio)
			g.wantDamageStatus(t, e, "after the roll", rolledNet, readers)
			if n := g.masterReadsOpen(t); n != 1 {
				t.Errorf("the master reads %d damages to settle, want 1", n)
			}
			want := playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_DISCARDED
			if apply {
				want = appliedNet
			}
			if p, err := g.settle(t, g.master, e, id, apply); err != nil || p.GetStatus() != want {
				t.Fatalf("the master's answer = %v, %v, want %v", p, err, want)
			}
			g.wantDamageStatus(t, e, "once settled", want, readers)
			g.mustEndTurn(t, g.ana, e)
		})
	}
}

func TestNet_WithTheExtraLeftOutOnAnNPC(t *testing.T) {
	t.Parallel()
	g, e := netFight(t, "Pensantus")
	res := g.mustAttack(t, g.ana, e, "Pensantus", netKey, "Capitão Goblin", twoD20(19))
	g.wantZero(t, g.mustDamage(t, g.ana, e, res.GetPendingDamage().GetId(), marking()), appliedNet)
	g.wantDamageStatus(t, e, "after the roll", appliedNet, g.readersOfBrisa(g.caio))
	g.mustEndTurn(t, g.ana, e)
}

// The extra of two hits that wait is spent by the first roll: the second has none left to add.
func TestNet_WithTheExtraGoneByTheRoll(t *testing.T) {
	t.Parallel()
	g, e := netFight(t, "Pensantus")
	first, second := g.throwNet(t, g.ana, e, "Pensantus", true), g.throwNet(t, g.ana, e, "Pensantus", true)
	g.mustDamage(t, g.ana, e, first.GetId(), marking(giantFeatureKey(t, g)))
	g.wantZero(t, g.mustDamage(t, g.ana, e, second.GetId(), marking()), rolledNet)
	if n := g.masterReadsOpen(t); n != 2 {
		t.Errorf("the master reads %d damages to settle, want 2", n)
	}
}

func TestNet_TheRolledZeroHoldsTheTurnAndEndsWithIt(t *testing.T) {
	t.Parallel()
	g, e, _ := netRolledToZero(t)
	_, err := g.endTurn(t, g.ana, e, false)
	wantBlockedBy(t, "EndTurn with the 0 to apply", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_PENDING_DAMAGE)
	if _, err := g.endTurn(t, g.master, e, true); err != nil {
		t.Fatalf("the master passes the turn over the 0: %v", err)
	}
	g.wantDamageStatus(t, e, "after the turn", playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_DISCARDED, g.readersOfBrisa(g.caio))
}

func TestNet_TheFightEndsWithTheRolledZero(t *testing.T) {
	t.Parallel()
	g, e, _ := netRolledToZero(t)
	g.endEncounter(t, e)
	g.wantDamageStatus(t, e, "after the fight", playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_DISCARDED, g.readersOfBrisa(g.caio))
}

func TestUndoNet_TheRollWithTheExtraLeftOut(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"Brisa", "Capitão Goblin"} {
		t.Run("on "+target, func(t *testing.T) {
			t.Parallel()
			g, e := netFight(t, "Pensantus")
			id := g.mustAttack(t, g.ana, e, "Pensantus", netKey, target, twoD20(19)).GetPendingDamage().GetId()
			newUndoWatch(t, g.armed).run(t, "the roll", nil, func() { g.mustDamage(t, g.ana, e, id, marking()) })
			g.wantDamageStatus(t, e, "after the undo", stillToRoll, g.readersOfBrisa(g.caio))
			p := g.mustDamage(t, g.ana, e, id, marking(giantFeatureKey(t, g))).GetPendingDamage()
			if p.GetAmount() != 3 {
				t.Errorf("the roll again = %v, want the extra's 3", p)
			}
		})
	}
}

// A table of physical dice has no die to type for it: the sum is 0.
func TestNet_WithTheExtraLeftOutAtATableOfPhysicalDice(t *testing.T) {
	t.Parallel()
	g, e := netFight(t, "Pensantus")
	p := g.throwNet(t, g.ana, e, "Pensantus", true)
	g.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
	typed := func(r *playv1.RollDamageRequest) {
		typedDamage(0)(r)
		r.ExtrasChosen = true
	}
	g.wantZero(t, g.mustDamage(t, g.ana, e, p.GetId(), typed), rolledNet)
}
