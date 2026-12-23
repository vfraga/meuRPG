package leaktest

import (
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// castsOf lists the casts p reads, the running ones and the log, by ID.
func (w *world) castsOf(p *person) map[string]*playv1.OutsideCast {
	res := must(p.casting.ListSpellCasts(w.t.Context(), rq(&playv1.ListSpellCastsRequest{CampaignId: w.campaign})))
	out := map[string]*playv1.OutsideCast{}
	for _, c := range append(res.GetActive(), res.GetLog()...) {
		out[c.GetId()] = c
	}
	return out
}

// castsHinted says whether any event after the first n says the casts changed.
func castsHinted(sw *streamWatcher, n int) bool {
	return slices.ContainsFunc(sw.since(n), func(ev *playv1.WatchGameSessionResponse) bool { return ev.GetSpellCastsChanged() != nil })
}

// makeCleric gives Toren the sheet of a cleric with Cure Wounds.
func (w *world) makeCleric() {
	ctx := w.t.Context()
	sheet := w.fullSheet("class:cleric", "race:human", 3)
	sheet.GetFull().PreparedSpellKeys = []string{"spell:cure-wounds"}
	sheet.GetFull().Classes[0].Subclass = &charactersv1.ClassLevel_SubclassKey{SubclassKey: "subclass:life"}
	now := must(w.master.characters.GetCharacter(ctx, rq(&charactersv1.GetCharacterRequest{CampaignId: w.campaign, CharacterId: w.toren.GetId()}))).GetCharacter()
	must(w.master.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: now.GetId(), Revision: now.GetRevision(), Name: now.GetName(), Sheet: sheet,
	})))
}

// checkNoNPCCast checks that the reader has no cast by or on an NPC.
func (w *world) checkNoNPCCast(t *testing.T, p *person) {
	t.Helper()
	for _, cast := range w.castsOf(p) {
		if cast.GetCasterIsNpc() || slices.ContainsFunc(cast.GetTargets(), (*playv1.OutsideCastTarget).GetNpc) {
			t.Errorf("%s reads a cast by or on an NPC: %v", p.name, cast)
		}
	}
}

// While a scene is open to some players, a player out of it reads no cast by or on an NPC, in the list, the log or the stream; their own
// character's cast stays theirs, without the NPC target. The master and the players in the scene read them.
func TestRN10_ACastWithAnNPCFollowsTheSceneAudience(t *testing.T) {
	w := newWorld(t)
	ctx := t.Context()
	m := w.master
	must(m.combat.EndEncounter(ctx, rq(&playv1.EndEncounterRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey()})))
	// The healer is on the stage for the casts below (it may be there already).
	_, _ = m.play.PutOnStage(ctx, rq(&playv1.PutOnStageRequest{CampaignId: w.campaign, CharacterId: w.healer.GetId()}))
	cure := func(caster, target string) string {
		return must(m.casting.CastSpellOutsideCombat(ctx, rq(&playv1.CastSpellOutsideCombatRequest{
			CampaignId: w.campaign, CasterCharacterId: caster, SpellKey: "spell:cure-wounds", Slot: &playv1.SpellSlot{Level: 1},
			TargetIds: []string{target}, IdempotencyKey: newKey(), Roll: &playv1.CastSpellOutsideCombatRequest_RollInApp{RollInApp: true},
		}))).GetCast().GetId()
	}

	w.setSceneTo(w.caio) // Ana is out
	ana, caio := w.watchStream(w.ana), w.watchStream(w.caio)
	w.settle(ana, caio)
	a, c := ana.count(), caio.count()
	byNPC := cure(w.healer.GetId(), w.toren.GetId())
	w.settle(ana, caio)
	if castsHinted(ana, a) {
		t.Error("Ana, out of the scene, hears of a cast by an NPC of its stage")
	}
	if !castsHinted(caio, c) {
		t.Error("Caio, in the scene, hears nothing of the cast")
	}
	for _, p := range []*person{m, w.caio} {
		got := w.castsOf(p)
		if got[byNPC] == nil || got[w.healCast.GetId()] == nil {
			t.Errorf("%s does not read the NPC's casts", p.name)
		}
	}
	w.checkNoNPCCast(t, w.ana)

	// Caio's own character's cast on the NPC: in the scene he reads the target; out of it, the cast alone.
	w.makeCleric()
	own := cure(w.toren.GetId(), w.healer.GetId())
	if got := w.castsOf(w.caio)[own]; len(got.GetTargets()) != 1 {
		t.Fatalf("Caio, in the scene, reads targets %v, want the NPC", got.GetTargets())
	}
	if w.castsOf(w.ana)[own] != nil {
		t.Error("Ana reads Caio's cast on an NPC")
	}
	w.setSceneTo(w.ana) // Caio is out
	got := w.castsOf(w.caio)[own]
	if got == nil || len(got.GetTargets()) != 0 {
		t.Errorf("Caio, out of the scene, reads %v, want his own cast with no NPC target", got)
	}
	if w.castsOf(w.caio)[byNPC] != nil {
		t.Error("Caio, out of the scene, reads the NPC's cast on his character")
	}
	if got := w.castsOf(m)[own]; len(got.GetTargets()) != 1 {
		t.Errorf("the master reads targets %v, want the NPC", got.GetTargets())
	}
}
