package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The initiative of a character that came into a running fight (#1625, C10, C11).

// C10: the same total as the group on turn: it joins that group from the next round.
func TestLateJoinTheSameTotalAsTheGroupOnTurnActsWithItFromTheNextRound(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	a.mustJoinLate(t, e, a.bri)
	e = a.lateRoll(t, a.bia, "Brisa", 17) // 20, as Toren
	if got := byLabel(t, e, "Brisa").GetInitiative(); got != byLabel(t, e, "Toren").GetInitiative() {
		t.Fatalf("Brisa's total = %d, want Toren's %d", got, byLabel(t, e, "Toren").GetInitiative())
	}
	a.wantOnTurn(t, "after the roll", 1, "Toren")
	a.passThrough(t, 1, "Pensantus", "Goblin")
	a.pass(t)
	a.wantOnTurn(t, "the next round", 2, "Brisa,Toren")
}

// wantSecondRollRefused: a second initiative in a running fight is refused to the player and to the master.
func (a *armed) wantSecondRollRefused(t *testing.T, label string, owner *user) {
	t.Helper()
	before := byLabel(t, a.get(t, a.master), label).GetInitiative()
	for _, u := range []*user{owner, a.master} {
		_, err := a.submitInitiative(t, u, a.get(t, a.master), label, 20)
		wantBlockedBy(t, "a second SubmitInitiative", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_INITIATIVE_ALREADY_SET)
	}
	if got := byLabel(t, a.get(t, a.master), label).GetInitiative(); got != before {
		t.Errorf("%s's initiative changed from %d to %d", label, before, got)
	}
}

func TestLateJoinThePlayerRollsInTheAppOrTypesAndCannotRollTwice(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"in the app", "typed", "by the master"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			e := a.lateParty(t)
			e = a.mustJoinLate(t, e, a.bri)
			_, err := a.submitInitiative(t, a.caio, e, "Brisa", 5)
			wantCode(t, "another player's SubmitInitiative", err, connect.CodePermissionDenied)
			switch how {
			case "typed":
				a.lateRoll(t, a.bia, "Brisa", 9)
			case "by the master":
				a.lateRoll(t, a.master, "Brisa", 9)
			default:
				a.h.roller.queue(9)
				if _, err := a.bia.combat.SubmitInitiative(t.Context(), connect.NewRequest(&playv1.SubmitInitiativeRequest{
					CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Brisa"), IdempotencyKey: newKey(),
					Roll: &playv1.SubmitInitiativeRequest_RollInApp{RollInApp: true},
				})); err != nil {
					t.Fatalf("SubmitInitiative(in the app) error = %v", err)
				}
			}
			c := byLabel(t, a.get(t, a.master), "Brisa")
			if c.GetInitiative() != 9+c.GetInitiativeBonus() || c.GetInitiativeFace() != 9 {
				t.Errorf("Brisa = %d (face %d), want 9 + %d", c.GetInitiative(), c.GetInitiativeFace(), c.GetInitiativeBonus())
			}
			a.wantSecondRollRefused(t, "Brisa", a.bia)
		})
	}
}

type lateQuestion struct {
	race   string
	die    bool
	face   int32
	answer func(*playv1.AnswerHeldRollRequest)
	faces  []int
	want   int32 // the total without Toren's bonus
}

// lateKeptD20 brings Toren into the fight, rolls a d20 that asks a question, and answers it.
func lateKeptD20(t *testing.T, q lateQuestion) {
	t.Helper()
	a := newCastersOf(t, 3, q.race)
	e := a.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Pensantus": 18, "Brisa": 9},
		reveal:  []string{"Goblin"},
		at:      map[string][2]int32{"Goblin": {4, 3}, "Pensantus": {10, 3}, "Brisa": {4, 9}},
	})
	if q.die {
		giveDieByRow(t, a.h, a.campaignID, a.toren.GetId())
	}
	e = a.mustJoinLate(t, e, a.toren)
	res, err := a.submitInitiative(t, a.caio, e, "Toren", q.face)
	if err != nil || res.GetHeldRollOffer() == nil {
		t.Fatalf("SubmitInitiative() = %v, %v; want the question", res, err)
	}
	if byLabel(t, a.get(t, a.master), "Toren").Initiative != nil {
		t.Error("Toren's initiative is set while the question waits")
	}
	a.pass(t) // the fight goes on while the question waits
	a.h.roller.queue(q.faces...)
	if _, err := a.answerHeldRoll(t, a.caio, res.GetHeldRollOffer().GetHoldId(), q.answer); err != nil {
		t.Fatalf("AnswerHeldRoll() in the running fight error = %v", err)
	}
	a.wantFirstTurn(t, "Toren", playv1.FirstTurn_FIRST_TURN_NEXT_ROUND, a.master, a.caio)
	toren := byLabel(t, a.get(t, a.master), "Toren")
	if toren.GetInitiative() != q.want+toren.GetInitiativeBonus() {
		t.Errorf("Toren's initiative = %d, want %d + %d", toren.GetInitiative(), q.want, toren.GetInitiativeBonus())
	}
}

// C11: the question about the d20 waits in the running fight, holds nobody's turn, and is answered.
func TestLateJoinTheKeptD20OfTheInitiativeIsAskedAndAnswered(t *testing.T) {
	t.Parallel()
	for name, q := range map[string]lateQuestion{
		"Lucky":        {race: "race:halfling", face: 1, answer: luckyAnswer(14), want: 14},
		"a Bardic die": {die: true, face: 7, answer: dieAnswer(true), faces: []int{4}, want: 11},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			lateKeptD20(t, q)
		})
	}
}

func TestLateJoinATableDieGoesOnTheInitiative(t *testing.T) {
	t.Parallel()
	g := newRollDiceTable(t)
	e := g.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: g.goblin.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Toren": 18},
	})
	g.mustJoinLate(t, e, g.pens)
	g.h.roller.queue(12, 3) // the d20, then the die
	if _, err := g.ana.combat.SubmitInitiative(t.Context(), connect.NewRequest(&playv1.SubmitInitiativeRequest{
		CampaignId: g.campaignID, EncounterId: e.GetId(), CombatantId: g.id(t, "Pensantus"), IdempotencyKey: newKey(),
		Roll: &playv1.SubmitInitiativeRequest_RollInApp{RollInApp: true}, ManeuverKey: g.dash,
	})); err != nil {
		t.Fatalf("SubmitInitiative(with the die) error = %v", err)
	}
	if got, want := byLabel(t, g.get(t, g.master), "Pensantus").GetInitiative(), 12+g.pens.GetDerived().GetInitiative()+3; got != want {
		t.Errorf("initiative = %d, want %d", got, want)
	}
	if got := g.usesLeft(t); got != 1 {
		t.Errorf("uses left = %d, want 1", got)
	}
}
