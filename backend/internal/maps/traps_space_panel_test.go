package maps

import (
	"testing"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	"github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/maps/mapsdb"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The master's "Quem notaria" reads the squares of a creature of 2 x 2, as the passive notice does (#973).
func TestSpaceATrapsNoticersLookFromTheWholeSpace(t *testing.T) {
	t.Parallel()
	g := grid.Grid{Columns: 20, Rows: 20}
	state := "armed"
	x, y := g.CenterOf(grid.Square{Col: 10, Row: 7})
	p := mapsdb.MapPoint{ID: "pit", Kind: kindToDB[mapsv1.MapPointKind_MAP_POINT_KIND_TRAP], TrapState: &state, XBp: conv.Int32(x), YBp: conv.Int32(y)}
	spec := &mapsv1.TrapSpec{NoticeDc: 10}
	member := link.PartyMember{CharacterID: "toren", UserID: "u", PassivePerception: 12}
	ts := &trapScene{g: g, points: []mapsdb.MapPoint{p}, specs: map[string]*mapsv1.TrapSpec{"pit": spec}}
	at := grid.Square{Col: 7, Row: 7}
	combat := link.CombatPositions{Positions: map[string]grid.Square{"toren": at}, Spaces: map[string]grid.Space{"toren": {At: at, Side: 2}}}
	ob := observersOn(g, nil, combat, grid.Terrain{Grid: g})["toren"]
	got := noticerOf(ts, p, spec, []grid.Square{{Col: 10, Row: 7}}, member, "Toren", ob, true)
	if !got.GetInRange() || !got.GetSees() || !got.GetWouldNotice() {
		t.Errorf("noticer = %v, want the pit in range from the far column", got)
	}
}
