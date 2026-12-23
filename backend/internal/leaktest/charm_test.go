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
	// A player who owns neither the charmed character nor the caster.
	third := w.newPerson("Duda")
	w.join(false, third)
	watchers := map[*person]*streamWatcher{m: w.watchStream(m), rt.ana: w.watchStream(rt.ana), rt.caio: w.watchStream(rt.caio), third: w.watchStream(third)}
	rt.putCharms(t)
	rt.wantCharmsReadByTheirReaders(t, third)
	rt.wantNoCharmWords(t, third)
	rt.wantNoCharmWordsLive(t, watchers, third)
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
func (rt *rollsTable) wantCharmsReadByTheirReaders(t *testing.T, third *person) {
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
	if rt.charmOn(third, labelToren) || rt.charmOn(third, "Bandido") {
		t.Error("a player with no part in it reads a charm")
	}
}

// wantNoCharmWords checks the words of a charm and of the passed-over reason in what each may not read: the caster's
// player's log and combat, the other players' logs and combats and the table screen. The master reads all of them, so
// that a missing needle is not a needle nobody could read.
func (rt *rollsTable) wantNoCharmWords(t *testing.T, third *person) {
	t.Helper()
	all := []string{charmedKey, charmedTag, whyNotHuman}
	master := rt.asText(t, rt.logOf(rt.master)) + rt.asText(t, rt.encounterOf(rt.master))
	for _, needle := range all {
		if !strings.Contains(master, needle) {
			t.Fatalf("the master reads no %q: the needle is unreachable", needle)
		}
	}
	screen := rt.asText(t, must(rt.master.screen.GetTableScreen(t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: rt.campaign}))))
	for _, read := range []struct {
		who, text string
		needles   []string
	}{
		{"the caster's player", rt.asText(t, rt.logOf(rt.ana)) + rt.asText(t, rt.encounterOf(rt.ana)), all},
		{"the charmed character's player", rt.asText(t, rt.logOf(rt.caio)) + rt.asText(t, rt.encounterOf(rt.caio)), []string{whyNotHuman}},
		{"a third player", rt.asText(t, rt.logOf(third)) + rt.asText(t, rt.encounterOf(third)), all},
		{"the table screen", screen, all},
	} {
		for _, needle := range read.needles {
			if strings.Contains(read.text, needle) {
				t.Errorf("%s reads %q", read.who, needle)
			}
		}
	}
}

// wantNoCharmWordsLive looks for the same words in the live events the charms sent, up to a line the master says after.
func (rt *rollsTable) wantNoCharmWordsLive(t *testing.T, watchers map[*person]*streamWatcher, third *person) {
	t.Helper()
	at := rt.fence(t, rt.master, watchers, "depois do encanto")
	for p, needles := range map[*person][]string{
		rt.ana: {charmedKey, charmedTag, whyNotHuman}, third: {charmedKey, charmedTag, whyNotHuman}, rt.caio: {whyNotHuman},
	} {
		for _, ev := range watchers[p].since(0)[:at[p]] {
			text := rt.asText(t, ev)
			for _, needle := range needles {
				if strings.Contains(text, needle) {
					t.Errorf("%s's live event %s holds %q", p.name, eventCase(ev), needle)
				}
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
