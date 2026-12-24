package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Magic Weapon on a weapon put away and drawn again, and on a bow against a creature that resists nonmagical attacks.

func TestMagicWeaponStaysOnAWeaponStowedAndDrawnAgain(t *testing.T) {
	t.Parallel()
	a := newEnchanters(t)
	axe := sheetLine(t, a.toren, battleaxe)
	e := a.castersFight(t, 1)
	a.enchant(t, e, 2, "Toren", battleaxe)
	e = a.passTo(t, e, "Toren")
	a.mustSwap(t, a.caio, a.toren, battleaxe, false)
	a.mustMagic(t, "Toren")
	e = a.passTo(t, e, "Pensantus")
	e = a.passTo(t, e, "Toren")
	a.mustSwap(t, a.caio, a.toren, battleaxe, true)
	a.mustMagic(t, "Toren")
	wantLine(t, "drawn again", a.mustOptions(t, a.caio, e, "Toren"), axe, 1)
}

func TestMagicWeaponMakesABowsShotMagical(t *testing.T) {
	t.Parallel()
	for name, enchanted := range map[string]bool{"with the spell": true, "without it": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newEnchanters(t)
			a.stockArrows(t, a.toren)
			e := a.monsterSetup(t, true)
			a.h.roller.queue(1)
			res := a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
				r.CreatureKey, r.Count, r.Hidden = "monster:grick", 1, new(false)
			})
			grick := byLabelID(t, res.GetEncounter(), res.GetCombatantIds()[0])
			e = a.begin(t, a.get(t, a.master))
			if enchanted {
				e = a.passTo(t, e, "Pensantus")
				a.enchant(t, e, 2, "Toren", shortbowKey)
			}
			e = a.passTo(t, e, "Toren")
			before, _, _ := a.hp(t, grick)
			hit := a.mustAttack(t, a.caio, e, "Toren", shortbowKey, grick, d20(15))
			a.mustDamage(t, a.caio, e, hit.GetPendingDamage().GetId(), typedDamage(4))
			rolled := a.newestAttack(t, a.caio, e).GetDamage().GetAmount()
			steps := a.newestAttack(t, a.master, e).GetDamage().GetSteps()
			after, _, _ := a.hp(t, grick)
			want, resisted := rolled, 0
			if !enchanted {
				want, resisted = rolled/2, 1
			}
			if rolled == 0 || before-after != want || len(steps) != resisted {
				t.Errorf("rolled %d, lost %d, steps %v; want %d lost and %d steps", rolled, before-after, steps, want, resisted)
			}
		})
	}
}
