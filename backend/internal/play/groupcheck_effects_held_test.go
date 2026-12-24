package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A roll kept for an answer settles on the dice it was kept with (RN-22): with the app's dice the d4 of Guidance shows one
// face in the question, in the total and in the note. Each test queues a 4 for the roll that asks and a 1 for the run that
// answers, so a die rolled a second time shows.

// keptRoll queues the faces of the roll that asks: the d4 of Guidance, then the d20.
func (a *armed) keptRoll(d20 int) { a.h.roller.queue(4, d20) }

// askedCheckOfToren is an asked Investigation check kept for the Bardic die Toren holds, under Guidance: it returns the
// request, so that a retry sends it again, and the question.
func (a *armed) askedCheckOfToren(t *testing.T) (*playv1.RollGroupCheckRequest, *playv1.HeldRollOffer) {
	t.Helper()
	a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{a.toren})
	if _, err := a.giveOutside(t, a.bia, a.toren.GetId()); err != nil {
		t.Fatalf("give the die: %v", err)
	}
	check := a.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.SkillKey = investigationKey })
	req := &playv1.RollGroupCheckRequest{CampaignId: a.campaignID, IdempotencyKey: newKey(), GroupCheckId: check.GetId(), Roll: rollIn()}
	a.keptRoll(10)
	return req, a.sendGroupRoll(t, req).GetHeldRollOffer()
}

func (a *armed) sendGroupRoll(t *testing.T, req *playv1.RollGroupCheckRequest) *playv1.RollGroupCheckResponse {
	t.Helper()
	res, err := a.caio.contests.RollGroupCheck(t.Context(), connect.NewRequest(req))
	if err != nil {
		t.Fatalf("RollGroupCheck() error = %v", err)
	}
	return res.Msg
}

// keepDie answers the die's question of the hold without the die, after queuing the 1 a second d4 would show.
func (a *armed) keepDie(t *testing.T, u *user, holdID string) {
	t.Helper()
	a.h.roller.queue(1)
	if _, err := a.answerOutside(t, u, holdID, false, false, 0); err != nil {
		t.Fatalf("AnswerOutsideInspiration() error = %v", err)
	}
}

// wantKeptTotal checks that the settled total is the one of the question: its d20 and its modifier, the d4 of 4 in it.
func wantKeptTotal(t *testing.T, what string, got, want int32) {
	t.Helper()
	if got != want {
		t.Errorf("%s: total = %d, want %d, what the question showed", what, got, want)
	}
}

func (a *armed) wantKeptCheck(t *testing.T, u *user, characterID string, total int32) {
	t.Helper()
	roll := memberOf(a.groupView(t, u), characterID).GetRoll()
	wantKeptTotal(t, "the settled check", roll.GetTotal(), total)
	if got := effectNotes(roll); len(got) != 1 || got[0] != "Orientação +1d4: 4" {
		t.Errorf("effect notes = %v, want the d4 the question showed", got)
	}
}

func TestAKeptAskedCheckSettlesOnItsEffectDie(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	req, offer := a.askedCheckOfToren(t)
	if again := a.sendGroupRoll(t, req).GetHeldRollOffer(); again.GetHoldId() != offer.GetHoldId() {
		t.Fatalf("a retry while the question waits = %v, want the question %s", again, offer.GetHoldId())
	}
	a.keepDie(t, a.caio, offer.GetHoldId())
	a.wantKeptCheck(t, a.caio, a.toren.GetId(), offer.GetD20().GetTotal())
	a.wantEffectRows(t, "after the answer", guidanceKey, 0)
	// The first call again, after the answer, reads the same roll.
	again := a.sendGroupRoll(t, req)
	wantKeptTotal(t, "the retry", memberOf(again.GetGroupCheck(), a.toren.GetId()).GetRoll().GetTotal(), offer.GetD20().GetTotal())
}

// dalilaUnderGuidance puts a halfling, who asks Lucky's question on a 1, under Guidance.
func (a *armed) dalilaUnderGuidance(t *testing.T) (*user, string) {
	t.Helper()
	dalila, id := joinDalila(t, a.h, a.master, a.campaignID)
	a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{{Id: id}})
	return dalila, id
}

// Lucky's question, then the die's: both keep the d4 of the first roll.
func TestAKeptAskedCheckSettlesOnItsEffectDieAfterTwoQuestions(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	dalila, dalilaID := a.dalilaUnderGuidance(t)
	if _, err := a.giveOutside(t, a.bia, dalilaID); err != nil {
		t.Fatalf("give the die: %v", err)
	}
	check := a.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.SkillKey = investigationKey })
	a.keptRoll(1)
	held, err := a.rollGroupWith(t, dalila, check.GetId(), rollIn())
	if err != nil || held.GetHeldRollOffer() == nil {
		t.Fatalf("RollGroupCheck() = %v, %v; want Lucky's question", held, err)
	}
	a.h.roller.queue(1)
	if _, err := answerOutsideLucky(t, dalila, a.campaignID, held.GetHeldRollOffer().GetHoldId(), outsideRerollTyped(14)); err != nil {
		t.Fatalf("AnswerOutsideLucky() error = %v", err)
	}
	offers := a.listHeldRolls(t, dalila)
	if len(offers) != 1 {
		t.Fatalf("Dalila reads %v, want the die's question", offers)
	}
	a.keepDie(t, dalila, offers[0].GetHoldId())
	a.wantKeptCheck(t, dalila, dalilaID, 14+held.GetHeldRollOffer().GetD20().GetModifier())
}

func TestTheMastersKeptRollForAPlayerSettlesOnItsEffectDie(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{a.toren})
	if _, err := a.giveOutside(t, a.bia, a.toren.GetId()); err != nil {
		t.Fatalf("give the die: %v", err)
	}
	check := a.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.SkillKey = investigationKey })
	a.h.roller.queue(4)
	res, err := a.rollForPlayer(t, a.master, check.GetId(), a.toren.GetId(), 10)
	if err != nil || res.GetHeldRollOffer() == nil {
		t.Fatalf("RollForPlayer() = %v, %v; want the die's question", res, err)
	}
	a.keepDie(t, a.caio, res.GetHeldRollOffer().GetHoldId())
	a.wantKeptCheck(t, a.master, a.toren.GetId(), res.GetHeldRollOffer().GetD20().GetTotal())
}

func TestAKeptSceneCheckSettlesOnItsEffectDie(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{a.toren})
	if _, err := a.giveOutside(t, a.bia, a.toren.GetId()); err != nil {
		t.Fatalf("give the die: %v", err)
	}
	point, actions := a.h.newScene(a.mapID, "Ponte", true, 3, sceneSpec{key: investigationKey})
	a.openScene(t, point)
	req := &playv1.RollSceneCheckRequest{CampaignId: a.campaignID, ActionId: actions[0], IdempotencyKey: newKey(), Roll: &playv1.RollSceneCheckRequest_RollInApp{RollInApp: true}}
	send := func() *playv1.RollSceneCheckResponse {
		t.Helper()
		res, err := a.caio.play.RollSceneCheck(t.Context(), connect.NewRequest(req))
		if err != nil {
			t.Fatalf("RollSceneCheck() error = %v", err)
		}
		return res.Msg
	}
	a.keptRoll(10)
	offer := send().GetHeldRollOffer()
	if again := send().GetHeldRollOffer(); offer == nil || again.GetHoldId() != offer.GetHoldId() {
		t.Fatalf("the question = %v, then %v on a retry", offer, again)
	}
	roll := a.keepSceneAnswer(t, a.caio, offer.GetHoldId())
	wantKeptTotal(t, "the settled scene check", roll.GetRoll().GetTotal(), offer.GetD20().GetTotal())
	if !hasDieSource(roll, "+1d4: 4") {
		t.Errorf("the sources = %v, want the d4 of 4", roll.GetSources())
	}
	// The first call again reads the same roll (a replay has no sources).
	wantKeptTotal(t, "the retry", send().GetRoll().GetRoll().GetTotal(), offer.GetD20().GetTotal())
}

func TestAKeptHintTrySettlesOnItsEffectDie(t *testing.T) {
	t.Parallel()
	p := newPuzzleTable(t)
	dalila, _ := p.dalilaUnderGuidance(t)
	puz := p.riddle(t, "A porta da Cripta pergunta", hintCheck("skill:investigation", 15))
	p.show(t, puz.GetId())
	key := newKey()
	p.keptRoll(1)
	held, err := p.tryHintKey(t, dalila, puz.GetId(), 0, key)
	if err != nil || held.GetHeldRollOffer() == nil {
		t.Fatalf("TryPuzzleHint() = %v, %v; want Lucky's question", held, err)
	}
	p.h.roller.queue(1)
	done, err := answerOutsideLucky(t, dalila, p.campaignID, held.GetHeldRollOffer().GetHoldId(), outsideRerollTyped(14))
	if err != nil {
		t.Fatalf("AnswerOutsideLucky() error = %v", err)
	}
	total := 14 + held.GetHeldRollOffer().GetD20().GetModifier()
	wantKeptTotal(t, "the settled try", done.GetHintTry().GetRoll().GetTotal(), total)
	again, err := p.tryHintKey(t, dalila, puz.GetId(), 0, key)
	if err != nil || !again.GetReplayed() {
		t.Fatalf("the first call again = %v, %v; want the try replayed", again, err)
	}
}

func TestAKeptTrapSearchSettlesOnItsEffectDie(t *testing.T) {
	t.Parallel()
	r := newTrapRig(t)
	dalila, dalilaID := r.dalilaUnderGuidance(t)
	r.place(t, dalilaID, 8, 7)
	req := &playv1.SearchForTrapsRequest{
		CampaignId: r.campaignID, IdempotencyKey: newKey(), Skill: investigation, Roll: &playv1.SearchForTrapsRequest_RollInApp{RollInApp: true},
	}
	r.keptRoll(1)
	held, err := dalila.play.SearchForTraps(t.Context(), connect.NewRequest(req))
	if err != nil || held.Msg.GetHeldRollOffer() == nil {
		t.Fatalf("SearchForTraps() = %v, %v; want Lucky's question", held, err)
	}
	r.h.roller.queue(1)
	done, err := answerOutsideLucky(t, dalila, r.campaignID, held.Msg.GetHeldRollOffer().GetHoldId(), outsideRerollTyped(14))
	if err != nil {
		t.Fatalf("AnswerOutsideLucky() error = %v", err)
	}
	total := 14 + held.Msg.GetHeldRollOffer().GetD20().GetModifier()
	wantKeptTotal(t, "the settled search", done.GetTrapSearch().GetRoll().GetTotal(), total)
	if _, err := dalila.play.SearchForTraps(t.Context(), connect.NewRequest(req)); err != nil {
		t.Errorf("the first call again: %v", err)
	}
}

// An effect that ends while the question waits no longer counts: the answer settles the roll without its die.
func TestAnEffectThatEndsWhileTheQuestionWaitsAddsNothing(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	_, offer := a.askedCheckOfToren(t)
	a.execSQL(t, `DELETE FROM character_effects WHERE character_id = $1 AND source_key = $2`, a.toren.GetId(), guidanceKey)
	a.keepDie(t, a.caio, offer.GetHoldId())
	roll := memberOf(a.groupView(t, a.caio), a.toren.GetId()).GetRoll()
	wantKeptTotal(t, "the roll without the effect", roll.GetTotal(), offer.GetD20().GetTotal()-4)
	if got := effectNotes(roll); len(got) != 0 {
		t.Errorf("effect notes = %v, want none", got)
	}
}

// A kept roll that is dropped spends no effect.
func TestADroppedKeptCheckSpendsNoEffect(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	req, offer := a.askedCheckOfToren(t)
	a.mustCloseGroup(t, req.GetGroupCheckId())
	if _, err := a.answerOutside(t, a.caio, offer.GetHoldId(), false, false, 0); err == nil {
		t.Error("the answer to the question of a closed check was taken")
	}
	a.wantEffectRows(t, "after the check closed", guidanceKey, 1)
}

// A Guidance that was cast ends with the asked check, and the caster's concentration with it, out of a combat.
func TestAnAskedCheckEndsTheConcentrationOfACastGuidance(t *testing.T) {
	t.Parallel()
	a := newBlessersParty(t)
	cast := a.mustCastOut(t, a.bia, a.bri, guidanceKey, nil, false, []*charactersv1.Character{a.toren}).GetCast()
	a.askAndRoll(t, a.caio, a.toren.GetId(), investigationKey)
	a.wantEffectRows(t, "after the check", guidanceKey, 0)
	var status string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT status FROM spell_casts WHERE id = $1`, cast.GetId()).Scan(&status); err != nil || status != castEnded {
		t.Errorf("the cast is %q (%v), want %q: the concentration ended", status, err, castEnded)
	}
}

func TestAnAskedCheckInACombatEndsTheConcentrationOfACastGuidance(t *testing.T) {
	t.Parallel()
	a := newBlessersParty(t)
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{3}, players: map[string]int32{"Toren": 18, "Brisa": 1},
		reveal: []string{"Goblin"}, at: map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Brisa": {4, 4}},
	})
	a.passTo(t, e, "Brisa")
	e = a.get(t, a.master)
	inApp := func(r *playv1.CastSpellRequest) { r.Roll = &playv1.CastSpellRequest_RollInApp{RollInApp: true} }
	if _, err := a.cast(t, a.bia, e, "Brisa", guidanceKey, nil, a.at(t, "Toren"), inApp); err != nil {
		t.Fatalf("CastSpell(Guidance) error = %v", err)
	}
	if got := byLabel(t, a.get(t, a.master), "Brisa").GetConcentrationSpell(); got != guidanceKey {
		t.Fatalf("the caster concentrates on %q, want Guidance", got)
	}
	a.askAndRoll(t, a.caio, a.toren.GetId(), investigationKey)
	if got := byLabel(t, a.get(t, a.master), "Brisa").GetConcentrationSpell(); got != "" {
		t.Errorf("the caster still concentrates on %q after the check", got)
	}
}

// guidedInACombat is a running combat where one player has the Guidance another one holds.
func (a *armed) guidedInACombat(t *testing.T) {
	t.Helper()
	e := a.closeFight(t)
	a.mustAddEffect(t, e, guidanceKey, []string{"Toren"}, withCaster(t, a, "Pensantus"))
}

func (a *armed) wantGuidanceSpent(t *testing.T) {
	t.Helper()
	if f := cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), guidanceKey); f != nil {
		t.Errorf("Toren still has %v after the roll", f)
	}
}

func TestTheMastersAskedRollInACombatSpendsGuidance(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	a.guidedInACombat(t)
	a.masterAsksAndRolls(t, a.toren.GetId(), investigationKey)
	a.wantGuidanceSpent(t)
}

func TestASceneCheckInACombatSpendsGuidance(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	a.guidedInACombat(t)
	point, actions := a.h.newScene(a.mapID, "Ponte", true, 3, sceneSpec{key: investigationKey})
	a.openScene(t, point)
	roll, err := a.sceneRoll(t, a.caio, actions[0])
	if err != nil || !hasDieSource(roll, "+1d4: 4") {
		t.Fatalf("a scene check with Guidance in a combat = %v, %v; want +1d4: 4", roll, err)
	}
	a.wantGuidanceSpent(t)
}

func TestAHintTryInACombatSpendsGuidance(t *testing.T) {
	t.Parallel()
	p := newPuzzleTable(t)
	p.guidedInACombat(t)
	puz := p.riddle(t, "A porta da Cripta pergunta", hintCheck("skill:investigation", 15))
	p.show(t, puz.GetId())
	if _, err := p.tryHint(t, p.caio, puz.GetId(), 0); err != nil {
		t.Fatalf("TryPuzzleHint() error = %v", err)
	}
	p.wantGuidanceSpent(t)
}
