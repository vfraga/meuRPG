package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The kept d20, the master's "Desfazer" lines, the turn that nobody who can act holds, and the retries of an entry into a
// running fight (#1625).

// dieHeld is how many Bardic Inspiration dice the combatant holds.
func (a *armed) dieHeld(t *testing.T, label string) int {
	t.Helper()
	var n int
	if err := a.h.pool.QueryRow(t.Context(), `SELECT count(inspiration_sides) FROM combatants WHERE id = $1`, a.id(t, label)).Scan(&n); err != nil {
		t.Fatalf("count the die of %s: %v", label, err)
	}
	return n
}

// passToNextRound passes turns until the round changes.
func (a *armed) passToNextRound(t *testing.T) {
	t.Helper()
	round := a.get(t, a.master).GetRound()
	for range 6 {
		a.pass(t)
		if a.get(t, a.master).GetRound() > round {
			return
		}
	}
	t.Fatalf("the round did not change from %d", round)
}

type lateStaleQuestion struct {
	race       string
	die        bool
	face       int32
	answer     func(*playv1.AnswerHeldRollRequest)
	faces      []int
	want       int32 // the total without Toren's bonus
	diceOfIt   int   // the dice Toren holds after the answer
	diceOfUndo int   // and after the undo of the roll
}

// wantTorensOffer fails unless the player and the master read the question of the hold on Toren.
func (a *armed) wantTorensOffer(t *testing.T, holdID string) {
	t.Helper()
	for name, u := range map[string]*user{"the player": a.caio, "the master": a.master} {
		if got := byLabel(t, a.get(t, u), "Toren").GetHeldRollOffer().GetHoldId(); got != holdID {
			t.Errorf("%s reads the hold %q on Toren, want %q", name, got, holdID)
		}
	}
}

func lateKeptD20OfAnotherRound(t *testing.T, q lateStaleQuestion) {
	t.Helper()
	a := newCastersOf(t, 3, q.race)
	e := a.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Pensantus": 18, "Brisa": 9},
		reveal:  []string{"Goblin"},
		at:      map[string][2]int32{"Goblin": {4, 3}, "Pensantus": {10, 3}, "Brisa": {4, 9}},
	})
	if q.die {
		giveDieByRow(t, a.h, a.campaignID, a.toren.GetId())
	}
	e = a.mustJoinLate(t, e, a.toren)
	res, err := a.submitInitiative(t, a.caio, e, "Toren", q.face)
	if err != nil || res.GetHeldRollOffer() == nil {
		t.Fatalf("SubmitInitiative() = %v, %v; want the question", res, err)
	}
	hold := res.GetHeldRollOffer().GetHoldId()
	a.passToNextRound(t)
	a.wantTorensOffer(t, hold)
	if again, err := a.submitInitiative(t, a.caio, e, "Toren", 5); err == nil {
		t.Fatalf("a second SubmitInitiative in the next round = %v, want it refused while the question waits", again)
	}
	a.wantTorensOffer(t, hold)
	a.h.roller.queue(q.faces...)
	if _, err := a.answerHeldRoll(t, a.caio, hold, q.answer); err != nil {
		t.Fatalf("AnswerHeldRoll() in the next round error = %v", err)
	}
	toren := byLabel(t, a.get(t, a.master), "Toren")
	if toren.GetInitiative() != q.want+toren.GetInitiativeBonus() {
		t.Errorf("Toren's initiative = %d, want %d + %d", toren.GetInitiative(), q.want, toren.GetInitiativeBonus())
	}
	if got := a.dieHeld(t, "Toren"); got != q.diceOfIt {
		t.Errorf("dice after the answer = %d, want %d", got, q.diceOfIt)
	}
	a.wantUndoable(t, "the roll")
	if got := a.dieHeld(t, "Toren"); got != q.diceOfUndo || byLabel(t, a.get(t, a.master), "Toren").Initiative != nil {
		t.Errorf("after the undo: dice %d, want %d and no initiative", got, q.diceOfUndo)
	}
}

func TestLateJoinTheKeptD20OfTheInitiativeOutlivesTheRound(t *testing.T) {
	t.Parallel()
	for name, q := range map[string]lateStaleQuestion{
		"Lucky":              {race: "race:halfling", face: 1, answer: luckyAnswer(14), want: 14},
		"a Bardic die used":  {die: true, face: 7, answer: dieAnswer(true), faces: []int{4}, want: 11, diceOfUndo: 1},
		"a Bardic die saved": {die: true, face: 7, answer: dieAnswer(false), want: 7, diceOfIt: 1, diceOfUndo: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			lateKeptD20OfAnotherRound(t, q)
		})
	}
}

// The die is on the combatant in a running fight, so game time that passes outside it does not take the question away.
func TestLateJoinTheQuestionWithTheDieOnTheCombatantIsNoOrphan(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	giveDieByRow(t, a.h, a.campaignID, a.bri.GetId())
	e = a.mustJoinLate(t, e, a.bri)
	res, err := a.submitInitiative(t, a.bia, e, "Brisa", 7)
	if err != nil || res.GetHeldRollOffer() == nil {
		t.Fatalf("SubmitInitiative() = %v, %v; want the question", res, err)
	}
	gone, err := playdb.New(a.h.pool).DeleteOrphanInspirationHolds(t.Context(), a.campaignID)
	if err != nil || len(gone) != 0 {
		t.Errorf("orphaned holds = %v (%v), want none", gone, err)
	}
}

// undoLines are the entries of the master's log, since the number, that offer "Desfazer", and the last number.
func (a *armed) undoLines(t *testing.T, e *playv1.Encounter, since int64) (lines []*playv1.CombatLogEntry, lastSeq int64) {
	t.Helper()
	res, err := a.master.combat.ListCombatLog(t.Context(), connect.NewRequest(&playv1.ListCombatLogRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), SinceSeq: since}))
	if err != nil {
		t.Fatalf("ListCombatLog(since %d) error = %v", since, err)
	}
	for _, r := range res.Msg.GetRounds() {
		for _, entry := range r.GetEntries() {
			if entry.GetUndoable() {
				lines = append(lines, entry)
			}
		}
	}
	return lines, res.Msg.GetLastSeq()
}

// wantUndoLine fails unless exactly one line offers "Desfazer", that of who came in, in the whole log and after since.
func (a *armed) wantUndoLine(t *testing.T, when string, e *playv1.Encounter, since int64, label string) {
	t.Helper()
	for _, from := range []int64{0, since} {
		lines, _ := a.undoLines(t, e, from)
		if len(lines) != 1 || lines[0].GetKind() != playv1.CombatLogKind_COMBAT_LOG_KIND_COMBATANT_JOINED || lines[0].GetActorLabel() != label {
			t.Errorf("%s (since %d): lines with Desfazer = %v, want the entry of %s alone", when, from, lines, label)
		}
	}
}

func TestLateJoinTheLogOffersUndoOnTheLineOfWhoCameIn(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	a.mustJoinLate(t, e, a.bri)
	_, since := a.undoLines(t, e, 0)
	a.wantUndoLine(t, "after the entry", e, since-1, "Brisa")
	player := a.log(t, a.bia, e)
	a.lateRoll(t, a.bia, "Brisa", 10)
	a.wantUndoLine(t, "after the roll", e, since, "Brisa")
	after := a.log(t, a.bia, e)
	if after.GetLastSeq() != player.GetLastSeq() || after.GetUndoableEventId() != "" {
		t.Errorf("the player's last_seq went from %d to %d with the roll (undoable %q)", player.GetLastSeq(), after.GetLastSeq(), after.GetUndoableEventId())
	}
	_, since = a.undoLines(t, e, 0)
	a.wantUndoable(t, "the roll")
	a.wantUndoLine(t, "after the undo of the roll", e, since, "Brisa")
}

func TestLateJoinSeveralEntriesOfOneAdditionOfferUndoOnOneLine(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Toren": 18},
	})
	a.mustJoinLate(t, e, a.pens, a.bri)
	lines, since := a.undoLines(t, e, 0)
	if len(lines) != 1 {
		t.Fatalf("lines with Desfazer after two came in = %v, want one", lines)
	}
	a.lateRoll(t, a.ana, "Pensantus", 9)
	a.wantUndoLine(t, "after Pensantus's roll", e, since, "Pensantus")
	a.lateRoll(t, a.bia, "Brisa", 9)
	a.wantUndoLine(t, "after Brisa's roll", e, since, "Brisa")
	a.wantUndoable(t, "Brisa's roll")
	a.wantUndoLine(t, "after its undo", e, 0, "Pensantus")
}

func TestLateJoinTheRollOfACreatureOffersUndoOnTheLineOfItsAddition(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	a.mustCastSummon(t, a.ana, a.pens, findFamiliar, nil, 0, []string{"monster:owl"}, "Nanquim")
	e := a.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Toren": 18},
	})
	a.mustJoinLate(t, e, a.pens)
	_, since := a.undoLines(t, e, 0)
	a.lateRoll(t, a.ana, "Nanquim", 9)
	a.wantUndoLine(t, "after the owl's roll", e, since, "Pensantus")
}

// A combatant that is defeated holds nothing: the roll starts the newcomer's turn at once, and that is not undone.
func TestLateJoinWithOnlyADefeatedCombatantOnTurnTheRollStartsTheTurn(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	a.mustJoinLate(t, e, a.bri)
	a.execSQL(t, `UPDATE combatants SET defeated = true WHERE encounter_id = $1 AND label <> 'Brisa'`, e.GetId())
	if _, err := a.endTurnRaw(t, a.master, e, false); err == nil {
		t.Errorf("EndTurn with nobody else able to play succeeded, group %q", group(a.get(t, a.master)))
	}
	if got := a.get(t, a.master); slices.Contains(got.GetTurnGroupIds(), a.id(t, "Brisa")) {
		t.Errorf("Brisa has a turn before she rolled: %v", group(got))
	}
	if got := group(a.lateRoll(t, a.bia, "Brisa", 10)); got != "Brisa" {
		t.Errorf("group after her roll = %q, want Brisa", got)
	}
	if got := a.log(t, a.master, e).GetUndoableEventId(); got != "" {
		t.Errorf("undoable = %q after the roll gave a turn, want nothing", got)
	}
}

func TestUndoOfALateJoinTellsTheFogOfTheSightItGivesBack(t *testing.T) {
	t.Parallel()
	s := newShapers(t)
	a := s.armed
	owl := s.nanquim(t)
	a.placeTokenOn(s.pens.GetId(), 10, 3)
	a.placeCreatureToken(t, owl, 12, 3)
	a.mustSight(t, s.ana, s.pens, true)
	e := a.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Toren": 18},
	})
	a.mustJoinLate(t, e, a.pens)
	before := a.h.vision.n.Load()
	a.wantUndoable(t, "the entry")
	if a.h.vision.n.Load() == before {
		t.Error("the undo of the entry gave the sight back and the fog was not told")
	}
}

// A die that ran out while its question waits leaves nothing to ask: the next roll is a new one, as for every other roll.
func TestLateJoinAQuestionWhoseDieRanOutHoldsNoRoll(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	giveDieByRow(t, a.h, a.campaignID, a.bri.GetId())
	e = a.mustJoinLate(t, e, a.bri)
	if res, err := a.submitInitiative(t, a.bia, e, "Brisa", 7); err != nil || res.GetHeldRollOffer() == nil {
		t.Fatalf("SubmitInitiative() = %v, %v; want the question", res, err)
	}
	a.execSQL(t, `UPDATE combatants SET inspiration_expires_round = 1 WHERE id = $1`, a.id(t, "Brisa"))
	a.passToNextRound(t)
	if got := byLabel(t, a.get(t, a.bia), "Brisa").GetHeldRollOffer(); got != nil {
		t.Errorf("Brisa's question after the die ran out = %v, want none", got)
	}
	if got := byLabel(t, a.lateRoll(t, a.bia, "Brisa", 12), "Brisa"); got.GetInitiative() != 12+got.GetInitiativeBonus() {
		t.Errorf("Brisa's initiative = %d, want 12 + %d", got.GetInitiative(), got.GetInitiativeBonus())
	}
}

// wantEvents fails unless the combat has n events of the kind that say what the filter does.
func (a *armed) wantEvents(t *testing.T, e *playv1.Encounter, kind, key string, n int) {
	t.Helper()
	var got int
	if err := a.h.pool.QueryRow(t.Context(), `SELECT count(*) FROM session_events WHERE encounter_id = $1 AND kind = $2 AND payload ? $3`, e.GetId(), kind, key).Scan(&got); err != nil || got != n {
		t.Errorf("events of %s with %s = %d (%v), want %d", kind, key, got, err, n)
	}
}

func TestLateJoinARetryOfTheEntryAndOfTheRollChangesNothing(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	add := &playv1.AddCombatantsRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), Participants: []*playv1.Participant{{CharacterId: a.bri.GetId()}}}
	first, err := a.master.combat.AddCombatants(t.Context(), connect.NewRequest(add))
	if err != nil {
		t.Fatalf("AddCombatants() error = %v", err)
	}
	again, err := a.master.combat.AddCombatants(t.Context(), connect.NewRequest(add))
	if err != nil || !proto.Equal(first.Msg, again.Msg) {
		t.Errorf("the retry of the entry = %v (%v), want the first answer", again, err)
	}
	if got := a.get(t, a.master); len(got.GetCombatants()) != 4 || len(a.joinLines(t, a.master, got)) != 1 {
		t.Errorf("after the retry: %v and %d lines, want one Brisa and one line", labels(got), len(a.joinLines(t, a.master, got)))
	}
	roll := &playv1.SubmitInitiativeRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Brisa"), IdempotencyKey: newKey(),
		Roll: &playv1.SubmitInitiativeRequest_D20Face{D20Face: 10},
	}
	rolled, err := a.bia.combat.SubmitInitiative(t.Context(), connect.NewRequest(roll))
	if err != nil {
		t.Fatalf("SubmitInitiative() error = %v", err)
	}
	retried, err := a.bia.combat.SubmitInitiative(t.Context(), connect.NewRequest(roll))
	if err != nil || !proto.Equal(rolled.Msg, retried.Msg) {
		t.Errorf("the retry of the roll = %v (%v), want the first answer", retried, err)
	}
	a.wantEvents(t, e, eventInitiativeSubmitted, "late_roll", 1)
}

func TestLateJoinTheWayOfRollingTheTableForcesHoldsInARunningFight(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	e = a.mustJoinLate(t, e, a.bri)
	a.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
	_, err := a.bia.combat.SubmitInitiative(t.Context(), connect.NewRequest(&playv1.SubmitInitiativeRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Brisa"), IdempotencyKey: newKey(),
		Roll: &playv1.SubmitInitiativeRequest_RollInApp{RollInApp: true},
	}))
	wantEncounterBlocked(t, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WRONG_DICE_MODE)
	a.forceDice(t, campaignsv1.DiceMode_DICE_MODE_APP)
	_, err = a.submitInitiative(t, a.bia, e, "Brisa", 10)
	wantEncounterBlocked(t, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WRONG_DICE_MODE)
	a.lateRoll(t, a.master, "Brisa", 10)
}

func TestUndoOfALateAdditionOfAnNPCAndACharacterTakesBothBack(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	want := labels(a.get(t, a.master))
	if _, err := a.master.combat.AddCombatants(t.Context(), connect.NewRequest(&playv1.AddCombatantsRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(),
		Participants: []*playv1.Participant{{CharacterId: a.goblin.GetId()}, {CharacterId: a.bri.GetId()}},
	})); err != nil {
		t.Fatalf("AddCombatants(an NPC and a character) error = %v", err)
	}
	a.wantUndoable(t, "the addition")
	if got := labels(a.get(t, a.master)); !slices.Equal(got, want) {
		t.Errorf("after the undo: %v, want %v", got, want)
	}
}
