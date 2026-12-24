package play

import (
	"testing"

	"connectrpc.com/connect"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The dice an effect adds to an asked check or saving throw, typed with the d20 (RN-18): the player's roll and the
// master's roll for a player take them as a scene roll does.

// typedAsked rolls a typed d20 and the typed faces of the extra dice for the character: by the master when byMaster, by u
// otherwise. It returns the roll as the one who made it reads it.
func (a *armed) typedAsked(t *testing.T, u *user, byMaster bool, checkID, characterID string, d20 int32, extra ...int32) (*playv1.CheckRoll, error) {
	t.Helper()
	if byMaster {
		res, err := a.master.contests.RollForPlayer(t.Context(), connect.NewRequest(&playv1.RollForPlayerRequest{
			CampaignId: a.campaignID, IdempotencyKey: newKey(), GroupCheckId: checkID, CharacterId: characterID, Roll: faces(d20), ExtraDieFaces: extra,
		}))
		if err != nil {
			return nil, err
		}
		return memberOf(res.Msg.GetGroupCheck(), characterID).GetRoll(), nil
	}
	res, err := u.contests.RollGroupCheck(t.Context(), connect.NewRequest(&playv1.RollGroupCheckRequest{
		CampaignId: a.campaignID, IdempotencyKey: newKey(), GroupCheckId: checkID, Roll: faces(d20), ExtraDieFaces: extra,
	}))
	if err != nil {
		return nil, err
	}
	return memberOf(res.Msg.GetGroupCheck(), characterID).GetRoll(), nil
}

func (a *armed) askCheck(t *testing.T, skill string) string {
	t.Helper()
	return a.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.SkillKey = skill }).GetId()
}

// plainTyped is the roll of a typed 10 with no effect on the character, the check closed after.
func (a *armed) plainTyped(t *testing.T, u *user, byMaster bool, characterID, skill string) *playv1.CheckRoll {
	t.Helper()
	check := a.askCheck(t, skill)
	roll, err := a.typedAsked(t, u, byMaster, check, characterID, 10)
	if err != nil {
		t.Fatalf("the roll with no effect: %v", err)
	}
	a.mustCloseGroup(t, check)
	return roll
}

// refuseBadDice checks the two refusals of the extra die: none typed, and a face a d4 has not. Neither names the effect,
// answers the check or spends anything.
func (a *armed) refuseBadDice(t *testing.T, byMaster bool, check, key string) {
	t.Helper()
	for _, c := range []struct {
		name  string
		extra []int32
		says  string
	}{
		{"the die missing", nil, "the roll takes 1 more die(s): type their faces in extra_die_faces"},
		{"a 5 on a d4", []int32{5}, "extra_die_faces[0] must be 1 to 4"},
	} {
		before := a.stateSnapshot(t)
		_, err := a.typedAsked(t, a.caio, byMaster, check, a.toren.GetId(), 10, c.extra...)
		if err == nil {
			t.Fatalf("%s: the roll was taken", c.name)
		}
		wantRefusal(t, c.name, err, connect.CodeInvalidArgument, c.says)
		a.wantEffectRows(t, c.name, key, 1)
		if after := a.stateSnapshot(t); after != before {
			t.Errorf("%s: the refusal changed the state:\nbefore:\n%s\nafter:\n%s", c.name, before, after)
		}
	}
}

func TestAnAskedRollTakesTheTypedDieOfAnEffect(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, key, skill, note string
		hidden, byMaster       bool
		delta                  int32
		left                   int
	}{
		{"Guidance, by the player", guidanceKey, investigationKey, "Orientação +1d4: 3", false, false, 3, 0},
		{"Guidance, by the master", guidanceKey, investigationKey, "Orientação +1d4: 3", false, true, 3, 0},
		{"Bless on a save, by the player", blessKey, "save:wis", "Bênção +1d4: 3", false, false, 3, 1},
		{"Bane on a save, by the master", baneKey, "save:wis", "Perdição -1d4: 3", false, true, -3, 1},
		{"a hidden Guidance, by the player", guidanceKey, investigationKey, "Outra fonte +1d4: 3", true, false, 3, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			a.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
			plain := a.plainTyped(t, a.caio, c.byMaster, a.toren.GetId(), c.skill)
			a.mustGiveEffect(t, c.key, []*charactersv1.Character{a.toren}, func(r *playv1.AddCharacterEffectRequest) { r.PlayerVisible = new(!c.hidden) })
			check := a.askCheck(t, c.skill)
			a.refuseBadDice(t, c.byMaster, check, c.key)
			roll, err := a.typedAsked(t, a.caio, c.byMaster, check, a.toren.GetId(), 10, 3)
			if err != nil {
				t.Fatalf("the roll with the die typed: %v", err)
			}
			wantAdded(t, "the roll with the die typed", roll, plain, c.delta, c.note)
			a.wantEffectRows(t, "after the roll", c.key, c.left)
		})
	}
}

// The die typed with a roll that waits for the Bardic Inspiration answer is the one that counts when it is settled.
func TestAnAskedRollKeptForTheBardicDieKeepsTheTypedFace(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	plain := a.plainTyped(t, a.caio, false, a.toren.GetId(), investigationKey)
	a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{a.toren})
	if _, err := a.giveOutside(t, a.bia, a.toren.GetId()); err != nil {
		t.Fatalf("give the die: %v", err)
	}
	check := a.askCheck(t, investigationKey)
	held, err := a.caio.contests.RollGroupCheck(t.Context(), connect.NewRequest(&playv1.RollGroupCheckRequest{
		CampaignId: a.campaignID, IdempotencyKey: newKey(), GroupCheckId: check, Roll: faces(10), ExtraDieFaces: []int32{3},
	}))
	if err != nil || held.Msg.GetHeldRollOffer().GetDie() == nil {
		t.Fatalf("RollGroupCheck() = %v, %v; want the die's question", held, err)
	}
	a.wantEffectRows(t, "while the question waits", guidanceKey, 1)
	if _, err := a.answerOutside(t, a.caio, held.Msg.GetHeldRollOffer().GetHoldId(), true, false, 5); err != nil {
		t.Fatalf("AnswerOutsideInspiration() error = %v", err)
	}
	roll := memberOf(a.groupView(t, a.caio), a.toren.GetId()).GetRoll()
	wantAdded(t, "the settled roll (the d8's 5 and the d4's 3)", roll, plain, 5+3, "Orientação +1d4: 3")
	a.wantEffectRows(t, "after the answer", guidanceKey, 0)
}

// The same for Lucky: the typed d4 stays with the kept roll.
func TestAnAskedRollKeptForLuckyKeepsTheTypedFace(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	dalila, dalilaID := joinDalila(t, a.h, a.master, a.campaignID)
	plain := a.plainTyped(t, dalila, false, dalilaID, investigationKey)
	a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{{Id: dalilaID}})
	check := a.askCheck(t, investigationKey)
	held, err := dalila.contests.RollGroupCheck(t.Context(), connect.NewRequest(&playv1.RollGroupCheckRequest{
		CampaignId: a.campaignID, IdempotencyKey: newKey(), GroupCheckId: check, Roll: faces(1), ExtraDieFaces: []int32{3},
	}))
	if err != nil || held.Msg.GetHeldRollOffer().GetLucky() == nil {
		t.Fatalf("RollGroupCheck() = %v, %v; want Lucky's question", held, err)
	}
	if _, err := answerOutsideLucky(t, dalila, a.campaignID, held.Msg.GetHeldRollOffer().GetHoldId(), outsideRerollTyped(14)); err != nil {
		t.Fatalf("AnswerOutsideLucky() error = %v", err)
	}
	roll := memberOf(a.groupView(t, dalila), dalilaID).GetRoll()
	// The plain roll counted a 10; this one counts the 14 and the d4's 3.
	wantAdded(t, "the settled roll", roll, plain, 4+3, "Orientação +1d4: 3")
	if got := a.effectRows(t, dalilaID, guidanceKey); got != 0 {
		t.Errorf("after the answer: %d effects of Guidance, want 0", got)
	}
}
