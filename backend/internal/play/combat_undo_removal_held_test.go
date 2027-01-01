package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The undo of a removal and what was waiting on a reaction when the combatant left (#2087). These tests need the database.

// removalNotOffered requires that the step the master is offered, if any, is not the removal.
func (a *armed) removalNotOffered(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	var id string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT id FROM session_events WHERE kind = $1`, eventCombatantRemoved).Scan(&id); err != nil {
		t.Fatalf("read the removal's event: %v", err)
	}
	if got := a.log(t, a.master, e).GetUndoableEventId(); got == id {
		t.Errorf("the log offers the undo of the removal %q, want it not offered", got)
	}
}

// Without the Mago there is nobody to counter the cast: it happens in the removal, whose undo would leave its effects.
func TestUndoRemoval_AHeldCastTheRemovalRanIsNotAskedAgain(t *testing.T) {
	t.Parallel()
	a, e := mageFight(t)
	a.pensantusTurn(t, e)
	if _, err := a.castMissile(t, e); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	a.removeReactionCombatant(t, e, "Mago")
	var used int32
	for _, sl := range a.vitals(t, a.pens).GetSpellSlots() {
		used += sl.GetUsed()
	}
	if n := a.countOf(t, `SELECT count(*) FROM pending_damages`); used != 1 || n != 1 {
		t.Errorf("slots spent = %d, pending damages = %d, want the cast to have happened once", used, n)
	}
	if n := a.countOf(t, `SELECT count(*) FROM reaction_holds WHERE state = 'held'`); n != 0 {
		t.Errorf("held = %d, want 0", n)
	}
	if w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL); w != nil {
		t.Errorf("asked again: %v", w)
	}
	a.removalNotOffered(t, e)
}

// The same for a damage between those who stay: Toren's fall waits for the wizard, and lands when she leaves.
func TestUndoRemoval_ADamageTheRemovalLetGoOnIsNotOffered(t *testing.T) {
	t.Parallel()
	r, e := fallingRig(t)
	if status, _ := r.fallOf(t, "Toren"); status != "awaiting_reaction" {
		t.Fatalf("Toren's fall = %s, want it waiting for the reaction", status)
	}
	r.removeReactionCombatant(t, e, "Pensantus")
	if status, _ := r.fallOf(t, "Toren"); status == "awaiting_reaction" {
		t.Errorf("Toren's fall = %s, want it gone on", status)
	}
	r.removalNotOffered(t, e)
}

// bardsOverToren is a fight on the Goblin's turn with two Lore bards, Reator (first to answer) and Brisa, whom the Goblin's attack
// on Toren asks in turn.
func bardsOverToren(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5, abilities(16, 13, 14, 10, 8), []string{battleaxe}, nil)
		a.pens = a.ana.heroWith(t, a.campaignID, "Reator", classLevel("class:bard", 3, "subclass:lore"), abilities(10, 14, 12, 10, 16), []string{rapier}, nil, nil)
		a.bri = a.bia.heroWith(t, a.campaignID, "Brisa", classLevel("class:bard", 3, "subclass:lore"), abilities(10, 14, 12, 10, 16), []string{rapier}, nil, nil)
	})
	e := a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId()}},
		npcRolls: []int{3},
		players:  map[string]int32{"Toren": 18, "Reator": 10, "Brisa": 1},
		reveal:   []string{"Goblin"},
		at:       map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Reator": {4, 4}, "Brisa": {5, 4}},
	})
	e = a.passTo(t, e, "Goblin")
	a.mustAttack(t, a.master, e, "Goblin", sword, "Toren", d20(8)) // 8 + 4 = 12 against Toren's 11
	return a, e
}

// bardWindows are the windows of the two bards, nil for one not asked.
func (a *armed) bardWindows(t *testing.T) (first, second *playv1.ReactionWindow) {
	t.Helper()
	return a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_CUTTING_WORDS), a.windowOf(t, a.bia, playv1.ReactionKind_REACTION_KIND_CUTTING_WORDS)
}

// The second bard leaves while the first is still asked: nothing goes on, so both are asked again after the undo.
func TestUndoRemoval_AQuestionThatStillWaitsIsAskedAsBefore(t *testing.T) {
	t.Parallel()
	a, e := bardsOverToren(t)
	r := takenOut(t, a, e, "Brisa")
	r.wantPasses(t)
	if first, second := a.bardWindows(t); first == nil || second == nil {
		t.Errorf("the windows = %v / %v, want both bards asked", first, second)
	}
}

// The attacker leaves after one bard answered and comes back: the die taken off still counts when the other passes.
func TestUndoRemoval_TheAnswerGivenToTheLeaversAttackStillCounts(t *testing.T) {
	t.Parallel()
	a, e := bardsOverToren(t)
	first, _ := a.bardWindows(t)
	a.mustAnswer(t, a.ana, e, first.GetId(), func(q *playv1.AnswerReactionRequest) {
		q.Answer, q.Roll = playv1.ReactionChoice_REACTION_CHOICE_USE, &playv1.AnswerReactionRequest_Typed{Typed: 3} // 12 - 3 misses
	})
	takenOut(t, a, e, "Goblin").wantPasses(t)
	_, second := a.bardWindows(t)
	if second == nil {
		t.Fatal("the second bard is not asked after the undo")
	}
	a.mustAnswer(t, a.bia, e, second.GetId(), passAnswer)
	if n := a.countOf(t, `SELECT count(*) FROM pending_damages`); n != 0 {
		t.Errorf("pending damages = %d, want 0: the attack misses with the die off", n)
	}
}

func TestUndoRemoval_APlayersCreatureAloneComesBackWhole(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	a.give(t, a.pens, "monster:wolf", "Presa")
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1}, reveal: []string{"Goblin"},
		players: map[string]int32{"Toren": 20, "Pensantus": 15, "Presa": 12, "Sálvia": 3},
		at:      map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Presa": {3, 4}, "Pensantus": {4, 4}, "Sálvia": {8, 8}},
	})
	takenOut(t, a, e, "Presa").wantPasses(t)
}

func TestUndoRemovalRefused_AnNPCThatLeftWhoseSheetIsGone(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	r := takenOut(t, a, a.closeFight(t), "Goblin")
	// A call that deletes a sheet may write a newer step, which would close the way first: the row is deleted directly.
	r.write(t, `DELETE FROM characters WHERE id = $1`, a.goblin.GetId())
	r.wantRefused(t)
}
