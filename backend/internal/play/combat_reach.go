package play

import (
	"math"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/reach"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// How far an attack or a spell reaches on the grid.

// meleeReachFt is the reach of a melee attack that says none: 5 ft, the reach of a Touch spell.
const meleeReachFt = reach.TouchFt

// reachFt is how far an attack reaches: its range, its long range, or 5 ft for a melee attack that says none (reach.Attack).
func reachFt(rangeFt, longRangeFt int32) int32 {
	return reach.Attack(link.Attack{RangeFt: int(rangeFt), LongRangeFt: int(longRangeFt)}, false)
}

// distanceFt is the distance between two combatants on the grid for an attack's
// reach or a spell's range: between the nearest squares of their spaces, center to
// center, rounded down, times 5 ft (RN-21, grid.SpaceRangeFt), so a diagonal
// neighbor is 5 ft away; false when either has no square. cs are the combatants
// whose mounts count: coverPool for what a player is told or refused (RN-10).
func distanceFt(cs []playdb.Combatant, a, b playdb.Combatant) (int32, bool) {
	if !placed(a) || !placed(b) {
		return 0, false
	}
	return clamp32(grid.SpaceRangeFt(spaceOf(cs, a), spaceOf(cs, b)), 0, math.MaxInt32), true
}
