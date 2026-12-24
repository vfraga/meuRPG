package play

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/zonedef"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Stinking Cloud and a creature of 2 x 2 squares (#973).

// A zone that takes a creature wholly inside needs every square on the grid; any other, one square.
func TestSpaceZoneWhollyNeedsEverySquare(t *testing.T) {
	t.Parallel()
	ogre := spaceFighter("ogre", "large", 2, 2)
	board := grid.Grid{Columns: 10, Rows: 10}
	half := &zone{}
	half.setSquares([]grid.Square{{Col: 2, Row: 2}, {Col: 2, Row: 3}})
	all := &zone{}
	all.setSquares((grid.Space{At: grid.Square{Col: 2, Row: 2}, Side: 2}).Squares())
	for _, tc := range []struct {
		name         string
		z            *zone
		wholly, want bool
	}{
		{"half inside, any square", half, false, true},
		{"half inside, wholly", half, true, false},
		{"all inside, wholly", all, true, true},
	} {
		tc.z.def.Wholly = tc.wholly
		if got := tc.z.holds(board, []playdb.Combatant{ogre}, ogre); got != tc.want {
			t.Errorf("%s: holds = %v, want %v", tc.name, got, tc.want)
		}
	}
	for key, want := range map[string]bool{stinkingCloudKey: true, "spell:silence": true, "spell:web": false} {
		if def, ok := zonedef.Of(key); !ok || def.Wholly != want {
			t.Errorf("%s: wholly = %v, want %v", key, def.Wholly, want)
		}
	}
}

// An ogre half in the cloud is not asked at the start of its turn; one wholly in it is asked once.
func TestSpaceStinkingCloudAsksWhoIsWhollyInside(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		whole bool
		lines int
	}{{"half", false, 0}, {"whole", true, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := obscureCave(t)
			c.passTo(t, c.zoneFight(t), "Pensantus")
			c.mustCastArea(t, c.ana, "Pensantus", stinkingCloudKey, slotOfLevel(3), at(14, 7), nil)
			c.mustMove(t, c.master, "Pensantus", 2, 8) // out of the cloud, so only the ogre is asked
			z := c.oneZone(t, c.master, stinkingCloudKey)
			has := func(col, row int32) bool { return zoneHas(z, col, row) }
			col := ogreColumnAtTheCloudsEdge(t, has, tc.whole)
			c.mustMove(t, c.master, "Ogro", col, 7)
			c.h.roller.queue(1)
			c.nextTurnOf(t, "Ogro")
			if got := len(c.zoneLines(t, c.master, stinkingCloudKey)); got != tc.lines {
				t.Errorf("the cloud wrote %d lines, want %d", got, tc.lines)
			}
		})
	}
}

// ogreColumnAtTheCloudsEdge is the column that puts a 2 x 2 ogre on rows 7 and 8 at the cloud's east edge, all four of its
// squares inside (whole) or only some; it fails the set-up when the squares are not so.
func ogreColumnAtTheCloudsEdge(t *testing.T, has func(col, row int32) bool, whole bool) int32 {
	t.Helper()
	col := int32(14)
	for has(col+1, 7) && has(col+1, 8) {
		col++
	}
	// Its east column is the cloud's last one for wholly inside, one past it for half.
	if whole {
		col--
	}
	inside := 0
	for _, sq := range [][2]int32{{col, 7}, {col + 1, 7}, {col, 8}, {col + 1, 8}} {
		if has(sq[0], sq[1]) {
			inside++
		}
	}
	if inside == 0 || (inside == 4) != whole {
		t.Fatalf("the ogre on (%d, 7) has %d squares in the cloud: the set-up is wrong", col, inside)
	}
	return col
}
