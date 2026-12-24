package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A running fight with a creature of 2 x 2 squares (#973) in a space it does not fit: over a wall, over another
// creature or past the edge of the map. It stays there and the fight goes on. These tests need the database. The
// creature is put by SQL.

// putLarge makes the combatant Large with its stored square on (col, row).
func (c *cave) putLarge(t *testing.T, label string, col, row int32) {
	t.Helper()
	c.execSQL(t, `UPDATE combatants SET size = 'large', grid_col = $2, grid_row = $3 WHERE id = $1`, c.id(t, label), col, row)
}

// openFloor is every square of the cave's 24 x 16 as floor.
func openFloor() onlyFloor {
	var out onlyFloor
	for row := range 16 {
		for col := range 24 {
			out = append(out, grid.Square{Col: col, Row: row})
		}
	}
	return out
}

// largeBrisaAttacksAndCasts has Brisa attack Goblin 1 on one turn and cast on it on the next, passing both.
func (c *cave) largeBrisaAttacksAndCasts(t *testing.T, e *playv1.Encounter, roll func(*playv1.RollAttackRequest)) {
	t.Helper()
	c.passTo(t, e, "Brisa")
	if tg := targetOf(c.mustOptions(t, c.bia, c.get(t, c.bia), "Brisa"), maceKey, "Goblin 1"); tg == nil || tg.GetDistanceFt() != 5 || tg.GetTooFar() {
		t.Fatalf("Goblin 1 in Brisa's targets = %v, want 5 ft and in reach", tg)
	}
	hit := c.mustAttack(t, c.bia, c.get(t, c.bia), "Brisa", maceKey, "Goblin 1", roll)
	if got := hit.GetRoll().GetOutcome(); got != playv1.AttackOutcome_ATTACK_OUTCOME_MISS {
		t.Errorf("the attack with a 2 = %v, want a miss", got)
	}
	c.mustEndTurn(t, c.bia, c.get(t, c.bia))
	if got := c.get(t, c.master).GetCurrentCombatantId(); got == c.id(t, "Brisa") {
		t.Error("the turn is still Brisa's after she passed it")
	}

	c.passTo(t, e, "Brisa")
	c.h.roller.queue(20)
	cast := c.mustCast(t, c.bia, e, "Brisa", sacredFlame, nil, c.at(t, "Goblin 1"), noCastRoll)
	if sv := cast.GetCast().GetTargets()[0].GetSave(); sv.GetOutcome() != playv1.SaveOutcome_SAVE_OUTCOME_SAVED || sv.GetDc() != 13 {
		t.Errorf("Goblin 1's save against her Sacred Flame = %v, want saved against DC 13", sv)
	}
	c.mustEndTurn(t, c.bia, c.get(t, c.bia))
}

// largeBrisaSaves has Pensantus catch Brisa in Burning Hands, her d20 a 2 (a halfling rolls a 1 again).
func (c *cave) largeBrisaSaves(t *testing.T, e *playv1.Encounter, dice []int) {
	t.Helper()
	c.passTo(t, e, "Pensantus")
	c.h.roller.queue(dice...)
	c.mustCastArea(t, c.ana, "Pensantus", burningHands, slotOfLevel(1), nil, toward(1, 0))
	sv := c.castTargetsOf(t, c.get(t, c.master))["Brisa"].GetSave()
	if sv.GetOutcome() != playv1.SaveOutcome_SAVE_OUTCOME_FAILED || sv.GetRoll().GetTotal() != 6 || sv.GetDc() != 15 {
		t.Errorf("Brisa's save = %v, want failed with a total of 6 against DC 15", sv)
	}
}

func TestSpaceRunningFightEveryActionStillGoes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name               string
		at, goblin, caster [2]int32
		open               bool
		inside             bool
		attack             func(*playv1.RollAttackRequest)
		burningDice        []int
	}{
		// Brisa on (22..23, 5..6): column 23 is wall.
		{
			name: "over a wall", at: [2]int32{22, 5}, goblin: [2]int32{21, 4}, caster: [2]int32{21, 6}, burningDice: []int{2, 2},
			// She squeezes there: two d20 on her attack and on her Dexterity save.
			attack: func(r *playv1.RollAttackRequest) { r.D20Faces = []int32{2, 2} },
		},
		// Brisa on (17..18, 5..6): Goblin 2 is on (18, 6).
		{name: "over a creature", at: [2]int32{17, 5}, goblin: [2]int32{16, 5}, caster: [2]int32{16, 6}, inside: true, attack: d20(2), burningDice: []int{2, 2}},
		// Brisa on (23..24, 7..8), open floor: column 24 is past the edge.
		{name: "past the edge", at: [2]int32{23, 7}, goblin: [2]int32{22, 7}, caster: [2]int32{22, 8}, open: true, attack: d20(2), burningDice: []int{2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newAreaCave(t)
			e := c.spaceFight(t)
			if tc.open {
				c.h.svc.terrain = openFloor()
			}
			c.aim(t, map[string][2]int32{"Goblin 1": tc.goblin, "Pensantus": tc.caster})
			if tc.inside {
				c.execSQL(t, `UPDATE combatants SET grid_col = 18, grid_row = 6 WHERE id = $1`, c.id(t, "Goblin 2"))
			}
			c.putLarge(t, "Brisa", tc.at[0], tc.at[1])

			c.largeBrisaAttacksAndCasts(t, e, tc.attack)
			c.largeBrisaSaves(t, e, tc.burningDice)
			wantSquare(t, c, "Brisa", tc.at)
		})
	}
}

func TestSpaceRunningFightOverlappingSpacesReachBothWays(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, ogre, toren string
		at                [2]int32
	}{
		// The ogre on (17..18, 5..6); Toren on (18, 6).
		{"one square inside the ogre", "large", "medium", [2]int32{18, 6}},
		// The ogre on (17..18, 5..6); Toren on (18..19, 6..7): they share (18, 6).
		{"two big spaces", "large", "large", [2]int32{18, 6}},
		// A Huge ogre on (17..19, 5..7); Toren on (19, 7), its third column and row.
		{"a huge ogre", "huge", "medium", [2]int32{19, 7}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			e := c.spaceFight(t)
			c.mustMove(t, c.master, "Ogro", 17, 5)
			c.execSQL(t, `UPDATE combatants SET size = $2 WHERE id = $1`, c.id(t, "Ogro"), tc.ogre)
			c.execSQL(t, `UPDATE combatants SET size = $2, grid_col = $3, grid_row = $4 WHERE id = $1`, c.id(t, "Toren"), tc.toren, tc.at[0], tc.at[1])
			for _, side := range []struct {
				attacker, key, target string
				u                     *user
			}{{"Toren", battleaxe, "Ogro", c.caio}, {"Ogro", sword, "Toren", c.master}} {
				c.passTo(t, e, side.attacker)
				tg := targetOf(c.mustOptions(t, side.u, c.get(t, side.u), side.attacker), side.key, side.target)
				if tg == nil || tg.GetDistanceFt() != 0 || tg.GetTooFar() {
					t.Fatalf("%s in %s's targets = %v, want 0 ft and in reach", side.target, side.attacker, tg)
				}
				hit := c.mustAttack(t, side.u, c.get(t, side.u), side.attacker, side.key, side.target, d20(2))
				if got := hit.GetRoll().GetOutcome(); got != playv1.AttackOutcome_ATTACK_OUTCOME_MISS {
					t.Errorf("%s's attack with a 2 = %v, want a miss", side.attacker, got)
				}
			}
		})
	}
}

// The ogre on (7..8, 9..10): column 7 is wall, column 8 floor. Toren on (6, 10) has the wall between him and the floor
// of its space; Pensantus on (9, 9) does not.
func TestRN10_SpaceRunningFightAWallSquareIsNotSeenAndTheOthersSeeIt(t *testing.T) {
	t.Parallel()
	f := newFogCave(t)
	f.spaceFight(t)
	f.groupVision(t, false)
	f.aim(t, map[string][2]int32{"Toren": {6, 10}, "Pensantus": {9, 9}})
	f.putLarge(t, "Ogro", 7, 9)
	for _, sq := range [][2]int{{7, 9}, {7, 10}, {8, 9}, {8, 10}} {
		if f.seesSquare(t, f.caio, sq[0], sq[1]) {
			t.Fatalf("the fixture: Toren's player sees %v", sq)
		}
	}
	if !f.seesSquare(t, f.ana, 8, 9) {
		t.Fatal("the fixture: Pensantus's player does not see (8, 9)")
	}
	if got := npcLabels(f.get(t, f.caio)); slices.Contains(got, "Ogro") {
		t.Errorf("Toren's player receives %v, want no ogre: he has only its wall squares in front of him", got)
	}
	if got := npcLabels(f.get(t, f.ana)); !slices.Contains(got, "Ogro") {
		t.Errorf("Pensantus's player receives %v, want the ogre", got)
	}
}

// The ogre on (22..23, 5..6): column 23 is wall. The sun is painted first on (21, 5), under no square of it, then on
// (23, 5), a wall square of it, and last a darkness lies on (23, 5).
func TestSpaceRunningFightABigCreatureIsInTheSunByAnySquare(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	e := c.spaceFight(t)
	c.putLarge(t, "Ogro", 22, 5)
	inSun := func(what string, want bool) {
		t.Helper()
		if got := c.who(t, c.master, "Ogro").GetInSunlight(); got != want {
			t.Errorf("%s: the ogre in sunlight = %v, want %v", what, got, want)
		}
	}
	c.mustSunlight(t, e, func(r *playv1.SetSunlightRequest) {
		r.On, r.Scope, r.AddSquares = true, playv1.SunlightScope_SUNLIGHT_SCOPE_SQUARES, []*playv1.SunlightSquare{sunSq(21, 5)}
	})
	inSun("no painted square under it", false)
	c.mustSunlight(t, e, func(r *playv1.SetSunlightRequest) {
		r.On, r.AddSquares = true, []*playv1.SunlightSquare{sunSq(23, 5)}
	})
	inSun("a painted square in a wall", true)
	c.zoneAt(t, darknessKey, "Toren", grid.Square{Col: 23, Row: 5})
	inSun("the painted square in darkness", false)
}

func TestSpaceRunningFightAWalkOutIsNotBlockedByWhatItStandsOn(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		at, to   [2]int32
		creature bool
		walls    []grid.Square
		used     int32 // tenths of a foot
	}{
		// Toren on (17..18, 5..6): a wall is on (18, 6). The first step, to (17..18, 6..7), still holds it and ends squeezed
		// (5 ft and 5 ft more); the second, onto open floor at (17..18, 7..8), costs 5 ft.
		{name: "along a wall", at: [2]int32{17, 5}, to: [2]int32{17, 7}, walls: []grid.Square{{Col: 18, Row: 6}}, used: 150},
		// Toren on (23..24, 7..8): (23, 7) and (23, 8) are wall, column 24 is past the edge. The first step, to (22..23, 7..8),
		// ends squeezed on the wall; the second, to (21..22, 7..8), is whole.
		{name: "out of the wall and the edge", at: [2]int32{23, 7}, to: [2]int32{21, 7}, used: 150},
		// Toren on (17..18, 5..6): an enemy of one square, Medium, is on (18, 6).
		{name: "off a creature", at: [2]int32{17, 5}, to: [2]int32{19, 5}, creature: true, used: 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			c.spaceFight(t)
			c.terrain.addWalls(tc.walls...)
			if tc.creature {
				c.execSQL(t, `UPDATE combatants SET size = 'medium', grid_col = 18, grid_row = 6 WHERE id = $1`, c.id(t, "Goblin 2"))
			}
			c.putLarge(t, "Toren", tc.at[0], tc.at[1])
			if _, err := c.move(t, c.caio, "Toren", tc.to[0], tc.to[1]); err != nil {
				t.Fatalf("the walk out error = %v", err)
			}
			toren := c.who(t, c.caio, "Toren")
			if toren.GetCol() != tc.to[0] || toren.GetRow() != tc.to[1] || toren.GetMovementUsedDft() != tc.used || toren.GetMovementLeftDft() != 300-tc.used {
				t.Errorf("Toren on (%d, %d), used %d, left %d; want %v, %d and %d", toren.GetCol(), toren.GetRow(), toren.GetMovementUsedDft(), toren.GetMovementLeftDft(), tc.to, tc.used, 300-tc.used)
			}
		})
	}
}

// Toren on (17..18, 5..6) with an enemy of one square, Medium, on (18, 6): (18..19, 5..6) still holds it.
func TestSpaceRunningFightAWalkMustEndWhollyFree(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.spaceFight(t)
	c.execSQL(t, `UPDATE combatants SET size = 'medium', grid_col = 18, grid_row = 6 WHERE id = $1`, c.id(t, "Goblin 2"))
	c.putLarge(t, "Toren", 17, 5)
	_, err := c.move(t, c.caio, "Toren", 18, 5)
	wantBlockedBy(t, "a walk that ends over the creature", err, reasonOccupied)
	if toren := c.who(t, c.caio, "Toren"); toren.GetCol() != 17 || toren.GetRow() != 5 || toren.GetMovementUsedDft() != 0 {
		t.Errorf("Toren on (%d, %d) with %d used, want (17, 5) and nothing", toren.GetCol(), toren.GetRow(), toren.GetMovementUsedDft())
	}
}

func TestSpaceRunningFightAWalkOfAMisplacedCreatureCannotEndOnAWallOrPastTheEdge(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		at, to [2]int32
		walls  []grid.Square
		open   bool
	}{
		// Toren on (17..18, 5..6): walls on (17..18, 6..7), every square of (17..18, 6..7).
		{name: "on a wall", at: [2]int32{17, 5}, to: [2]int32{17, 6}, walls: []grid.Square{{Col: 17, Row: 6}, {Col: 18, Row: 6}, {Col: 17, Row: 7}, {Col: 18, Row: 7}}},
		// Toren on (23..24, 7..8), open floor: column 24 is past the edge, and (23..24, 6..7) passes it too.
		{name: "past the edge", at: [2]int32{23, 7}, to: [2]int32{23, 6}, open: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			c.spaceFight(t)
			if tc.open {
				c.h.svc.terrain = openFloor()
			}
			c.terrain.addWalls(tc.walls...)
			c.putLarge(t, "Toren", tc.at[0], tc.at[1])
			_, err := c.move(t, c.caio, "Toren", tc.to[0], tc.to[1])
			wantBlockedBy(t, "the walk", err, reasonMoveBlocked)
			toren := c.who(t, c.caio, "Toren")
			if toren.GetCol() != tc.at[0] || toren.GetRow() != tc.at[1] || toren.GetMovementUsedDft() != 0 {
				t.Errorf("Toren on (%d, %d) with %d used, want %v and nothing", toren.GetCol(), toren.GetRow(), toren.GetMovementUsedDft(), tc.at)
			}
		})
	}
}

// Toren on (17..18, 5..6) with a wall on (18, 6): the step down, to (17..18, 6..7), ends squeezed on the wall, so it
// costs 5 ft and 5 ft more.
func TestSpaceRunningFightAWalkOfAMisplacedCreatureEndsSqueezedBesideAWall(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.spaceFight(t)
	c.terrain.addWalls(grid.Square{Col: 18, Row: 6})
	c.putLarge(t, "Toren", 17, 5)
	c.mustMove(t, c.caio, "Toren", 17, 6)
	toren := c.who(t, c.caio, "Toren")
	if toren.GetCol() != 17 || toren.GetRow() != 6 || toren.GetMovementUsedDft() != 100 || !toren.GetSqueezed() {
		t.Errorf("Toren on (%d, %d), used %d, squeezed %v; want (17, 6), 100 and squeezed", toren.GetCol(), toren.GetRow(), toren.GetMovementUsedDft(), toren.GetSqueezed())
	}
}

// Toren on (22..23, 5..6): column 23 is wall. Walls on columns 21 and 22, rows 4 to 7, his own two floor squares among
// them: every step from where he stands lands on walls alone or passes the edge.
func TestSpaceRunningFightAMisplacedCreatureWithNoFreeEndIsMovedByTheMaster(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.spaceFight(t)
	c.terrain.addWalls(grid.Square{Col: 21, Row: 4}, grid.Square{Col: 21, Row: 5}, grid.Square{Col: 21, Row: 6}, grid.Square{Col: 21, Row: 7},
		grid.Square{Col: 22, Row: 4}, grid.Square{Col: 22, Row: 5}, grid.Square{Col: 22, Row: 6}, grid.Square{Col: 22, Row: 7})
	c.putLarge(t, "Toren", 22, 5)
	opts, err := c.options(t, c.caio, "Toren")
	if err != nil {
		t.Fatalf("GetMoveOptions() error = %v", err)
	}
	if i := slices.IndexFunc(opts.GetReachable(), func(r *playv1.ReachableSquare) bool { return r.GetCol() != 22 || r.GetRow() != 5 }); i >= 0 {
		t.Errorf("the options list %v as reachable, want no free end", opts.GetReachable()[i])
	}
	_, err = c.move(t, c.caio, "Toren", 20, 5)
	wantBlockedBy(t, "a walk with no free end", err, reasonMoveBlocked)
	if toren := c.who(t, c.caio, "Toren"); toren.GetCol() != 22 || toren.GetRow() != 5 || toren.GetMovementUsedDft() != 0 {
		t.Errorf("Toren on (%d, %d) with %d used, want (22, 5) and nothing", toren.GetCol(), toren.GetRow(), toren.GetMovementUsedDft())
	}
	c.mustMove(t, c.master, "Toren", 17, 5) // (17..18, 5..6): open floor
	if toren := c.who(t, c.caio, "Toren"); toren.GetCol() != 17 || toren.GetRow() != 5 || toren.GetMovementUsedDft() != 0 {
		t.Errorf("after the master's move Toren on (%d, %d) with %d used, want (17, 5) and nothing", toren.GetCol(), toren.GetRow(), toren.GetMovementUsedDft())
	}
}

// ogreOverGoblin puts the ogre on (17..18, 5..6) and Goblin 2 on (18, 6), a square of it.
func (c *cave) ogreOverGoblin(t *testing.T) {
	t.Helper()
	c.mustMove(t, c.master, "Ogro", 17, 5)
	c.execSQL(t, `UPDATE combatants SET grid_col = 18, grid_row = 6 WHERE id = $1`, c.id(t, "Goblin 2"))
}

// The ogre on (17..18, 5..6) with Goblin 2 on (18, 6). Of the ogre's squares the cube holds (18, 6) alone.
func TestSpaceRunningFightAnAreaCatchesByASquareOverACreature(t *testing.T) {
	t.Parallel()
	c := newAreaCave(t)
	e := c.spaceFight(t)
	c.passTo(t, e, "Pensantus")
	c.aim(t, map[string][2]int32{"Pensantus": {17, 7}})
	c.ogreOverGoblin(t)
	// The cube toward the east holds columns 18 to 20, rows 6 to 8.
	res, err := c.preview(t, c.ana, "Pensantus", thunderwave, slotOfLevel(1), nil, toward(1, 0))
	if err != nil {
		t.Fatalf("PreviewSpellArea() error = %v", err)
	}
	if got := labelsOfTargets(res); !slices.Equal(got, []string{"Goblin 2", "Ogro"}) {
		t.Errorf("the area holds %v, want Goblin 2 and the ogre", got)
	}
}

// The ogre on (17..18, 5..6) with Toren on (18, 6). A moonbeam zone lies on (18, 6) alone.
func TestSpaceRunningFightAZoneCatchesAtTheTurnStartByASquareOverACreature(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	e := c.spaceFight(t)
	c.mustMove(t, c.master, "Ogro", 17, 5)
	c.execSQL(t, `UPDATE combatants SET grid_col = 18, grid_row = 6 WHERE id = $1`, c.id(t, "Toren"))
	c.zoneAt(t, moonbeamKey, "Pensantus", grid.Square{Col: 18, Row: 6})
	c.h.roller.queue(20)
	c.passTo(t, e, "Ogro")
	if got := c.zoneReasons(t, moonbeamKey); !slices.Equal(got, []string{zoneWhyStart}) {
		t.Errorf("caught for %v, want one start", got)
	}
	var ogre bool
	if err := c.h.pool.QueryRow(t.Context(), `SELECT hit_marks ? $1 FROM spell_zones`, c.id(t, "Ogro")).Scan(&ogre); err != nil || !ogre {
		t.Errorf("the zone's mark of the ogre = %v, %v; want one", ogre, err)
	}
}

// The ogre on (17..18, 5..6) with Goblin 2 on (18, 6). A trap is on (18, 6) alone, and the master fires it.
func TestSpaceRunningFightATrapCatchesByASquareOverACreature(t *testing.T) {
	t.Parallel()
	r := newTrapRig(t)
	hole := r.trap(t, "Fosso Dourado", 18, 6, pit("1d6"))
	r.spaceFight(t)
	r.ogreOverGoblin(t)
	r.h.roller.queue(4, 4)
	res, err := r.fireByHand(t, hole)
	if err != nil {
		t.Fatalf("FireTrap() error = %v", err)
	}
	var got []string
	for _, caught := range res.GetFiring().GetCaught() {
		got = append(got, caught.GetTargetLabel())
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"Goblin 2", "Ogro"}) {
		t.Errorf("the trap caught %v, want Goblin 2 and the ogre", got)
	}
}

// The ogre on (17..18, 5..6) with Goblin 2, hidden, on (18, 6). The line from Pensantus on (17, 7) to Goblin 1 on
// (19, 5) crosses (18, 6) alone: her player does not see Goblin 2, so the cover she reads is the ogre's.
func TestSpaceRunningFightASquareOverACreatureGivesHalfCover(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	e := c.spaceFight(t)
	c.passTo(t, e, "Pensantus")
	c.aim(t, map[string][2]int32{"Pensantus": {17, 7}, "Goblin 1": {19, 5}})
	c.ogreOverGoblin(t)
	c.hide(t, "Goblin 2")
	if tg := c.coverOfFireBolt(t, "Goblin 1"); tg.GetCover() != playv1.CoverDegree_COVER_DEGREE_HALF || tg.GetCoverSource() != playv1.CoverSource_COVER_SOURCE_MAP {
		t.Errorf("Goblin 1 = %v, want half cover from the map", tg)
	}
}

// Toren on (17..18, 5..6) with a wall on every square from (16, 4) to (19, 7), his own four among them: no step finds a
// square of his new space to squeeze into.
func TestSpaceRunningFightWithNoFreeEndTheMasterMovesIt(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.spaceFight(t)
	var ring []grid.Square
	for row := 4; row <= 7; row++ {
		for col := 16; col <= 19; col++ {
			ring = append(ring, grid.Square{Col: col, Row: row})
		}
	}
	c.terrain.addWalls(ring...)
	c.putLarge(t, "Toren", 17, 5)
	opts, err := c.options(t, c.caio, "Toren")
	if err != nil {
		t.Fatalf("GetMoveOptions() error = %v", err)
	}
	if i := slices.IndexFunc(opts.GetReachable(), func(r *playv1.ReachableSquare) bool { return r.GetCol() != 17 || r.GetRow() != 5 }); i >= 0 {
		t.Errorf("the options list %v as reachable, want no free end", opts.GetReachable()[i])
	}
	_, err = c.move(t, c.caio, "Toren", 18, 5)
	wantBlockedBy(t, "a walk with no free end", err, reasonMoveBlocked)
	c.mustMove(t, c.master, "Toren", 20, 7)
	if toren := c.who(t, c.caio, "Toren"); toren.GetCol() != 20 || toren.GetRow() != 7 || toren.GetMovementUsedDft() != 0 {
		t.Errorf("after the master's move Toren on (%d, %d) with %d used, want (20, 7) and nothing", toren.GetCol(), toren.GetRow(), toren.GetMovementUsedDft())
	}
}

// The ogre on (17..18, 5..6); Toren, of one square, on (17, 6): (18, 6) costs as an occupied square, (19, 6) does not.
func TestSpaceRunningFightACreatureInsideABigOnePaysToWalkOut(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.spaceFight(t)
	c.mustMove(t, c.master, "Ogro", 17, 5)
	c.execSQL(t, `UPDATE combatants SET grid_col = 17, grid_row = 6 WHERE id = $1`, c.id(t, "Toren"))
	if _, err := c.move(t, c.caio, "Toren", 19, 6); err != nil {
		t.Fatalf("the walk out error = %v", err)
	}
	toren := c.who(t, c.caio, "Toren")
	if toren.GetCol() != 19 || toren.GetRow() != 6 || toren.GetMovementUsedDft() != 150 || toren.GetMovementLeftDft() != 150 {
		t.Errorf("Toren on (%d, %d), used %d, left %d; want (19, 6), 150 and 150", toren.GetCol(), toren.GetRow(), toren.GetMovementUsedDft(), toren.GetMovementLeftDft())
	}
}

// The ogre on (23..24, 2..3) and Toren on (23..24, 7..8): column 23 is wall, column 24 is past the edge. Goblin 1 is
// on (22, 7), beside Toren.
func TestSpaceRunningFightNoReadFailsPastTheEdge(t *testing.T) {
	t.Parallel()
	f := newFogCave(t)
	f.h.vision.SetService(f.msvc)
	f.spaceFight(t)
	f.mustMove(t, f.master, "Goblin 1", 22, 7)
	f.putLarge(t, "Ogro", 23, 2)
	f.putLarge(t, "Toren", 23, 7)

	f.wantPastTheEdgeRead(t)
	f.wantMapReadsPastTheEdge(t)
}

// wantPastTheEdgeRead checks what the combat answers with the two creatures past the edge.
func (f *fogCave) wantPastTheEdgeRead(t *testing.T) {
	t.Helper()
	for label, want := range map[string][2]int32{"Ogro": {23, 2}, "Toren": {23, 7}} {
		c := f.who(t, f.master, label)
		if c.GetCol() != want[0] || c.GetRow() != want[1] || c.GetSpaceSquares() != 2 {
			t.Errorf("the master reads %s on (%d, %d) with %d squares, want %v and 2", label, c.GetCol(), c.GetRow(), c.GetSpaceSquares(), want)
		}
	}
	for name, u := range map[string]*user{"caio": f.caio, "ana": f.ana, "bia": f.bia} {
		if toren := f.who(t, u, "Toren"); toren.GetCol() != 23 || toren.GetRow() != 7 {
			t.Errorf("%s reads Toren on (%d, %d), want (23, 7)", name, toren.GetCol(), toren.GetRow())
		}
	}
	opts, err := f.options(t, f.caio, "Toren")
	if err != nil || opts.GetMovementLeftDft() != 300 {
		t.Errorf("GetMoveOptions() = %d left, %v; want 300", opts.GetMovementLeftDft(), err)
	}
	for name, u := range map[string]*user{"master": f.master, "caio": f.caio} {
		turn := f.mustOptions(t, u, f.get(t, u), "Toren")
		if tg := targetOf(turn, battleaxe, "Goblin 1"); name == "master" && (tg == nil || tg.GetDistanceFt() != 5) {
			t.Errorf("Goblin 1 in Toren's targets = %v, want 5 ft", tg)
		}
	}
}

// wantMapReadsPastTheEdge checks the table screen and the map.
func (f *fogCave) wantMapReadsPastTheEdge(t *testing.T) {
	t.Helper()
	screen, err := f.getScreen(t, f.master)
	if err != nil || screen.GetStage().GetKind() != kCombat {
		t.Errorf("GetTableScreen() = %v, %v; want the combat", screen.GetStage().GetKind(), err)
	}
	for name, u := range map[string]*user{"master": f.master, "caio": f.caio} {
		res, err := f.mapsAs(u).GetMap(t.Context(), connect.NewRequest(&mapsv1.GetMapRequest{CampaignId: f.campaignID, MapId: f.mapID}))
		if err != nil || res.Msg.GetMap().GetId() != f.mapID {
			t.Errorf("%s: GetMap() = %v, %v; want the cave's map", name, res, err)
		}
		vis, err := f.mapsAs(u).GetMapVision(t.Context(), connect.NewRequest(&mapsv1.GetMapVisionRequest{CampaignId: f.campaignID, MapId: f.mapID}))
		if err != nil || vis.Msg.GetGridColumns() != 24 {
			t.Errorf("%s: GetMapVision() = %d columns, %v; want 24", name, vis.Msg.GetGridColumns(), err)
		}
	}
}
