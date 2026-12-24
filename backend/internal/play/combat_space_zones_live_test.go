package play

import (
	"slices"
	"testing"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
)

// Zones and traps over a creature of 2 x 2 squares (#973). These tests need the database.

func TestSpaceZonesStartATurnByAFarSquareOnce(t *testing.T) {
	t.Parallel()
	c := zoneCave(t)
	e := c.zoneFight(t)
	// The aura of radius 3 around (5, 7) reaches column 2 and not 1: of the ogre on (1, 7), only its far side is in.
	c.mustMove(t, c.master, "Ogro", 1, 7)
	c.castSpiritGuardians(t, 3)
	z := c.oneZone(t, c.master, spiritGuardiansKey)
	if zoneHas(z, 1, 7) || !zoneHas(z, 2, 7) {
		t.Fatalf("the aura does not split the ogre's space: %v", z.GetSquares())
	}
	c.h.roller.queue(20, 1, 1, 1)
	c.passTo(t, e, "Ogro")
	if got := c.zoneReasons(t, spiritGuardiansKey); !slices.Equal(got, []string{zoneWhyStart}) {
		t.Errorf("the ogre was caught for %v, want one start", got)
	}
}

func TestSpaceZonesEnterAndEndByAFarSquareOnceEach(t *testing.T) {
	t.Parallel()
	c := greaseCave(t)
	c.castGrease(t, greaseOrigin)
	z := c.oneZone(t, c.master, greaseKey)
	left, top := z.GetSquares()[0].GetCol(), z.GetSquares()[0].GetRow()
	for _, sq := range z.GetSquares() {
		left, top = min(left, sq.GetCol()), min(top, sq.GetRow())
	}
	c.passTo(t, c.get(t, c.master), "Ogro")
	// The ogre stands one column before the grease: its stored square stays out.
	c.h.roller.queue(20)
	c.mustMove(t, c.master, "Ogro", left-1, top)
	if zoneHas(z, left-1, top) {
		t.Fatalf("the stored square is in the grease: %v", z.GetSquares())
	}
	c.h.roller.queue(20)
	c.mustEndTurn(t, c.master, c.get(t, c.master))
	if got := c.zoneReasons(t, greaseKey); !slices.Equal(got, []string{zoneWhyEnter, zoneWhyEnd}) {
		t.Errorf("the ogre was caught for %v, want one entry and one end", got)
	}
}

func TestSpaceZonesAnAuraFollowsALargeCaster(t *testing.T) {
	t.Parallel()
	c := zoneCave(t)
	c.zoneFight(t)
	c.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, c.id(t, "Toren"))
	c.castSpiritGuardians(t, 3)
	if z := c.oneZone(t, c.master, spiritGuardiansKey); !zoneHas(z, 9, 7) {
		t.Errorf("squares = %v, want (9, 7): 3 squares past the caster's far column", z.GetSquares())
	}
	c.mustMove(t, c.master, "Toren", 13, 7)
	z := c.oneZone(t, c.master, spiritGuardiansKey)
	if z.GetOrigin().GetCol() != 13 || !zoneHas(z, 17, 7) || zoneHas(z, 5, 7) {
		t.Errorf("after the caster moved: origin %v squares %v, want it around columns 13 and 14", z.GetOrigin(), z.GetSquares())
	}
}

func TestSpaceZonesATrapIsNoticedFromAFarSquare(t *testing.T) {
	t.Parallel()
	r := newTrapRig(t)
	pit := r.trap(t, "Fosso Dourado", 10, 7, func(s *mapsv1.TrapSpec) { s.NoticeDc = 10 })
	r.spaceFight(t)
	r.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, r.id(t, "Toren"))
	// Stored on (7, 7) Toren is 3 squares from the pit, and its far column 2: within 3 m.
	r.mustMove(t, r.caio, "Toren", 7, 7)
	r.wantKnows(t, "Toren's player", r.caio, pit.GetId(), true)
}
