package leaktest

import (
	"net/http"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
)

// The answer to the question of an opportunity attack that does not find the mover ends the question (RN-10): once the master passed the
// offer and the turn, the players and the table screen read what they read of a mover that left the fight, the mover's own lines
// apart: hidden they go, and out of the fight they stay (#1909).

// skeletonProvokes is the table where the Esqueleto, on its turn, walks out of Toren's reach: Toren's offer waits.
func skeletonProvokes(t *testing.T) *rollsTable {
	t.Helper()
	rt := newRollsTable(t)
	ctx := t.Context()
	skeleton := rt.ids["Esqueleto"]
	rt.toTurn("Esqueleto")
	encounter := rt.encounterOf(rt.master).GetId()
	must(rt.master.combat.TakeAction(ctx, rq(&playv1.TakeActionRequest{
		CampaignId: rt.campaign, EncounterId: encounter, CombatantId: skeleton, ActionKey: "standard:dash", IdempotencyKey: newKey(),
	})))
	must(rt.master.combat.MoveCombatant(ctx, rq(&playv1.MoveCombatantRequest{
		CampaignId: rt.campaign, EncounterId: encounter, CombatantId: skeleton, IdempotencyKey: newKey(), Col: 4, Row: 15,
	})))
	return rt
}

// askedOffer is Toren's opportunity attack on the Esqueleto, made by his player and waiting for the die's question.
func askedOffer(t *testing.T) (rt *rollsTable, offerID, holdID string) {
	t.Helper()
	rt = skeletonProvokes(t)
	rt.giveDie(labelToren)
	offers := rt.encounterOf(rt.caio).GetOpportunityOffers()
	if len(offers) != 1 {
		t.Fatalf("Toren's offers = %v, want the one on the skeleton", offers)
	}
	offerID = offers[0].GetId()
	held := rt.mustAttack(rt.caio, labelToren, offers[0].GetAttacks()[0].GetKey(), "Esqueleto", []int32{14}, func(r *playv1.RollAttackRequest) {
		r.OpportunityOfferId = offerID
	})
	if holdID = held.GetHeldRollOffer().GetHoldId(); holdID == "" {
		t.Fatalf("the opportunity attack = %v, want a question", held)
	}
	return rt, offerID, holdID
}

func TestARefusedOpportunityAnswerReadsAsAMoverThatLeftTheFight(t *testing.T) {
	var hidden, left map[string]string
	t.Run("the master hides the mover", func(t *testing.T) {
		rt, offerID, holdID := askedOffer(t)
		rt.hide(t, "Esqueleto")
		refused := rt.caio.call(playv1connect.ResourceServiceAnswerHeldRollProcedure, &playv1.AnswerHeldRollRequest{
			CampaignId: rt.campaign, HoldId: holdID, IdempotencyKey: newKey(),
			Answer: &playv1.AnswerHeldRollRequest_Die{Die: &playv1.DieAnswer{Use: false}},
		})
		if refused.status != http.StatusNotFound {
			t.Fatalf("the answer for a mover that is not shown = %d %s, want not found", refused.status, refused.body)
		}
		if len(rt.listHeld(rt.master)) != 0 {
			t.Fatal("the question is still open after the refused answer")
		}
		must(rt.master.combat.SkipOpportunity(t.Context(), rq(&playv1.SkipOpportunityRequest{
			CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), OpportunityOfferId: offerID, IdempotencyKey: newKey(),
		})))
		rt.endTurn(rt.master)
		hidden = rt.playersRead(t, rt.encounter.GetId())
	})
	// The mover leaves on its own turn, which moves the turn on.
	t.Run("the mover leaves the fight", func(t *testing.T) {
		rt, _, _ := askedOffer(t)
		name := rt.labelOfFighter(t, rt.ids["Esqueleto"])
		must(rt.master.combat.RemoveCombatant(t.Context(), rq(&playv1.RemoveCombatantRequest{
			CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), CombatantId: rt.ids["Esqueleto"], IdempotencyKey: newKey(),
		})))
		if len(rt.listHeld(rt.master)) != 0 {
			t.Fatal("the question is still open after the mover left")
		}
		left = rt.playersRead(t, rt.encounter.GetId(), func(who string, log *playv1.ListCombatLogResponse) {
			takeOutLeft(t, who, log, name, false)
			takeOutLinesOf(t, who, log, rt.ids["Esqueleto"])
		})
	})
	if len(hidden) == 0 || len(left) == 0 {
		t.Fatal("a reading is missing")
	}
	for what, got := range hidden {
		if got != left[what] {
			t.Errorf("%s: hidden by the master %s\nleft the fight %s", what, got, left[what])
		}
	}
}
