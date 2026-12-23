package combat

import "testing"

func TestPoolSkip(t *testing.T) {
	t.Parallel()
	all := PoolFacts{CreatureType: "undead", CharmImmune: true, FeyAncestry: "words", CannotSee: true}
	tests := []struct {
		name, spell string
		facts       PoolFacts
		why         string
		owner       bool
	}{
		{"sleep, a plain creature", "spell:sleep", PoolFacts{CreatureType: "humanoid", CannotSee: true}, "", false},
		{"sleep, undead first", "spell:sleep", all, PoolWhyUndead, false},
		{"sleep, the charm immune", "spell:sleep", PoolFacts{CharmImmune: true, FeyAncestry: "words"}, PoolWhyCharmImmune, false},
		{"sleep, Fey Ancestry is the player's too", "spell:sleep", PoolFacts{FeyAncestry: "words"}, "words", true},
		{"color spray, who cannot see", "spell:color-spray", PoolFacts{CannotSee: true}, PoolWhyCannotSee, false},
		{"color spray asks nothing of Sleep's", "spell:color-spray", PoolFacts{CreatureType: "undead", CharmImmune: true, FeyAncestry: "words"}, "", false},
		{"another spell", "spell:other", all, "", false},
	}
	for _, tt := range tests {
		if why, owner := PoolSkip(tt.spell, tt.facts); why != tt.why || owner != tt.owner {
			t.Errorf("%s: PoolSkip = %q, %v; want %q, %v", tt.name, why, owner, tt.why, tt.owner)
		}
	}
}

func TestResolvePoolPassesOverTheSkipped(t *testing.T) {
	t.Parallel()
	steps := ResolvePool(10, []HPCreature{{HP: 8}, {HP: 5, Skip: true}})
	if first := steps[0]; first.Affected || first.Reason != PoolSkipped || first.Left != 10 {
		t.Errorf("the skipped creature = %+v, want skipped with the pool whole", first)
	}
	if second := steps[1]; !second.Affected || second.Left != 2 {
		t.Errorf("the other creature = %+v, want affected with 2 left", second)
	}
}
