package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The end of Invisibility and what comes after it: the undo of a cast that a reaction window held, and the
// conditions a spell writes on the creature that stopped being invisible by casting it.

// Desfazer of a cast that Legendary Resistance held gives the caster its invisibility back: the replayed cast
// is the action undone, the master's answer beside it is passed over.
func TestUndoKindSpellCastHeldByLegendaryResistanceGivesInvisibilityBack(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Pensantus": 20, "Toren": 15, "Brisa": 10},
		reveal:  []string{"Goblin"}, setup: true,
		at: map[string][2]int32{"Pensantus": {5, 5}, "Toren": {6, 1}, "Brisa": {5, 6}, "Goblin": {2, 5}},
	})
	a.h.roller.queue(1)
	a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Name, r.Hidden = adultRedDragon, 1, "Draco", new(false)
	})
	e = a.begin(t, a.get(t, a.master))
	a.put(t, "Draco", 8, 5)
	e = a.veiledTurn(t, e, "Brisa")

	a.h.roller.queue(1) // the dragon fails the save
	if _, err := a.cast(t, a.bia, e, "Brisa", sacredFlame, nil, a.at(t, "Draco"), noCastRoll); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	w := a.windowOf(t, a.master, resistKind)
	if w == nil {
		t.Fatalf("the master's windows = %v, want the Legendary Resistance window", a.windows(t, a.master))
	}
	a.mustVeil(t, "Brisa", veilKey)
	if _, err := a.resistUse(t, a.master, e, w, "Draco"); err != nil {
		t.Fatalf("AnswerReaction() error = %v", err)
	}
	a.wantVeil(t, "Brisa", veilKey, false)
	a.wantConcentrating(t, "")

	if err := a.undo(t, a.master, e, a.log(t, a.master, e).GetUndoableEventId()); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}
	a.wantVeil(t, "Brisa", veilKey, true)
	a.wantConcentrating(t, veilKey)
}

// newVeiledHealers is a level 17 Pensantus with Invisibility and Sleep and a level 11 Brisa with Heal.
func newVeiledHealers(t *testing.T) *armed {
	t.Helper()
	return newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		spells := []string{veilKey, sleepSpell}
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 17,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 20, Wisdom: 10, Charisma: 8}, nil, nil, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 11,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil,
			[]string{healSpell})
	})
}

// Heal ends the blindness of the invisible cleric that casts it on itself: the conditions it writes back do
// not hold the invisibility the cast ended. Desfazer puts both back.
func TestHealOnItselfDoesNotKeepTheEndedInvisibility(t *testing.T) {
	t.Parallel()
	a := newVeiledHealers(t)
	e := a.castersFight(t, 1)
	a.setConditions(t, e, "Brisa", blindedC)
	e = a.veiledTurn(t, e, "Brisa")
	a.mustCast(t, a.bia, e, "Brisa", healSpell, slotOfLevel(6), a.at(t, "Brisa"), noCastRoll)
	a.wantVeil(t, "Brisa", veilKey, false)
	if hasCondition(a.get(t, a.master), t, "Brisa", blindedC) {
		t.Error("Heal left the blindness")
	}

	if err := a.undo(t, a.master, e, a.log(t, a.master, e).GetUndoableEventId()); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}
	a.wantVeil(t, "Brisa", veilKey, true)
	if !hasCondition(a.get(t, a.master), t, "Brisa", blindedC) {
		t.Error("the undo did not put the blindness back")
	}
}

// Sleep that catches its own invisible caster writes Inconsciente and not the invisibility the cast ended.
func TestSleepOnItsOwnCasterDoesNotKeepTheEndedInvisibility(t *testing.T) {
	t.Parallel()
	a := newVeiledHealers(t)
	e := a.castersFight(t, 1)
	a.veil(t, e, "Pensantus")
	a.mustVeil(t, "Pensantus", veilKey)
	a.passTo(t, e, "Toren")
	e = a.passTo(t, e, "Pensantus")
	a.stand(t, map[string][2]int32{"Toren": {12, 1}, "Brisa": {12, 3}, "Goblin": {12, 5}, "Capitão Goblin": {12, 7}}) // only Pensantus in the area
	a.mustCast(t, a.ana, e, "Pensantus", sleepSpell, slotOfLevel(9), a.at(t, "Pensantus"), poolSum(150))
	if !hasCondition(a.get(t, a.master), t, "Pensantus", unconsciousC) {
		t.Fatal("the pool of 150 did not put Pensantus to sleep")
	}
	a.wantVeil(t, "Pensantus", veilKey, false)
}
