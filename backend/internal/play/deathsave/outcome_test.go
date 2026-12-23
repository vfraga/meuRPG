package deathsave

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

func TestOutcomeOf(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		face, bonus int
		want        string
		failed      bool
	}{
		{20, 0, Revived, false},
		{1, 4, Critical, true},
		{10, 0, Success, false},
		{9, 0, Failure, true},
		{7, 3, Success, false},
	} {
		if got := OutcomeOf(c.face, c.bonus); got != c.want || Failed(got) != c.failed {
			t.Errorf("OutcomeOf(%d, %d) = %q, want %q", c.face, c.bonus, got, c.want)
		}
		if ToProto[OutcomeOf(c.face, c.bonus)] == 0 {
			t.Errorf("OutcomeOf(%d, %d) has no API value", c.face, c.bonus)
		}
	}
}

func TestRolledMode(t *testing.T) {
	t.Parallel()
	lower := []combat.Source{{Kind: combat.SourceExhaustionSave, Effect: combat.ModeDisadvantage}}
	for name, c := range map[string]struct {
		faces   []int
		counted int
		now     []combat.Source
		mode    combat.RollMode
		sources []combat.Source
	}{
		"one die, the circumstances now roll two": {[]int{15}, 0, lower, combat.ModeNormal, nil},
		"two dice, the circumstances roll two":    {[]int{15, 4}, 1, lower, combat.ModeDisadvantage, lower},
		"two dice, the lower counted, none now":   {[]int{15, 4}, 1, nil, combat.ModeDisadvantage, nil},
		"two dice, the higher counted, none now":  {[]int{15, 4}, 0, nil, combat.ModeAdvantage, nil},
	} {
		mode, sources := RolledMode(c.faces, c.counted, c.now)
		if mode != c.mode || !slices.Equal(sources, c.sources) {
			t.Errorf("%s: RolledMode = %v, %v; want %v, %v", name, mode, sources, c.mode, c.sources)
		}
	}
}

func TestANaturalTwentyUnderNoHealingIsOneSuccess(t *testing.T) {
	t.Parallel()
	r, outcome := Settle(20, 0, 0, 0, true)
	if outcome != Success || r.Successes != 1 || r.Failures != 0 || r.HP != 0 {
		t.Errorf("under no healing = %+v %s, want one success", r, outcome)
	}
	if r, outcome = Settle(20, 0, 0, 0, false); outcome != Revived || r.HP != 1 {
		t.Errorf("without it = %+v %s, want revived with 1", r, outcome)
	}
}
