package rules

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// SRD 5.1, Warlock, Eldritch Invocations: when the warlock gains a level, one invocation may
// be replaced by another the character can take at the new level.

const (
	agonizing = "feature:eldritch-invocation-agonizing-blast"
	devils    = "feature:eldritch-invocation-devils-sight"
	beast     = "feature:eldritch-invocation-beast-speech"
	armor     = "feature:eldritch-invocation-armor-of-shadows"
	mire      = "feature:eldritch-invocation-mire-the-mind"
	ascendant = "feature:eldritch-invocation-ascendant-step"
	blast     = "spell:eldritch-blast"
)

// fiendWith is a complete Fiend warlock of this level with these invocations and Eldritch
// Blast among its cantrips.
func fiendWith(t *testing.T, c *Content, level int, invocations ...string) Build {
	t.Helper()
	b := sweepUp(t, c, sweepBase(t, c, "class:warlock", "subclass:fiend"), "class:warlock", "subclass:fiend", level)
	b.FeatureChoices = slices.DeleteFunc(b.FeatureChoices, func(k string) bool { return strings.HasPrefix(k, "feature:eldritch-invocation-") })
	b.FeatureChoices = append(b.FeatureChoices, invocations...)
	if !slices.Contains(b.Cantrips, blast) {
		b.Cantrips[0] = blast
	}
	if d := Derive(b, c); len(d.Issues) != 0 || c.c.choiceSet(b).PendingCount() != 0 {
		t.Fatalf("the warlock %d is not complete: issues %v, %d open", level, d.Issues, c.c.choiceSet(b).PendingCount())
	}
	return b
}

// warlockLevel takes the next warlock level, giving up `out` for the picks in.
func warlockLevel(t *testing.T, c *Content, b Build, out string, in ...string) (LevelUpChoices, Build) {
	t.Helper()
	ch := satisfy(t, c, b, "class:warlock", "")
	ch.SwapInvocation = out
	ch.FeatureChoices = append(slices.DeleteFunc(ch.FeatureChoices, c.c.isInvocation), in...)
	return ch, mustApply(t, c, b, ch)
}

func TestTheOfferOfAWarlockLevelListsTheInvocationSwap(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for name, tc := range map[string]struct {
		level int
		held  []string
	}{
		"3 to 4, no new invocation":    {3, []string{agonizing, devils}},
		"4 to 5, prerequisite reached": {4, []string{agonizing, devils}},
		"5 to 6, no new invocation":    {5, []string{agonizing, devils, beast}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o := mustOffer(t, c, fiendWith(t, c, tc.level, tc.held...), "class:warlock")
			swap := invocationSwapOf(t, o)
			picks, pool := namedKeys(swap.Picks), namedKeys(swap.Pool)
			slices.Sort(picks)
			want := slices.Sorted(slices.Values(tc.held))
			if !slices.Equal(picks, want) {
				t.Errorf("picks = %v, want %v", picks, want)
			}
			if got := slices.Contains(pool, mire); got != (tc.level >= 4) {
				t.Errorf("Mire the Mind in the pool = %v at the new level %d", got, tc.level+1)
			}
			if slices.ContainsFunc(pool, func(k string) bool { return k == ascendant || slices.Contains(tc.held, k) }) {
				t.Errorf("the pool holds a held or an out of reach invocation: %v", pool)
			}
			if !slices.ContainsFunc(swap.Blocked, func(b LevelUpBlockedOption) bool {
				return b.Key == ascendant && strings.Contains(b.ReasonPT, "nível 9")
			}) {
				t.Errorf("blocked = %+v, want Ascendant Step with its level", swap.Blocked)
			}
		})
	}
}

func TestAWarlockSwapGivesOneInvocationForAnother(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := fiendWith(t, c, 5, agonizing, devils, beast)
	pact := b.FeatureChoices[slices.IndexFunc(b.FeatureChoices, func(k string) bool { return strings.HasPrefix(k, "feature:pact-of-the-") })]
	cases := map[string]struct {
		out     string
		in      []string
		refused bool
	}{
		"Devil's Sight for Mire the Mind": {devils, []string{mire}, false},
		"one out, none in":                {devils, nil, true},
		"the same one out and in":         {devils, []string{devils}, true},
		"one the sheet lacks":             {armor, []string{mire}, true},
		"one the sheet lacks, none in":    {armor, nil, true},
		"the Pact Boon":                   {pact, []string{mire}, true},
		"an unmet prerequisite":           {devils, []string{ascendant}, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ch, after := warlockLevel(t, c, b, tc.out, tc.in...)
			err := CheckLevelUpOf(b, after, ch, c)
			if tc.refused {
				wantRefusal(t, err, LevelUpReasonFeatureChoice, "full.feature_choice_keys")
			} else if err != nil {
				t.Errorf("CheckLevelUpOf() = %v", err)
			}
		})
	}
	t.Run("two out", func(t *testing.T) {
		t.Parallel()
		ch, after := warlockLevel(t, c, b, devils, mire)
		after.FeatureChoices = append(slices.DeleteFunc(after.FeatureChoices, func(k string) bool { return k == agonizing }), armor)
		wantRefusal(t, CheckLevelUpOf(b, after, ch, c), LevelUpReasonFeatureChoice, "full.feature_choice_keys")
	})
}

// At level 7 the warlock learns an invocation and may still replace one.
func TestAWarlockSwapsAndLearnsAnInvocationAtTheSameLevel(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := fiendWith(t, c, 6, agonizing, devils, beast)
	// Guard: the swap and the new one together.
	ch, after := warlockLevel(t, c, b, devils, mire, armor)
	if err := CheckLevelUpOf(b, after, ch, c); err != nil {
		t.Fatalf("a swap and a new invocation: %v", err)
	}
	ch, after = warlockLevel(t, c, b, devils, mire, devils)
	wantRefusal(t, CheckLevelUpOf(b, after, ch, c), LevelUpReasonFeatureChoice, "full.feature_choice_keys")
	// An invocation is taken once: not by the swap and as the new one too.
	ch, after = warlockLevel(t, c, b, devils, mire, mire)
	twice := fmt.Sprintf("full.feature_choice_keys[%d]", len(after.FeatureChoices)-1)
	wantRefusal(t, CheckLevelUpOf(b, after, ch, c), LevelUpReasonFeatureChoice, twice)
}

// At an improvement level the table's swap of a cantrip stands beside the warlock's own swap.
func TestAWarlockSwapsAnInvocationBesideTheTablesSwap(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := fiendWith(t, c, 3, agonizing, devils)
	ch, _ := warlockLevel(t, c, b, devils, armor)
	o := mustOffer(t, c, b, "class:warlock")
	group := o.PickSwaps[slices.IndexFunc(o.PickSwaps, func(g SwapGroup) bool { return g.Group == SwapGroupCantrip })]
	free := slices.DeleteFunc(namedKeys(group.Pool), func(k string) bool { return slices.Contains(ch.Cantrips, k) })
	given := b.Cantrips[slices.IndexFunc(b.Cantrips, func(k string) bool { return k != blast })]
	ch.Swap = PickSwap{Group: SwapGroupCantrip, From: given, To: free[0]}
	// Guard: both swaps are accepted.
	if err := CheckLevelUpOf(b, mustApply(t, c, b, ch), ch, c); err != nil {
		t.Fatalf("a cantrip swap and an invocation swap: %v", err)
	}
	// Guard: a swap that breaks a prerequisite names what no longer meets it.
	ch.Swap.From = blast
	err := CheckLevelUpOf(b, mustApply(t, c, b, ch), ch, c)
	if err == nil || !strings.Contains(err.Error(), agonizing) {
		t.Errorf("giving up Eldritch Blast with Agonizing Blast = %v, want a refusal naming the invocation", err)
	}
	if got := namedKeys(invocationSwapOf(t, o).Picks); !slices.Contains(got, devils) {
		t.Errorf("the offer's picks = %v, want Devil's Sight", got)
	}
}

const (
	tomeBoon  = "feature:pact-of-the-tome"
	bladeBoon = "feature:pact-of-the-blade"
)

// takeBoon is the warlock's level 3 with this Pact Boon, giving up Devil's Sight for the Book of Ancient Secrets.
func takeBoon(t *testing.T, c *Content, b Build, boon string) (LevelUpChoices, Build) {
	t.Helper()
	ch, _ := warlockLevel(t, c, b, devils, bookInvocation)
	ch.FeatureChoices = append(slices.DeleteFunc(ch.FeatureChoices, func(k string) bool { return strings.HasPrefix(k, "feature:pact-of-the-") }), boon)
	return ch, mustApply(t, c, b, ch)
}

// The invocation the warlock takes is judged with the Pact Boon the same level picks.
func TestAWarlockSwapsForAnInvocationOfTheBoonTakenAtTheSameLevel(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := fiendWith(t, c, 2, agonizing, devils)
	o := mustOffer(t, c, b, "class:warlock")
	if pool := namedKeys(invocationSwapOf(t, o).Pool); !slices.Contains(pool, bookInvocation) {
		t.Errorf("the pool lacks the Book of Ancient Secrets: %v", pool)
	}
	ch, after := takeBoon(t, c, b, tomeBoon)
	if err := CheckLevelUpOf(b, after, ch, c); err != nil {
		t.Errorf("the Book with the Pact of the Tome: %v", err)
	}
	ch, after = takeBoon(t, c, b, bladeBoon)
	err := CheckLevelUpOf(b, after, ch, c)
	wantRefusal(t, err, LevelUpReasonFeatureChoice, "full.feature_choice_keys")
	// The app tells this refusal apart by its code, never by its message.
	var refusal *LevelUpError
	if !errors.As(err, &refusal) || refusal.Code != ChoiceProblemPrerequisite {
		t.Errorf("the refusal = %#v, want the code %q", err, ChoiceProblemPrerequisite)
	}
}

// At a level that asks for no Pact Boon, an invocation of a boon the sheet lacks stays blocked.
func TestAnInvocationOfABoonStaysBlockedWhereTheLevelAsksForNone(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := fiendWith(t, c, 3, agonizing, devils)
	b.FeatureChoices = slices.DeleteFunc(b.FeatureChoices, func(k string) bool { return strings.HasPrefix(k, "feature:pact-of-the-") })
	swap := invocationSwapOf(t, mustOffer(t, c, b, "class:warlock"))
	if !slices.ContainsFunc(swap.Blocked, func(o LevelUpBlockedOption) bool {
		return o.Key == bookInvocation && strings.Contains(o.ReasonPT, "Você ainda não escolheu a Dádiva do Pacto.")
	}) {
		t.Errorf("blocked = %+v, want the Book with its reason", swap.Blocked)
	}
}
