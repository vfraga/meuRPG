package moving

import (
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// LandingSquares are the stored squares a rider may get off onto, next to the mount's whole space: the whole space of the
// rider stands there with nobody in it, and the rider can step to it from the nearest square of the mount. With no such
// square, the ones where only a smaller space is left, the rider squeezing.
func LandingSquares(t grid.Terrain, mount grid.Space, occ grid.OccupantMap, rider grid.Mover) []grid.Square {
	whole, smaller := besideMount(t, mount, occ, rider)
	return firstOf(whole, smaller)
}

// besideMount are the landings next to the mount the rider can step to, the whole spaces apart from the smaller ones.
func besideMount(t grid.Terrain, mount grid.Space, occ grid.OccupantMap, rider grid.Mover) (whole, smaller []grid.Square) {
	side := rider.Size.Side()
	cut := func(sq grid.Square) bool {
		from := mount.Nearest(sq) // a shut door it would enter stops it, as a forced move (Bars)
		return Bars(t.Move(from, t.Held(grid.Space{At: sq, Side: side}).Nearest(from), occ, rider), mount)
	}
	whole, smaller = freeAround(t, mount, occ, rider, 1)
	return slices.DeleteFunc(whole, cut), slices.DeleteFunc(smaller, cut)
}

func firstOf(whole, smaller []grid.Square) []grid.Square {
	if len(whole) > 0 {
		return whole
	}
	return smaller
}

// freeAround are the stored squares whose space for the rider is within reach squares of the mount's, apart from it, and
// has nobody on the squares it would hold: column by column, the whole spaces and the ones it would squeeze into.
func freeAround(t grid.Terrain, mount grid.Space, occ grid.OccupantMap, rider grid.Mover, reach int) (whole, smaller []grid.Square) {
	side, end := rider.Size.Side(), max(mount.Side, 1)+reach
	for dc := 1 - side - reach; dc < end; dc++ {
		for dr := 1 - side - reach; dr < end; dr++ {
			s := grid.Space{At: grid.Square{Col: mount.At.Col + dc, Row: mount.At.Row + dr}, Side: side}
			held, room := t.Stand(s)
			if s.Overlaps(mount) || slices.ContainsFunc(held.Squares(), func(sq grid.Square) bool {
				_, taken := occ.At(sq)
				return taken
			}) {
				continue
			}
			switch {
			case room == grid.RoomFree:
				whole = append(whole, s.At)
			case room == grid.RoomSqueezed && rider.Squeezes:
				smaller = append(smaller, s.At)
			}
		}
	}
	return whole, smaller
}

// NearerLanding orders the landings of a rider of the size by the gap to the mount's space, then by row, then by column.
func NearerLanding(mount grid.Space, rider grid.Size) func(a, b grid.Square) int {
	gap := func(sq grid.Square) int {
		dc, dr := grid.Gap(mount, grid.SpaceOf(sq, rider))
		return dc*dc + dr*dr
	}
	return func(a, b grid.Square) int {
		switch {
		case gap(a) != gap(b):
			return gap(a) - gap(b)
		case a.Row != b.Row:
			return a.Row - b.Row
		}
		return a.Col - b.Col
	}
}

// mountSearchReach is how far, in squares, a rider with no free square next to the mount looks for the nearest one.
const mountSearchReach = 10

// ThrownSquare is the square a rider thrown off a mount lands on: the nearest free one next to the mount's space, in the
// order of gap, then row, then column; with none, the nearest free square, and noRoom says so. A whole free square is
// taken before any where only a smaller space is left.
func ThrownSquare(t grid.Terrain, occ grid.OccupantMap, mount grid.Space, rider grid.Mover) (to grid.Square, noRoom bool) {
	nearer := NearerLanding(mount, rider.Size)
	near, nearSmaller := besideMount(t, mount, occ, rider)
	far, farSmaller := freeAround(t, mount, occ, rider, mountSearchReach)
	for _, group := range []struct {
		squares []grid.Square
		noRoom  bool
	}{{near, false}, {far, true}, {nearSmaller, false}, {farSmaller, true}} {
		if len(group.squares) > 0 {
			return slices.MinFunc(group.squares, nearer), group.noRoom
		}
	}
	return mount.At, true
}
