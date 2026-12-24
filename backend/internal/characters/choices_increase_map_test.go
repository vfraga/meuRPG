package characters

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The increase's choice and its refusals leave the server with words of their own, never as
// the unspecified value (#1704).
func TestTheIncreaseChoiceIsNamedInTheAPI(t *testing.T) {
	t.Parallel()
	if got := choiceKindToProto[rules.ChoiceKindAbilityIncrease]; got != charactersv1.ChoiceKind_CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT {
		t.Errorf("choice kind = %v", got)
	}
	if got := openChoiceKinds[rules.OpenChoiceAbilityIncrease]; got != charactersv1.OpenChoiceKind_OPEN_CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT {
		t.Errorf("open choice kind = %v", got)
	}
	for code, want := range map[string]charactersv1.ChoiceRefusalReason{
		rules.ChoiceProblemNotOpen:    charactersv1.ChoiceRefusalReason_CHOICE_REFUSAL_REASON_CHOICE_NOT_OPEN,
		rules.ChoiceProblemNotOffered: charactersv1.ChoiceRefusalReason_CHOICE_REFUSAL_REASON_CHOICE_NOT_OFFERED,
		rules.ChoiceProblemRaceFirst:  charactersv1.ChoiceRefusalReason_CHOICE_REFUSAL_REASON_RACE_FIRST,
	} {
		if got := choiceProblemReasons[code]; got != want {
			t.Errorf("%s: reason = %v, want %v", code, got, want)
		}
	}
}
