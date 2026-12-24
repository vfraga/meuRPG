package play

import (
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
)

// Magic Weapon: the target is the weapon, so castings on two weapons of one bearer stand side by side.

// enchantedWeapons are the weapons the master reads a bonus on, on the bearer's cards.
func (a *armed) enchantedWeapons(t *testing.T, bearer string) []string {
	t.Helper()
	var out []string
	for _, card := range byLabel(t, a.get(t, a.master), bearer).GetEffects() {
		if m := weaponModifier(card); m != nil {
			out = append(out, m.GetWeaponKey())
		}
	}
	slices.Sort(out)
	return out
}

func (a *armed) wantEnchanted(t *testing.T, what, bearer string, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := a.enchantedWeapons(t, bearer); !slices.Equal(got, want) {
		t.Errorf("%s: %s has the spell on %v, want %v", what, bearer, got, want)
	}
}

func TestMagicWeaponOfTwoCastersOnTwoWeaponsInACombat(t *testing.T) {
	t.Parallel()
	a := newEnchanters(t)
	axe, bow := sheetLine(t, a.toren, battleaxe), sheetLine(t, a.toren, shortbowKey)
	e := a.castersFight(t, 1)
	a.enchant(t, e, 2, "Toren", battleaxe)
	e = a.passTo(t, e, "Brisa")
	a.mustCast(t, a.bia, e, "Brisa", magicWeaponKey, slotOfLevel(2), a.at(t, "Toren"), onWeapon(shortbowKey))
	a.wantEnchanted(t, "after both casts", "Toren", battleaxe, shortbowKey)
	e = a.passTo(t, e, "Toren")
	o := a.mustOptions(t, a.caio, e, "Toren")
	wantLine(t, "the first caster's weapon", o, axe, 1)
	wantLine(t, "the second caster's weapon", o, bow, 1)

	a.dropVeil(t, e) // Pensantus stops concentrating
	a.wantEnchanted(t, "after one concentration ends", "Toren", shortbowKey)
	o = a.mustOptions(t, a.caio, e, "Toren")
	wantLine(t, "the ended casting", o, axe, 0)
	wantLine(t, "the other casting", o, bow, 1)
}

func TestUndoOfASecondMagicWeaponLeavesTheFirst(t *testing.T) {
	t.Parallel()
	a := newEnchanters(t)
	axe, bow := sheetLine(t, a.toren, battleaxe), sheetLine(t, a.toren, shortbowKey)
	e := a.castersFight(t, 1)
	a.enchant(t, e, 2, "Toren", battleaxe)
	e = a.passTo(t, e, "Brisa")
	newUndoWatch(t, a).run(t, "Arma Mágica", nil, func() {
		a.mustCast(t, a.bia, e, "Brisa", magicWeaponKey, slotOfLevel(2), a.at(t, "Toren"), onWeapon(shortbowKey))
	})
	a.wantEnchanted(t, "after the undo", "Toren", battleaxe)
	e = a.passTo(t, e, "Toren")
	o := a.mustOptions(t, a.caio, e, "Toren")
	wantLine(t, "the first casting", o, axe, 1)
	wantLine(t, "the undone casting", o, bow, 0)
}

// Cast outside a combat, both stay on the character and both come into the fight.
func TestMagicWeaponOfTwoCastersOnTwoWeaponsOutsideACombat(t *testing.T) {
	t.Parallel()
	a := newEnchanters(t)
	axe, bow := sheetLine(t, a.toren, battleaxe), sheetLine(t, a.toren, shortbowKey)
	toren := []*charactersv1.Character{a.toren}
	a.mustCastOut(t, a.ana, a.pens, magicWeaponKey, slotOfLevel(2), false, toren, outsideOnWeapon(battleaxe))
	a.mustCastOut(t, a.bia, a.bri, magicWeaponKey, slotOfLevel(2), false, toren, outsideOnWeapon(shortbowKey))
	if n := a.effectRows(t, a.toren.GetId(), magicWeaponKey); n != 2 {
		t.Fatalf("Toren has %d rows of %s after both casts, want 2", n, magicWeaponKey)
	}
	e := a.castersFight(t, 1)
	a.wantEnchanted(t, "in the fight", "Toren", battleaxe, shortbowKey)
	e = a.passTo(t, e, "Toren")
	o := a.mustOptions(t, a.caio, e, "Toren")
	wantLine(t, "the first casting", o, axe, 1)
	wantLine(t, "the second casting", o, bow, 1)
}
