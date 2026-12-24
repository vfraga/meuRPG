package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// #1476: the grapple of a hit restrains where the text says so, keeps to its size and holds as many as it says. These
// tests need the database (MEURPG_TEST_DATABASE_URL).

const (
	couatlKey         = "monster:couatl" // Constrict: Medium or smaller, restrains, one creature
	condRestrainedKey = "condition:restrained"
	ruleGripSize      = playv1.MasterRule_MASTER_RULE_ATTACK_GRAPPLE_SIZE
	ruleGripFull      = playv1.MasterRule_MASTER_RULE_ATTACK_ALREADY_HOLDS
)

// wantGrip checks that the victim is grappled and restrained, or not.
func (c *cx) wantGrip(t *testing.T, when, victim string, grappled, restrained bool) {
	t.Helper()
	g, r := c.hasCondition(t, victim, condGrappled), c.hasCondition(t, victim, condRestrainedKey)
	if g != grappled || r != restrained {
		t.Fatalf("after %s %s grappled = %v, restrained = %v, want %v, %v", when, victim, g, r, grappled, restrained)
	}
}

func (c *cx) letGo(t *testing.T, victim string) {
	t.Helper()
	if _, err := c.releaseWith(t, c.master, func(r *playv1.ReleaseGrappleRequest) { r.GrappledId = c.id(t, victim) }); err != nil {
		t.Fatalf("ReleaseGrapple() error = %v", err)
	}
}

func TestIssue1476_ARestrainingHoldEndsWithEveryEndOfIt(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(t *testing.T, c *cx){
		"a release": func(t *testing.T, c *cx) {
			t.Helper()
			c.letGo(t, "Toren")
		},
		"the grappled taken off by hand": func(t *testing.T, c *cx) {
			t.Helper()
			c.setConditions(t, c.refresh(t), "Toren", condRestrainedKey)
		},
		"the grappler removed": func(t *testing.T, c *cx) {
			t.Helper()
			e := c.refresh(t)
			if _, err := c.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
				CampaignId: c.campaignID, EncounterId: e.GetId(), CombatantId: c.id(t, c.hob), IdempotencyKey: newKey(),
			})); err != nil {
				t.Fatalf("RemoveCombatant() error = %v", err)
			}
		},
		"the grappler incapacitated": func(t *testing.T, c *cx) {
			t.Helper()
			c.setConditions(t, c.refresh(t), c.hob, "condition:incapacitated")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := constricted(t)
			c.wantGrip(t, "the hit", "Toren", true, true)
			end(t, c)
			c.wantGrip(t, name, "Toren", false, false)
		})
	}
}

func TestIssue1476_ARestraintFromBeforeStaysWhenTheHoldEnds(t *testing.T) {
	t.Parallel()
	c := newArmed(t).arena(t, arenaPlan{monster: constrictorKey})
	e := c.riderHit(t, c.hob, "basic:1", "Toren")
	c.setConditions(t, c.refresh(t), "Toren", condRestrainedKey) // after the hit: a restrained target takes two d20
	c.applyRider(t, e)
	c.wantGrip(t, "the hit", "Toren", true, true)
	c.letGo(t, "Toren")
	c.wantGrip(t, "the release", "Toren", false, true)
}

func TestIssue1476_ASecondCreatureIsWarnedBeforeTheAttackRoll(t *testing.T) {
	t.Parallel()
	c := newArmed(t).arena(t, arenaPlan{monster: constrictorKey, at: map[string][2]int32{"Brisa": {6, 3}}})
	c.riderGrapple(t, "basic:1", "Toren")
	c.advance(t, c.hob)
	c.advance(t, "Brisa")
	e := c.advance(t, c.hob)
	toren, brisa := c.id(t, "Toren"), c.id(t, "Brisa")
	for _, at := range c.mustOptions(t, c.master, e, c.hob).GetAttackTargets() {
		want := 0
		if at.GetAttackKey() == "basic:1" {
			want = 1
		}
		if len(at.GetHeldIds()) != want {
			t.Errorf("%s held_ids = %v, want %d", at.GetAttackKey(), at.GetHeldIds(), want)
		}
	}
	_, err := c.attack(t, c.master, e, c.hob, "basic:1", "Brisa", d20(19))
	wantMasterWarned(t, "a second Constrict", err, &playv1.MasterRuleBreak{Rule: ruleGripFull, TargetId: brisa, HeldIds: []string{toren}})
	if _, err := c.attack(t, c.master, e, c.hob, "basic:1", "Brisa", confirmingAttack(d20(19), []playv1.MasterRule{ruleGripFull})); err != nil {
		t.Fatalf("confirmed attack error = %v", err)
	}
}

func TestIssue1476_ATargetTooBigIsWarnedAtApply(t *testing.T) {
	t.Parallel()
	c := newArmed(t).arena(t, arenaPlan{monster: couatlKey})
	e := c.riderHit(t, c.hob, "basic:1", "Toren")
	if _, err := c.h.pool.Exec(t.Context(), `UPDATE combatants SET size = 'large' WHERE id = $1`, c.id(t, "Toren")); err != nil {
		t.Fatalf("make Toren Large: %v", err)
	}
	offers := ridersOfKind(c.get(t, c.master), playv1.HitRiderKind_HIT_RIDER_KIND_CREATURE)
	if len(offers) != 1 {
		t.Fatalf("creature offers = %v", offers)
	}
	apply := func(rules ...playv1.MasterRule) error {
		_, err := c.master.combat.UseHitRider(t.Context(), connect.NewRequest(&playv1.UseHitRiderRequest{
			CampaignId: c.campaignID, EncounterId: e.GetId(), RiderId: offers[0].GetId(),
			Choice: playv1.HitRiderChoice_HIT_RIDER_CHOICE_APPLY, IdempotencyKey: newKey(), ConfirmedRules: rules,
		}))
		return err
	}
	wantMasterWarned(t, "apply on a Large creature", apply(), &playv1.MasterRuleBreak{Rule: ruleGripSize, TargetId: c.id(t, "Toren"), MaxSize: "Medium"})
	c.wantGrip(t, "the warning", "Toren", false, false)
	if err := apply(ruleGripSize); err != nil {
		t.Fatalf("confirmed apply error = %v", err)
	}
	c.wantGrip(t, "the confirmed apply", "Toren", true, true)
}
