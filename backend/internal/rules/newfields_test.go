package rules

import "testing"

func setSwapKnownSpell(t *testing.T, ch *LevelUpChoices, key string) {
	t.Helper()
	ch.SwapKnownSpell = key
}

// swapOffer is one swap the offer lists: what may go, what may come and what is out of reach.
type swapOffer struct {
	Picks, Pool []NamedKey
	Blocked     []LevelUpBlockedOption
}

func offeredSwap(g SwapGroup) swapOffer {
	return swapOffer{Picks: g.Picks, Pool: g.Pool, Blocked: g.Blocked}
}

func invocationSwapOf(t *testing.T, o LevelUpOffer) swapOffer {
	t.Helper()
	return offeredSwap(o.InvocationSwap)
}

func knownSpellSwapOf(t *testing.T, o LevelUpOffer) swapOffer {
	t.Helper()
	return offeredSwap(o.KnownSpellSwap)
}

// expandedSpellsOf are the expanded spells of the offer or of one of its subclasses (ptr).
func expandedSpellsOf(t *testing.T, ptr any) []string {
	t.Helper()
	switch o := ptr.(type) {
	case *LevelUpOffer:
		return o.ExpandedSpells
	case *LevelUpSubclass:
		return o.ExpandedSpells
	}
	t.Fatalf("%T has no expanded spells", ptr)
	return nil
}
