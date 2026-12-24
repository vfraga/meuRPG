package play

import (
	"testing"

	"connectrpc.com/connect"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/heldmsg"
)

// A question held by the revision before this one has a row with no record of dice (RN-22). With typed dice and no face in
// the request, its answer counts no die of an effect; faces the request brought are read; with the app's dice it rolls as a
// first call.

// forgetKeptDice leaves the row of a held roll as a row with no record: the request alone.
func (a *armed) forgetKeptDice(t *testing.T, holdID string) {
	t.Helper()
	var kind string
	var row []byte
	if err := a.h.pool.QueryRow(t.Context(), `SELECT kind, request FROM inspiration_holds WHERE id = $1`, holdID).Scan(&kind, &row); err != nil {
		t.Fatalf("read the held roll: %v", err)
	}
	request, dice := heldmsg.Split(kind, row)
	if dice == nil {
		t.Fatalf("the row of %s has no record to strip", kind)
	}
	a.execSQL(t, `UPDATE inspiration_holds SET request = $2 WHERE id = $1`, holdID, request)
}

// oldRowOfToren is a question of Toren's Bardic die on a check: held is the roll that asked, and answer keeps the die and
// gives the settled roll.
type oldRowOfToren struct {
	holdID string
	total  int32
	answer func(t *testing.T) int32
}

func (a *armed) oldGroupRow(t *testing.T, typed bool, extra []int32) oldRowOfToren {
	t.Helper()
	req := &playv1.RollGroupCheckRequest{CampaignId: a.campaignID, IdempotencyKey: newKey(), GroupCheckId: a.askCheck(t, investigationKey), Roll: rollIn()}
	if typed {
		req.Roll, req.ExtraDieFaces = faces(10), extra
	}
	offer := a.sendGroupRoll(t, req).GetHeldRollOffer()
	return oldRowOfToren{holdID: offer.GetHoldId(), total: offer.GetD20().GetTotal(), answer: func(t *testing.T) int32 {
		t.Helper()
		if _, err := a.answerOutside(t, a.caio, offer.GetHoldId(), false, false, 0); err != nil {
			t.Fatalf("AnswerOutsideInspiration() error = %v", err)
		}
		return memberOf(a.groupView(t, a.caio), a.toren.GetId()).GetRoll().GetTotal()
	}}
}

func (a *armed) oldSceneRow(t *testing.T, typed bool, extra []int32) oldRowOfToren {
	t.Helper()
	req := &playv1.RollSceneCheckRequest{
		CampaignId: a.campaignID, ActionId: a.openedSceneAction(t, investigationKey), IdempotencyKey: newKey(),
		Roll: &playv1.RollSceneCheckRequest_RollInApp{RollInApp: true},
	}
	if typed {
		req.Roll, req.ExtraDieFaces = &playv1.RollSceneCheckRequest_D20Face{D20Face: 10}, extra
	}
	res, err := a.caio.play.RollSceneCheck(t.Context(), connect.NewRequest(req))
	if err != nil || res.Msg.GetHeldRollOffer() == nil {
		t.Fatalf("RollSceneCheck() = %v, %v; want the die's question", res, err)
	}
	offer := res.Msg.GetHeldRollOffer()
	return oldRowOfToren{holdID: offer.GetHoldId(), total: offer.GetD20().GetTotal(), answer: func(t *testing.T) int32 {
		t.Helper()
		out, err := a.answerHeldRoll(t, a.caio, offer.GetHoldId(), dieAnswer(false))
		if err != nil {
			t.Fatalf("AnswerHeldRoll() error = %v", err)
		}
		return out.GetSceneCheck().GetRoll().GetRoll().GetTotal()
	}}
}

// newOldRowTable is a party where Toren holds a Bardic die, so that each of its checks asks.
func newOldRowTable(t *testing.T, typed bool) *armed {
	t.Helper()
	a := newResourceTable(t)
	if typed {
		a.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
	}
	if _, err := a.giveOutside(t, a.bia, a.toren.GetId()); err != nil {
		t.Fatalf("give the die: %v", err)
	}
	return a
}

var oldRowKinds = map[string]func(*armed, *testing.T, bool, []int32) oldRowOfToren{
	"group check": (*armed).oldGroupRow,
	"scene check": (*armed).oldSceneRow,
}

// The row held with no die asked of the caller: the Guidance on Toren when it is answered adds nothing and stays.
func TestAnOldRowWithTypedDiceAndNoFaceIsAnsweredWithNoDieOfAnEffect(t *testing.T) {
	t.Parallel()
	for name, hold := range oldRowKinds {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newOldRowTable(t, true)
			held := hold(a, t, true, nil)
			a.forgetKeptDice(t, held.holdID)
			a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{a.toren})
			wantKeptTotal(t, "the answer with no die", held.answer(t), held.total)
			a.wantEffectRows(t, "the Guidance that gave nothing", guidanceKey, 1)
		})
	}
}

// The faces the request brought are read, and the effect is spent.
func TestAnOldRowWithTypedDiceAndItsFaceReadsIt(t *testing.T) {
	t.Parallel()
	for name, hold := range oldRowKinds {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newOldRowTable(t, true)
			a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{a.toren})
			held := hold(a, t, true, []int32{3})
			a.forgetKeptDice(t, held.holdID)
			wantKeptTotal(t, "the answer with the typed d4", held.answer(t), held.total)
			a.wantEffectRows(t, "the Guidance spent", guidanceKey, 0)
		})
	}
}

// With the app's dice the answer rolls the effect's die as a first call does: the 1 takes the place of the question's 4.
func TestAnOldRowWithAppDiceRollsTheEffectsDie(t *testing.T) {
	t.Parallel()
	for name, hold := range oldRowKinds {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newOldRowTable(t, false)
			a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{a.toren})
			a.keptRoll(10)
			held := hold(a, t, false, nil)
			a.forgetKeptDice(t, held.holdID)
			a.h.roller.queue(1)
			wantKeptTotal(t, "the answer with a die rolled again", held.answer(t), held.total-3)
			a.wantEffectRows(t, "the Guidance spent", guidanceKey, 0)
		})
	}
}
