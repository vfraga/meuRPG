package rules

import (
	"slices"
	"testing"
)

// climb_as_walk takes no field, and as the other kinds that are written on the combatant it is for no table spell
// and no aura.
func TestClimbAsWalkModifier(t *testing.T) {
	t.Parallel()
	if err := checkModifier(EffectModifier{Kind: ModifierClimbAsWalk}); err != nil {
		t.Errorf("checkModifier() error = %v", err)
	}
	if err := checkModifier(EffectModifier{Kind: ModifierClimbAsWalk, Value: 10}); err == nil {
		t.Error("a climb_as_walk with a value was accepted")
	}
	if !slices.Contains(auraRefusedKinds, ModifierClimbAsWalk) || !slices.Contains(refusedForTableSpell, ModifierClimbAsWalk) {
		t.Error("an aura and a table spell must not give climb_as_walk")
	}
	want := []string{"Escalada igual ao deslocamento"}
	if got := EffectTagsPT([]EffectModifier{{Kind: ModifierClimbAsWalk}}); !slices.Equal(got, want) {
		t.Errorf("EffectTagsPT() = %q, want %q", got, want)
	}
}
