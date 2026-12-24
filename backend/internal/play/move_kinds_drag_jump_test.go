package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Jumping with a grappled creature (SRD 5.1, "Moving a Grappled Creature"): a
// jump is movement, so a long jump carries the creature, at twice the cost unless
// it is two sizes smaller. Toren (Medium, Strength 16, 30 ft, a running start)
// stands on (6,7) and holds Goblin 1 (Small) on (6,8). These tests need the
// database (MEURPG_TEST_DATABASE_URL).

func dragJumpCave(t *testing.T) *cave {
	t.Helper()
	c := newCave(t)
	c.fight(t)
	c.mustMove(t, c.master, "Goblin 1", 6, 8)
	c.setConditions(t, c.get(t, c.master), "Goblin 1", "condition:grappled")
	c.execSQL(t, `INSERT INTO combat_holds (grappled_id, encounter_id, grappler_id, escape_dc, created_at) SELECT $1, encounter_id, $2, 10, now() FROM combatants WHERE id = $1`,
		c.id(t, "Goblin 1"), c.id(t, "Toren"))
	c.withRunningStart(t, "Toren")
	return c
}

func longJump(t *testing.T, c *cave, u *user, col, row int32) error {
	t.Helper()
	_, err := c.move(t, u, "Toren", col, row, jumpTo(playv1.JumpKind_JUMP_KIND_LONG))
	return err
}

// wantPair checks where Toren and the goblin stand, what Toren spent and that the
// hold is still there.
func wantPair(t *testing.T, c *cave, toren, goblin [2]int32, usedDft int32) {
	t.Helper()
	mover, held := c.rideRowOf(t, "Toren"), c.rideRowOf(t, "Goblin 1")
	if got := [2]int32{mover.Col, mover.Row}; got != toren || mover.UsedDft != usedDft {
		t.Errorf("Toren on %v with %d spent, want %v with %d", got, mover.UsedDft, toren, usedDft)
	}
	if got := [2]int32{held.Col, held.Row}; got != goblin {
		t.Errorf("the goblin on %v, want %v", got, goblin)
	}
	var holds int
	if err := c.h.pool.QueryRow(t.Context(), `SELECT count(*) FROM combat_holds WHERE grappled_id = $1`, c.id(t, "Goblin 1")).Scan(&holds); err != nil {
		t.Fatalf("count the holds: %v", err)
	}
	if holds != 1 || !slices.Contains(c.who(t, c.master, "Goblin 1").GetConditions(), condGrappled) {
		t.Errorf("holds = %d, conditions = %v; want the goblin still grappled", holds, c.who(t, c.master, "Goblin 1").GetConditions())
	}
}

// Red: the goblin ends behind the landing, still held, and the jump spends 20 ft;
// the log says so, and one undo puts both back with the hold.
func TestALongJumpCarriesTheGrappledCreature(t *testing.T) {
	t.Parallel()
	c := dragJumpCave(t)
	if err := longJump(t, c, c.caio, 8, 7); err != nil {
		t.Fatalf("the jump = %v", err)
	}
	wantPair(t, c, [2]int32{8, 7}, [2]int32{7, 7}, 200)
	for _, u := range []*user{c.master, c.caio} {
		got := lastMove(t, c.log(t, u, c.get(t, u)))
		if got == nil || got.GetJump() != playv1.JumpKind_JUMP_KIND_LONG || got.GetDistanceDft() != 100 || got.GetSpentDft() != 200 || !got.GetMoveDragging() {
			t.Errorf("the log = %v, want a long jump of 100 with 200 spent, dragging", got)
		}
	}
	c.undoLast(t)
	wantPair(t, c, [2]int32{6, 7}, [2]int32{6, 8}, 0)
}

// Red: the limit of the jump is not halved: 15 ft of a 16 ft limit, at 30 ft of
// movement.
func TestAJumpThatDragsKeepsItsLimit(t *testing.T) {
	t.Parallel()
	c := dragJumpCave(t)
	if err := longJump(t, c, c.caio, 9, 7); err != nil {
		t.Fatalf("the 15 ft jump = %v", err)
	}
	wantPair(t, c, [2]int32{9, 7}, [2]int32{8, 7}, 300)
}

// Red: with 15 ft left, a jump of 10 ft costs 20 and is too far; the preview
// lists what the doubled cost allows and agrees with the move.
func TestAJumpThatDragsIsPaidTwiceAndPreviewed(t *testing.T) {
	t.Parallel()
	c := dragJumpCave(t)
	c.execSQL(t, `UPDATE combatants SET movement_used_dft = 150 WHERE id = $1`, c.id(t, "Toren"))
	opts, err := c.jumpOptions(t, c.caio, "Toren")
	if err != nil {
		t.Fatalf("GetMoveOptions(jump) error = %v", err)
	}
	if opts.GetDraggingCombatantId() != c.id(t, "Goblin 1") {
		t.Errorf("dragging = %q, want the goblin", opts.GetDraggingCombatantId())
	}
	one := squareAt(opts, 7, 7)
	if one == nil || one.GetDraggedTo().GetCol() != 6 || one.GetDraggedTo().GetRow() != 7 {
		t.Errorf("(7,7) = %v, want it listed with the goblin on (6,7)", one)
	}
	if two := squareAt(opts, 8, 7); two != nil {
		t.Errorf("(8,7) = %v, want it off the list: it costs 20 ft and 15 are left", two)
	}
	wantBlockedBy(t, "a jump past the movement left", longJump(t, c, c.caio, 8, 7), reasonTooFar)
	if err := longJump(t, c, c.caio, 7, 7); err != nil {
		t.Fatalf("the 5 ft jump = %v", err)
	}
	wantPair(t, c, [2]int32{7, 7}, [2]int32{6, 7}, 250)
}

// Red: the preview of a full jump says where the goblin ends.
func TestTheJumpPreviewSaysWhereTheDraggedCreatureEnds(t *testing.T) {
	t.Parallel()
	c := dragJumpCave(t)
	opts, err := c.jumpOptions(t, c.caio, "Toren")
	if err != nil {
		t.Fatalf("GetMoveOptions(jump) error = %v", err)
	}
	r := squareAt(opts, 8, 7)
	if r == nil || r.GetDraggedTo() == nil || r.GetDraggedTo().GetCol() != 7 || r.GetDraggedTo().GetRow() != 7 {
		t.Errorf("(8,7) = %v, want the goblin left on (7,7)", r)
	}
}

// Red: the square behind is taken by a creature the player sees, or is water: the
// goblin ends on the dry free square touching the landing that is nearest to
// where the jump began, (7,8).
func TestAJumpThatDragsFindsAnotherSquare(t *testing.T) {
	t.Parallel()
	for name, setup := range map[string]func(t *testing.T, c *cave){
		"taken": standAt(map[string][2]int32{"Escudeiro": {7, 7}}),
		"water": func(_ *testing.T, c *cave) { c.terrain.paintSurface(grid.SurfaceWater, grid.Square{Col: 7, Row: 7}) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := dragJumpCave(t)
			setup(t, c)
			c.withRunningStart(t, "Toren")
			if err := longJump(t, c, c.caio, 8, 7); err != nil {
				t.Fatalf("the jump = %v", err)
			}
			wantPair(t, c, [2]int32{8, 7}, [2]int32{7, 8}, 200)
		})
	}
}

// Red: no free square touches the landing.
func TestAJumpThatDragsWithNoRoomIsRefused(t *testing.T) {
	t.Parallel()
	c := dragJumpCave(t)
	c.mustMove(t, c.master, "Escudeiro", 7, 7)
	walledAt([2]int32{9, 7}, [2]int32{7, 8}, [2]int32{8, 8}, [2]int32{9, 8})(t, c)
	c.withRunningStart(t, "Toren")
	err := longJump(t, c, c.caio, 8, 7)
	wantContestBlocked(t, "a jump with no room to drag", err, playv1.ContestBlockedReason_CONTEST_BLOCKED_REASON_NO_ROOM_TO_DRAG)
	wantPair(t, c, [2]int32{6, 7}, [2]int32{6, 8}, 0)
}

// Red: the square behind is held by a creature the player does not see: the
// preview still says the goblin ends there, the move is refused with the generic
// reason, and no other square is chosen.
func TestAJumpThatDragsOntoAHiddenCreatureIsBlocked(t *testing.T) {
	t.Parallel()
	c := dragJumpCave(t)
	c.mustMove(t, c.master, "Goblin 2", 7, 7)
	c.hide(t, "Goblin 2")
	c.withRunningStart(t, "Toren")
	opts, err := c.jumpOptions(t, c.caio, "Toren")
	if err != nil {
		t.Fatalf("GetMoveOptions(jump) error = %v", err)
	}
	if r := squareAt(opts, 8, 7); r == nil || r.GetDraggedTo() == nil || r.GetDraggedTo().GetCol() != 7 || r.GetDraggedTo().GetRow() != 7 {
		t.Errorf("(8,7) = %v, want the goblin left on (7,7): the player does not see who is there", r)
	}
	wantBlockedBy(t, "a jump dragging onto a hidden creature", longJump(t, c, c.caio, 8, 7), reasonMoveBlocked)
	wantPair(t, c, [2]int32{6, 7}, [2]int32{6, 8}, 0)
}

// Red: a creature two sizes smaller is carried at no extra cost.
func TestAJumpCarriesAMuchSmallerCreatureAtNoExtraCost(t *testing.T) {
	t.Parallel()
	c := dragJumpCave(t)
	c.execSQL(t, `UPDATE combatants SET size = 'tiny' WHERE id = $1`, c.id(t, "Goblin 1"))
	if err := longJump(t, c, c.caio, 8, 7); err != nil {
		t.Fatalf("the jump = %v", err)
	}
	wantPair(t, c, [2]int32{8, 7}, [2]int32{7, 7}, 100)
}

// Red: the master's long jump takes the creature along, free.
func TestTheMastersLongJumpTakesTheGrappledCreature(t *testing.T) {
	t.Parallel()
	c := dragJumpCave(t)
	if err := longJump(t, c, c.master, 8, 7); err != nil {
		t.Fatalf("the master's jump = %v", err)
	}
	wantPair(t, c, [2]int32{8, 7}, [2]int32{7, 7}, 0)
}

// Red: a grappled creature on a mount refuses the jump, as it refuses the walk.
func TestAJumpDoesNotTakeAGrappledRiderOffItsMount(t *testing.T) {
	t.Parallel()
	c := dragJumpCave(t)
	c.mustMove(t, c.master, "Pensantus", 2, 7)
	c.mustMove(t, c.master, "Ogro", 4, 8)
	c.sitOn(t, "Goblin 1", "Ogro")
	c.withRunningStart(t, "Toren")
	wantBlockedBy(t, "a jump dragging a rider", longJump(t, c, c.caio, 8, 7), reasonMounted)
}

// Control: a high jump keeps the hold, costs its height and moves nobody.
func TestAHighJumpKeepsTheHoldAndMovesNobody(t *testing.T) {
	t.Parallel()
	c := dragJumpCave(t)
	c.mustMove(t, c.caio, "Toren", 6, 7, highJump(30))
	wantPair(t, c, [2]int32{6, 7}, [2]int32{6, 8}, 30)
}

// Red: with no dry square free beside the landing, the goblin ends in water.
func TestAJumpThatDragsUsesWaterAsTheLastResort(t *testing.T) {
	t.Parallel()
	c := dragJumpCave(t)
	c.mustMove(t, c.master, "Escudeiro", 7, 7)
	walledAt([2]int32{9, 7}, [2]int32{8, 8}, [2]int32{9, 8})(t, c)
	c.terrain.paintSurface(grid.SurfaceWater, grid.Square{Col: 7, Row: 8})
	c.withRunningStart(t, "Toren")
	if err := longJump(t, c, c.caio, 8, 7); err != nil {
		t.Fatalf("the jump = %v", err)
	}
	wantPair(t, c, [2]int32{8, 7}, [2]int32{7, 8}, 200)
}

// What is left each way is halved as what is left is, with the grappled creature in sight or not.
func TestTheWaysAreHalvedWhileDraggingAnUnseenCreature(t *testing.T) {
	t.Parallel()
	for name, hidden := range map[string]bool{"seen": false, "unseen": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := dragJumpCave(t)
			c.givenSpeeds(t, "Toren", 30, 50)
			if hidden {
				c.hide(t, "Goblin 1")
			}
			o := mustModeOptions(t, c, playv1.MoveMode_MOVE_MODE_UNSPECIFIED)
			if o.GetWalkLeftDft() != 150 || o.GetFlyLeftDft() != 250 || o.GetMovementLeftDft() != 250 {
				t.Errorf("walk left %d, fly left %d, left %d; want 150, 250 and 250", o.GetWalkLeftDft(), o.GetFlyLeftDft(), o.GetMovementLeftDft())
			}
		})
	}
}
