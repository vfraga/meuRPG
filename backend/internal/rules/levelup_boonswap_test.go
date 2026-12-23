package rules

import (
	"errors"
	"slices"
	"testing"
)

// Where the table's rule offers the Pact Boon for a swap at the level, the boon is open for the invocation the warlock
// takes: one that lacks only a boon is judged with the boon sent.

const (
	chainBoon  = "feature:pact-of-the-chain"
	thirsting  = "feature:eldritch-invocation-thirsting-blade"
	chainVoice = "feature:eldritch-invocation-voice-of-the-chain-master"
)

// chainWarlock is a warlock 7 of the Pact of the Chain with these invocations.
func chainWarlock(t *testing.T, c *Content, invocations ...string) Build {
	t.Helper()
	b := fiendWith(t, c, 7, invocations...)
	b.FeatureChoices = slices.DeleteFunc(b.FeatureChoices, c.c.isPactBoon)
	b.FeatureChoices = append(b.FeatureChoices, chainBoon)
	return b
}

// boonToBlade takes warlock 8 trading the Chain for the Blade by the table's rule, and `out` for `in`.
func boonToBlade(t *testing.T, c *Content, b Build, out string, in ...string) (LevelUpChoices, Build) {
	t.Helper()
	ch, _ := warlockLevel(t, c, b, out, in...)
	ch.Swap = PickSwap{Group: SwapGroupPactBoon, From: chainBoon, To: bladeBoon}
	return ch, mustApply(t, c, b, ch)
}

func TestTheTablesBoonSwapOpensTheBoonForTheInvocationSwap(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := chainWarlock(t, c, agonizing, devils, beast, armor)
	o := mustOffer(t, c, b, "class:warlock")
	if pool := namedKeys(invocationSwapOf(t, o).Pool); !slices.Contains(pool, thirsting) {
		t.Errorf("the pool lacks Thirsting Blade: %v", pool)
	}
	ch, after := boonToBlade(t, c, b, devils, thirsting)
	if err := CheckLevelUpOf(b, after, ch, c); err != nil {
		t.Errorf("the Chain for the Blade with Thirsting Blade: %v", err)
	}
	ch, after = boonToBlade(t, c, b, devils, chainVoice)
	wantPrerequisite(t, CheckLevelUpOf(b, after, ch, c), ChoiceProblemPrerequisite)
}

// The code is for a pick made at this level: a swap that leaves an old pick without its prerequisite is refused as any
// option the sheet cannot hold.
func TestAnOldInvocationLeftWithoutItsBoonHasNoCode(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := chainWarlock(t, c, agonizing, devils, beast, chainVoice)
	ch := satisfy(t, c, b, "class:warlock", "")
	ch.Swap = PickSwap{Group: SwapGroupPactBoon, From: chainBoon, To: bladeBoon}
	wantPrerequisite(t, CheckLevelUpOf(b, mustApply(t, c, b, ch), ch, c), "")
}

// wantPrerequisite fails unless err is the refusal of an option without its prerequisite, with this issue code.
func wantPrerequisite(t *testing.T, err error, code string) {
	t.Helper()
	wantRefusal(t, err, LevelUpReasonFeatureChoice, "full.feature_choice_keys")
	var refusal *LevelUpError
	if errors.As(err, &refusal) && refusal.Code != code {
		t.Errorf("the refusal's code = %q (%s), want %q", refusal.Code, refusal.Message, code)
	}
}

// A table without the swap rule has the pool the sheet's own boon leaves.
func TestWithoutTheSwapRuleTheBoonStaysAsTheSheetHasIt(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	o := mustOffer(t, c, chainWarlock(t, c, agonizing, devils, beast, armor), "class:warlock")
	o.WithoutPickSwaps()
	swap := invocationSwapOf(t, o)
	if o.PickSwaps != nil || slices.Contains(namedKeys(swap.Pool), thirsting) ||
		!slices.ContainsFunc(swap.Blocked, func(b LevelUpBlockedOption) bool { return b.Key == thirsting }) {
		t.Errorf("without the rule: swaps %v, pool %v, blocked %v", o.PickSwaps, namedKeys(swap.Pool), swap.Blocked)
	}
}
