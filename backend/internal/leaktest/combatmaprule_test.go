package leaktest

import (
	"slices"
	"testing"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// combatMap is the fog map of the world, where the combat runs, with the NPCs that have a token on it.
type combatMap struct {
	*world
	t    *testing.T
	npcs []string
}

func newCombatMap(t *testing.T) *combatMap {
	t.Helper()
	w := newWorld(t)
	rev := must(w.master.screen.GetTableScreen(t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign}))).GetChoiceRevision()
	w.chooseScreen(t, rev, false, playv1.TableScreenKind_TABLE_SCREEN_KIND_MAP)
	cm := &combatMap{world: w, t: t, npcs: []string{w.hiddenNPC.GetId(), w.seenNPC.GetId(), w.boss.GetId(), w.bandit.GetId()}}
	for _, id := range cm.npcs { // the master leaves every NPC's token visible: only the combat keeps them back
		cm.setTokenHidden(id, false)
	}
	return cm
}

func (cm *combatMap) setTokenHidden(characterID string, hidden bool) {
	must(cm.master.maps.SetMapTokenHidden(cm.t.Context(), rq(&mapsv1.SetMapTokenHiddenRequest{CampaignId: cm.campaign, MapId: cm.fogMap, CharacterId: characterID, Hidden: hidden})))
}

func (cm *combatMap) fog(on bool) {
	must(cm.master.maps.SetMapFog(cm.t.Context(), rq(&mapsv1.SetMapFogRequest{CampaignId: cm.campaign, MapId: cm.fogMap, FogEnabled: &on, GroupVision: &on})))
}

func tokenCharacters(list []*mapsv1.MapToken) map[string]bool {
	out := map[string]bool{}
	for _, tk := range list {
		out[tk.GetCharacterId()] = true
	}
	return out
}

func (cm *combatMap) read(p *person) map[string]bool {
	return tokenCharacters(must(p.maps.GetMap(cm.t.Context(), rq(&mapsv1.GetMapRequest{CampaignId: cm.campaign, MapId: cm.fogMap}))).GetTokens())
}

// players is the tokens each player and the table screen read.
func (cm *combatMap) players() map[string]map[string]bool {
	cm.t.Helper()
	res := must(cm.master.screen.GetTableScreen(cm.t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: cm.campaign})))
	tv := res.GetStage().GetMap().GetMap()
	if tv == nil {
		cm.t.Fatalf("the table screen shows no map: %v", res.GetStage().GetKind())
	}
	return map[string]map[string]bool{"Ana": cm.read(cm.ana), "Caio": cm.read(cm.caio), "the table screen": tokenCharacters(tv.GetTokens())}
}

// inCombat checks the reads while the combat runs: the players' hold the player characters' tokens and no NPC's, the master's all.
func (cm *combatMap) inCombat(when string) {
	cm.t.Helper()
	for name, got := range cm.players() {
		if slices.ContainsFunc(cm.npcs, func(id string) bool { return got[id] }) {
			cm.t.Errorf("%s: %s has an NPC's token on the map of the combat", when, name)
		}
		if !got[cm.toren.GetId()] {
			cm.t.Errorf("%s: %s lacks a player character's token, so the read proves nothing", when, name)
		}
	}
	master := cm.read(cm.master)
	if slices.ContainsFunc(cm.npcs, func(id string) bool { return !master[id] }) {
		cm.t.Errorf("%s: the master lacks an NPC's token", when)
	}
}

// told runs the change and says who, of Ana, Caio and the master, the stream tells of an NPC's token or of the map.
func (cm *combatMap) told(change func()) map[string]bool {
	watchers := []*streamWatcher{cm.watchStream(cm.ana), cm.watchStream(cm.caio), cm.watchStream(cm.master)}
	cm.settle(watchers...)
	from := make([]int, len(watchers))
	for i, sw := range watchers {
		from[i] = sw.count()
	}
	change()
	cm.settle(watchers...)
	out := map[string]bool{}
	for i, sw := range watchers {
		out[sw.p.name] = slices.ContainsFunc(sw.since(from[i]), func(ev *playv1.WatchGameSessionResponse) bool {
			return slices.Contains(cm.npcs, ev.GetTokenMoved().GetCharacterId()) || ev.GetMapChanged().GetMapId() == cm.fogMap
		})
	}
	return out
}

func (cm *combatMap) checkTold(what string, players bool, change func()) {
	cm.t.Helper()
	for name, got := range cm.told(change) {
		if want := players || name == cm.master.name; got != want {
			cm.t.Errorf("%s: %s is told = %v, want %v", what, name, got, want)
		}
	}
}

// While a combat runs on a map, the only characters' tokens on it for a player and for the table screen are the player
// characters', with the fog of war or without; the NPC tokens' own setting is kept and is what counts again when the combat
// ends. It holds for the NPC the combat began with hidden and for the one hidden in the middle.
func TestRN10_AMapOfACombatFollowsOneRuleForItsTokens(t *testing.T) {
	cm := newCombatMap(t)
	ctx, m := t.Context(), cm.master
	cm.fog(true)
	cm.inCombat("with the fog")
	cm.fog(false)
	cm.inCombat("without the fog, the combat begun with an NPC hidden")
	must(m.combat.SetCombatantHidden(ctx, rq(&playv1.SetCombatantHiddenRequest{
		CampaignId: cm.campaign, EncounterId: cm.encounter.GetId(), CombatantId: cm.combatantOf(cm.encounter, cm.seenNPC.GetId()).GetId(), IdempotencyKey: newKey(), Hidden: true,
	})))
	cm.inCombat("an NPC hidden in the middle")

	cm.checkTold("an NPC's token moves in the combat", false, func() { cm.place(cm.fogMap, cm.seenNPC.GetId(), 7, 7) })
	cm.checkTold("an NPC's token is hidden in the combat", false, func() { cm.setTokenHidden(cm.boss.GetId(), true) })

	cm.checkTold("the combat ends", true, func() {
		must(m.combat.EndEncounter(ctx, rq(&playv1.EndEncounterRequest{CampaignId: cm.campaign, EncounterId: cm.encounter.GetId(), IdempotencyKey: newKey()})))
	})
	for name, got := range cm.players() { // each token is as the master left it
		if !got[cm.seenNPC.GetId()] || !got[cm.hiddenNPC.GetId()] {
			t.Errorf("%s lacks, after the combat, the token of an NPC the master left visible", name)
		}
		if got[cm.boss.GetId()] {
			t.Errorf("%s has, after the combat, the token the master hid", name)
		}
	}

	cm.checkTold("a combat begins", true, func() {
		must(m.combat.StartEncounter(ctx, rq(&playv1.StartEncounterRequest{
			CampaignId: cm.campaign, IdempotencyKey: newKey(), Name: cm.secrets.public("second-encounter"), MapPointId: cm.pts["battle"].GetId(),
			Participants: []*playv1.Participant{{CharacterId: cm.hiddenNPC.GetId()}, {CharacterId: cm.seenNPC.GetId()}},
		})))
	})
	cm.inCombat("a second combat")
}
