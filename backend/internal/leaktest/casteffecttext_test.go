package leaktest

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// TestTheLineOfACastsResultIsTheTargetsAndTheMastersOnly: an NPC druid on the stage casts Barkskin on Caio's
// character outside a combat. The line that says the number is the master's and the target's player's (the caster is
// an NPC, so no player cast it). Ana reads the cast and no line (RN-20).
func TestTheLineOfACastsResultIsTheTargetsAndTheMastersOnly(t *testing.T) {
	w := newWorld(t)
	ctx := t.Context()
	const line = "CA mínima 16 por até 1 hora."
	sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 12, Constitution: 12, Intelligence: 10, Wisdom: 16, Charisma: 10}, RaceKey: "race:human",
		Classes:           []*charactersv1.ClassLevel{{ClassKey: "class:druid", Level: 3}},
		PreparedSpellKeys: []string{"spell:barkskin"},
	}}}
	druid := must(w.master.characters.CreateCharacter(ctx, rq(&charactersv1.CreateCharacterRequest{
		CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, Name: w.secrets.public("druid-name"), Sheet: sheet,
	}))).GetCharacter()
	must(w.master.play.PutOnStage(ctx, rq(&playv1.PutOnStageRequest{CampaignId: w.campaign, CharacterId: druid.GetId()})))
	cast := must(w.master.casting.CastSpellOutsideCombat(ctx, rq(&playv1.CastSpellOutsideCombatRequest{
		CampaignId: w.campaign, CasterCharacterId: druid.GetId(), SpellKey: "spell:barkskin", Slot: &playv1.SpellSlot{Level: 2},
		TargetIds: []string{w.toren.GetId()}, IdempotencyKey: newKey(),
	}))).GetCast()
	w.secrets.add(&canary{needle: line, kind: "cast-line", readers: names([]*person{w.caio})})
	for p, want := range map[*person]string{w.master: line, w.caio: line, w.ana: ""} {
		if got := w.castLine(p, cast.GetId()); got != want {
			t.Errorf("%s reads %q, want %q", p.name, got, want)
		}
		if p == w.master {
			continue // the sweep looks for what a player must not read
		}
		list := p.call(playv1connect.CastingServiceListSpellCastsProcedure, &playv1.ListSpellCastsRequest{CampaignId: w.campaign})
		for _, found := range w.inspect(p, list, nil) {
			t.Errorf("%s: %s", p.name, found)
		}
	}
}

// castLine is the line of the first target of a cast, as p reads it in the session's casts.
func (w *world) castLine(p *person, id string) string {
	w.t.Helper()
	casts := must(p.casting.ListSpellCasts(w.t.Context(), rq(&playv1.ListSpellCastsRequest{CampaignId: w.campaign})))
	for _, c := range append(casts.GetLog(), casts.GetActive()...) {
		if c.GetId() == id {
			return c.GetTargets()[0].GetEffectTextPt()
		}
	}
	w.t.Fatalf("%s does not read the cast", p.name)
	return ""
}
