package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// #1252, #1209 and #1260 on creature reach, sight and holds from a hit. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

const chuulKey = "monster:chuul" // two pincers that grapple, and the tentacles once

// A player's grapple asked in reach and answered by the master after the target left it is judged as the player's:
// refused, not warned.
func TestIssue1252_APlayersHeldGrappleAnsweredByTheMasterIsRefusedPastTheReach(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	c := a.arena(t, arenaPlan{})
	a.giveCombatantDie(t, "Toren", c.e)
	c.h.roller.queue(15)
	held, err := c.startContest(t, a.caio, func(r *playv1.StartContestRequest) {
		r.InitiatorId, r.TargetId, r.Purpose = c.id(t, "Toren"), c.id(t, c.hob), playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE
	})
	if err != nil || held.GetHeldRollOffer().GetHoldId() == "" {
		t.Fatalf("StartContest() = %v, %v; want the question about the die", held, err)
	}
	c.put(t, c.hob, 8, 3)
	a.h.afterThePlayersChance()
	c.h.roller.queue(4)
	_, err = a.answerHeldRoll(t, a.master, held.GetHeldRollOffer().GetHoldId(), dieAnswer(true))
	wantEncounterBlocked(t, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_OUT_OF_REACH)
}

func TestIssue1252_ACreaturesReachOf10ftGrapplesAt10ftWithNoWarning(t *testing.T) {
	t.Parallel()
	x := reachFight(t, reachPlan{creature: longSnake, name: longSnakeLabel, cols: 40, toCol: 3})
	x.h.roller.queue(10)
	if err := x.contestCall(t, playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE, longSnakeLabel, "Toren")(); err != nil {
		t.Fatalf("a grapple at 10 ft error = %v", err)
	}
}

func TestIssue1252_ACreaturesReachOf10ftIsWarnedAt15ft(t *testing.T) {
	t.Parallel()
	x := reachFight(t, reachPlan{creature: longSnake, name: longSnakeLabel, cols: 40, toCol: 4})
	x.statesWarning(t, warned{
		actor: longSnakeLabel, call: x.contestCall(t, playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE, longSnakeLabel, "Toren"),
		breaks: []*playv1.MasterRuleBreak{brk(ruleReach, 5, x.id(t, "Toren"))}, answer: x.answersContest, kept: x.masterLines(x.e),
	})
}

// A reactor that does not sense the mover is refused an offer, spent reaction or not: nothing to warn about.
func TestIssue1260_AnOfferForASpentReactorThatDoesNotSenseTheMoverIsRefused(t *testing.T) {
	t.Parallel()
	a, e := spentReactorOffer(t)
	a.spendReaction(t, "Batedor")
	a.setConditions(t, e, "Toren", "condition:invisible")
	err := a.offerCall(t, e, "Toren", "Batedor")()
	wantEncounterBlocked(t, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_OPPORTUNITY)
}

// bitten hits the target with the attack, lands the damage and applies the hold the hit offers, which asks nothing.
func (a *armed) bitten(t *testing.T, e *playv1.Encounter, attacker, key, target string) {
	t.Helper()
	a.land(t, e, a.hitFor(t, a.master, e, attacker, key, target).GetId())
	offers := ridersOfKind(a.get(t, a.master), playv1.HitRiderKind_HIT_RIDER_KIND_CREATURE)
	if len(offers) != 1 {
		t.Fatalf("creature offers = %v, want the hold of the hit", offers)
	}
	if _, err := a.useRider(t, a.master, e, offers[0].GetId(), playv1.HitRiderChoice_HIT_RIDER_CHOICE_APPLY); err != nil {
		t.Fatalf("UseHitRider(apply) error = %v", err)
	}
	if !hasCondition(a.get(t, a.master), t, target, condGrappled) {
		t.Fatalf("%s is not grappled", target)
	}
}

// A hold from a hit on a creature two sizes larger (a Medium crab on a Huge giant) asks nothing.
func TestIssue1209_AHoldFromAHitPastTheSizeAsksNothing(t *testing.T) {
	t.Parallel()
	a, e, crab := creatureFight(t, true, "monster:giant-crab", false)
	a.h.roller.queue(1)
	a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Name, r.Hidden = "monster:hill-giant", 1, "Gigante", new(false)
	})
	if _, err := a.master.combat.SetCombatantSide(t.Context(), connect.NewRequest(&playv1.SetCombatantSideRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Gigante"), IdempotencyKey: newKey(), Side: playv1.CombatantSide_COMBATANT_SIDE_PARTY,
	})); err != nil {
		t.Fatalf("SetCombatantSide() error = %v", err)
	}
	a.bitten(t, e, crab, "basic:0", "Gigante")
}

// A hold from a Multiattack attack leaves the routine as it was: the next attack and the tentacles go with no warning,
// and the undo of the tentacles gives the step back.
func TestIssue1260_AHoldFromAMultiattackHitLeavesTheRoutineItsSteps(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, chuulKey, "Chuul")
	a.bitten(t, e, "Chuul", sword, "Toren")
	a.mustAttack(t, a.master, e, "Chuul", sword, "Pensantus", d20(1))
	for range 2 {
		a.h.roller.queue(20)
		a.mustUseAction(t, a.master, e, "Chuul", chuulKey+"#tentacles", []string{"Toren"})
		(&cave{armed: a}).undoLast(t)
	}
}

// A beast form past its own reach is refused to its player and warned to the master who acts for them.
func TestIssue1252_ABeastFormsGrappleAndShovePastItsReachAreRefusedOrWarned(t *testing.T) {
	t.Parallel()
	for name, purpose := range map[string]playv1.ContestPurpose{
		"grapple": playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE, "shove": playv1.ContestPurpose_CONTEST_PURPOSE_SHOVE,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := shapedFight(t, 8, octopusKey, false, map[string][2]int32{"Sálvia": {3, 3}, banditLabel: {8, 3}, "Toren": {10, 8}, "Pensantus": {12, 8}, "Goblin": {15, 8}})
			x := &cx{armed: a, e: e, hob: banditLabel}
			a.h.roller.queue(10)
			_, err := x.startContest(t, a.bia, func(r *playv1.StartContestRequest) {
				r.InitiatorId, r.TargetId, r.Purpose = x.id(t, "Sálvia"), x.id(t, banditLabel), purpose
			})
			wantEncounterBlocked(t, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_OUT_OF_REACH)
			x.statesWarning(t, warned{
				actor: "Sálvia", call: x.contestCall(t, purpose, "Sálvia", banditLabel),
				breaks: []*playv1.MasterRuleBreak{brk(ruleReach, 5, x.id(t, banditLabel))}, answer: x.answersContest, kept: x.masterLines(e),
			})
		})
	}
}
