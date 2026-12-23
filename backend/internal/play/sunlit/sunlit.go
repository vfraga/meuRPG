// Package sunlit is which squares of a combat the sunlight reaches, as the master's request changes them.
package sunlit

import (
	"errors"
	"math"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

const (
	// ScopeMap is the sunlight that reaches the whole map.
	ScopeMap = "map"
	// ScopeSquares is the sunlight that reaches the squares the master lit.
	ScopeSquares = "squares"
	// MaxSquares is what the table's check allows (encounters_sunlight_squares_valid).
	MaxSquares = 4096
)

// Grid is what the sunlight of a combat is now, and the grid its squares are on.
type Grid struct {
	Scope         string
	Theatre       bool
	Columns, Rows int32
	Squares       []grid.Square
}

// Next is the scope and the sorted squares the combat keeps after the request, or the refusal.
func Next(on Grid, req *playv1.SetSunlightRequest) (string, []grid.Square, error) {
	scope, err := scopeOf(on, req.GetScope())
	if err != nil {
		return "", nil, err
	}
	adds, removes := req.GetAddSquares(), req.GetRemoveSquares()
	if len(adds) > MaxSquares || len(removes) > MaxSquares {
		return "", nil, invalid("too many squares")
	}
	if on.Theatre || on.Columns <= 0 || on.Rows <= 0 { // no grid, no squares to light: the sun reaches the whole combat (a grid whose map was deleted keeps its squares)
		if scope == ScopeSquares && req.GetScope() != playv1.SunlightScope_SUNLIGHT_SCOPE_UNSPECIFIED {
			return "", nil, invalid("a combat with no grid has no squares: the sunlight reaches all of it")
		}
		if len(adds)+len(removes) > 0 {
			return "", nil, invalid("a combat with no grid has no squares")
		}
		return ScopeMap, nil, nil
	}
	out, err := edited(on, adds, removes)
	return scope, out, err
}

// invalid is a refusal of the request: the caller answers it as an invalid argument.
func invalid(msg string) error {
	return errors.New(msg)
}

// scopeOf is the scope the request asks for; an unspecified one keeps the combat's.
func scopeOf(on Grid, ask playv1.SunlightScope) (string, error) {
	switch ask {
	case playv1.SunlightScope_SUNLIGHT_SCOPE_UNSPECIFIED:
		return on.Scope, nil
	case playv1.SunlightScope_SUNLIGHT_SCOPE_MAP:
		return ScopeMap, nil
	case playv1.SunlightScope_SUNLIGHT_SCOPE_SQUARES:
		return ScopeSquares, nil
	}
	return "", invalid("unknown sunlight scope")
}

// edited is the combat's sunlit squares with the removals and then the additions applied, sorted by row then column.
func edited(on Grid, adds, removes []*playv1.SunlightSquare) ([]grid.Square, error) {
	set := map[grid.Square]bool{}
	for _, sq := range on.Squares {
		set[sq] = true
	}
	for _, sq := range removes {
		g, err := squareOf(on, sq)
		if err != nil {
			return nil, err
		}
		delete(set, g)
	}
	for _, sq := range adds {
		g, err := squareOf(on, sq)
		if err != nil {
			return nil, err
		}
		set[g] = true
	}
	if len(set) > MaxSquares {
		return nil, invalid("the sunlit squares pass the limit")
	}
	out := make([]grid.Square, 0, len(set))
	for sq := range set {
		out = append(out, sq)
	}
	slices.SortFunc(out, func(a, b grid.Square) int {
		if a.Row != b.Row {
			return a.Row - b.Row
		}
		return a.Col - b.Col
	})
	return out, nil
}

// squareOf checks the square is inside the combat's grid.
func squareOf(on Grid, sq *playv1.SunlightSquare) (grid.Square, error) {
	if sq.GetCol() < 0 || sq.GetRow() < 0 || sq.GetCol() >= on.Columns || sq.GetRow() >= on.Rows {
		return grid.Square{}, invalid("a square is off the grid")
	}
	return grid.Square{Col: int(sq.GetCol()), Row: int(sq.GetRow())}, nil
}

// Show writes the sunlight as the master reads it.
func Show(on bool, at Grid, out *playv1.Encounter) {
	out.SunlightOn = on
	switch at.Scope {
	case ScopeMap:
		out.SunlightScope = playv1.SunlightScope_SUNLIGHT_SCOPE_MAP
	case ScopeSquares:
		out.SunlightScope = playv1.SunlightScope_SUNLIGHT_SCOPE_SQUARES
	}
	for _, sq := range at.Squares {
		out.SunlightSquares = append(out.SunlightSquares, &playv1.SunlightSquare{Col: column(sq.Col), Row: column(sq.Row)})
	}
}

// column is a square's column or row as the API writes it.
func column(n int) int32 {
	return int32(min(max(n, 0), math.MaxInt32))
}
