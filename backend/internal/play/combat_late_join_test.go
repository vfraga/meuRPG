package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A player's character that comes into a combat that is running (#1625). It has no initiative until it is rolled: until
// then it waits at the end of the order and no turn is given to it. These tests need the database.

// lateFight starts and begins the combat of p with only the heroes p.players names: the others stay out of it. A
// request that lists a player's character brings no whole party.
func (a *armed) lateFight(t *testing.T, p plan) *playv1.Encounter {
	t.Helper()
	heroes := map[string]*charactersv1.Character{"Toren": a.toren, "Pensantus": a.pens, "Brisa": a.bri, "Sálvia": a.bri}
	for _, name := range []string{"Toren", "Pensantus", "Brisa", "Sálvia"} {
		if _, ok := p.players[name]; ok {
			p.npcs = append(p.npcs, &playv1.Participant{CharacterId: heroes[name].GetId()})
		}
	}
	return a.start(t, p)
}

// lateParty is the usual running fight without Brisa: Toren 20 (on turn), Pensantus 5 and one goblin on 1.
func (a *armed) lateParty(t *testing.T) *playv1.Encounter {
	t.Helper()
	return a.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Toren": 18, "Pensantus": 3},
		reveal:  []string{"Goblin"},
		at:      map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Pensantus": {10, 3}},
	})
}

// joinLate is AddCombatants of the players' characters, as the master.
func (a *armed) joinLate(t *testing.T, e *playv1.Encounter, who ...*charactersv1.Character) (*playv1.Encounter, error) {
	t.Helper()
	req := &playv1.AddCombatantsRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey()}
	for _, c := range who {
		req.Participants = append(req.Participants, &playv1.Participant{CharacterId: c.GetId()})
	}
	res, err := a.master.combat.AddCombatants(t.Context(), connect.NewRequest(req))
	if err != nil {
		return nil, err
	}
	return res.Msg.GetEncounter(), nil
}

func (a *armed) mustJoinLate(t *testing.T, e *playv1.Encounter, who ...*charactersv1.Character) *playv1.Encounter {
	t.Helper()
	out, err := a.joinLate(t, e, who...)
	if err != nil {
		t.Fatalf("AddCombatants(a player's character, running fight) error = %v", err)
	}
	return out
}

// lateRoll is SubmitInitiative as u with a typed d20; it must work, and it returns the master's copy.
func (a *armed) lateRoll(t *testing.T, u *user, label string, face int32) *playv1.Encounter {
	t.Helper()
	if _, err := a.submitInitiative(t, u, a.get(t, a.master), label, face); err != nil {
		t.Fatalf("SubmitInitiative(%s, %d) in the running fight error = %v", label, face, err)
	}
	return a.get(t, a.master)
}

// wantOnTurn fails unless the master reads this round and this group on turn.
func (a *armed) wantOnTurn(t *testing.T, when string, round int32, labels string) {
	t.Helper()
	e := a.get(t, a.master)
	if e.GetRound() != round || group(e) != labels {
		t.Errorf("%s: round %d group %q, want round %d group %q", when, e.GetRound(), group(e), round, labels)
	}
}

// pass ends the turn (or the part) of the one on turn, as the master.
func (a *armed) pass(t *testing.T) *playv1.Encounter {
	t.Helper()
	return a.mustEndTurn(t, a.master, a.get(t, a.master))
}

// passThrough passes turns and checks who is on turn after each.
func (a *armed) passThrough(t *testing.T, round int32, want ...string) {
	t.Helper()
	for _, label := range want {
		a.pass(t)
		if label == "Toren" {
			round++
		}
		a.wantOnTurn(t, "after a passed turn", round, label)
	}
}

// The issue's own check: one joins in round 2 and acts in that round; another rolls a low total after the turn of 5
// passed and acts in the next.
func TestLateJoinAHighRollActsThisRoundAndALowOneTheNext(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId(), Count: 2}}, npcRolls: []int{5, 1},
		players: map[string]int32{"Toren": 18},
		reveal:  []string{"Goblin 1", "Goblin 2"},
		at:      map[string][2]int32{"Toren": {3, 3}, "Goblin 1": {4, 3}, "Goblin 2": {4, 4}},
	})
	a.execSQL(t, `UPDATE combatants SET initiative = 27 WHERE id = $1`, a.id(t, "Toren"))
	a.passThrough(t, 1, "Goblin 1", "Goblin 2", "Toren")

	a.mustJoinLate(t, e, a.bri)
	a.execSQL(t, `UPDATE combatants SET initiative_bonus = 5 WHERE id = $1`, a.id(t, "Brisa"))
	e = a.lateRoll(t, a.bia, "Brisa", 20)
	if got := byLabel(t, e, "Brisa").GetInitiative(); got != 25 {
		t.Fatalf("Brisa's total = %d, want 25", got)
	}
	a.wantOnTurn(t, "after Brisa's roll", 2, "Toren")
	a.pass(t)
	a.wantOnTurn(t, "Brisa acts this round", 2, "Brisa")
	a.pass(t)
	a.pass(t)
	a.wantOnTurn(t, "the turn of 5 passed", 2, "Goblin 2")

	a.mustJoinLate(t, e, a.pens)
	a.lateRoll(t, a.ana, "Pensantus", 1) // 3, a place that already passed
	a.wantOnTurn(t, "after the low roll", 2, "Goblin 2")
	a.passThrough(t, 2, "Toren")
	a.pass(t)
	a.pass(t)
	a.wantOnTurn(t, "round 3, after Brisa", 3, "Goblin 1")
	a.pass(t)
	a.wantOnTurn(t, "Pensantus acts in the next round", 3, "Pensantus")
}

func TestLateJoinAnUnrolledCharacterIsNeverGivenATurnWhenTurnsPass(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	e = a.mustJoinLate(t, e, a.bri)
	brisa := byLabel(t, e, "Brisa")
	if brisa.Initiative != nil || e.GetCombatants()[len(e.GetCombatants())-1].GetLabel() != "Brisa" {
		t.Errorf("Brisa = %v, order %v; want no initiative and the last place", brisa, labels(e))
	}
	a.passThrough(t, 1, "Pensantus", "Goblin", "Toren", "Pensantus", "Goblin", "Toren")
	if got := byLabel(t, a.get(t, a.master), "Brisa"); got.GetTurnPartEnded() || got.Initiative != nil {
		t.Errorf("Brisa after three rounds = %v, want untouched", got)
	}
}

func TestLateJoinTheEndOfAJointTurnsPartsSkipsTheWaitingRow(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Toren": 18, "Pensantus": 18},
		reveal:  []string{"Goblin"},
		at:      map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Pensantus": {10, 3}},
	})
	both := group(a.get(t, a.master)) // equal totals stand in the order they were rolled
	if both != "Toren,Pensantus" && both != "Pensantus,Toren" {
		t.Fatalf("the group on turn = %q, want Toren and Pensantus", both)
	}
	a.mustJoinLate(t, e, a.bri)
	a.mustEndPart(t, a.master, a.get(t, a.master), "Toren")
	a.mustEndPart(t, a.master, a.get(t, a.master), "Pensantus")
	a.wantOnTurn(t, "after both parts", 1, "Goblin")
	a.pass(t)
	a.wantOnTurn(t, "round 2", 2, both)
}

// laughterHeld passes to the goblin, under a spell that asks a saving throw at the end of its turn, and ends its part:
// the turn is held for the window. It returns the window.
func (a *armed) laughterHeld(t *testing.T, e *playv1.Encounter) *playv1.ReactionWindow {
	t.Helper()
	a.mustAddEffect(t, e, "spell:hideous-laughter", []string{"Goblin"}, func(r *playv1.AddLastingEffectRequest) { r.CasterId = a.id(t, "Pensantus") })
	a.pass(t)
	a.pass(t)
	a.wantOnTurn(t, "the goblin's turn", 1, "Goblin")
	if _, err := a.endTurnRaw(t, a.master, e, false); err != nil {
		t.Fatalf("EndTurn(the goblin) error = %v", err)
	}
	w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil {
		t.Fatal("no saving throw window holds the turn")
	}
	return w
}

func (a *armed) skipSave(t *testing.T, e *playv1.Encounter, windowID string) {
	t.Helper()
	if _, err := a.rollEffectSave(t, a.master, e, windowID, func(r *playv1.RollEffectSaveRequest) {
		r.Roll = &playv1.RollEffectSaveRequest_Skip{Skip: true}
	}); err != nil {
		t.Fatalf("RollEffectSave(skip) error = %v", err)
	}
}

// Also the window of C16: the joining leaves it as it was, and it is still answered.
func TestLateJoinAHeldTurnIsReleasedPastTheWaitingRow(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	w := a.laughterHeld(t, e)
	a.mustJoinLate(t, e, a.bri)
	if got := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE); got.GetId() != w.GetId() {
		t.Fatalf("the window after the join = %v, want %v", got, w)
	}
	a.skipSave(t, e, w.GetId())
	a.wantOnTurn(t, "after the window", 2, "Toren")
}

func TestLateJoinTheHolderOfTheTurnLeavingOrFallingPassesPastTheWaitingRow(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateFight(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId(), Count: 2}}, npcRolls: []int{4, 1},
		players: map[string]int32{"Toren": 18, "Pensantus": 3},
		reveal:  []string{"Goblin 1", "Goblin 2"},
		at:      map[string][2]int32{"Toren": {3, 3}, "Goblin 1": {4, 3}, "Goblin 2": {4, 4}, "Pensantus": {10, 3}},
	})
	a.mustJoinLate(t, e, a.bri)
	a.passThrough(t, 1, "Pensantus", "Goblin 1", "Goblin 2")
	if _, err := a.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Goblin 2"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("RemoveCombatant() error = %v", err)
	}
	a.wantOnTurn(t, "the last one left", 2, "Toren")
	a.passThrough(t, 2, "Pensantus")
	if _, err := a.adjustHP(t, e, "Goblin 1", damageHP(50)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
	a.passThrough(t, 2, "Toren")
}
