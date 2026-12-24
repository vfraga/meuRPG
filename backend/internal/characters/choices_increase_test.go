package characters

import (
	"maps"
	"slices"
	"strings"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/characters/charactersdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The preview lays the increase's picks as CompleteCharacterChoices saves them (#1704).

const testDruidIncrease = "feature:druid-ability-score-improvement-1"

func druid4(t *testing.T) (*rules.Content, *charactersv1.FullSheet, charactersdb.Character) {
	t.Helper()
	content := loadRules(t)
	sheet := choiceSheet("race:human", "", "class:druid", "subclass:land", 4)
	doc, err := storeJSON.Marshal(sheet)
	if err != nil {
		t.Fatal(err)
	}
	return content, sheet.GetFull(), charactersdb.Character{ID: "c", Kind: kindPlayer, Sheet: doc}
}

func TestThePreviewAndTheSaveGiveTheSameSixNumbers(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		picks []string
		want  map[rules.Ability]int
	}{
		"one key is every point": {[]string{"ability:con"}, map[rules.Ability]int{rules.CON: 2}},
		"two keys are one each":  {[]string{"ability:con", "ability:wis"}, map[rules.Ability]int{rules.CON: 1, rules.WIS: 1}},
	} {
		content, full, current := druid4(t)
		picks := []*charactersv1.ChoicePick{pick(testDruidIncrease, tc.picks...)}
		res := choicesToProto(content, buildOf(full), picks)
		ch := choiceByKey(res, testDruidIncrease)
		if ch.GetKind() != charactersv1.ChoiceKind_CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT || !slices.Equal(ch.GetPicked(), tc.picks) || ch.GetMissing() != 0 {
			t.Fatalf("%s: preview choice = %v", name, ch)
		}

		saved, labels, err := pickedSheet(content, authz.Membership{Role: authz.RolePlayer}, current, picks)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		bonus := abilityMap(saved.GetFull().GetExtraAbilityBonuses())
		maps.DeleteFunc(bonus, func(_ rules.Ability, v int) bool { return v == 0 })
		if !maps.Equal(bonus, tc.want) || len(labels) != 1 || len(saved.GetFull().GetFeatureChoiceKeys()) != 0 {
			t.Errorf("%s: saved bonuses %v, labels %v, keys %v", name, bonus, labels, saved.GetFull().GetFeatureChoiceKeys())
		}
		checkPreviewedScores(t, name, content, saved.GetFull(), ch, tc.want)
	}
}

// checkPreviewedScores compares what the preview's choice said of each ability with the saved sheet's scores.
func checkPreviewedScores(t *testing.T, name string, content *rules.Content, saved *charactersv1.FullSheet, ch *charactersv1.Choice, raised map[rules.Ability]int) {
	t.Helper()
	scores := map[string]int32{}
	for _, a := range rules.Derive(buildOf(saved), content).Abilities {
		scores["ability:"+string(a.Ability)] = i32(a.Score)
	}
	for _, o := range ch.GetOptions() {
		want := o.GetScore() + i32(raised[rules.Ability(strings.TrimPrefix(o.GetKey(), "ability:"))])
		if len(o.GetScoreModifiers()) != 3 || scores[o.GetKey()] != want {
			t.Errorf("%s: %s is %d saved, the preview said %d before and modifiers %v", name, o.GetKey(), scores[o.GetKey()], o.GetScore(), o.GetScoreModifiers())
		}
	}
}

func TestCompletingAnIncreaseRefusesWhatItCannotTake(t *testing.T) {
	t.Parallel()
	content, _, current := druid4(t)
	m := authz.Membership{Role: authz.RolePlayer}
	for name, tc := range map[string]struct {
		pick *charactersv1.ChoicePick
		want charactersv1.ChoiceRefusalReason
	}{
		"three keys":      {pick(testDruidIncrease, "ability:con", "ability:wis", "ability:str"), charactersv1.ChoiceRefusalReason_CHOICE_REFUSAL_REASON_CHOICE_NOT_OFFERED},
		"not ability":     {pick(testDruidIncrease, "feat:grappler"), charactersv1.ChoiceRefusalReason_CHOICE_REFUSAL_REASON_CHOICE_NOT_OFFERED},
		"not an open one": {pick("feature:druid-ability-score-improvement-2", "ability:con"), charactersv1.ChoiceRefusalReason_CHOICE_REFUSAL_REASON_CHOICE_NOT_OPEN},
	} {
		_, _, err := pickedSheet(content, m, current, []*charactersv1.ChoicePick{tc.pick})
		if got := choiceRefusal(t, name, err).GetReason(); got != tc.want {
			t.Errorf("%s: reason = %v, want %v", name, got, tc.want)
		}
	}
	if _, err := cleanChoicePicks([]*charactersv1.ChoicePick{pick(testDruidIncrease, "")}); err == nil {
		t.Error("an empty option key was taken")
	}
}
