package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

func TestUndoTurnEnd_AnotherCombatantsStaleQuestionComesBack(t *testing.T) {
	t.Parallel()
	anotherHeldRollGoesStale(t)
}

// Brisa asks about a reaction on Pensantus' turn, and the question is of no use once her own turn begins.
func anotherHeldRollGoesStale(t *testing.T) {
	t.Helper()
	a, e := brisaFight(t, true)
	a.mustEndTurn(t, a.master, e)
	e = a.passTo(t, e, "Pensantus")
	a.h.roller.queue(4)
	if _, err := a.attack(t, a.bia, e, "Brisa", maceKey, "Goblin", func(r *playv1.RollAttackRequest) {
		inAppRoll(r)
		r.AsReaction = true
	}); err != nil {
		t.Fatalf("the reaction that holds: error = %v", err)
	}
	a.wantWritten(t, `SELECT count(*) FROM inspiration_holds`)
	theEndGoesBack(t, a, e, newUndoWatch(t, a))
}

// The ogre has an offer on Toren, who shares its turn and still acts, and falls beside a flaming sphere as its own part ends.
func TestUndoTurnEnd_TheOfferOfWhoFellWaitsAgain(t *testing.T) {
	t.Parallel()
	c := sphereCave(t)
	e := c.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: c.ogre.GetId()}}, npcRolls: []int{19}, // Toren has 19 too, with his bonus
		players: map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 5}, reveal: []string{"Ogro"},
		at: map[string][2]int32{"Toren": {5, 7}, "Pensantus": {9, 7}, "Brisa": {3, 7}, "Ogro": {16, 7}},
	})
	c.mustCastArea(t, c.caio, "Toren", flamingSphereKey, slotOfLevel(2), at(13, 7), nil)
	c.execSQL(t, `UPDATE combatants SET hp_current = 1, grid_col = 14, grid_row = 7 WHERE id = $1`, c.id(t, "Ogro"))
	if _, err := c.offer(t, c.master, e, "Toren", "Ogro"); err != nil {
		t.Fatalf("OfferOpportunity() error = %v", err)
	}
	newUndoWatch(t, c.armed).run(t, "the end of the ogre's part", waitsFromTheUndo, func() {
		if _, err := c.endPart(t, c.master, e, "Ogro"); err != nil {
			t.Fatalf("EndTurn(the ogre's part) error = %v", err)
		}
		c.wantWritten(t, `SELECT count(*) FROM opportunity_offers WHERE state = 'skipped'`)
	})
	c.wantWritten(t, `SELECT count(*) FROM opportunity_offers WHERE state = 'pending'`)
}

func TestUndoTurnEnd_TwoEndsGoBackOneByOne(t *testing.T) {
	t.Parallel()
	a, e := turnsFight(t)
	w := newUndoWatch(t, a)
	first := w.picture(t)
	a.mustEndTurn(t, a.master, e)
	second := w.picture(t)
	a.mustEndTurn(t, a.master, e)
	for i, want := range [][]string{second, first} {
		if err := a.undo(t, a.master, e, a.log(t, a.master, e).GetUndoableEventId()); err != nil {
			t.Fatalf("UndoLastAction(%d) error = %v", i+1, err)
		}
		if d := difference(want, w.picture(t)); len(d) != 0 {
			t.Errorf("after undo %d the picture differs: %v", i+1, d)
		}
	}
}

// The lines an end of turn wrote go back with it, but a dropped damage's, which has its own undo.
func TestUndoTurnEnd_TheLinesGoBackButADroppedDamages(t *testing.T) {
	t.Parallel()
	a, e := turnsFight(t)
	a.h.roller.queue(19)
	a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", inAppRoll)
	a.effectEnding(t, e, "Toren", "end_of_turn")
	a.mustEndTurnDiscarding(t, e)
	a.wantWritten(t, `SELECT count(*) FROM session_events WHERE kind = 'lasting_effect_ended'`)
	if err := a.undo(t, a.master, e, a.log(t, a.master, e).GetUndoableEventId()); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}
	for query, want := range map[string]int{
		`SELECT count(*) FROM session_events l JOIN session_events u ON u.kind = 'action_undone' AND u.payload->'undone_also' ? l.id::text WHERE l.kind = 'lasting_effect_ended'`: 1,
		`SELECT count(*) FROM session_events l JOIN session_events u ON u.kind = 'action_undone' AND u.payload->'undone_also' ? l.id::text WHERE l.kind = 'damage_discarded'`:     0,
		`SELECT count(*) - count(DISTINCT also.id) FROM session_events, jsonb_array_elements_text(payload->'undone_also') also(id) WHERE kind = 'action_undone'`:                  0,
	} {
		if got := a.countOf(t, query); got != want {
			t.Errorf("%s = %d, want %d", query, got, want)
		}
	}
}

// The question of the turn's own roll, dropped by the master's end of it, is written again, with the Inspiration spent as it was.
func TestUndoTurnEnd_TheDroppedQuestionOfTheTurnComesBack(t *testing.T) {
	t.Parallel()
	for _, q := range turnQuestions {
		for name, left := range map[string]bool{"": true, ", the Inspiration gone since": false} {
			t.Run(q.name+name, func(t *testing.T) {
				t.Parallel()
				droppedQuestionComesBack(t, q, left)
			})
		}
	}
}

// droppedQuestionComesBack asks q on Toren's turn, has the master end it and undo; with left false the Inspiration the end gave back is
// gone before the undo. The question is then answered.
func droppedQuestionComesBack(t *testing.T, q turnQuestion, left bool) {
	t.Helper()
	f := newHalflingFavorFight(t)
	w := newUndoWatch(t, f.armed)
	id := q.ask(t, f)
	before := w.picture(t)
	if err := f.endTurnOfToren(t, f.master, newKey()); err != nil {
		t.Fatalf("the master's EndTurn() error = %v", err)
	}
	if !left {
		f.execSQL(t, `DELETE FROM character_favor`)
	}
	if err := f.undo(t, f.master, f.e, f.log(t, f.master, f.e).GetUndoableEventId()); err != nil {
		t.Fatalf("UndoLastAction(the end) error = %v", err)
	}
	if left {
		if d := difference(before, w.picture(t)); len(d) != 0 {
			t.Errorf("after the undo the picture differs: %v", d)
		}
	}
	if got := f.countOf(t, `SELECT count(*) FROM inspiration_holds WHERE favor_spent`); got != map[bool]int{true: 1}[left] || f.rows(t) != 0 {
		t.Errorf("questions that spent the Inspiration = %d, Inspiration rows = %d", got, f.rows(t))
	}
	if _, err := f.answerHeldRoll(t, f.caio, id, q.answer); err != nil {
		t.Errorf("AnswerHeldRoll() after the undo error = %v", err)
	}
}

// A spend the master was asked to refund: the end of the turn closes the question as kept, and its undo asks it again.
func TestUndoTurnEnd_TheRefundQuestionOfADroppedRollIsOpenAgain(t *testing.T) {
	t.Parallel()
	f := newHalflingFavorFight(t)
	w := newUndoWatch(t, f.armed)
	turnQuestions[0].ask(t, f)
	f.execSQL(t, `WITH p AS (INSERT INTO favor_refund_prompts (campaign_id, game_session_id, character_id, roll_label_pt, hidden_sources)
		SELECT campaign_id, $1, character_id, 'Ataque', '{}' FROM inspiration_holds RETURNING id) UPDATE inspiration_holds SET favor_prompt_id = p.id FROM p`, f.sessionID)
	theEndGoesBack(t, f.armed, f.e, w)
	f.wantWritten(t, `SELECT count(*) FROM favor_refund_prompts`)
}
