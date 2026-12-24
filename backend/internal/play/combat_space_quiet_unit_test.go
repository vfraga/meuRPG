package play

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A save kept from a cast pushes away from the space the caster stood in then: its mount's when it was riding, and its
// own when it mounted later.
func TestSpaceAKeptSavePushesFromTheSpaceOfTheCast(t *testing.T) {
	t.Parallel()
	mount := spaceFighter("mount", "large", 5, 5)
	riding := spaceFighter("caster", "medium", 5, 5)
	riding.MountedOnID = &mount.ID
	onFoot := spaceFighter("caster", "medium", 2, 2)
	for _, tc := range []struct {
		name   string
		caster playdb.Combatant
		want   grid.Space
	}{
		{"riding", riding, grid.Space{At: grid.Square{Col: 5, Row: 5}, Side: 2}},
		{"on foot", onFoot, grid.Space{At: grid.Square{Col: 2, Row: 2}, Side: 1}},
	} {
		var land quietLanding
		land.standsIn([]playdb.Combatant{mount, tc.caster}, tc.caster)
		moved := spaceFighter("mount", "large", 12, 9) // the mount is elsewhere when the master answers, the caster on it
		now := spaceFighter("caster", "medium", 12, 9)
		now.MountedOnID = &moved.ID
		if got := spaceOf([]playdb.Combatant{moved, now}, *land.stood(now)); got != tc.want {
			t.Errorf("%s: the push goes away from %v, want %v", tc.name, got, tc.want)
		}
	}
	if (&quietLanding{}).stood(onFoot) != nil {
		t.Error("a cast with no square has a space")
	}
}
