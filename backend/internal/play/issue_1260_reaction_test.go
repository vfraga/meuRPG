package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// #1260: the reaction spent, in the offers by hand, the readied releases and the reaction windows. These tests need
// the database (MEURPG_TEST_DATABASE_URL).

// spentReactorOffer is a theatre combat where Toren is on turn and the goblin's reaction can be spent.
func spentReactorOffer(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := multiattackFight(t, "monster:goblin", "Batedor")
	e = a.passTo(t, e, "Toren")
	return a, e
}

func TestIssue1260_AnOfferByHandForASpentReactionIsWarned(t *testing.T) {
	t.Parallel()
	a, e := spentReactorOffer(t)
	a.spendReaction(t, "Batedor")
	a.statesEconomy(t, e, "Batedor", ruleReactionUsed, a.offerCall(t, e, "Toren", "Batedor"))
}

// confirmedOffer is an offer by hand, confirmed for the spent reaction of the goblin, which the players see; it
// returns the offer's ID.
func confirmedOffer(t *testing.T) (*armed, *playv1.Encounter, string) {
	t.Helper()
	a, e := spentReactorOffer(t)
	(&cave{armed: a}).reveal(t, "Batedor")
	a.spendReaction(t, "Batedor")
	if err := a.offerCall(t, e, "Toren", "Batedor")(ruleReactionUsed); err != nil {
		t.Fatalf("the confirmed offer error = %v", err)
	}
	return a, e, a.get(t, a.master).GetOpportunityOffers()[0].GetId()
}

// wantOfferLineKeepsTheReaction wants the line of the offer to keep the reaction's rule.
func (a *armed) wantOfferLineKeepsTheReaction(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	lines := logLinesOf(t, a, a.master, e, playv1.CombatLogKind_COMBAT_LOG_KIND_OPPORTUNITY_OFFERED)
	if len(lines) != 1 || !slices.Equal(lines[0].GetRulesPassed(), []playv1.MasterRule{ruleReactionUsed}) {
		t.Errorf("the offer's lines %v, want one that keeps the reaction's rule", lines)
	}
}

// The mover is the actor of the offer's line, and the reactor is who broke the rule: the mover's player reads the
// line without it.
func TestIssue1260_TheMoversPlayerReadsTheConfirmedOfferWithoutItsRules(t *testing.T) {
	t.Parallel()
	a, e, _ := confirmedOffer(t)
	a.wantOfferLineKeepsTheReaction(t, e)
	if lines := logLinesOf(t, a, a.caio, e, playv1.CombatLogKind_COMBAT_LOG_KIND_OPPORTUNITY_OFFERED); len(lines) != 1 {
		t.Fatalf("Toren's player reads %d offer lines, want one", len(lines))
	}
	wantKept(t, "Toren's player", a.loggedRules(t, a.caio, e))
}

func TestIssue1260_TheAttackAnsweringAConfirmedOfferAsksNothingMore(t *testing.T) {
	t.Parallel()
	a, e, id := confirmedOffer(t)
	if _, err := a.attackWithOffer(t, a.master, e, "Batedor", sword, "Toren", id, d20(1)); err != nil {
		t.Fatalf("the answer to the confirmed offer error = %v", err)
	}
	a.wantOfferLineKeepsTheReaction(t, e)
	lines := logLinesOf(t, a, a.master, e, playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK)
	if len(lines) != 1 || !slices.Equal(lines[0].GetRulesPassed(), []playv1.MasterRule{ruleReactionUsed}) {
		t.Errorf("the attack's lines %v, want one that keeps the reaction's rule", lines)
	}
	if got := a.loggedRules(t, a.master, e); len(got) != 2 {
		t.Errorf("the lines keep %v, want the offer's and the attack's alone", got)
	}
}

func TestIssue1260_TheAttackAnsweringAConfirmedOfferStillWarnsForTotalCover(t *testing.T) {
	t.Parallel()
	a, e, id := confirmedOffer(t)
	(&cave{armed: a}).mark(t, "Toren", playv1.CoverDegree_COVER_DEGREE_TOTAL)
	answer := func(confirmed ...playv1.MasterRule) error {
		_, err := a.attackWithOffer(t, a.master, e, "Batedor", sword, "Toren", id, confirmingAttack(d20(1), confirmed))
		return err
	}
	// The reaction was asked for on the offer, so the warning names only the cover, and confirming it alone is enough.
	wantMasterWarned(t, "the answer at total cover", answer(), brk(ruleTotalCover, 0, a.id(t, "Toren")))
	if err := answer(ruleTotalCover); err != nil {
		t.Fatalf("the answer with the cover confirmed error = %v", err)
	}
	lines := logLinesOf(t, a, a.master, e, playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK)
	if len(lines) != 1 {
		t.Fatalf("%d attack lines, want one", len(lines))
	}
	want := []playv1.MasterRule{ruleTotalCover, ruleReactionUsed}
	if got := slices.Sorted(slices.Values(lines[0].GetRulesPassed())); !slices.Equal(got, want) {
		t.Errorf("the attack's line keeps %v, want %v", got, want)
	}
	a.wantOfferLineKeepsTheReaction(t, e)
}

func TestIssue1260_AnOfferByHandForAPlayersSpentReactionIsStillRefused(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:goblin", "Batedor")
	(&cave{armed: a}).reveal(t, "Batedor") // in Toren's sight, so the spent reaction is the only thing wrong
	a.spendReaction(t, "Toren")
	for _, confirmed := range [][]playv1.MasterRule{nil, {ruleReactionUsed}} {
		wantBlockedBy(t, "an offer to a player with no reaction", a.offerCall(t, e, "Batedor", "Toren")(confirmed...), blockedReactionUsed)
	}
}

// spentReadiedRelease is a goblin with an attack readied on Toren and its reaction spent, on Toren's turn: the fire
// is warned, then confirmed. It returns the answer to the window the fire opens, with a d20 of 1.
func spentReadiedRelease(t *testing.T) (*armed, *playv1.Encounter, ruleCall) {
	t.Helper()
	a, e := multiattackFight(t, "monster:goblin", "Batedor")
	a.mustReady(t, a.master, &playv1.ReadyActionRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Batedor"), IdempotencyKey: newKey(),
		TriggerText: readyTrigger, Kind: playv1.ReadiedKind_READIED_KIND_ATTACK, ActionKey: sword, TargetCombatantId: a.id(t, "Toren"),
	})
	e = a.passTo(t, e, "Toren")
	a.spendReaction(t, "Batedor")
	fire := a.fireCall(t, e, byLabel(t, a.get(t, a.master), "Batedor").GetReadied().GetId())
	w := a.economyWarned(e, "Batedor", ruleReactionUsed, fire)
	a.wantRefusedUnwritten(t, w)
	a.wantRefusedUnwritten(t, w, otherRule(ruleReactionUsed))
	if err := fire(ruleReactionUsed); err != nil {
		t.Fatalf("the confirmed release error = %v", err)
	}
	window := a.windowOf(t, a.master, kindReadied)
	if window == nil {
		t.Fatal("the confirmed release opened no window")
	}
	return a, e, func(confirmed ...playv1.MasterRule) error {
		_, err := a.answerReaction(t, a.master, e, window.GetId(), func(r *playv1.AnswerReactionRequest) {
			useTyped(1)(r)
			r.ConfirmedRules = confirmed
		})
		return err
	}
}

func TestIssue1260_AReadiedReleaseOfAnNPCWithTheReactionSpentIsWarned(t *testing.T) {
	t.Parallel()
	a, e, answer := spentReadiedRelease(t)
	// The reaction was asked for on the fire, so the answer asks nothing more.
	if err := answer(); err != nil {
		t.Fatalf("the answer to the confirmed release error = %v", err)
	}
	wantKept(t, "the master", a.loggedRules(t, a.master, e), ruleReactionUsed)
}

func TestIssue1260_TheAnswerToAConfirmedReleaseStillWarnsForTotalCover(t *testing.T) {
	t.Parallel()
	a, e, answer := spentReadiedRelease(t)
	(&cave{armed: a}).mark(t, "Toren", playv1.CoverDegree_COVER_DEGREE_TOTAL)
	wantMasterWarned(t, "the answer at total cover", answer(), brk(ruleTotalCover, 0, a.id(t, "Toren")))
	if err := answer(ruleTotalCover); err != nil {
		t.Fatalf("the answer with the cover confirmed error = %v", err)
	}
	wantKept(t, "the master", a.loggedRules(t, a.master, e), ruleTotalCover, ruleReactionUsed)
}

func TestIssue1260_AReadiedReleaseOfAPlayerWithTheReactionSpentIsStillRefused(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.readyThenPass(t, nil)
	a.spendReaction(t, "Toren")
	id := byLabel(t, a.get(t, a.master), "Toren").GetReadied().GetId()
	for _, confirmed := range [][]playv1.MasterRule{nil, {ruleReactionUsed}} {
		wantBlockedBy(t, "a release of a player with no reaction", a.fireCall(t, e, id)(confirmed...), blockedReactionUsed)
	}
}

// The reaction is spent after the window opened, and the master then answers it with the reaction.
func TestIssue1260_AnAnswerToACounterspellWindowWithTheReactionSpentIsWarned(t *testing.T) {
	t.Parallel()
	a, e := mageFight(t)
	a.pensantusTurn(t, e)
	if _, err := a.castMissile(t, e); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
	a.spendReaction(t, "Mago")
	a.statesEconomy(t, e, "Mago", ruleReactionUsed, a.answerCall(t, e, w.GetId(), 3))
}

func TestIssue1260_AnAnswerToAShieldWindowWithTheReactionSpentIsWarned(t *testing.T) {
	t.Parallel()
	a, e := mageFight(t)
	a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Mago", d20(9))
	w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_SHIELD)
	a.spendReaction(t, "Mago")
	a.statesEconomy(t, e, "Mago", ruleReactionUsed, a.answerCall(t, e, w.GetId(), 1))
}

func TestIssue1260_AnAnswerToAnOfferWithTheReactionSpentIsWarned(t *testing.T) {
	t.Parallel()
	a, e := spentReactorOffer(t)
	id := a.mustOffer(t, e, "Toren", "Batedor").GetEncounter().GetOpportunityOffers()[0].GetId()
	a.spendReaction(t, "Batedor")
	a.statesEconomy(t, e, "Batedor", ruleReactionUsed, func(confirmed ...playv1.MasterRule) error {
		_, err := a.attackWithOffer(t, a.master, e, "Batedor", sword, "Toren", id, confirmingAttack(d20(1), confirmed))
		return err
	})
}

func TestIssue1260_AnAnswerToAnOfferWithTheReactionFreeGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := spentReactorOffer(t)
	id := a.mustOffer(t, e, "Toren", "Batedor").GetEncounter().GetOpportunityOffers()[0].GetId()
	if _, err := a.attackWithOffer(t, a.master, e, "Batedor", sword, "Toren", id, d20(1)); err != nil {
		t.Fatalf("the answer with the reaction free error = %v", err)
	}
}

// A player who answers with the reaction spent is refused; TestIssue1257 has the player who confirms.
func TestIssue1260_APlayersAnswerToAShieldWindowWithTheReactionSpentIsStillRefused(t *testing.T) {
	t.Parallel()
	a := newCastingParty(t)
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{3}, reveal: []string{"Goblin"},
		players: map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 1},
		at:      map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Pensantus": {5, 3}, "Brisa": {8, 8}},
	})
	e = a.passTo(t, e, "Goblin")
	a.mustAttack(t, a.master, e, "Goblin", sword, "Pensantus", d20(19))
	w := a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_SHIELD)
	if w == nil {
		t.Fatal("the hit opened no Shield window for Pensantus's player")
	}
	a.spendReaction(t, "Pensantus")
	_, err := a.answerReaction(t, a.ana, e, w.GetId(), useAnswer(1))
	wantBlockedBy(t, "a player's answer with the reaction spent", err, blockedReactionUsed)
}
