package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The cover of and by a creature of 2 x 2 squares (#973).

func TestSpaceFarSquareInBetweenGivesHalfCover(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	e := c.spaceFight(t)
	c.passTo(t, e, "Pensantus")
	// The line from (16, 6) to (20, 6) crosses (17, 6) and (18, 6), the lower squares of an ogre stored on (17, 5).
	c.aim(t, map[string][2]int32{"Ogro": {17, 5}, "Pensantus": {16, 6}, "Goblin 1": {20, 6}})
	tg := c.coverOfFireBolt(t, "Goblin 1")
	if tg.GetCover() != playv1.CoverDegree_COVER_DEGREE_HALF {
		t.Errorf("the goblin behind the ogre's far squares = %v, want half cover", tg)
	}
}

func TestSpaceALargeTargetWithAVisibleSquareHasNoTotalCover(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	e := c.spaceFight(t)
	c.passTo(t, e, "Pensantus")
	// A wall on (20, 5) hides (21, 5), the ogre's stored square; the line to (21, 6) is clear.
	c.terrain.addWalls(grid.Square{Col: 20, Row: 5})
	c.aim(t, map[string][2]int32{"Ogro": {21, 5}, "Pensantus": {16, 5}})
	tg := c.coverOfFireBolt(t, "Ogro")
	if tg == nil || tg.GetCover() == playv1.CoverDegree_COVER_DEGREE_TOTAL {
		t.Errorf("the ogre with a square in plain view = %v, want no total cover", tg)
	}
	if _, err := c.attack(t, c.ana, c.get(t, c.ana), "Pensantus", fireBolt, "Ogro", d20(2)); err != nil {
		t.Errorf("Fire Bolt at the ogre error = %v, want it accepted", err)
	}
}

// coverOfFireBolt is the entry of the target in Pensantus's Fire Bolt list.
func (c *cave) coverOfFireBolt(t *testing.T, label string) *playv1.TargetInReach {
	t.Helper()
	opts := c.mustOptions(t, c.ana, c.get(t, c.ana), "Pensantus")
	return listed(opts.GetAttackTargets()[0].GetTargets(), label, c, t)
}
