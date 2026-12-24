package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A group check roll that ends a one-time effect tells spell_casts_changed to the master and to the player of the character it
// was on, on each road that keeps the roll: the player's own, the master's for them and the answer to a question about it.

func heardEffectEnded(t *testing.T, g *hintRig, road string) {
	t.Helper()
	heard := kindsOf(g.drain())
	for _, name := range []string{"master", "Caio"} {
		if !slices.Contains(heard[name], kCasts) {
			t.Errorf("%s: %s heard %v, want %s among them", road, name, heard[name], kCasts)
		}
	}
}

func TestAGroupCheckRollThatEndsAnEffectTellsItsCasts(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name     string
		byMaster bool
	}{{"by the player", false}, {"by the master", true}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{a.toren})
			check := a.askCheck(t, investigationKey)
			g := a.stageHints(t)
			a.h.roller.queue(3) // Guidance's d4, rolled before the d20 the call queues
			call := a.rollGroupCall(t, a.caio, newKey(), check, 10)
			if c.byMaster {
				call = a.rollForCall(t, newKey(), check, a.toren.GetId(), 10)
			}
			do(t, call)
			a.wantEffectRows(t, "after the roll", guidanceKey, 0)
			heardEffectEnded(t, g, c.name)
		})
	}
}

func TestASettledGroupCheckRollThatEndsAnEffectTellsItsCasts(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{a.toren})
	if _, err := a.giveOutside(t, a.bia, a.toren.GetId()); err != nil {
		t.Fatalf("give the die: %v", err)
	}
	check := a.askCheck(t, investigationKey)
	a.h.roller.queue(3, 10) // Guidance's d4, then the d20
	held, err := a.caio.contests.RollGroupCheck(t.Context(), connect.NewRequest(&playv1.RollGroupCheckRequest{
		CampaignId: a.campaignID, IdempotencyKey: newKey(), GroupCheckId: check, Roll: rollIn(),
	}))
	if err != nil || held.Msg.GetHeldRollOffer().GetDie() == nil {
		t.Fatalf("RollGroupCheck() = %v, %v; want the die's question", held, err)
	}
	g := a.stageHints(t)
	a.h.roller.queue(5)
	if _, err := a.answerOutside(t, a.caio, held.Msg.GetHeldRollOffer().GetHoldId(), true, true, 0); err != nil {
		t.Fatalf("AnswerOutsideInspiration() error = %v", err)
	}
	a.wantEffectRows(t, "after the answer", guidanceKey, 0)
	heardEffectEnded(t, g, "the settled roll")
}
