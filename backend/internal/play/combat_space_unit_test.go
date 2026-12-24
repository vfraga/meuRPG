package play

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

func spaceFighter(id, size string, col, row int32) playdb.Combatant {
	return playdb.Combatant{ID: id, EncounterID: "e", Kind: kindPlayer, Size: size, GridCol: &col, GridRow: &row, CoverMark: "none"}
}

// A rider is measured from its Large mount; a player who does not see the mount reads the answer of a rider with none.
func TestSpaceARiderIsMeasuredByItsMount(t *testing.T) {
	t.Parallel()
	mount := spaceFighter("mount", "large", 5, 5)
	rider := spaceFighter("rider", "medium", 5, 5)
	rider.MountedOnID = &mount.ID
	foe := spaceFighter("foe", "medium", 8, 6)
	// Between the mount's far squares and the foe stands a creature on (7, 6).
	between := spaceFighter("between", "medium", 7, 6)
	cs := []playdb.Combatant{mount, rider, foe, between}
	terrain := grid.Terrain{Grid: grid.Grid{Columns: 20, Rows: 20}}
	seen := coverPool(cs, combatViewer{unseen: map[string]bool{"mount": true}})
	alone := rider
	alone.MountedOnID = nil
	for name, tc := range map[string]struct {
		cs     []playdb.Combatant
		who    playdb.Combatant
		wantFt int32
	}{
		"the master":       {cs, rider, 10},
		"the hidden mount": {seen, rider, 15},
		"no mount":         {[]playdb.Combatant{alone, foe, between}, alone, 15},
	} {
		if got, _ := distanceFt(tc.cs, tc.who, foe); got != tc.wantFt {
			t.Errorf("%s: distance = %d ft, want %d", name, got, tc.wantFt)
		}
	}
	// The mount gives its rider no cover, and the pair on a line counts once.
	if got := bodiesBetween(cs, rider, foe); len(got) != 1 {
		t.Errorf("between the rider and the foe = %v, want only (7, 6)", got)
	}
	if got := bodiesBetween(cs, foe, between); len(got) != 8 || !slices.Contains(got, grid.Square{Col: 6, Row: 6}) {
		t.Errorf("between the foe and the other = %v, want the mount's squares", got)
	}
	hidden, none := coverAgainst(terrain, foe, rider, seen), coverAgainst(terrain, foe, alone, []playdb.Combatant{alone, foe, between})
	if hidden != none {
		t.Errorf("cover with the mount hidden = %v, with no mount %v", hidden, none)
	}
}

// A cone of a Large caster leaves from the edge of its space on that side.
func TestSpaceALargeCastersConeStartsAtItsFarEdge(t *testing.T) {
	t.Parallel()
	caster := spaceFighter("caster", "large", 5, 5)
	near := spaceFighter("near", "medium", 7, 5)
	plan, err := planArea(areaInput{
		v: combatViewer{master: true}, terrain: grid.Terrain{Grid: grid.Grid{Columns: 20, Rows: 20}},
		cs: []playdb.Combatant{caster, near}, caster: caster,
		sp:     link.Spell{AreaShape: "cone", AreaSizeFt: 15, RangeKind: rules.RangeSelf},
		choice: areaChoice{dir: &grid.Direction{Dx: 1}},
		cover:  func(_, _ playdb.Combatant) (coverPair, error) { return coverPair{}, nil },
	})
	if err != nil {
		t.Fatalf("planArea() error = %v", err)
	}
	if plan.origin != (grid.Square{Col: 6, Row: 5}) || slices.Contains(plan.squares, grid.Square{Col: 6, Row: 6}) {
		t.Errorf("origin %v, squares %v", plan.origin, plan.squares)
	}
	if len(plan.targets) != 1 || plan.targets[0].who.ID != "near" || plan.targets[0].distanceFt != 5 {
		t.Errorf("targets = %+v, want the near one at 5 ft", plan.targets)
	}
}
