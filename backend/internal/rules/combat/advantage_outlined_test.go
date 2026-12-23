package combat

import (
	"slices"
	"testing"
)

// Faerie Fire (SRD 5.1): an outlined creature gets nothing from being invisible, so it has no
// invisible-attacker advantage and a dodging target sees it (#1402).
func TestAnOutlinedCreatureGetsNothingFromBeingInvisible(t *testing.T) {
	t.Parallel()
	invisible := []string{"condition:invisible"}
	unseen := kinds(AttackMode(AttackScene{
		ReachFt: 5, AttackerUnseen: true, TargetUnseen: true,
		Attacker: Creature{Conditions: invisible, Outlined: true}, Target: Creature{Conditions: invisible, Outlined: true},
	}).Sources)
	if !slices.Contains(unseen, SourceUnseenAttacker) || !slices.Contains(unseen, SourceUnseenTarget) {
		t.Errorf("sources = %v, want a hide to count for an outlined creature, attacker and target", unseen)
	}
	tests := []struct {
		name               string
		outlined           bool
		wantUnseenAttacker bool // the invisible-attacker source
		wantDodge          bool // the Dodge's disadvantage
	}{
		{name: "plain invisible", wantUnseenAttacker: true},
		{name: "invisible and outlined", outlined: true, wantDodge: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := kinds(AttackMode(AttackScene{
				ReachFt:  5,
				Attacker: Creature{Conditions: invisible, Outlined: tt.outlined},
				Target:   Creature{Dodging: true},
			}).Sources)
			if slices.Contains(got, SourceInvisibleAttacker) != tt.wantUnseenAttacker || slices.Contains(got, SourceDodgingTarget) != tt.wantDodge {
				t.Errorf("sources = %v, want invisible attacker %v and dodge %v", got, tt.wantUnseenAttacker, tt.wantDodge)
			}
		})
	}
}
