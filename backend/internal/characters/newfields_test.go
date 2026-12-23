package characters

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
)

func invocationSwapOf(t *testing.T, o *charactersv1.LevelUpOptions) *charactersv1.LevelUpSwapGroup {
	t.Helper()
	return o.GetInvocationSwap()
}

func knownSpellSwapOf(t *testing.T, o *charactersv1.LevelUpOptions) *charactersv1.LevelUpSwapGroup {
	t.Helper()
	return o.GetKnownSpellSwap()
}

// blockedKeys are the options of a swap that are out of reach, each with its reason.
func blockedKeys(t *testing.T, g *charactersv1.LevelUpSwapGroup) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, b := range g.GetBlocked() {
		out[b.GetOption().GetKey()] = b.GetReasonPt()
	}
	return out
}

// expandedKeysOf are the expanded spells of the options or of one of their subclasses.
func expandedKeysOf(t *testing.T, m interface{ GetExpandedSpellKeys() []string }) []string {
	t.Helper()
	return m.GetExpandedSpellKeys()
}

func setSwapKnownSpell(t *testing.T, ch *charactersv1.LevelUpChoices, key string) {
	t.Helper()
	ch.SwapKnownSpellKey = key
}
