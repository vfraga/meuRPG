package reach

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

func TestCoverMarkKey(t *testing.T) {
	t.Parallel()
	if got, ok := CoverMarkKey(playv1.CoverDegree_COVER_DEGREE_THREE_QUARTERS); !ok || got != "three_quarters" {
		t.Errorf("CoverMarkKey() = %q, %v", got, ok)
	}
	if _, ok := CoverMarkKey(playv1.CoverDegree_COVER_DEGREE_UNSPECIFIED); ok {
		t.Error("CoverMarkKey(unspecified) is a mark")
	}
}
