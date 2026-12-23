package reach

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// A known stat block reaches as far as its longest melee attack, reach weapons apart, whatever the sheet says.
func TestNaturalForAKnownStatBlock(t *testing.T) {
	t.Parallel()
	content, err := rules.LoadSRD()
	if err != nil {
		t.Fatalf("LoadSRD() error = %v", err)
	}
	// A sheet that would say 25 ft, so that a case passes only when the stat block is read.
	sheet := link.Sheet{Attacks: []link.Attack{{Name: "Garra", Melee: true, ReachFt: 25}}}
	for key, want := range map[string]int{
		"monster:roper":         50,
		"monster:tarrasque":     20,
		"monster:giant-octopus": 15,
		"monster:bearded-devil": 5,  // its glaive apart
		"monster:oni":           5,  // its glaive apart
		"monster:balor":         10, // its whip apart, its longsword counts
		"monster:centaur":       5,  // its pike apart
		"monster:shrieker":      5,  // no attack
		"monster:no-such":       25, // not known: the sheet's
		"":                      25,
	} {
		if got := NaturalFor(content, key, sheet); got != want {
			t.Errorf("NaturalFor(%q) = %d, want %d", key, got, want)
		}
	}
}

func TestPlanReach(t *testing.T) {
	t.Parallel()
	action := func(name string, at *rules.ActionAttack) rules.ActionPlan {
		return rules.ActionPlan{Key: "monster:x#" + name, Name: name, Attack: at}
	}
	for name, tc := range map[string]struct {
		actions []rules.ActionPlan
		want    int
	}{
		"no action":    {nil, 5},
		"no attack":    {[]rules.ActionPlan{action("Howl", nil)}, 5},
		"ranged only":  {[]rules.ActionPlan{action("Spit", &rules.ActionAttack{RangeFt: 60, LongRangeFt: 120})}, 5},
		"thrown":       {[]rules.ActionPlan{action("Javelin", &rules.ActionAttack{Melee: true, ReachFt: 5, RangeFt: 30, LongRangeFt: 120})}, 5},
		"the longest":  {[]rules.ActionPlan{action("Bite", &rules.ActionAttack{Melee: true, ReachFt: 5}), action("Tail", &rules.ActionAttack{Melee: true, ReachFt: 15})}, 15},
		"reach weapon": {[]rules.ActionPlan{action("Halberd", &rules.ActionAttack{Melee: true, ReachFt: 10})}, 5},
	} {
		if got := planReach(&rules.MonsterPlan{Actions: tc.actions}); got != tc.want {
			t.Errorf("%s: planReach() = %d, want %d", name, got, tc.want)
		}
	}
}
