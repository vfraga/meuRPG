package grid_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

var (
	randomSizes = []grid.Size{0, grid.SizeTiny, grid.SizeSmall, grid.SizeMedium, grid.SizeLarge, grid.SizeHuge, grid.SizeGargantuan}
	randomDoors = []grid.Door{grid.DoorOpen, grid.DoorClosed, grid.DoorLocked, grid.DoorBarred, grid.DoorSecret}
)

// oneIn says yes about once in n times.
func (r *rng) oneIn(n int) bool { return r.intn(n) == 0 }

// randomSquare is a square of the grid, and now and then one just outside it.
func randomSquare(r *rng, g grid.Grid) grid.Square {
	if r.oneIn(30) {
		return grid.Square{Col: r.intn(g.Columns+2) - 1, Row: r.intn(g.Rows+2) - 1}
	}
	return grid.Square{Col: r.intn(g.Columns), Row: r.intn(g.Rows)}
}

// randomPaint puts something, or nothing, on one square of the terrain.
func randomPaint(r *rng, t grid.Terrain, col, row int) {
	switch r.intn(30) {
	case 0, 1:
		t.Walls.Set(col, row, true)
	case 2, 3, 4:
		t.Difficult.Set(col, row, true)
	case 5:
		t.ZoneDifficult.Set(col, row, true)
	case 6:
		t.Cover.Set(col, row, grid.CoverHalf)
	case 7:
		t.Cover.Set(col, row, grid.CoverThreeQuarters)
	case 8:
		t.Doors.Set(col, row, randomDoors[r.intn(len(randomDoors))])
	case 9:
		t.NoPass.Set(col, row, true)
	case 10, 11, 12:
		t.Surface.Set(col, row, grid.SurfaceWater)
	case 13, 14:
		t.Surface.Set(col, row, grid.SurfaceClimb)
	case 15:
		t.ZoneAir.Set(col, row, true)
	}
}

func randomTerrain(r *rng) grid.Terrain {
	g := grid.Grid{Columns: 2 + r.intn(11), Rows: 2 + r.intn(9)}
	t := grid.Terrain{
		Grid: g, Walls: grid.NewLayer(g), Difficult: grid.NewLayer(g), ZoneDifficult: grid.NewLayer(g), ZoneAir: grid.NewLayer(g),
		Cover: grid.NewCoverLayer(g), Doors: grid.NewDoorLayer(g), NoPass: grid.NewLayer(g), Surface: grid.NewSurfaceLayer(g),
	}
	for row := range g.Rows {
		for col := range g.Columns {
			randomPaint(r, t, col, row)
		}
	}
	return t
}

func randomOccupants(r *rng, g grid.Grid) grid.OccupantMap {
	occ := grid.OccupantMap{}
	for range r.intn(8) {
		occ[randomSquare(r, g)] = grid.Occupant{Size: randomSizes[r.intn(len(randomSizes))], Hostile: r.oneIn(2)}
	}
	return occ
}

func randomSquares(r *rng, g grid.Grid) grid.Squares {
	var out grid.Squares
	for range r.intn(6) {
		out = append(out, randomSquare(r, g))
	}
	return out
}

func randomMover(r *rng) grid.Mover {
	m := grid.Mover{
		Flier: r.oneIn(5), IgnoresMapDifficult: r.oneIn(5), Swims: r.oneIn(3), Climbs: r.oneIn(3), Crawls: r.oneIn(5),
		Size: randomSizes[r.intn(len(randomSizes))], Side: r.intn(2), ThroughLarger: r.oneIn(4),
	}
	if r.oneIn(3) {
		m.Speeds = &grid.Speeds{UsedDFt: r.intn(150), FloorDFt: r.intn(600), WaterDFt: r.intn(600), ClimbDFt: r.intn(600)}
	}
	return m
}

type compareCase struct {
	tr       grid.Terrain
	from, to grid.Square
	other    grid.Square
	occ      grid.Occupants
	set      grid.Set
	m        grid.Mover
	left     int
}

func randomCase(r *rng, tr grid.Terrain) compareCase {
	c := compareCase{
		tr: tr, from: randomSquare(r, tr.Grid), to: randomSquare(r, tr.Grid), other: randomSquare(r, tr.Grid),
		m: randomMover(r), left: math.MaxInt,
	}
	if !r.oneIn(5) {
		c.occ = randomOccupants(r, tr.Grid)
	}
	if !r.oneIn(3) {
		c.set = randomSquares(r, tr.Grid)
	}
	if !r.oneIn(4) {
		c.left = r.intn(600)
	}
	return c
}

func same(t *testing.T, i int, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("case %d, %s: %+v, want %+v", i, what, got, want)
	}
}

func (c compareCase) checkMoves(t *testing.T, i int) {
	t.Helper()
	o := oracle{c.tr}
	same(t, i, "Move", c.tr.Move(c.from, c.to, c.occ, c.m), o.Move(c.from, c.to, c.occ, c.m))
	same(t, i, "Jump", c.tr.Jump(c.from, c.to, c.occ, c.m), o.Jump(c.from, c.to, c.occ, c.m))
	same(t, i, "MoveUntil", c.tr.MoveUntil(c.from, c.to, c.occ, c.m, c.set, c.left), o.MoveUntil(c.from, c.to, c.occ, c.m, c.set, c.left))
	if i%8 == 0 {
		left := min(c.left, 400)
		same(t, i, "Reach", c.tr.Reach(c.from, left, c.occ, c.m), o.Reach(c.from, left, c.occ, c.m))
	}
}

func (c compareCase) checkSight(t *testing.T, i int) {
	t.Helper()
	reachFt := 5 * (c.left % 5)
	same(t, i, "RangeFt", grid.RangeFt(c.from, c.to), oracleRangeFt(c.from, c.to))
	same(t, i, "LeavesReach", grid.LeavesReach(c.from, c.to, c.other, reachFt), oracleLeavesReach(c.from, c.to, c.other, reachFt))
	same(t, i, "CoverBetween", c.tr.CoverBetween(c.from, c.to, c.set), oracle{c.tr}.CoverBetween(c.from, c.to, c.set))
}

// TestOneSquareAgreesWithTheReference: a mover of side 0 or 1 moves, reaches,
// sees and leaves a reach as the one-square rules of oracle_test.go say.
func TestOneSquareAgreesWithTheReference(t *testing.T) {
	t.Parallel()
	r := newRNG(973)
	var tr grid.Terrain
	for i := range 6000 {
		if i%12 == 0 {
			tr = randomTerrain(r)
		}
		c := randomCase(r, tr)
		c.checkMoves(t, i)
		c.checkSight(t, i)
	}
}
