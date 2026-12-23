package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// #1257: a call held for a die keeps the rules it broke and no other, and the answer is judged as the member who made the
// call, whoever gives it. These tests need the database (MEURPG_TEST_DATABASE_URL).

// inspiredBrisa is Brisa's turn with a Bardic Inspiration die, on a map wide enough to put the goblin past Guiding Bolt's
// range (column 40, 195 ft) or next to her (column 2).
func inspiredBrisa(t *testing.T, goblinCol int32) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newCasters(t)
	a.useFlatMap(t, 48)
	e := a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId()}},
		npcRolls: []int{3},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 1},
		reveal:   []string{"Goblin"},
		at:       map[string][2]int32{"Toren": {3, 3}, "Goblin": {goblinCol, 5}, "Pensantus": {10, 3}, "Brisa": {1, 5}},
	})
	a.passTo(t, e, "Brisa")
	e = a.get(t, a.master)
	a.giveCombatantDie(t, "Brisa", e)
	return a, e
}

// typedCastD20 types two d20s of 4: the goblin past the normal range is rolled at disadvantage.
func typedCastD20(r *playv1.CastSpellRequest) { r.Roll, r.D20Faces = nil, []int32{4, 4} }

func TestIssue1257_APlayerAnswersTheDieOfTheMastersCastPastTheRange(t *testing.T) {
	t.Parallel()
	a, e := inspiredBrisa(t, 40)
	key := newKey()
	call := func() (*playv1.CastSpellResponse, error) {
		return a.castKey(t, a.master, e, "Brisa", guidingBolt, slotOfLevel(1), a.at(t, "Goblin"),
			confirmingCast(typedCastD20, []playv1.MasterRule{ruleSpellRange, ruleReach}), key)
	}
	res, err := call()
	if err != nil || res.GetCast() != nil || res.GetHeldRollOffer() == nil {
		t.Fatalf("CastSpell(master) = %v, %v; want the die's question and no cast", res, err)
	}
	if _, err := a.answerHeldRoll(t, a.bia, res.GetHeldRollOffer().GetHoldId(), dieAnswer(true)); err != nil {
		t.Fatalf("the player's answer: error = %v", err)
	}
	wantKept(t, "the master", a.loggedRules(t, a.master, e), ruleSpellRange)
	wantKept(t, "the caster's player", a.loggedRules(t, a.bia, e), ruleSpellRange)
	events := a.events(t)
	if _, err := call(); err != nil {
		t.Fatalf("the master's retry of the answered cast: error = %v", err)
	}
	if got := a.events(t); got != events {
		t.Errorf("%d events after the retry, want %d", got, events)
	}
}

func TestIssue1257_ADieOfTheMastersAttackWithAConfirmationIsAnswered(t *testing.T) {
	t.Parallel()
	for name, byMaster := range map[string]bool{"by the player": false, "by the master": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := inspiredBrisa(t, 2)
			res, err := a.attack(t, a.master, e, "Brisa", maceKey, "Goblin", confirmingAttack(d20(4), []playv1.MasterRule{ruleReach}))
			if err != nil || res.GetHeldRollOffer() == nil {
				t.Fatalf("RollAttack(master) = %v, %v; want the die's question", res, err)
			}
			u := a.bia
			if byMaster {
				u = a.master
				a.h.afterThePlayersChance()
			}
			if _, err := a.answerHeldRoll(t, u, res.GetHeldRollOffer().GetHoldId(), dieAnswer(true)); err != nil {
				t.Fatalf("the answer: error = %v", err)
			}
			if !byLabel(t, a.get(t, a.master), "Brisa").GetActionUsed() {
				t.Error("the action is not spent after the answer")
			}
			wantKept(t, "the master", a.loggedRules(t, a.master, e))
		})
	}
}

// answerAfter has Brisa's player attack the goblin and be asked for the die, changes the table, and answers: the player's answer is
// refused for the reason, and the master's asks and keeps nothing.
func answerAfter(t *testing.T, change func(t *testing.T, a *armed, e *playv1.Encounter), refused playv1.EncounterBlockedReason) {
	t.Helper()
	asked := func(t *testing.T) (*armed, *playv1.Encounter, string) {
		t.Helper()
		a, e := inspiredBrisa(t, 2)
		res, err := a.attack(t, a.bia, e, "Brisa", maceKey, "Goblin", d20(4))
		if err != nil || res.GetHeldRollOffer() == nil {
			t.Fatalf("RollAttack(player) = %v, %v; want the die's question", res, err)
		}
		change(t, a, e)
		return a, e, res.GetHeldRollOffer().GetHoldId()
	}
	t.Run("by the player", func(t *testing.T) {
		t.Parallel()
		a, _, hold := asked(t)
		_, err := a.answerHeldRoll(t, a.bia, hold, dieAnswer(true))
		wantEncounterBlocked(t, err, refused)
	})
	t.Run("by the master", func(t *testing.T) {
		t.Parallel()
		a, e, hold := asked(t)
		a.h.afterThePlayersChance()
		if _, err := a.answerHeldRoll(t, a.master, hold, dieAnswer(true)); err != nil {
			t.Fatalf("the master's answer: error = %v", err)
		}
		if !byLabel(t, a.get(t, a.master), "Brisa").GetActionUsed() {
			t.Error("the action is not spent after the answer")
		}
		wantKept(t, "the master", a.loggedRules(t, a.master, e))
	})
}

// The target moved out of reach after the player's attack was made.
func TestIssue1257_ADieOfAPlayersAttackAnsweredAfterTheTargetMovedAway(t *testing.T) {
	t.Parallel()
	answerAfter(t, func(t *testing.T, a *armed, e *playv1.Encounter) {
		t.Helper()
		if _, err := a.master.combat.MoveCombatant(t.Context(), connect.NewRequest(&playv1.MoveCombatantRequest{
			CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Goblin"), IdempotencyKey: newKey(), Col: 30, Row: 5,
		})); err != nil {
			t.Fatalf("MoveCombatant() error = %v", err)
		}
	}, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_OUT_OF_REACH)
}

// Total cover appeared after the player's attack was made.
func TestIssue1259_ADieOfAPlayersAttackAnsweredAfterTheTargetGotTotalCover(t *testing.T) {
	t.Parallel()
	answerAfter(t, func(t *testing.T, a *armed, _ *playv1.Encounter) {
		t.Helper()
		(&cave{armed: a}).mark(t, "Goblin", playv1.CoverDegree_COVER_DEGREE_TOTAL)
	}, reasonCoverTotal)
}

// What refuses the call whatever is confirmed comes before the warning.
func TestIssue1257_AnOpenQuestionRefusesTheCastBeforeTheWarning(t *testing.T) {
	t.Parallel()
	a, e := inspiredBrisa(t, 40)
	cast := func(confirmed ...playv1.MasterRule) (*playv1.CastSpellResponse, error) {
		return a.cast(t, a.master, e, "Brisa", guidingBolt, slotOfLevel(1), a.at(t, "Goblin"), confirmingCast(typedCastD20, confirmed))
	}
	if res, err := cast(ruleSpellRange); err != nil || res.GetHeldRollOffer() == nil {
		t.Fatalf("CastSpell(master) = %v, %v; want the die's question", res, err)
	}
	_, err := cast()
	wantResourceBlocked(t, err, playv1.ResourceBlockedReason_RESOURCE_BLOCKED_REASON_INSPIRATION_PENDING)
}
