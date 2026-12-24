package leaktest

import (
	"slices"
	"testing"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The turn of a creature a player does not see lasts, for that player, until the saving throws that hold it are answered (RN-20).
// (A save that holds nothing, as the one a player's damage asks of a creature they do not see, may still be open when
// the turn passes.)

// orderTurns gives each combatant its initiative and its place in the order, so the turns come in a known order, and
// ends the turn that was shared before it.
func (q *quietSaveTable) orderTurns(t *testing.T, initiative map[string]int) {
	t.Helper()
	for id, n := range initiative {
		if _, err := q.w.pool.Exec(t.Context(), `UPDATE combatants SET initiative = $2, order_index = 100 - $2 WHERE id = $1`, id, n); err != nil {
			t.Fatal(err)
		}
	}
	for range len(initiative) { // the turn that was running may be shared by who no longer shares one
		if len(q.read().GetTurnGroupIds()) == 1 {
			return
		}
		q.masterEndsTurn(t)
	}
	t.Fatal("the shared turn never ended")
}

// seenNPC is the combatant of the creature that is neither the caster, Toren nor the dragon.
func (q *quietSaveTable) seenNPC(t *testing.T) string {
	t.Helper()
	for _, c := range q.read().GetCombatants() {
		if c.GetId() != q.caster && c.GetId() != q.toren && c.GetId() != q.dragon {
			return c.GetId()
		}
	}
	t.Fatal("no seen creature in the combat")
	return ""
}

// masterEndsTurn has the master end the part that runs.
func (q *quietSaveTable) masterEndsTurn(t *testing.T) {
	t.Helper()
	cur := q.read()
	must(q.w.master.combat.EndTurn(t.Context(), rq(&playv1.EndTurnRequest{CampaignId: q.w.campaign, EncounterId: q.encounter, IdempotencyKey: newKey(), ExpectedCombatantId: cur.GetCurrentCombatantId(), ExpectedRound: cur.GetRound()})))
}

// laughter puts Hideous Laughter on the dragon, with its save at the end of the dragon's turn, or at the start of it. With no
// save asked, the effect is there and asks none, so that both tables write the same events.
func (q *quietSaveTable) laughter(t *testing.T, start, asks bool) {
	t.Helper()
	quietEffectDamageSave.setUp(t, q, true)
	sql := ""
	switch {
	case !asks:
		sql = `UPDATE combatant_states SET end_save_ability = NULL WHERE combatant_id = $1`
	case start:
		sql = `UPDATE combatant_states SET start_save_ability = end_save_ability, end_save_ability = NULL WHERE combatant_id = $1`
	default:
		return
	}
	if _, err := q.w.pool.Exec(t.Context(), sql, q.dragon); err != nil {
		t.Fatal(err)
	}
}

// unsee takes the dragon out of the players' sight. It starts hidden by the master; with fog, it is shown and put far away in
// the dark instead.
func (q *quietSaveTable) unsee(t *testing.T, fog bool) {
	t.Helper()
	w, ctx := q.w, t.Context()
	w.encounter = q.read()
	if fog {
		must(w.master.maps.SetMapFog(ctx, rq(&mapsv1.SetMapFogRequest{
			CampaignId: w.campaign, MapId: w.fogMap, FogEnabled: new(true), GroupVision: new(false), BaseLight: mapsv1.LightLevel_LIGHT_LEVEL_DARK.Enum(),
		})))
		w.setHidden(&playv1.Combatant{Id: q.dragon}, false)
		w.placeForced(w.master, q.encounter, placement{q.dragon, 20, 5})
	}
	for _, p := range []*person{w.ana, w.caio} {
		if slices.ContainsFunc(p.currentEncounter(w).GetCombatants(), func(c *playv1.Combatant) bool { return c.GetId() == q.dragon }) {
			t.Fatalf("%s sees the dragon", p.name)
		}
	}
}

// answerSave has the master roll the dragon's save, when one waits: it fails, and the effect stays.
func (q *quietSaveTable) answerSave(t *testing.T, asks bool) {
	t.Helper()
	i := slices.IndexFunc(q.read().GetReactionWindows(), func(rw *playv1.ReactionWindow) bool {
		return rw.GetKind() == playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE
	})
	if (i >= 0) != asks {
		t.Fatalf("a save of the effect is open = %v, want %v", i >= 0, asks)
	}
	if !asks {
		return
	}
	must(q.w.master.lasting.RollEffectSave(t.Context(), rq(&playv1.RollEffectSaveRequest{
		CampaignId: q.w.campaign, EncounterId: q.encounter, WindowId: q.read().GetReactionWindows()[i].GetId(), IdempotencyKey: newKey(),
		Roll: &playv1.RollEffectSaveRequest_D20Face{D20Face: 1},
	})))
}

// turnSaveRead is what the players and the screen read before the turn moves, once it has moved and once the save is
// answered, and the live events each player got from the end of the turn until the answer.
type turnSaveRead struct {
	before, during, after map[string]string
	wait                  map[string][]*playv1.WatchGameSessionResponse
}

// waitEvents runs act and gives the events each player got of it.
func (w *world) waitEvents(act func()) map[string][]*playv1.WatchGameSessionResponse {
	w.t.Helper()
	streams := []*streamWatcher{w.watchStream(w.ana), w.watchStream(w.caio)}
	w.settle(streams...)
	from := make([]int, len(streams))
	for i, sw := range streams {
		from[i] = sw.count()
	}
	act()
	w.settle(streams...)
	out := map[string][]*playv1.WatchGameSessionResponse{}
	for i, sw := range streams {
		out[sw.p.name] = sw.since(from[i])
	}
	return out
}

// turnSaveRun ends the turn that brings the dragon's save: its own, or the one before it for a save at the start.
func turnSaveRun(t *testing.T, start, fog, asks bool) turnSaveRead {
	t.Helper()
	q := newQuietSaveTable(t, true)
	seen := q.seenNPC(t)
	q.orderTurns(t, map[string]int{q.caster: 40, q.toren: 30, seen: 20, q.dragon: 10})
	q.unsee(t, fog)
	on := q.dragon
	if start {
		on = seen
	}
	q.passTurns(t, on)
	q.laughter(t, start, asks)
	out := turnSaveRead{before: q.reads(t)}
	out.wait = q.w.waitEvents(func() { q.masterEndsTurn(t) })
	out.during = q.reads(t)
	q.answerSave(t, asks)
	out.after = q.reads(t)
	return out
}

// sameTurn compares the reads of a table with the save against those of the table with none, where still is what the
// latter reads at the moment the former's save waits.
func sameTurn(t *testing.T, with, without turnSaveRead, still map[string]string) {
	t.Helper()
	sameReads(t, without.before, with.before, "before the turn moves, with the save")
	sameReads(t, still, with.during, "while the save waits")
	sameReads(t, without.after, with.after, "after the answer")
}

// wantHintsOfTheWait checks that every turn_changed a player got says what the player's own read says while the save
// waits: no combatant on turn, and the master's turn.
func wantHintsOfTheWait(t *testing.T, wait map[string][]*playv1.WatchGameSessionResponse) {
	t.Helper()
	for name, events := range wait {
		turns := 0
		for _, ev := range events {
			turn := ev.GetTurnChanged()
			if turn == nil {
				continue
			}
			turns++
			if turn.GetCurrentCombatantId() != "" || !turn.GetMasterTurn() {
				t.Errorf("%s gets %s while the save waits, want no combatant and the master's turn", name, mustJSON(ev))
			}
		}
		if turns == 0 {
			t.Errorf("%s got no turn_changed: there is nothing to check", name)
		}
	}
}

// Two tables that differ only in the save read alike. What may differ is that the turn goes on longer: while the save waits,
// the players and the screen read what the table with no save reads while the creature still acts, and after the answer
// what that table reads once the turn has moved. The live events differ in number because the turn goes on longer, so
// what each turn_changed of the wait says is checked, not how many events there are.
func TestRN10_TheTurnOfAnUnseenCreatureWhileItsSaveWaits(t *testing.T) {
	for name, tc := range map[string]struct{ start, fog bool }{
		"at the start, hidden by the master": {start: true},
		"at the start, unseen in the fog":    {start: true, fog: true},
		"at the end, hidden by the master":   {},
		"at the end, unseen in the fog":      {fog: true},
	} {
		t.Run(name, func(t *testing.T) {
			with, without := turnSaveRun(t, tc.start, tc.fog, true), turnSaveRun(t, tc.start, tc.fog, false)
			still := without.before // the creature's turn still runs: it has not ended its part
			if tc.start {
				still = without.during // the creature's turn has just started
			}
			sameTurn(t, with, without, still)
			wantHintsOfTheWait(t, with.wait)
		})
	}
}

// wantTurnTold checks what both players and the screen are told of the turn: who is on it, and whether it is the master's.
func (q *quietSaveTable) wantTurnTold(t *testing.T, step, current string, masters bool) {
	t.Helper()
	w, ctx := q.w, t.Context()
	for _, p := range []*person{w.ana, w.caio} {
		if got := p.currentEncounter(w); got.GetCurrentCombatantId() != current || got.GetMasterTurn() != masters {
			t.Errorf("%s: %s reads current %q, master's turn %v; want %q, %v", step, p.name, got.GetCurrentCombatantId(), got.GetMasterTurn(), current, masters)
		}
	}
	tv := must(w.master.screen.GetTableScreen(ctx, rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign}))).GetStage().GetCombat()
	if tv == nil || tv.GetMastersTurn() != masters {
		t.Errorf("%s: the screen's combat = %v, want the master's turn %v", step, tv, masters)
	}
}

// jointTurn puts Toren and the hidden dragon at one initiative, puts the effect on the dragon and passes turns until theirs.
func jointTurn(t *testing.T, asks bool) *quietSaveTable {
	t.Helper()
	q := newQuietSaveTable(t, true)
	q.orderTurns(t, map[string]int{q.toren: 40, q.dragon: 40, q.caster: 20, q.seenNPC(t): 10})
	for range 8 {
		ids := q.read().GetTurnGroupIds()
		if slices.Contains(ids, q.toren) && slices.Contains(ids, q.dragon) {
			q.laughter(t, false, asks)
			return q
		}
		q.masterEndsTurn(t)
	}
	t.Fatal("the joint turn never came")
	return nil
}

// endPart has who end the part of the combatant.
func (q *quietSaveTable) endPart(t *testing.T, who *person, id string) error {
	t.Helper()
	_, err := who.combat.EndTurn(t.Context(), rq(&playv1.EndTurnRequest{CampaignId: q.w.campaign, EncounterId: q.encounter, IdempotencyKey: newKey(), ExpectedCombatantId: id, ExpectedRound: q.read().GetRound()}))
	return err
}

// jointTurnRun ends the dragon's part of the turn it shares with Toren, after Toren's own when torenEnded.
func jointTurnRun(t *testing.T, torenEnded, asks bool) turnSaveRead {
	t.Helper()
	q := jointTurn(t, asks)
	if torenEnded {
		if err := q.endPart(t, q.w.caio, q.toren); err != nil {
			t.Fatal(err)
		}
	}
	out := turnSaveRead{before: q.reads(t)}
	if err := q.endPart(t, q.w.master, q.dragon); err != nil {
		t.Fatal(err)
	}
	out.during = q.reads(t)
	q.answerSave(t, asks)
	out.after = q.reads(t)
	return out
}

// The joint turn reads as the same turn with no save. When Toren ends, he ends before the dragon in both tables, so both write the same
// lines the players read: the end of the hidden creature's part is the master's line alone.
func TestRN10_AJointTurnWithAnUnseenCreatureReadsAsOneWithNoSave(t *testing.T) {
	for name, torenEnded := range map[string]bool{"the character still acts": false, "the character has ended its part": true} {
		t.Run(name, func(t *testing.T) {
			with, without := jointTurnRun(t, torenEnded, true), jointTurnRun(t, torenEnded, false)
			still := without.during // Toren still acts, and the dragon's part has ended
			if torenEnded {
				still = without.before // Toren has ended, and the dragon still acts
			}
			sameTurn(t, with, without, still)
		})
	}
}

// takeDodge has Caio take the Dodge action with Toren.
func (q *quietSaveTable) takeDodge(t *testing.T) error {
	t.Helper()
	_, err := q.w.caio.combat.TakeAction(t.Context(), rq(&playv1.TakeActionRequest{CampaignId: q.w.campaign, EncounterId: q.encounter, CombatantId: q.toren, ActionKey: "standard:dodge", IdempotencyKey: newKey()}))
	return err
}

func TestRN10_AJointTurnWithAnUnseenCreatureWhoseSaveWaits(t *testing.T) {
	t.Run("the character still acts", func(t *testing.T) {
		q := jointTurn(t, true)
		if err := q.endPart(t, q.w.master, q.dragon); err != nil {
			t.Fatal(err)
		}
		q.wantTurnTold(t, "the save waits", q.toren, false)
		wantRefusal(t, q.takeDodge(t), "a reaction waits for its answer", playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_PENDING)
		wantRefusal(t, q.endPart(t, q.w.caio, q.toren), "a reaction waits for its answer", playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_PENDING)
	})
	t.Run("the character has ended its part", func(t *testing.T) {
		q := jointTurn(t, true)
		if err := q.endPart(t, q.w.caio, q.toren); err != nil {
			t.Fatal(err)
		}
		if err := q.endPart(t, q.w.master, q.dragon); err != nil {
			t.Fatal(err)
		}
		q.wantTurnTold(t, "the save waits", "", true)
		wantRefusal(t, q.endPart(t, q.w.caio, q.toren), "a reaction waits for its answer", playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_PENDING)
		wantRefusal(t, q.takeDodge(t), "it is not this combatant's turn", playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_YOUR_TURN)
		q.answerSave(t, true)
		q.wantTurnTold(t, "the save is answered", q.caster, false)
	})
}

// The creature comes into sight, or leaves it, while its save waits: each read says what the player sees then.
func TestRN10_TheTurnFollowsTheSightWhileASaveWaits(t *testing.T) {
	q := newQuietSaveTable(t, true)
	q.orderTurns(t, map[string]int{q.caster: 40, q.toren: 30, q.seenNPC(t): 20, q.dragon: 10})
	q.unsee(t, false)
	q.passTurns(t, q.dragon)
	q.laughter(t, false, true)
	q.masterEndsTurn(t)
	w := q.w
	wait := func(step string, told bool) {
		t.Helper()
		for _, p := range []*person{w.ana, w.caio} {
			if got := p.currentEncounter(w).GetReactionWait(); (got != nil) != told {
				t.Errorf("%s: %s reads the wait %v, want one %v", step, p.name, got, told)
			}
		}
	}
	q.wantTurnTold(t, "hidden", "", true)
	wait("hidden", false)
	w.setHidden(&playv1.Combatant{Id: q.dragon}, false)
	q.wantTurnTold(t, "shown", "", false)
	wait("shown", true)
	w.setHidden(&playv1.Combatant{Id: q.dragon}, true)
	q.wantTurnTold(t, "hidden again", "", true)
	wait("hidden again", false)
}
