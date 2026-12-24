package moving

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// MoveBlockedWhy are the words of a move's generic refusal, which names no creature.
const MoveBlockedWhy = "a wall, a column or a squeeze is in the way"

// Stop is why the straight move mv, blocked, cannot be made, to being the space it would end with: the reason, its words
// and the space_squares of the refusal, given only when told, and only of an occupied end.
func Stop(mv grid.Move, occ grid.OccupantMap, to grid.Space, told bool) (playv1.EncounterBlockedReason, string, int32) {
	if mv.By != grid.StopOccupied {
		return playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_MOVE_BLOCKED, MoveBlockedWhy, 0
	}
	if !to.Any(occ.Has) {
		return playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ENEMY_IN_THE_WAY, "an enemy is in the way", 0
	}
	var side int32
	if told && to.Side > 1 {
		side = conv.Int32(to.Side)
	}
	return playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_SQUARE_OCCUPIED, "another combatant is on that square", side
}
