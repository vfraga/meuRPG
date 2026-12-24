package play

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Magic Weapon: the weapons it does not take. A refusal names one reason and spends nothing.

func plusOneAxe(f *charactersv1.FullSheet) {
	f.ItemBonuses = []*charactersv1.ItemBonus{{Key: battleaxe, Bonus: 1}}
}

func magicalAxe(f *charactersv1.FullSheet) {
	f.WeaponMarks = []*charactersv1.WeaponMark{{WeaponKey: battleaxe, Magical: true}}
}

// wantRefusedInCombat checks that the cast is refused and leaves every read and row as it was.
func (a *armed) wantRefusedInCombat(t *testing.T, e *playv1.Encounter, u *user, caster, weapon string) {
	t.Helper()
	w := newUndoWatch(t, a)
	before := w.picture(t)
	_, err := a.cast(t, u, e, caster, magicWeaponKey, slotOfLevel(2), a.at(t, "Toren"), onWeapon(weapon))
	wantBlockedBy(t, "CastSpell(Magic Weapon on "+weapon+")", err, reasonIneligible)
	if diff := difference(before, w.picture(t)); len(diff) != 0 {
		t.Errorf("the refused cast changed %v", diff)
	}
}

func TestMagicWeaponRefusesAWeaponThatCannotTakeIt(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		tweak  func(*charactersv1.FullSheet)
		weapon string
	}{
		"an item bonus":          {plusOneAxe, battleaxe},
		"a magical mark":         {magicalAxe, battleaxe},
		"an unarmed strike":      {nil, unarmedKey},
		"loose ammunition":       {nil, "equipment:arrow"},
		"a weapon he has not":    {nil, "equipment:greatsword"},
		"no weapon named at all": {nil, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newWeaponParty(t, []string{battleaxe, shortbowKey}, tc.tweak)
			e := a.castersFight(t, 1)
			a.wantRefusedInCombat(t, e, a.ana, "Pensantus", tc.weapon)
		})
	}
}

func TestMagicWeaponRefusesAWeaponUnderAnotherMagicWeapon(t *testing.T) {
	t.Parallel()
	a := newEnchanters(t)
	e := a.castersFight(t, 1)
	a.enchant(t, e, 2, "Toren", battleaxe)
	e = a.passTo(t, e, "Brisa")
	a.wantRefusedInCombat(t, e, a.bia, "Brisa", battleaxe)
}

func TestMagicWeaponRefusesOutsideACombatAndSpendsNothing(t *testing.T) {
	t.Parallel()
	for name, weapon := range map[string]string{"an item bonus": battleaxe, "no weapon named at all": ""} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newWeaponParty(t, []string{battleaxe, shortbowKey}, plusOneAxe)
			_, err := a.castOut(t, a.ana, a.pens, magicWeaponKey, slotOfLevel(2), false, []*charactersv1.Character{a.toren}, outsideOnWeapon(weapon))
			wantBlockedBy(t, "CastSpellOutsideCombat(Magic Weapon)", err, reasonIneligible)
			if used := usedSlots(a.vitals(t, a.pens), 2); used != 0 {
				t.Errorf("the refused cast spent %d slots", used)
			}
			if n := a.effectRows(t, a.toren.GetId(), magicWeaponKey); n != 0 {
				t.Errorf("the refused cast left %d effects", n)
			}
			if c := a.casts(t, a.master); len(c.GetActive())+len(c.GetLog()) != 0 {
				t.Errorf("the refused cast is listed: %v", c)
			}
		})
	}
}
