package play

import (
	"slices"
	"testing"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/zonedef"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Rides, walks and the other reads of a zone over a creature of 2 x 2 squares (#973). These tests need the database.

// zoneAt puts a zone of the spell on the squares, cast by the owner, with no cast behind it.
func (a *armed) zoneAt(t *testing.T, spell, owner string, squares ...grid.Square) {
	t.Helper()
	a.execSQL(t, `INSERT INTO spell_zones (encounter_id, owner_id, spell_key, cast_id, slot_level, origin_col, origin_row,
		squares, save_ability, save_dc, concentration, started_round, created_at)
		SELECT encounter_id, id, $2, gen_random_uuid(), 1, $3, $4, $5::jsonb, 'dex', 14, false, 1, now() FROM combatants WHERE id = $1`,
		a.id(t, owner), spell, squares[0].Col, squares[0].Row, string(zonedef.SquaresToJSON(squares)))
}

func TestSpaceZonesADismountIsNoNewEntry(t *testing.T) {
	t.Parallel()
	c := zoneCave(t)
	e := c.zoneFight(t)
	c.mustMove(t, c.master, "Ogro", 8, 7)
	c.sitOn(t, "Goblin", "Ogro")
	c.passTo(t, e, "Goblin")
	c.zoneAt(t, greaseKey, "Pensantus", grid.Square{Col: 9, Row: 7}, grid.Square{Col: 7, Row: 7})
	c.h.roller.queue(20, 20, 20)
	// Inside by (9, 7) on the mount, and by (7, 7) on foot: the rider never left.
	if _, err := c.dismountAs(t, c.master, "Goblin", 7, 7); err != nil {
		t.Fatalf("DismountCombatant() error = %v", err)
	}
	if got := c.zoneReasons(t, greaseKey); len(got) != 0 {
		t.Errorf("caught for %v, want nothing: it was inside already", got)
	}
}

func TestSpaceZonesAMountIntoAnAreaIsAnEntry(t *testing.T) {
	t.Parallel()
	c := zoneCave(t)
	e := c.zoneFight(t)
	c.mustMove(t, c.master, "Ogro", 8, 7)
	c.mustMove(t, c.master, "Goblin", 7, 7)
	c.mustMark(t, "Ogro", "controlled")
	// (8, 8) is a square of the ogre, and of no square of the goblin on (7, 7) alone.
	c.passTo(t, e, "Goblin")
	c.zoneAt(t, greaseKey, "Pensantus", grid.Square{Col: 8, Row: 8})
	c.h.roller.queue(20, 20, 20)
	c.mustMount(t, c.master, "Goblin", "Ogro")
	if got := c.zoneReasons(t, greaseKey); !slices.Equal(got, []string{zoneWhyEnter}) {
		t.Errorf("caught for %v, want one entry by the rider", got)
	}
}

func TestSpaceZonesAMountWalksItsRiderInOnce(t *testing.T) {
	t.Parallel()
	c := zoneCave(t)
	c.zoneFight(t)
	c.mustMove(t, c.master, "Ogro", 13, 7)
	c.sitOn(t, "Goblin", "Ogro")
	c.zoneAt(t, greaseKey, "Pensantus", grid.Square{Col: 9, Row: 7}, grid.Square{Col: 7, Row: 7})
	c.h.roller.queue(20, 20, 20, 20)
	c.mustMove(t, c.master, "Ogro", 8, 7) // in by (9, 7): both
	c.mustMove(t, c.master, "Ogro", 7, 7) // still in: neither
	if got := c.zoneReasons(t, greaseKey); !slices.Equal(got, []string{zoneWhyEnter, zoneWhyEnter}) {
		t.Errorf("caught for %v, want one entry each", got)
	}
}

func TestSpaceZonesAFollowingAreaLeavesWhoWasInsideByAFarSquare(t *testing.T) {
	t.Parallel()
	c := zoneCave(t)
	c.zoneFight(t)
	c.mustMove(t, c.master, "Ogro", 1, 7)
	c.castSpiritGuardians(t, 3)
	// The area reaches column 2: after the caster's step it reaches the ogre's stored square too.
	c.mustMove(t, c.master, "Toren", 4, 7)
	if z := c.oneZone(t, c.master, spiritGuardiansKey); !zoneHas(z, 1, 7) {
		t.Fatalf("the area did not follow: %v", z.GetSquares())
	}
	if got := c.zoneReasons(t, spiritGuardiansKey); len(got) != 0 {
		t.Errorf("caught for %v, want nothing: it was inside already", got)
	}
}

func TestSpaceZonesSpikesCountTheStepsOfTheSpace(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	c.castSpikes(t, 14, 7) // columns 10 to 18
	c.walkOgre(t, 10, 7)   // its far column is inside from the step to (9, 7)
	if got := c.spikeDamagesOf(t, "Ogro"); len(got) != 1 || got[0] != 4 {
		t.Errorf("damages = %v, want one of 4 dice: two steps inside", got)
	}
}

func TestSpaceZonesACastCatchesByAFarSquare(t *testing.T) {
	t.Parallel()
	c := greaseCave(t)
	c.passTo(t, c.zoneFight(t), "Pensantus")
	c.h.roller.queue(20)
	c.mustCastArea(t, c.ana, "Pensantus", greaseKey, slotOfLevel(1), at(8, 7), nil)
	if z := c.oneZone(t, c.master, greaseKey); zoneHas(z, 7, 7) || !zoneHas(z, 8, 7) {
		t.Fatalf("the area does not split the ogre's space: %v", z.GetSquares())
	}
	if got := c.zoneReasons(t, greaseKey); !slices.Equal(got, []string{zoneWhyCast}) {
		t.Errorf("caught for %v, want one at the cast", got)
	}
}

func TestSpaceZonesSilenceReadsOnlyTheSquaresOfTheMap(t *testing.T) {
	t.Parallel()
	c := silenceCave(t)
	e := c.zoneFight(t)
	var last int
	if err := c.h.pool.QueryRow(t.Context(), `SELECT grid_columns - 1 FROM encounters WHERE id = $1`, e.GetId()).Scan(&last); err != nil {
		t.Fatalf("read the grid: %v", err)
	}
	c.execSQL(t, `UPDATE combatants SET grid_col = $2 WHERE id = $1`, c.id(t, "Ogro"), last)
	c.zoneAt(t, silenceKey, "Toren", grid.Square{Col: last, Row: 7}, grid.Square{Col: last, Row: 8})
	q := playdb.New(c.h.pool)
	cs, err := q.ListCombatants(t.Context(), e.GetId())
	if err != nil {
		t.Fatalf("list the combatants: %v", err)
	}
	ogre, _ := combatantByID(cs, c.id(t, "Ogro"))
	muted, err := mutedIn(t.Context(), q, e.GetId(), ogre, nil)
	if err != nil || !muted {
		t.Errorf("mutedIn = %v, %v, want true: every square it has on the map is inside", muted, err)
	}
}

func TestSpaceZonesASearchLooksFromAFarSquare(t *testing.T) {
	t.Parallel()
	r := newTrapRig(t)
	pit := r.trap(t, "Fosso Dourado", 10, 7, func(s *mapsv1.TrapSpec) { s.NoticeDc, s.FindDc = 30, 5 })
	e := r.spaceFight(t)
	r.execSQL(t, `UPDATE combatants SET size = 'large', grid_col = 7, grid_row = 7 WHERE id = $1`, r.id(t, "Toren"))
	r.passTo(t, e, "Toren")
	// Stored on (7, 7) Toren is 3 squares from the pit, and its far column 2: within 3 m.
	if _, err := r.search(t, r.caio, investigation, 20); err != nil { // Perception is against NoticeDc, Investigation against FindDc
		t.Fatalf("SearchForTraps() error = %v", err)
	}
	r.wantKnows(t, "Toren's player", r.caio, pit.GetId(), true)
}
