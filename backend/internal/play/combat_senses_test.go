package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The senses of a bestiary NPC in combat (#1044, SRD 5.1 "Senses" and "Blinded"). These tests need
// the database (MEURPG_TEST_DATABASE_URL). The cave is the one of combat_move_test.go: Toren is on
// turn at (6, 7) and the creatures stand beside him.

// beast is a bestiary NPC and where it stands.
type beast struct {
	label, key string
	col, row   int32
}

// bestiaryNPC creates an NPC from the creature, as the master.
func (c *cave) bestiaryNPC(t *testing.T, key, name string) *charactersv1.Character {
	t.Helper()
	res, err := c.master.characters.CreateNpcFromCreature(t.Context(), connect.NewRequest(&charactersv1.CreateNpcFromCreatureRequest{
		CampaignId: c.campaignID, CreatureKey: key, Name: name, Kind: charactersv1.CharacterKind_CHARACTER_KIND_MINION, IdempotencyKey: newKey(),
	}))
	if err != nil {
		t.Fatalf("CreateNpcFromCreature(%s) error = %v", key, err)
	}
	return res.Msg.GetCharacter()
}

// bestiaryFight starts the combat with Toren first, then Pensantus, Brisa and the creatures.
func (c *cave) bestiaryFight(t *testing.T, theatre bool, beasts ...beast) *playv1.Encounter {
	t.Helper()
	p := plan{players: map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 1}, theatre: theatre}
	if !theatre {
		p.at = map[string][2]int32{"Toren": {6, 7}, "Pensantus": {5, 8}, "Brisa": {4, 7}}
	}
	for _, b := range beasts {
		p.npcs = append(p.npcs, &playv1.Participant{CharacterId: c.bestiaryNPC(t, b.key, b.label).GetId()})
		p.npcRolls = append(p.npcRolls, 2)
		p.reveal = append(p.reveal, b.label)
		if !theatre {
			p.at[b.label] = [2]int32{b.col, b.row}
		}
	}
	return c.start(t, p)
}

// offeredTo lists, sorted, the reactors the master reads an offer for.
func (c *cave) offeredTo(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, o := range c.offersOf(t, c.master) {
		out = append(out, o.GetReactorLabel())
	}
	slices.Sort(out)
	return out
}

func (c *cave) wantOffered(t *testing.T, what string, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := c.offeredTo(t); !slices.Equal(got, want) {
		t.Errorf("%s: offers to %v, want %v", what, got, want)
	}
}

// walkAway moves Toren out of the reach of the creatures beside him.
func (c *cave) walkAway(t *testing.T) {
	t.Helper()
	c.moveOffering(t, "Toren", 4, 6)
}

// darkCave is the fog cave with every light out.
func darkCave(t *testing.T, c *cave) *fogCave {
	t.Helper()
	f := newFogCaveWith(t, c)
	f.torch(t, false)
	return f
}

// senseCase is one creature beside Toren, the conditions it carries, and whether it is offered the
// attack when he walks away.
type senseCase struct {
	name, key  string
	conditions []string
	want       bool
}

// runSense runs one case, in the dark or not.
func runSense(t *testing.T, dark bool, tc senseCase) {
	t.Helper()
	c := newCave(t)
	if dark {
		c = darkCave(t, c).cave
	}
	e := c.bestiaryFight(t, false, beast{"Vigia", tc.key, 7, 7})
	if len(tc.conditions) > 0 {
		c.setConditions(t, e, "Vigia", tc.conditions...)
	}
	c.walkAway(t)
	var want []string
	if tc.want {
		want = []string{"Vigia"}
	}
	c.wantOffered(t, tc.name, want...)
}

func runSenses(t *testing.T, dark bool, cases []senseCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runSense(t, dark, tc)
		})
	}
}

// Darkvision sees in the dark; a creature without any sense does not.
func TestABestiaryNPCSeesInTheDarkWithItsDarkvision(t *testing.T) {
	t.Parallel()
	runSenses(t, true, []senseCase{
		{name: "an orc has darkvision", key: "monster:orc", want: true},
		{name: "a bandit has none", key: "monster:bandit"},
	})
}

// Blindsight stands in for the eyes of a blinded creature; darkvision and truesight do not.
func TestABlindedBestiaryNPCReactsWithBlindsightOnly(t *testing.T) {
	t.Parallel()
	blind := []string{"condition:blinded"}
	runSenses(t, false, []senseCase{
		{name: "blindsight", key: "monster:giant-bat", conditions: blind, want: true},
		{name: "darkvision only", key: "monster:orc", conditions: blind},
		{name: "truesight only", key: "monster:pit-fiend", conditions: blind},
	})
}

// SRD 5.1: Echolocation and Blind Senses take the blindsight away while the creature is deafened.
func TestADeafenedEcholocatorLosesItsBlindsight(t *testing.T) {
	t.Parallel()
	deaf := []string{"condition:deafened"}
	runSenses(t, true, []senseCase{
		{name: "a giant bat that hears", key: "monster:giant-bat", want: true},
		{name: "a deafened giant bat", key: "monster:giant-bat", conditions: deaf},
		{name: "a grimlock that hears", key: "monster:grimlock", want: true},
		{name: "a deafened grimlock", key: "monster:grimlock", conditions: deaf},
	})
}

// The range of a sense is measured on a map: the master's hand offer asks the same answer (B5, B10).
func TestTheHandOfferMeasuresTheRangeOfABlindedReactorsBlindsight(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	e := c.bestiaryFight(t, false, beast{"Perto", "monster:giant-bat", 12, 7}, beast{"Longe", "monster:giant-bat", 21, 7}) // 30 ft and 75 ft from Toren
	c.setConditions(t, e, "Perto", "condition:blinded")
	c.setConditions(t, e, "Longe", "condition:blinded")
	_, err := c.offer(t, c.master, e, "Toren", "Longe")
	wantBlockedBy(t, "offer beyond the blindsight", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_OPPORTUNITY)
	c.mustOffer(t, e, "Toren", "Perto")
}

// Without a map a blinded creature with blindsight may be offered the attack; one with none may not.
func TestTheHandOfferWithoutAMapTakesABlindedReactorWithBlindsight(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	e := c.bestiaryFight(t, true, beast{label: "Morcego", key: "monster:giant-bat"}, beast{label: "Orc", key: "monster:orc"})
	c.setConditions(t, e, "Morcego", "condition:blinded")
	c.setConditions(t, e, "Orc", "condition:blinded")
	_, err := c.offer(t, c.master, e, "Toren", "Orc")
	wantBlockedBy(t, "offer to a blinded orc", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_OPPORTUNITY)
	c.mustOffer(t, e, "Toren", "Morcego")
}

// An offer that waits is not dropped when its reactor is blinded and still senses the mover.
func TestAPendingOfferStaysWhileItsBlindedReactorSensesTheMover(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	e := c.bestiaryFight(t, false, beast{"Morcego", "monster:giant-bat", 7, 7}, beast{"Orc", "monster:orc", 6, 6})
	c.walkAway(t)
	c.wantOffered(t, "before", "Morcego", "Orc")
	c.setConditions(t, e, "Morcego", "condition:blinded")
	c.setConditions(t, e, "Orc", "condition:blinded")
	c.wantOffered(t, "both blinded", "Morcego")
}

// SRD 5.1, "Tremorsense": it feels what touches the ground, so a blinded creature with it reacts to a
// walker and not to a flier. The mover is an NPC and the watcher is on the party's side.
func TestTremorsenseFeelsAWalkerAndNotAFlier(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, watcher, mover string
		want                 bool
	}{
		{"an ankheg and a walker", "monster:ankheg", "monster:orc", true},
		{"a bulette and a walker", "monster:bulette", "monster:orc", true},
		{"an ankheg and a flier", "monster:ankheg", "monster:giant-eagle", false},
		{"no sense and a walker", "monster:orc", "monster:orc", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runTremor(t, tc.watcher, tc.mover, tc.want)
		})
	}
}

func runTremor(t *testing.T, watcher, mover string, want bool) {
	t.Helper()
	westOf := int32(8) // a 2 x 2 watcher stands one square farther west than a Medium one
	if watcher == "monster:orc" {
		westOf = 9
	}
	c := newCave(t)
	e := c.start(t, plan{
		npcs: []*playv1.Participant{
			{CharacterId: c.bestiaryNPC(t, mover, "Alvo").GetId()}, {CharacterId: c.bestiaryNPC(t, watcher, "Vigia").GetId()},
		},
		npcRolls: []int{20, 2},
		players:  map[string]int32{"Toren": 5, "Pensantus": 4, "Brisa": 3},
		reveal:   []string{"Alvo", "Vigia"},
		at:       map[string][2]int32{"Toren": {1, 7}, "Pensantus": {2, 7}, "Brisa": {3, 7}, "Vigia": {westOf, 7}, "Alvo": {10, 7}},
	})
	c.side(t, "Vigia", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	c.setConditions(t, e, "Vigia", "condition:blinded")
	c.passTo(t, e, "Alvo")
	c.moveOffering(t, "Alvo", 12, 7)
	var offered []string
	if want {
		offered = []string{"Vigia"}
	}
	c.wantOffered(t, mover+" leaving "+watcher, offered...)
}

// SRD 5.1, "Tremorsense" and "Mounted Combat": a pair is in the air when its mount is, whatever the speeds of its rider, so
// a blinded creature with tremorsense feels neither of a pair on a flying mount and both of a pair on a walking one.
func TestTremorsenseFeelsAPairByItsMount(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, mount string
		want        bool
	}{
		{"a walking mount", "monster:riding-horse", true},
		{"a flying mount", "monster:griffon", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runPairTremor(t, tc.mount, tc.want)
		})
	}
}

// runPairTremor has an orc on the mount leave the reach of a blinded bulette.
func runPairTremor(t *testing.T, mount string, want bool) {
	t.Helper()
	c := newCave(t)
	e := c.start(t, plan{
		npcs: []*playv1.Participant{
			{CharacterId: c.bestiaryNPC(t, "monster:orc", "Alvo").GetId()},
			{CharacterId: c.bestiaryNPC(t, mount, "Montaria").GetId()},
			{CharacterId: c.bestiaryNPC(t, "monster:bulette", "Vigia").GetId()},
		},
		npcRolls: []int{20, 19, 2},
		players:  map[string]int32{"Toren": 5, "Pensantus": 4, "Brisa": 3},
		reveal:   []string{"Alvo", "Montaria", "Vigia"},
		at:       map[string][2]int32{"Toren": {1, 7}, "Pensantus": {2, 7}, "Brisa": {3, 7}, "Vigia": {8, 7}, "Montaria": {10, 7}, "Alvo": {12, 8}},
	})
	c.side(t, "Vigia", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	c.setConditions(t, e, "Vigia", "condition:blinded")
	c.sitOn(t, "Alvo", "Montaria")
	c.passTo(t, e, "Montaria")
	c.moveOffering(t, "Montaria", 14, 7)
	var offered []string
	if want {
		offered = []string{"Vigia"}
	}
	c.wantOffered(t, "an orc on a "+mount+" leaving the bulette", offered...)
}

// Devil's Sight (SRD 5.1): a devil sees within its darkvision in magical Darkness, whether it stands in
// it or looks into it; plain darkvision does not.
func TestADevilSeesInMagicalDarkness(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, key string
		origin    int32 // the column of the Darkness, on row 7
		inside    bool  // the creature at (7, 7) stands in it
		want      bool
	}{
		{"an imp inside", "monster:imp", 7, true, true},
		{"an imp looking in", "monster:imp", 3, false, true},
		{"an orc inside", "monster:orc", 7, true, false},
		{"an orc looking in", "monster:orc", 3, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runDarkness(t, tc.key, tc.origin, tc.inside, tc.want)
		})
	}
}

func runDarkness(t *testing.T, key string, origin int32, inside, want bool) {
	t.Helper()
	c := darkCave(t, obscureCave(t)).cave
	e := c.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: c.bestiaryNPC(t, key, "Vigia").GetId()}},
		npcRolls: []int{2},
		players:  map[string]int32{"Pensantus": 20, "Toren": 15, "Brisa": 1},
		reveal:   []string{"Vigia"},
		at:       map[string][2]int32{"Toren": {6, 7}, "Pensantus": {12, 7}, "Brisa": {3, 8}, "Vigia": {7, 7}},
	})
	c.mustCastArea(t, c.ana, "Pensantus", darknessKey, slotOfLevel(2), at(origin, 7), nil)
	zone := c.oneZone(t, c.master, darknessKey)
	if !zoneHas(zone, 6, 7) || zoneHas(zone, 7, 7) != inside {
		t.Fatalf("the Darkness at %d,7 covers Toren %v and the creature %v, want true and %v", origin, zoneHas(zone, 6, 7), zoneHas(zone, 7, 7), inside)
	}
	c.passTo(t, e, "Toren")
	c.walkAway(t)
	var offered []string
	if want {
		offered = []string{"Vigia"}
	}
	c.wantOffered(t, key, offered...)
}

// windowCase is a creature that may answer Pensantus's cast, and the condition each of them carries.
type windowCase struct {
	name, key, label    string
	onCaster, onReactor string
	outlined, want      bool
}

func runWindow(t *testing.T, tc windowCase) {
	t.Helper()
	a, e := monsterFight(t, tc.key, tc.label)
	if tc.onCaster != "" {
		a.setConditions(t, e, "Pensantus", tc.onCaster)
	}
	if tc.onReactor != "" {
		a.setConditions(t, e, tc.label, tc.onReactor)
	}
	if tc.outlined {
		a.mustAddEffect(t, e, "spell:faerie-fire", []string{"Pensantus"}, a.rounds(t, 10, "Pensantus"))
	}
	a.pensantusTurn(t, e)
	if _, err := a.castMissile(t, e); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	if got := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL) != nil; got != tc.want {
		t.Errorf("Counterspell offered = %v, want %v", got, tc.want)
	}
}

// The reaction windows ask the same eyes: the lich has truesight (and no blindsight), the mage no
// sense at all. Pensantus's cast opens a Counterspell window for who sees him.
func TestTheCounterspellWindowAsksTheReactorsSenses(t *testing.T) {
	t.Parallel()
	const invisible, blinded = "condition:invisible", "condition:blinded"
	for _, tc := range []windowCase{
		{name: "a lich sees an invisible caster with truesight", key: "monster:lich", label: "Lich", onCaster: invisible, want: true},
		{name: "a mage does not see an invisible caster", key: mageKey, label: "Mago", onCaster: invisible},
		{name: "a blinded lich: truesight does not help", key: "monster:lich", label: "Lich", onReactor: blinded},
		{name: "a mage sees an outlined invisible caster", key: mageKey, label: "Mago", onCaster: invisible, outlined: true, want: true},
		{name: "a mage sees a visible caster", key: mageKey, label: "Mago", want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runWindow(t, tc)
		})
	}
}
