package rules

import (
	"errors"
	"slices"
	"testing"
)

// A pick of a pool of options is judged by its key: whether it is among the picks its choice takes or past them says
// nothing about its prerequisite.

func TestASwapPastTheNumberKeepsTheInvocationThatAlreadyLackedItsPrerequisite(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for name, tc := range map[string]struct {
		level int
		held  []string
	}{
		"level 3": {3, []string{agonizing, devils}},
		"level 5": {5, []string{agonizing, devils, beast}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := fiendWith(t, c, tc.level, tc.held...)
			b.FeatureChoices = append(b.FeatureChoices, ascendant)
			// Two skills Beguiling Influence does not give, so that no swap leaves a skill to choose.
			b.SkillProficiencies = []string{"skill:arcana", "skill:history"}
			// The pool the sheet's own Pact Boon leaves: the boon's table swap is not sent.
			o := mustOffer(t, c, b, "class:warlock")
			o.WithoutPickSwaps()
			pool := namedKeys(invocationSwapOf(t, o).Pool)
			if len(pool) == 0 {
				t.Fatal("the offer's pool is empty")
			}
			for _, take := range pool {
				ch, after := warlockLevel(t, c, b, devils, take)
				if err := CheckLevelUpOf(b, after, ch, c); err != nil {
					t.Errorf("Devil's Sight for %s: %v", take, err)
				}
			}
		})
	}
}

// The boon the table's swap gives up takes the prerequisite of the chain's invocation with it, wherever it is listed.
func TestATableSwapOfTheBoonIsRefusedWhereverTheInvocationItBreaksIsListed(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for name, others := range map[string][]string{
		"at the number":   {agonizing, devils, beast},
		"past the number": {agonizing, devils, beast, armor},
	} {
		for place, at := range map[string]int{"first": 0, "in the middle": 2, "last": len(others)} {
			t.Run(name+", "+place, func(t *testing.T) {
				t.Parallel()
				b := chainListing(t, c, slices.Insert(slices.Clone(others), at, chainVoice))
				ch := satisfy(t, c, b, "class:warlock", "")
				ch.Swap = PickSwap{Group: SwapGroupPactBoon, From: chainBoon, To: bladeBoon}
				err := CheckLevelUpOf(b, mustApply(t, c, b, ch), ch, c)
				wantRefusal(t, err, LevelUpReasonFeatureChoice, "full.feature_choice_keys")
				var refusal *LevelUpError
				if errors.As(err, &refusal) && refusal.Code != "" {
					t.Errorf("code = %q for an old pick, want none", refusal.Code)
				}
			})
		}
	}
}

// chainListing is a warlock 7 of the Pact of the Chain that lists these invocations in this order.
func chainListing(t *testing.T, c *Content, invocations []string) Build {
	t.Helper()
	b := chainWarlock(t, c, agonizing, devils, beast, armor)
	b.FeatureChoices = append(slices.DeleteFunc(b.FeatureChoices, c.c.isInvocation), invocations...)
	return b
}
