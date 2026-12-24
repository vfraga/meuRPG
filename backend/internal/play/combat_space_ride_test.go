package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Getting off a Large mount and dragging next to a creature of 2 x 2 squares (#973).

func TestSpaceDismountLandsAroundTheWholeMount(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		to     [2]int32
		inside bool
	}{
		{"(8, 7), inside the mount's space", [2]int32{8, 7}, true},
		{"(7, 8), inside the mount's space", [2]int32{7, 8}, true},
		{"(8, 8), inside the mount's space", [2]int32{8, 8}, true},
		{"(9, 7), next to the far side", [2]int32{9, 7}, false},
		{"(9, 9), next to the far corner", [2]int32{9, 9}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			c.spaceFight(t)
			c.steed(t) // the ogre on (7, 7) covers (7..8, 7..8)
			c.mustMount(t, c.caio, "Toren", "Ogro")
			c.nextTurnOf(t, "Toren")
			_, err := c.dismountAs(t, c.caio, "Toren", tc.to[0], tc.to[1])
			if tc.inside {
				wantBlockedBy(t, "a dismount inside the mount's space", err, reasonNoRoom)
			} else if err != nil {
				t.Errorf("a dismount onto %v error = %v, want it accepted", tc.to, err)
			}
		})
	}
}

func TestSpaceADraggedCreatureNeverEndsInTheOgre(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	// The Goblin, made Large and an ally, stands on (2, 1) and covers (2..3, 1..2): Toren walks through it, and the
	// Hobgoblin would be left on (3, 1), its (c+1, r).
	c := dragFight(t, a, arenaPlan{at: map[string][2]int32{"Goblin": {2, 1}}})
	c.execSQL(t, `UPDATE combatants SET size = 'large', side = 'party' WHERE id = $1`, c.id(t, "Goblin"))
	c.execSQL(t, `UPDATE combatants SET speed_ft = 120 WHERE id = $1`, c.id(t, "Toren"))
	_, err := c.moveTo(t, a.caio, "Toren", 3, 0)
	wantContestBlocked(t, "dragging into the ogre", err, playv1.ContestBlockedReason_CONTEST_BLOCKED_REASON_NO_ROOM_TO_DRAG)
}
