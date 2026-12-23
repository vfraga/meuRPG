package leaktest

import (
	"slices"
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
)

// holderSheet makes Pensantus a wizard with Blindness/Deafness and Hypnotic Pattern.
func holderSheet(rt *rollsTable) {
	w, pens := rt.world, rt.pens
	spells := []string{"spell:blindness-deafness", "spell:hypnotic-pattern"}
	wizard := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 14, Intelligence: 16, Wisdom: 10, Charisma: 10}, RaceKey: "race:human",
		Classes:        []*charactersv1.ClassLevel{{ClassKey: "class:wizard", Level: 7}},
		KnownSpellKeys: spells, PreparedSpellKeys: spells, WeaponKeys: []string{dagger},
	}}}
	must(w.ana.characters.UpdateCharacter(rt.t.Context(), rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: pens.GetId(), Revision: pens.GetRevision(), Name: pens.GetName(), Sheet: wizard,
	})))
}

// cubeAt is a point whose 30 ft cube holds exactly the creatures of the labels, as the server's preview answers.
func (rt *rollsTable) cubeAt(t *testing.T, labels ...string) *playv1.SpellOrigin {
	t.Helper()
	for row := range rt.encounter.GetGridRows() {
		for col := range rt.encounter.GetGridColumns() {
			origin := &playv1.SpellOrigin{Col: col, Row: row}
			res, err := rt.master.combat.PreviewSpellArea(t.Context(), rq(&playv1.PreviewSpellAreaRequest{
				CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), CasterId: rt.ids[labelPens], SpellKey: "spell:hypnotic-pattern",
				Slot: &playv1.SpellSlot{Level: 3}, Area: &playv1.PreviewSpellAreaRequest_Origin{Origin: origin},
			}))
			if err != nil || len(res.Msg.GetTargets()) != len(labels) {
				continue
			}
			held := 0
			for _, tg := range res.Msg.GetTargets() {
				if slices.ContainsFunc(labels, func(l string) bool { return rt.ids[l] == tg.GetCombatantId() }) {
					held++
				}
			}
			if held == len(labels) {
				return origin
			}
		}
	}
	t.Fatalf("no point reaches exactly %v", labels)
	return nil
}

// castHolds has the master cast, for Pensantus, a deafness on Toren and a hidden goblin, and Hypnotic Pattern on the
// bandit, the hidden goblin and an animated armor, which it passes over. Every save is a 1.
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
	rt.toTurn(labelPens)
	rt.dice.ScriptFor(t, 20, 1, 1, 1, 1, 1)
	must(m.combat.CastSpell(t.Context(), rq(&playv1.CastSpellRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CasterId: rt.ids[labelPens], SpellKey: "spell:blindness-deafness",
		Slot: &playv1.SpellSlot{Level: 3}, ConditionKey: deafenedKey, IdempotencyKey: newKey(),
		Targets: []*playv1.SpellTarget{{CombatantId: rt.ids[labelToren]}, {CombatantId: rt.ids["EscondidoB"]}},
	})))
	held := []string{"Bandido", "EscondidoB", "Armadura"}
	must(m.combat.CastSpell(t.Context(), rq(&playv1.CastSpellRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CasterId: rt.ids[labelPens], SpellKey: "spell:hypnotic-pattern",
		Slot: &playv1.SpellSlot{Level: 3}, IdempotencyKey: newKey(),
		Targets: []*playv1.SpellTarget{{CombatantId: rt.ids["Bandido"]}, {CombatantId: rt.ids["EscondidoB"]}, {CombatantId: rt.ids["Armadura"]}},
		Area:    &playv1.CastSpellRequest_Origin{Origin: rt.cubeAt(t, held...)},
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
