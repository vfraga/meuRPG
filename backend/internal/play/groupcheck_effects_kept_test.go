package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Each face kept with a question belongs to the die that showed it (RN-22): what the answer counts is matched by who gave
// the die, never by its place among the dice the character has when the question is answered.

// keptSceneRoll opens a scene with one action of the key and rolls it as u with the app's dice, returning the question.
func (a *armed) keptSceneRoll(t *testing.T, u *user, action, maneuver string) *playv1.HeldRollOffer {
	t.Helper()
	res, err := u.play.RollSceneCheck(t.Context(), connect.NewRequest(&playv1.RollSceneCheckRequest{
		CampaignId: a.campaignID, ActionId: action, IdempotencyKey: newKey(), ManeuverKey: maneuver,
		Roll: &playv1.RollSceneCheckRequest_RollInApp{RollInApp: true},
	}))
	if err != nil || res.Msg.GetHeldRollOffer() == nil {
		t.Fatalf("RollSceneCheck() = %v, %v; want the die's question", res, err)
	}
	return res.Msg.GetHeldRollOffer()
}

func (a *armed) openedSceneAction(t *testing.T, key string) string {
	t.Helper()
	point, actions := a.h.newScene(a.mapID, "Ponte", true, 3, sceneSpec{key: key})
	a.openScene(t, point)
	return actions[0]
}

// keepSceneAnswer answers the die's question without the die and returns the settled roll of the answer. The 1 queued
// shows if any die is rolled again.
func (a *armed) keepSceneAnswer(t *testing.T, u *user, holdID string) *playv1.SceneRoll {
	t.Helper()
	a.h.roller.queue(1)
	res, err := a.answerHeldRoll(t, u, holdID, dieAnswer(false))
	if err != nil {
		t.Fatalf("AnswerHeldRoll() error = %v", err)
	}
	return res.GetSceneCheck().GetRoll()
}

func (a *armed) endEffectsOf(t *testing.T, characterID, key string) {
	t.Helper()
	a.execSQL(t, `DELETE FROM character_effects WHERE character_id = $1 AND source_key = $2`, characterID, key)
}

func TestAKeptManeuverDieKeepsItsFaceWhenGuidanceEndsWhileTheQuestionWaits(t *testing.T) {
	t.Parallel()
	g := newRollDiceTable(t)
	bard := g.h.newUser("Duda")
	g.h.join(g.master, g.campaignID, bard)
	bard.hero(t, g.campaignID, "Duda", "class:bard", "race:human", 5,
		&rulesv1.AbilityScores{Strength: 8, Dexterity: 14, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 16}, nil, nil)
	g.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{g.pens})
	if _, err := g.giveOutside(t, bard, g.pens.GetId()); err != nil {
		t.Fatalf("give the die: %v", err)
	}
	action := g.openedSceneAction(t, "skill:perception")
	g.h.roller.queue(2, 5, 10) // Guidance's d4, the maneuver's die, the d20
	offer := g.keptSceneRoll(t, g.ana, action, g.look)
	g.endEffectsOf(t, g.pens.GetId(), guidanceKey)
	roll := g.keepSceneAnswer(t, g.ana, offer.GetHoldId())
	wantKeptTotal(t, "the roll without Guidance", roll.GetRoll().GetTotal(), offer.GetD20().GetTotal()-2)
	if !hasDieSource(roll, "+1d6: 5") || hasDieSource(roll, "+1d4") {
		t.Errorf("the sources = %v, want the maneuver die's 5 alone", roll.GetSources())
	}
	if got := g.usesLeft(t); got != 1 {
		t.Errorf("uses left = %d, want 1: the maneuver die counted", got)
	}
}

// torenHeldOnScene gives Toren the effect and the bard's die and keeps a scene roll of the key: the d4 shows 4.
func (a *armed) torenHeldOnScene(t *testing.T, effect, key string) *playv1.HeldRollOffer {
	t.Helper()
	a.mustGiveEffect(t, effect, []*charactersv1.Character{a.toren})
	if _, err := a.giveOutside(t, a.bia, a.toren.GetId()); err != nil {
		t.Fatalf("give the die: %v", err)
	}
	action := a.openedSceneAction(t, key)
	a.keptRoll(10)
	return a.keptSceneRoll(t, a.caio, action, "")
}

func TestAKeptFaceOfBlessIsNotGivenToABaneThatReplacesIt(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	offer := a.torenHeldOnScene(t, blessKey, "save:wis")
	a.endEffectsOf(t, a.toren.GetId(), blessKey)
	a.mustGiveEffect(t, baneKey, []*charactersv1.Character{a.toren})
	roll := a.keepSceneAnswer(t, a.caio, offer.GetHoldId())
	wantKeptTotal(t, "the save with neither die", roll.GetRoll().GetTotal(), offer.GetD20().GetTotal()-4)
	if hasDieSource(roll, "1d4") {
		t.Errorf("the sources = %v, want no die of an effect", roll.GetSources())
	}
}

func TestAKeptFaceIsNotGivenToGuidanceCastAgain(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	offer := a.torenHeldOnScene(t, guidanceKey, investigationKey)
	a.endEffectsOf(t, a.toren.GetId(), guidanceKey)
	a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{a.toren})
	roll := a.keepSceneAnswer(t, a.caio, offer.GetHoldId())
	wantKeptTotal(t, "the check without the first Guidance", roll.GetRoll().GetTotal(), offer.GetD20().GetTotal()-4)
	if hasDieSource(roll, "1d4") {
		t.Errorf("the sources = %v, want no die of an effect", roll.GetSources())
	}
	a.wantEffectRows(t, "the Guidance cast again", guidanceKey, 1)
}

// With the app's dice the faces a caller sends are not read, held or not: an effect that begins while the question waits
// adds nothing.
func TestAFaceSentWithAppDiceNeverCountsForAnEffectThatBeginsWhileTheQuestionWaits(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	dalila, dalilaID := joinDalila(t, a.h, a.master, a.campaignID)
	check := a.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.SkillKey = investigationKey })
	a.h.roller.queue(1)
	res, err := dalila.contests.RollGroupCheck(t.Context(), connect.NewRequest(&playv1.RollGroupCheckRequest{
		CampaignId: a.campaignID, IdempotencyKey: newKey(), GroupCheckId: check.GetId(), Roll: rollIn(), ExtraDieFaces: []int32{4},
	}))
	if err != nil || res.Msg.GetHeldRollOffer() == nil {
		t.Fatalf("RollGroupCheck() = %v, %v; want Lucky's question", res, err)
	}
	a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{{Id: dalilaID}})
	if _, err := answerOutsideLucky(t, dalila, a.campaignID, res.Msg.GetHeldRollOffer().GetHoldId(), outsideRerollTyped(14)); err != nil {
		t.Fatalf("AnswerOutsideLucky() error = %v", err)
	}
	roll := memberOf(a.groupView(t, dalila), dalilaID).GetRoll()
	wantKeptTotal(t, "the roll without the effect", roll.GetTotal(), 14+res.Msg.GetHeldRollOffer().GetD20().GetModifier())
	if got := effectNotes(roll); !slices.Equal(got, nil) {
		t.Errorf("effect notes = %v, want none", got)
	}
	if got := a.effectRows(t, dalilaID, guidanceKey); got != 1 {
		t.Errorf("%d effects of Guidance, want 1: it gave nothing to this roll", got)
	}
}

func TestATypedDieOfAnEffectThatEndedLeavesTheAnswerToBeTaken(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	a.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
	a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{a.toren})
	if _, err := a.giveOutside(t, a.bia, a.toren.GetId()); err != nil {
		t.Fatalf("give the die: %v", err)
	}
	check := a.askCheck(t, investigationKey)
	held, err := a.caio.contests.RollGroupCheck(t.Context(), connect.NewRequest(&playv1.RollGroupCheckRequest{
		CampaignId: a.campaignID, IdempotencyKey: newKey(), GroupCheckId: check, Roll: faces(10), ExtraDieFaces: []int32{3},
	}))
	if err != nil || held.Msg.GetHeldRollOffer() == nil {
		t.Fatalf("RollGroupCheck() = %v, %v; want the die's question", held, err)
	}
	a.endEffectsOf(t, a.toren.GetId(), guidanceKey)
	if _, err := a.answerOutside(t, a.caio, held.Msg.GetHeldRollOffer().GetHoldId(), false, false, 0); err != nil {
		t.Fatalf("AnswerOutsideInspiration() error = %v", err)
	}
	roll := memberOf(a.groupView(t, a.caio), a.toren.GetId()).GetRoll()
	wantKeptTotal(t, "the roll without the effect", roll.GetTotal(), held.Msg.GetHeldRollOffer().GetD20().GetTotal()-3)
}

// The master answers a held Search action of a combat: the end of the effect the roll spent is stored under the master.
func TestTheMastersAnswerToAHeldSearchStoresTheEffectsEndUnderTheMaster(t *testing.T) {
	t.Parallel()
	r := newTrapRig(t)
	e := r.fight(t)
	r.mustAddEffect(t, e, guidanceKey, []string{"Toren"}, func(*playv1.AddLastingEffectRequest) {})
	r.giveCombatantDie(t, "Toren", e)
	r.h.roller.queue(4, 10)
	held, err := r.trapSearchCall(t, r.caio, func(q *playv1.SearchForTrapsRequest) {
		q.Skill, q.Roll = perception, &playv1.SearchForTrapsRequest_RollInApp{RollInApp: true}
	})
	if err != nil || held.GetHeldRollOffer() == nil {
		t.Fatalf("SearchForTraps() = %v, %v; want the die's question", held, err)
	}
	r.h.afterThePlayersChance()
	if _, err := r.answerHeldRoll(t, r.master, held.GetHeldRollOffer().GetHoldId(), dieAnswer(false)); err != nil {
		t.Fatalf("AnswerHeldRoll() error = %v", err)
	}
	var actor string
	if err := r.h.pool.QueryRow(t.Context(), `SELECT actor_user_id::text FROM session_events WHERE kind = $1`, eventLastingEnded).Scan(&actor); err != nil || actor != r.master.id {
		t.Errorf("the effect's end is stored under %q (%v), want the master %q", actor, err, r.master.id)
	}
}
