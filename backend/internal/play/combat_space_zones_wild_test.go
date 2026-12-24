package play

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/zonedef"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// An area that follows a creature is laid again when Wild Shape changes its size (#973). These tests need the database.

func (a *armed) zoneSquaresNow(t *testing.T) []grid.Square {
	t.Helper()
	var raw []byte
	if err := a.h.pool.QueryRow(t.Context(), `SELECT squares FROM spell_zones`).Scan(&raw); err != nil {
		t.Fatalf("read the zone: %v", err)
	}
	return zonedef.SquaresOfJSON(raw)
}

func TestSpaceZonesAWildShapeLaysTheFollowingAreaAgain(t *testing.T) {
	t.Parallel()
	s := newShapers(t)
	e := s.fight(t)
	s.execSQL(t, `UPDATE combatants SET grid_col = 20, grid_row = 7 WHERE id IN ($1, $2)`, s.id(t, "Capitão Goblin"), s.id(t, "Goblin"))
	s.zoneAt(t, spiritGuardiansKey, "Sálvia", grid.Square{Col: 6, Row: 5})
	s.mustAssume(t, s.bia, s.bri, "monster:riding-horse")
	big := s.zoneSquaresNow(t)
	s.mustLeave(t, s.bia, s.bri)
	small := s.zoneSquaresNow(t)
	if len(small) >= len(big) || slices.ContainsFunc(small, func(sq grid.Square) bool { return !slices.Contains(big, sq) }) {
		t.Fatalf("area: %d squares as a horse, %d in its own shape, want a smaller one inside", len(big), len(small))
	}
	s.undoLast(t, e)
	if got := s.zoneSquaresNow(t); !slices.Equal(got, big) {
		t.Errorf("after the undo of the leave: %v, want %v", got, big)
	}
	s.undoLast(t, e)
	if got := s.zoneSquaresNow(t); !slices.Equal(got, small) {
		t.Errorf("after the undo of the form: %v, want %v", got, small)
	}
}

func TestSpaceZonesAGrownAreaCatchesWhoItReaches(t *testing.T) {
	t.Parallel()
	s := newShapers(t)
	s.fight(t)
	s.execSQL(t, `UPDATE combatants SET grid_col = 20, grid_row = 7 WHERE id = $1`, s.id(t, "Capitão Goblin"))
	// (10, 5) is 4 squares from Sálvia's square, and 3 from a horse's far column.
	s.execSQL(t, `UPDATE combatants SET grid_col = 10, grid_row = 5 WHERE id = $1`, s.id(t, "Goblin"))
	s.zoneAt(t, spiritGuardiansKey, "Sálvia", grid.Square{Col: 6, Row: 5})
	s.h.roller.queue(20, 1, 1, 1)
	s.mustAssume(t, s.bia, s.bri, "monster:riding-horse")
	var n int
	if err := s.h.pool.QueryRow(t.Context(), `SELECT count(*) FROM session_events WHERE kind = 'spell_zone_triggered'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("catches = %d, %v, want the goblin once", n, err)
	}
}
