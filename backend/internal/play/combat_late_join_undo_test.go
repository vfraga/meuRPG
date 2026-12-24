package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The log line of a character that came into a running fight, and the master's "Desfazer" (#1625, C9).

// joinLines are the entries of the log, as u, that say somebody came in.
func (a *armed) joinLines(t *testing.T, u *user, e *playv1.Encounter) []*playv1.CombatLogEntry {
	t.Helper()
	var out []*playv1.CombatLogEntry
	for _, r := range a.log(t, u, e).GetRounds() {
		for _, entry := range r.GetEntries() {
			if entry.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_COMBATANT_JOINED {
				out = append(out, entry)
			}
		}
	}
	return out
}

func TestLateJoinTheLogSaysItCameInToEverybody(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	a.mustJoinLate(t, e, a.bri)
	for name, u := range map[string]*user{"the master": a.master, "its player": a.bia, "another player": a.caio, "a third": a.ana} {
		lines := a.joinLines(t, u, e)
		if len(lines) != 1 || lines[0].GetActorLabel() != "Brisa" || lines[0].GetTargetLabel() != "" {
			t.Errorf("%s reads %v, want one line of Brisa alone", name, lines)
		}
	}
}

// wantUndoable undoes the newest action, as the master.
func (a *armed) wantUndoable(t *testing.T, what string) {
	t.Helper()
	e := a.get(t, a.master)
	id := a.log(t, a.master, e).GetUndoableEventId()
	if id == "" {
		t.Fatalf("nothing to undo, want %s", what)
	}
	if err := a.undo(t, a.master, e, id); err != nil {
		t.Fatalf("UndoLastAction(%s) error = %v", what, err)
	}
}

func TestLateJoinUndoTakesBackTheRollAndThenTheEntry(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	a.mustJoinLate(t, e, a.bri)
	a.lateRoll(t, a.bia, "Brisa", 10)
	a.wantUndoable(t, "the roll")
	if got := byLabel(t, a.get(t, a.master), "Brisa"); got.Initiative != nil || got.InitiativeFace != nil {
		t.Errorf("Brisa after the undo of the roll = %v, want no initiative", got)
	}
	a.wantUndoable(t, "the entry")
	if got := a.get(t, a.master); len(got.GetCombatants()) != 3 || len(a.joinLines(t, a.master, got)) != 0 {
		t.Errorf("after the undo of the entry: %v and %d lines, want Brisa gone", labels(got), len(a.joinLines(t, a.master, got)))
	}
	a.wantOnTurn(t, "the turn is where it was", 1, "Toren")
}

func TestLateJoinTheEndOfATurnClosesTheUndoOfTheEntry(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	a.mustJoinLate(t, e, a.bri)
	id := a.log(t, a.master, e).GetUndoableEventId()
	if id == "" {
		t.Fatal("nothing to undo after the entry")
	}
	a.pass(t)
	if got := a.log(t, a.master, e).GetUndoableEventId(); got == id {
		t.Error("the entry is still offered after a turn passed")
	}
	if err := a.undo(t, a.master, e, id); err == nil {
		t.Error("UndoLastAction of the entry succeeded after a turn passed")
	}
	byLabel(t, a.get(t, a.master), "Brisa")
}

// The undo of the entry leaves nothing behind: creatures, the familiar, concentration and the effects are where they
// were, on the character. The pictures hold every row and what each person reads.
func TestUndoOfALateJoinPutsEverythingBack(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	a.mustCastSummon(t, a.ana, a.pens, findFamiliar, nil, 0, []string{"monster:owl"}, "Nanquim")
	a.mustCastSummon(t, a.ana, a.pens, animateDead, slotOfLevel(3), 0, []string{"monster:skeleton"})
	a.rpcGive(t, longstriderKey, a.pens, rpcSeconds(18))
	e := a.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Toren": 18},
	})
	w := newUndoWatch(t, a)
	w.run(t, "a character comes into the fight", nil, func() { a.mustJoinLate(t, e, a.pens) })
	if n := a.effectRows(t, a.pens.GetId(), longstriderKey); n != 1 {
		t.Errorf("rows of the effect on the character = %d, want 1", n)
	}
	if n := len(a.mustCreatures(t, a.ana, a.pens)); n != 2 {
		t.Errorf("creatures of the character = %d, want 2", n)
	}
}

func TestUndoOfALateInitiativePutsEverythingBack(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	a.mustJoinLate(t, e, a.bri)
	w := newUndoWatch(t, a)
	w.run(t, "the initiative of who came in", nil, func() { a.lateRoll(t, a.bia, "Brisa", 10) })
}

// The Bardic Inspiration die the roll used comes back with the undo of the roll.
func TestUndoOfALateInitiativeGivesTheDieBack(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	giveDieByRow(t, a.h, a.campaignID, a.bri.GetId())
	e = a.mustJoinLate(t, e, a.bri)
	res, err := a.submitInitiative(t, a.bia, e, "Brisa", 7)
	if err != nil || res.GetHeldRollOffer() == nil {
		t.Fatalf("SubmitInitiative() = %v, %v; want the question", res, err)
	}
	dieOn := func() (n int) {
		if err := a.h.pool.QueryRow(t.Context(), `SELECT count(inspiration_sides) FROM combatants WHERE id = $1`, a.id(t, "Brisa")).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	a.h.roller.queue(4)
	if _, err := a.answerHeldRoll(t, a.bia, res.GetHeldRollOffer().GetHoldId(), dieAnswer(true)); err != nil {
		t.Fatalf("AnswerHeldRoll() error = %v", err)
	}
	if dieOn() != 0 {
		t.Fatal("the die was not used")
	}
	a.wantUndoable(t, "the roll")
	if dieOn() != 1 || byLabel(t, a.get(t, a.master), "Brisa").Initiative != nil {
		t.Errorf("after the undo: die %d; want it back and no initiative", dieOn())
	}
}
