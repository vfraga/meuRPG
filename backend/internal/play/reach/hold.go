package reach

import playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"

// ListHold fills the distance of a grapple's or a shove's target on a map, and says whether the list holds it: onMap is
// false for one with no square. Past reachFt, or with no square, a player's list does not (master false); the master's
// lists the one past the reach as not eligible, and the one with no square as it is.
func ListHold(target *playv1.ContestTarget, dist int32, onMap bool, reachFt int, master bool) bool {
	if !onMap {
		return master
	}
	target.DistanceFt = dist
	if int(dist) <= reachFt {
		return true
	}
	target.Eligible, target.Reason = false, playv1.ContestTargetReason_CONTEST_TARGET_REASON_OUT_OF_REACH
	return master
}
