package play

import (
	"testing"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Mirror Image against what is not a plain attack of a hero on Pensantus: a stat block that casts
// it, a trap, a creature's attack that carries a rider, and the Dexterity the duplicates take.

// caveOfMirrorers is the cave with the casters and a creature of the key, "Vigia", beside Toren and
// Pensantus.
func caveOfMirrorers(t *testing.T, key string) (*cave, *playv1.Encounter) {
	t.Helper()
	c := newCaveFrom(t, mirrorHeroes(t))
	e := c.bestiaryFight(t, false, beast{"Vigia", key, 6, 8})
	return c, e
}

func TestAStatBlockNPCBearsMirrorImage(t *testing.T) {
	t.Parallel()
	c, e := caveOfMirrorers(t, "monster:archmage")
	e = c.passTo(t, e, "Vigia")
	c.mustCast(t, c.master, e, "Vigia", mirrorKey, slotOfLevel(2), nil, noCastRoll)
	e = c.passTo(t, e, "Toren")
	res := c.mustAttack(t, c.caio, e, "Toren", battleaxe, "Vigia", typedBoth(14, 15))
	wantStruck(t, "the attack on the NPC", res.GetRoll().GetDuplicateRoll(), true, true, 2)
	wantFace(t, "the attack on the NPC", res.GetRoll().GetDuplicateRoll(), 14, 6, true)
	if res.GetPendingDamage() != nil {
		t.Errorf("pending damage = %v, want none", res.GetPendingDamage())
	}
}

// A hit on a duplicate opens no damage, so no hit rider of the claws and no Escudo of the bearer.
func TestAnAttackOnADuplicateOpensNoRiderAndNoShield(t *testing.T) {
	t.Parallel()
	c, e := caveOfMirrorers(t, "monster:ghoul")
	e = c.passTo(t, e, "Pensantus")
	c.mirror(t, e)
	e = c.passTo(t, e, "Vigia")
	res := c.mustAttack(t, c.master, e, "Vigia", "basic:1", "Pensantus", typedBoth(14, 19))
	wantStruck(t, "the claws", res.GetRoll().GetDuplicateRoll(), true, true, 2)
	if res.GetPendingDamage() != nil {
		t.Errorf("pending damage = %v, want none", res.GetPendingDamage())
	}
	if riders := c.get(t, c.master).GetHitRiders(); len(riders) != 0 {
		t.Errorf("riders = %v, want none", riders)
	}
	if w := c.windowOf(t, c.ana, playv1.ReactionKind_REACTION_KIND_SHIELD); w != nil {
		t.Errorf("Pensantus is offered Escudo: %v", w)
	}
}

// A trap is not a creature that sees: its attack goes to Pensantus.
func TestATrapDoesNotMeetTheDuplicates(t *testing.T) {
	t.Parallel()
	c := newCaveFrom(t, mirrorHeroes(t))
	r := newTrapRigOn(t, c)
	darts := r.trap(t, "Dardos", 15, 12, func(s *mapsv1.TrapSpec) {
		s.Trigger = rulesv1.TrapTrigger_TRAP_TRIGGER_MANUAL
		s.Effect = &rulesv1.TrapEffect{
			Attack:  &rulesv1.TrapAttack{Bonus: 12, Count: 1, Damage: &rulesv1.TrapDamage{Dice: "1d6", DamageTypeKey: "damage-type:piercing"}},
			Targets: rulesv1.TrapTargets_TRAP_TARGETS_MANUAL,
		}
	})
	e := c.passTo(t, r.fight(t), "Pensantus")
	c.mirror(t, e)
	c.mustMirror(t)
	c.h.roller.queue(15, 3, heldSentinel)
	res, err := r.fireByHand(t, darts, r.id(t, "Pensantus"))
	if err != nil {
		t.Fatalf("FireTrap() error = %v", err)
	}
	c.wantOneFaceLeft(t)
	caught := res.GetFiring().GetCaught()
	if len(caught) != 1 || len(caught[0].GetAttacks()) != 1 || caught[0].GetAttacks()[0].GetOutcome() != playv1.AttackOutcome_ATTACK_OUTCOME_HIT {
		t.Fatalf("the firing = %v, want one hit on Pensantus", res.GetFiring())
	}
	c.wantDuplicates(t, "after the trap", 3)
}

// The duplicates' armor class takes the Dexterity modifier of a character's sheet, of a stat block,
// and of the beast a druid turned into.
func TestTheSheetCarriesTheDexterityModifier(t *testing.T) {
	t.Parallel()
	a, _ := newFormCasters(t, 5, wolfKey)
	tx, err := a.h.pool.Begin(t.Context())
	if err != nil {
		t.Fatalf("Begin() error = %v", err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	for name, tc := range map[string]struct {
		character string
		want      int
	}{
		"a character (Dexterity 14)":               {a.toren.GetId(), 2},
		"a druid (Dexterity 12) as a wolf (of 15)": {a.bri.GetId(), 2},
	} {
		sheet, err := a.h.svc.roster.CombatSheet(t.Context(), tx, a.campaignID, tc.character)
		if err != nil || sheet.DexMod != tc.want {
			t.Errorf("%s: DexMod = %d (%v), want %d", name, sheet.DexMod, err, tc.want)
		}
	}
	sheet, ok, err := a.h.svc.roster.CreatureSheet(t.Context(), tx, a.campaignID, "", "monster:giant-bat", "")
	if err != nil || !ok || sheet.DexMod != 3 {
		t.Errorf("a giant bat (Dexterity 16): DexMod = %d (%v, %v), want 3", sheet.DexMod, ok, err)
	}
}
