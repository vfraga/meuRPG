package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The long jump of a creature of 2 x 2 squares over plain values (#973): no database.

// jumpAttempt is who's long jump of up to 30 ft to a square over an open map with the walls, as planLongJump reads it.
func jumpAttempt(cs []playdb.Combatant, who playdb.Combatant, v combatViewer, to grid.Square, walls ...grid.Square) (*moveAttempt, playerPlan) {
	who.JumpLongDft = 300
	a, p := walkAttempt(cs, who, v, to)
	a.terrain.Walls = grid.NewLayer(a.terrain.Grid)
	for _, sq := range walls {
		a.terrain.Walls.Set(sq.Col, sq.Row, true)
	}
	p.terrain = a.terrain
	a.length = grid.LengthDFt(p.origin, to)
	return a, p
}

// The landing needs the whole space free: a far square in a wall or in a creature refuses it.
func TestSpaceUnitALongJumpNeedsTheWholeLandingFree(t *testing.T) {
	t.Parallel()
	big := walker("big", "party", "large", 1, 1)
	goblin := walker("goblin", "enemy", "small", 5, 2)
	for _, tc := range []struct {
		name  string
		walls []grid.Square
		cs    []playdb.Combatant
		want  playv1.EncounterBlockedReason
	}{
		{"a wall on the far square", []grid.Square{walkSq(5, 2)}, []playdb.Combatant{big}, reasonMoveBlocked},
		{"a creature on the far square", nil, []playdb.Combatant{big, goblin}, reasonOccupied},
	} {
		a, p := jumpAttempt(tc.cs, big, combatViewer{}, walkSq(4, 1), tc.walls...)
		wantBlockedBy(t, tc.name, a.planLongJump(p), tc.want)
	}
}

// A hidden creature on any square of the landing stops the jump at take-off, telling nothing more.
func TestRN10_SpaceUnitAHiddenCreatureStopsTheJumpOnEverySquare(t *testing.T) {
	t.Parallel()
	big := walker("big", "party", "large", 1, 1)
	v := combatViewer{unseen: map[string]bool{"goblin": true}}
	for _, at := range [][2]int32{{4, 1}, {5, 1}, {4, 2}, {5, 2}} {
		goblin := walker("goblin", "enemy", "small", at[0], at[1])
		a, p := jumpAttempt([]playdb.Combatant{big, goblin}, big, v, walkSq(4, 1))
		if err := a.planLongJump(p); err != nil {
			t.Fatalf("jump onto %v: %v", at, err)
		}
		if a.to != walkSq(1, 1) || a.cost != 0 || a.length != 0 || !a.made.StoppedEarly {
			t.Errorf("jump with the creature on %v ends on %v, cost %d, stopped %v; want stopped at take-off", at, a.to, a.cost, a.made.StoppedEarly)
		}
	}
}

// Difficult terrain on any square of the landing is told in the log.
func TestSpaceUnitALandingIsDifficultOnAnySquare(t *testing.T) {
	t.Parallel()
	big := walker("big", "party", "large", 1, 1)
	a, _ := jumpAttempt([]playdb.Combatant{big}, big, combatViewer{}, walkSq(4, 1))
	a.req.jump, a.mover = playv1.JumpKind_JUMP_KIND_LONG, grid.Mover{Side: 2}
	a.terrain.Difficult = grid.NewLayer(a.terrain.Grid)
	a.terrain.Difficult.Set(5, 2, true)
	a.describeMove()
	if !a.made.LandingDifficult {
		t.Error("rubble on the far square of the landing was not told")
	}
}

// A big grappler's own rider is not in the way of the creature it drags.
func TestSpaceUnitABigGrapplersRiderIsNotInTheWayOfTheDrag(t *testing.T) {
	t.Parallel()
	mount, rider := walker("mount", "party", "large", 0, 0), walker("rider", "party", "medium", 0, 0)
	rider.MountedOnID = &mount.ID
	cs := []playdb.Combatant{mount, rider, walker("gob", "enemy", "small", 2, 0)}
	if !dragRoom(cs, cs[0], cs[2], walkSq(1, 0), nil) {
		t.Error("the rider keeps the held creature out of where the mount stood")
	}
}
