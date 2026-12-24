package leaktest

import (
	"strings"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Who reads Blindness/Deafness and Hypnotic Pattern (RN-10, RN-22): a deafened creature's condition is its player's and
// the master's, Charmed likewise, why Hypnotic Pattern passed over a creature is the master's, and a hidden target of
// either is no one else's.

const (
	deafenedKey    = "condition:deafened"
	charmImmuneWhy = "imune a ser enfeitiçado"
	labelWizard    = "Bruxo"
)

// holderSheet makes Pensantus a wizard with Acid Splash, Blindness/Deafness and Hypnotic Pattern.
func holderSheet(rt *rollsTable) {
	w, pens := rt.world, rt.pens
	spells := []string{"spell:blindness-deafness", "spell:hypnotic-pattern"}
	wizard := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 14, Intelligence: 16, Wisdom: 10, Charisma: 10}, RaceKey: "race:human",
		Classes:        []*charactersv1.ClassLevel{{ClassKey: "class:wizard", Level: 7}},
		CantripKeys:    []string{"spell:acid-splash"},
		KnownSpellKeys: spells, PreparedSpellKeys: spells, WeaponKeys: []string{dagger},
	}}}
	must(w.ana.characters.UpdateCharacter(rt.t.Context(), rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: pens.GetId(), Revision: pens.GetRevision(), Name: pens.GetName(), Sheet: wizard,
	})))
}

// addWizard brings a wizard of the master's into the fight, hidden: it names a creature no player sees, which a
// player's caster cannot (the master acting for a character is bound by what its player sees).
func (rt *rollsTable) addWizard(t *testing.T) {
	t.Helper()
	w, m := rt.world, rt.master
	spells := []string{"spell:blindness-deafness"}
	npc := must(m.characters.CreateCharacter(t.Context(), rq(&charactersv1.CreateCharacterRequest{
		CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_BOSS, Name: w.secrets.marker("hid-Bruxo"),
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 8, Dexterity: 14, Constitution: 12, Intelligence: 17, Wisdom: 10, Charisma: 10},
			RaceKey:    "race:human", Classes: []*charactersv1.ClassLevel{{ClassKey: "class:wizard", Level: 7}},
			KnownSpellKeys: spells, PreparedSpellKeys: spells,
		}}},
	}))).GetCharacter()
	added := must(m.combat.AddCombatants(t.Context(), rq(&playv1.AddCombatantsRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), IdempotencyKey: newKey(), Participants: []*playv1.Participant{{CharacterId: npc.GetId()}},
	}))).GetEncounter()
	for _, c := range added.GetCombatants() {
		if c.GetCharacterId() == npc.GetId() {
			rt.ids[labelWizard] = c.GetId()
		}
	}
	rt.encounter = added
}

// standAndTurn moves the combatant to the square and passes the turns until it is on turn.
func (rt *rollsTable) standAndTurn(t *testing.T, label string, col, row int32) {
	t.Helper()
	must(rt.master.combat.MoveCombatant(t.Context(), rq(&playv1.MoveCombatantRequest{
		CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), CombatantId: rt.ids[label], IdempotencyKey: newKey(), Col: col, Row: row, Forced: true,
	})))
	rt.toTurn(label)
}

// blind has the master cast Blindness/Deafness for the caster, with the condition picked and every save a 1.
func (rt *rollsTable) blind(t *testing.T, caster, pick string, targets ...string) {
	t.Helper()
	req := &playv1.CastSpellRequest{
		CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), CasterId: rt.ids[caster], SpellKey: "spell:blindness-deafness",
		Slot: &playv1.SpellSlot{Level: 3}, ConditionKey: pick, IdempotencyKey: newKey(),
	}
	faces := make([]int, len(targets))
	for i, label := range targets {
		req.Targets, faces[i] = append(req.Targets, &playv1.SpellTarget{CombatantId: rt.ids[label]}), 1
	}
	rt.dice.ScriptFor(t, 20, faces...)
	must(rt.master.combat.CastSpell(t.Context(), rq(req)))
}

// castHolds has the master cast a deafness on Toren (Pensantus) and on a hidden goblin (the hidden wizard), and,
// for Pensantus, Hypnotic Pattern on the bandit and an animated armor, which it passes over with no roll. Every save is a 1.
func (rt *rollsTable) castHolds(t *testing.T) {
	t.Helper()
	w, m := rt.world, rt.master
	rt.ids["Armadura"] = must(m.combat.AddMonsters(t.Context(), rq(&playv1.AddMonstersRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), IdempotencyKey: newKey(), CreatureKey: "monster:animated-armor", Count: 1,
		Name: w.secrets.public("vis-Armadura"), Hidden: new(false),
	}))).GetCombatantIds()[0]
	for label, sq := range map[string][2]int32{labelToren: {4, 9}, labelPens: {6, 9}, "EscondidoB": {8, 9}, "Bandido": {8, 10}, "Armadura": {9, 10}} {
		must(m.combat.MoveCombatant(t.Context(), rq(&playv1.MoveCombatantRequest{
			CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CombatantId: rt.ids[label], IdempotencyKey: newKey(), Col: sq[0], Row: sq[1], Forced: true,
		})))
	}
	rt.addWizard(t)
	rt.standAndTurn(t, labelWizard, 9, 9)
	rt.blind(t, labelWizard, deafenedKey, "EscondidoB")
	rt.standAndTurn(t, labelPens, 6, 9)
	rt.blind(t, labelPens, deafenedKey, labelToren)
	// The Pattern is another turn of Pensantus's: one spell of a slot each turn.
	rt.standAndTurn(t, labelWizard, 2, 9)
	rt.toTurn(labelPens)
	rt.dice.ScriptFor(t, 20, 1)
	must(m.combat.CastSpell(t.Context(), rq(&playv1.CastSpellRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CasterId: rt.ids[labelPens], SpellKey: "spell:hypnotic-pattern",
		Slot: &playv1.SpellSlot{Level: 3}, IdempotencyKey: newKey(),
		Targets: []*playv1.SpellTarget{{CombatantId: rt.ids["Bandido"]}, {CombatantId: rt.ids["Armadura"]}},
	})))
}

func TestADeafenedOrCharmedCreatureAndWhyHypnoticPatternPassedOverOneReachOnlyWhoMayReadThem(t *testing.T) {
	rt := newRollsTableWith(t, holderSheet)
	w, m := rt.world, rt.master
	rt.buildRows()
	rt.encounter = rt.encounterOf(m)
	third := w.newPerson("Duda")
	w.join(false, third)
	rt.castHolds(t)
	read := func(p *person) string { return rt.asText(t, rt.logOf(p)) + rt.asText(t, rt.encounterOf(p)) }
	master := read(m)
	for _, needle := range []string{deafenedKey, charmedKey, charmImmuneWhy} {
		if !strings.Contains(master, needle) {
			t.Fatalf("the master reads no %q: the needle is unreachable", needle)
		}
	}
	screen := rt.asText(t, must(m.screen.GetTableScreen(t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign}))))
	caio := read(rt.caio)
	if !strings.Contains(caio, deafenedKey) {
		t.Error("the deafened character's player does not read the condition")
	}
	for who, tc := range map[string]struct {
		text    string
		needles []string
	}{
		"the deafened character's player": {caio, []string{charmedKey, charmImmuneWhy}},
		"the caster's player":             {read(rt.ana), []string{deafenedKey, charmedKey, charmImmuneWhy}},
		"a third player":                  {read(third), []string{deafenedKey, charmedKey, charmImmuneWhy}},
		"the table screen":                {screen, []string{deafenedKey, charmedKey, charmImmuneWhy}},
	} {
		for _, needle := range tc.needles {
			if strings.Contains(tc.text, needle) {
				t.Errorf("%s reads %q", who, needle)
			}
		}
	}
	rt.ask(t, "a deafness, a Hypnotic Pattern and a creature it passed over")
}
