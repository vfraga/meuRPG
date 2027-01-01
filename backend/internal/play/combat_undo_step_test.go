package play

import (
	"fmt"
	"testing"

	"google.golang.org/protobuf/proto"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// ListCombatLogResponse.undo_step says what UndoLastAction takes back, from the event and not from the line that offers it.
// These tests need the database, but for the table of kinds.

const (
	stepRolled    = playv1.UndoStepKind_UNDO_STEP_KIND_DAMAGE_ROLLED
	stepApplied   = playv1.UndoStepKind_UNDO_STEP_KIND_DAMAGE_APPLIED
	stepDiscarded = playv1.UndoStepKind_UNDO_STEP_KIND_DAMAGE_DISCARDED
)

// wantStep wants the master's log to say this step, nil for none.
func (a *armed) wantStep(t *testing.T, when string, e *playv1.Encounter, want *playv1.UndoStep) {
	t.Helper()
	if got := a.log(t, a.master, e).GetUndoStep(); !proto.Equal(got, want) {
		t.Errorf("%s: undo_step = %v, want %v", when, got, want)
	}
}

// stepOf is a step of the kind with the creatures of those labels, "" for none.
func (a *armed) stepOf(t *testing.T, kind playv1.UndoStepKind, actor, target string) *playv1.UndoStep {
	t.Helper()
	s := &playv1.UndoStep{Kind: kind}
	if actor != "" {
		s.ActorCombatantId = a.id(t, actor)
	}
	if target != "" {
		s.TargetCombatantId = a.id(t, target)
	}
	return s
}

// damageStep is stepOf with the amount.
func (a *armed) damageStep(t *testing.T, kind playv1.UndoStepKind, actor, target string, amount int32) *playv1.UndoStep {
	t.Helper()
	s := a.stepOf(t, kind, actor, target)
	s.Amount = amount
	return s
}

// goblinHurtsToren has the goblin hit Toren and roll the damage, which waits for the master.
func goblinHurtsToren(t *testing.T) (a *armed, e *playv1.Encounter, pendingID string, amount int32) {
	t.Helper()
	a = newArmed(t)
	e = a.threeAndAGoblin(t)
	a.passTo(t, e, "Goblin")
	a.h.roller.queue(15)
	pendingID = a.mustAttack(t, a.master, e, "Goblin", sword, "Toren", inAppRoll).GetPendingDamage().GetId()
	a.h.roller.queue(3)
	amount = a.mustDamage(t, a.master, e, pendingID, inAppDamage).GetPendingDamage().GetAmount()
	return a, e, pendingID, amount
}

func TestUndoStep_EachStepOfAnAttackSaysItsOwn(t *testing.T) {
	t.Parallel()
	a, e, id, n := goblinHurtsToren(t)
	if _, err := a.settle(t, a.master, e, id, true); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
	a.wantStep(t, "the damage applied", e, a.damageStep(t, stepApplied, "Goblin", "Toren", n))
	a.undoLast(t, e)
	a.wantStep(t, "the damage rolled", e, a.damageStep(t, stepRolled, "Goblin", "Toren", n))
	a.undoLast(t, e)
	a.wantStep(t, "the attack, which the line says", e, nil)
}

func TestUndoStep_ADamageDiscarded(t *testing.T) {
	t.Parallel()
	a, e, id, n := goblinHurtsToren(t)
	if _, err := a.settle(t, a.master, e, id, false); err != nil {
		t.Fatalf("DiscardPendingDamage() error = %v", err)
	}
	a.wantStep(t, "the damage discarded", e, a.damageStep(t, stepDiscarded, "Goblin", "Toren", n))
}

// What was dropped is said by what there was: whether anybody had rolled it, and whether it heals.
func TestUndoStep_WhatWasDroppedSaysItsRollAndItsHeal(t *testing.T) {
	t.Parallel()
	hit := func(t *testing.T) (*armed, *playv1.Encounter, string) {
		t.Helper()
		a := newArmed(t)
		e := a.threeAndAGoblin(t)
		return a, e, a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", d20(15)).GetPendingDamage().GetId()
	}
	cure := func(t *testing.T) (*armed, *playv1.Encounter, string) {
		t.Helper()
		a := newCasters(t)
		e := a.castersFight(t, 1)
		a.passTo(t, e, "Brisa")
		cast := a.mustCast(t, a.bia, e, "Brisa", cureWounds, slotOfLevel(1), a.at(t, "Toren"), noCastRoll)
		return a, e, a.targetOf(t, e, cast, "Toren").GetPendingDamageId()
	}
	for _, c := range []struct {
		name          string
		fight         func(*testing.T) (*armed, *playv1.Encounter, string)
		actor, target string
		heal          bool
	}{{"a damage", hit, "Toren", "Goblin", false}, {"a cure", cure, "Brisa", "Toren", true}} {
		for _, byEnd := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s nobody rolled, dropped by the end of the turn %t", c.name, byEnd), func(t *testing.T) {
				t.Parallel()
				a, e, id := c.fight(t)
				a.drop(t, e, id, byEnd)
				want := a.stepOf(t, stepDiscarded, c.actor, c.target)
				want.NotRolled, want.Heal = true, c.heal
				a.wantStep(t, "the drop", e, want)
			})
		}
	}
	t.Run("a damage somebody rolled", func(t *testing.T) {
		t.Parallel()
		a, e, id, n := goblinHurtsToren(t)
		a.drop(t, e, id, true)
		a.wantStep(t, "the drop", e, a.damageStep(t, stepDiscarded, "Goblin", "Toren", n))
	})
}

// A fall is rolled before the question of Feather Fall: dropped while it waits, it keeps its amount. A fall has no attacker: the actor
// is who fell.
func TestUndoStep_ARolledFallDroppedWhileItWaitsKeepsItsAmount(t *testing.T) {
	t.Parallel()
	r, e := fallingRig(t)
	status, amount := r.fallOf(t, "Toren")
	if status != pendingAwaitingReaction || amount == 0 {
		t.Fatalf("Toren's fall = %s for %d, want it rolled and waiting for the reaction", status, amount)
	}
	var id string
	if err := r.h.pool.QueryRow(t.Context(), `SELECT id FROM pending_damages WHERE trap_point_id IS NOT NULL`).Scan(&id); err != nil {
		t.Fatalf("find the fall: %v", err)
	}
	r.drop(t, e, id, false)
	r.wantStep(t, "the drop", e, r.damageStep(t, stepDiscarded, "Toren", "Toren", amount))
}

// drop drops the damage by the master's "Não aplicar", or by the end of the turn, whose own step he takes back first.
func (a *armed) drop(t *testing.T, e *playv1.Encounter, id string, byEnd bool) {
	t.Helper()
	if byEnd {
		a.mustEndTurnDiscarding(t, e)
		a.mustUndo(t, e)
		return
	}
	if _, err := a.settle(t, a.master, e, id, false); err != nil {
		t.Fatalf("DiscardPendingDamage() error = %v", err)
	}
}

// The turns started again by the master have nobody who ended a turn.
func TestUndoStep_TheTurnsStartedAgainNameNobody(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.threeAndAGoblin(t)
	a.orphan(t)
	a.execSQL(t, `UPDATE encounters SET current_combatant_id = NULL`)
	a.mustEndTurnRaw(t, e)
	a.wantStep(t, "the restart", e, a.stepOf(t, playv1.UndoStepKind_UNDO_STEP_KIND_TURN_ENDED, "", ""))
}

func TestUndoStep_ADamageThatLandedAtOnce(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.threeAndAGoblin(t)
	a.h.roller.queue(15)
	id := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", inAppRoll).GetPendingDamage().GetId()
	a.h.roller.queue(3)
	want := a.damageStep(t, stepRolled, "Toren", "Goblin", a.mustDamage(t, a.caio, e, id, inAppDamage).GetPendingDamage().GetAmount())
	want.AppliedAtOnce = true
	a.wantStep(t, "the damage on a creature", e, want)
}

func TestUndoStep_TheSecondTargetOfASpellIsNamed(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFight(t, 1)
	cast := a.mustCast(t, a.ana, e, "Pensantus", magicMissileSpell, slotOfLevel(1), []*playv1.SpellTarget{darts(a, t, "Toren", 2), darts(a, t, "Brisa", 1)}, noCastRoll)
	first := a.targetOf(t, e, cast, "Toren").GetPendingDamageId()
	second := a.targetOf(t, e, cast, "Brisa").GetPendingDamageId()
	a.h.roller.queue(3, 3, 3)
	if len(a.mustDamage(t, a.ana, e, first, inAppDamage).GetCastPendingDamages()) == 0 {
		a.mustDamage(t, a.ana, e, second, inAppDamage)
	}
	var amounts []int32
	for _, id := range []string{first, second} {
		p, err := a.settle(t, a.master, e, id, true)
		if err != nil {
			t.Fatalf("ApplyPendingDamage() error = %v", err)
		}
		amounts = append(amounts, p.GetAmount())
	}
	a.wantStep(t, "the second target's damage", e, a.damageStep(t, stepApplied, "Pensantus", "Brisa", amounts[1]))
	a.undoLast(t, e)
	a.wantStep(t, "the first target's damage", e, a.damageStep(t, stepApplied, "Pensantus", "Toren", amounts[0]))
}

func TestUndoStep_OneRollForSeveralNamesNoTarget(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFight(t, 1)
	a.stand(t, map[string][2]int32{"Goblin": {6, 3}, "Capitão Goblin": {6, 2}})
	cast := a.mustCast(t, a.ana, e, "Pensantus", burningHands, slotOfLevel(1), a.at(t, "Goblin", "Capitão Goblin"), noCastRoll)
	a.h.roller.queue(3, 3, 3)
	res := a.mustDamage(t, a.ana, e, cast.GetCast().GetPendingDamages()[0].GetId(), inAppDamage)
	a.wantStep(t, "the one roll of an area", e, a.damageStep(t, stepRolled, "Pensantus", "", res.GetPendingDamage().GetRoll().GetTotal()))
}

func TestUndoStep_AHeal(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFight(t, 1)
	a.passTo(t, e, "Brisa")
	a.correct(t, a.toren, hpIs(10))
	cast := a.mustCast(t, a.bia, e, "Brisa", cureWounds, slotOfLevel(1), a.at(t, "Toren"), noCastRoll)
	a.h.roller.queue(3)
	res := a.mustDamage(t, a.bia, e, a.targetOf(t, e, cast, "Toren").GetPendingDamageId(), inAppDamage)
	want := a.damageStep(t, stepRolled, "Brisa", "Toren", res.GetPendingDamage().GetAmount())
	want.AppliedAtOnce, want.Heal = true, true
	a.wantStep(t, "the heal rolled", e, want)
}

func TestUndoStep_AQuestionLetPassOnAnOlderAttack(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFight(t, 1)
	a.passTo(t, e, "Goblin")
	a.put(t, "Goblin", 4, 5)
	id := a.mustAttack(t, a.master, e, "Goblin", sword, "Pensantus", d20(18)).GetPendingDamage().GetId()
	if _, err := a.conditions(t, a.master, e, "Capitão Goblin", []string{"condition:poisoned"}, true, false); err != nil {
		t.Fatalf("SetCombatantConditions() error = %v", err)
	}
	a.wantStep(t, "the conditions, which the line says", e, nil)
	if _, err := a.declineReaction(t, a.master, e, id); err != nil {
		t.Fatalf("DeclineReaction() error = %v", err)
	}
	a.wantStep(t, "the question let pass", e, a.stepOf(t, playv1.UndoStepKind_UNDO_STEP_KIND_REACTION_DECLINED, "Pensantus", ""))
}

func TestUndoStep_AnOpportunityOfferTurnedDown(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.threeAndAGoblin(t)
	a.passTo(t, e, "Goblin")
	offerID := a.mustOffer(t, e, "Goblin", "Toren").GetOpportunityOfferId()
	if err := a.declineAs(t, a.caio, e, offerID); err != nil {
		t.Fatalf("DeclineOpportunity() error = %v", err)
	}
	a.wantStep(t, "the offer turned down", e, a.stepOf(t, playv1.UndoStepKind_UNDO_STEP_KIND_OPPORTUNITY_DECLINED, "Toren", "Goblin"))
}

func TestUndoStep_TheEndOfATurnAndOfAPart(t *testing.T) {
	t.Parallel()
	t.Run("a turn", func(t *testing.T) {
		t.Parallel()
		a, e := turnsFight(t)
		a.mustEndTurn(t, a.caio, e)
		a.wantStep(t, "the end of the turn", e, a.stepOf(t, playv1.UndoStepKind_UNDO_STEP_KIND_TURN_ENDED, "Toren", ""))
	})
	t.Run("a part of a joint turn", func(t *testing.T) {
		t.Parallel()
		a, e := jointFight(t, false)
		if _, err := a.endPart(t, a.caio, e, "Toren"); err != nil {
			t.Fatalf("EndTurn() error = %v", err)
		}
		a.wantStep(t, "the end of a part", e, a.stepOf(t, playv1.UndoStepKind_UNDO_STEP_KIND_TURN_PART_ENDED, "Toren", ""))
	})
}

func TestUndoStep_AMove(t *testing.T) {
	t.Parallel()
	a, e := turnsFight(t)
	a.moveAs(t, a.caio, "Toren", 2, 3)
	a.wantStep(t, "the move", e, a.stepOf(t, playv1.UndoStepKind_UNDO_STEP_KIND_MOVE, "Toren", ""))
}

func TestUndoStep_AConcentrationThatEndedAlone(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFight(t, 1)
	a.mustCast(t, a.ana, e, "Pensantus", holdPerson, slotOfLevel(2), a.at(t, "Goblin"), noCastRoll)
	a.wantStep(t, "the cast, which the line says", e, nil)
	a.endConcentration(t, e, "Pensantus")
	a.wantStep(t, "the concentration ended", e, a.stepOf(t, playv1.UndoStepKind_UNDO_STEP_KIND_CONCENTRATION_ENDED, "Pensantus", ""))
}

func TestUndoStep_TheUseOfAResource(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	a.correct(t, a.pens, hpIs(10))
	e := a.resourceFight(t)
	if _, err := a.layOnHands(t, a.caio, e, "Tavo", "Nael", healAmount(8)); err != nil {
		t.Fatalf("UseLayOnHands() error = %v", err)
	}
	got := a.log(t, a.master, e).GetUndoStep()
	if got.GetKind() != playv1.UndoStepKind_UNDO_STEP_KIND_RESOURCE_USED || got.GetActorCombatantId() != a.id(t, "Tavo") {
		t.Errorf("undo_step = %v, want Tavo's use of a resource", got)
	}
}

func TestUndoStep_TheAnswerAboutLegendaryResistance(t *testing.T) {
	t.Parallel()
	a, _ := quietFightAgainst(t, blueDragon, []string{"Draco"}, "Draco")
	a.put(t, "Goblin", 11, 5)
	a.setRules(t, func(r *campaignsv1.TableRules) {
		r.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
	})
	a.mustResist(t, quietWindow(t, a, 1), "Draco")
	got := a.log(t, a.master, a.get(t, a.master)).GetUndoStep()
	if got.GetKind() != playv1.UndoStepKind_UNDO_STEP_KIND_LEGENDARY_SAVE_ANSWERED {
		t.Errorf("undo_step = %v, want the answer about Legendary Resistance", got)
	}
}

// Every kind the master can undo is named by a step, is told by the words of a line of its own, or is the last action: a new
// kind is put in one of the three here.
func TestUndoStep_EveryUndoableKindHasItsWords(t *testing.T) {
	t.Parallel()
	const step, line, lastAct = "a step", "its own line", "the last action"
	words := map[string]string{
		eventDamageRolled: step, eventDamageApplied: step, eventDamageDiscarded: step, eventCombatantMoved: step, eventLegendarySaveAnswered: step,
		eventReactionDeclined: step, eventTurnEnded: step, eventTurnPartEnded: step,
		eventAttackRolled: line, eventActionTaken: line, eventHitPointsAdjusted: line, eventSpellCast: line, eventReactionUsed: line,
		eventDeathSaveRolled: line, eventConditionsSet: line, eventTrapTriggered: line, eventWildShapeStarted: line, eventWildShapeEnded: line,
		eventHideResolved: line, eventLegendarySpent: line, eventGearSwapped: line, eventFeatureUsed: line, eventCombatantMounted: line,
		eventCombatantDismounted: line, eventActionReadied: line, eventReadiedFired: line, eventFavorGranted: line, eventFavorPassed: line,
		eventFavorAskRefused: line, eventFavorPassCanceled: line, eventConcentrationSaveAsked: line, eventConcentrationSaveRolled: line,
		eventCombatantsAdded: line, eventInitiativeSubmitted: line, eventZoneMoved: line, eventZoneMembersSet: line, eventLastingSaved: line,
		eventHitRider: line, eventConsumableUsed: line, eventReactionAnswered: line, eventInitiativeCorrected: line,
		eventCombatantRemoved: line, eventLastingEnded: line,
		eventFamiliarSight: lastAct,
	}
	for _, kind := range undoableKinds {
		last := playdb.ListRecentSessionEventsRow{ID: "event", Kind: kind, Payload: []byte("{}")}
		_, mapped := undoStepKinds[kind]
		alone, onItsLine := undoStepOf(last, nil), undoStepOf(last, []*logEntry{{id: last.ID}})
		var ok bool
		switch words[kind] {
		case step:
			ok = mapped && onItsLine != nil
		case line:
			ok = !mapped && logHandlers[kind] != nil && onItsLine == nil && alone.GetKind() == playv1.UndoStepKind_UNDO_STEP_KIND_OTHER
		case lastAct:
			ok = !mapped && logHandlers[kind] == nil && alone.GetKind() == playv1.UndoStepKind_UNDO_STEP_KIND_OTHER
		}
		if !ok {
			t.Errorf("%s: wanted %q, and undo_step is %v alone and %v on its own line", kind, words[kind], alone, onItsLine)
		}
	}
}
