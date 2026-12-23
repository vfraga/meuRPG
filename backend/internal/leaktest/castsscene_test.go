package leaktest

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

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

// A cast by or on an NPC made while a scene is open to some players is read by the ones in the scene then, and by no other
// player: not in the list, the log or the stream. The caster's own player always reads theirs, without the NPC target.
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
			TargetIds: []string{target}, IdempotencyKey: newKey(), Roll: &playv1.CastSpellOutsideCombatRequest_RollInApp{RollInApp: true}, ConfirmedRules: castApart,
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
	read := w.castsOf(w.caio)
	w.setSceneTo(w.ana) // Caio is out: he was in when both casts were made, and keeps them, with no ID of a stage that is not his to read
	for _, id := range []string{own, byNPC} {
		if got, want := w.castsOf(w.caio)[id], offStage(read[id]); !proto.Equal(got, want) {
			t.Errorf("Caio, taken out of the scene, reads %v of an earlier cast, want %v", got, want)
		}
	}
	later := cure(w.toren.GetId(), w.healer.GetId()) // by the master, for Caio's character, while Caio is out
	got := w.castsOf(w.caio)[later]
	if got == nil || len(got.GetTargets()) != 0 {
		t.Errorf("Caio, out of the audience, reads %v, want his own cast with no NPC target", got)
	}
	if got := w.castsOf(m)[later]; len(got.GetTargets()) != 1 {
		t.Errorf("the master reads targets %v, want the NPC", got.GetTargets())
	}

	w.checkEveryReader(t, read[own].GetTargets()[0].GetCharacterId()) // Caio names the NPC by its place on the stage
	w.checkCastOutOfAudience(t, ana, func() string { return cure(w.healer.GetId(), w.toren.GetId()) })
}

// offStage is the cast as a player in its audience reads it out of the scene: the NPCs with no stage ID.
func offStage(c *playv1.OutsideCast) *playv1.OutsideCast {
	out := proto.Clone(c).(*playv1.OutsideCast)
	if out.GetCasterIsNpc() {
		out.CasterId = ""
	}
	for _, target := range out.GetTargets() {
		if target.GetNpc() {
			target.CharacterId = ""
		}
	}
	return out
}

// castHints runs the road and counts the hints of the casts each stream got of it.
func (w *world) castHints(streams []*streamWatcher, road func()) []int {
	w.settle(streams...)
	from := make([]int, len(streams))
	for i, sw := range streams {
		from[i] = sw.count()
	}
	road()
	w.settle(streams...)
	out := make([]int, len(streams))
	for i, sw := range streams {
		for _, ev := range sw.since(from[i]) {
			if ev.GetSpellCastsChanged() != nil {
				out[i]++
			}
		}
	}
	return out
}

// castLists is the cast list each person reads.
func (w *world) castLists(ps ...*person) []*playv1.ListSpellCastsResponse {
	w.t.Helper()
	var out []*playv1.ListSpellCastsResponse
	for _, p := range ps {
		out = append(out, must(p.casting.ListSpellCasts(w.t.Context(), rq(&playv1.ListSpellCastsRequest{CampaignId: w.campaign}))))
	}
	return out
}

func (w *world) wantCastLists(t *testing.T, when string, ps []*person, want []*playv1.ListSpellCastsResponse) {
	t.Helper()
	for i, got := range w.castLists(ps...) {
		if !proto.Equal(got, want[i]) {
			t.Errorf("%s: %s reads %v, want %v", when, ps[i].name, got, want[i])
		}
	}
}

// checkEveryReader casts with Caio and Duda in the scene and then opens it to all. The master, Caio and Duda read the whole
// list as before the change, and Ana, out of the audience, as with no such cast; the call, sent again with its key, answers
// with the same cast; and the hint of each call goes to the same streams. The casts are one by the NPC on Caio's character
// and one by Caio on the NPC.
func (w *world) checkEveryReader(t *testing.T, npcEntry string) {
	t.Helper()
	ctx := t.Context()
	duda := w.newPerson("Duda")
	w.join(false, duda)
	readers := []*person{w.master, w.caio, duda}
	var streams []*streamWatcher // the readers', then Ana's
	for _, p := range append(slices.Clone(readers), w.ana) {
		streams = append(streams, w.watchStream(p))
	}
	everyone := func() {
		must(w.master.play.SetSceneAudience(ctx, rq(&playv1.SetSceneAudienceRequest{CampaignId: w.campaign, Audience: &playv1.SceneAudience{Everyone: true}})))
	}
	for _, c := range []struct {
		by             *person
		caster, target string
	}{
		{w.master, w.healer.GetId(), w.toren.GetId()},
		{w.caio, w.toren.GetId(), npcEntry},
	} {
		everyone()
		open := w.castLists(w.ana)[0]
		w.setSceneTo(w.caio, duda)
		partial := w.castLists(w.ana)[0]
		req := &playv1.CastSpellOutsideCombatRequest{
			CampaignId: w.campaign, CasterCharacterId: c.caster, SpellKey: "spell:cure-wounds", Slot: &playv1.SpellSlot{Level: 1},
			TargetIds: []string{c.target}, IdempotencyKey: newKey(), Roll: &playv1.CastSpellOutsideCombatRequest_RollInApp{RollInApp: true},
		}
		if c.by == w.master {
			req.ConfirmedRules = castApart
		}
		var first, again *playv1.CastSpellOutsideCombatResponse
		made := w.castHints(streams, func() { first = must(c.by.casting.CastSpellOutsideCombat(ctx, rq(req))) })
		read := w.castLists(readers...)
		check := func(when string, ana *playv1.ListSpellCastsResponse) {
			t.Helper()
			w.wantCastLists(t, when, append(slices.Clone(readers), w.ana), append(slices.Clone(read), ana))
		}
		check("scene open to some", partial)
		everyone()
		check("scene open to all", open)
		retried := w.castHints(streams, func() { again = must(c.by.casting.CastSpellOutsideCombat(ctx, rq(req))) })
		if !proto.Equal(again.GetCast(), first.GetCast()) {
			t.Errorf("%s's call, sent again, answers %v, want %v", c.by.name, again.GetCast(), first.GetCast())
		}
		if want := []int{1, 1, 1, 0}; !slices.Equal(made, want) || !slices.Equal(retried, want) {
			t.Errorf("hints of the cast %v and of the call sent again %v (master, Caio, Duda, Ana), want %v", made, retried, want)
		}
	}
	w.setSceneTo(w.caio)
}

// checkCastOutOfAudience has Ana out of the audience of a cast by an NPC: her list and stream read as if it were never
// made, whatever the scene becomes, while Caio, in the audience, and the master read it.
func (w *world) checkCastOutOfAudience(t *testing.T, ana *streamWatcher, cast func() string) {
	t.Helper()
	ctx := t.Context()
	m := w.master
	list := func() *playv1.ListSpellCastsResponse {
		return must(w.ana.casting.ListSpellCasts(ctx, rq(&playv1.ListSpellCastsRequest{CampaignId: w.campaign})))
	}
	everyone := func() {
		must(m.play.SetSceneAudience(ctx, rq(&playv1.SetSceneAudienceRequest{CampaignId: w.campaign, Audience: &playv1.SceneAudience{Everyone: true}})))
	}
	same := func(when string, want *playv1.ListSpellCastsResponse) {
		if got := list(); !proto.Equal(got, want) {
			t.Errorf("%s: Ana reads %v, want %v", when, got, want)
		}
	}

	everyone()
	open := list() // before the cast, with Ana not out of any scene
	w.setSceneTo(w.caio)
	partial := list()
	w.settle(ana)
	from := ana.count()
	id := cast()
	w.settle(ana)
	for _, ev := range ana.since(from) {
		if ev.GetCurrentMapChanged() == nil && ev.GetHeartbeat() == nil {
			t.Errorf("Ana, out of the audience, gets %v", ev)
		}
	}
	same("scene open to some", partial)
	everyone()
	same("scene open to all", open)

	w.setSceneTo(w.caio)
	must(m.play.SetScenePlayersMayJoin(ctx, rq(&playv1.SetScenePlayersMayJoinRequest{CampaignId: w.campaign, PlayersMayJoin: true})))
	must(w.ana.play.JoinScene(ctx, rq(&playv1.JoinSceneRequest{CampaignId: w.campaign})))
	same("Ana joined the scene", open)

	must(m.play.CloseScene(ctx, rq(&playv1.CloseSceneRequest{CampaignId: w.campaign})))
	if w.castsOf(w.ana)[id] != nil {
		t.Error("Ana reads the cast once the scene is closed")
	}
	for _, p := range []*person{m, w.caio} {
		if w.castsOf(p)[id] == nil {
			t.Errorf("%s does not read the cast once the scene is closed", p.name)
		}
	}
}
