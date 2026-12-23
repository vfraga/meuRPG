package fight

import (
	"context"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/table"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
)

func (f *fight) resources(p *table.Person) playv1connect.ResourceServiceClient {
	return playv1connect.NewResourceServiceClient(p.HTTP, f.t.BaseURL, connect.WithProtoJSON())
}

// roller is who answers a held roll: the player of its character, or the master.
func (f *fight) roller(o *playv1.HeldRollOffer) *table.Person {
	return f.person(&playv1.Combatant{CharacterId: o.GetCharacterId()})
}

// held answers the questions a roll waits on, if any, and says whether the roll
// went on. A halfling's 1 is rolled again or kept as the turn's script says;
// nothing else is used.
func (f *fight) held(ctx context.Context, o *playv1.HeldRollOffer) bool {
	for range settleRounds {
		if o == nil {
			return true
		}
		q := &playv1.AnswerHeldRollRequest{CampaignId: f.t.CampaignID, HoldId: o.GetHoldId(), IdempotencyKey: uuid.NewString()}
		switch o.GetQuestion().(type) {
		case *playv1.HeldRollOffer_Lucky:
			a := &playv1.LuckyAnswer{Reroll: f.reroll}
			if f.reroll {
				a.Roll = &playv1.LuckyAnswer_RollInApp{RollInApp: true}
			}
			q.Answer = &playv1.AnswerHeldRollRequest_Lucky{Lucky: a}
		case *playv1.HeldRollOffer_Reroll:
			q.Answer = &playv1.AnswerHeldRollRequest_Reroll{Reroll: &playv1.RerollAnswer{}}
		default:
			q.Answer = &playv1.AnswerHeldRollRequest_Die{Die: &playv1.DieAnswer{}}
		}
		res, err := send(ctx, f, "AnswerHeldRoll", f.resources(f.roller(o)).AnswerHeldRoll, q)
		if err != nil {
			return false
		}
		o = res.GetNext()
	}
	return o == nil
}

// answerHeld answers every roll of the table that still waits.
func (f *fight) answerHeld(ctx context.Context) {
	res, err := send(ctx, f, "ListHeldRolls", f.resources(f.t.Master).ListHeldRolls, &playv1.ListHeldRollsRequest{CampaignId: f.t.CampaignID})
	if err != nil {
		return
	}
	for _, o := range res.GetOffers() {
		f.held(ctx, o)
	}
}
