package leaktest

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The name of an SRD spell on a pending damage is the master's: Ana's wizard casts Fireball at the goblin, and she,
// whose damage it is, reads no name in any answer. Caio, another player, reads no damage of hers at all.
func TestAnSRDSpellsNameOnAPendingDamageReachesTheMasterAlone(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%v", r)
		}
	}()
	z := newZoneTableAs(t, nil, anaHero{class: "class:wizard", level: 5, spells: []string{"spell:fireball"}, known: []string{"spell:fireball"}})
	ctx := t.Context()
	z.untilTurn(z.wizardC)
	cast := z.cast(z.ana, z.wizardC, "spell:fireball", 3, foeCol, foeRow)

	noName := func(step string, rows []*playv1.PendingDamage) {
		t.Helper()
		if len(rows) == 0 {
			t.Fatalf("%s: Ana reads no damage, so the scan proves nothing", step)
		}
		for _, p := range rows {
			if got := p.GetActionNamePt(); got != "" {
				t.Errorf("%s: Ana reads the name %q", step, got)
			}
		}
	}
	noName("the cast's answer", cast.GetCast().GetPendingDamages())
	open := z.openDamages(z.ana)
	noName("her turn options", open)

	master := z.openDamages(z.master)
	if len(master) == 0 || master[0].GetActionNamePt() != "Bola de Fogo" {
		t.Errorf("the master reads %v, want the damage named Bola de Fogo", master)
	}
	others := must(z.caio.combat.GetTurnOptions(ctx, rq(&playv1.GetTurnOptionsRequest{
		CampaignId: z.campaign, EncounterId: z.enc.GetId(), CombatantId: z.warlockC,
	}))).GetPendingDamages()
	if len(others) != 0 {
		t.Errorf("Caio reads the damages %v, want none", others)
	}

	rolled := must(z.ana.combat.RollDamage(ctx, rq(&playv1.RollDamageRequest{
		CampaignId: z.campaign, EncounterId: z.enc.GetId(), PendingDamageId: open[0].GetId(), IdempotencyKey: newKey(),
		Roll: &playv1.RollDamageRequest_RollInApp{RollInApp: true},
	})))
	noName("the roll's answer", append(rolled.GetCastPendingDamages(), rolled.GetPendingDamage()))
}
