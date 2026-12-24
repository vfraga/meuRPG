package table

import (
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The load tool's sheets of level 4+ answer the increase by moving points from a base
// score to the manual bonus, so no total changes, and write no empty key (#1704).
func TestTakeChoicesPaysAnIncreaseWithoutMovingATotal(t *testing.T) {
	t.Parallel()
	sheet := &charactersv1.FullSheet{BaseScores: &rulesv1.AbilityScores{Strength: 15, Dexterity: 8, Constitution: 13, Intelligence: 10, Wisdom: 12, Charisma: 8}}
	ch := &charactersv1.Choice{Key: "k", Kind: charactersv1.ChoiceKind_CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT, Picks: 2, Missing: 2, Options: []*charactersv1.ChoiceOption{
		{Key: "ability:str"}, {Key: "ability:dex"}, {Key: "ability:con"}, {Key: "ability:int"}, {Key: "ability:wis"}, {Key: "ability:cha"},
	}}
	if !takeChoices(sheet, []*charactersv1.ChoiceGroup{{Choices: []*charactersv1.Choice{ch}}}) {
		t.Fatal("nothing taken")
	}
	b, x := sheet.GetBaseScores(), sheet.GetExtraAbilityBonuses()
	if b.GetStrength() != 13 || x.GetStrength() != 2 || len(sheet.GetFeatureChoiceKeys()) != 0 || slices.Contains(sheet.GetFeatureChoiceKeys(), "") {
		t.Errorf("sheet = %v", sheet)
	}
}
