package play

import (
	"slices"
	"sort"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/platform/scenariotest"
)

// TestPlaySkillListMatchesTheEngine pins the closed list of skills the scenario parse accepts to the engine's map.
func TestPlaySkillListMatchesTheEngine(t *testing.T) {
	t.Parallel()
	var want []string
	for k := range skillAbilities {
		want = append(want, k)
	}
	sort.Strings(want)
	got := scenariotest.PlaySkills()
	sort.Strings(got)
	if !slices.Equal(got, want) {
		t.Errorf("the parse's skills are %v, the engine's are %v", got, want)
	}
}
