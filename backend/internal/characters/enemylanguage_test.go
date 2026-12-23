package characters

import (
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

const (
	enemyType    = "feature:favored-enemy-1-type"
	rangerGround = "feature:natural-explorer-1-terrain-type"
)

// enemyRanger is a human acolyte ranger 1 with a giant favored enemy and these picks beside it.
func enemyRanger(picks ...string) *charactersv1.CharacterSheet {
	sheet := choiceSheet("race:human", "", "class:ranger", "", 1, append([]string{
		rules.ScopedChoice(enemyType, "creature-type:giant"),
		rules.ScopedChoice(rangerGround, "terrain:forest"),
	}, picks...)...)
	sheet.GetFull().Languages = nil
	return sheet
}

// A save refuses a new free pick of the enemy's language as it refuses one of Common, which the race gives, and keeps
// the pick the stored sheet held.
func TestASaveRefusesANewFreePickOfTheEnemysLanguageAsItDoesCommon(t *testing.T) {
	t.Parallel()
	tb := newChoiceTable(t)
	enemy := rules.ScopedChoice(rules.LanguagePickKey(enemyType), "language:giant")
	human := rules.LanguagePickKey("race:human")
	c, err := tb.create(tb.ana, enemyRanger(enemy))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	for _, language := range []string{"language:common", "language:giant"} {
		_, err := tb.ana.update(t, c, c.GetName(), enemyRanger(enemy, rules.ScopedChoice(human, language)))
		r := choiceRefusal(t, "saving a new pick of "+language, err)
		if r.GetReason() != charactersv1.ChoiceRefusalReason_CHOICE_REFUSAL_REASON_PREREQUISITE_UNMET || !slices.Contains(issueKeys(r), human+"|"+language) {
			t.Errorf("%s: refusal = %v, want PREREQUISITE_UNMET on %s", language, r, human)
		}
	}
	// Both made at once are both offered: neither was closed on the stored sheet.
	both := newChoiceTable(t)
	if _, err = both.create(both.ana, enemyRanger(enemy, rules.ScopedChoice(human, "language:giant"))); err != nil {
		t.Errorf("creating with both at once: %v", err)
	}

	// The race's pick held, the enemy's Giant chosen later, and both saved again.
	complete := enemyRanger(rules.ScopedChoice(human, "language:giant"), rules.ScopedChoice(rules.LanguagePickKey(enemyType), rules.LanguageNone))
	held := tb.openChoice(t, tb.caio, complete, enemyRanger(rules.ScopedChoice(human, "language:giant")))
	together := enemyRanger(rules.ScopedChoice(human, "language:giant"), enemy)
	for range 2 {
		if held, err = tb.caio.update(t, held, held.GetName(), together); err != nil {
			t.Fatalf("save beside the pick already held: %v", err)
		}
	}
}

// Completing the choices of a locked sheet takes the enemy's language beside the same free pick when both were open, and
// refuses the free pick once the sheet has the enemy's.
func TestCompletingChoicesJudgesTheEnemysLanguageByTheStoredSheet(t *testing.T) {
	t.Parallel()
	enemy, human := rules.LanguagePickKey(enemyType), rules.LanguagePickKey("race:human")
	tb := newChoiceTable(t)
	c := tb.openChoice(t, tb.ana, enemyRanger(rules.ScopedChoice(enemy, rules.LanguageNone)), enemyRanger())
	spoken := tb.openChoice(t, tb.caio, enemyRanger(rules.ScopedChoice(enemy, "language:giant")), enemyRanger(rules.ScopedChoice(enemy, "language:giant")))
	tb.h.lockSheets(tb.campaign)
	c = tb.ana.get(t, tb.campaign, c.GetId())
	if _, err := tb.complete(tb.ana, c, pick(enemy, "language:giant"), pick(human, "language:giant")); err != nil {
		t.Errorf("completing both open choices: %v", err)
	}
	spoken = tb.caio.get(t, tb.campaign, spoken.GetId())
	_, err := tb.complete(tb.caio, spoken, pick(human, "language:giant"))
	choiceRefusal(t, "completing with a language the enemy gave", err)
}
