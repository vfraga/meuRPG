package play

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The warning before a move (RN-10, RN-20): what a player reads in GetMoveOptions is worked out from
// what that player sees, so it says nothing of the reactor's senses, of a hide that worked or of the
// mover's invisibility. The master's warning is exact. These tests need the database
// (MEURPG_TEST_DATABASE_URL). Pensantus (a gnome, darkvision) walks in the dark beside one NPC.

// warnedSquares are the squares a move warns about, with how many reactors, as u reads them.
func (c *cave) warnedSquares(t *testing.T, u *user) string {
	t.Helper()
	opts, err := c.options(t, u, "Pensantus")
	if err != nil {
		t.Fatalf("GetMoveOptions(Pensantus) error = %v", err)
	}
	var out []string
	for _, r := range opts.GetReachable() {
		if n := len(r.GetProvokesReactorIds()); n > 0 {
			out = append(out, fmt.Sprintf("%d,%d:%d", r.GetCol(), r.GetRow(), n))
		}
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

// warnings is one fight's warnings, player's and master's, with the mover plain, hidden from the
// reactor and invisible.
type warnings struct{ player, master [3]string }

// warningsBeside reads them beside a bestiary NPC the player sees.
func warningsBeside(t *testing.T, key string) warnings {
	t.Helper()
	f := darkCave(t, newCave(t))
	e := f.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: f.bestiaryNPC(t, key, "Vigia").GetId()}},
		npcRolls: []int{2},
		players:  map[string]int32{"Pensantus": 20, "Toren": 5, "Brisa": 1},
		reveal:   []string{"Vigia"},
		at:       map[string][2]int32{"Pensantus": {6, 7}, "Toren": {2, 7}, "Brisa": {3, 7}, "Vigia": {7, 7}},
	})
	if got := npcLabels(f.get(t, f.ana)); !slices.Contains(got, "Vigia") {
		t.Fatalf("Pensantus's player sees %v, want the NPC beside them", got)
	}
	var w warnings
	read := func(i int) {
		w.player[i], w.master[i] = f.warnedSquares(t, f.ana), f.warnedSquares(t, f.master)
	}
	read(0)
	f.hidFrom(t, e, "Pensantus", "Vigia", false)
	read(1)
	f.execSQL(t, `DELETE FROM combat_hiding WHERE hider_id = $1`, f.id(t, "Pensantus"))
	f.setConditions(t, e, "Pensantus", "condition:invisible")
	read(2)
	return w
}

// The same move in six worlds: a reactor that senses the mover or does not, and a mover plain, hidden
// or invisible. The player reads one warning.
func TestRN20_ThePlayersWarningSaysNothingOfSensesHidesOrInvisibility(t *testing.T) {
	t.Parallel()
	sees, blind := warningsBeside(t, "monster:orc"), warningsBeside(t, "monster:bandit")
	want := sees.player[0]
	if want == "" {
		t.Fatal("the player is warned of no square: the positive control found nothing")
	}
	for i, world := range []string{"plain", "hidden", "invisible"} {
		if sees.player[i] != want || blind.player[i] != want {
			t.Errorf("%s: the player reads %q beside a reactor that sees and %q beside one that does not, want %q", world, sees.player[i], blind.player[i], want)
		}
	}
	// The master's is exact: only the reactor that sees a mover it can notice.
	if sees.master[0] == "" || sees.master[1] != "" || sees.master[2] != "" {
		t.Errorf("the master beside the orc reads %q, want a warning for the plain mover only", sees.master)
	}
	if blind.master != ([3]string{}) {
		t.Errorf("the master beside the bandit reads %q, want none: it does not see in the dark", blind.master)
	}
}
