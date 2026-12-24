package latejoin

import (
	"testing"
	"time"
)

func TestFirstTurnOfOneThatRolledInARunningFight(t *testing.T) {
	t.Parallel()
	// The roll was in round 2; the combatant's group is the third of the order (place 2).
	for name, tc := range map[string]struct {
		ahead  bool
		round  int32
		turn   int
		inTurn bool
		want   int32
	}{
		"its place is still to come":             {true, 2, 0, false, ThisRound},
		"its turn has begun":                     {true, 2, 2, true, NoFirstTurn},
		"its place went by after its turn":       {true, 2, 3, false, NoFirstTurn},
		"a later round, its turn long gone":      {true, 3, 0, false, NoFirstTurn},
		"its place had passed":                   {false, 2, 3, false, NextRound},
		"tied with the group on turn":            {false, 2, 2, false, NextRound},
		"next becomes this when the round turns": {false, 3, 0, false, ThisRound},
		"its turn begins in the next round":      {false, 3, 2, true, NoFirstTurn},
		"it does not come back":                  {false, 4, 0, false, NoFirstTurn},
		"nobody on turn":                         {true, 2, -1, false, ThisRound},
	} {
		m := Mark{Came: Came{Ahead: tc.ahead}, Round: 2}
		if got := m.First(tc.round, 2, tc.turn, tc.inTurn); got != tc.want {
			t.Errorf("%s: First() = %d, want %d", name, got, tc.want)
		}
	}
}

func TestMarksKeepTheNewestRollOfEachCombatant(t *testing.T) {
	t.Parallel()
	got, err := Marks([][]byte{
		[]byte(`{"round":3,"late_roll":{"came":[{"id":"a","ahead":true}]}}`),
		[]byte(`{"round":2,"late_roll":{"came":[{"id":"a"},{"id":"b"}]}}`),
		[]byte(`{"round":1,"came":[{"id":"c","ahead":true}]}`), // the roll started a turn
	})
	if err != nil || len(got) != 3 || got["c"].Round != 1 || !got["c"].Ahead || got["a"].Round != 3 || !got["a"].Ahead || got["b"].Round != 2 || got["b"].Ahead {
		t.Errorf("Marks() = %v, %v", got, err)
	}
}

func TestCameLateOnlyAfterTheFightStarted(t *testing.T) {
	t.Parallel()
	started := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for name, tc := range map[string]struct {
		created time.Time
		started *time.Time
		want    bool
	}{
		"made at the setup":         {started.Add(-time.Microsecond), &started, false},
		"made as the fight started": {started, &started, false},
		"made after it started":     {started.Add(time.Microsecond), &started, true},
		"the fight has not started": {started, nil, false},
	} {
		if got := CameLate(tc.created, tc.started); got != tc.want {
			t.Errorf("%s: CameLate() = %v, want %v", name, got, tc.want)
		}
	}
}

func TestInTurns(t *testing.T) {
	type member struct {
		id     string
		onTurn bool
	}
	seat := func(m member) (string, bool) { return m.id, m.onTurn }
	groups := [][]member{{{id: "a"}}, {{id: "b", onTurn: true}, {id: "c"}}, {{id: "d"}}}
	for _, tc := range []struct {
		name       string
		groups     [][]member
		id         string
		mine, turn int
		who        string
	}{
		{"before the turn", groups, "a", 0, 1, "a"},
		{"in the group on turn", groups, "c", 1, 1, "c"},
		{"after the turn", groups, "d", 2, 1, "d"},
		{"in no group", groups, "x", 0, 1, ""},
		{"nobody on turn", [][]member{{{id: "a"}}, {{id: "b"}}}, "b", 1, -1, "b"},
		{"no group", nil, "a", 0, -1, ""},
	} {
		mine, turn, who := InTurns(tc.groups, tc.id, seat)
		if mine != tc.mine || turn != tc.turn || who.id != tc.who {
			t.Errorf("%s: InTurns = %d, %d, %q; want %d, %d, %q", tc.name, mine, turn, who.id, tc.mine, tc.turn, tc.who)
		}
	}
}
