package play

import (
	"strings"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Spells with no creature of the combat as their target (#1360). SRD 5.1: Gate and Demiplane make a portal and a
// door; Floating Disk makes a disk at a free space; Goodberry makes berries in the caster's hand; Rope Trick works
// on a rope; Sending speaks to a creature wherever it is; Transport via Plants links two plants; Move Earth reshapes
// the ground. None of them has a creature of the combat as its target, so in a combat the cast takes no target, lists
// only the caster and refuses any other. These tests need the database (MEURPG_TEST_DATABASE_URL).

// noCreatureSpell is a spell of the issue that can start in a combat today (a cast of one action).
type noCreatureSpell struct {
	caster string
	spell  string
	slot   int32
	// concentrates says the spell's duration is "Concentration, up to ...".
	concentrates bool
}

// noCreatureSpells are the spells of #1360 and of its comment that start in a combat: the caster's class has the
// spell and a slot of the level exists at level 17.
var noCreatureSpells = []noCreatureSpell{
	{"Mago", "spell:gate", 9, true},
	{"Mago", "spell:demiplane", 8, false},
	{"Mago", "spell:floating-disk", 1, false},
	{"Druida", "spell:goodberry", 1, false},
	{"Mago", "spell:rope-trick", 2, false},
	{"Mago", "spell:sending", 3, false},
	{"Druida", "spell:transport-via-plants", 6, false},
	{"Mago", "spell:move-earth", 6, true},
}

// newNoCreatureParty is a party of three level 17 casters: Mago the wizard and Druida the druid know the spells of
// noCreatureSpells, Clerigo is only there to be a player of the combat. Mago plays first in a combat of
// srdFight (the labels and the squares are that file's).
func newNoCreatureParty(t *testing.T) *armed {
	defer costBuild(t)()

	t.Helper()
	wizardSpells := []string{"spell:gate", "spell:demiplane", "spell:floating-disk", "spell:rope-trick", "spell:sending", "spell:move-earth"}
	druidSpells := []string{"spell:goodberry", "spell:transport-via-plants", "spell:move-earth"}
	return newArmedWith(t, func(a *armed) {
		a.pens = a.ana.caster(t, a.campaignID, "Mago", "class:wizard", "race:gnome", 17,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 20, Wisdom: 10, Charisma: 8}, nil,
			[]string{"spell:mage-hand"}, wizardSpells, wizardSpells)
		a.bri = a.bia.caster(t, a.campaignID, "Clerigo", "class:cleric", "race:human", 17,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 20, Charisma: 8}, []string{maceKey},
			[]string{"spell:thaumaturgy"}, nil, []string{"spell:cure-wounds"})
		a.toren = a.caio.caster(t, a.campaignID, "Druida", "class:druid", "race:human", 17,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 14, Intelligence: 10, Wisdom: 20, Charisma: 8}, nil,
			[]string{"spell:druidcraft"}, nil, druidSpells)
	})
}

// fight is the combat of the party with the caster of the row on turn.
func (c noCreatureSpell) fight(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newNoCreatureParty(t)
	e := a.srdFight(t, c.caster, 2)
	return a, e
}

// character is the player and the character of the row's caster (the one whose slots the cast spends).
func (c noCreatureSpell) character(a *armed) (*user, *charactersv1.Character) {
	if c.caster == "Druida" {
		return a.caio, a.toren
	}
	return a.ana, a.pens
}

// TestST1360_ASpellOfAPlaceListsOnlyTheCaster: the turn's options of a spell with no creature as target take no
// creature and list the caster alone, and the spell is not placed on the map as an area (Move Earth's cone is the
// ground it reshapes, not a place to aim at creatures). The rule: SRD 5.1, each spell's own text.
func TestST1360_ASpellOfAPlaceListsOnlyTheCaster(t *testing.T) {
	t.Parallel()
	for _, c := range noCreatureSpells {
		t.Run(c.spell, func(t *testing.T) {
			t.Parallel()
			a, e := c.fight(t)
			u, _ := c.character(a)
			st := spellTargetsOf(a.mustOptions(t, u, e, c.caster), c.spell)
			if st == nil || st.GetMaxTargets() != 0 || len(st.GetTargets()) != 1 {
				t.Fatalf("%s targets = %v, want an entry that lists only the caster and takes no creature", c.spell, st)
			}
			if got := st.GetTargets()[0].GetCombatantId(); got != a.id(t, c.caster) {
				t.Errorf("%s lists %q, want the caster %q", c.spell, got, a.id(t, c.caster))
			}
			if st.GetPlacement() != playv1.AreaPlacement_AREA_PLACEMENT_UNSPECIFIED {
				t.Errorf("%s is placed on the map: %v", c.spell, st.GetPlacement())
			}
		})
	}
}

// checkAccepted checks what the accepted cast of the row did: the action and the slot spent, the concentration held and the
// only target, the caster.
func (c noCreatureSpell) checkAccepted(t *testing.T, a *armed, res *playv1.CastSpellResponse, ch *charactersv1.Character) {
	t.Helper()
	who := byLabel(t, res.GetEncounter(), c.caster)
	if !who.GetActionUsed() {
		t.Errorf("%s: the action is not spent", c.spell)
	}
	if got := usedSlots(a.vitals(t, ch), c.slot); got != 1 {
		t.Errorf("%s: slots of level %d used = %d, want 1", c.spell, c.slot, got)
	}
	if got := res.GetCast().GetConcentrating(); got != c.concentrates {
		t.Errorf("%s: concentrating = %v, want %v", c.spell, got, c.concentrates)
	}
	if got := who.GetConcentrationSpell() == c.spell; got != c.concentrates {
		t.Errorf("%s: the caster concentrates on it = %v, want %v", c.spell, got, c.concentrates)
	}
	if got := res.GetCast().GetTargets(); len(got) != 1 || got[0].GetCombatantId() != a.id(t, c.caster) {
		t.Errorf("%s: the cast lists %v, want exactly one target, the caster", c.spell, got)
	}
}

// TestST1360_ACastWithNoTargetIsAccepted: a cast with no target is accepted, spends the slot and the action, holds
// the concentration of the spells that need it and names no creature but the caster. The rule: SRD 5.1, Gate "no
// creature is a target of the spell" and the same for the others.
func TestST1360_ACastWithNoTargetIsAccepted(t *testing.T) {
	t.Parallel()
	for _, c := range noCreatureSpells {
		t.Run(c.spell, func(t *testing.T) {
			t.Parallel()
			a, e := c.fight(t)
			u, ch := c.character(a)
			res := a.mustCast(t, u, e, c.caster, c.spell, slotOfLevel(c.slot), nil, noCastRoll)
			c.checkAccepted(t, a, res, ch)
		})
	}
}

// TestST1360_ACreatureNamedIsRefused: a spell that reaches the caster alone refuses any other target, for a player.
// The rule: no creature is a target of these spells, so naming one is a mistake the app refuses, as it does for
// Arcane Eye and Wall of Force.
func TestST1360_ACreatureNamedIsRefused(t *testing.T) {
	t.Parallel()
	for _, c := range noCreatureSpells {
		t.Run(c.spell, func(t *testing.T) {
			t.Parallel()
			a, e := c.fight(t)
			u, ch := c.character(a)
			// Next to the caster, so that no range (Touch, 10 feet) is what refuses the cast.
			if c.caster == "Druida" {
				a.put(t, "Goblin 1", 2, 6)
			} else {
				a.put(t, "Goblin 1", 2, 4)
			}
			_, err := a.cast(t, u, e, c.caster, c.spell, slotOfLevel(c.slot), a.at(t, "Goblin 1"), noCastRoll)
			wantCode(t, "a creature named for "+c.spell, err, connect.CodeInvalidArgument)
			if !strings.Contains(err.Error(), "reaches the caster alone") {
				t.Errorf("%s refused with %q, want the reason that the spell reaches the caster alone", c.spell, err)
			}
			if got := usedSlots(a.vitals(t, ch), c.slot); got != 0 {
				t.Errorf("%s: a refused cast spent %d slots of level %d", c.spell, got, c.slot)
			}
		})
	}
}
