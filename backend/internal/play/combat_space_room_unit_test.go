package play

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/words"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Room for a creature's whole space (#973).

func floorOf(columns, rows int, walls ...grid.Square) grid.Terrain {
	g := grid.Grid{Columns: columns, Rows: rows}
	t := grid.Terrain{Grid: g, Walls: grid.NewLayer(g)}
	for _, sq := range walls {
		t.Walls.Set(sq.Col, sq.Row, true)
	}
	return t
}

func TestSpaceRoomTheWholeSpaceIsAskedAbout(t *testing.T) {
	t.Parallel()
	ogre := spaceFighter("ogre", "large", 1, 1)
	cs := []playdb.Combatant{ogre, spaceFighter("goblin", "small", 6, 4)}
	terrain := floorOf(10, 8, grid.Square{Col: 4, Row: 1})
	for _, tc := range []struct {
		name     string
		col, row int
		want     bool
	}{
		{"over its own space", 2, 1, true},
		{"a wall on a far square", 3, 0, false},
		{"a creature on a far square", 5, 3, false},
		{"off the map", 9, 2, false},
	} {
		if got := roomAt(terrain, cs, ogre, grid.Square{Col: tc.col, Row: tc.row}); got != tc.want {
			t.Errorf("%s: roomAt = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSpaceRoomTheMastersRefusalSaysTheSideOfABigCreature(t *testing.T) {
	t.Parallel()
	ogre := spaceFighter("ogre", "large", 1, 1)
	goblin := spaceFighter("goblin", "small", 6, 4)
	a := &moveAttempt{cs: []playdb.Combatant{ogre, goblin}, terrain: floorOf(10, 8, grid.Square{Col: 4, Row: 1}, grid.Square{Col: 8, Row: 0}, grid.Square{Col: 9, Row: 1})}
	for _, tc := range []struct {
		name     string
		who      playdb.Combatant
		col, row int32
		reason   playv1.EncounterBlockedReason
		side     int32
	}{
		{"past the edge", ogre, 9, 0, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_SPACE_OFF_MAP, 2},
		{"two walls at a corner", ogre, 8, 0, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WALL_ON_SQUARE, 2},
		{"a creature", ogre, 5, 3, reasonOccupied, 2},
		{"a wall under one square", goblin, 4, 1, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WALL_ON_SQUARE, 0},
		{"one square onto a big creature", goblin, 2, 2, reasonOccupied, 0},
	} {
		a.target, a.col, a.row = tc.who, tc.col, tc.row
		if got := wantBlockedBy(t, tc.name, a.mustHaveRoom(), tc.reason).GetSpaceSquares(); got != tc.side {
			t.Errorf("%s: space_squares = %d, want %d", tc.name, got, tc.side)
		}
	}
	a.target, a.col, a.row = goblin, 8, 7
	if err := a.mustHaveRoom(); err != nil {
		t.Errorf("a free square: %v", err)
	}
}

func TestSpaceRoomABigCreatureStandsOnItsTokenOnlyWithRoom(t *testing.T) {
	t.Parallel()
	g := link.Grid{Columns: 12, Rows: 10}
	x, y := centerOf(g, 4, 4)
	tokens := []link.TokenPosition{{CharacterID: "c", XBP: x, YBP: y}}
	walled := floorOf(12, 10, grid.Square{Col: 5, Row: 5})
	var shut []grid.Square
	for row := range 10 {
		for col := range 12 {
			shut = append(shut, grid.Square{Col: col, Row: row})
		}
	}
	far := spaceFighter("big", "large", 3, 3)     // its far square is the token's
	near := spaceFighter("goblin", "small", 5, 5) // on the far square of a Large creature on the token
	fallen := near
	fallen.Defeated = true
	for _, tc := range []struct {
		name    string
		size    string
		terrain grid.Terrain
		all     []playdb.Combatant
		want    *grid.Square
	}{
		{"room on the token", "large", floorOf(12, 10), nil, &grid.Square{Col: 4, Row: 4}},
		{"a wall under one square of it", "large", walled, nil, nil},
		{"a creature under one square of it", "large", floorOf(12, 10), []playdb.Combatant{near}, nil},
		{"a defeated one there", "large", floorOf(12, 10), []playdb.Combatant{fallen}, &grid.Square{Col: 4, Row: 4}},
		{"one square on a wall, as before", "medium", floorOf(12, 10, shut...), nil, &grid.Square{Col: 4, Row: 4}},
		{"one square on a big creature's square", "medium", floorOf(12, 10), []playdb.Combatant{far}, nil},
		{"one square beside another", "medium", floorOf(12, 10), []playdb.Combatant{near}, &grid.Square{Col: 4, Row: 4}},
	} {
		row := playdb.InsertCombatantParams{Size: tc.size}
		placeOnToken(&row, &joining{grid: g, tokens: tokens, terrain: tc.terrain, all: tc.all}, "c")
		var got *grid.Square
		if row.GridCol != nil {
			got = &grid.Square{Col: int(*row.GridCol), Row: int(*row.GridRow)}
		}
		if (got == nil) != (tc.want == nil) || (got != nil && *got != *tc.want) {
			t.Errorf("%s: placed on %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSpaceRoomASummonKeepsOffEverySquareOfABigCreature(t *testing.T) {
	t.Parallel()
	enc := playdb.Encounter{GridColumns: 10, GridRows: 10}
	// Its far squares are the first ones the ring around (3, 3) would give.
	col, row, ok := squareNear(enc, []playdb.Combatant{spaceFighter("ogre", "large", 1, 1)}, 3, 3)
	if !ok || col != 3 || row != 2 {
		t.Errorf("squareNear = (%d, %d, %v), want (3, 2)", col, row, ok)
	}
}

func TestSpaceRoomACombatantSaysTheSideOfItsSpace(t *testing.T) {
	t.Parallel()
	cs, rider, _ := unseenMount()
	mount := cs[0]
	read := func(v combatViewer, c playdb.Combatant) int32 {
		out := publicCombatant(c, nil, v, false)
		mountFor(out, c, cs, v)
		return out.GetSpaceSquares()
	}
	master, player := combatViewer{master: true}, combatViewer{userID: "u"}
	if got := read(master, rider); got != 2 {
		t.Errorf("the master reads the rider's side %d, want its mount's 2", got)
	}
	if got := read(player, rider); got != 0 {
		t.Errorf("a player who does not see the mount reads %d, want 0", got)
	}
	cs[0].Hidden = false
	if got := read(player, rider); got != 2 {
		t.Errorf("a player who sees the mount reads %d, want 2", got)
	}
	if got := read(player, mount); got != 2 {
		t.Errorf("a Large creature reads %d, want 2", got)
	}
	if got := read(player, spaceFighter("foe", "medium", 1, 1)); got != 0 {
		t.Errorf("one square reads %d, want 0", got)
	}
}

// The master's walk leaves out what the mover drags, which moves out of its way; a forced move drags nobody.
func TestSpaceRoomWhatTheWalkDragsIsNotInTheWay(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name           string
		mover, dragged playdb.Combatant
		col, row       int32
	}{
		{"an ogre walks east over the medium it drags", spaceFighter("ogre", "large", 3, 1), spaceFighter("hero", "medium", 5, 1), 4, 1},
		{"a medium walks west over the large it drags", spaceFighter("hero", "medium", 5, 1), spaceFighter("ogre", "large", 3, 1), 4, 1},
	} {
		a := &moveAttempt{
			cs: []playdb.Combatant{tc.mover, tc.dragged}, terrain: floorOf(10, 8),
			target: tc.mover, dragged: tc.dragged, dragging: true, col: tc.col, row: tc.row,
		}
		if err := a.mustHaveRoom(); err != nil {
			t.Errorf("%s: %v", tc.name, err)
		}
		a.req.forced = true
		wantBlockedBy(t, tc.name+", forced", a.mustHaveRoom(), reasonOccupied)
	}
}

// A big creature appears on the first square around its owner where all of it fits; one of one square reads no terrain.
func TestSpaceRoomABigSummonAppearsWhereItFits(t *testing.T) {
	t.Parallel()
	enc := playdb.Encounter{GridColumns: 10, GridRows: 8}
	owner := spaceFighter("owner", "medium", 3, 3)
	reads := 0
	ground := func() (grid.Terrain, error) { reads++; return floorOf(10, 8, grid.Square{Col: 5, Row: 2}), nil }
	for _, tc := range []struct {
		size  string
		want  grid.Square
		reads int
	}{
		{"medium", grid.Square{Col: 2, Row: 2}, 0},
		{"large", grid.Square{Col: 4, Row: 3}, 1},
	} {
		row := playdb.InsertCreatureCombatantParams{Size: tc.size}
		if err := appearBeside(enc, []playdb.Combatant{owner}, &row, owner, ground); err != nil {
			t.Fatalf("appearBeside(%s) error = %v", tc.size, err)
		}
		if row.GridCol == nil || (grid.Square{Col: int(*row.GridCol), Row: int(*row.GridRow)}) != tc.want || reads != tc.reads {
			t.Errorf("%s: placed on (%v, %v) after %d reads, want %v after %d", tc.size, row.GridCol, row.GridRow, reads, tc.want, tc.reads)
		}
	}
}

// writesNothing takes every write of the store.
type writesNothing struct{ playdb.DBTX }

func (writesNothing) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

// A creature the map has no room for stays off it, and the ones after it are still placed.
func TestSpaceRoomAnNPCWithNoRoomDoesNotStopTheOthers(t *testing.T) {
	t.Parallel()
	hero := spaceFighter("hero", "medium", 0, 0)
	big, small := spaceFighter("big", "gargantuan", 0, 0), spaceFighter("small", "small", 0, 0)
	big.Kind, small.Kind = kindNPC, kindNPC
	big.GridCol, big.GridRow, small.GridCol, small.GridRow = nil, nil, nil, nil
	c := &combatTx{q: playdb.New(writesNothing{}), enc: playdb.Encounter{GridColumns: 3, GridRows: 3}}
	out, err := (&Service{}).placeUnplaced(t.Context(), c, []playdb.Combatant{hero, big, small}, nil)
	if err != nil {
		t.Fatalf("placeUnplaced() error = %v", err)
	}
	if placed(out[1]) || !placed(out[2]) {
		t.Errorf("placed: the gargantuan %v, the small one %v, want false and true", placed(out[1]), placed(out[2]))
	}
}

// Nobody of the party has a square: the enemy takes the middle, and the ally listed before it stands 3 squares away.
func TestSpaceRoomTheEnemiesArePlacedBeforeTheAllies(t *testing.T) {
	t.Parallel()
	ally, enemy := spaceFighter("ally", "medium", 0, 0), spaceFighter("enemy", "medium", 0, 0)
	ally.Kind, enemy.Kind, ally.Side, enemy.Side = kindNPC, kindNPC, words.SidePartyKey, words.SideEnemyKey
	ally.GridCol, ally.GridRow, enemy.GridCol, enemy.GridRow = nil, nil, nil, nil
	c := &combatTx{q: playdb.New(writesNothing{}), enc: playdb.Encounter{GridColumns: 11, GridRows: 11}}
	out, err := (&Service{}).placeUnplaced(t.Context(), c, []playdb.Combatant{ally, enemy}, nil)
	if err != nil {
		t.Fatalf("placeUnplaced() error = %v", err)
	}
	if !placed(out[0]) || !placed(out[1]) || *out[1].GridCol != 5 || *out[1].GridRow != 5 {
		t.Fatalf("the enemy stands on %v, %v, want the middle (5, 5)", out[1].GridCol, out[1].GridRow)
	}
	if dc, dr := *out[0].GridCol-5, *out[0].GridRow-5; max(dc, -dc, dr, -dr) != 3 {
		t.Errorf("the ally stands %d, %d from the enemy, want 3 squares", dc, dr)
	}
}
