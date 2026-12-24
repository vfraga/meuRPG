package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Teleport, shove, dismount and the way back of a creature of 2 x 2 squares (#973).

func TestSpaceMovesATeleportNeedsTheWholeSpace(t *testing.T) {
	t.Parallel()
	bear := spaceFighter("bear", "large", 1, 1)
	cs := []playdb.Combatant{bear, spaceFighter("goblin", "small", 6, 4)}
	for _, tc := range []struct {
		name     string
		col, row int
		master   playv1.EncounterBlockedReason
	}{
		{"a wall on a far square", 3, 0, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WALL_ON_SQUARE},
		{"a creature on a far square", 5, 3, reasonOccupied},
		{"past the edge", 9, 0, blockedUnavailable},
	} {
		for _, master := range []bool{true, false} {
			f := &castFlow{c: &combatTx{}, caster: bear, cs: cs, terrain: floorOf(10, 8, grid.Square{Col: 4, Row: 1}), v: combatViewer{master: master}}
			want := tc.master
			if !master {
				want = blockedUnavailable
			}
			if got := wantBlockedBy(t, tc.name, f.squareFree(grid.Square{Col: tc.col, Row: tc.row}, false), want).GetSpaceSquares(); got != 0 {
				t.Errorf("%s: space_squares = %d, want 0", tc.name, got)
			}
		}
	}
	f := &castFlow{c: &combatTx{}, caster: bear, cs: cs, terrain: floorOf(10, 8), v: combatViewer{}}
	if err := f.squareFree(grid.Square{Col: 2, Row: 1}, false); err != nil {
		t.Errorf("a free space: %v", err)
	}
}

func TestSpaceMovesAShoveGoesAlongTheGapWithTheWholeSpace(t *testing.T) {
	t.Parallel()
	const (
		wall     = playv1.ShoveBlockedReason_SHOVE_BLOCKED_REASON_WALL
		creature = playv1.ShoveBlockedReason_SHOVE_BLOCKED_REASON_CREATURE
		none     = playv1.ShoveBlockedReason_SHOVE_BLOCKED_REASON_UNSPECIFIED
	)
	enc := playdb.Encounter{GridColumns: 12, GridRows: 10}
	for _, tc := range []struct {
		name            string
		shover, target  playdb.Combatant
		walls           []grid.Square
		other           playdb.Combatant
		unseen          bool
		to              grid.Square
		why             playv1.ShoveBlockedReason
		reallyIsBlocked bool
	}{
		{"level with a big shover's far row", spaceFighter("a", "large", 1, 1), spaceFighter("b", "medium", 3, 2), nil, spaceFighter("o", "small", 9, 9), false, grid.Square{Col: 4, Row: 2}, none, false},
		{"a wall on a far square", spaceFighter("a", "large", 1, 1), spaceFighter("b", "large", 3, 1), []grid.Square{{Col: 4, Row: 2}, {Col: 5, Row: 1}}, spaceFighter("o", "small", 9, 9), false, grid.Square{Col: 4, Row: 1}, wall, true},
		{"half a wall, squeezed into", spaceFighter("a", "large", 1, 1), spaceFighter("b", "large", 3, 1), []grid.Square{{Col: 5, Row: 2}}, spaceFighter("o", "small", 9, 9), false, grid.Square{Col: 4, Row: 1}, none, false},
		{"a creature on a far square", spaceFighter("a", "large", 1, 1), spaceFighter("b", "large", 3, 1), nil, spaceFighter("o", "small", 5, 2), false, grid.Square{Col: 4, Row: 1}, creature, true},
		{"an unseen creature on a far square", spaceFighter("a", "large", 1, 1), spaceFighter("b", "large", 3, 1), nil, spaceFighter("o", "small", 5, 2), true, grid.Square{Col: 4, Row: 1}, none, true},
	} {
		v := combatViewer{}
		if tc.unseen {
			v.unseen = map[string]bool{"o": true}
		}
		terrain := floorOf(12, 10, tc.walls...)
		cs := []playdb.Combatant{tc.shover, tc.target, tc.other}
		got := (&Service{}).pushPlanOf(terrain, terrain, enc, cs, cs, tc.shover, tc.target, v)
		if got.to != tc.to || got.why != tc.why || got.reallyBlocked != tc.reallyIsBlocked {
			t.Errorf("%s: %+v, want to %v why %v really %v", tc.name, got, tc.to, tc.why, tc.reallyIsBlocked)
		}
	}
}

// A shove of a rider goes from the space its controller reads, whoever resolves it: a player's hidden mount counts as one square.
func TestSpaceMovesAShoveFromAHiddenMountGoesFromTheRidersSquare(t *testing.T) {
	t.Parallel()
	enc, c, user := playdb.Encounter{GridColumns: 12, GridRows: 10}, &combatTx{}, "u"
	cs, rider, _ := unseenMount() // the mount on (5, 5), 2 x 2
	for _, tc := range []struct {
		name      string
		user      *string
		col, row  int32
		walls     []grid.Square
		to        grid.Square
		isBlocked bool
	}{
		{"a player, up and right", &user, 6, 4, nil, grid.Square{Col: 7, Row: 3}, false},
		{"a player, down and left", &user, 4, 6, nil, grid.Square{Col: 3, Row: 7}, false},
		{"a player, a wall behind the mount's line", &user, 6, 4, []grid.Square{{Col: 6, Row: 3}}, grid.Square{Col: 7, Row: 3}, false},
		{"a player, a wall on their line", &user, 6, 4, []grid.Square{{Col: 7, Row: 3}}, grid.Square{Col: 7, Row: 3}, true},
		{"the master's creature", nil, 6, 4, []grid.Square{{Col: 6, Row: 3}}, grid.Square{Col: 6, Row: 3}, true},
	} {
		shover := rider
		shover.UserID = tc.user
		target := spaceFighter("target", "medium", tc.col, tc.row)
		all := []playdb.Combatant{cs[0], shover, target}
		terrain := floorOf(12, 10, tc.walls...)
		for _, v := range []combatViewer{{master: true}, {userID: user}} {
			got := (&Service{}).pushPlanOf(terrain, terrain, enc, all, c.controllerPool(all, shover), shover, target, v)
			if got.to != tc.to || got.reallyBlocked != tc.isBlocked {
				t.Errorf("%s (read by the master %v): %+v, want to %v blocked %v", tc.name, v.master, got, tc.to, tc.isBlocked)
			}
		}
	}
}

func TestSpaceMovesAHiddenMountIsOneSquareForTheRidersDismount(t *testing.T) {
	t.Parallel()
	cs, rider, _ := unseenMount()
	mount := cs[0] // on (5, 5), 2 x 2
	lands := func(v combatViewer, sq grid.Square) bool {
		return slices.Contains(landingSquares(floorOf(20, 20), cs, v, rider, mount, grid.Mover{Size: grid.SizeMedium}), sq)
	}
	inside, beyond := grid.Square{Col: 6, Row: 5}, grid.Square{Col: 7, Row: 5}
	if master := (combatViewer{master: true}); lands(master, inside) || !lands(master, beyond) {
		t.Error("the master does not land around the whole mount")
	}
	if player := (combatViewer{userID: "u"}); !lands(player, inside) || lands(player, beyond) {
		t.Error("a player who does not see the mount reads more than its one square")
	}
}

func TestSpaceMovesTheWayBackNeedsTheWholeSpace(t *testing.T) {
	t.Parallel()
	ogre := spaceFighter("ogre", "large", 1, 1)
	cs := []playdb.Combatant{ogre, spaceFighter("goblin", "small", 6, 4)}
	c := &combatTx{enc: playdb.Encounter{GridColumns: 10, GridRows: 8}}
	for _, tc := range []struct {
		name     string
		col, row int
		want     bool
	}{{"free", 3, 1, true}, {"a creature on a far square", 5, 3, false}, {"past the edge", 9, 0, false}} {
		free, err := (&Service{}).roomBack(t.Context(), c, cs, ogre, grid.Square{Col: tc.col, Row: tc.row})
		if err != nil || free != tc.want {
			t.Errorf("%s: roomBack = %v %v, want %v", tc.name, free, err, tc.want)
		}
	}
}

func TestSpaceMovesTheWayBackAsksABigCreatureAboutWalls(t *testing.T) {
	t.Parallel()
	mapID := "cave"
	walls := &caveTerrain{}
	walls.addWalls(block(20, 10)...)
	s := &Service{terrain: walls}
	c := &combatTx{enc: playdb.Encounter{MapID: &mapID, GridColumns: 24, GridRows: 16}}
	for _, tc := range []struct {
		size     string
		col, row int
		want     bool
	}{{"large", 22, 9, true}, {"large", 20, 10, false}, {"medium", 23, 9, true}} { // (23, 9) is a wall of the cave; (22, 9) is floor
		who := spaceFighter("who", tc.size, 20, 7)
		free, err := s.roomBack(t.Context(), c, []playdb.Combatant{who}, who, grid.Square{Col: tc.col, Row: tc.row})
		if err != nil || free != tc.want {
			t.Errorf("%s: roomBack = %v %v, want %v", tc.size, free, err, tc.want)
		}
	}
}
