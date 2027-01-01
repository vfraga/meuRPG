package play

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A held roll (the Inspiration die waits) that a press of the master drops comes back with the undo of the press (#2139).

// goesBackWithItsHold presses and takes the press back: the held roll is there again, as it was.
func (h *savedHold) goesBackWithItsHold(t *testing.T, k endCase) {
	t.Helper()
	spent := h.spent
	took := k.took
	k.took = func(t *testing.T) {
		t.Helper()
		if h.f.holdExists(t, h.id) {
			t.Fatal("the press left the held roll: the case proves nothing")
		}
		if took != nil {
			took(t)
		}
	}
	k.goesBack(t)
	if !h.f.holdExists(t, h.id) {
		t.Error("the held roll did not come back")
	}
	if spent && h.f.favorHolds(t) {
		t.Error("the Inspiration that the held roll spent is still with the character")
	}
}

// The save of an effect at the end of a turn: the turn waits for it, so the press passes the turn too.
func TestUndoEnds_AHeldEffectSaveComesBack(t *testing.T) {
	t.Parallel()
	for name, spent := range map[string]bool{"with a die": false, "with a die and the Inspiration spent": true} {
		t.Run("ended, "+name, func(t *testing.T) {
			t.Parallel()
			h, _ := effectHold(t, true, spent)
			h.goesBackWithItsHold(t, endCase{a: h.f.armed, e: h.f.e, passes: true, press: h.f.pressEnd(h.f.e, holdPerson, "Toren", oneOnly)})
		})
		t.Run("taken off its target, "+name, func(t *testing.T) {
			t.Parallel()
			h, _ := effectHold(t, true, spent)
			h.goesBackWithItsHold(t, endCase{a: h.f.armed, e: h.f.e, passes: true, press: h.f.pressRemove(h.f.e, holdPerson, "Toren")})
		})
	}
}

// heldBeamSave is a druid's Moonbeam that asks the save of Pensantus, who teleported into it on its own turn and holds
// the d20 with a Bardic die. Nothing of the turn waits for it.
func heldBeamSave(t *testing.T) (*cave, *savedHold, endCase) {
	t.Helper()
	c := newCaveOf(t, 5, []string{mistyStep}, func(a *armed) *charactersv1.Character {
		return a.caio.caster(t, a.campaignID, "Toren", "class:druid", "race:human", 3, abilities(12, 12, 14, 16, 10), nil, nil, nil, []string{moonbeamKey})
	})
	e := c.zoneFight(t)
	c.mustMove(t, c.master, "Ogro", 17, 2) // the landing square is free
	c.mustCastArea(t, c.caio, "Toren", moonbeamKey, slotOfLevel(2), at(8, 7), nil)
	c.passTo(t, e, "Pensantus")
	if _, err := c.misty(t, c.ana, at(8, 7)); err != nil {
		t.Fatalf("CastSpell(Misty Step) error = %v", err)
	}
	w := c.windowOf(t, c.ana, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil {
		t.Fatal("the teleported wizard's player is not asked the save of the beam")
	}
	c.giveCombatantDie(t, "Pensantus", e)
	if _, err := c.rollEffectSave(t, c.ana, c.get(t, c.master), w.GetId(), effectSaveFace(3)); err != nil {
		t.Fatalf("RollEffectSave() error = %v", err)
	}
	h := &savedHold{f: favorFightOf(t, c.armed, e), kind: string(heldEffectSave), who: "Pensantus", hasDie: true}
	h.keep(t, "Pensantus", c.pens.GetId())
	zone := c.oneZone(t, c.master, moonbeamKey)
	return c, h, endCase{a: c.armed, e: e, press: func(t *testing.T) {
		t.Helper()
		c.endZone(t, zone.GetId())
	}}
}

func TestUndoEnds_AHeldZoneSaveComesBackWithNoTurnPassed(t *testing.T) {
	t.Parallel()
	_, h, k := heldBeamSave(t)
	h.goesBackWithItsHold(t, k)
}
