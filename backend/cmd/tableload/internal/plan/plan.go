// Package plan decides, from a seed alone, everything the load test's table is
// made of: the characters, the creatures, the walls and where each token
// starts. It reaches nothing, so two runs with one seed prepare the same table
// from the same catalog; the fight's dice are the server's.
package plan

import (
	"math"
	"strconv"
)

// The sizes of the table.
const (
	Players = 6
	NPCs    = 6
	Columns = 24
	Rows    = 16
)

const (
	wallSegments = 5
	border       = 2
	minWall      = 3
	wallSpread   = 4
)

var levels = []int32{3, 4, 5}

// Square is a square of the grid, from 0.
type Square struct{ Col, Row int }

// Scores are the six ability scores.
type Scores struct{ Str, Dex, Con, Int, Wis, Cha int32 }

// Character is one player's character.
type Character struct {
	Name, RaceKey, SubraceKey, ClassKey, SubclassKey, ArmorKey string
	Level                                                      int32
	Shield                                                     bool
	Scores                                                     Scores
	Skills, Weapons, Cantrips, Spells                          []string
}

// Plan is the table of one seed.
type Plan struct {
	Seed         int64
	Name         string
	Characters   []Character
	Walls        []Square
	PlayerStarts []Square
	NPCStarts    []Square
	// CreaturePicks chooses each NPC: an index into the catalog's creatures,
	// taken modulo how many there are.
	CreaturePicks []int
}

// New returns the plan of a seed.
func New(seed int64) Plan {
	r := &source{}
	for _, b := range strconv.FormatInt(seed, 10) {
		r.state = r.next() + uint64(max(b, 0))
	}
	p := Plan{Seed: seed, Name: "Mesa de carga", Characters: party()}
	for i := range p.Characters {
		p.Characters[i].Level = levels[r.intn(len(levels))]
	}
	taken := map[Square]bool{}
	p.Walls = walls(r, taken)
	p.PlayerStarts = starts(r, taken, Players, 0)
	p.NPCStarts = starts(r, taken, NPCs, Columns/2)
	for range NPCs {
		p.CreaturePicks = append(p.CreaturePicks, r.intn(math.MaxInt32))
	}
	return p
}
