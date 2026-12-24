package play

import (
	"testing"
)

// Barkskin cast outside a combat (the vitals carry the floor), and on a druid in a beast's form.

func TestBarkskinOutsideCombatIsInTheVitalsUntilItEnds(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	cast := a.mustBarkOut(t, a.toren)
	for _, v := range a.caio.liveSession(t, a.campaignID).GetVitals() {
		if v.GetCharacterId() == a.toren.GetId() && v.GetArmorClassMin() != barkFloor {
			t.Errorf("Toren's player reads armor_class_min %d, want %d", v.GetArmorClassMin(), barkFloor)
		}
	}
	if _, err := a.endSpell(t, a.bia, cast.GetId()); err != nil {
		t.Fatalf("EndActiveSpell() error = %v", err)
	}
	if got := a.vitals(t, a.toren).GetArmorClassMin(); got != 0 {
		t.Errorf("armor_class_min after the spell ended = %d, want 0", got)
	}
}

// 6 seconds of the hour have passed when the fight starts: 599 rounds are left.
func TestBarkskinEntersTheCombatWithItsClock(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	a.mustBarkOut(t, a.toren)
	a.advanceGameTime(t, 6)
	e := a.castersFight(t, 1)
	card := a.mustBark(t, "Toren")
	if !card.GetConcentration() || card.GetRoundsLeft() != 599 {
		t.Errorf("the card = concentration %v, %d rounds left; want a concentration of 599 rounds", card.GetConcentration(), card.GetRoundsLeft())
	}
	a.wantFloorOn(t, a.master, "the master", "Toren", barkFloor)
	wantSwing(t, "one short", a.goblinSwings(t, e, "Toren", 11), barkFloor, false)
	a.dropBark(t, e)
	a.wantFloorOn(t, a.master, "the master", "Toren", 0)
	if got := a.vitals(t, a.toren).GetArmorClassMin(); got != 0 {
		t.Errorf("armor_class_min after the concentration ended = %d, want 0", got)
	}
}

// The wolf's armor class is 13: a total of 15 would hit it without the floor.
func TestBarkskinHoldsInABeastForm(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	e := a.castersFight(t, 1)
	a.put(t, "Goblin", 6, 6) // beside Brisa
	e = a.barkskin(t, e, "Brisa")
	a.mustBark(t, "Brisa")
	e = a.passTo(t, e, "Toren")
	e = a.passTo(t, e, "Brisa")
	a.mustAssume(t, a.bia, a.bri, wolfKey)
	a.mustBark(t, "Brisa")
	a.wantFloorOn(t, a.bia, "the druid's player", "Brisa", barkFloor)
	if got := a.vitals(t, a.bri).GetArmorClassMin(); got != barkFloor {
		t.Errorf("armor_class_min of the druid in the form = %d, want %d", got, barkFloor)
	}
	wantSwing(t, "one short", a.goblinSwings(t, e, "Brisa", 11), barkFloor, false)
	wantSwing(t, "on the floor", a.goblinSwings(t, e, "Brisa", 12), barkFloor, true)
}
