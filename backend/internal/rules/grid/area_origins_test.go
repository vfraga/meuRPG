package grid_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// areaOrigins is testdata/area_origins.json: what the rules say of the areas and the distances of a caster of each
// size. The web's area picker reads the same file in its spec, so what it draws before the server answers is held to it.
type areaOrigins struct {
	Columns int          `json:"columns"`
	Rows    int          `json:"rows"`
	Casters []originCase `json:"casters"`
}

type originCase struct {
	Name     string     `json:"name"`
	At       [2]int     `json:"at"`
	Side     int        `json:"side"`
	Held     string     `json:"held"`
	RangesFt []string   `json:"rangesFt"` // one line a row, one number a column
	Areas    []areaCase `json:"areas"`
}

type areaCase struct {
	Shape     string `json:"shape"`
	SizeFt    int    `json:"sizeFt"`
	WidthFt   int    `json:"widthFt"`
	Direction [2]int `json:"direction"`
	Origin    [2]int `json:"origin"`
	Squares   string `json:"squares"`
}

func squaresText(squares []grid.Square) string {
	parts := make([]string, len(squares))
	for i, s := range squares {
		parts[i] = fmt.Sprintf("%d,%d", s.Col, s.Row)
	}
	return strings.Join(parts, " ")
}

func originCaseOf(name string, g grid.Grid, s grid.Space) originCase {
	out := originCase{Name: name, At: [2]int{s.At.Col, s.At.Row}, Side: s.Side, Held: squaresText(s.Squares())}
	for row := range g.Rows {
		line := make([]string, g.Columns)
		for col := range g.Columns {
			to := grid.Square{Col: col, Row: row}
			line[col] = fmt.Sprint(grid.RangeFt(s.Nearest(to), to))
		}
		out.RangesFt = append(out.RangesFt, strings.Join(line, " "))
	}
	for _, a := range []grid.Area{
		{Shape: grid.ShapeCone, SizeFt: 15},
		{Shape: grid.ShapeLine, SizeFt: 30},
		{Shape: grid.ShapeLine, SizeFt: 20, WidthFt: 10},
		{Shape: grid.ShapeCube, SizeFt: 15},
		{Shape: grid.ShapeCube, SizeFt: 10},
	} {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				d := grid.Direction{Dx: dx, Dy: dy}
				if !d.Valid() {
					continue
				}
				t := grid.Terrain{Grid: g}
				from := t.OpenEdge(s, d)
				out.Areas = append(out.Areas, areaCase{
					Shape: string(a.Shape), SizeFt: a.SizeFt, WidthFt: a.WidthFt,
					Direction: [2]int{dx, dy}, Origin: [2]int{from.Col, from.Row},
					Squares: squaresText(t.OpenArea(from, a.FromCaster(from, d), false)),
				})
			}
		}
	}
	return out
}

func TestTheAreaOriginsTheWebReadsAreTheRules(t *testing.T) {
	t.Parallel()
	g, at := grid.Grid{Columns: 14, Rows: 12}, grid.Square{Col: 5, Row: 4}
	want := areaOrigins{Columns: g.Columns, Rows: g.Rows, Casters: []originCase{
		originCaseOf("one square", g, grid.Space{At: at, Side: 1}),
		originCaseOf("Large", g, grid.Space{At: at, Side: 2}),
		originCaseOf("Huge", g, grid.Space{At: at, Side: 3}),
		originCaseOf("Large, squeezed into its east column", g, grid.Space{At: at, Side: 2}.WithOff(0b0101)),
		originCaseOf("Huge, squeezed into its south-east block", g, grid.Space{At: at, Side: 3}.WithOff(0b001001111)),
	}}
	text, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	text = append(bytes.ReplaceAll(text, []byte("},{"), []byte("},\n{")), '\n') // one area a line
	file := filepath.Join("testdata", "area_origins.json")
	if *updateSweep {
		if err := os.WriteFile(file, text, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if !bytes.Equal(got, text) {
		t.Fatalf("%s is not what the rules say now: run with -update, and run the web's area-origins.spec.ts", file)
	}
}
