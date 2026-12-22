package advantage

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

func TestAutoFail(t *testing.T) {
	t.Parallel()
	const paralyzed, stunned, unconscious, petrified = "condition:paralyzed", "condition:stunned", "condition:unconscious", "condition:petrified"
	names := map[string]string{paralyzed: "Paralisado", stunned: "Atordoado", unconscious: "Inconsciente", petrified: "Petrificado"}
	hiding := func(keys ...string) func(combat.Source) bool {
		return func(src combat.Source) bool { return slices.Contains(keys, src.Condition) }
	}
	for name, tc := range map[string]struct {
		conditions []string
		ability    string
		down       bool
		hidden     []string
		master     string
		player     string
	}{
		"no condition":                 {ability: "dex"},
		"a save that rolls":            {conditions: []string{paralyzed}, ability: "wis"},
		"one condition":                {conditions: []string{stunned}, ability: "str", master: "Atordoado", player: "Atordoado"},
		"0 hit points alone":           {down: true, ability: "dex", master: "A 0 pontos de vida", player: "A 0 pontos de vida"},
		"paralyzed at 0":               {conditions: []string{paralyzed}, down: true, ability: "dex", master: "Paralisado", player: "Paralisado"},
		"asleep at 0":                  {conditions: []string{unconscious}, down: true, ability: "dex", master: "Inconsciente", player: "Inconsciente"},
		"petrified at 0":               {conditions: []string{petrified}, down: true, ability: "dex", master: "Petrificado", player: "Petrificado"},
		"a hidden one at 0":            {conditions: []string{paralyzed}, down: true, ability: "dex", hidden: []string{paralyzed}, master: "Paralisado", player: "A 0 pontos de vida"},
		"paralyzed and stunned":        {conditions: []string{stunned, paralyzed}, ability: "dex", master: "Paralisado", player: "Paralisado"},
		"stunned and petrified":        {conditions: []string{petrified, stunned}, ability: "dex", master: "Atordoado", player: "Atordoado"},
		"stunned and unconscious":      {conditions: []string{unconscious, stunned}, ability: "dex", master: "Atordoado", player: "Atordoado"},
		"unconscious and petrified":    {conditions: []string{petrified, unconscious}, ability: "dex", master: "Inconsciente", player: "Inconsciente"},
		"a hidden one":                 {conditions: []string{paralyzed}, ability: "dex", hidden: []string{paralyzed}, master: "Paralisado", player: "Outra fonte"},
		"the one the player may read":  {conditions: []string{paralyzed, stunned}, ability: "dex", hidden: []string{paralyzed}, master: "Paralisado", player: "Atordoado"},
		"the first of two hidden ones": {conditions: []string{stunned, paralyzed}, ability: "dex", hidden: []string{paralyzed, stunned}, master: "Paralisado", player: "Outra fonte"},
	} {
		cr := Down(combat.Creature{Conditions: tc.conditions}, tc.down)
		got := AutoFail(cr, tc.ability, false, tc.down, names, hiding(tc.hidden...))
		if got.Failed() != (tc.master != "") || got.For(true) != tc.master || got.For(false) != tc.player {
			t.Errorf("%s: AutoFail = %+v, want %q for the master and %q for a player", name, got, tc.master, tc.player)
		}
		if got.Unless(true).Failed() || got.Unless(false) != got || AutoFail(cr, tc.ability, true, tc.down, names, nil).Failed() {
			t.Errorf("%s: a drawn die and an ability check draw a die", name)
		}
	}
}
