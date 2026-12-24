package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The master's walk in feet and standing up of a commanded creature with the owner's bonus action spent: warned,
// confirmed, the bonus stays spent, the log names the rule and the undo gives back what was.

// spendFeet is SpendMovement of the label by u naming the rules.
func (f *cannoneers) spendFeet(t *testing.T, u *user, label string, rules ...playv1.MasterRule) error {
	t.Helper()
	_, err := u.combat.SpendMovement(t.Context(), connect.NewRequest(&playv1.SpendMovementRequest{
		CampaignId: f.campaignID, EncounterId: f.get(t, f.master).GetId(), CombatantId: f.id(t, label), IdempotencyKey: newKey(),
		DistanceFt: 10, ConfirmedRules: rules,
	}))
	return err
}

// stand is StandUp of the label by u naming the rules.
func (f *cannoneers) stand(t *testing.T, u *user, label string, rules ...playv1.MasterRule) error {
	t.Helper()
	_, err := u.combat.StandUp(t.Context(), connect.NewRequest(&playv1.StandUpRequest{
		CampaignId: f.campaignID, EncounterId: f.get(t, f.master).GetId(), CombatantId: f.id(t, label), IdempotencyKey: newKey(),
		ConfirmedRules: rules,
	}))
	return err
}

// fieldCall is one of the two calls with the new field, on the map it needs.
type fieldCall struct {
	theatre bool
	call    func(t *testing.T, c *ordered, u *user, label string, rules ...playv1.MasterRule) error
}

func fieldCalls() map[string]fieldCall {
	return map[string]fieldCall{
		"the walk in feet": {true, func(t *testing.T, c *ordered, u *user, label string, rules ...playv1.MasterRule) error {
			t.Helper()
			return c.spendFeet(t, u, label, rules...)
		}},
		"standing up": {false, func(t *testing.T, c *ordered, u *user, label string, rules ...playv1.MasterRule) error {
			t.Helper()
			c.setConditions(t, c.e, label, cmdProne)
			return c.stand(t, u, label, rules...)
		}},
	}
}

// rulesInLog are the rules the master reads on the lines of the log.
func (c *ordered) rulesInLog(t *testing.T) []playv1.MasterRule {
	t.Helper()
	var out []playv1.MasterRule
	for _, r := range c.log(t, c.master, c.get(t, c.master)).GetRounds() {
		for _, en := range r.GetEntries() {
			out = append(out, en.GetRulesPassed()...)
		}
	}
	return out
}

func TestCannonCommandByTheMasterWarnsOnTheWalkAndStandingUp(t *testing.T) {
	t.Parallel()
	for name, tc := range fieldCalls() {
		t.Run(name, func(t *testing.T) {
			t.Helper()
			t.Parallel()
			c := newOrdered(t, tc.theatre)
			c.useOwnersBonus(t)
			call := func(rules ...playv1.MasterRule) error { return tc.call(t, c, c.master, "Canhão", rules...) }
			c.wantOneWarning(t, call(), []playv1.MasterRule{ruleBonusUsed}, false)
			c.wantCommand(t, "after the warning", true, false)
			if err := call(ruleBonusUsed); err != nil {
				t.Fatalf("confirmed: %v", err)
			}
			c.wantCommand(t, "confirmed", true, true)
			if got := c.rulesInLog(t); !slices.Contains(got, ruleBonusUsed) {
				t.Errorf("rules in the log = %v, want %v", got, ruleBonusUsed)
			}
			c.undoLast(t, c.get(t, c.master))
			c.wantCommand(t, "after the undo", true, false)
			if got := c.stored(t).MovedDft; got != 0 {
				t.Errorf("movement used after the undo = %d, want 0", got)
			}
		})
	}
}

func TestCannonCommandConfirmedRulesAreTheMastersAlone(t *testing.T) {
	t.Parallel()
	for name, tc := range fieldCalls() {
		t.Run(name, func(t *testing.T) {
			t.Helper()
			t.Parallel()
			c := newOrdered(t, tc.theatre)
			wantCode(t, "a player's call with the field", tc.call(t, c, c.ana, "Canhão", ruleBonusUsed), connect.CodePermissionDenied)
			c.wantCommand(t, "after the refusal", false, false)
		})
	}
}

// Any other combatant is asked nothing, whatever its bonus action.
func TestCannonCommandConfirmationIsAskedOfTheCreatureAlone(t *testing.T) {
	t.Parallel()
	for name, tc := range fieldCalls() {
		t.Run(name, func(t *testing.T) {
			t.Helper()
			t.Parallel()
			c := newOrdered(t, tc.theatre)
			c.useOwnersBonus(t)
			if err := tc.call(t, c, c.master, cannonOwner); err != nil {
				t.Fatalf("the owner's own move by the master: %v", err)
			}
		})
	}
}

// ownerless is a fight whose creature and owner have no player left, as when the player deleted the account.
func ownerless(t *testing.T) *ordered {
	t.Helper()
	c := newOrdered(t, false)
	c.execSQL(t, `UPDATE combatants SET user_id = NULL WHERE id = $1 OR id = $2`, c.id(t, cannonOwner), c.cannonOf(t, c.master).GetId())
	return c
}

// The master's plain drag of a creature whose owner has no player is a paid walk: the order, like any other.
func TestCannonCommandOwnerlessDragSpendsTheBonusAction(t *testing.T) {
	t.Parallel()
	c := ownerless(t)
	if err := c.walk(t, c.master, cannonStartCol, cannonStartLine+1); err != nil {
		t.Fatalf("the drag: %v", err)
	}
	c.wantCommand(t, "after the drag", true, true)
}

// With the bonus action spent, or the owner too far, the drag is refused and the forced move puts the token there.
func TestCannonCommandOwnerlessDragIsRefusedAndForced(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		setup  func(t *testing.T, c *ordered)
		reason playv1.EncounterBlockedReason
		spent  bool
	}{
		"the bonus action is spent": {func(t *testing.T, c *ordered) {
			t.Helper()
			c.useOwnersBonus(t)
		}, blockedBonus, true},
		"the owner is too far": {farFromOwner, blockedRange, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Helper()
			t.Parallel()
			c := ownerless(t)
			tc.setup(t, c)
			col := c.cannonOf(t, c.master).GetCol()
			wantBlockedBy(t, "the drag", c.walk(t, c.master, col, cannonStartLine+1), tc.reason)
			c.wantCommand(t, "after the refusal", tc.spent, false)
			c.put(t, "Canhão", col, cannonStartLine+1) // "Mover mesmo assim"
			c.wantCommand(t, "after the forced move", tc.spent, false)
			if got := c.cannonOf(t, c.master).GetRow(); got != cannonStartLine+1 || c.stored(t).MovedDft != 0 {
				t.Errorf("row %d, movement %d; want %d, 0", got, c.stored(t).MovedDft, cannonStartLine+1)
			}
		})
	}
}
