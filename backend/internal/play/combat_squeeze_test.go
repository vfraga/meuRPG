package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A creature the terrain leaves less than its whole space (#973). The ogre starts on open floor and the wall is painted
// after: the next change of the combat works its space out again.

// squeezedCave is the cave fight with the ogre on (16, 2) and a wall on (17, 2) and (17, 3): it holds (16, 2) and (16, 3).
func squeezedCave(t *testing.T) (*cave, *playv1.Encounter) {
	t.Helper()
	c := newCave(t)
	e := c.spaceFight(t)
	c.passTo(t, e, "Pensantus")
	c.terrain.addWalls(grid.Square{Col: 17, Row: 2}, grid.Square{Col: 17, Row: 3})
	c.aim(t, map[string][2]int32{"Pensantus": {19, 2}})
	return c, e
}

// squeezedOn says the squares the combatant is told it holds are exactly want.
func squeezedOn(c *playv1.Combatant, want ...[2]int32) bool {
	got := c.GetSqueezedSquares()
	if !c.GetSqueezed() || len(got) != len(want) {
		return false
	}
	for i, sq := range want {
		if got[i].GetCol() != sq[0] || got[i].GetRow() != sq[1] {
			return false
		}
	}
	return true
}

func TestSqueezeAPaintedWallSqueezesTheOgre(t *testing.T) {
	t.Parallel()
	c, e := squeezedCave(t)
	for name, u := range map[string]*user{"master": c.master, "player": c.ana, "other player": c.caio} {
		ogre := c.who(t, u, "Ogro")
		if !squeezedOn(ogre, [2]int32{16, 2}, [2]int32{16, 3}) || ogre.GetSpaceSquares() != 2 {
			t.Errorf("%s reads squeezed %v %v of side %d", name, ogre.GetSqueezed(), ogre.GetSqueezedSquares(), ogre.GetSpaceSquares())
		}
		var labels []string
		for _, l := range ogre.GetEffectLabels() {
			if l.GetEffectId() == "squeezed" {
				labels = append(labels, l.GetTextPt())
			}
		}
		if len(labels) != 1 || labels[0] != "Espremido" {
			t.Errorf("%s reads the labels %v, want one Espremido", name, ogre.GetEffectLabels())
		}
	}
	if _, err := c.master.lasting.EndLastingEffect(t.Context(), connect.NewRequest(&playv1.EndLastingEffectRequest{
		CampaignId: c.campaignID, EncounterId: e.GetId(), EffectId: "squeezed", Scope: playv1.EffectEndScope_EFFECT_END_SCOPE_THIS, IdempotencyKey: newKey(),
	})); connect.CodeOf(err) != connect.CodeNotFound {
		t.Errorf("EndLastingEffect(squeezed) error = %v, want not found", err)
	}
}

func TestSqueezeMeasuresTheHeldSquares(t *testing.T) {
	t.Parallel()
	c, _ := squeezedCave(t)
	tg := c.coverOfFireBolt(t, "Ogro")
	if tg == nil || tg.GetDistanceFt() != 15 || tg.GetCover() != playv1.CoverDegree_COVER_DEGREE_TOTAL {
		t.Errorf("the ogre behind the wall = %v, want 15 ft and total cover", tg)
	}
}

func TestSqueezeAnUndoBringsItBack(t *testing.T) {
	t.Parallel()
	c, _ := squeezedCave(t)
	c.mustMove(t, c.master, "Ogro", 20, 2)
	if ogre := c.who(t, c.master, "Ogro"); ogre.GetSqueezed() || len(ogre.GetSqueezedSquares()) != 0 {
		t.Errorf("the ogre on open floor reads squeezed %v", ogre.GetSqueezedSquares())
	}
	c.undoLast(t)
	if ogre := c.who(t, c.master, "Ogro"); !squeezedOn(ogre, [2]int32{16, 2}, [2]int32{16, 3}) {
		t.Errorf("after the undo the ogre reads squeezed %v %v", ogre.GetSqueezed(), ogre.GetSqueezedSquares())
	}
}

// The other way round: a creature squeezed by a move is whole after the undo.
func TestSqueezeAnUndoMakesItWholeAgain(t *testing.T) {
	t.Parallel()
	c, _ := squeezedCave(t)
	c.terrain.addWalls(grid.Square{Col: 21, Row: 5}, grid.Square{Col: 21, Row: 6})
	c.mustMove(t, c.master, "Ogro", 18, 5)
	c.mustMove(t, c.master, "Ogro", 20, 5)
	if ogre := c.who(t, c.master, "Ogro"); !squeezedOn(ogre, [2]int32{20, 5}, [2]int32{20, 6}) {
		t.Fatalf("the ogre beside the wall reads squeezed %v %v", ogre.GetSqueezed(), ogre.GetSqueezedSquares())
	}
	c.undoLast(t)
	if ogre := c.who(t, c.master, "Ogro"); ogre.GetSqueezed() || len(ogre.GetSqueezedSquares()) != 0 {
		t.Errorf("after the undo the ogre on open floor reads squeezed %v", ogre.GetSqueezedSquares())
	}
}

// The master undoing a move into a smaller space and a move out of one leaves the combat as it was, the row's space
// included.
func TestSqueezeUndoLeavesNothingBehind(t *testing.T) {
	t.Parallel()
	c, _ := squeezedCave(t)
	c.terrain.addWalls(grid.Square{Col: 21, Row: 5}, grid.Square{Col: 21, Row: 6})
	c.mustMove(t, c.master, "Ogro", 18, 5) // a change, so that the squeezed row is written before the picture
	w := newUndoWatch(t, c.armed)
	w.run(t, "a move into a smaller space", nil, func() { c.mustMove(t, c.master, "Ogro", 20, 5) })
	c.mustMove(t, c.master, "Ogro", 20, 5)
	w.run(t, "a move out of a smaller space", nil, func() { c.mustMove(t, c.master, "Ogro", 18, 5) })
}

// The master's drop over a creature names who is in the space to the master.
func TestSqueezeTheMastersDropNamesWhoIsThere(t *testing.T) {
	t.Parallel()
	c, _ := squeezedCave(t)
	c.mustMove(t, c.master, "Toren", 9, 9)
	_, err := c.move(t, c.master, "Ogro", 8, 8)
	blocked := wantBlockedBy(t, "the drop", err, reasonOccupied)
	if !slices.Contains(blocked.GetCombatantIds(), c.id(t, "Toren")) {
		t.Errorf("combatant_ids = %v, want Toren", blocked.GetCombatantIds())
	}
}

// A goblin of two squares that an opportunity attack drops goes back to where it left the reach, squeezed as it stood there
// (the cave's wall holds a square of it); the undo of the damage takes it on, whole again.
func TestSqueezeZeroHitPointsSendsABigMoverBackSqueezed(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.oppFight(t)
	c.passTo(t, c.get(t, c.master), "Goblin 1")
	c.moveOffering(t, "Goblin 1", 5, 9)
	offers := c.offersOf(t, c.caio)
	if len(offers) != 1 {
		t.Fatalf("Toren's player's offers = %v, want one", offers)
	}
	left := [2]int32{offers[0].GetLeftCol(), offers[0].GetLeftRow()}
	c.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, c.id(t, "Goblin 1"))
	res, err := c.offerAttack(t, c.caio, "Toren", offers[0].GetAttacks()[0].GetKey(), "Goblin 1", offers[0].GetId(), twoD20(15)) // it squeezes where it is hit: the attack has advantage
	if err != nil || res.GetPendingDamage() == nil {
		t.Fatalf("Toren's opportunity attack = (%v, %v), want a hit", res, err)
	}
	if _, err := c.damage(t, c.caio, c.get(t, c.master), res.GetPendingDamage().GetId(), typedDamage(8)); err != nil {
		t.Fatalf("RollDamage() error = %v", err)
	}
	if goblin := c.who(t, c.master, "Goblin 1"); goblin.GetCol() != left[0] || goblin.GetRow() != left[1] || !goblin.GetSqueezed() {
		t.Errorf("the goblin at 0 hit points stands on (%d, %d), squeezed %v; want %v, squeezed", goblin.GetCol(), goblin.GetRow(), goblin.GetSqueezed(), left)
	}
	c.undoLast(t) // the damage
	if goblin := c.who(t, c.master, "Goblin 1"); goblin.GetCol() != 5 || goblin.GetRow() != 9 || goblin.GetSqueezed() {
		t.Errorf("after the undo the goblin stands on (%d, %d), squeezed %v; want (5, 9), whole", goblin.GetCol(), goblin.GetRow(), goblin.GetSqueezed())
	}
}

// An ogre over a shut door is squeezed. Its move onto a space that still has the door in it does without its square: the door
// stays shut and the row says squeezed.
func TestSqueezeAMoveOverAShutDoorOpensItOnlyWhenItIsNeeded(t *testing.T) {
	t.Parallel()
	f := newFogCave(t)
	if _, err := f.h.pool.Exec(t.Context(), `UPDATE maps SET fog_enabled = false WHERE id = $1`, f.mapID); err != nil {
		t.Fatalf("turn the fog off: %v", err)
	}
	e := f.spaceFight(t) // the ogre on (16, 2)
	f.passTo(t, e, "Pensantus")
	f.paint(t, doorLayer, int32(mapsv1.DoorState_DOOR_STATE_CLOSED), &mapsv1.MapSquare{Col: 17, Row: 3})
	f.aim(t, map[string][2]int32{"Pensantus": {19, 2}})
	if ogre := f.who(t, f.master, "Ogro"); !squeezedOn(ogre, [2]int32{16, 2}, [2]int32{17, 2}, [2]int32{16, 3}) {
		t.Fatalf("the ogre over the shut door reads squeezed %v %v", ogre.GetSqueezed(), ogre.GetSqueezedSquares())
	}
	if _, err := f.move(t, f.master, "Ogro", 16, 3); err != nil { // a walk, not a placement: (16..17, 3..4) holds the door
		t.Fatalf("the ogre's walk over the door error = %v", err)
	}
	if got := f.doorAt(t, 17, 3); got != grid.DoorClosed {
		t.Errorf("the door is %v after the move, want shut", got)
	}
	if ogre := f.who(t, f.master, "Ogro"); !squeezedOn(ogre, [2]int32{16, 3}, [2]int32{16, 4}, [2]int32{17, 4}) {
		t.Errorf("beside the shut door the ogre reads squeezed %v %v", ogre.GetSqueezed(), ogre.GetSqueezedSquares())
	}
}

// On a map with fog a big creature goes along a passage with a shut door in its side wall: the door stays shut, the map's
// layers do not change, so nobody sees what is behind it, and the log has no line of a door.
func TestSqueezeAWalkAlongAPassageOpensNoDoorInItsSideWall(t *testing.T) {
	t.Parallel()
	f := newFogCave(t)
	e := f.spaceFight(t) // the ogre on (16, 2)
	f.aim(t, map[string][2]int32{"Pensantus": {21, 6}, "Brisa": {22, 6}, "Escudeiro": {20, 6}, "Goblin 1": {19, 6}, "Goblin 2": {18, 6}, "Goblin 3": {17, 6}})
	var wall []*mapsv1.MapSquare
	for col := int32(16); col <= 22; col++ {
		if col != 19 {
			wall = append(wall, &mapsv1.MapSquare{Col: col, Row: 3})
		}
	}
	f.paint(t, mapsv1.MapLayer_MAP_LAYER_WALL, 1, wall...)
	f.paint(t, doorLayer, int32(mapsv1.DoorState_DOOR_STATE_CLOSED), &mapsv1.MapSquare{Col: 19, Row: 3})
	was := f.layersRevision(t)
	if _, err := f.move(t, f.master, "Ogro", 21, 2); err != nil {
		t.Fatalf("the ogre's walk along the passage error = %v", err)
	}
	if ogre := f.who(t, f.master, "Ogro"); ogre.GetCol() != 21 || ogre.GetRow() != 2 {
		t.Errorf("the ogre stands on (%d, %d), want (21, 2)", ogre.GetCol(), ogre.GetRow())
	}
	if got := f.doorAt(t, 19, 3); got != grid.DoorClosed || f.layersRevision(t) != was {
		t.Errorf("the door is %v and the layers changed %v, want shut and as they were", got, f.layersRevision(t) != was)
	}
	if lines := doorLines(f.log(t, f.master, e)); len(lines) != 0 {
		t.Errorf("the log says a door was opened: %v", lines)
	}
}
