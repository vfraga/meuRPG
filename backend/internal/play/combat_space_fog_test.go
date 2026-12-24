package play

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
)

// The fog of war and a creature of 2 x 2 squares (#973, RN-10): seeing any square of it is seeing it.

func TestRN10_SpaceAnOgreSeenByAFarSquareIsListed(t *testing.T) {
	t.Parallel()
	f := newFogCave(t)
	f.spaceFight(t)
	f.groupVision(t, false)
	f.aim(t, map[string][2]int32{
		"Goblin 1": {20, 2}, "Goblin 2": {21, 2}, "Goblin 3": {22, 2},
		"Brisa": {17, 4}, "Pensantus": {18, 3}, "Escudeiro": {19, 3}, "Toren": {12, 7},
	})
	col := f.firstColumnAtTheEdgeOfSight(t)
	f.mustMove(t, f.master, "Ogro", col, 7)
	if got := npcLabels(f.get(t, f.caio)); !slices.Contains(got, "Ogro") {
		t.Errorf("Toren's player receives %v, want the ogre: he sees column %d of it", got, col+1)
	}
}

// firstColumnAtTheEdgeOfSight is the column c of the corridor where Toren's player sees neither (c, 7) nor (c, 8) and
// sees a square of column c+1.
func (f *fogCave) firstColumnAtTheEdgeOfSight(t *testing.T) int32 {
	t.Helper()
	for col := 1; col < 10; col++ {
		if f.seesSquare(t, f.caio, col, 7) || f.seesSquare(t, f.caio, col, 8) {
			continue
		}
		if f.seesSquare(t, f.caio, col+1, 7) || f.seesSquare(t, f.caio, col+1, 8) {
			return conv.Int32(col)
		}
	}
	t.Fatal("the fixture has no column at the edge of Toren's sight")
	return 0
}
