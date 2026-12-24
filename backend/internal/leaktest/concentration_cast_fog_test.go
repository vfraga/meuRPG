package leaktest

import (
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A cast a combat carries is concentrated on, for a reader who does not own its caster, only while they see the caster's
// combatant on the fog map (RN-10).

// carriedNPCCast has a wizard of the master's, on the stage, cast Detect Magic outside a combat and starts a second one with
// the wizard on the party's side. It returns the world, the wizard's combatant and the cast.
func carriedNPCCast(t *testing.T) (*world, *playv1.Combatant, string) {
	t.Helper()
	w := newWorld(t)
	ctx, m := t.Context(), w.master
	must(m.combat.EndEncounter(ctx, rq(&playv1.EndEncounterRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey()})))
	sheet := w.fullSheet("class:wizard", "race:human", 3)
	sheet.GetFull().PreparedSpellKeys = []string{"spell:detect-magic"}
	sheet.GetFull().KnownSpellKeys = []string{"spell:detect-magic"}
	npc := must(m.characters.CreateCharacter(ctx, rq(&charactersv1.CreateCharacterRequest{
		CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, Name: w.secrets.public("fog-caster-name"), Sheet: sheet,
	}))).GetCharacter()
	must(m.play.PutOnStage(ctx, rq(&playv1.PutOnStageRequest{CampaignId: w.campaign, CharacterId: npc.GetId()})))
	cast := must(m.casting.CastSpellOutsideCombat(ctx, rq(&playv1.CastSpellOutsideCombatRequest{
		CampaignId: w.campaign, CasterCharacterId: npc.GetId(), SpellKey: "spell:detect-magic", Slot: &playv1.SpellSlot{Level: 1}, IdempotencyKey: newKey(),
	}))).GetCast()
	shown := false
	w.encounter = must(m.combat.StartEncounter(ctx, rq(&playv1.StartEncounterRequest{
		CampaignId: w.campaign, IdempotencyKey: newKey(), Name: w.secrets.public("second-encounter-name"), MapPointId: w.pts["battle"].GetId(),
		Participants: []*playv1.Participant{{CharacterId: npc.GetId(), Hidden: &shown}},
	}))).GetEncounter()
	caster := w.combatant(npc)
	must(m.combat.SetCombatantSide(ctx, rq(&playv1.SetCombatantSideRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: caster.GetId(), IdempotencyKey: newKey(), Side: playv1.CombatantSide_COMBATANT_SIDE_PARTY,
	})))
	return w, caster, cast.GetId()
}

// sees says the reader's combat has the combatant.
func (w *world) sees(p *person, combatantID string) bool {
	e := must(p.combat.GetEncounter(w.t.Context(), rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))).GetEncounter()
	return slices.ContainsFunc(e.GetCombatants(), func(c *playv1.Combatant) bool { return c.GetId() == combatantID })
}

func TestRN10_ACarriedCastOfACasterInTheFogIsNotConcentratedOn(t *testing.T) {
	w, caster, castID := carriedNPCCast(t)
	w.ownEyes()
	pens, toren := w.combatant(w.pens).GetId(), w.combatant(w.toren).GetId()
	for _, tc := range []struct {
		step    string
		at      [2]int32
		anaSees bool
	}{
		{step: "out of Ana's sight", at: outOfSight},
		{step: "in Ana's sight", at: inAnasSight, anaSees: true},
	} {
		w.placeForced(w.master, w.encounter.GetId(), placement{pens, 5, 8}, placement{toren, alsoOut[0], alsoOut[1]}, placement{caster.GetId(), tc.at[0], tc.at[1]})
		if got := w.sees(w.ana, caster.GetId()); got != tc.anaSees {
			t.Fatalf("%s: Ana sees the caster %v, want %v: the row would compare nothing", tc.step, got, tc.anaSees)
		}
		want := map[*person]bool{w.master: true, w.ana: tc.anaSees}
		if tc.at == outOfSight {
			if !w.sees(w.caio, caster.GetId()) {
				t.Fatalf("%s: Caio does not see the caster", tc.step)
			}
			want[w.caio] = true
		}
		for p, concentrating := range want {
			got := w.castsOf(p)[castID]
			if got == nil || got.GetConcentrating() != concentrating {
				t.Errorf("%s: %s reads the cast %v, want it listed with concentrating %v", tc.step, p.name, got, concentrating)
			}
		}
	}
}
