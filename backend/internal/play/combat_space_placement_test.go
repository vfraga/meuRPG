package play

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Where the master may put a creature of 2 x 2 squares, and where the server puts it (#973).

func TestSpaceTheMastersDragOfAnOgreChecksEverySquare(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, c *cave)
		want  playv1.EncounterBlockedReason
	}{
		{
			"every square of it is a wall", func(_ *testing.T, c *cave) { c.terrain.addWalls(block(18, 5)...) },
			playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WALL_ON_SQUARE,
		},
		{"a far square holds a creature", func(t *testing.T, c *cave) {
			t.Helper()
			c.mustMove(t, c.master, "Goblin 1", 19, 6)
		}, reasonOccupied},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			c.spaceFight(t)
			tc.setup(t, c)
			_, err := c.move(t, c.master, "Ogro", 18, 5) // covers (18..19, 5..6)
			wantBlockedBy(t, "the master's drag of the ogre", err, tc.want)
		})
	}

	t.Run("the last column", func(t *testing.T) {
		t.Parallel()
		a := newArmed(t)
		c := a.arena(t, arenaPlan{}) // an open map of 20 x 10
		c.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, c.id(t, "Goblin"))
		if _, err := c.moveTo(t, a.master, "Goblin", 19, 5); err == nil {
			t.Error("the master put a Large creature on the last column, its space off the map")
		}
		if got := c.square(t, "Goblin"); got != [2]int32{9, 3} {
			t.Errorf("the refused move left the creature on %v, want (9, 3)", got)
		}
	})
}

// Half over a wall the master's drag is taken: the ogre squeezes there.
func TestSpaceTheMastersDragOfAnOgreSqueezesBesideAWall(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.spaceFight(t)
	c.terrain.addWalls(grid.Square{Col: 19, Row: 6})
	c.mustMove(t, c.master, "Ogro", 18, 5) // covers (18..19, 5..6)
	if ogre := c.who(t, c.master, "Ogro"); !squeezedOn(ogre, [2]int32{18, 5}, [2]int32{19, 5}, [2]int32{18, 6}) {
		t.Errorf("the ogre reads squeezed %v %v", ogre.GetSqueezed(), ogre.GetSqueezedSquares())
	}
}

// onlyFloor is a terrain of 24 x 16 squares that is all wall but the floor squares.
type onlyFloor []grid.Square

func (f onlyFloor) Terrain(context.Context, pgx.Tx, string, string) (grid.Terrain, error) {
	g := grid.Grid{Columns: 24, Rows: 16}
	t := grid.Terrain{Grid: g, Walls: grid.NewLayer(g), Difficult: grid.NewLayer(g), Cover: grid.NewCoverLayer(g), Surface: grid.NewSurfaceLayer(g)}
	for row := range g.Rows {
		for col := range g.Columns {
			t.Walls.Set(col, row, !slices.Contains(f, grid.Square{Col: col, Row: row}))
		}
	}
	return t, nil
}

// Surface is the terrain's SurfaceSource: the layer Terrain gives.
func (f onlyFloor) Surface(ctx context.Context, tx pgx.Tx, mapID string, _ grid.Grid) (*grid.SurfaceLayer, error) {
	t, err := f.Terrain(ctx, tx, "", mapID)
	return t.Surface, err
}

// block is the 2 x 2 squares from (col, row).
func block(col, row int) []grid.Square {
	return grid.Space{At: grid.Square{Col: col, Row: row}, Side: 2}.Squares()
}

func TestSpaceAutomaticPlacementFitsTheWholeOgre(t *testing.T) {
	t.Parallel()
	party := []grid.Square{{Col: 6, Row: 7}, {Col: 5, Row: 8}, {Col: 4, Row: 7}}
	for _, tc := range []struct {
		name string
		// floor, when set, replaces the cave: only these squares are not wall.
		floor  []grid.Square
		goblin *[2]int32
	}{
		{name: "walls under the middle of the cave"},
		{name: "a creature under the middle", floor: slices.Concat(party, block(12, 7), block(2, 2)), goblin: &[2]int32{13, 8}},
		{name: "the edge of the map", floor: slices.Concat(party, []grid.Square{{Col: 23, Row: 8}}, block(1, 1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			c.setupUnplaced(t)
			if tc.floor != nil {
				c.h.svc.terrain = onlyFloor(tc.floor)
			}
			if tc.goblin != nil {
				c.mustMove(t, c.master, "Goblin 1", tc.goblin[0], tc.goblin[1])
			}
			if _, err := c.move(t, c.master, "Ogro", 0, 0, func(r *playv1.MoveCombatantRequest) { r.Place = true }); err != nil {
				t.Fatalf("placing the ogre: %v", err)
			}
			c.wantSpaceClear(t, "Ogro")
		})
	}
}

// wantSpaceClear checks that the 2 x 2 squares of the creature are on the map, on floor and hold nobody else.
func (c *cave) wantSpaceClear(t *testing.T, label string) {
	t.Helper()
	terrain, err := c.h.svc.terrain.Terrain(t.Context(), nil, c.campaignID, c.mapID)
	if err != nil {
		t.Fatalf("Terrain() error = %v", err)
	}
	who := c.who(t, c.master, label)
	for _, sq := range block(int(who.GetCol()), int(who.GetRow())) {
		if !terrain.Grid.Contains(sq) || !terrain.Standable(sq) {
			t.Errorf("%s on (%d, %d) has (%d, %d) off the map or on a wall", label, who.GetCol(), who.GetRow(), sq.Col, sq.Row)
		}
		for _, o := range c.get(t, c.master).GetCombatants() {
			if o.GetId() != who.GetId() && o.GetPlaced() && int(o.GetCol()) == sq.Col && int(o.GetRow()) == sq.Row {
				t.Errorf("%s on (%d, %d) has %s on its square (%d, %d)", label, who.GetCol(), who.GetRow(), o.GetLabel(), sq.Col, sq.Row)
			}
		}
	}
}
