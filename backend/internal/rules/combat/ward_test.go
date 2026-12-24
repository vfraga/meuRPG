package combat

import "testing"

func TestAWardHoldsAgainstItsTypesWhateverTheAttackerSenses(t *testing.T) {
	ward := Ward{Key: "spell:protection-from-evil-and-good", Types: []string{"undead"}, Conditions: []string{"condition:frightened"}}
	for kind, want := range map[string]int{"undead": 1, "beast": 0, "": 0} {
		got := targetEffectSources(AttackScene{Attacker: Creature{Type: kind}, Target: Creature{Wards: []Ward{ward}}, AttackerNeedsNoSight: true})
		if len(got) != want {
			t.Errorf("attacker of type %q: %v, want %d source(s)", kind, got, want)
		}
	}
	if _, ok := WardKeeping([]Ward{ward}, "undead", "condition:frightened"); !ok {
		t.Error("the ward does not keep the fright of an undead off")
	}
	if _, ok := WardKeeping([]Ward{ward}, "undead", "condition:poisoned"); ok {
		t.Error("the ward keeps poison off")
	}
}
