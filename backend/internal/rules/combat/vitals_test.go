package combat

import "testing"

// TestApplyTempHP: temporary hit points do not stack, the creature keeps the larger
// (SRD 5.1, "Temporary Hit Points").
func TestApplyTempHP(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                 string
		current, amount      int
		wantTemp, wantGained int
	}{
		{"none yet", 0, 5, 5, 5},
		{"a larger amount replaces", 3, 5, 5, 2},
		{"a smaller amount changes nothing", 8, 5, 8, 0},
		{"an equal amount changes nothing", 5, 5, 5, 0},
		{"a negative amount counts as 0", 4, -2, 4, 0},
		{"nothing given", 0, 0, 0, 0},
	} {
		got := ApplyTempHP(tc.current, tc.amount)
		if got.TempHP != tc.wantTemp || got.Gained != tc.wantGained {
			t.Errorf("%s: ApplyTempHP(%d, %d) = %+v, want %d and %d gained", tc.name, tc.current, tc.amount, got, tc.wantTemp, tc.wantGained)
		}
	}
}

// At 0 hit points the temporary hit points still take the damage first: what is left over is the Excess.
func TestApplyDamageAtZeroLeavesWhatGetsThroughAsExcess(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ temp, amount, absorbed, left, excess int }{
		{5, 3, 3, 2, 0}, {5, 5, 5, 0, 0}, {5, 8, 5, 0, 3}, {0, 4, 0, 0, 4}, {5, 0, 0, 5, 0},
	} {
		r := ApplyDamage(0, c.temp, c.amount)
		if r.Absorbed != c.absorbed || r.TempHP != c.left || r.Excess != c.excess || r.HP != 0 || r.FellToZero {
			t.Errorf("ApplyDamage(0, %d, %d) = %+v", c.temp, c.amount, r)
		}
	}
}

func TestKillsOutrightWhenWhatIsLeftReachesTheMaximum(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		hp, temp, amount, maxHP int
		want                    bool
	}{
		{5, 0, 17, 12, true},
		{5, 0, 16, 12, false},
		{0, 0, 12, 12, true},
		{0, 5, 16, 12, false},
		{0, 5, 17, 12, true},
		{5, 3, 20, 12, true},
		{5, 0, 100, 0, false},
	} {
		if got := KillsOutright(ApplyDamage(c.hp, c.temp, c.amount), c.maxHP); got != c.want {
			t.Errorf("hp %d, temp %d, amount %d, maximum %d: kills = %v, want %v", c.hp, c.temp, c.amount, c.maxHP, got, c.want)
		}
	}
	if got := KillAmount(5, 3, 12); got != 20 {
		t.Errorf("KillAmount(5, 3, 12) = %d, want 20", got)
	}
}

func TestDamageAtZero(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		successes, failures int
		critical, kills     bool
		wantS, wantF, added int
	}{
		"one failure":            {1, 1, false, false, 1, 2, 1},
		"critical":               {0, 0, true, false, 0, 2, 2},
		"stable starts over":     {3, 0, false, false, 0, 1, 1},
		"instant death":          {2, 1, false, true, 0, 3, 2},
		"instant death, stable":  {3, 0, false, true, 0, 3, 3},
		"instant death, at none": {0, 0, true, true, 0, 3, 3},
	} {
		r, added := DamageAtZero(c.successes, c.failures, c.critical, c.kills)
		if r.Successes != c.wantS || r.Failures != c.wantF || added != c.added {
			t.Errorf("%s: DamageAtZero = %d successes, %d failures, %d added; want %d, %d and %d", name, r.Successes, r.Failures, added, c.wantS, c.wantF, c.added)
		}
	}
}

// Three death save failures are death at 0 hit points or at exhaustion 6, and not otherwise.
func TestDeadByFailures(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                     string
		failures, hp, exhaustion int
		want                     bool
	}{
		{"three at 0", 3, 0, 0, true},
		{"two at 0", 2, 0, 0, false},
		{"three above 0", 3, 5, 0, false},
		{"three above 0, exhaustion 6", 3, 5, 6, true},
		{"three above 0, exhaustion 5", 3, 5, 5, false},
	} {
		if got := DeadByFailures(tc.failures, tc.hp, tc.exhaustion); got != tc.want {
			t.Errorf("%s: DeadByFailures = %v, want %v", tc.name, got, tc.want)
		}
	}
}
