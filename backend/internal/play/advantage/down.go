package advantage

import (
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// Down is the creature as the rules read one at 0 hit points: unconscious (SRD 5.1,
// "Unconscious"), in a fight and outside one, though no condition is stored for it. Its attackers
// have advantage and it fails Strength and Dexterity saving throws (combat.AutoFailsSave). A
// creature that is not down is returned as it is.
func Down(cr combat.Creature, down bool) combat.Creature {
	if down {
		cr.Conditions = append(slices.Clone(cr.Conditions), "condition:unconscious")
	}
	return cr
}
