package play

import (
	"maps"
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	maplink "github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The walk of a creature of one square or more over plain values (#973): no database.

// walkAttempt is who's walk to a square over an open map, as planWalk reads it.
func walkAttempt(cs []playdb.Combatant, who playdb.Combatant, v combatViewer, to grid.Square) (*moveAttempt, playerPlan) {
	terrain := grid.Terrain{Grid: grid.Grid{Columns: 12, Rows: 12}}
	a := &moveAttempt{cs: cs, target: who, v: v, to: to, terrain: terrain, th: &trapHook{}, factor: 1, req: moveRequest{legendary: "x"}}
	p := playerPlan{
		terrain: terrain, seen: occupantsFor(cs, who, v), all: occupantsFor(cs, who, combatViewer{master: true}),
		mover: bigMoverOf(who), origin: squareOfCombatant(who), leftDFt: 300,
	}
	return a, p
}

// A hidden ogre stops the walk short on any of its squares, as its one square would.
func TestRN10_SpaceUnitAHiddenOgreStopsTheWalkOnEverySquare(t *testing.T) {
	t.Parallel()
	ogre := walker("ogre", "enemy", "large", 5, 5)
	for _, tc := range []struct{ from, to, want grid.Square }{
		{walkSq(5, 3), walkSq(5, 5), walkSq(5, 4)},
		{walkSq(6, 3), walkSq(6, 5), walkSq(6, 4)},
		{walkSq(5, 8), walkSq(5, 6), walkSq(5, 7)},
		{walkSq(6, 8), walkSq(6, 6), walkSq(6, 7)},
	} {
		toren := walker("toren", "party", "medium", int32Of(tc.from.Col), int32Of(tc.from.Row))
		v := combatViewer{unseen: map[string]bool{"ogre": true}}
		a, p := walkAttempt([]playdb.Combatant{toren, ogre}, toren, v, tc.to)
		if err := a.planWalk(p); err != nil {
			t.Fatalf("planWalk to %v: %v", tc.to, err)
		}
		if a.to != tc.want || a.cost != 50 || !a.made.StoppedEarly {
			t.Errorf("walk onto %v ends on %v, cost %d, stopped %v; want %v, 50 and stopped", tc.to, a.to, a.cost, a.made.StoppedEarly, tc.want)
		}
	}
}

// A walk ending on, or crossing, a far square of a creature the mover sees is refused; only the master is told a size.
func TestSpaceUnitAWalkIntoAFarSquareIsRefused(t *testing.T) {
	t.Parallel()
	ogre, toren := walker("ogre", "enemy", "large", 5, 5), walker("toren", "party", "medium", 6, 9)
	big := walker("big", "party", "large", 7, 9)
	for _, tc := range []struct {
		name   string
		who    playdb.Combatant
		master bool
		to     grid.Square
		want   playv1.EncounterBlockedReason
		size   int32
	}{
		{"ends on the far square", toren, false, walkSq(6, 6), reasonOccupied, 0},
		{"crosses the far square", toren, false, walkSq(6, 4), reasonEnemy, 0},
		{"a big one ends over it, a player", big, false, walkSq(6, 6), reasonOccupied, 0},
		{"a big one ends over it, the master", big, true, walkSq(6, 6), reasonOccupied, 2},
	} {
		a, p := walkAttempt([]playdb.Combatant{toren, big, ogre}, tc.who, combatViewer{master: tc.master}, tc.to)
		if got := wantBlockedBy(t, tc.name, a.planWalk(p), tc.want).GetSpaceSquares(); got != tc.size {
			t.Errorf("%s: space_squares = %d, want %d", tc.name, got, tc.size)
		}
	}
}

// One square for one, the occupants of a move are what the stored squares say.
func TestSpaceUnitOccupantsOfOneSquareCreaturesAreByTheirSquares(t *testing.T) {
	t.Parallel()
	r := newDraws(7)
	sizes, sides := []string{"tiny", "small", "medium"}, []string{"party", "enemy"}
	for n := range 2000 {
		var cs []playdb.Combatant
		for i := range 2 + r.IntN(6) {
			c := walker(string(rune('a'+i)), sides[r.IntN(2)], sizes[r.IntN(3)], int32Of(r.IntN(3)), int32Of(r.IntN(3)))
			c.Defeated = r.IntN(6) == 0
			cs = append(cs, c)
		}
		v := combatViewer{unseen: map[string]bool{"c": r.IntN(2) == 0}}
		want := grid.OccupantMap{}
		for _, o := range cs[1:] {
			if o.Defeated || !v.sees(o) {
				continue
			}
			cur := want[squareOfCombatant(o)]
			cur.Size = max(cur.Size, sizeToGrid[o.Size])
			// What stands where the mover stands is passed like a friend.
			cur.Hostile = cur.Hostile || (o.Side != cs[0].Side && squareOfCombatant(o) != squareOfCombatant(cs[0]))
			want[squareOfCombatant(o)] = cur
		}
		if got := occupantsFor(cs, cs[0], v); !maps.Equal(got, want) {
			t.Fatalf("case %d: occupants = %v, want %v", n, got, want)
		}
	}
}

// Only leaving the reach of the whole space, and of the whole of the reactor's, provokes.
func TestSpaceUnitOpportunityGoesBySpaces(t *testing.T) {
	t.Parallel()
	ogre := []candidate{{who: walker("ogre", "enemy", "large", 5, 5), reachFt: 5, side: 2}}
	one := func(at grid.Square) grid.Space { return grid.Space{At: at} }
	if got := provokedBy(grid.Terrain{}, ogre, one(walkSq(4, 5)), walkSq(4, 7)); len(got) != 0 {
		t.Errorf("walking along the ogre provokes %v", got)
	}
	if got := provokedBy(grid.Terrain{}, ogre, one(walkSq(7, 6)), walkSq(9, 6)); len(got) != 1 || got[0].left != walkSq(7, 6) {
		t.Errorf("leaving its far side = %v, want one offer left at (7, 6)", got)
	}
	big := grid.Space{At: walkSq(3, 5), Side: 2} // its (c+1) is beside the ogre
	if got := provokedBy(grid.Terrain{}, ogre, big, walkSq(1, 5)); len(got) != 1 {
		t.Errorf("a big mover leaving = %v, want one offer", got)
	}
}

// A trap fires when any square of the mover's space comes down in it.
func TestSpaceUnitATrapIsEnteredByAnySquareOfALanding(t *testing.T) {
	t.Parallel()
	th := &trapHook{traps: []maplink.Trap{{PointID: "p", Squares: []grid.Square{walkSq(3, 3)}}}, space: grid.Space{Side: 2}}
	th.landed(walkSq(2, 2))
	if len(th.entered) == 0 {
		t.Error("the far square came down on the trap and it did not fire")
	}
}

// The master's walk cut short before a locked door ends where it has room, squeezed or not.
func TestSpaceUnitTheMastersCutShortWalkKeepsItsSpaceFree(t *testing.T) {
	t.Parallel()
	ogre := walker("ogre", "enemy", "large", 0, 0)
	g := grid.Grid{Columns: 8, Rows: 4}
	terrain := grid.Terrain{Grid: g, Walls: grid.NewLayer(g), Doors: grid.NewDoorLayer(g)}
	terrain.Doors.Set(5, 1, grid.DoorLocked)
	terrain.Walls.Set(4, 0, true)
	a := &moveAttempt{cs: []playdb.Combatant{ogre}, target: ogre, terrain: terrain, to: walkSq(5, 0), mover: bigMoverOf(ogre)}
	if err := a.planMasterWalk(); err != nil {
		t.Fatalf("planMasterWalk: %v", err)
	}
	if a.to != walkSq(3, 0) || !a.made.StoppedEarly || !a.made.LockedDoor {
		t.Errorf("the walk ends on %v, stopped %v, locked %v; want (3, 0), squeezed, stopped before the lock", a.to, a.made.StoppedEarly, a.made.LockedDoor)
	}
}

// bigMoverOf is the mover of a walk, as walkerWith makes it.
func bigMoverOf(c playdb.Combatant) grid.Mover {
	m := moverOf(c)
	m.Side = sizeToGrid[c.Size].Side()
	return m
}

// A locked door in a passage one square wide stops the master's walk of a big creature: it does not squeeze past it.
func TestSpaceUnitTheMastersWalkDoesNotSqueezePastALockedDoor(t *testing.T) {
	t.Parallel()
	a, err := masterWalk(walker("ogre", "enemy", "large", 0, 0), nil, walkSq(3, 0), walkSq(3, 1), walkSq(6, 0))
	if err != nil {
		t.Fatalf("planMasterWalk: %v", err)
	}
	if a.to != walkSq(2, 0) || !a.made.StoppedEarly || !a.made.LockedDoor {
		t.Errorf("the walk ends on %v, stopped %v, locked %v; want (2, 0), against the lock", a.to, a.made.StoppedEarly, a.made.LockedDoor)
	}
}

// A dragged creature never ends on a far square of a creature.
func TestSpaceUnitDragRoomReadsTheWholeSpace(t *testing.T) {
	t.Parallel()
	cs := []playdb.Combatant{walker("toren", "party", "medium", 0, 0), walker("gob", "enemy", "small", 1, 0), walker("ogre", "party", "large", 2, 1)}
	v := combatViewer{unseen: map[string]bool{"ogre": true}}
	if dragRoom(cs, cs[0], cs[1], walkSq(3, 2), nil) || !dragRoom(cs, cs[0], cs[1], walkSq(3, 2), &v) {
		t.Error("the far square of the ogre is free for the server, or taken for who does not see it")
	}
	if !slices.ContainsFunc(cs, func(o playdb.Combatant) bool { return o.ID == "ogre" }) {
		t.Error("dragRoom changed the list it was given")
	}
}

// masterWalk is the master's walk of who from (0, 0) past a locked door.
func masterWalk(who playdb.Combatant, others []playdb.Combatant, door, wall, to grid.Square) (*moveAttempt, error) {
	g := grid.Grid{Columns: 8, Rows: 4}
	terrain := grid.Terrain{Grid: g, Walls: grid.NewLayer(g), Doors: grid.NewDoorLayer(g)}
	terrain.Doors.Set(door.Col, door.Row, grid.DoorLocked)
	terrain.Walls.Set(wall.Col, wall.Row, true)
	a := &moveAttempt{
		cs: append([]playdb.Combatant{who}, others...), target: who, terrain: terrain, to: to,
		mover: bigMoverOf(who),
	}
	err := a.planMasterWalk()
	return a, err
}

func TestSpaceUnitTheMastersCutShortWalkOfOneSquareStaysOutOfABigOne(t *testing.T) {
	t.Parallel()
	a, err := masterWalk(walker("gob", "enemy", "small", 0, 0), []playdb.Combatant{walker("ogre", "enemy", "large", 3, 0)},
		walkSq(5, 0), walkSq(7, 3), walkSq(7, 0))
	if err != nil || a.to != walkSq(2, 0) {
		t.Errorf("the walk ends on %v (%v), want (2, 0)", a.to, err)
	}
}

func TestSpaceUnitTheMastersWalkThatGoesNowhereIsRefused(t *testing.T) {
	t.Parallel()
	_, err := masterWalk(walker("ogre", "enemy", "large", 0, 0), nil, walkSq(1, 0), walkSq(1, 1), walkSq(6, 0))
	if err == nil {
		t.Error("a walk that ends where it started before a locked door was not refused")
	}
}

// A walk that enters a trap takes every trap under the whole space at that step.
func TestSpaceUnitABigWalkEntersEveryTrapOfItsStep(t *testing.T) {
	t.Parallel()
	th := &trapHook{traps: []maplink.Trap{
		{PointID: "p", Squares: []grid.Square{walkSq(3, 0)}}, {PointID: "q", Squares: []grid.Square{walkSq(3, 1)}},
	}, space: grid.Space{Side: 2}, origin: walkSq(0, 0)}
	th.marked(grid.Stopped{Marked: true, MarkedAt: walkSq(3, 0)}, walkSq(6, 0))
	if len(th.entered) != 2 {
		t.Errorf("entered %d traps, want 2", len(th.entered))
	}
}

// draws is a small deterministic generator (xorshift64): the drawn cases are the same on every run.
type draws struct{ state uint64 }

func newDraws(seed uint64) *draws { return &draws{state: seed*0x9E3779B97F4A7C15 + 1} }

// IntN is a number from 0 to n-1.
func (d *draws) IntN(n int) int {
	d.state ^= d.state << 13
	d.state ^= d.state >> 7
	d.state ^= d.state << 17
	return int(uint32(d.state>>32)) % n
}
