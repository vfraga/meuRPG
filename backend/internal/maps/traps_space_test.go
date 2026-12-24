package maps

import (
	"testing"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	"github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/maps/mapsdb"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The passive notice of a creature of 2 x 2 squares looks from each of them (#973).
func TestSpaceATrapIsNoticedFromAFarSquare(t *testing.T) {
	t.Parallel()
	g := grid.Grid{Columns: 20, Rows: 20}
	armedState := "armed"
	x, y := g.CenterOf(grid.Square{Col: 8, Row: 6})
	ts := &trapScene{
		g:       g,
		points:  []mapsdb.MapPoint{{ID: "pit", Kind: kindToDB[mapsv1.MapPointKind_MAP_POINT_KIND_TRAP], TrapState: &armedState, XBp: conv.Int32(x), YBp: conv.Int32(y)}},
		specs:   map[string]*mapsv1.TrapSpec{"pit": {NoticeDc: 10}},
		members: map[string]link.PartyMember{"toren": {UserID: "u", PassivePerception: 12}},
	}
	// From (5, 5) the pit is 3 squares away; from the far square (6, 6) it is 2, within 3 m.
	ob := link.Observer{CharacterID: "toren", At: grid.Square{Col: 5, Row: 5}}
	if got := (&Service{}).noticeFinds(ts, []link.Observer{ob}); len(got) != 0 {
		t.Fatalf("one square notices %v, want nothing from 3 squares away", got)
	}
	ob.Squares = grid.Space{At: ob.At, Side: 2}.Squares()
	if got := (&Service{}).noticeFinds(ts, []link.Observer{ob}); len(got) != 1 || got[0].point != "pit" {
		t.Errorf("finds = %v, want the pit noticed once", got)
	}
}
