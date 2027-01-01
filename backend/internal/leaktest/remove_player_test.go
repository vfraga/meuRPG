package leaktest

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The master takes a creature it keeps hidden out of a running fight (#1662, RN-10): no player gets a line of it.
func TestAHiddenCreatureTheMasterRemovesGivesAPlayerNoLine(t *testing.T) {
	t.Parallel()
	w := newLateJoinWorld(t, true)
	var hidden string
	for _, c := range w.encounterOf(w.master).GetCombatants() {
		if c.GetHidden() {
			hidden = c.GetId()
		}
	}
	before := plain(t, w.logOf(w.ana))
	must(w.master.combat.RemoveCombatant(t.Context(), rq(&playv1.RemoveCombatantRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: hidden, IdempotencyKey: newKey(),
	})))
	if after := plain(t, w.logOf(w.ana)); after != before {
		t.Errorf("Ana reads after the removal:\n%s\nwant what she read before:\n%s", after, before)
	}
}

// The earlier lines of a creature of the master that the players see stay in each log when he takes it out (#1909, RN-10): every
// reader's lines are the ones of before the removal, and who read none of it reads none.
func TestTheEarlierLinesOfACreatureTheMasterRemovesStayInEachLog(t *testing.T) {
	t.Parallel()
	w := newLateJoinWorld(t, false)
	var id, label string
	for _, c := range w.encounterOf(w.ana).GetCombatants() {
		if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_NPC {
			id, label = c.GetId(), c.GetLabel()
		}
	}
	must(w.master.combat.SetCombatantConditions(t.Context(), rq(&playv1.SetCombatantConditionsRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: id, IdempotencyKey: newKey(), Conditions: &playv1.ConditionList{Keys: []string{"condition:prone"}},
	})))
	readers := map[string]*person{"Ana": w.ana, "Caio": w.caio, "Duda": w.duda, "the master": w.master}
	before, holds := map[string]string{}, map[string]bool{}
	for who, p := range readers {
		before[who] = linesOf(t, w.logOf(p))
		holds[who] = strings.Contains(before[who], id)
	}
	if !holds["Ana"] || !holds["the master"] || holds["Duda"] {
		t.Fatalf("who reads a line of the creature: %v; want Ana and the master among them, and not Duda", holds)
	}
	w.remove(t, id)
	for who, p := range readers {
		log := w.logOf(p)
		if holds[who] {
			takeOutLeft(t, who, log, label, p == w.master)
		}
		wantSameLines(t, who, before[who], linesOf(t, log))
	}
}

// heardAfter opens the two players' streams, runs write and ends the session: the kinds of event each of them got for the write.
func (w *lateJoinWorld) heardAfter(t *testing.T, write func()) (ana, caio string) {
	t.Helper()
	w.hints.Settle(t)
	watchers := []*streamWatcher{w.watchStream(w.ana), w.watchStream(w.caio)}
	write()
	must(w.master.play.EndGameSession(t.Context(), rq(&playv1.EndGameSessionRequest{CampaignId: w.campaign, GameSessionId: w.session})))
	heard := make([]string, len(watchers))
	for i, sw := range watchers {
		select {
		case <-sw.done:
		case <-time.After(30 * time.Second):
			t.Fatalf("%s's stream did not end with the session", sw.p.name)
		}
		heard[i] = strings.TrimSuffix(gameHints(sw.since(1)), " session_ended")
	}
	return heard[0], heard[1]
}

func (w *lateJoinWorld) remove(t *testing.T, combatantID string) {
	t.Helper()
	must(w.master.combat.RemoveCombatant(t.Context(), rq(&playv1.RemoveCombatantRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: combatantID, IdempotencyKey: newKey(),
	})))
}

// The map is read again when a character left, and only then. A creature the master keeps hidden, or one out of the players'
// sight in the fog of war, leaves their reads and the table screen's as they were; the hints are the same for both players.
func TestTheMapIsReadAgainWhenACharacterLeft(t *testing.T) {
	t.Parallel()
	const changed, logged = "encounter_changed", "encounter_changed combat_log_changed"
	for _, tc := range []struct {
		name   string
		hidden bool // the world has the creature the master hides
		pick   func(w *lateJoinWorld, t *testing.T) string
		unread bool // no player has the leaver: every read stays
		want   string
	}{
		{name: "a creature the master hides", hidden: true, unread: true, want: changed, pick: (*lateJoinWorld).hiddenIn},
		{name: "a creature out of sight in the fog of war", unread: true, want: changed, pick: (*lateJoinWorld).unseenIn},
		{name: "a creature they see", want: logged, pick: (*lateJoinWorld).seenIn},
		{name: "a player's character", want: logged + " map_changed", pick: (*lateJoinWorld).comeIn},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newLateJoinWorld(t, tc.hidden)
			id := tc.pick(w, t)
			before := w.readsOfThoseWithout(t)
			var after map[string]string
			ana, caio := w.heardAfter(t, func() {
				w.remove(t, id)
				after = w.readsOfThoseWithout(t)
			})
			if ana != tc.want || caio != tc.want {
				t.Errorf("Ana heard %q and Caio %q, want %q", ana, caio, tc.want)
			}
			if tc.unread && !maps.Equal(before, after) {
				t.Errorf("read after the removal:\n%v\nwant what was read before:\n%v", after, before)
			}
		})
	}
}

// readsOfThoseWithout is what the players and the table screen read of the combat.
func (w *lateJoinWorld) readsOfThoseWithout(t *testing.T) map[string]string {
	t.Helper()
	return map[string]string{
		"Ana's combat": plain(t, w.encounterOf(w.ana)), "Ana's log": plain(t, w.logOf(w.ana)),
		"Caio's combat": plain(t, w.encounterOf(w.caio)), "Caio's log": plain(t, w.logOf(w.caio)),
		"the table screen": plain(t, w.readScreen(t, "a removal", w.tvReader(), nil)),
	}
}

// hiddenIn is the creature the master keeps hidden.
func (w *lateJoinWorld) hiddenIn(t *testing.T) string {
	t.Helper()
	all := w.encounterOf(w.master).GetCombatants()
	i := slices.IndexFunc(all, (*playv1.Combatant).GetHidden)
	if i < 0 {
		t.Fatal("no hidden creature in the combat")
	}
	return all[i].GetId()
}

// unseenIn is a creature of the master behind the wall, which no player sees.
func (w *lateJoinWorld) unseenIn(t *testing.T) string {
	t.Helper()
	id := w.npcIn(t)
	w.placeForced(w.master, w.encounter.GetId(), placement{id, 15, 2})
	if w.sees(w.ana, id) || w.sees(w.caio, id) {
		t.Fatal("a player sees the creature: the row checks nothing")
	}
	return id
}

// seenIn is a creature of the master that Ana sees.
func (w *lateJoinWorld) seenIn(t *testing.T) string {
	t.Helper()
	id := w.npcIn(t)
	if !w.sees(w.ana, id) {
		t.Fatal("Ana does not see the creature: the row checks nothing")
	}
	return id
}

// npcIn is a creature of the master that the players are not told is hidden.
func (w *lateJoinWorld) npcIn(t *testing.T) string {
	t.Helper()
	for _, c := range w.encounterOf(w.ana).GetCombatants() {
		if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_NPC {
			return c.GetId()
		}
	}
	t.Fatal("no creature of the master in Ana's combat")
	return ""
}

// A creature the master keeps hidden leaves while a player's character is under its concentration (#1662): the effect ends,
// the line of the end is one they read, and their log is read again.
func TestALineTheRemovalOfAHiddenCreatureWritesIsReadAgain(t *testing.T) {
	t.Parallel()
	z := newEffTableWith(t, effOptions{fixedOrder: true, noFog: true})
	z.hide("B", true)
	z.castFrom("spell:bless", "B", []string{"ana"}, 10)
	z.mark()
	z.hints.Settle(t)
	sw := z.watchStream(z.ana)
	z.remove("B")
	if got := z.entriesOf(z.ana, playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_ENDED); len(got) == 0 {
		t.Error("Ana reads no line of the effect's end: the row checks nothing")
	}
	must(z.master.play.EndGameSession(t.Context(), rq(&playv1.EndGameSessionRequest{CampaignId: z.campaign, GameSessionId: z.session})))
	select {
	case <-sw.done:
	case <-time.After(30 * time.Second):
		t.Fatal("Ana's stream did not end with the session")
	}
	if got := gameHints(sw.since(1)); !strings.Contains(got, "combat_log_changed") {
		t.Errorf("Ana heard %q, want combat_log_changed among it", got)
	}
}

// A creature of the master seen before and out of sight in the fog of war when it leaves (#1662): the answer to a player's
// since_seq is the whole log when they hold a line of it, and only then.
func TestTheSinceSeqOfAPlayerWithALineOfAnUnseenLeaverAnswersInFull(t *testing.T) {
	t.Parallel()
	w := newLateJoinWorld(t, false)
	id := w.seenIn(t)
	must(w.master.combat.SetCombatantConditions(t.Context(), rq(&playv1.SetCombatantConditionsRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: id, IdempotencyKey: newKey(), Conditions: &playv1.ConditionList{Keys: []string{"condition:prone"}},
	})))
	w.placeForced(w.master, w.encounter.GetId(), placement{id, 15, 2})
	if w.sees(w.ana, id) || w.sees(w.caio, id) {
		t.Fatal("a player sees the creature: the row checks nothing")
	}
	held := map[*person]bool{}
	since := map[*person]int64{}
	for _, p := range []*person{w.ana, w.caio, w.duda} {
		held[p] = slices.ContainsFunc(w.logOfPerson(p), func(l *playv1.CombatLogEntry) bool { return l.GetActorId() == id || l.GetTargetId() == id })
		since[p] = w.logOf(p).GetLastSeq()
	}
	if !held[w.ana] || held[w.caio] && held[w.duda] {
		t.Fatalf("lines of the creature held: Ana %t, Caio %t, Duda %t; want Ana one and somebody none", held[w.ana], held[w.caio], held[w.duda])
	}
	w.remove(t, id)
	for p, want := range held {
		res := must(p.combat.ListCombatLog(t.Context(), rq(&playv1.ListCombatLogRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), SinceSeq: since[p]})))
		if res.GetFull() != want {
			t.Errorf("%s's since_seq answer has full = %t, want %t", p.name, res.GetFull(), want)
		}
	}
}
