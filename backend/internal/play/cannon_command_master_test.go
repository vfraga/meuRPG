package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The master on the creature's own controls spends as the player does, with a warning instead of a refusal; putting the
// token elsewhere is free.

// masterActs are the acts of the creature the master confirms: the attack and the action of text.
func masterActs(t *testing.T, c *ordered) map[string]func(rules []playv1.MasterRule) error {
	t.Helper()
	key := c.shotKey(t)
	return map[string]func(rules []playv1.MasterRule) error{
		"the attack": func(rules []playv1.MasterRule) error {
			_, err := c.shoot(t, c.master, key, func(r *playv1.RollAttackRequest) { r.ConfirmedRules = rules })
			return err
		},
		"the action of text": func(rules []playv1.MasterRule) error {
			_, err := c.useText(t, c.master, func(r *playv1.UseCreatureActionRequest) { r.ConfirmedRules = rules })
			return err
		},
	}
}

func TestCannonCommandByTheMasterWarnsAndConfirms(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]masterCase{
		"the bonus action is spent": {spent: true, rules: []playv1.MasterRule{ruleBonusUsed}},
		"too far":                   {far: true, rules: []playv1.MasterRule{ruleCommandFar}},
		"both":                      {spent: true, far: true, rules: []playv1.MasterRule{ruleBonusUsed, ruleCommandFar}},
	} {
		for _, act := range []string{"the attack", "the action of text"} {
			t.Run(name+", "+act, func(t *testing.T) {
				t.Helper()
				t.Parallel()
				warnThenConfirm(t, tc, act)
			})
		}
	}
}

type masterCase struct {
	spent, far bool
	rules      []playv1.MasterRule
}

// warnThenConfirm is the master's act warned, with nothing written, and then confirmed.
func warnThenConfirm(t *testing.T, tc masterCase, act string) {
	t.Helper()
	c := newOrdered(t, false)
	call := masterActs(t, c)[act]
	if tc.far {
		farFromOwner(t, c)
	}
	if tc.spent {
		c.useOwnersBonus(t)
	}
	c.wantOneWarning(t, call(nil), tc.rules, tc.far)
	c.wantCommand(t, "after the warning", tc.spent, false)
	if c.stored(t).Acted {
		t.Error("the warned call acted")
	}
	if err := call(tc.rules); err != nil {
		t.Fatalf("confirmed: %v", err)
	}
	c.wantCommand(t, "confirmed", true, true)
}

// wantOneWarning fails unless err is the master's warning of exactly the rules, with the 5 ft missing for the distance.
func (c *ordered) wantOneWarning(t *testing.T, err error, rules []playv1.MasterRule, far bool) {
	t.Helper()
	w, ok := warningOf(t, "the master's act", err).(*playv1.MasterRuleWarning)
	if !ok {
		t.Fatalf("detail is not a MasterRuleWarning: %v", err)
	}
	got := slices.Clone(w.GetRules())
	slices.Sort(got)
	want := slices.Clone(rules)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("warned rules = %v, want %v", got, want)
	}
	for _, b := range w.GetBreaks() {
		if far && b.GetRule() == ruleCommandFar && b.GetMissingFt() != 5 {
			t.Errorf("missing_ft = %d, want 5", b.GetMissingFt())
		}
	}
}

// The walk paid in feet and the master's act with nothing broken spend with no warning.
func TestCannonCommandByTheMasterSpends(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, true)
	if err := c.feet(t, c.master, 10); err != nil {
		t.Fatalf("the master's walk: %v", err)
	}
	c.wantCommand(t, "after the master's walk", true, true)
	if _, err := c.useText(t, c.master); err != nil {
		t.Fatalf("the master's action after the walk: %v", err)
	}
	c.wantCommand(t, "after the master's action", true, true)
}

// Putting the token elsewhere is free, however far, and spends nothing.
func TestCannonTokenPlacedByTheMasterSpendsNothing(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	c.put(t, cannonOwner, ownerFarCol, cannonStartLine)
	c.putCannon(t, 19, 9)
	got := c.stored(t)
	if got.OwnerBonus || got.Commanded || got.Acted || got.MovedDft != 0 {
		t.Errorf("after the placement: %+v, want nothing spent", got)
	}
	c.useOwnersBonus(t)
	c.putCannon(t, 18, 9) // nor a warning when the bonus action is spent
	c.wantCommand(t, "after the second placement", true, false)
}
