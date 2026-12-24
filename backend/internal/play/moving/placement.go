package moving

import (
	"math"
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// keepApartSquares is how close to a player's character a creature is not placed
// on its own: 10 ft, two squares by the distance of an attack (RN-21), so it never
// starts within the reach of one.
const keepApartSquares = 2

// halves splits a side of the grid in two: the middle of the map.
const halves = 2

// Placement picks the squares of the combatants that come to a map without one
// ("Colocar no mapa", the NPCs when the combat begins). A square is allowed when the
// whole space of the creature from it can be stood on (no wall, no column, no shut
// door) and nobody is on it. Among the allowed squares, the ones farther than
// keepApartSquares from every
// player's character come first, and the one nearest the middle of the fight wins;
// when none is that far, the allowed square farthest from the players wins.
type Placement struct {
	terrain grid.Terrain
	taken   map[grid.Square]bool
	party   []grid.Space
	center  grid.Square
}

// NewPlacement works out the squares in play from the spaces that are taken, which of them are player's characters'
// (party) and the middle of the fight: center when it is a square of the map, else the middle of the grid.
func NewPlacement(terrain grid.Terrain, occupied, party []grid.Space, center *grid.Square) *Placement {
	p := &Placement{terrain: terrain, taken: map[grid.Square]bool{}, party: party}
	for _, s := range occupied {
		p.take(s)
	}
	p.center = grid.Square{Col: terrain.Grid.Columns / halves, Row: terrain.Grid.Rows / halves}
	if center != nil && terrain.Grid.Contains(*center) {
		p.center = *center
	}
	return p
}

func (p *Placement) take(s grid.Space) {
	for _, sq := range s.Squares() {
		p.taken[sq] = true
	}
}

// free says whether every square of the space can be stood on and has nobody.
func (p *Placement) free(s grid.Space) bool {
	return !slices.ContainsFunc(s.Squares(), func(sq grid.Square) bool { return p.taken[sq] || !p.terrain.Standable(sq) })
}

// apart is how many squares the space is from the nearest player's character,
// math.MaxInt when there is none.
func (p *Placement) apart(s grid.Space) int {
	d := math.MaxInt
	for _, o := range p.party {
		d = min(d, grid.SpaceRangeSquares(o, s))
	}
	return d
}

// spot is an allowed square and how it ranks.
type spot struct {
	sq    grid.Square
	apart int // squares from the nearest player's character
	away  int // squared distance from the middle of the fight
}

// far says the square is out of reach of every player's character.
func (c spot) far() bool { return c.apart > keepApartSquares }

// beats says whether c is the better square: a far one over one that is not, the
// nearer the middle among the far, and the farther from the players among the rest
// (the middle breaks a tie).
func (c spot) beats(o spot) bool {
	switch {
	case c.far() != o.far():
		return c.far()
	case !c.far() && c.apart != o.apart:
		return c.apart > o.apart
	}
	return c.away < o.away
}

// Next picks the stored square for one more creature, whose space has the side, and
// takes the space, or reports that the map has no room left for it. Squares are read
// row by row, so a tie goes to the first.
func (p *Placement) Next(side int) (grid.Square, bool) {
	var best spot
	found := false
	for row := range p.terrain.Grid.Rows {
		for col := range p.terrain.Grid.Columns {
			s := grid.Space{At: grid.Square{Col: col, Row: row}, Side: side}
			if !p.free(s) {
				continue
			}
			c := spot{sq: s.At, apart: p.apart(s), away: centerDistance(p.center, s.Nearest(p.center))}
			if !found || c.beats(best) {
				best, found = c, true
			}
		}
	}
	if found {
		p.take(grid.Space{At: best.sq, Side: side})
	}
	return best.sq, found
}

// centerDistance orders the squares by how close they are to the middle: the
// squared straight distance, exact in integers.
func centerDistance(a, b grid.Square) int {
	dc, dr := a.Col-b.Col, a.Row-b.Row
	return dc*dc + dr*dr
}
