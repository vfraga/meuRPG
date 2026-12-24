package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The master's undo of what the creature did: the first thing gives the bonus action back, a later one leaves it spent.

func TestCannonCommandUndoOfTheFirstThingAndOfTheSecond(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		setup       func(t *testing.T, c *ordered)
		act, second func(t *testing.T, c *ordered)
	}{
		"the walk": {
			act: func(t *testing.T, c *ordered) {
				t.Helper()
				c.mustWalk(t, 11, 5)
			},
			second: func(t *testing.T, c *ordered) {
				t.Helper()
				c.mustWalk(t, 11, 6)
			},
		},
		"standing up": {
			setup: func(t *testing.T, c *ordered) {
				t.Helper()
				c.setConditions(t, c.e, "Canhão", cmdProne)
			},
			act: func(t *testing.T, c *ordered) {
				t.Helper()
				c.mustStand(t)
			},
			second: func(t *testing.T, c *ordered) {
				t.Helper()
				c.mustUseText(t)
			},
		},
		"the attack": {
			act: func(t *testing.T, c *ordered) {
				t.Helper()
				c.mustShoot(t)
			},
			second: func(t *testing.T, c *ordered) {
				t.Helper()
				c.mustShoot(t)
			},
		},
		"the action of text": {
			act: func(t *testing.T, c *ordered) {
				t.Helper()
				c.mustUseText(t)
			},
			second: func(t *testing.T, c *ordered) {
				t.Helper()
				c.mustWalk(t, 11, 5)
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Helper()
			t.Parallel()
			c := newOrdered(t, false)
			if tc.setup != nil {
				tc.setup(t, c)
			}
			watch := newUndoWatch(t, c.armed)
			watch.run(t, name+" first", nil, func() { tc.act(t, c) })
			c.wantCommand(t, "after the undo of the first", false, false)

			// The second thing is done after a first that stays: a walk first, or the text action for the attack's case.
			first := func() { c.mustWalk(t, 11, 4) }
			if name == "the walk" {
				first = func() { c.mustUseText(t) }
			}
			first()
			c.wantCommand(t, "after the first", true, true)
			watch.run(t, name+" second", nil, func() { tc.second(t, c) })
			c.wantCommand(t, "after the undo of the second", true, true)
		})
	}
}

// The attack that hits, its damage rolled and applied, undone one by one, leaves nothing spent.
func TestCannonCommandUndoOfAHitWithItsDamage(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	watch := newUndoWatch(t, c.armed)
	mark := c.log(t, c.master, c.get(t, c.master)).GetUndoableEventId()
	before := watch.picture(t)

	res := c.mustShoot(t)
	if res.GetPendingDamage() == nil {
		t.Fatalf("no damage from the hit: %v", res)
	}
	c.h.roller.queue(4)
	dmg := c.mustDamage(t, c.ana, c.get(t, c.master), res.GetPendingDamage().GetId(), inAppDamage).GetPendingDamage()
	if dmg.GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED {
		if _, err := c.settle(t, c.master, c.get(t, c.master), dmg.GetId(), true); err != nil {
			t.Fatalf("apply the damage: %v", err)
		}
	}
	c.wantCommand(t, "after the hit", true, true)
	for range 6 {
		if c.log(t, c.master, c.get(t, c.master)).GetUndoableEventId() == mark {
			break
		}
		c.undoLast(t, c.get(t, c.master))
	}
	c.wantCommand(t, "after the undos", false, false)
	if got := difference(before, watch.picture(t)); len(got) != 0 {
		t.Errorf("after the undos the combat differs from before the attack:\n%v", got)
	}
}

func (c *ordered) mustWalk(t *testing.T, col, row int32) {
	t.Helper()
	if err := c.walk(t, c.ana, col, row); err != nil {
		t.Fatalf("walk: %v", err)
	}
}

func (c *ordered) mustStand(t *testing.T) {
	t.Helper()
	if err := c.standCannon(t, c.ana); err != nil {
		t.Fatalf("stand up: %v", err)
	}
}

func (c *ordered) mustUseText(t *testing.T) {
	t.Helper()
	if _, err := c.useText(t, c.ana); err != nil {
		t.Fatalf("use the action of text: %v", err)
	}
}

func (c *ordered) mustShoot(t *testing.T) *playv1.RollAttackResponse {
	t.Helper()
	res, err := c.shoot(t, c.ana, c.shotKey(t))
	if err != nil {
		t.Fatalf("shoot: %v", err)
	}
	return res
}
