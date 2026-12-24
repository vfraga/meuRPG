package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/moving"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A door in the wall a big creature leans on as it goes along a passage is not in its way, in any of the walks (#973).

// sideDoors is a passage one size narrower than the creature, along the rows, with a door in the wall beside its middle and,
// when across is a door, one across it. The creature's space is in the wall above when far, else in the one below.
type sideDoors struct {
	ground grid.Terrain
	who    playdb.Combatant
	mover  grid.Mover
	to     grid.Square
	side   grid.Square
}

func newSideDoors(size string, far bool, door, across grid.Door) sideDoors {
	n := sizeToGrid[size].Side()
	g := grid.Grid{Columns: 12, Rows: n + 1}
	d := sideDoors{ground: grid.Terrain{Grid: g, Walls: grid.NewLayer(g), Doors: grid.NewDoorLayer(g)}, side: walkSq(5, 0)}
	row := 0
	if far {
		row, d.side.Row = 1, n
	}
	for col := range g.Columns {
		d.ground.Walls.Set(col, 0, true)
		d.ground.Walls.Set(col, n, true)
	}
	d.ground.Walls.Set(d.side.Col, d.side.Row, false)
	d.ground.Doors.Set(d.side.Col, d.side.Row, door)
	for r := 1; r < n; r++ {
		d.ground.Doors.Set(6, r, across)
	}
	d.who = walker("urso", "party", size, 0, int32(row))
	d.who.SpeedFt = 200
	d.mover, d.to = bigMoverOf(d.who), walkSq(9, row)
	return d
}

// walks are the ways a creature goes from where it is to to, by name.
func (d sideDoors) walks() map[string]func(a *moveAttempt) error {
	return map[string]func(a *moveAttempt) error{
		"a player's": func(a *moveAttempt) error {
			known, doors := d.ground.Doors.ForPlayers(d.ground.Walls)
			plan := grid.Terrain{Grid: d.ground.Grid, Walls: known, Doors: doors}
			return a.planWalk(playerPlan{terrain: plan, seen: grid.OccupantMap{}, all: grid.OccupantMap{}, mover: d.mover, origin: squareOfCombatant(d.who), leftDFt: 10000})
		},
		"an NPC's":     (*moveAttempt).planNPCWalk,
		"the free one": (*moveAttempt).planMasterWalk,
	}
}

func (d sideDoors) attempt() *moveAttempt {
	return &moveAttempt{cs: []playdb.Combatant{d.who}, target: d.who, terrain: d.ground, to: d.to, mover: d.mover, factor: 1}
}

func eachSideDoor(t *testing.T, across grid.Door, check func(t *testing.T, name string, d sideDoors)) {
	t.Helper()
	for _, size := range []string{"large", "huge"} {
		for _, far := range []bool{false, true} {
			for name, door := range map[string]grid.Door{"shut": grid.DoorClosed, "locked": grid.DoorLocked, "barred": grid.DoorBarred, "secret": grid.DoorSecret} {
				side := " above, "
				if far {
					side = " below, "
				}
				check(t, size+side+name, newSideDoors(size, far, door, across))
			}
		}
	}
}

func TestSpaceUnitADoorInTheSideWallIsInNoWalksWay(t *testing.T) {
	t.Parallel()
	eachSideDoor(t, grid.DoorNone, func(t *testing.T, name string, d sideDoors) {
		t.Helper()
		for who, walk := range d.walks() {
			a := d.attempt()
			if err := walk(a); err != nil || a.to != d.to || len(a.opened) != 0 || a.made.StoppedEarly || a.made.LockedDoor {
				t.Errorf("%s, %s: ends on %v, opened %v, stopped %v, error %v", name, who, a.to, a.opened, a.made.StoppedEarly, err)
			}
		}
	})
}

func TestSpaceUnitADoorAcrossThePassageOpensInEveryWalk(t *testing.T) {
	t.Parallel()
	eachSideDoor(t, grid.DoorClosed, func(t *testing.T, name string, d sideDoors) {
		t.Helper()
		for who, walk := range d.walks() {
			a := d.attempt()
			if err := walk(a); err != nil || a.to != d.to || len(a.opened) != d.mover.Side-1 {
				t.Errorf("%s, %s: ends on %v, opened %v, error %v", name, who, a.to, a.opened, err)
			}
			for _, sq := range a.opened {
				if sq == d.side {
					t.Errorf("%s, %s: opened the door in the side wall", name, who)
				}
			}
		}
	})
}

// The squares offered before the move go by the door too, and what a grappler drags ends where it would beside a plain wall.
func TestSpaceUnitADoorInTheSideWallChangesNoOfferAndNoDrag(t *testing.T) {
	t.Parallel()
	speeds := grid.Speeds{FloorDFt: 2000, WaterDFt: 2000, ClimbDFt: 2000}
	offered := func(d sideDoors) (n int) {
		for _, r := range moving.Options(d.ground, squareOfCombatant(d.who), d.mover, speeds, grid.OccupantMap{}, 1).GetReachable() {
			if r.GetEndsSqueezed() {
				n++
			}
		}
		return n
	}
	dragged := func(d sideDoors, passes bool) (grid.Square, bool) {
		drag := moving.DragOf(d.ground, grid.Space{At: walkSq(2, int(*d.who.GridRow)), Side: d.mover.Side}, grid.Space{At: walkSq(1, 1), Side: 1}, d.mover)
		drag.To, drag.PassesWalls = walkSq(5, int(*d.who.GridRow)), passes // its space is beside the door
		sq, ok := drag.Walk(func(grid.Square) bool { return true })
		return sq, ok && drag.MayLeave(sq, true)
	}
	eachSideDoor(t, grid.DoorNone, func(t *testing.T, name string, d sideDoors) {
		t.Helper()
		plain := newSideDoors(d.who.Size, d.side.Row != 0, grid.DoorNone, grid.DoorNone)
		plain.ground.Walls.Set(d.side.Col, d.side.Row, true)
		if got, want := offered(d), offered(plain); got != want || want == 0 {
			t.Errorf("%s: %d squares offered, want %d", name, got, want)
		}
		for _, passes := range []bool{false, true} {
			got, ok := dragged(d, passes)
			if want, _ := dragged(plain, passes); !ok || got != want {
				t.Errorf("%s: dragged to %v %v, want %v", name, got, ok, want)
			}
		}
	})
}

// The master's free drag of a Huge creature at a locked door of one square in a wall one square thick, on the first or the
// middle row of its space: it stops leaning on the wall and says the door is locked. From there it is refused.
func TestSpaceUnitTheMastersDragStopsAtANarrowLockedDoor(t *testing.T) {
	t.Parallel()
	for _, row := range []int{5, 6} {
		ground := walledRows(6, 6, 0, 0)
		ground.Doors = grid.NewDoorLayer(ground.Grid)
		for r := range ground.Grid.Rows {
			ground.Walls.Set(6, r, r != row)
		}
		ground.Doors.Set(6, row, grid.DoorLocked)
		drag := func(col int32) (*moveAttempt, error) {
			giant := walker("gigante", "enemy", "huge", col, 5)
			a := &moveAttempt{cs: []playdb.Combatant{giant}, target: giant, terrain: ground, to: walkSq(9, 5), mover: bigMoverOf(giant), factor: 1, v: combatViewer{master: true}}
			err := a.planMasterWalk()
			return a, err
		}
		a, err := drag(2)
		if err != nil || a.to != walkSq(4, 5) || !a.made.StoppedEarly || !a.made.LockedDoor || len(a.opened) != 0 {
			t.Errorf("the door on row %d: ends on %v, stopped %v, locked %v, opened %v, error %v", row, a.to, a.made.StoppedEarly, a.made.LockedDoor, a.opened, err)
		}
		_, err = drag(4)
		wantBlockedBy(t, "beside the door", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_DOOR_LOCKED)
	}
}
