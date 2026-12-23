package rules

import (
	"maps"
	"testing"
)

// The distance of every SRD action that asks a saving throw and picks its targets (ActionPlan.RangeFt), as its text gives
// it, and why each of the others has none.
func TestActionRangesFollowTheSRDText(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	want := map[string]int{
		"monster:aboleth#enslave":           30,
		"monster:dryad#fey-charm":           30,
		"monster:ghost#horrifying-visage":   60, // a radius the area reader misses ("each non-undead creature"): who in it sees the ghost is the master's call
		"monster:ghost#possession":          5,
		"monster:kraken#lightning-storm":    120,
		"monster:mummy#dreadful-glare":      60,
		"monster:mummy-lord#dreadful-glare": 60,
		"monster:quasit#scare":              20,
		"monster:rust-monster#antennae":     5, // to the object, which the creature targeted wears or carries
		"monster:sea-hag#death-glare":       30,
		"monster:stone-golem#slow":          10,
		"monster:succubus-incubus#charm":    30,
		"monster:vampire-bat#charm":         30,
		"monster:vampire-vampire#charm":     30,
	}
	got := map[string]int{}
	for _, e := range mustList(t, c, CreatureFilter{}) {
		plan, ok := c.MonsterPlan(e.Key)
		if !ok {
			continue
		}
		for _, a := range plan.Actions {
			if a.RangeFt > 0 {
				got[a.Key] = a.RangeFt
			}
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("the ranges read = %v, want %v", got, want)
	}
	// Left out with a "within" of their own: it names where a creature lands or escapes to, not a target.
	for _, key := range []string{"monster:behir#swallow", "monster:remorhaz#swallow", "monster:tarrasque#swallow", "monster:gelatinous-cube#engulf"} {
		plan, ok := c.MonsterActionPlan(key)
		if !ok || plan.Kind != ActionKindSave || plan.RangeFt != 0 {
			t.Errorf("%s: plan %v, range %d; want a save action with no range", key, ok, plan.RangeFt)
		}
	}
}
