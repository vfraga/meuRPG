package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The master answers the die of a player's off-hand attack: the bonus action is spent once.
func TestIssue1260_TheMasterAnswersTheDieOfAPlayersOffHandAttack(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.heroWith(t, a.campaignID, "Toren", classLevel("class:fighter", 1, ""), abilities(16, 13, 14, 10, 8), []string{shortsword, dagger}, nil,
			[]string{"feature:fighter-fighting-style-defense"})
		a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1, abilities(10, 14, 12, 16, 8), nil, []string{fireBolt})
		a.bri = a.bia.hero(t, a.campaignID, "Orla", "class:bard", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 8, Dexterity: 14, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 16}, nil, nil)
	})
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{3}, reveal: []string{"Goblin"},
		players: map[string]int32{"Orla": 18, "Toren": 14, "Pensantus": 1},
		at:      map[string][2]int32{"Orla": {5, 3}, "Toren": {3, 3}, "Pensantus": {9, 9}, "Goblin": {4, 4}},
	})
	if _, err := a.giveInspiration(t, a.bia, e, "Orla", "Toren"); err != nil {
		t.Fatalf("GiveBardicInspiration() error = %v", err)
	}
	e = a.turnOf(t, "Toren")
	for _, step := range []struct {
		weapon string
		by     *user
	}{{shortsword, a.caio}, {dagger, a.master}} {
		a.h.roller.queue(2)
		held, err := a.attack(t, a.caio, e, "Toren", step.weapon, "Goblin", inAppRoll)
		if err != nil || held.GetHeldRollOffer() == nil {
			t.Fatalf("RollAttack(%s) = %v, %v; want a question", step.weapon, held, err)
		}
		if step.by == a.master {
			a.h.afterThePlayersChance()
		}
		if _, err := a.answer(t, step.by, e, held.GetHeldRollOffer().GetHoldId(), keepTheDie); err != nil {
			t.Fatalf("the answer for %s error = %v", step.weapon, err)
		}
	}
	c := byLabel(t, a.get(t, a.master), "Toren")
	if !c.GetActionUsed() || !c.GetBonusActionUsed() || a.attacksMade(t, "Toren") != 1 {
		t.Errorf("action used %v, bonus action used %v, attacks %d; want true, true and 1", c.GetActionUsed(), c.GetBonusActionUsed(), a.attacksMade(t, "Toren"))
	}
}

// The same StartContest sent again after its held die was answered returns the first result.
func TestIssue1260_AContestSentAgainAfterItsHeldDieReturnsTheFirstResult(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	c := a.arena(t, arenaPlan{})
	a.giveCombatantDie(t, "Toren", c.e)
	key := newKey()
	send := func() *playv1.StartContestResponse {
		t.Helper()
		c.h.roller.queue(15)
		res, err := c.startContest(t, a.caio, func(r *playv1.StartContestRequest) {
			r.InitiatorId, r.TargetId, r.IdempotencyKey = c.id(t, "Toren"), c.id(t, c.hob), key
			r.Purpose = playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE
		})
		if err != nil {
			t.Fatalf("StartContest() error = %v", err)
		}
		return res
	}
	held := send()
	if held.GetHeldRollOffer().GetHoldId() == "" {
		t.Fatalf("StartContest() = %v, want the question about the die", held)
	}
	c.h.roller.queue(4)
	out, err := a.answerHeldRoll(t, a.caio, held.GetHeldRollOffer().GetHoldId(), dieAnswer(true))
	if err != nil {
		t.Fatalf("AnswerHeldRoll() error = %v", err)
	}
	events := a.events(t)
	again := send()
	if want := out.GetContest().GetContest().GetId(); want == "" || again.GetContest().GetId() != want || a.events(t) != events {
		t.Errorf("the retry = %v with %d new events, want the contest %s and none", again, a.events(t)-events, want)
	}
}
