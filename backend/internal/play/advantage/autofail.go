package advantage

import (
	"cmp"
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// Failure is why a saving throw fails with no die (SRD 5.1, Conditions): the zero value is no
// failure. A roll keeps it, so every later read follows the same rule about what a player may read.
type Failure struct {
	Reason string `json:"reason"` // the master's
	// Shown is the player's reason when it is another: the first one they may read.
	Shown string `json:"shown,omitempty"`
	// Hidden says every reason comes from effects the master hides (RN-10).
	Hidden bool `json:"hidden,omitempty"`
}

// failingConditions are the conditions that fail a saving throw, in the order one is named when a
// creature has more than one. 0 hit points comes after all of them.
var failingConditions = []string{"condition:paralyzed", "condition:stunned", "condition:unconscious", "condition:petrified"}

// atZero is the reason of a creature at 0 hit points.
const atZero = "A 0 pontos de vida"

// AutoFail says whether and why the creature fails a save of the ability with no die
// (combat.AutoFailsSave decides it; an ability check never fails this way). The reason is the first in the order above that the
// reader may read. down says the creature is at 0 hit points: the unconsciousness Down added is that, and never "Inconsciente".
// names are the conditions' Portuguese names; hide says which sources a player may not read.
func AutoFail(cr combat.Creature, ability string, check, down bool, names map[string]string, hide func(combat.Source) bool) Failure {
	if check || !combat.AutoFailsSave(cr, ability) {
		return Failure{}
	}
	own := cr.Conditions
	if i := slices.Index(own, "condition:unconscious"); down && i >= 0 {
		own = slices.Delete(slices.Clone(own), i, i+1)
	}
	var master, player string
	for _, key := range failingConditions {
		if !slices.Contains(own, key) {
			continue
		}
		master = cmp.Or(master, names[key])
		if hide == nil || !hide(combat.Source{Condition: key}) {
			player = cmp.Or(player, names[key])
		}
	}
	if down {
		master, player = cmp.Or(master, atZero), cmp.Or(player, atZero)
	}
	switch player {
	case master:
		return Failure{Reason: master}
	case "":
		return Failure{Reason: master, Hidden: true}
	}
	return Failure{Reason: master, Shown: player}
}

// Failed says the save fails with no die.
func (f Failure) Failed() bool { return f.Reason != "" }

// Unless is no failure when a d20 was already drawn and held for an answer: that die stands.
func (f Failure) Unless(drawn bool) Failure {
	if drawn {
		return Failure{}
	}
	return f
}

// For is the reason as the reader reads it: a player reads "Outra fonte" for a hidden one.
func (f Failure) For(master bool) string {
	if f.Hidden && !master {
		return "Outra fonte"
	}
	if !master {
		return cmp.Or(f.Shown, f.Reason)
	}
	return f.Reason
}
