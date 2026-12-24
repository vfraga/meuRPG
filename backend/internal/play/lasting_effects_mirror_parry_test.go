package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Parry answers a hit on the creature: an attack sent to a duplicate does not hit it.

func (a *armed) duplicatesOf(t *testing.T, label string) int32 {
	t.Helper()
	for _, m := range cardOf(t, byLabel(t, a.get(t, a.master), label), mirrorKey).GetModifiers() {
		if m.GetKind() == playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_DUPLICATES {
			return m.GetValue()
		}
	}
	return 0
}

// parryDuplicate is Toren's hit on the Knight with duplicates: whether the master is asked, the duplicates' d20 and
// whether a duplicate takes the attack.
type parryDuplicate struct {
	name        string
	ask, struck bool
	die         int32
}

func TestParryDoesNotAnswerAnAttackThatADuplicateTakes(t *testing.T) {
	t.Parallel()
	for _, tc := range []parryDuplicate{
		{"asked, a duplicate takes it", true, true, 20},
		{"asked, the creature takes it", true, false, 2},
		{"automatic, a duplicate takes it", false, true, 20},
		{"automatic, the creature takes it", false, false, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e := autoParryFight(t, knightKey, knight)
			a.setParryAsk(t, e, knight, tc.ask)
			a.mustAddEffect(t, e, mirrorKey, []string{knight}, nil)
			hit := a.mustAttack(t, a.caio, e, "Toren", battleaxe, knight, typedBoth(tc.die, knightHit))
			a.wantParryFor(t, tc)
			left := int32(3)
			if tc.struck {
				left = 2
				if hit.GetPendingDamage() != nil {
					t.Errorf("the attack opened damage %v, want none", hit.GetPendingDamage())
				}
			}
			if got := a.duplicatesOf(t, knight); got != left {
				t.Errorf("%d duplicates left, want %d", got, left)
			}
		})
	}
}

// wantParryFor checks Parry answered the creature's own hit, by the master's window or on its own, and no other.
func (a *armed) wantParryFor(t *testing.T, tc parryDuplicate) {
	t.Helper()
	asked, used := a.windowOf(t, a.master, parryKind) != nil, a.reactionUsedBy(t, knight)
	if asked != (tc.ask && !tc.struck) || used != (!tc.ask && !tc.struck) {
		t.Errorf("asked %v, reaction used %v on %q", asked, used, tc.name)
	}
}
