package reach

import playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"

// CoverMarkKey is a cover as the table stores the master's mark, and false for
// UNSPECIFIED (not a cover).
func CoverMarkKey(c playv1.CoverDegree) (string, bool) {
	switch c {
	case playv1.CoverDegree_COVER_DEGREE_NONE:
		return "none", true
	case playv1.CoverDegree_COVER_DEGREE_HALF:
		return "half", true
	case playv1.CoverDegree_COVER_DEGREE_THREE_QUARTERS:
		return "three_quarters", true
	case playv1.CoverDegree_COVER_DEGREE_TOTAL:
		return "total", true
	}
	return "", false
}
