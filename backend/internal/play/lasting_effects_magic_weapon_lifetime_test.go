package play

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
)

// Magic Weapon: how long it lasts and where the bonus reaches.

// 1 hour is 600 rounds; the bonus goes with the caster's concentration.
func TestMagicWeaponEndsWithTheConcentration(t *testing.T) {
	t.Parallel()
	a := newEnchanters(t)
	axe := sheetLine(t, a.toren, battleaxe)
	e := a.castersFight(t, 1)
	a.enchant(t, e, 2, "Toren", battleaxe)
	card := a.mustMagic(t, "Toren")
	if !card.GetConcentration() || card.GetRoundsLeft() != 600 {
		t.Errorf("the card = concentration %v, %d rounds left; want a concentration of 600 rounds", card.GetConcentration(), card.GetRoundsLeft())
	}
	a.wantConcentrating(t, magicWeaponKey)
	a.dropVeil(t, e)
	if card := a.magicCardOn(t, "Toren"); card != nil {
		t.Errorf("the card outlasts the concentration: %v", card)
	}
	e = a.passTo(t, e, "Toren")
	wantLine(t, "after the concentration", a.mustOptions(t, a.caio, e, "Toren"), axe, 0)
}

func TestUndoKindSpellCastMagicWeapon(t *testing.T) {
	t.Parallel()
	a := newEnchanters(t)
	axe := sheetLine(t, a.toren, battleaxe)
	e := a.castersFight(t, 1)
	w := newUndoWatch(t, a)
	w.run(t, "Arma Mágica", nil, func() { a.enchant(t, e, 2, "Toren", battleaxe) })
	if card := a.magicCardOn(t, "Toren"); card != nil {
		t.Errorf("the card outlasts the undo: %v", card)
	}
	e = a.passTo(t, e, "Toren")
	wantLine(t, "after the undo", a.mustOptions(t, a.caio, e, "Toren"), axe, 0)
}

// Cast outside a combat it enters the fight with the time it has left (599 rounds after 6 seconds).
func TestMagicWeaponCastBeforeTheFightEntersItWithItsClockAndBonus(t *testing.T) {
	t.Parallel()
	a := newEnchanters(t)
	axe := sheetLine(t, a.toren, battleaxe)
	a.mustCastOut(t, a.ana, a.pens, magicWeaponKey, slotOfLevel(4), false, []*charactersv1.Character{a.toren}, outsideOnWeapon(battleaxe))
	if n := a.effectRows(t, a.toren.GetId(), magicWeaponKey); n != 1 {
		t.Fatalf("Toren has %d rows of %s after the cast, want 1", n, magicWeaponKey)
	}
	a.advanceGameTime(t, 6)
	e := a.castersFight(t, 1)
	card := a.mustMagic(t, "Toren")
	if !card.GetConcentration() || card.GetRoundsLeft() != 599 {
		t.Errorf("the card = concentration %v, %d rounds left; want 599 rounds", card.GetConcentration(), card.GetRoundsLeft())
	}
	e = a.passTo(t, e, "Toren")
	wantLine(t, "in the fight", a.mustOptions(t, a.caio, e, "Toren"), axe, 2)
}

// A beast's attacks are not the weapon: they keep their numbers (the wolf's bite is +4, 2d4+2),
// and the weapon has its bonus again once the form ends.
func TestMagicWeaponDoesNotReachABeastForm(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.armedSheet(t, a.campaignID, "Toren", charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, []string{battleaxe}, nil)
		a.pens, a.bri = weaponCaster(t, a), weaponDruid(t, a)
	})
	staff := sheetLine(t, a.bri, quarterstaffKey)
	e := a.castersFight(t, 1)
	a.enchant(t, e, 2, "Brisa", quarterstaffKey)
	e = a.passTo(t, e, "Brisa")
	a.mustAssume(t, a.bia, a.bri, wolfKey)
	beast := a.mustOptions(t, a.bia, e, "Brisa")
	if len(beast.GetOptions().GetAttacks()) == 0 || attackOption(beast, quarterstaffKey) != nil {
		t.Fatalf("the beast's attacks = %v, want the wolf's and no quarterstaff", beast.GetOptions().GetAttacks())
	}
	for _, o := range beast.GetOptions().GetAttacks() {
		if got := o.GetAttack(); got.GetAttackBonus() != 4 || got.GetDamageDice().GetBonus() != 2 {
			t.Errorf("the beast's attack = %v, want +4 and 2d4+2 with no bonus of the spell", got)
		}
	}
	a.mustLeave(t, a.master, a.bri)
	wantLine(t, "after the form", a.mustOptions(t, a.bia, e, "Brisa"), staff, 1)
}

// Off the sheet, the weapon gives nothing and the effect waits on the bearer; back, so is the bonus.
func TestMagicWeaponWaitsOnTheBearerWhileTheWeaponIsOffTheSheet(t *testing.T) {
	t.Parallel()
	a := newEnchanters(t)
	axe, bow := sheetLine(t, a.toren, battleaxe), sheetLine(t, a.toren, shortbowKey)
	e := a.castersFight(t, 1)
	a.enchant(t, e, 2, "Toren", battleaxe)
	e = a.passTo(t, e, "Toren")
	wantLine(t, "before", a.mustOptions(t, a.caio, e, "Toren"), axe, 1)

	a.setWeapons(t, a.toren, shortbowKey)
	a.mustMagic(t, "Toren")
	off := a.mustOptions(t, a.caio, e, "Toren")
	if attackOption(off, battleaxe) != nil {
		t.Error("the battleaxe off the sheet is still an attack")
	}
	wantLine(t, "the other weapon", off, bow, 0)

	a.setWeapons(t, a.toren, battleaxe, shortbowKey)
	wantLine(t, "back on the sheet", a.mustOptions(t, a.caio, e, "Toren"), axe, 1)
}
