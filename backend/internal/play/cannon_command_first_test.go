package play

import (
	"sync"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The first thing the creature does on its owner's turn spends the owner's bonus action, once.

func TestCannonCommandFirstThingSpendsTheOwnersBonusActionOnce(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		theatre bool
		act     func(t *testing.T, c *ordered) error
	}{
		"a walk on a map": {
			false, func(t *testing.T, c *ordered) error {
				t.Helper()
				return c.walk(t, c.ana, 11, 5)
			},
		},
		"feet without a map": {
			true, func(t *testing.T, c *ordered) error {
				t.Helper()
				return c.feet(t, c.ana, 10)
			},
		},
		"standing up": {false, func(t *testing.T, c *ordered) error {
			t.Helper()
			c.setConditions(t, c.e, "Canhão", cmdProne)
			return c.standCannon(t, c.ana)
		}},
		"the attack": {false, func(t *testing.T, c *ordered) error {
			t.Helper()
			_, err := c.shoot(t, c.ana, c.shotKey(t))
			return err
		}},
		"the action of text": {false, func(t *testing.T, c *ordered) error {
			t.Helper()
			_, err := c.useText(t, c.ana)
			return err
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Helper()
			t.Parallel()
			c := newOrdered(t, tc.theatre)
			c.wantCommand(t, "before", false, false)
			if err := tc.act(t, c); err != nil {
				t.Fatalf("the first thing: %v", err)
			}
			c.wantCommand(t, "after", true, true)
			if !c.cannonOf(t, c.ana).GetCommanded() {
				t.Error("the owner reads commanded = false")
			}
		})
	}
}

func TestCannonCommandWalkActWalkAgainCostsNothingMore(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	key := c.shotKey(t)
	if err := c.walk(t, c.ana, 11, 4); err != nil {
		t.Fatalf("first walk: %v", err)
	}
	if _, err := c.useText(t, c.ana); err != nil {
		t.Fatalf("the action after a walk: %v", err)
	}
	if err := c.walk(t, c.ana, 11, 5); err != nil {
		t.Fatalf("second walk: %v", err)
	}
	got := c.stored(t)
	if !got.OwnerBonus || !got.Commanded || !got.Acted || got.MovedDft != 100 {
		t.Errorf("stored = %+v, want the bonus spent, commanded, acted and 10 ft walked", got)
	}

	_, err := c.useText(t, c.ana)
	wantBlockedBy(t, "a second action of text", err, blockedAction)
	_, err = c.shoot(t, c.ana, key)
	wantBlockedBy(t, "an attack after the action", err, blockedAction)
	for who, u := range map[string]*user{"master": c.master, "owner": c.ana} {
		shot, text := c.optionCodes(t, u)
		if shot != codeDone || text != codeDone {
			t.Errorf("%s: codes = %v, %v; want %v", who, shot, text, codeDone)
		}
	}
}

// The cannon's base makes two attacks with one action: after the first the second is still on and "Usar" is not.
func TestCannonCommandOneActionMayBeSeveralAttacks(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	key := c.shotKey(t)
	first := c.mustShoot(t)
	for who, u := range map[string]*user{"master": c.master, "owner": c.ana} {
		if shot, text := c.optionCodes(t, u); shot != codeNone || text != codeDone {
			t.Errorf("%s: codes after the first attack = %v, %v; want none, %v", who, shot, text, codeDone)
		}
	}
	_, err := c.useText(t, c.ana)
	wantBlockedBy(t, "an action of text after an attack", err, blockedAction)
	c.execSQL(t, `UPDATE combatants SET movement_used_dft = 10000 WHERE id = $1`, c.cannonOf(t, c.master).GetId())
	if got := c.cannonOf(t, c.ana).GetCommandBlock(); got != codeNone {
		t.Errorf("command_block with an attack left and no movement = %v, want none", got)
	}
	// the first hit's damage is rolled and applied before the second attack
	c.h.roller.queue(2)
	dmg := c.mustDamage(t, c.ana, c.get(t, c.master), first.GetPendingDamage().GetId(), inAppDamage).GetPendingDamage()
	if dmg.GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED {
		if _, err := c.settle(t, c.master, c.get(t, c.master), dmg.GetId(), true); err != nil {
			t.Fatalf("apply the damage: %v", err)
		}
	}
	if _, err := c.shoot(t, c.ana, key); err != nil {
		t.Fatalf("the second attack: %v", err)
	}
	c.wantCommand(t, "after the second attack", true, true)
	for who, u := range map[string]*user{"master": c.master, "owner": c.ana} {
		if shot, text := c.optionCodes(t, u); shot != codeDone || text != codeDone {
			t.Errorf("%s: codes after both attacks = %v, %v; want %v", who, shot, text, codeDone)
		}
	}
	if got := c.cannonOf(t, c.ana).GetCommandBlock(); got != codeDone {
		t.Errorf("command_block with nothing left = %v, want %v", got, codeDone)
	}
}

// The creature acts on the turn it is made, when the owner still has the bonus action.
func TestCannonCommandMadeInTheFightActsAtOnce(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	e := f.start(t, f.cannonPlan(true))
	f.summonInFight(t, e)
	f.wantCommand(t, "just made", false, false)
	if err := f.feet(t, f.ana, 5); err != nil {
		t.Fatalf("its first walk: %v", err)
	}
	f.wantCommand(t, "after", true, true)
}

// twoCannons is a fight without a map with two creatures of one owner, and their ids.
func twoCannons(t *testing.T) (*cannoneers, []string) {
	t.Helper()
	f := newCannoneers(t)
	ids := []string{f.summonBefore(t), f.summonBefore(t)}
	f.start(t, f.cannonPlan(true))
	out := make([]string, 0, len(ids))
	for _, c := range f.get(t, f.master).GetCombatants() {
		if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_CREATURE {
			out = append(out, c.GetId())
		}
	}
	if len(out) != 2 {
		t.Fatalf("creatures = %v, want two", out)
	}
	return f, out
}

func (f *cannoneers) feetOfID(t *testing.T, encounterID, id string) error {
	t.Helper()
	_, err := f.ana.combat.SpendMovement(t.Context(), connect.NewRequest(&playv1.SpendMovementRequest{
		CampaignId: f.campaignID, EncounterId: encounterID, CombatantId: id, IdempotencyKey: newKey(), DistanceFt: 5,
	}))
	return err
}

func TestCannonCommandOneBonusActionCommandsOneOfTwo(t *testing.T) {
	t.Parallel()
	f, ids := twoCannons(t)
	enc := f.get(t, f.master).GetId()
	if err := f.feetOfID(t, enc, ids[0]); err != nil {
		t.Fatalf("command the first: %v", err)
	}
	wantBlockedBy(t, "command the second", f.feetOfID(t, enc, ids[1]), blockedBonus)
	for _, c := range f.get(t, f.ana).GetCombatants() {
		if c.GetId() == ids[1] && (c.GetCommandBlock() != codeBonus || c.GetCommanded()) {
			t.Errorf("the second: command_block %v, commanded %v; want %v, false", c.GetCommandBlock(), c.GetCommanded(), codeBonus)
		}
	}
	if got := f.storedOf(t, ids[1]); got.Commanded || got.MovedDft != 0 {
		t.Errorf("the second's row = %+v, want untouched", got)
	}
}

// Two calls at once: every write of the session locks its row, so one pays and the other reads the bonus as spent.
func TestCannonCommandTwoAtOnceOnePays(t *testing.T) {
	t.Parallel()
	f, ids := twoCannons(t)
	enc := f.get(t, f.master).GetId()
	reqs := make([]*playv1.SpendMovementRequest, len(ids))
	for i, id := range ids {
		reqs[i] = &playv1.SpendMovementRequest{CampaignId: f.campaignID, EncounterId: enc, CombatantId: id, IdempotencyKey: newKey(), DistanceFt: 5}
	}
	errs := make([]error, len(ids))
	var wg sync.WaitGroup
	for i := range reqs {
		wg.Go(func() {
			_, errs[i] = f.ana.combat.SpendMovement(t.Context(), connect.NewRequest(reqs[i]))
		})
	}
	wg.Wait()
	paid := 0
	for _, err := range errs {
		if err == nil {
			paid++
			continue
		}
		wantBlockedBy(t, "the other call", err, blockedBonus)
	}
	commanded := 0
	for _, id := range ids {
		if f.storedOf(t, id).Commanded {
			commanded++
		}
	}
	if paid != 1 || commanded != 1 {
		t.Errorf("calls that paid = %d, creatures commanded = %d; want 1, 1", paid, commanded)
	}
}

// A creature that acts with its owner's bonus action has no initiative: its summon in a fight asks no roll.
func TestCannonCommandSummonInTheFightAsksNoRoll(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	e := f.start(t, f.cannonPlan(true))
	opts := f.option(t)
	res, err := f.cast(t, f.ana, e, cannonOwner, opts.GetSpellKey(), nil, nil, func(r *playv1.CastSpellRequest) {
		r.GrantedBy = opts.GetGrantedBy()
		r.Summon = &playv1.SummonChoice{CreatureKeys: []string{f.cannonKey}}
	})
	if err != nil {
		t.Fatalf("CastSpell(cannon) with no roll: %v", err)
	}
	if n := len(res.GetSummonedCombatantIds()); n != 1 {
		t.Errorf("combatants summoned = %d, want 1", n)
	}
}
