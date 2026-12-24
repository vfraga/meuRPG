package play

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
)

// The card, the clock and the bearers of the ward.

// The card says the protection from possession: its Portuguese text holds "possu" in some field.
// 10 minutes is 100 rounds (SRD 5.1: "Concentration up to 10 minutes").
func TestProtectionCardHasItsClockAndNamesPossession(t *testing.T) {
	t.Parallel()
	a := newWarders(t)
	e := a.ward(t, a.castersFight(t, 1), "Toren")
	card := a.mustWard(t, "Toren")
	if !card.GetConcentration() || card.GetRoundsLeft() != 100 {
		t.Errorf("the card = concentration %v, %d rounds left; want a concentration of 100 rounds", card.GetConcentration(), card.GetRoundsLeft())
	}
	if got := byLabel(t, a.get(t, a.master), "Brisa").GetConcentrationSpell(); got != protectionKey {
		t.Errorf("Brisa concentrates on %q, want %q", got, protectionKey)
	}
	raw, err := protojson.Marshal(card)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if !strings.Contains(strings.ToLower(string(raw)), "possu") {
		t.Errorf("the card does not speak of possession: %s", raw)
	}
	a.dropWard(t, e)
	if cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), protectionKey) != nil {
		t.Error("the card outlasts the concentration")
	}
}

func TestProtectionEndsWithTheConcentration(t *testing.T) {
	t.Parallel()
	a, e, foe := wardFight(t, newWarders(t), "monster:zombie", "Toren")
	a.dropWard(t, e)
	a.wantStrike(t, e, foe, "Toren", false)
}

func TestUndoKindSpellCastProtection(t *testing.T) {
	t.Parallel()
	a := newWarders(t)
	e := a.passTo(t, a.castersFight(t, 1), "Brisa")
	newUndoWatch(t, a).run(t, "Proteção", nil, func() {
		a.ward(t, e, "Toren")
	})
	if cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), protectionKey) != nil {
		t.Error("the card outlasts the undo")
	}
}

// Cast outside a combat it enters the fight with the time it has left (99 rounds after 6 seconds).
func TestProtectionCastBeforeTheFightEntersItWithItsClock(t *testing.T) {
	t.Parallel()
	a := newWarders(t)
	a.mustCastOut(t, a.bia, a.bri, protectionKey, slotOfLevel(1), false, []*charactersv1.Character{a.toren})
	a.advanceGameTime(t, 6)
	e := a.castersFight(t, 1)
	card := a.mustWard(t, "Toren")
	if !card.GetConcentration() || card.GetRoundsLeft() != 99 {
		t.Errorf("the card = concentration %v, %d rounds left; want a concentration of 99 rounds", card.GetConcentration(), card.GetRoundsLeft())
	}
	a.dropWard(t, e)
	if cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), protectionKey) != nil {
		t.Error("the card outlasts the concentration")
	}
}

func TestProtectionHoldsInABeastForm(t *testing.T) {
	t.Parallel()
	a, e, foe := wardFight(t, newArmedWith(t, wardHeroes(t, "class:druid")), "monster:zombie", "Toren")
	e = a.passTo(t, e, "Toren")
	a.mustAssume(t, a.caio, a.toren, wolfKey)
	a.mustWard(t, "Toren")
	e = a.passTo(t, e, foe)
	a.wantStrike(t, e, foe, "Toren", true)
}

func TestProtectionOnAnNPC(t *testing.T) {
	t.Parallel()
	a, e, foe := wardFight(t, newWarders(t), "monster:zombie", "Goblin")
	a.wantStrike(t, e, foe, "Goblin", true)
}
