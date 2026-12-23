// Package rollbonus is the fixed bonuses effects add to a roll: their sum and the sources of the roll that show them.
package rollbonus

import (
	"fmt"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/damagesteps"
)

// Bonus is a fixed bonus an effect adds to a roll.
type Bonus struct {
	Key    string
	Value  int
	Hidden bool
	// OwnerOnly says only the master and the character's player read the effect (RN-10).
	OwnerOnly bool
}

// Total is what the bonuses add up to.
func Total(bonuses []Bonus) int {
	n := 0
	for _, b := range bonuses {
		n += b.Value
	}
	return n
}

// Sources writes the bonuses as sources of the roll ("Bênção +1"). What an effect the master
// hides, or that only the creature's player reads when the reader is not that player (owns), gives
// "Outra fonte" to a player; the master reads the name.
func Sources(bonuses []Bonus, names func(string) string, master, owns bool) []*playv1.AdvantageSource {
	var out []*playv1.AdvantageSource
	for _, b := range bonuses {
		name := names(b.Key)
		if (b.Hidden || (b.OwnerOnly && !owns)) && !master {
			name = damagesteps.OtherSource
		}
		out = append(out, &playv1.AdvantageSource{
			Kind: playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_EFFECT_DIE, TextPt: fmt.Sprintf("%s %+d", name, b.Value),
		})
	}
	return out
}
