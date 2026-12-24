package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// #1476: the other ends of a restraining hold, who is immune to what, and what a player reads and may send. These tests
// need the database (MEURPG_TEST_DATABASE_URL).

func TestIssue1476_TheOtherEndsOfARestrainingHold(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		end                  func(t *testing.T, c *cx)
		grappled, restrained bool
	}{
		"an effect that restrains ends while held": {addAndEndAWeb, true, true},
		"an escape won":    {escapeTheHold, false, false},
		"out of reach":     {pullTorenAway, false, false},
		"a player down":    {downToren, false, false},
		"another takes it": {goblinTakesToren, true, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			c := a.arena(t, arenaPlan{monster: constrictorKey, at: map[string][2]int32{"Goblin": {3, 4}}})
			c.riderGrapple(t, "basic:1", "Toren")
			tc.end(t, c)
			c.wantGrip(t, name, "Toren", tc.grappled, tc.restrained)
		})
	}
}

func addAndEndAWeb(t *testing.T, c *cx) {
	t.Helper()
	e := c.refresh(t)
	c.mustAddEffect(t, e, "spell:web", []string{"Toren"}, c.rounds(t, 9, "Pensantus"))
	if err := c.coreEndEffect(t, e, "Toren", "spell:web", playv1.EffectEndScope_EFFECT_END_SCOPE_THIS); err != nil {
		t.Fatalf("EndLastingEffect() error = %v", err)
	}
}

func escapeTheHold(t *testing.T, c *cx) {
	t.Helper()
	c.advance(t, "Toren")
	c.h.roller.queue(19)
	c.mustStart(t, c.caio, func(r *playv1.StartContestRequest) {
		r.InitiatorId, r.Purpose, r.Skill = c.id(t, "Toren"), playv1.ContestPurpose_CONTEST_PURPOSE_ESCAPE, playv1.ContestSkill_CONTEST_SKILL_ATHLETICS
	})
}

func pullTorenAway(t *testing.T, c *cx) {
	t.Helper()
	c.put(t, "Toren", 1, 3) // 15 ft from the snake
}

func downToren(t *testing.T, c *cx) {
	t.Helper()
	c.correct(t, c.toren, hpIs(0))
	c.setConditions(t, c.refresh(t), "Goblin", condProne) // any write of the combat prunes the holds
}

func goblinTakesToren(t *testing.T, c *cx) {
	t.Helper()
	c.grappleByDC(t, "Goblin", "Toren", 10)
}

// immuneToren is the fight where Toren has a feat of the table that makes him immune to the condition.
func immuneToren(t *testing.T, condition string) *cx {
	t.Helper()
	a := newArmed(t)
	a.giveFeat(t, a.toren, a.rerollFeat(t, &rulesv1.TableEffect{Type: "condition_immunity", Conditions: []string{condition}}))
	return a.arena(t, arenaPlan{monster: constrictorKey})
}

func TestIssue1476_AnImmuneTargetIsNeitherGrappledNorRestrainedByWhatItIsImmuneTo(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		immunity string
		grappled bool
	}{"immune to Grappled": {condGrappled, false}, "immune to Restrained": {condRestrained, true}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := immuneToren(t, tc.immunity)
			c.riderGrapple(t, "basic:1", "Toren")
			c.wantGrip(t, "the hit", "Toren", tc.grappled, false)
		})
	}
}

func TestIssue1476_AMasterWhoConfirmedAtTheRollIsNotAskedAtApply(t *testing.T) {
	t.Parallel()
	c := newArmed(t).arena(t, arenaPlan{monster: constrictorKey, at: map[string][2]int32{"Brisa": {6, 3}}})
	c.riderGrapple(t, "basic:1", "Toren")
	c.advance(t, "Brisa")
	e := c.advance(t, c.hob)
	hit := c.mustAttack(t, c.master, e, c.hob, "basic:1", "Brisa", confirmingAttack(d20(19), []playv1.MasterRule{ruleGripFull}))
	c.land(t, e, hit.GetPendingDamage().GetId())
	if err := c.applyOn(t, "Brisa"); err != nil {
		t.Fatalf("apply after a roll confirmed past the limit: %v", err)
	}
}

// A player's creature that holds as many as it takes: the player is refused with nobody named, and may not go past a
// rule at "Aplicar".
func TestIssue1476_APlayerIsRefusedWithNobodyNamedAndGoesPastNothing(t *testing.T) {
	t.Parallel()
	const snake = "Laço"
	const key = constrictorKey + "#constrict"
	a := newArmed(t)
	a.give(t, a.toren, constrictorKey, snake)
	c := a.arenaWithOwn(t, snake, arenaPlan{at: map[string][2]int32{snake: {5, 3}, "Goblin": {7, 4}}})
	c.riderGrappleBy(t, snake, key, c.hob)
	c.advance(t, "Toren")
	e := c.advance(t, snake)
	_, err := c.attack(t, c.caio, e, snake, key, "Goblin", d20(19))
	if got := wantBlockedBy(t, "a player's second Constrict", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ATTACK_ALREADY_HOLDS); len(got.GetCombatantIds()) != 0 {
		t.Errorf("the refusal names %v, want nobody", got.GetCombatantIds())
	}
	_, err = c.caio.combat.UseHitRider(t.Context(), connect.NewRequest(&playv1.UseHitRiderRequest{
		CampaignId: c.campaignID, EncounterId: e.GetId(), RiderId: newKey(), Choice: playv1.HitRiderChoice_HIT_RIDER_CHOICE_APPLY,
		IdempotencyKey: newKey(), ConfirmedRules: []playv1.MasterRule{ruleGripFull},
	}))
	wantCode(t, "a player's UseHitRider with confirmed_rules", err, connect.CodePermissionDenied)
}
