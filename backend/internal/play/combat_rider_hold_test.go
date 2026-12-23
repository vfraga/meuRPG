package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A grapple a creature's hit gives is a grapple like any other (SRD 5.1, Conditions, Grappled, and the
// monsters' "escape DC"): somebody holds the target, the target escapes with an action against the DC, the
// hold ends when the grappler is incapacitated, and the master may let go. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

const constrictorKey = "monster:constrictor-snake" // Constrict is its second attack, escape DC 14

// riderGrapple is riderGrappleBy of the arena's monster.
func (c *cx) riderGrapple(t *testing.T, attackKey, victim string) {
	t.Helper()
	c.riderGrappleBy(t, c.hob, attackKey, victim)
}

// riderGrappleBy has the creature hit the victim with its attack on its turn, the damage land and the master
// apply the rider.
func (c *cx) riderGrappleBy(t *testing.T, attacker, attackKey, victim string) {
	t.Helper()
	c.applyRider(t, c.riderHit(t, attacker, attackKey, victim))
}

// riderHit has the creature hit the victim with its attack on its turn and the damage land.
func (c *cx) riderHit(t *testing.T, attacker, attackKey, victim string) *playv1.Encounter {
	t.Helper()
	e := c.advance(t, attacker)
	c.land(t, e, c.hitFor(t, c.master, e, attacker, attackKey, victim).GetId())
	return e
}

// applyRider has the master apply the one creature's rider that waits.
func (c *cx) applyRider(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	offers := ridersOfKind(c.get(t, c.master), playv1.HitRiderKind_HIT_RIDER_KIND_CREATURE)
	if len(offers) != 1 {
		t.Fatalf("creature offers = %v, want the grapple's", offers)
	}
	if _, err := c.useRider(t, c.master, e, offers[0].GetId(), playv1.HitRiderChoice_HIT_RIDER_CHOICE_APPLY); err != nil {
		t.Fatalf("UseHitRider(apply) error = %v", err)
	}
}

// constricted is the arena where the constrictor snake holds Toren by its hit.
func constricted(t *testing.T) *cx {
	t.Helper()
	a := newArmed(t)
	c := a.arena(t, arenaPlan{monster: constrictorKey})
	c.riderGrapple(t, "basic:1", "Toren")
	return c
}

// athletics is Toren's Athletics modifier in the escape, as his turn's options say.
func (c *cx) athletics(t *testing.T) int {
	t.Helper()
	for _, o := range c.mustOptions(t, c.caio, c.refresh(t), "Toren").GetContestState().GetEscapeOptions() {
		if o.GetSkill() == playv1.ContestSkill_CONTEST_SKILL_ATHLETICS {
			return int(o.GetModifier())
		}
	}
	t.Fatal("Toren has no Athletics escape option")
	return 0
}

// The escape is an Athletics check against the snake's DC 14: 15 frees, 13 does not.
func TestRiderHold_TheTargetEscapesAgainstTheAttacksDC(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		total int
		freed bool
	}{"a total of 15": {15, true}, "a total of 13": {13, false}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := constricted(t)
			c.wantHold(t, "Toren", c.hob, 14)
			c.advance(t, "Toren")
			c.h.roller.queue(tc.total - c.athletics(t))
			c.mustStart(t, c.caio, func(r *playv1.StartContestRequest) {
				r.InitiatorId, r.Purpose, r.Skill = c.id(t, "Toren"), playv1.ContestPurpose_CONTEST_PURPOSE_ESCAPE, playv1.ContestSkill_CONTEST_SKILL_ATHLETICS
			})
			if tc.freed {
				c.wantFree(t, "Toren")
				return
			}
			c.wantHold(t, "Toren", c.hob, 14)
		})
	}
}

// The master reads the escape DC of the hold; the held character's player does not.
func TestRiderHold_OnlyTheMasterReadsTheDC(t *testing.T) {
	t.Parallel()
	c := constricted(t)
	c.wantHold(t, "Toren", c.hob, 14)
	mine := c.state(t, c.caio).GetGrapples()
	if len(mine) != 1 || mine[0].GetGrappledId() != c.id(t, "Toren") || mine[0].GetEscapeDc() != 0 {
		t.Errorf("Toren's player reads %v, want his grapple with no escape DC", mine)
	}
}

// An incapacitated grappler lets go, and so does the master's release.
func TestRiderHold_EndsWithAnIncapacitatedGrapplerOrARelease(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(t *testing.T, c *cx){
		"the grappler is incapacitated": func(t *testing.T, c *cx) {
			t.Helper()
			c.setConditions(t, c.e, c.hob, "condition:incapacitated")
		},
		"the master releases": func(t *testing.T, c *cx) {
			t.Helper()
			if _, err := c.releaseWith(t, c.master, func(r *playv1.ReleaseGrappleRequest) { r.GrappledId = c.id(t, "Toren") }); err != nil {
				t.Fatalf("ReleaseGrapple() error = %v", err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := constricted(t)
			c.wantHold(t, "Toren", c.hob, 14)
			end(t, c)
			c.wantFree(t, "Toren")
		})
	}
}

// A creature immune to being grappled (SRD 5.1, the specter) gets neither the condition nor a hold: here from
// the constrictor snake of a character.
func TestRiderHold_NoneOnAnImmuneTarget(t *testing.T) {
	t.Parallel()
	const snake = "Laço"
	a := newArmed(t)
	a.give(t, a.toren, constrictorKey, snake)
	c := a.arenaWithOwn(t, snake, arenaPlan{monster: "monster:specter", at: map[string][2]int32{snake: {5, 3}}})
	c.riderGrappleBy(t, snake, constrictorKey+"#constrict", c.hob)
	c.wantFree(t, c.hob)
}

// The octopus' tentacles hold at their own 15 ft.
func TestRiderHold_LastsAtTheAttacksReach(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	c := a.arena(t, arenaPlan{monster: octopusKey, at: map[string][2]int32{"Hobgoblin": {6, 3}}})
	c.riderGrapple(t, "basic:0", "Toren")
	c.wantHold(t, "Toren", c.hob, 16)
}

// A second creature's grapple takes the hold over: one hold, the second grappler's.
func TestRiderHold_ASecondGrapplersHitTakesTheHold(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	c := a.arena(t, arenaPlan{monster: constrictorKey, at: map[string][2]int32{"Goblin": {3, 4}}})
	c.grappleByDC(t, "Goblin", "Toren", 10)
	c.wantHold(t, "Toren", "Goblin", 10)
	c.riderGrapple(t, "basic:1", "Toren")
	c.wantHold(t, "Toren", c.hob, 14)
}

// A grappler that can hold nobody when the master applies its rider takes no hold over: the first grappler's stays.
func TestRiderHold_AGrapplerThatCannotHoldTakesNoHoldOver(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	c := a.arena(t, arenaPlan{monster: constrictorKey, at: map[string][2]int32{"Goblin": {3, 4}}})
	c.grappleByDC(t, "Goblin", "Toren", 10)
	e := c.riderHit(t, c.hob, "basic:1", "Toren")
	c.setConditions(t, e, c.hob, "condition:incapacitated")
	c.applyRider(t, e)
	c.wantHold(t, "Toren", "Goblin", 10)
}

// A target immune to being grappled that the master marked Grappled by hand gets no hold from a rider.
func TestRiderHold_NoneOnAnImmuneTargetMarkedByHand(t *testing.T) {
	t.Parallel()
	const snake = "Laço"
	a := newArmed(t)
	a.give(t, a.toren, constrictorKey, snake)
	c := a.arenaWithOwn(t, snake, arenaPlan{monster: "monster:specter", at: map[string][2]int32{snake: {5, 3}}})
	e := c.riderHit(t, snake, constrictorKey+"#constrict", c.hob)
	c.setConditions(t, e, c.hob, "condition:grappled")
	c.applyRider(t, e)
	if holds := c.state(t, c.master).GetGrapples(); len(holds) != 0 {
		t.Errorf("holds = %v, want none", holds)
	}
}
