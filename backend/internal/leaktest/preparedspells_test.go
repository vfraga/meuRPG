package leaktest

import (
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/protojson"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1/charactersv1connect"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
)

// The window to prepare spells (CharacterVitals.prepare_open), whether the caller may use it (Character.can_prepare_spells)
// and the history line of a changed list (character_spells_prepared) are the master's and the character's player's (#1125).
// Another player, a pending member and the table screen read none of them, in any read or in the stream. The line is read
// by no call at all: its row in the database is the proof that the needle exists.
func TestPreparingSpellsIsTheOwnersAndTheMastersAlone(t *testing.T) {
	w := newWorld(t)
	ctx := t.Context()
	m := w.master
	toren := w.onlyTorenPrepares(t)
	for _, n := range []string{`"prepareOpen"`, `"canPrepareSpells"`, `spells_prepared`, `spellsPrepared`} {
		w.secrets.add(&canary{needle: n, kind: "prepared-spells", readers: names([]*person{w.caio})})
	}
	watchers := map[*person]*streamWatcher{}
	for _, p := range []*person{m, w.caio, w.ana} {
		watchers[p] = w.watchStream(p)
	}
	must(m.resources.TakeRest(ctx, rq(&playv1.TakeRestRequest{CampaignId: w.campaign, Kind: playv1.RestKind_REST_KIND_LONG, IdempotencyKey: newKey()})))
	checkTheWindowIsRead(t, w, toren.GetId())
	checkNoOtherReadsPreparing(t, w, toren.GetId(), "with the window open")

	set := func(p *person, revision int32, keys ...string) (*connect.Response[charactersv1.SetPreparedSpellsResponse], error) {
		return p.characters.SetPreparedSpells(ctx, rq(&charactersv1.SetPreparedSpellsRequest{CampaignId: w.campaign, CharacterId: toren.GetId(), PreparedSpellKeys: keys, Revision: revision}))
	}
	// The refusals say nothing of the character: another player reads not_found, as for an id that does not exist.
	for _, p := range []*person{w.ana, w.pending} {
		if _, err := set(p, toren.GetRevision(), "spell:bless"); connect.CodeOf(err) != connect.CodeNotFound {
			t.Errorf("%s: SetPreparedSpells = %v, want not_found", p.name, err)
		}
	}
	// The master changes the list (spending no window: the push says it is open), then the player saves.
	changed := must(set(m, toren.GetRevision(), "spell:bless", "spell:guiding-bolt")).GetCharacter()
	must(set(w.caio, changed.GetRevision(), "spell:bless", "spell:sanctuary"))
	var events int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM session_events WHERE kind = 'character_spells_prepared'`).Scan(&events); err != nil || events != 2 {
		t.Errorf("history lines = %d, %v; want 2", events, err)
	}
	checkNoOtherReadsPreparing(t, w, toren.GetId(), "after the change")

	must(m.play.EndGameSession(ctx, rq(&playv1.EndGameSessionRequest{CampaignId: w.campaign, GameSessionId: w.session})))
	checkPreparingStreams(t, w, watchers)
}

// onlyTorenPrepares makes Caio's Toren a cleric, outside any combat so that his player may prepare, and the other
// characters fighters, so that no read of theirs holds the needles of their own.
func (w *world) onlyTorenPrepares(t *testing.T) *charactersv1.Character {
	t.Helper()
	ctx := t.Context()
	m := w.master
	for _, c := range []*charactersv1.Character{w.pens, w.pendingHero} {
		cur := must(m.characters.GetCharacter(ctx, rq(&charactersv1.GetCharacterRequest{CampaignId: w.campaign, CharacterId: c.GetId()}))).GetCharacter()
		must(m.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
			CampaignId: w.campaign, CharacterId: c.GetId(), Revision: cur.GetRevision(), Name: cur.GetName(), Sheet: w.fullSheet("class:fighter", "race:human", 1),
		})))
	}
	sheet := w.fullSheet("class:cleric", "race:human", 3)
	sheet.GetFull().PreparedSpellKeys = []string{"spell:bless", "spell:cure-wounds"}
	toren := must(m.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: w.toren.GetId(), Revision: w.toren.GetRevision(), Name: w.toren.GetName(), Sheet: sheet,
	}))).GetCharacter()
	must(m.combat.EndEncounter(ctx, rq(&playv1.EndEncounterRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey()})))
	return toren
}

// preparingReads are the reads that may carry the sheet or the vitals of the character.
func (w *world) preparingReads(p *person, id string) []reply {
	return append(w.reads(p),
		p.call(charactersv1connect.CharacterServiceGetCharacterProcedure, &charactersv1.GetCharacterRequest{CampaignId: w.campaign, CharacterId: id}),
		p.call(charactersv1connect.CharacterServiceListCharactersProcedure, &charactersv1.ListCharactersRequest{CampaignId: w.campaign}),
		p.call(playv1connect.PlayServiceGetLiveSessionProcedure, &playv1.GetLiveSessionRequest{CampaignId: w.campaign}))
}

// checkTheWindowIsRead is the positive control: the player and the master read the window and that they may prepare.
func checkTheWindowIsRead(t *testing.T, w *world, id string) {
	t.Helper()
	for _, p := range []*person{w.caio, w.master} {
		window, may := false, false
		for _, r := range w.preparingReads(p, id) {
			window = window || contains(r.body, `"prepareOpen"`)
			may = may || contains(r.body, `"canPrepareSpells"`)
		}
		if !window || !may {
			t.Errorf("%s reads window %v and may prepare %v, want both: the needles are unreachable", p.name, window, may)
		}
	}
}

func checkNoOtherReadsPreparing(t *testing.T, w *world, id, when string) {
	t.Helper()
	// The combat of the world has ended, and an ended combat has no fog (RN-20): its boss is everyone's to read.
	ended := []string{"boss-name", "combatant-id"}
	for _, p := range []*person{w.ana, w.pending} {
		for _, r := range w.preparingReads(p, id) {
			for _, f := range w.inspect(p, r, ended) {
				t.Errorf("%s, %s: %s\n\tanswer: %s", when, p.name, f, shorten(r.body))
			}
		}
	}
	w.readScreen(t, when, w.tvReader(), nil)
}

// checkPreparingStreams reads the ended streams: the master's and the player's said the window is open, Ana's holds no
// needle.
func checkPreparingStreams(t *testing.T, w *world, watchers map[*person]*streamWatcher) {
	t.Helper()
	for p, sw := range watchers {
		<-sw.done
		if p == w.ana {
			checkStreamHoldsNothing(t, w, p, sw)
		} else if !slices.ContainsFunc(sw.events, func(ev *playv1.WatchGameSessionResponse) bool {
			return ev.GetVitalsChanged().GetVitals().GetPrepareOpen()
		}) {
			t.Errorf("%s's stream never said the window is open: the needle is unreachable", p.name)
		}
	}
}

func checkStreamHoldsNothing(t *testing.T, w *world, p *person, sw *streamWatcher) {
	t.Helper()
	for _, ev := range sw.events {
		body, err := protojson.Marshal(ev)
		if err != nil {
			t.Fatalf("marshal an event: %v", err)
		}
		for _, f := range w.inspect(p, reply{status: 200, body: body, msg: ev}, nil) {
			t.Errorf("%s's stream: %s\n\tevent: %s", p.name, f, shorten(body))
		}
	}
}
