package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// What the spells of the hold party got wrong at first (#967). These tests need the database (MEURPG_TEST_DATABASE_URL).

func TestPassWithoutTraceWithNobodyPickedIsRefusedAndSpendsNothing(t *testing.T) {
	t.Parallel()
	a, e := traceTable(t)
	_, err := a.trace(t, a.bia, e)
	wantCode(t, "Pass without Trace with no target in a fight", err, connect.CodeInvalidArgument)
	if used := usedSlots(a.vitals(t, a.bri), 2); used != 0 {
		t.Errorf("slots of level 2 used = %d, want none", used)
	}
	out := newHoldParty(t)
	_, err = out.castOut(t, out.bia, out.bri, passTraceSpell, slotOfLevel(2), false, nil)
	wantCode(t, "Pass without Trace with no target outside a fight", err, connect.CodeInvalidArgument)
	if used := usedSlots(out.vitals(t, out.bri), 2); used != 0 {
		t.Errorf("slots of level 2 used outside = %d, want none", used)
	}
}

func TestPassWithoutTraceTakesNoTargetBehindTotalCover(t *testing.T) {
	t.Parallel()
	a, e := traceTable(t)
	if _, err := a.master.combat.SetCombatantCover(t.Context(), connect.NewRequest(&playv1.SetCombatantCoverRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Toren"), Cover: playv1.CoverDegree_COVER_DEGREE_TOTAL, IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("SetCombatantCover() error = %v", err)
	}
	if _, err := a.trace(t, a.bia, e, "Toren"); err == nil {
		t.Error("a target behind total cover was accepted")
	}
	a.wantEffects(t, e, "behind total cover", "Toren", passTraceSpell, 0)
}

func TestAReadiedPassWithoutTraceNamesItsTargetAtTheRelease(t *testing.T) {
	t.Parallel()
	a, e := traceTable(t)
	a.mustReady(t, a.bia, a.readySpell(t, e, "Brisa", passTraceSpell, 2, "Toren"))
	a.mustEndTurn(t, a.master, e)
	w := a.mustFire(t, e, "Brisa")
	a.mustAnswer(t, a.bia, e, w.GetId(), useSpellAnswer)
	a.wantNoTracks(t, e, "Toren")
}

func TestABlindnessHeldForACounterspellKeepsItsPick(t *testing.T) {
	t.Parallel()
	a := newHoldParty(t)
	e := a.counterFight(t, false)
	a.mustCast(t, a.ana, e, "Pensantus", blindnessSpell, slotOfLevel(3), a.at(t, "Goblin"), pickCondition(t, deafenedC))
	w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
	if w == nil {
		t.Fatal("the cast was not held for a Counterspell")
	}
	a.h.roller.queue(1)
	a.mustAnswer(t, a.master, e, w.GetId(), passAnswer)
	a.wantHeld(t, e, "after the window", holdCases[1], "Goblin")
}

func TestTheUndoOfAReadyAndOfItsReleaseWithAPickLeavesNoDifference(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditA)
	req := a.readySpell(t, e, "Pensantus", blindnessSpell, 2, "Bandido")
	setConditionKey(t, req, deafenedC)
	newUndoWatch(t, a).run(t, "Ready with a pick", nil, func() { a.mustReady(t, a.ana, req) })
	again := a.readySpell(t, e, "Pensantus", blindnessSpell, 2, "Bandido")
	setConditionKey(t, again, deafenedC)
	a.mustReady(t, a.ana, again)
	a.mustEndTurn(t, a.master, e)
	w := a.mustFire(t, e, "Pensantus")
	newUndoWatch(t, a).run(t, "the release with a pick", nil, func() {
		a.h.roller.queue(1)
		a.mustAnswer(t, a.ana, e, w.GetId(), useSpellAnswer)
		a.wantHeld(t, e, "after the release", holdCases[1], "Bandido")
	})
	a.wantFree(t, e, "after the undo", holdCases[1], "Bandido")
}

// An effect save is no undoable event (rests-and-resources.md): the save that ended the effect stays, and the undo
// button does not offer it.
func TestAnEndSaveThatPassedIsNoUndoableEvent(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditA)
	c := holdCases[2]
	c.stage = squares{"Toren": {1, 1}, "Goblin": {0, 8}, "Bandido": {5, 3}}
	a.castHold(t, a.ana, e, c, []int{1}, "Bandido")
	a.toTurnOf(t, e, "Bandido")
	if _, err := a.endTurnRaw(t, a.master, e, true); err != nil {
		t.Fatalf("EndTurn() error = %v", err)
	}
	w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil {
		t.Fatal("no save asked at the end of the turn")
	}
	if _, err := a.rollEffectSave(t, a.master, e, w.GetId(), effectSaveFace(20)); err != nil {
		t.Fatalf("RollEffectSave() error = %v", err)
	}
	a.wantFree(t, e, "after the save passed", c, "Bandido")
	if id := a.log(t, a.master, e).GetUndoableEventId(); id != "" {
		t.Errorf("the end save left %q to undo, want nothing", id)
	}
}

// greaseModifier is the modifier of the save Grease asks of Pensantus's player, slowed or not.
func greaseModifier(t *testing.T, slowed bool) int32 {
	t.Helper()
	c := greaseCave(t)
	e := c.passTo(t, c.zoneFight(t), "Pensantus")
	if slowed {
		c.mustAddEffect(t, e, slowSpell, []string{"Pensantus"}, nil)
	}
	c.mustCastArea(t, c.ana, "Pensantus", greaseKey, slotOfLevel(1), at(12, 7), nil)
	w := c.windowOf(t, c.ana, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil {
		t.Fatal("Grease asked no save")
	}
	return w.GetEffectSave().GetModifier()
}

func TestASlowedCreaturesZoneSaveCountsTheMinusTwo(t *testing.T) {
	t.Parallel()
	if slowed, free := greaseModifier(t, true), greaseModifier(t, false); slowed != free-2 {
		t.Errorf("Dexterity save modifier %d slowed and %d free, want 2 less", slowed, free)
	}
}

// openHandSaveTotal is the Goblin's total against Open Hand's prone, with a d20 of 10, slowed or not.
func openHandSaveTotal(t *testing.T, slowed bool) int32 {
	t.Helper()
	a, e, offers := riderMonkFight(t)
	if slowed {
		a.mustAddEffect(t, e, slowSpell, []string{"Goblin"}, nil)
	}
	a.h.roller.queue(10)
	if _, err := a.useRider(t, a.caio, e, offers[playv1.HitRiderKind_HIT_RIDER_KIND_OPEN_HAND], playv1.HitRiderChoice_HIT_RIDER_CHOICE_PRONE); err != nil {
		t.Fatalf("UseHitRider(prone) error = %v", err)
	}
	return a.lastRiderLine(t).GetSaveTotal()
}

func TestASlowedCreaturesSaveAgainstOpenHandCountsTheMinusTwo(t *testing.T) {
	t.Parallel()
	if slowed, free := openHandSaveTotal(t, true), openHandSaveTotal(t, false); slowed != free-2 {
		t.Errorf("save of %d slowed and %d free, want 2 less", slowed, free)
	}
}

// rebukeNumbers are the save bonus the master's window shows and the total of the Goblin's save against Hellish Rebuke.
func rebukeNumbers(t *testing.T, slowed bool) (bonus, total int32) {
	t.Helper()
	a, e := reactorFight(t, tieflingFighter)
	if slowed {
		a.mustAddEffect(t, e, slowSpell, []string{"Goblin"}, nil)
	}
	hit := a.mustAttack(t, a.master, e, "Goblin", sword, "Reator", d20(15))
	a.mustDamage(t, a.master, e, hit.GetPendingDamage().GetId(), typedDamage(3))
	if _, err := a.settle(t, a.master, e, hit.GetPendingDamage().GetId(), true); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
	w := a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_HELLISH_REBUKE)
	a.mustAnswer(t, a.ana, e, w.GetId(), func(r *playv1.AnswerReactionRequest) {
		r.Answer, r.UseRacial = playv1.ReactionChoice_REACTION_CHOICE_USE, true
	})
	a.h.roller.queue(8, 9, 7)
	second := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_HELLISH_REBUKE)
	bonus = second.GetHellishRebukeSave().GetSaveBonus()
	done := a.mustAnswer(t, a.master, e, second.GetId(), func(r *playv1.AnswerReactionRequest) {
		r.Answer, r.Roll = playv1.ReactionChoice_REACTION_CHOICE_USE, &playv1.AnswerReactionRequest_Typed{Typed: 10}
	})
	return bonus, done.GetResult().GetHellishRebuke().GetSave().GetTotal()
}

func TestASlowedCreaturesSaveAgainstHellishRebukeCountsTheMinusTwo(t *testing.T) {
	t.Parallel()
	slowedBonus, slowed := rebukeNumbers(t, true)
	freeBonus, free := rebukeNumbers(t, false)
	if slowed != free-2 || slowedBonus != freeBonus-2 {
		t.Errorf("save of %d (bonus %d) slowed and %d (bonus %d) free, want 2 less in both", slowed, slowedBonus, free, freeBonus)
	}
}

// Revivify takes its own road, which refuses a pick like every other spell that asks none.
func TestAConditionPickOnRevivifyIsRefused(t *testing.T) {
	t.Parallel()
	a, e := newMortuary(t)
	a.dies(t, e, "Toren", a.toren)
	_, err := a.cast(t, a.ana, e, "Ilaria", revivify, slotOfLevel(3), a.deadTarget(t, "Toren"), func(r *playv1.CastSpellRequest) {
		withDiamonds(r)
		setConditionKey(t, r, blindedC)
	})
	wantCode(t, "Revivify with a condition pick", err, connect.CodeInvalidArgument)
	if used := usedSlots(a.vitals(t, a.pens), 3); used != 0 {
		t.Errorf("slots of level 3 used = %d, want none", used)
	}
}
