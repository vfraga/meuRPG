package play

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/live"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
	"github.com/PuraFome/meuRPG/backend/internal/rules/vision"
)

// emptyDB answers every query with nothing and keeps the names of the queries asked.
type emptyDB struct {
	playdb.DBTX
	asked []string
}

func (d *emptyDB) note(sql string) { d.asked = append(d.asked, strings.Fields(sql)[2]) }

func (d *emptyDB) Query(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
	d.note(sql)
	return noResult{}, nil
}

func (d *emptyDB) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	d.note(sql)
	return noResult{}
}

type noResult struct{ pgx.Rows }

func (noResult) Next() bool        { return false }
func (noResult) Err() error        { return nil }
func (noResult) Close()            {}
func (noResult) Scan(...any) error { return nil }

// The sunlight reads the combatants only for a rider whose mount the caller does not hold.
func TestSpaceSightSunlightReadsTheCombatantsOnlyForAMountItDoesNotHold(t *testing.T) {
	t.Parallel()
	cs, rider, mount := unseenMount()
	for _, tc := range []struct {
		name string
		held []playdb.Combatant
		want bool
	}{
		{"a one-square creature", []playdb.Combatant{spaceFighter("foe", "medium", 1, 1)}, false},
		{"a list with the mount", cs, false},
		{"a rider alone", []playdb.Combatant{rider}, true},
		{"a mount alone", []playdb.Combatant{mount}, false},
	} {
		db := &emptyDB{}
		if _, err := new(Service).sunlightOf(t.Context(), playdb.New(db), playdb.Encounter{SunlightOn: true}, tc.held); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got := slices.Contains(db.asked, "ListCombatants"); got != tc.want {
			t.Errorf("%s: queries %v, list read = %v, want %v", tc.name, db.asked, got, tc.want)
		}
	}
}

// A consumable of a character outside the combat, for another one outside it, does not settle the combat.
func TestSpaceSightAUseOutsideTheCombatDoesNotSettleIt(t *testing.T) {
	t.Parallel()
	f, err := new(Service).openFight(t.Context(), nil, playdb.New(&emptyDB{}), nil, playdb.GameSession{}, consumableCall{}, true)
	if f != nil || err != nil {
		t.Errorf("openFight = %v, %v, want no fight and no settling", f, err)
	}
}

// A player's rider is told to the fog whole, with no read of its mount.
func TestSpaceSightAPlayersMoveReadsNoMount(t *testing.T) {
	t.Parallel()
	_, rider, _ := unseenMount()
	rider.Kind = kindPlayer
	fog, mapID := &moveFogFake{}, "map"
	(&Service{fog: fog}).positionChanged(t.Context(), "c", playdb.Encounter{MapID: &mapID}, rider, nil)
	if fog.moves != 1 || fog.watched != nil {
		t.Errorf("the fog heard %d moves and %v", fog.moves, fog.watched)
	}
}

type moveFogFake struct {
	spreadFogFake
	moves int
}

func (f *moveFogFake) CombatMoved(context.Context, string, string, bool, grid.Square, grid.Square) {
	f.moves++
}

// Sight of a creature of more than one square (RN-10): seeing any square of it is seeing it.

// farSight has one player who sees only the far square of an ogre on (5, 5), one who saw only where it was, and one who
// sees neither.
func farSight() *stampSight {
	return &stampSight{users: []string{"far", "left", "none"}, sees: map[string][]grid.Square{"far": {{Col: 6, Row: 6}}, "left": {{Col: 2, Row: 2}}}}
}

func sightOgre() playdb.Combatant {
	c := spaceFighter("ogre", "large", 5, 5)
	c.Kind = kindNPC
	return c
}

func TestSpaceSightALineIsOfWhoSeesAFarSquare(t *testing.T) {
	t.Parallel()
	c := &combatTx{sight: &fogSight{sight: farSight()}}
	ogre := sightOgre()
	cs := []playdb.Combatant{ogre}
	moved := actionEvent{Actor: "ogre", From: &moveState{Placed: true, Col: 1, Row: 1}}
	for _, tc := range []struct {
		name string
		got  []string
		want []string
	}{
		{"a line naming it", c.seenByAll(npcSquaresOf(grid.Terrain{}, eventAttackRolled, actionEvent{Actor: "ogre"}, cs)), []string{"far"}},
		{"its move", c.seenByAll(npcSquaresOf(grid.Terrain{}, eventCombatantMoved, moved, cs)), []string{"far", "left"}},
		{"a hit on it", c.markSeen(&actionEvent{}, &fogSeen{}, cs, ogre, nil), []string{"far"}},
	} {
		if !slices.Equal(tc.got, tc.want) {
			t.Errorf("%s is seen by %v, want %v", tc.name, tc.got, tc.want)
		}
	}
	if got := c.sight.unseenFor("far", cs); got["ogre"] {
		t.Error("the far square does not list the ogre")
	}
	if got := c.sight.unseenFor("none", cs); !got["ogre"] {
		t.Error("a player who sees no square lists the ogre")
	}
	m := doorMoverOf(grid.Terrain{}, actionEvent{Actor: "ogre", From: moved.From}, cs)
	if !c.sight.seesAny("far", m.squares) || !c.sight.seesAny("left", m.squares) || c.sight.seesAny("none", m.squares) {
		t.Errorf("the door's mover stands on %v", m.squares)
	}
}

type spreadFogFake struct {
	FogSource
	watched []grid.Square
}

func (f *spreadFogFake) CombatSpaceMoved(_ context.Context, _, _ string, _ bool, watch []grid.Square) {
	f.watched = watch
}

// heardOf runs publish with the sight before and after a move and says what each audience got.
func heardOf(t *testing.T, publish func(ctx context.Context, s *Service, e playdb.Encounter)) map[string]string {
	t.Helper()
	sight := &fogSight{sight: farSight()}
	ctx := context.WithValue(t.Context(), fogMemoKey{}, &fogMemo{pre: sight, post: sight, done: true})
	got := map[string]string{}
	ctx = withSay(ctx, func(_ string, ev live.Event) {
		who := ev.Audience.UserID // "players" is every player's stream, the table screen's news too
		switch {
		case ev.Audience.Master:
			who = "master"
		case ev.Audience.Players || ev.Audience.Everyone:
			who = "players"
		}
		if _, moved := ev.Message.Event.(*playv1.WatchGameSessionResponse_CombatantMoved_); moved {
			got[who] = "moved"
		} else {
			got[who] = "changed"
		}
	})
	mapID := "map"
	publish(ctx, &Service{fog: &spreadFogFake{}}, playdb.Encounter{ID: "e", MapID: &mapID})
	return got
}

// The master, the player who sees a far square, the one who saw it leave and the one who sees nothing; no audience is
// every player's, so the table screen is told nothing.
func TestSpaceSightTheLiveMoveReachesWhoSeesASquare(t *testing.T) {
	t.Parallel()
	got := heardOf(t, func(ctx context.Context, s *Service, e playdb.Encounter) {
		s.publishCombatantMoved(ctx, "c", e, sightOgre(), &grid.Square{Col: 1, Row: 1})
	})
	want := map[string]string{"master": "moved", "far": "moved", "left": "changed"}
	if !maps.Equal(got, want) {
		t.Errorf("heard %v, want %v", got, want)
	}
	hidden := sightOgre()
	hidden.Hidden = true
	got = heardOf(t, func(ctx context.Context, s *Service, e playdb.Encounter) {
		s.publishCombatantMoved(ctx, "c", e, hidden, nil)
	})
	if len(got) != 1 || got["master"] != "moved" {
		t.Errorf("a hidden ogre's move heard %v, want the master alone", got)
	}
}

func TestSpaceSightTheFogHearsEverySquare(t *testing.T) {
	t.Parallel()
	fog, mapID := &spreadFogFake{}, "map"
	(&Service{fog: fog}).positionChanged(t.Context(), "c", playdb.Encounter{MapID: &mapID}, sightOgre(), &grid.Square{Col: 1, Row: 1})
	want := grid.Space{Side: 2}.SquaresAt(grid.Square{Col: 1, Row: 1}, grid.Square{Col: 5, Row: 5})
	if !slices.Equal(fog.watched, want) {
		t.Errorf("the fog heard %v, want %v", fog.watched, want)
	}
}

func TestSpaceSightSensesGoFromAnySquareToAnySquare(t *testing.T) {
	t.Parallel()
	user := "u"
	watcher := spaceFighter("watcher", "medium", 1, 5)
	watcher.UserID = &user
	foe := spaceFighter("foe", "medium", 4, 5)
	for _, tc := range []struct {
		subject playdb.Combatant
		asks    int
	}{{foe, 1}, {sightOgre(), 4}} {
		sight := &sightFake{seen: map[grid.Square]bool{{Col: 6, Row: 6}: true}}
		e := eyes{fog: &fogSight{sight: sight}, all: []playdb.Combatant{watcher, tc.subject}}
		e.perceives(watcher, tc.subject, link.Senses{})
		if len(sight.asked) != tc.asks {
			t.Errorf("%s: the sight was asked %d times, want %d", tc.subject.ID, len(sight.asked), tc.asks)
		}
	}
	hidden := sightOgre()
	hidden.Hidden = true
	sight := &sightFake{canSee: true, seen: map[grid.Square]bool{{Col: 5, Row: 5}: true, {Col: 6, Row: 6}: true}}
	e := eyes{fog: &fogSight{sight: sight}}
	if e.perceives(watcher, hidden, link.Senses{}) || len(sight.asked) != 0 {
		t.Error("a hidden Large creature is perceived")
	}
}

func TestSpaceSightARiderOfAHiddenMountIsSeenOnItsOwnSquare(t *testing.T) {
	t.Parallel()
	cs, rider, _ := unseenMount()
	rider.Kind = kindNPC
	sight := &fogSight{sight: &stampSight{sees: map[string][]grid.Square{"u": {{Col: 6, Row: 6}}}}}
	if sight.seesNPC("u", cs, rider) {
		t.Error("the rider is seen by a square of its hidden mount")
	}
	cs[0].Hidden = false
	if !sight.seesNPC("u", cs, rider) {
		t.Error("the rider is not seen by a square of its mount")
	}
}

func TestSpaceSightSunlightIsOnAnySquare(t *testing.T) {
	t.Parallel()
	ogre := spaceFighter("ogre", "large", 5, 5)
	at := func(col, row int) map[grid.Square]bool { return map[grid.Square]bool{{Col: col, Row: row}: true} }
	board := grid.Grid{Columns: 6, Rows: 6}
	for _, tc := range []struct {
		name string
		sun  sunlight
		want bool
	}{
		{"a far square listed", sunlight{on: true, squaresOnly: true, squares: at(6, 6)}, true},
		{"one square dark", sunlight{on: true, dark: at(5, 5)}, true},
		{"the listed square is off the grid", sunlight{on: true, squaresOnly: true, squares: at(6, 6), board: board}, false},
	} {
		if got := tc.sun.lit(ogre); got != tc.want {
			t.Errorf("%s: lit = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSpaceSightTheSurfaceIsTheMostOfTheSquaresSeen(t *testing.T) {
	t.Parallel()
	layer := grid.NewSurfaceLayer(grid.Grid{Columns: 10, Rows: 10})
	layer.Set(5, 5, grid.SurfaceWater)
	layer.Set(6, 5, grid.SurfaceWater)
	ogre := sightOgre()
	cs := []playdb.Combatant{ogre}
	water := combatViewer{userID: "u", sight: &fogSight{sight: &stampSight{sees: map[string][]grid.Square{"u": {{Col: 5, Row: 5}, {Col: 6, Row: 6}, {Col: 6, Row: 5}}}}}}
	if got := surfaceUnder(layer, combatViewer{master: true}, cs, ogre); got != grid.SurfaceFloor {
		t.Errorf("half water: %v, want the floor", got)
	}
	if got := surfaceUnder(layer, water, cs, ogre); got != grid.SurfaceWater {
		t.Errorf("two of the three squares seen are water: %v", got)
	}
}

// wideSight is a sight that knows the squares a space looks out of: none here.
type wideSight struct {
	sightFake
	asked int
}

func (w *wideSight) CanSeeSpace(grid.Space, vision.Senses, grid.Space) bool {
	w.asked++
	return false
}

func TestSpaceSightSensesAskTheFogForTheSquaresThatLookOut(t *testing.T) {
	t.Parallel()
	sight := &wideSight{sightFake: sightFake{canSee: true}}
	watcher, foe := sightOgre(), spaceFighter("foe", "medium", 9, 5)
	e := eyes{fog: &fogSight{sight: sight}}
	if e.perceives(watcher, foe, link.Senses{}) || sight.asked != 1 {
		t.Errorf("the space was asked %d times", sight.asked)
	}
}

// lookingSight sees every square and looks out as the terrain says.
type lookingSight struct {
	sightFake
	terrain grid.Terrain
}

func (l *lookingSight) Looking(s grid.Space) []grid.Square { return l.terrain.SeeingSquares(s) }

// A sense reaches as far as from a square that looks out, not from one a wall parts from the rest of the space; tremorsense
// feels through the wall.
func TestSpaceSightASenseIsMeasuredFromTheSquaresThatLookOut(t *testing.T) {
	t.Parallel()
	g := grid.Grid{Columns: 10, Rows: 12}
	walls := grid.NewLayer(g)
	for row := 8; row <= 10; row++ {
		walls.Set(2, row, true)
	}
	dragon := spaceFighter("dragon", "huge", 1, 8)
	dragon.Conditions = []string{"condition:blinded"}
	foe := spaceFighter("foe", "medium", 6, 3)
	e := eyes{fog: &fogSight{sight: &lookingSight{sightFake: sightFake{canSee: true}, terrain: grid.Terrain{Grid: g, Walls: walls}}}}
	for _, tc := range []struct {
		name   string
		senses link.Senses
		want   bool
	}{
		{"blindsight 30 ft", link.Senses{BlindsightFt: 30}, false},
		{"blindsight 40 ft", link.Senses{BlindsightFt: 40}, true},
		{"tremorsense 30 ft", link.Senses{TremorsenseFt: 30}, true},
	} {
		if got := e.perceives(dragon, foe, tc.senses); got != tc.want {
			t.Errorf("%s: perceives = %v, want %v", tc.name, got, tc.want)
		}
	}
}
