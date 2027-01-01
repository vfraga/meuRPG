package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// How long the copy of who left a running fight (table removed_rows) is there: from the removal until its undo or the end
// of the fight, and never for a removal during setup. These tests need the database.

const removedRowCount = `SELECT count(*) FROM removed_rows`

// twoRemovals is closeFight with Toren and Brisa taken out, both removals standing.
func twoRemovals(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmed(t)
	e := a.closeFight(t)
	a.mustRemove(t, e, "Toren")
	a.mustRemove(t, e, "Brisa")
	a.wantRemovedRows(t, "after two removals", 2)
	return a, e
}

func (a *armed) wantRemovedRows(t *testing.T, when string, want int) {
	t.Helper()
	if n := a.countOf(t, removedRowCount); n != want {
		t.Errorf("%s: %d copies, want %d", when, n, want)
	}
}

func copyUntilTheUndo(t *testing.T) {
	t.Helper()
	a := newArmed(t)
	e := a.closeFight(t)
	a.mustRemove(t, e, "Toren")
	a.wantRemovedRows(t, "after the removal", 1)
	a.undoLast(t, e)
	a.wantRemovedRows(t, "after its undo", 0)
}

func noCopyInSetup(t *testing.T) {
	t.Helper()
	a := newArmed(t)
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{3},
		players: map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 1}, setup: true,
	})
	a.mustRemove(t, e, "Goblin")
	a.wantRemovedRows(t, "after a removal in setup", 0)
	if id := a.log(t, a.master, e).GetUndoableEventId(); id != "" {
		t.Errorf("undoable after a removal in setup = %q, want nothing", id)
	}
	wantCode(t, "the undo of a removal in setup", a.undo(t, a.master, e, newKey()), connect.CodeFailedPrecondition)
}

func noCopyAfterTheFight(t *testing.T) {
	t.Helper()
	a, e := twoRemovals(t)
	a.endCombat(t, e)
	a.wantRemovedRows(t, "after EndEncounter", 0)
}

func noCopyAfterTheSession(t *testing.T) {
	t.Helper()
	a, _ := twoRemovals(t)
	a.endSession(t)
	a.wantRemovedRows(t, "after EndGameSession with the fight open", 0)
}

func copyKeptByARefusedUndo(t *testing.T) {
	t.Helper()
	a := newArmed(t)
	e := a.closeFight(t)
	a.mustRemove(t, e, "Toren")
	removal := a.log(t, a.master, e).GetUndoableEventId()
	a.correct(t, a.toren, hpIs(3)) // outside the fight, so the sheet is not as the removal left it
	wantEncounterBlocked(t, a.undo(t, a.master, e, removal), playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_UNDO_TARGET_CHANGED)
	a.wantRemovedRows(t, "after the refused undo", 1)
}

func TestTheCopyOfWhoLeftLastsUntilTheUndoOrTheEnd(t *testing.T) {
	t.Parallel()
	for name, row := range map[string]func(t *testing.T){
		"a removal from a running fight, and its undo": copyUntilTheUndo,
		"a removal during setup":                       noCopyInSetup,
		"the fight ends":                               noCopyAfterTheFight,
		"the session ends with the fight open":         noCopyAfterTheSession,
		"a refused undo":                               copyKeptByARefusedUndo,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			row(t)
		})
	}
}

// eightWolves casts Conjurar Animais as Sálvia for eight beasts of challenge rating 1/4, the most the spell gives.
func (a *armed) eightWolves(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.cast(t, a.bia, e, "Sálvia", conjureAnimals, slotOfLevel(3), nil, func(r *playv1.CastSpellRequest) {
		r.Roll = &playv1.CastSpellRequest_D20Face{D20Face: 11}
		r.Summon = &playv1.SummonChoice{Option: 3, CreatureKeys: slices.Repeat([]string{"monster:wolf"}, 8)}
	}); err != nil {
		t.Fatalf("CastSpell(Conjure Animals) error = %v", err)
	}
}

// The event of a removal with the most creatures a spell brings is written, and the removal goes back.
func TestADruidLeavingWithEightWolvesIsWrittenAndUndone(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	e := a.toSalvia(t, a.summonersFight(t))
	a.eightWolves(t, e)
	before := labels(a.get(t, a.master))
	a.mustRemove(t, e, "Sálvia")
	a.wantRemovedRows(t, "after the removal", 1)
	a.undoLast(t, e)
	if got := labels(a.get(t, a.master)); !slices.Equal(got, before) {
		t.Errorf("combatants after the undo = %v, want %v", got, before)
	}
}
