package play

import (
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// "Pedir ao mestre" is accepted whenever the attack itself would be, and refused with its reason (#874, #963): the
// attack of a commanded creature and the one a warlock gives up to the chain's familiar. It spends nothing.
// These tests need the database (MEURPG_TEST_DATABASE_URL).

// askFor is a request for advantage on the attack of attacker on the goblin, as u.
func (a *armed) askFor(t *testing.T, u *user, e *playv1.Encounter, attacker, key string) (*playv1.RequestRollModeResponse, error) {
	t.Helper()
	return a.rmRequestRaw(t, u, e, func(r *playv1.RequestRollModeRequest) {
		r.AttackerId, r.AttackKey = a.id(t, attacker), key
	})
}

// wantSameReason fails unless the attack and the request were refused with the same reason, the one wanted.
func wantSameReason(t *testing.T, attack, ask error, want playv1.EncounterBlockedReason) {
	t.Helper()
	byAttack := wantBlockedBy(t, "RollAttack", attack, want)
	byAsk := wantBlockedBy(t, "RequestRollMode", ask, want)
	if !proto.Equal(byAttack, byAsk) {
		t.Errorf("RequestRollMode refused with %v, RollAttack with %v", byAsk, byAttack)
	}
}

// wantNoRequest fails unless the master's queue is empty.
func (a *armed) wantNoRequest(t *testing.T, when string, e *playv1.Encounter) {
	t.Helper()
	if got := a.get(t, a.master).GetRollModeRequests(); len(got) != 0 {
		t.Errorf("%s: requests of the combat %s = %v, want none", when, e.GetId(), got)
	}
}

// spendFirstAttack makes the cannon's first attack of the two of its action and settles its damage.
func (c *ordered) spendFirstAttack(t *testing.T) {
	t.Helper()
	first := c.mustShoot(t)
	c.h.roller.queue(2)
	dmg := c.mustDamage(t, c.ana, c.get(t, c.master), first.GetPendingDamage().GetId(), inAppDamage).GetPendingDamage()
	if dmg.GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED {
		if _, err := c.settle(t, c.master, c.get(t, c.master), dmg.GetId(), true); err != nil {
			t.Fatalf("apply the damage: %v", err)
		}
	}
}

func TestRollModeMomentOfACommandedCreature(t *testing.T) {
	t.Parallel()
	for name, before := range map[string]func(t *testing.T, c *ordered){
		"nothing done yet": func(*testing.T, *ordered) {},
		"after a walk": func(t *testing.T, c *ordered) {
			t.Helper()
			if err := c.walk(t, c.ana, 11, 4); err != nil {
				t.Fatalf("walk: %v", err)
			}
		},
		"with the second attack left": func(t *testing.T, c *ordered) {
			t.Helper()
			c.spendFirstAttack(t)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newOrdered(t, false)
			key := c.shotKey(t)
			before(t, c)
			was := c.stored(t)
			id := c.askedWithNothingStored(t, key, was)
			c.wantCannonAdvantage(t, key, id)
		})
	}
}

// askedWithNothingStored asks a better mode on the cannon's attack, wants nothing stored since was, and answers the request's ID.
func (c *ordered) askedWithNothingStored(t *testing.T, key string, was stored) string {
	t.Helper()
	res, err := c.askFor(t, c.ana, c.e, "Canhão", key)
	if err != nil {
		t.Fatalf("RequestRollMode() error = %v", err)
	}
	if got := c.stored(t); got != was {
		t.Errorf("stored after the request = %+v, want %+v", got, was)
	}
	return res.GetRequest().GetId()
}

// wantCannonAdvantage has the master answer the request with advantage and wants the cannon's attack with it to roll so.
func (c *ordered) wantCannonAdvantage(t *testing.T, key, id string) {
	t.Helper()
	if err := c.answerMode(t, c.master, c.e, id, playv1.RollMode_ROLL_MODE_ADVANTAGE); err != nil {
		t.Fatalf("AnswerRollModeRequest() error = %v", err)
	}
	c.h.roller.queue(12)
	shot, err := c.shoot(t, c.ana, key, func(r *playv1.RollAttackRequest) { r.RollModeRequestId = id })
	if err != nil {
		t.Fatalf("the attack with the request error = %v", err)
	}
	if shot.GetRoll().GetMode() != playv1.RollMode_ROLL_MODE_ADVANTAGE {
		t.Errorf("mode of the attack = %v, want advantage", shot.GetRoll().GetMode())
	}
}

// wantCreatureRefusal compares the attack and the request of the cannon by its owner, and that nothing was spent.
func (c *ordered) wantCreatureRefusal(t *testing.T, key string, want playv1.EncounterBlockedReason) {
	t.Helper()
	was := c.stored(t)
	_, attack := c.shoot(t, c.ana, key)
	_, ask := c.askFor(t, c.ana, c.e, "Canhão", key)
	wantSameReason(t, attack, ask, want)
	if got := c.stored(t); got != was {
		t.Errorf("stored after the refusals = %+v, want %+v", got, was)
	}
	c.wantNoRequest(t, "after the refusals", c.e)
}

func TestRollModeMomentRefusesAsTheCreaturesAttack(t *testing.T) {
	t.Parallel()
	for name, tc := range refusalCases() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newOrdered(t, false)
			key := c.shotKey(t)
			tc.setup(t, c)
			c.wantCreatureRefusal(t, key, tc.reason)
		})
	}
}

func TestRollModeMomentRefusesMoreOfTheCreaturesAttack(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		setup  func(t *testing.T, c *ordered)
		reason playv1.EncounterBlockedReason
	}{
		"the target defeated": {reason: blockedTargetDefeated, setup: func(t *testing.T, c *ordered) {
			t.Helper()
			c.execSQL(t, `UPDATE combatants SET defeated = TRUE WHERE id = $1`, c.id(t, "Goblin"))
		}},
		"the creature may not attack": {reason: playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_CREATURE_CANNOT_ATTACK, setup: func(t *testing.T, c *ordered) {
			t.Helper()
			c.execSQL(t, `UPDATE combatants SET summon_attack = 'none' WHERE id = $1`, c.id(t, "Canhão"))
		}},
		"off the owner's turn": {reason: blockedNotTurn, setup: func(t *testing.T, c *ordered) {
			t.Helper()
			c.turnOf(t, "Sálvia")
		}},
		"after its action of text": {reason: blockedAction, setup: func(t *testing.T, c *ordered) {
			t.Helper()
			if _, err := c.useText(t, c.ana); err != nil {
				t.Fatalf("UseCreatureAction: %v", err)
			}
		}},
		"after both attacks": {reason: playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ATTACKS_USED, setup: func(t *testing.T, c *ordered) {
			t.Helper()
			c.spendFirstAttack(t)
			c.spendFirstAttack(t)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newOrdered(t, false)
			key := c.shotKey(t)
			tc.setup(t, c)
			c.wantCreatureRefusal(t, key, tc.reason)
		})
	}
}

func TestRollModeMomentOfTheChainFamiliar(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		setup chainSetup
		// first says the warlock makes one of her two attacks before.
		first bool
		was   spent
	}{
		"the action free":     {setup: loneWarlock()},
		"with an attack left": {setup: twoAttackWarlock(), first: true, was: spent{action: true, attacks: 1, logged: 1}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newChainTable(t, tc.setup)
			if tc.first {
				c.mustWarlockAttack(t)
			}
			id := c.askedWithNothingSpent(t, tc.was)
			c.wantAskedAdvantage(t, id)
		})
	}
}

// mustWarlockAttack makes one of the warlock's attacks.
func (c *chainTable) mustWarlockAttack(t *testing.T) {
	t.Helper()
	if _, err := c.warlockAttacks(t); err != nil {
		t.Fatalf("the warlock's attack error = %v", err)
	}
}

// askedWithNothingSpent asks a better mode on the familiar's attack, wants was as what is spent, and answers the request's ID.
func (c *chainTable) askedWithNothingSpent(t *testing.T, was spent) string {
	t.Helper()
	res, err := c.askFor(t, c.bia, c.e, "Fagulha", c.key)
	if err != nil {
		t.Fatalf("RequestRollMode() error = %v", err)
	}
	c.wantSpent(t, "after the request", was)
	return res.GetRequest().GetId()
}

// wantAskedAdvantage has the master answer the request with advantage and wants the familiar's attack with it to roll so.
func (c *chainTable) wantAskedAdvantage(t *testing.T, id string) {
	t.Helper()
	if err := c.answerMode(t, c.master, c.e, id, playv1.RollMode_ROLL_MODE_ADVANTAGE); err != nil {
		t.Fatalf("AnswerRollModeRequest() error = %v", err)
	}
	shot, err := c.attackAs(t, c.bia, c.e, "Fagulha", c.key, "Goblin", func(r *playv1.RollAttackRequest) {
		r.RollModeRequestId, r.D20Faces = id, []int32{15, 3}
	}, true)
	if err != nil {
		t.Fatalf("the familiar's attack with the request error = %v", err)
	}
	if shot.GetRoll().GetMode() != playv1.RollMode_ROLL_MODE_ADVANTAGE {
		t.Errorf("mode of the attack = %v, want advantage", shot.GetRoll().GetMode())
	}
}

func TestRollModeMomentRefusesAsTheFamiliarsAttack(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		setup  func(t *testing.T, c *chainTable)
		reason playv1.EncounterBlockedReason
	}{
		"the target defeated": {reason: blockedTargetDefeated, setup: func(t *testing.T, c *chainTable) {
			t.Helper()
			c.execSQL(t, `UPDATE combatants SET defeated = TRUE WHERE id = $1`, c.id(t, "Goblin"))
		}},
		"off the warlock's turn": {reason: playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FAMILIAR_NOT_OWNER_TURN, setup: func(t *testing.T, c *chainTable) {
			t.Helper()
			c.e = c.passTo(t, c.e, "Toren")
		}},
		"the action went elsewhere": {reason: playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FAMILIAR_NO_ATTACK_LEFT, setup: func(t *testing.T, c *chainTable) {
			t.Helper()
			if _, err := c.action(t, c.bia, c.e, "Brisa", "standard:dash"); err != nil {
				t.Fatalf("Dash error = %v", err)
			}
		}},
		"no attack left": {reason: playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FAMILIAR_NO_ATTACK_LEFT, setup: func(t *testing.T, c *chainTable) {
			t.Helper()
			if _, err := c.warlockAttacks(t); err != nil {
				t.Fatalf("the warlock's attack error = %v", err)
			}
		}},
		"the reaction used": {reason: playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_USED, setup: func(t *testing.T, c *chainTable) {
			t.Helper()
			c.mustFamiliar(t, 1)
		}},
		"no reactions": {reason: playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_USED, setup: func(t *testing.T, c *chainTable) {
			t.Helper()
			c.execSQL(t, `UPDATE combatants SET effect_no_reaction = TRUE WHERE id = $1`, c.id(t, "Fagulha"))
		}},
		"the warlock down": {reason: playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FAMILIAR_NO_ATTACK_LEFT, setup: func(t *testing.T, c *chainTable) {
			t.Helper()
			c.correct(t, c.bri, func(r *playv1.AdjustCharacterVitalsRequest) { r.HitPointsCurrent = new(int32(0)) })
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newChainTable(t, loneWarlock())
			tc.setup(t, c)
			was := c.spentNow(t)
			_, attack := c.familiar(t, c.bia, 15)
			_, ask := c.askFor(t, c.bia, c.e, "Fagulha", c.key)
			wantSameReason(t, attack, ask, tc.reason)
			c.wantSpent(t, "after the refusals", was)
			c.wantNoRequest(t, "after the refusals", c.e)
		})
	}
}

// The master sets the mode on the roll: the request stays a player's alone, for these two as for any other.
func TestRollModeMomentIsNotTheMasters(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, loneWarlock())
	_, err := c.askFor(t, c.master, c.e, "Fagulha", c.key)
	wantCode(t, "the master's request", err, connect.CodePermissionDenied)
}

// A request lives for the turn it was made in: the familiar's ends with its warlock's part.
func TestRollModeMomentRequestEndsWithTheTurnItWasMadeIn(t *testing.T) {
	t.Parallel()
	t.Run("the familiar's", func(t *testing.T) {
		t.Parallel()
		c := newChainTable(t, loneWarlock())
		if _, err := c.askFor(t, c.bia, c.e, "Fagulha", c.key); err != nil {
			t.Fatalf("RequestRollMode() error = %v", err)
		}
		c.e = c.passTo(t, c.e, "Toren")
		c.wantNoRequest(t, "after the warlock's turn", c.e)
	})
	t.Run("the commanded creature's", func(t *testing.T) {
		t.Parallel()
		c := newOrdered(t, false)
		if _, err := c.askFor(t, c.ana, c.e, "Canhão", c.shotKey(t)); err != nil {
			t.Fatalf("RequestRollMode() error = %v", err)
		}
		c.turnOf(t, "Sálvia")
		c.wantNoRequest(t, "after the owner's turn", c.e)
	})
}
