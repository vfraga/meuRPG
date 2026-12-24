package play

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A flier and the ground spells (SRD 5.1, Web): webs fill their cube, so a creature
// inside them pays difficult terrain whatever speed it moves with. Grease, Spike
// Growth and the map's painted rubble are the ground's, and a flier passes over
// them free. These tests need the database (MEURPG_TEST_DATABASE_URL).

// webFlier is the zone cave with Toren (walk 10, fly 80) on (16,5), his turn, and
// Pensantus's Web over columns 17 to 20, rows 2 to 5.
func webFlier(t *testing.T) *cave {
	t.Helper()
	c := zoneCave(t)
	e := c.zoneFight(t)
	c.mustMove(t, c.master, "Pensantus", 17, 7)
	c.mustMove(t, c.master, "Toren", 16, 5)
	c.passTo(t, e, "Pensantus")
	c.mustCastArea(t, c.ana, "Pensantus", webKey, slotOfLevel(2), at(18, 3), nil)
	c.passTo(t, c.get(t, c.master), "Toren")
	withSpeed("Toren", "speed_ft", 10)(t, c)
	flying("Toren", 80)(t, c)
	z := c.oneZone(t, c.master, webKey)
	if !zoneHas(z, 17, 5) || !zoneHas(z, 18, 5) || zoneHas(z, 16, 5) || zoneHas(z, 16, 3) {
		t.Fatalf("premise: web squares = %v, want (17,5) and (18,5) in it and column 16 out", z.GetSquares())
	}
	return c
}

// Red: the flier pays 5 ft more for each of the two web squares it crosses, in the
// options and in the move.
func TestAFlierPaysForTheWebItFliesThrough(t *testing.T) {
	t.Parallel()
	c := webFlier(t)
	opts, err := c.options(t, c.caio, "Toren")
	if err != nil {
		t.Fatalf("GetMoveOptions error = %v", err)
	}
	// The same 10 ft, outside the web (up column 16) and through it.
	if r := reachableAt(opts, 16, 3); r == nil || r.GetCostDft() != 100 {
		t.Errorf("the line outside the web = %v, want cost 100", r)
	}
	if r := reachableAt(opts, 18, 5); r == nil || r.GetCostDft() != 200 {
		t.Errorf("the line through two web squares = %v, want cost 200", r)
	}
	c.h.roller.queue(20) // the web's Dexterity save
	c.mustMove(t, c.caio, "Toren", 18, 5)
	if got := c.rideRowOf(t, "Toren").UsedDft; got != 200 {
		t.Errorf("flying through two web squares spent %d, want 200 (10 ft of line, 10 ft of web)", got)
	}
}

// Control: outside the web the flier pays the line.
func TestAFlierOutsideTheWebPaysTheLine(t *testing.T) {
	t.Parallel()
	c := webFlier(t)
	c.mustMove(t, c.caio, "Toren", 16, 3)
	if got := c.rideRowOf(t, "Toren").UsedDft; got != 100 {
		t.Errorf("flying 10 ft outside the web spent %d, want 100", got)
	}
}

// Control: the Grease of the ground costs a flier nothing extra.
func TestAFlierPaysNothingForGrease(t *testing.T) {
	t.Parallel()
	c := greaseCave(t)
	c.castGrease(t, greaseOrigin)
	c.passTo(t, c.get(t, c.master), "Toren")
	c.mustMove(t, c.master, "Ogro", 1, 7) // out of the way
	c.mustMove(t, c.master, "Toren", 8, 7)
	flying("Toren", 80)(t, c)
	if z := c.oneZone(t, c.master, greaseKey); !zoneHas(z, 10, 7) {
		t.Fatalf("premise: grease squares = %v, want (10,7) in it", z.GetSquares())
	}
	c.h.roller.queue(20) // the Grease's Dexterity save
	c.mustMove(t, c.caio, "Toren", 11, 7)
	if got := c.rideRowOf(t, "Toren").UsedDft; got != 150 {
		t.Errorf("flying 15 ft over the grease spent %d, want 150", got)
	}
}

// Control: Spike Growth costs a flier nothing extra.
func TestAFlierPaysNothingForSpikeGrowth(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	c.castSpikes(t, 14, 7)
	c.mustMove(t, c.master, "Ogro", 11, 7)
	flying("Ogro", 60)(t, c)
	c.walkOgre(t, 13, 7)
	if got := c.rideRowOf(t, "Ogro").UsedDft; got != 100 {
		t.Errorf("flying 10 ft over the spikes spent %d, want 100", got)
	}
}

// Control: the map's painted rubble costs a flier nothing.
func TestAFlierPaysNothingForTheMapsRubble(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.terrain.paintDifficult(grid.Square{Col: 7, Row: 7}, grid.Square{Col: 8, Row: 7})
	c.fight(t)
	flying("Toren", 60)(t, c)
	c.mustMove(t, c.caio, "Toren", 8, 7)
	if got := c.rideRowOf(t, "Toren").UsedDft; got != 100 {
		t.Errorf("flying 10 ft over rubble spent %d, want 100", got)
	}
}

// Control: the web of a caster the master hid costs the flier the same.
func TestAFlierPaysForTheWebOfAHiddenCaster(t *testing.T) {
	t.Parallel()
	c := webFlier(t)
	// A player's character is never hidden: the web is the goblin's.
	c.execSQL(t, `UPDATE spell_zones SET owner_id = $1`, c.id(t, "Goblin"))
	c.hide(t, "Goblin")
	opts, err := c.options(t, c.caio, "Toren")
	if err != nil {
		t.Fatalf("GetMoveOptions error = %v", err)
	}
	if r := reachableAt(opts, 18, 5); r == nil || r.GetCostDft() != 200 {
		t.Errorf("the line through two web squares = %v, want cost 200", r)
	}
	c.h.roller.queue(20)
	c.mustMove(t, c.caio, "Toren", 18, 5)
	if got := c.rideRowOf(t, "Toren").UsedDft; got != 200 {
		t.Errorf("spent %d, want 200", got)
	}
}
