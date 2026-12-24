package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// #1476: the limit of a grapple is asked again when the rider is applied, and a grapple by hand of the one already
// held keeps the attack's hold. These tests need the database (MEURPG_TEST_DATABASE_URL).

// applyOn is the master's Aplicar of the creature's rider that waits on the victim.
func (c *cx) applyOn(t *testing.T, victim string, rules ...playv1.MasterRule) error {
	t.Helper()
	for _, o := range ridersOfKind(c.get(t, c.master), playv1.HitRiderKind_HIT_RIDER_KIND_CREATURE) {
		if o.GetTargetId() != c.id(t, victim) {
			continue
		}
		_, err := c.master.combat.UseHitRider(t.Context(), connect.NewRequest(&playv1.UseHitRiderRequest{
			CampaignId: c.campaignID, EncounterId: c.e.GetId(), RiderId: o.GetId(),
			Choice: playv1.HitRiderChoice_HIT_RIDER_CHOICE_APPLY, IdempotencyKey: newKey(), ConfirmedRules: rules,
		}))
		return err
	}
	t.Fatalf("no creature rider waits on %s", victim)
	return nil
}

func TestIssue1476_AHoldMadeAfterTheRollIsWarnedAtApply(t *testing.T) {
	t.Parallel()
	c := newArmed(t).arena(t, arenaPlan{monster: couatlKey, at: map[string][2]int32{"Brisa": {6, 3}}})
	e := c.advance(t, c.hob)
	c.land(t, e, c.hitFor(t, c.master, e, c.hob, "basic:1", "Toren").GetId())
	second := c.mustAttack(t, c.master, e, c.hob, "basic:1", "Brisa", confirmingAttack(d20(19), []playv1.MasterRule{ruleActionUsed}))
	c.land(t, e, second.GetPendingDamage().GetId())
	c.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, c.id(t, "Brisa"))
	if err := c.applyOn(t, "Toren"); err != nil {
		t.Fatalf("apply on Toren error = %v", err)
	}
	wantMasterWarned(t, "the second Aplicar", c.applyOn(t, "Brisa"),
		&playv1.MasterRuleBreak{Rule: ruleGripSize, TargetId: c.id(t, "Brisa"), MaxSize: "Medium"},
		&playv1.MasterRuleBreak{Rule: ruleGripFull, TargetId: c.id(t, "Brisa"), HeldIds: []string{c.id(t, "Toren")}})
	c.wantGrip(t, "the warning", "Brisa", false, false)
	if err := c.applyOn(t, "Brisa", ruleGripSize, ruleGripFull); err != nil {
		t.Fatalf("confirmed apply error = %v", err)
	}
	c.wantGrip(t, "the confirmed apply", "Brisa", true, true)
}

func TestIssue1476_AGrappleByHandOfTheOneHeldKeepsTheAttacksHold(t *testing.T) {
	t.Parallel()
	c := newArmed(t).arena(t, arenaPlan{monster: constrictorKey, at: map[string][2]int32{"Brisa": {6, 3}}})
	c.riderGrapple(t, "basic:1", "Toren")
	c.advance(t, "Brisa")
	c.grappleByDC(t, c.hob, "Toren", 15)
	c.wantGrip(t, "the grapple by hand", "Toren", true, true)
	c.advance(t, "Brisa")
	e := c.advance(t, c.hob)
	_, err := c.attack(t, c.master, e, c.hob, "basic:1", "Brisa", d20(19))
	wantMasterWarned(t, "Constrict on another", err, &playv1.MasterRuleBreak{Rule: ruleGripFull, TargetId: c.id(t, "Brisa"), HeldIds: []string{c.id(t, "Toren")}})
}
