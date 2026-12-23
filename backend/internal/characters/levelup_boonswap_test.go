package characters

import (
	"slices"
	"testing"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// With the table's swap rule, the Pact Boon given up at the level opens its place to the invocation the warlock takes.
func TestTheInvocationSwapFollowsTheTablesBoonSwap(t *testing.T) {
	t.Parallel()
	const (
		chain     = "feature:pact-of-the-chain"
		blade     = "feature:pact-of-the-blade"
		devils    = testInvocation + "devils-sight"
		thirsting = testInvocation + "thirsting-blade"
	)
	tb := newLevelUpTable(t, 0)
	sheet := warlockSheet(7, chain, devils, testInvocation+"beast-speech", testInvocation+"agonizing-blast", testInvocation+"armor-of-shadows")
	sheet.GetFull().Classes[0].Subclass = &charactersv1.ClassLevel_SubclassKey{SubclassKey: "subclass:fiend"}
	sheet.GetFull().ExperiencePoints = 34000
	c := tb.other.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Vexa", sheet)
	tb.h.lockSheets(tb.campaign)
	c = tb.other.get(t, tb.campaign, c.GetId())

	pool := func() (in []string, blocked map[string]string) {
		t.Helper()
		o, err := tb.options(tb.other, c)
		if err != nil {
			t.Fatalf("GetLevelUpOptions() error = %v", err)
		}
		swap := invocationSwapOf(t, o)
		for _, k := range swap.GetPool() {
			in = append(in, k.GetKey())
		}
		return in, blockedKeys(t, swap)
	}
	// Guard: with the rule off the Blade's invocation is out of reach.
	if in, blocked := pool(); slices.Contains(in, thirsting) || blocked[thirsting] == "" {
		t.Errorf("rule off: pool %v, blocked %v; want Thirsting Blade blocked", in, blocked)
	}
	setRules(t, tb.master, tb.campaign, func(r *campaignsv1.TableRules) { r.PickSwapAllowed = true })
	if in, blocked := pool(); !slices.Contains(in, thirsting) || blocked[thirsting] != "" {
		t.Errorf("rule on: pool %v, blocked %v; want Thirsting Blade in the pool", in, blocked)
	}

	up, err := tb.levelUp(tb.other, c, &charactersv1.LevelUpChoices{
		ClassKey:          "class:warlock",
		AbilityIncrease:   &rulesv1.AbilityScores{Charisma: 2},
		KnownSpellKeys:    []string{"spell:dimension-door"},
		SwapPick:          featureSwap("pact_boon", chain, blade),
		SwapInvocationKey: devils,
		FeatureChoiceKeys: []string{thirsting},
		HitPoints:         pensantusLevelUp().GetHitPoints(),
	})
	if err != nil {
		t.Fatalf("both swaps: %v", err)
	}
	picks := up.GetSheet().GetFull().GetFeatureChoiceKeys()
	if !slices.Contains(picks, blade) || !slices.Contains(picks, thirsting) || slices.Contains(picks, chain) || slices.Contains(picks, devils) {
		t.Errorf("picks after both swaps = %v", picks)
	}
}
