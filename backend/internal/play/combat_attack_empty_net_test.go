package play

import (
	"testing"

	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The Net is a weapon with no damage (SRD 5.1): its hit is a hit with none, as a stat block's, unless the attacker has
// something to add to it (#1034). These tests need the database (MEURPG_TEST_DATABASE_URL).

const netKey = "equipment:net"

// netFight is the fight of a table whose fighters hold a Net: Pensantus has the table's extra damage, Toren has none.
func netFight(t *testing.T, onTurn string) (*giantTable, *playv1.Encounter) {
	t.Helper()
	g := newGiantTable(t, rules.ExtraDamageAnyTarget)
	e := g.passTo(t, g.castersFight(t, 1), onTurn)
	return g, e
}

// readersOfBrisa are the master, the target's player and another player: Brisa is the target of every Net here.
func (a *armed) readersOfBrisa(another *user) map[string]*user {
	return map[string]*user{"the master": a.master, "Brisa's player": a.bia, "another player": another}
}

// wantDamageStatus checks what the only attack's line says of its damage to every reader.
func (a *armed) wantDamageStatus(t *testing.T, e *playv1.Encounter, when string, want playv1.PendingDamageStatus, readers map[string]*user) {
	t.Helper()
	for who, u := range readers {
		var got []playv1.PendingDamageStatus
		for _, entry := range a.logEntries(t, u, e) {
			if entry.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK && entry.GetDamage() != nil {
				got = append(got, entry.GetDamage().GetStatus())
			}
		}
		if len(got) != 1 || got[0] != want {
			t.Errorf("%s, %s reads the damage %v, want %v", when, who, got, want)
		}
	}
}

// throwNet throws the Net at Brisa and wants a hit, with or without a damage to roll.
func (a *armed) throwNet(t *testing.T, u *user, e *playv1.Encounter, who string, waits bool) *playv1.PendingDamage {
	t.Helper()
	res := a.mustAttack(t, u, e, who, netKey, "Brisa", twoD20(19))
	wantHit(t, "the Net", res, hit)
	if p := res.GetPendingDamage(); (p != nil) != waits {
		t.Fatalf("the Net's damage to roll = %v, want one: %v", p, waits)
	}
	return res.GetPendingDamage()
}

func TestNet_WithNothingToAddIsAPlainHitAndHoldsNoTurn(t *testing.T) {
	t.Parallel()
	g, e := netFight(t, "Toren")
	g.throwNet(t, g.caio, e, "Toren", false)
	g.wantEmptyHit(t, e, "Toren", pendingApplied)
	g.showCombat(t)
	readers := g.readersOfBrisa(g.ana)
	g.wantPlainHit(t, e, "after the hit", readers)
	e = g.mustEndTurn(t, g.caio, e)
	g.wantPlainHit(t, e, "after the turn", readers)
}

func TestNet_OfAnNPCWithAFullSheet(t *testing.T) {
	t.Parallel()
	g := newGiantTable(t, rules.ExtraDamageAnyTarget)
	npc := g.master.fullNPC(t, g.campaignID, "Capanga", "race:human", "class:fighter", 3, abilities(14, 12, 14, 10, 10), []string{netKey})
	e := g.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: npc.GetId()}}, npcRolls: []int{20}, reveal: []string{"Capanga"},
		players: map[string]int32{"Pensantus": 10, "Toren": 9, "Brisa": 8},
		at:      map[string][2]int32{"Capanga": {5, 5}, "Brisa": {5, 6}, "Pensantus": {9, 9}, "Toren": {1, 1}},
	})
	g.throwNet(t, g.master, e, "Capanga", false)
	g.wantEmptyHit(t, e, "Capanga", pendingApplied)
	g.showCombat(t)
	readers := g.readersOfBrisa(g.ana)
	g.wantPlainHit(t, e, "after the hit", readers)
	e = g.mustEndTurn(t, g.master, e)
	g.wantPlainHit(t, e, "after the turn", readers)
}

func TestNet_WithAnExtraWaitsForItAndClosesWithItsDamage(t *testing.T) {
	t.Parallel()
	g, e := netFight(t, "Pensantus")
	p := g.throwNet(t, g.ana, e, "Pensantus", true)
	key := giantFeatureKey(t, g)
	if extra := partOf(p.GetParts(), key); extra == nil || !extra.GetAvailable() {
		t.Fatalf("the Net's parts = %v, want the extra to choose", p.GetParts())
	}
	readers := g.readersOfBrisa(g.caio)
	g.wantDamageStatus(t, e, "after the hit", playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL, readers)
	if _, err := g.endTurn(t, g.ana, e, false); err == nil {
		t.Fatal("the turn ended with the extra not rolled")
	}
	g.mustDamage(t, g.ana, e, p.GetId(), marking(key))
	applied, err := g.settle(t, g.master, e, p.GetId(), true)
	if err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
	if applied.GetAmount() != 3 {
		t.Errorf("the damage = %d, want the extra's 3", applied.GetAmount())
	}
	g.wantDamageStatus(t, e, "after the damage", playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED, readers)
	g.mustEndTurn(t, g.ana, e)
}

// An extra that is listed off is nothing to add: the second Net of the turn has none.
func TestNet_WithAnExtraThatDoesNotHoldIsAPlainHit(t *testing.T) {
	t.Parallel()
	g, e := netFight(t, "Pensantus")
	p := g.throwNet(t, g.ana, e, "Pensantus", true)
	g.mustDamage(t, g.ana, e, p.GetId(), marking(giantFeatureKey(t, g)))
	if _, err := g.settle(t, g.master, e, p.GetId(), true); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
	g.throwNet(t, g.ana, e, "Pensantus", false) // Extra Attack
	g.mustEndTurn(t, g.ana, e)
}

func TestUndoNet(t *testing.T) {
	t.Parallel()
	t.Run("with nothing to add", func(t *testing.T) {
		t.Parallel()
		g, e := netFight(t, "Toren")
		w := newUndoWatch(t, g.armed)
		w.run(t, "a Net's hit", nil, func() { g.throwNet(t, g.caio, e, "Toren", false) })
	})
	t.Run("with an extra", func(t *testing.T) {
		t.Parallel()
		g, e := netFight(t, "Pensantus")
		w := newUndoWatch(t, g.armed)
		var p *playv1.PendingDamage
		w.run(t, "a Net's hit that waits", nil, func() { p = g.throwNet(t, g.ana, e, "Pensantus", true) })
		p = g.throwNet(t, g.ana, e, "Pensantus", true)
		w.run(t, "the extra's roll", nil, func() { g.mustDamage(t, g.ana, e, p.GetId(), marking(giantFeatureKey(t, g))) })
		if again := g.mustOptions(t, g.ana, g.get(t, g.ana), "Pensantus").GetPendingDamages(); len(again) != 1 || !proto.Equal(again[0], p) {
			t.Errorf("after the undo Pensantus's player reads %v, want the damage to roll %v", again, p)
		}
	})
}
