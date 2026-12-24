package play

import (
	"slices"
	"testing"

	maplink "github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/zonedef"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Zones and traps read every square a creature takes (#973).

func spaceZone(sq ...grid.Square) *zone {
	z := &zone{}
	z.setSquares(sq)
	return z
}

func TestSpaceZonesAZoneHoldsABigCreatureOnceByAnySquare(t *testing.T) {
	t.Parallel()
	ogre := spaceFighter("ogre", "large", 4, 4)
	cs := []playdb.Combatant{ogre}
	z := spaceZone(grid.Square{Col: 5, Row: 5}, grid.Square{Col: 5, Row: 4})
	if got := z.occupantsFor(grid.Grid{}, cs, combatViewer{master: true}); !slices.Equal(got, []string{"ogre"}) {
		t.Errorf("occupants = %v, want the ogre once", got)
	}
	if !z.endsOn(spaceOf(cs, ogre)) {
		t.Error("a turn ended with a far square in is not caught")
	}
	wall := &zone{def: zonedef.Def{Kind: zonedef.Wall}, reach: map[grid.Square]bool{{Col: 5, Row: 5}: true}}
	if !wall.endsOn(spaceOf(cs, ogre)) {
		t.Error("a turn ended with a far square by the wall is not caught")
	}
	if got := inArea(cs, maplink.Trap{Squares: []grid.Square{{Col: 5, Row: 5}}}); len(got) != 1 {
		t.Errorf("in the trap's area = %v, want the ogre", got)
	}
}

// A player is told who is in a zone as they see them: a rider whose mount they do not see is its own square (RN-10).
func TestSpaceZonesAPlayerReadsNoUnseenMountInAZone(t *testing.T) {
	t.Parallel()
	mount := spaceFighter("mount", "large", 4, 4)
	rider := spaceFighter("rider", "medium", 4, 4)
	rider.MountedOnID = &mount.ID
	cs := []playdb.Combatant{mount, rider}
	z := spaceZone(grid.Square{Col: 5, Row: 5})
	if got := z.occupantsFor(grid.Grid{}, cs, combatViewer{master: true}); !slices.Equal(got, []string{"mount", "rider"}) {
		t.Errorf("the master reads %v, want both", got)
	}
	if got := z.occupantsFor(grid.Grid{}, cs, combatViewer{unseen: map[string]bool{"mount": true}}); len(got) != 0 {
		t.Errorf("the player reads %v, want nobody", got)
	}
}

func TestSpaceZonesSilenceAsksEverySquareOnTheGrid(t *testing.T) {
	t.Parallel()
	ogre := spaceFighter("ogre", "large", 4, 4)
	cs := []playdb.Combatant{ogre}
	z := spaceZone(grid.Square{Col: 4, Row: 4}, grid.Square{Col: 4, Row: 5})
	z.def.Silences, z.def.Wholly = true, true
	if silencedBy([]*zone{z}, grid.Grid{Columns: 20, Rows: 20}, cs, ogre) {
		t.Error("an ogre half inside is silenced")
	}
	// The map ends at column 4: the other two squares do not exist.
	if !silencedBy([]*zone{z}, grid.Grid{Columns: 5, Rows: 20}, cs, ogre) {
		t.Error("an ogre with every square of the map inside is not silenced")
	}
}

// The area that follows a big caster spreads from its space.
func TestSpaceZonesAFollowingAreaSpreadsFromTheSpace(t *testing.T) {
	t.Parallel()
	terrain := grid.Terrain{Grid: grid.Grid{Columns: 20, Rows: 20}}
	z := &zone{def: zonedef.Def{Shape: grid.ShapeSphere, SizeFt: 5}}
	got := zoneSquares(z, terrain, grid.Space{At: grid.Square{Col: 5, Row: 5}, Side: 2})
	if !slices.Contains(got, grid.Square{Col: 7, Row: 6}) {
		t.Errorf("squares = %v, want (7, 6), one square past the far side", got)
	}
}

// Silence and Stinking Cloud list who is inside with every square; the other zones, who is inside with any.
func TestSpaceZonesOccupantsFollowWholly(t *testing.T) {
	t.Parallel()
	cs := []playdb.Combatant{spaceFighter("ogre", "large", 4, 4)}
	board := grid.Grid{Columns: 20, Rows: 20}
	half := []grid.Square{{Col: 4, Row: 4}, {Col: 4, Row: 5}}
	all := append(slices.Clone(half), grid.Square{Col: 5, Row: 4}, grid.Square{Col: 5, Row: 5})
	for _, tc := range []struct {
		name    string
		squares []grid.Square
		wholly  bool
		want    int
	}{
		{"half inside, any square", half, false, 1},
		{"half inside, wholly", half, true, 0},
		{"all inside, wholly", all, true, 1},
	} {
		z := spaceZone(tc.squares...)
		z.def.Wholly = tc.wholly
		if got := z.occupantsFor(board, cs, combatViewer{master: true}); len(got) != tc.want {
			t.Errorf("%s: occupants = %v, want %d", tc.name, got, tc.want)
		}
	}
}
