package play

import (
	"testing"
	"time"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The master's confirmed_rules and the table's typed dice on a roll held for a question (RN-31, #938): the hold keeps only
// the rules the change breaks, so a confirmation that nothing needed is left out of the kept request, and the first call
// sent again after the answer must still be the same call.

// A master's attack for a player with a typed d20 and the typed die of Bless, confirming a rule it does not break.
func TestAHeldAttackWithAnUnneededConfirmedRuleIsTheSameCallWhenSentAgain(t *testing.T) {
	t.Parallel()
	a := newLuckyTable(t)
	e := a.luckyInspired(t)
	a.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
	a.mustAddEffect(t, e, blessKey, []string{"Pipo"}, a.rounds(t, 10, "Pipo"))
	key := newKey()
	send := func() (*playv1.RollAttackResponse, error) {
		return a.attack(t, a.master, e, "Pipo", battleaxe, "Goblin", confirmingAttack(func(r *playv1.RollAttackRequest) {
			d20(14)(r)
			r.ExtraDieFaces, r.IdempotencyKey = []int32{3}, key
		}, []playv1.MasterRule{ruleReach}))
	}
	held, err := send()
	if err != nil || held.GetHeldRollOffer() == nil {
		t.Fatalf("RollAttack() = %v, %v; want the die's question", held, err)
	}
	a.h.clock.advance(heldPlayerFirst + time.Second) // the player had the first seconds: the master answers his own call
	answer, err := a.answer(t, a.master, e, held.GetHeldRollOffer().GetHoldId(), keepTheDie)
	if err != nil || answer.GetAttack().GetRoll() == nil {
		t.Fatalf("AnswerBardicInspiration() = %v, %v; want the attack", answer, err)
	}
	events := a.events(t)
	again, err := send()
	if err != nil {
		t.Fatalf("the call again error = %v, want the written attack", err)
	}
	wantSameAttack(t, again.GetRoll(), answer.GetAttack().GetRoll())
	if got := a.events(t); got != events {
		t.Errorf("%d events after the call again, want %d: nothing rolled twice", got, events)
	}
}

// The release of a readied attack by the master, with the same confirmation and typed dice, held for the readier's die.
func TestAReleasedReadiedAttackWithAnUnneededConfirmedRuleIsTheSameAnswerWhenSentAgain(t *testing.T) {
	t.Parallel()
	a, e, w := physicalRelease(t)
	a.execSQL(t, `UPDATE combatants SET inspiration_sides = 8, inspiration_from = $2, inspiration_expires_round = 50 WHERE id = $1`, a.id(t, "Toren"), a.id(t, "Pensantus"))
	key := newKey()
	set := func(r *playv1.AnswerReactionRequest) {
		useTyped(15)(r)
		r.ExtraDieFaces, r.IdempotencyKey = []int32{3}, key
		r.ConfirmedRules = []playv1.MasterRule{ruleReach}
	}
	held := a.mustAnswer(t, a.master, e, w.GetId(), set)
	if held.GetHeldRollOffer() == nil || held.GetAttackRoll().GetOutcome() != playv1.AttackOutcome_ATTACK_OUTCOME_UNSPECIFIED {
		t.Fatalf("AnswerReaction() = %v; want the die's question and no outcome yet", held)
	}
	a.h.clock.advance(heldPlayerFirst + time.Second) // the player had the first seconds: the master answers his own call
	answer, err := a.answer(t, a.master, e, held.GetHeldRollOffer().GetHoldId(), keepTheDie)
	if err != nil || answer.GetAttack().GetRoll() == nil {
		t.Fatalf("AnswerBardicInspiration() = %v, %v; want the attack", answer, err)
	}
	events := a.events(t)
	again := a.mustAnswer(t, a.master, e, w.GetId(), set)
	if !again.GetResult().GetUsed() {
		t.Errorf("the answer again = %v, want the use", again.GetResult())
	}
	wantSameAttack(t, again.GetAttackRoll(), answer.GetAttack().GetRoll())
	if got := a.events(t); got != events {
		t.Errorf("%d events after the answer again, want %d: nothing rolled twice", got, events)
	}
}

// wantSameAttack checks the two tell one roll: the d20, the effect's die and the total.
func wantSameAttack(t *testing.T, got, want *playv1.AttackRoll) {
	t.Helper()
	g, w := got.GetD20(), want.GetD20()
	if g.GetTotal() != w.GetTotal() || len(g.GetExtraDice()) != 1 || g.GetExtraDice()[0].GetFace() != 3 {
		t.Errorf("the roll = %v, want %v with the typed d4", g, w)
	}
}
