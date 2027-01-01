package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// passedOverMark is something the undo passes over.
type passedOverMark func(t *testing.T, a *armed, e *playv1.Encounter)

func hideTheGoblin(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	a.masterHides(t, e, "Goblin", true)
}

func coverTheGoblin(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.master.combat.SetCombatantCover(t.Context(), connect.NewRequest(&playv1.SetCombatantCoverRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Goblin"), IdempotencyKey: newKey(), Cover: playv1.CoverDegree_COVER_DEGREE_HALF,
	})); err != nil {
		t.Fatalf("SetCombatantCover() error = %v", err)
	}
}

func adjustPensantus(t *testing.T, a *armed, _ *playv1.Encounter) {
	t.Helper()
	a.correct(t, a.pens, hpIs(3))
}

// wantBeforeLeavingBack hits the Goblin, takes Brisa out with the mark before or after that, and requires that the hit is
// offered only once the removal is undone, and that asking for it before writes nothing.
func wantBeforeLeavingBack(t *testing.T, mark passedOverMark, after bool) {
	t.Helper()
	a, e, last := hitOnGoblin(t)
	if last == "" {
		t.Fatal("nothing to undo before the removal: the rest proves nothing")
	}
	if !after {
		mark(t, a, e)
	}
	a.removeFromCombat(t, e, "Brisa")
	if after {
		mark(t, a, e)
	}
	removal := a.log(t, a.master, e).GetUndoableEventId()
	if removal == "" || removal == last {
		t.Fatalf("undoable event = %q, want the removal", removal)
	}
	const written = `SELECT (SELECT count(*) FROM session_events) + (SELECT count(*) FROM pending_damages)`
	before := a.countOf(t, written)
	wantCode(t, "the undo of the hit under the removal", a.undo(t, a.master, e, last), connect.CodeAborted)
	if got := a.countOf(t, written); got != before {
		t.Errorf("rows after the refused undo = %d, want %d: nothing is written", got, before)
	}
	if err := a.undo(t, a.master, e, removal); err != nil {
		t.Fatalf("the undo of the removal = %v", err)
	}
	if got := labels(a.get(t, a.master)); !slices.Contains(got, "Brisa") {
		t.Errorf("combatants = %v, want Brisa back", got)
	}
	a.wantUndone(t, e, last)
}

// The removal of a player's character is a step of the undo: the action before it is offered once it is undone, also with
// what the undo passes over between them or after it. An "Ajustar" of somebody who stays does not refuse the undo.
func TestTheActionBeforeACharacterLeftComesBackAfterTheRemoval(t *testing.T) {
	t.Parallel()
	marks := map[string]passedOverMark{"a creature hidden": hideTheGoblin, "a cover marked": coverTheGoblin, "an Ajustar": adjustPensantus}
	for name, mark := range marks {
		t.Run(name+" before the removal", func(t *testing.T) {
			t.Parallel()
			wantBeforeLeavingBack(t, mark, false)
		})
		t.Run(name+" after the removal", func(t *testing.T) {
			t.Parallel()
			wantBeforeLeavingBack(t, mark, true)
		})
	}
}

// liveAreas counts the areas that are on the map.
const liveAreas = `SELECT count(*) FROM spell_zones WHERE ended_at IS NULL`

// An end of turn older than a removal is offered once the removal is undone, with what the leaver had put on the fight
// back. An end after the removal goes back whole, and the removal is the step under it.
func TestAnEndOfTurnOlderThanARemovalGoesBackAfterIt(t *testing.T) {
	t.Parallel()
	c := druidCave(t)
	e := c.zoneFight(t)
	c.mustCastArea(t, c.caio, "Toren", moonbeamKey, slotOfLevel(2), at(20, 7), nil)
	c.wantWritten(t, liveAreas)
	w := newUndoWatch(t, c.armed) // before the removal: its corrections are steps of the session, which close its undo
	e = c.mustEndTurn(t, c.master, e)
	older := c.log(t, c.master, e).GetUndoableEventId()
	if older == "" {
		t.Fatal("the end before the removal is not offered: the rest proves nothing")
	}
	c.armed.removeFromCombat(t, e, "Toren")
	removal := c.log(t, c.master, e).GetUndoableEventId()
	if removal == "" || removal == older {
		t.Fatalf("undoable event after the removal = %q, want the removal", removal)
	}
	wantCode(t, "the undo of the older end", c.undo(t, c.master, e, older), connect.CodeAborted)
	if n := c.countOf(t, liveAreas); n != 0 {
		t.Errorf("areas after their caster left = %d, want none", n)
	}
	theEndGoesBack(t, c.armed, e, w)
	if err := c.undo(t, c.master, e, removal); err != nil {
		t.Fatalf("the undo of the removal = %v", err)
	}
	if n := c.countOf(t, liveAreas); n != 1 {
		t.Errorf("areas after the removal was undone = %d, want 1", n)
	}
	c.wantUndone(t, e, older)
}
