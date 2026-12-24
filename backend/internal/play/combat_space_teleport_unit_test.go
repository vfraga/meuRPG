package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A creature bigger than a square teleports as far from the nearest square it holds, so the master is warned of the
// range only past it.
func TestSpaceTeleportRangeIsMeasuredFromTheSpaceHeld(t *testing.T) {
	t.Parallel()
	caster := spaceFighter("giant", "large", 0, 0) // it holds columns 0 and 1
	for col, past := range map[int32]bool{7: false, 8: true} {
		f := &castFlow{
			req:  &playv1.CastSpellRequest{Destination: &playv1.SpellOrigin{Col: col}},
			c:    &combatTx{enc: playdb.Encounter{GridColumns: 12, GridRows: 12}},
			call: castCall{spellKey: "spell:misty-step"}, v: combatViewer{master: true},
			caster: caster, cs: []playdb.Combatant{caster}, terrain: grid.Terrain{Grid: board.Grid},
		}
		if err := f.checkTeleport(t.Context()); err != nil {
			t.Fatalf("to column %d: %v", col, err)
		}
		if got := f.c.warn.Warning() != nil; got != past {
			t.Errorf("to column %d: warned = %v, want %v", col, got, past)
		}
	}
}
