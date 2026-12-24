package play

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Barkskin cast outside a combat and ended by a druid who is not fighting, while the bearer is.

// torenAlone starts a fight of Toren and the Goblin beside him: the druid stays out of it.
func (a *armed) torenAlone(t *testing.T) *playv1.Encounter {
	t.Helper()
	return a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.toren.GetId()}, {CharacterId: a.goblin.GetId()}},
		npcRolls: []int{1},
		players:  map[string]int32{"Toren": 20},
		reveal:   []string{"Goblin"},
		at:       map[string][2]int32{"Toren": {6, 5}, "Goblin": {7, 5}},
	})
}

func TestEndingBarkskinFromOutsideTakesTheFloorOffTheFighterAtOnce(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	cast := a.mustBarkOut(t, a.toren)
	e := a.passTo(t, a.torenAlone(t), "Goblin")
	a.wantFloorOn(t, a.master, "the master", "Toren", barkFloor)
	revision := a.get(t, a.master).GetRevision()
	if _, err := a.endSpell(t, a.bia, cast.GetId()); err != nil {
		t.Fatalf("EndActiveSpell() error = %v", err)
	}
	a.wantFloorOn(t, a.master, "the master", "Toren", 0)
	if got := a.get(t, a.master).GetRevision(); got <= revision {
		t.Errorf("the combat's revision = %d, want more than %d", got, revision)
	}
	wantSwing(t, "right after", a.mustAttack(t, a.master, e, "Goblin", sword, "Toren", d20(11)).GetRoll(), 12, true)
}

// Mage Armor on a bearer of Barkskin: 13 + 2 is under the floor, and the answer says the armor class he has.
func TestMageArmorUnderBarkskinReportsTheFloor(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	a.mustBarkOut(t, a.pens)
	got := a.mustCastOut(t, a.ana, a.pens, mageArmorKey, slotOfLevel(1), false, []*charactersv1.Character{a.pens}).GetCast().GetTargets()
	if len(got) != 1 || got[0].GetArmorClass() != barkFloor {
		t.Errorf("the cast's targets = %v, want armor class %d", got, barkFloor)
	}
}
