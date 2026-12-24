package choicetest

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Tables of tests build many sheets from one set of scores, so a payment changes the sheet and never the scores or the
// bonuses it was given: the next sheet would otherwise start lower, until it could pay nothing.
func TestTradeForIncreaseLeavesTheCallersScoresAlone(t *testing.T) {
	t.Parallel()
	scores, bonuses := &rulesv1.AbilityScores{Strength: 12}, &rulesv1.AbilityScores{}
	full := &charactersv1.FullSheet{BaseScores: scores, ExtraAbilityBonuses: bonuses}
	ch := &charactersv1.Choice{Kind: charactersv1.ChoiceKind_CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT, Missing: 2}
	if !TradeForIncrease(ch, full) || full.GetBaseScores().GetStrength() != 10 || full.GetExtraAbilityBonuses().GetStrength() != 2 {
		t.Fatalf("the sheet was not paid: %v", full)
	}
	if scores.GetStrength() != 12 || bonuses.GetStrength() != 0 {
		t.Errorf("the caller's scores = %d and bonus = %d, want 12 and 0", scores.GetStrength(), bonuses.GetStrength())
	}
}
