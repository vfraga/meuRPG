package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Which conditions the ward keeps off its bearer: charmed and frightened, from the six kinds.

type wardCondition struct{ monster, action, condition string }

// failAgainst has the warded Toren fail the save of the creature's action.
func failAgainst(t *testing.T, tc wardCondition) (*armed, *playv1.Encounter, *playv1.UseCreatureActionResponse) {
	t.Helper()
	a, e, foe := wardFight(t, newWarders(t), "monster:"+tc.monster, "Toren")
	a.h.roller.queue(1, 1, 1)
	res := a.mustUseAction(t, a.master, e, foe, "monster:"+tc.monster+"#"+tc.action, []string{"Toren"})
	target := hitOn(res, a.id(t, "Toren"))
	if target.GetSave().GetOutcome() != playv1.SaveOutcome_SAVE_OUTCOME_FAILED || res.GetResult().GetConditionKey() != tc.condition {
		t.Fatalf("fixture: save %v, condition %q; want a failed save of %q", target.GetSave().GetOutcome(), res.GetResult().GetConditionKey(), tc.condition)
	}
	return a, e, res
}

func TestProtectionKeepsCharmAndFearOfTheSixKindsOff(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]wardCondition{
		"undead frightens":  {"mummy", "dreadful-glare", "condition:frightened"},
		"fiend frightens":   {"quasit", "scare", "condition:frightened"},
		"fey charms":        {"dryad", "fey-charm", "condition:charmed"},
		"aberration charms": {"aboleth", "enslave", "condition:charmed"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, res := failAgainst(t, tc)
			toren := a.id(t, "Toren")
			if hitOn(res, toren).GetConditionApplied() || hasCondition(a.get(t, a.master), t, "Toren", tc.condition) {
				t.Errorf("the bearer got %s from the %s", tc.condition, tc.monster)
			}
			for who, u := range map[string]*user{"the master": a.master, "the bearer's player": a.caio} {
				if ids := lastCreatureLine(t, a.log(t, u, e)).GetConditionTargetIds(); slices.Contains(ids, toren) {
					t.Errorf("%s reads in the log that the bearer got the condition: %v", who, ids)
				}
			}
		})
	}
}

// Creatures of other kinds charm and frighten the bearer, and the six give their other conditions.
// Each fight has the card (wardFight stops without it).
func TestProtectionLetsTheOtherConditionsLand(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]wardCondition{
		"monstrosity frightens": {"androsphinx", "first-roar", "condition:frightened"},
		"monstrosity charms":    {"harpy", "luring-song", "condition:charmed"},
		"aberration stuns":      {"otyugh", "tentacle-slam", "condition:stunned"},
		"fiend poisons":         {"vrock", "spores", "condition:poisoned"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, _, res := failAgainst(t, tc)
			if !hitOn(res, a.id(t, "Toren")).GetConditionApplied() || !hasCondition(a.get(t, a.master), t, "Toren", tc.condition) {
				t.Errorf("the bearer did not get %s from the %s", tc.condition, tc.monster)
			}
		})
	}
}

// What the master marks by hand lands whatever the ward says.
func TestProtectionDoesNotStopTheConditionsTheMasterMarks(t *testing.T) {
	t.Parallel()
	a, e, _ := wardFight(t, newWarders(t), "monster:mummy", "Toren")
	a.setConditions(t, e, "Toren", "condition:charmed", "condition:frightened")
	got := a.get(t, a.master)
	for _, key := range []string{"condition:charmed", "condition:frightened"} {
		if !hasCondition(got, t, "Toren", key) {
			t.Errorf("the master's %s did not land", key)
		}
	}
}
