package maps

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
	"github.com/PuraFome/meuRPG/backend/internal/rules/vision"
)

// A creature of more than one square sees from every square it takes (#973). The scene is dark: only darkvision of 15 ft
// (3 squares) reaches.
func spaceScene(t *testing.T, spaces map[string]grid.Space) *sight {
	t.Helper()
	g := grid.Grid{Columns: 30, Rows: 4}
	lit, err := vision.Compile(vision.Scene{Grid: g, Base: grid.Dark})
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	return &sight{
		g: g, entry: &litEntry{lit: lit, views: map[vision.Viewer]*vision.View{}},
		members: []link.PartyMember{{CharacterID: "druid", UserID: "u", Senses: vision.Senses{DarkvisionFt: 15}}},
		stands:  map[string]grid.Square{"druid": {}}, spaces: spaces,
	}
}

func TestSpaceFogABigCharacterSeesFromEverySquare(t *testing.T) {
	t.Parallel()
	far := grid.Square{Col: 4}
	for _, tc := range []struct {
		spaces map[string]grid.Space
		want   bool
	}{{nil, false}, {map[string]grid.Space{"druid": {Side: 2}}, true}} {
		view, _ := spaceScene(t, tc.spaces).viewOf("u")
		if got := view.At(far) >= vision.SeenGrey; got != tc.want {
			t.Errorf("spaces %v: sees %v = %v, want %v", tc.spaces, far, got, tc.want)
		}
	}
}

func TestSpaceFogAFamiliarsEyesAreOnEverySquareAndInRangeByTheGap(t *testing.T) {
	t.Parallel()
	mine := map[string]grid.Square{"druid": {}}
	member := link.PartyMember{CharacterID: "druid", Eyes: &link.FamiliarEyes{CreatureID: "owl"}}
	for _, tc := range []struct {
		name   string
		col    int
		spaces map[string]grid.Space
		eyes   int
	}{
		{"a big familiar", 10, map[string]grid.Space{"owl": {At: grid.Square{Col: 10}, Side: 2}}, 4},
		{"21 squares from a one-square character", 21, nil, 0},
		{"21 squares from a big character, a gap of 20", 21, map[string]grid.Space{"druid": {Side: 2}}, 1},
	} {
		combat := link.CombatPositions{Creatures: map[string]grid.Square{"owl": {Col: tc.col}}, Spaces: tc.spaces}
		got, err := familiarViewers(t.Context(), nil, grid.Terrain{Grid: grid.Grid{Columns: 30, Rows: 4}}, mine, combat, member)
		if err != nil || len(got) != tc.eyes {
			t.Errorf("%s: %d eyes (error %v), want %d", tc.name, len(got), err, tc.eyes)
		}
	}
}

// walledScene is spaceScene with a wall down column 1, open or shut.
func walledScene(t *testing.T, spaces map[string]grid.Space, door grid.Door) *sight {
	t.Helper()
	sg := spaceScene(t, spaces)
	doors := grid.NewDoorLayer(sg.g)
	for row := range sg.g.Rows {
		doors.Set(1, row, door)
	}
	lit, err := vision.Compile(vision.Scene{Grid: sg.g, Base: grid.Dark, Doors: doors})
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	sg.entry.lit, sg.entry.set.doors = lit, doors
	return sg
}

func TestSpaceFogAWallSplitsWhereABigCreatureSeesFrom(t *testing.T) {
	t.Parallel()
	spaces := map[string]grid.Space{"druid": {Side: 3}}
	beyond := grid.Square{Col: 4}
	for _, tc := range []struct {
		door grid.Door
		want bool
	}{{grid.DoorClosed, false}, {grid.DoorOpen, true}} {
		sg := walledScene(t, spaces, tc.door)
		view, _ := sg.viewOf("u")
		if got := view.At(beyond) >= vision.SeenGrey; got != tc.want {
			t.Errorf("door %v: the view has %v = %v, want %v", tc.door, beyond, got, tc.want)
		}
		sense := vision.Senses{DarkvisionFt: 15}
		if got := link.CanSeeSpace(&combatSight{sg: sg}, spaces["druid"], sense, grid.Space{At: beyond}); got != tc.want {
			t.Errorf("door %v: CanSeeSpace = %v, want %v", tc.door, got, tc.want)
		}
		combat := link.CombatPositions{Creatures: map[string]grid.Square{"owl": {}}, Spaces: map[string]grid.Space{"owl": {Side: 3}}}
		member := link.PartyMember{CharacterID: "druid", Eyes: &link.FamiliarEyes{CreatureID: "owl"}}
		eyes, err := familiarViewers(t.Context(), nil, sg.terrain(), sg.stands, combat, member)
		if want := map[bool]int{false: 3, true: 9}[tc.want]; err != nil || len(eyes) != want {
			t.Errorf("door %v: %d eyes (error %v), want %d", tc.door, len(eyes), err, want)
		}
	}
}

// The master is warned of a character of 2 x 2 squares only when no square of it has light, and squares past the edge of
// the map do not count.
func TestSpaceFogTheDarkWarningIsOfEverySquare(t *testing.T) {
	t.Parallel()
	big := func(at grid.Square) map[string]grid.Space { return map[string]grid.Space{"druid": {At: at, Side: 2}} }
	for _, tc := range []struct {
		name string
		at   grid.Square
		lit  []grid.Square
		want bool
	}{
		{"all dark", grid.Square{}, nil, true},
		{"one lit square", grid.Square{}, []grid.Square{{Col: 1, Row: 1}}, false},
		{"past the edge, dark", grid.Square{Col: 29, Row: 3}, nil, true},
		{"past the edge, lit inside", grid.Square{Col: 29, Row: 3}, []grid.Square{{Col: 29, Row: 3}}, false},
	} {
		sg := spaceScene(t, big(tc.at))
		sg.members[0].Senses, sg.stands["druid"] = vision.Senses{}, tc.at
		painted := grid.NewLightLayer(sg.g)
		for _, sq := range tc.lit {
			painted.Set(sq.Col, sq.Row, grid.Bright)
		}
		lit, err := vision.Compile(vision.Scene{Grid: sg.g, Base: grid.Dark, Painted: painted})
		if err != nil {
			t.Fatalf("Compile() error = %v", err)
		}
		sg.entry.lit = lit
		if _, got := sg.inTheDark()["druid"]; got != tc.want {
			t.Errorf("%s: in the dark = %v, want %v", tc.name, got, tc.want)
		}
	}
}
