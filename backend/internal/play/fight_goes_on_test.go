package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// What holds a turn can always be answered or ended by somebody at the table, so the fight goes on (#1587, #1623, #1625).
// These tests need the database (MEURPG_TEST_DATABASE_URL).

// rageAsked has Brisa rage, attack nobody and end her turn, so "A fúria acaba?" waits.
func rageAsked(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := rollsTable(t)
	e, err := a.action(t, a.bia, e, "Brisa", "feature:rage")
	if err != nil {
		t.Fatalf("TakeAction(Rage) error = %v", err)
	}
	e = a.mustEndTurn(t, a.bia, e)
	a.wantRageAsked(t, e)
	return a, e
}

func (a *armed) wantRageAsked(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	brisa := a.id(t, "Brisa")
	if e.GetRagePendingCombatantId() != brisa || e.GetCurrentCombatantId() != brisa {
		t.Fatalf("rage pending for %q, on turn %q; want Brisa for both", e.GetRagePendingCombatantId(), e.GetCurrentCombatantId())
	}
}

// wantRageOver checks the question is gone, Brisa rages no more and the turn is not hers.
func (a *armed) wantRageOver(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	if e.GetRagePendingCombatantId() != "" || e.GetCurrentCombatantId() == a.id(t, "Brisa") {
		t.Errorf("rage pending for %q, on turn %q; want no question and the turn passed", e.GetRagePendingCombatantId(), e.GetCurrentCombatantId())
	}
	for _, s := range byLabel(t, a.get(t, a.master), "Brisa").GetStates() {
		if s.GetLabelPt() == "Em fúria" {
			t.Errorf("Brisa is still raging: %v", s)
		}
	}
}

func TestTheMasterAnswersTheRageQuestionAndThePlayersTurnEnds(t *testing.T) {
	t.Parallel()
	a, e := rageAsked(t)
	a.wantRageAsked(t, a.mustEndTurn(t, a.bia, e)) // asking again does not pass the turn
	if _, err := a.master.combat.AnswerRageEnd(t.Context(), connect.NewRequest(&playv1.AnswerRageEndRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Brisa"), EndRage: true, IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("the master's AnswerRageEnd() error = %v", err)
	}
	a.wantRageOver(t, a.mustEndTurn(t, a.bia, e))
}

func TestTheMasterEndsTheTurnOverTheRageQuestionAndTheRageRuleApplies(t *testing.T) {
	t.Parallel()
	a, e := rageAsked(t)
	a.wantRageOver(t, a.mustEndTurn(t, a.master, e))
}

// offeredOnToren is Toren's turn with the goblin's opportunity attack offered, which holds his player's end of turn.
func offeredOnToren(t *testing.T) (*armed, *playv1.Encounter, string) {
	t.Helper()
	a := newArmed(t)
	e := a.theatreThree(t)
	offer := a.mustOffer(t, e, "Toren", "Goblin").GetOpportunityOfferId()
	a.wantTorenHeld(t, e, reasonOpportunityPending)
	return a, e, offer
}

func (a *armed) wantTorenHeld(t *testing.T, e *playv1.Encounter, reason playv1.EncounterBlockedReason) {
	t.Helper()
	_, err := a.endTurn(t, a.caio, e, false)
	wantBlockedBy(t, "Toren's player ending the turn", err, reason)
}

func (a *armed) wantTorenPasses(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	if got := current(a.mustEndTurn(t, a.caio, e)); got == "Toren" {
		t.Error("the turn is still Toren's")
	}
}

func TestAMissedOpportunityAttackFreesTheMoversTurn(t *testing.T) {
	t.Parallel()
	a, e, offer := offeredOnToren(t)
	res, err := a.attackWithOffer(t, a.master, e, "Goblin", sword, "Toren", offer, d20(1))
	if err != nil || res.GetPendingDamage() != nil {
		t.Fatalf("the goblin's attack = %v, %v; want a miss", res.GetRoll(), err)
	}
	a.wantTorenPasses(t, e)
}

func TestAHitOpportunityAttackHoldsTheMoversTurnUntilItsDamageIsApplied(t *testing.T) {
	t.Parallel()
	a, e, _ := offeredOnToren(t)
	id := a.hitByOffer(t, e, "Goblin")
	a.wantTorenHeld(t, e, reasonOpportunityPending)
	a.mustDamage(t, a.master, e, id, typedDamage(3))
	a.wantTorenHeld(t, e, reasonOpportunityPending)
	if _, err := a.settle(t, a.master, e, id, true); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
	a.wantTorenPasses(t, e)
}

func TestASkippedOpportunityAttackFreesTheMoversTurn(t *testing.T) {
	t.Parallel()
	a, e, _ := offeredOnToren(t)
	a.skipOffers(t)
	a.wantTorenPasses(t, e)
}

func TestTheMasterAppliesTheDamageOfTheOneOnTurnAndTheTurnEnds(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId()}},
		npcRolls: []int{3},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 1},
		reveal:   []string{"Goblin"},
		at:       map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Pensantus": {2, 3}, "Brisa": {8, 8}},
	})
	hit := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Pensantus", d20(19))
	id := hit.GetPendingDamage().GetId()
	a.mustDamage(t, a.caio, e, id, typedDamage(3))
	a.wantTorenHeld(t, e, blockedPendingDamage)
	if _, err := a.settle(t, a.master, e, id, true); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
	a.wantTorenPasses(t, e)
}

func TestThePlayerRollsTheEndOfTurnSaveOfTheirCharacterAndTheTurnPasses(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.closeFight(t)
	a.mustAddEffect(t, e, holdPerson, []string{"Toren"}, a.rounds(t, 10, "Toren"))
	if _, err := a.endTurnRaw(t, a.caio, e, false); err != nil {
		t.Fatalf("Toren's player EndTurn() error = %v", err)
	}
	w := a.windowOf(t, a.caio, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil {
		t.Fatalf("Toren's player reads the windows %v, want the save", a.windows(t, a.caio))
	}
	if got := current(a.get(t, a.master)); got != "Toren" && got != "" {
		t.Errorf("the turn passed to %q before the save", got)
	}
	res, err := a.rollEffectSave(t, a.caio, e, w.GetId(), effectSaveFace(20))
	if err != nil || !res.GetResult().GetSaved() {
		t.Fatalf("Toren's player RollEffectSave() = %v, %v; want saved", res.GetResult(), err)
	}
	if got := current(a.get(t, a.master)); got != "Pensantus" {
		t.Errorf("after the save the turn is %q, want Pensantus", got)
	}
}

// failedThrice puts Toren at 0 hit points with his three failed death saves.
func (a *armed) failedThrice(t *testing.T) {
	t.Helper()
	a.correct(t, a.toren, hpIs(0))
	a.execToren(t, `UPDATE combatants SET death_failures = 3 WHERE id = $1`)
}

func TestACharacterMarkedDeadStaysInTheOrderUntilTheMasterConfirmsTheDeath(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.threeAndAGoblin(t) // Toren acts
	a.failedThrice(t)
	a.markedDead(t, a.toren)
	if got := byLabel(t, a.get(t, a.master), "Toren"); got.GetDefeated() || got.GetDeathSaveDue() {
		t.Errorf("Toren = %v, want him still in the order and owing no save", got)
	}
	if got := current(a.mustEndTurn(t, a.master, e)); got == "Toren" {
		t.Fatal("the turn is still Toren's")
	}
	if _, err := a.master.combat.ConfirmDeath(t.Context(), connect.NewRequest(&playv1.ConfirmDeathRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Toren"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("ConfirmDeath() error = %v", err)
	}
	if !byLabel(t, a.get(t, a.master), "Toren").GetDefeated() {
		t.Error("Toren is not defeated after the death was confirmed")
	}
	a.wantNoTurnOfToren(t)
}

// joinedWithAWolf is a running fight that Brisa came into with her wolf.
func joinedWithAWolf(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmed(t)
	a.give(t, a.bri, "monster:wolf", "Presa")
	e := a.lateParty(t)
	a.mustJoinLate(t, e, a.bri)
	return a, e
}

func (a *armed) removeAsMaster(t *testing.T, e *playv1.Encounter, label string) error {
	t.Helper()
	_, err := a.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, label), IdempotencyKey: newKey(),
	}))
	return err
}

func TestTheMasterTakesOutTheCreatureOfACharacterThatCameIn(t *testing.T) {
	t.Parallel()
	for name, rolled := range map[string]bool{"before its roll": false, "after its roll": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := joinedWithAWolf(t)
			if rolled {
				if _, err := a.submitFor(t, a.bia, e, "Presa", 10); err != nil {
					t.Fatalf("SubmitInitiative(Presa) error = %v", err)
				}
			}
			if err := a.removeAsMaster(t, e, "Presa"); err != nil {
				t.Fatalf("RemoveCombatant(Presa) error = %v", err)
			}
			got := labels(a.get(t, a.master))
			if slices.Contains(got, "Presa") || !slices.Contains(got, "Brisa") {
				t.Errorf("combatants = %v, want Brisa without her wolf", got)
			}
			a.passThrough(t, 1, "Pensantus", "Goblin", "Toren")
		})
	}
}
