package leaktest

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Who reads a charm (RN-10, RN-22). Charmed shows nothing outside: a player's character's is its player's and the
// master's, a monster's is the master's, and why a charm passed over a creature is the master's.

const (
	charmedKey  = "condition:charmed"
	charmedTag  = "saberá que foi enfeitiçado"
	whyNotHuman = "alvo não é humanoide"
)

// charmerSheet makes Pensantus a bard with Charm Person.
func charmerSheet(rt *rollsTable) {
	w, pens := rt.world, rt.pens
	bard := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 16}, RaceKey: "race:human",
		Classes:        []*charactersv1.ClassLevel{{ClassKey: "class:bard", Level: 5}},
		KnownSpellKeys: []string{"spell:charm-person"}, PreparedSpellKeys: []string{"spell:charm-person"}, WeaponKeys: []string{dagger},
	}}}
	must(w.ana.characters.UpdateCharacter(rt.t.Context(), rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: pens.GetId(), Revision: pens.GetRevision(), Name: pens.GetName(), Sheet: bard,
	})))
}

// charmOn is whether p reads the combatant charmed, by its conditions or its effects.
func (rt *rollsTable) charmOn(p *person, label string) bool {
	for _, c := range rt.encounterOf(p).GetCombatants() {
		if c.GetId() == rt.ids[label] {
			return slices.Contains(c.GetConditions(), charmedKey) || len(c.GetEffects()) != 0
		}
	}
	return false
}

func TestACharmAndWhyItPassedOverACreatureReachOnlyWhoMayReadThem(t *testing.T) {
	rt := newRollsTableWith(t, charmerSheet)
	w, m := rt.world, rt.master
	rt.buildRows()
	rt.encounter = rt.encounterOf(m)
	for label, col := range map[string]int32{"Lobo": 7, labelToren: 8, "Bandido": 9} {
		must(m.combat.MoveCombatant(t.Context(), rq(&playv1.MoveCombatantRequest{
			CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CombatantId: rt.ids[label], IdempotencyKey: newKey(), Col: col, Row: 5, Forced: true,
		})))
	}
	rt.toTurn(labelPens)
	rt.putCharms(t)
	rt.wantCharmsReadByTheirReaders(t)
	rt.wantNoCharmWords(t)
	rt.ask(t, "a charm and a creature it passed over")
}

// putCharms charms a character and a monster by the master's own effect, so that no save decides the test, and casts
// Charm Person on a beast, which it passes over whatever the save.
func (rt *rollsTable) putCharms(t *testing.T) {
	t.Helper()
	w, m, ana := rt.world, rt.master, rt.ana
	must(m.lasting.AddLastingEffect(t.Context(), rq(&playv1.AddLastingEffectRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: "spell:charm-person",
		TargetIds: []string{rt.ids[labelToren], rt.ids["Bandido"]}, CasterId: rt.ids[labelPens],
	})))
	res := must(ana.combat.CastSpell(t.Context(), rq(&playv1.CastSpellRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CasterId: rt.ids[labelPens], SpellKey: "spell:charm-person", Slot: &playv1.SpellSlot{Level: 1},
		Targets: []*playv1.SpellTarget{{CombatantId: rt.ids["Lobo"]}}, IdempotencyKey: newKey(),
	})))
	for _, got := range res.GetCast().GetTargets() {
		if got.GetNoEffectReasonMaster() != "" {
			t.Errorf("the caster's player reads %v, want no reason", got)
		}
	}
}

// wantCharmsReadByTheirReaders checks who reads each charm on its creature.
func (rt *rollsTable) wantCharmsReadByTheirReaders(t *testing.T) {
	t.Helper()
	m, ana, caio := rt.master, rt.ana, rt.caio
	for _, label := range []string{labelToren, "Bandido"} {
		if !rt.charmOn(m, label) {
			t.Fatalf("the master reads no charm on %s: the needle is unreachable", label)
		}
	}
	if !rt.charmOn(caio, labelToren) {
		t.Error("the charmed character's player reads no charm")
	}
	if rt.charmOn(ana, labelToren) || rt.charmOn(ana, "Bandido") || rt.charmOn(caio, "Bandido") {
		t.Error("a player reads a charm that is not their character's")
	}
}

// wantNoCharmWords checks the words of a charm and of the passed-over reason in what each may not read: the caster's
// player's log and combat, the other player's log and the table screen.
func (rt *rollsTable) wantNoCharmWords(t *testing.T) {
	t.Helper()
	screen := rt.asText(t, must(rt.master.screen.GetTableScreen(t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: rt.campaign}))))
	for _, read := range []struct {
		who, text string
		needles   []string
	}{
		{"the caster's player", rt.asText(t, rt.logOf(rt.ana)) + rt.asText(t, rt.encounterOf(rt.ana)), []string{charmedKey, charmedTag, whyNotHuman}},
		{"another player", rt.asText(t, rt.logOf(rt.caio)), []string{whyNotHuman}},
		{"the table screen", screen, []string{charmedKey, charmedTag, whyNotHuman}},
	} {
		for _, needle := range read.needles {
			if strings.Contains(read.text, needle) {
				t.Errorf("%s reads %q", read.who, needle)
			}
		}
	}
}

func (rt *rollsTable) asText(t *testing.T, m proto.Message) string {
	t.Helper()
	b, err := protojson.Marshal(m)
	if err != nil {
		t.Fatalf("marshal what was read: %v", err)
	}
	return string(b)
}
