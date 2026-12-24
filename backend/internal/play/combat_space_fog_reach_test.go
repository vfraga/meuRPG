package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A rider whose mount the giver's player does not see in the dark is reached from the rider's own square, on the list and
// on the use; the master reaches the mount (#973, RN-10). These tests need the database.
func TestRN10_SpaceAGiftToARiderOfAnUnseenMountIsOutOfReach(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.toren = c.withItems(t, c.toren, potionCommon)
	s := &stocked{c.armed}
	f := darkCave(t, c)
	f.spaceFight(t)
	f.groupVision(t, false)
	f.steed(t) // the ogre on (7, 7) covers (7..8, 7..8)
	f.execSQL(t, `UPDATE combatants SET mounted_on_id = $2, grid_col = 7, grid_row = 7 WHERE id = $1`, f.id(t, "Pensantus"), f.id(t, "Ogro"))
	f.mustMove(t, f.master, "Toren", 9, 8) // 5 ft from the ogre, 10 ft from (7, 7)
	for _, sq := range [][2]int{{7, 7}, {8, 7}, {7, 8}, {8, 8}} {
		if f.seesSquare(t, f.caio, sq[0], sq[1]) {
			t.Fatalf("the fixture: Toren's player sees %v of the ogre", sq)
		}
	}
	toPens := func(x *playv1.ConsumableTarget) bool { return x.GetCharacterId() == c.pens.GetId() }
	if got := s.targets(t, c.caio, c.toren, potionCommon); slices.ContainsFunc(got, toPens) {
		t.Errorf("Toren's player is offered %v, want no Pensantus", got)
	}
	if got := s.targets(t, c.master, c.toren, potionCommon); !slices.ContainsFunc(got, toPens) {
		t.Errorf("the master is offered %v, want Pensantus", got)
	}
	_, err := s.use(t, c.caio, c.toren, potionCommon, giveTo(c.pens))
	wantBlockedBy(t, "a gift to the rider of an unseen mount", err, blockedNotAdjacent)
	s.mustUse(t, c.master, c.toren, potionCommon, giveTo(c.pens))
}

// Starting to look through the familiar in a combat reads what the players see of that combat before the change.
func TestMR036_FamiliarSightInACombatReadsItsSight(t *testing.T) {
	t.Parallel()
	s := newShapers(t)
	s.nanquim(t)
	e := s.pensantusFirst(t, map[string][2]int32{"Pensantus": {4, 4}, "Nanquim": {6, 4}})
	var read []string
	s.h.svc.afterSightRead = func(id string) { read = append(read, id) }
	t.Cleanup(func() { s.h.svc.afterSightRead = nil })
	s.mustSight(t, s.ana, s.pens, true)
	if !slices.Contains(read, e.GetId()) {
		t.Errorf("the sights read = %v, want that of the combat %s", read, e.GetId())
	}
}
