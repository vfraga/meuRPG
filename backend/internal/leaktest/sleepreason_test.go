package leaktest

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Why Sleep passed over a creature (RN-10, RN-20). Fey Ancestry is the master's and the elf's own player's: the caster's
// player reads another player's elf exactly as a creature the pool did not reach, and the table screen reads nothing.

const feyWords = "Vantagem em testes de resistência contra ficar enfeitiçado; magia não faz você dormir."

// sleepAtAnElfSheets makes Toren an elf and Pensantus a wizard with Sleep.
func sleepAtAnElfSheets(rt *rollsTable) {
	w, ctx := rt.world, rt.t.Context()
	toren, pens := w.toren, w.pens
	full := toren.GetSheet().GetFull()
	// A new sheet: the picks of the old race are not the elf's.
	elf := &charactersv1.FullSheet{BaseScores: full.GetBaseScores(), RaceKey: "race:elf", Classes: full.GetClasses(), WeaponKeys: full.GetWeaponKeys()}
	must(w.caio.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: toren.GetId(), Revision: toren.GetRevision(), Name: toren.GetName(),
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: elf}},
	})))
	wizard := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 14, Intelligence: 16, Wisdom: 10, Charisma: 10}, RaceKey: "race:human",
		Classes:        []*charactersv1.ClassLevel{{ClassKey: "class:wizard", Level: 7}},
		KnownSpellKeys: []string{"spell:sleep"}, PreparedSpellKeys: []string{"spell:sleep"}, WeaponKeys: []string{dagger},
	}}}
	must(w.ana.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: pens.GetId(), Revision: pens.GetRevision(), Name: pens.GetName(), Sheet: wizard,
	})))
}

// sleepLines are the lines p reads of the cast on the elf and on the bandit, without what names them.
func (rt *rollsTable) sleepLines(t *testing.T, p *person) (elf, bandit *playv1.CombatLogSpellTarget) {
	t.Helper()
	for _, r := range rt.logOf(p).GetRounds() {
		for _, en := range r.GetEntries() {
			for _, tg := range en.GetSpell().GetTargets() {
				clone := proto.CloneOf(tg)
				clone.TargetId, clone.TargetLabel = "", ""
				switch tg.GetTargetId() {
				case rt.ids[labelToren]:
					elf = clone
				case rt.ids["Bandido"]:
					bandit = clone
				}
			}
		}
	}
	if elf == nil || bandit == nil {
		t.Fatalf("%s reads no line of the cast on both", p.name)
	}
	return elf, bandit
}

func TestWhySleepPassedOverAnElfIsTheMastersAndTheElfsPlayers(t *testing.T) {
	rt := newRollsTableWith(t, sleepAtAnElfSheets)
	w, m, caio, ana := rt.world, rt.master, rt.caio, rt.ana
	rt.buildRows()
	rt.encounter = rt.encounterOf(m)
	for label, col := range map[string]int32{labelToren: 8, "Bandido": 9} {
		must(m.combat.MoveCombatant(t.Context(), rq(&playv1.MoveCombatantRequest{
			CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CombatantId: rt.ids[label], IdempotencyKey: newKey(), Col: col, Row: 5, Forced: true,
		})))
	}
	rt.toTurn(labelPens)
	// The pool is typed as its least, 5: the bandit does not fit, and the elf is passed over.
	res := must(ana.combat.CastSpell(t.Context(), rq(&playv1.CastSpellRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CasterId: rt.ids[labelPens], SpellKey: "spell:sleep", Slot: &playv1.SpellSlot{Level: 1},
		Targets: []*playv1.SpellTarget{{CombatantId: rt.ids[labelToren]}, {CombatantId: rt.ids["Bandido"]}}, IdempotencyKey: newKey(),
		Area: &playv1.CastSpellRequest_Origin{Origin: &playv1.SpellOrigin{Col: 9, Row: 5}},
		Roll: &playv1.CastSpellRequest_PoolSum{PoolSum: 5},
	})))
	for _, got := range res.GetCast().GetTargets() {
		if got.GetNoEffectReasonMaster() != "" {
			t.Errorf("Ana reads %v, want no reason about another player's creature", got)
		}
	}
	if elf, _ := rt.sleepLines(t, m); elf.GetNoEffectReason() != feyWords {
		t.Errorf("the master reads %q, want the trait's words", elf.GetNoEffectReason())
	}
	if elf, _ := rt.sleepLines(t, caio); elf.GetNoEffectReason() != feyWords {
		t.Errorf("the elf's player reads %q, want the trait's words", elf.GetNoEffectReason())
	}
	if elf, bandit := rt.sleepLines(t, ana); !proto.Equal(elf, bandit) {
		t.Errorf("the caster's player reads %v for the elf and %v for the creature not reached, want the same", elf, bandit)
	}
	screen, err := protojson.Marshal(must(m.screen.GetTableScreen(t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign}))))
	if err != nil {
		t.Fatalf("marshal the table screen: %v", err)
	}
	if strings.Contains(string(screen), feyWords) {
		t.Error("the table screen carries why Sleep passed over the elf")
	}
	rt.ask(t, "Sleep passed over an elf")
}
