package leaktest

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A player's list of the effects on characters has none of an NPC's, during a combat and after it; their own character's
// and the ones for everyone on another player's stay, and the master reads all of them.
func TestRN10_TheCharacterEffectsListIsOfThePlayersCharacters(t *testing.T) {
	w := newWorld(t)
	ctx := t.Context()
	m := w.master
	visible, concentration := true, false
	must(m.lasting.AddLastingEffect(ctx, rq(&playv1.AddLastingEffectRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: "spell:bless", CasterId: w.combatantOf(w.encounter, w.toren.GetId()).GetId(), Concentration: &concentration,
		TargetIds:     []string{w.combatantOf(w.encounter, w.seenNPC.GetId()).GetId(), w.combatantOf(w.encounter, w.toren.GetId()).GetId()},
		Duration:      &playv1.EffectDurationChoice{Kind: playv1.EffectDurationKind_EFFECT_DURATION_KIND_UNTIL_DISMISSED},
		PlayerVisible: &visible, Audience: playv1.EffectAudience_EFFECT_AUDIENCE_ALL,
	})))
	list := func(p *person) map[string]bool {
		out := map[string]bool{}
		for _, e := range must(p.lasting.ListCharacterEffects(ctx, rq(&playv1.ListCharacterEffectsRequest{CampaignId: w.campaign}))).GetEffects() {
			out[e.GetCharacterId()] = true
		}
		return out
	}
	check := func(when string) {
		t.Helper()
		for _, p := range []*person{w.ana, w.caio} {
			if list(p)[w.seenNPC.GetId()] {
				t.Errorf("%s: %s lists an NPC's effect", when, p.name)
			}
		}
	}
	check("during the combat") // the effect is the combatants' now: the list has it once the combat ends
	must(m.combat.EndEncounter(ctx, rq(&playv1.EndEncounterRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey()})))
	check("after the combat")
	if got := list(m); !got[w.seenNPC.GetId()] || !got[w.toren.GetId()] {
		t.Fatalf("the master lists %v, want the effects of the NPC and of Toren: the list proves nothing", got)
	}
	for _, p := range []*person{w.ana, w.caio} {
		if !list(p)[w.toren.GetId()] {
			t.Errorf("%s does not list the effect for everyone on Toren", p.name)
		}
	}
}
