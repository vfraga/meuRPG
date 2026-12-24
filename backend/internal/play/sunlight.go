package play

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/sunlit"
	"github.com/PuraFome/meuRPG/backend/internal/play/zonedef"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The scopes of the sunlight a combat keeps (encounters.sunlight_scope).
const (
	sunScopeMap     = sunlit.ScopeMap
	sunScopeSquares = sunlit.ScopeSquares
)

// sunlight is the sunlight of a combat as the rolls read it (RN-20, RN-29): who stands in it. The zero value is no
// sunlight, so a caller with no combat at hand lights nobody.
type sunlight struct {
	on bool
	// squaresOnly: only the squares are sunlit; otherwise the whole map (or the whole combat) is.
	squaresOnly bool
	squares     map[grid.Square]bool
	// dark are the squares a magical Darkness covers: the sun does not reach them.
	dark map[grid.Square]bool
	// board is the combat's grid (zero: unknown) and cs its combatants, for the mount of a rider.
	board grid.Grid
	cs    []playdb.Combatant
}

// lit says whether the combatant stands in sunlight: any square of its space on the grid does (a wall square too: the
// reading has no terrain, and only a creature that already stands in a wall has one). Darkness beats the sun; an unplaced
// combatant is in the sun of the whole map and in none of the squares.
func (u sunlight) lit(c playdb.Combatant) bool {
	if !u.on {
		return false
	}
	if !placed(c) {
		return !u.squaresOnly
	}
	return slices.ContainsFunc(spreadOf(u.cs, c, true).Whole().Squares(), func(sq grid.Square) bool {
		return (u.board == grid.Grid{} || u.board.Contains(sq)) && !u.dark[sq] && (!u.squaresOnly || u.squares[sq])
	})
}

// facts sets the creature's Sunlit by where the combatant stands.
func (u sunlight) facts(cr combat.Creature, c playdb.Combatant) combat.Creature {
	cr.Sunlit = u.lit(c)
	return cr
}

// sunlightOf reads the sunlight of the combat: nothing is read while it is off. A combat with no grid has no squares,
// so the whole of it is in the sun. held are the combatants the caller has, at least those it asks about; all of them are
// read only for a rider whose mount is not among them.
func (s *Service) sunlightOf(ctx context.Context, q *playdb.Queries, enc playdb.Encounter, held []playdb.Combatant) (sunlight, error) {
	if !enc.SunlightOn {
		return sunlight{}, nil
	}
	var zs []*zone
	cs := held
	if !isTheatre(enc) {
		var err error
		if zs, err = readZonesOf(ctx, q, enc.ID); err != nil {
			return sunlight{}, err
		}
		if slices.ContainsFunc(held, func(c playdb.Combatant) bool { return c.MountedOnID != nil && ridingOn(held, c) == nil }) {
			if cs, err = q.ListCombatants(ctx, enc.ID); err != nil {
				return sunlight{}, fmt.Errorf("list the combatants: %w", err)
			}
		}
	}
	return sunlightFrom(enc, zs, cs), nil
}

// sunlightFrom is the sunlight of a combat from its row and the zones it keeps: the pure part of sunlightOf, which
// the master's view of the combat reads from the data it already has.
func sunlightFrom(enc playdb.Encounter, zones []*zone, cs []playdb.Combatant) sunlight {
	if !enc.SunlightOn {
		return sunlight{}
	}
	out := sunlight{on: true}
	if isTheatre(enc) {
		return out
	}
	out.board, out.cs = grid.Grid{Columns: int(enc.GridColumns), Rows: int(enc.GridRows)}, cs
	if enc.SunlightScope == sunScopeSquares {
		out.squaresOnly, out.squares = true, squareSet(zonedef.SquaresOfJSON(enc.SunlightSquares))
	}
	for _, z := range zones {
		if z.def.Sight != zonedef.SightDark {
			continue
		}
		if out.dark == nil {
			out.dark = map[grid.Square]bool{}
		}
		for _, sq := range z.squares {
			out.dark[sq] = true
		}
	}
	return out
}

// sunReading gives the sunlight an action's saving throws read: one reading for all of them.
type sunReading = func() (sunlight, error)

// sunOnce reads the sunlight when a save first asks for it, and never while the sun is off.
func (s *Service) sunOnce(ctx context.Context, q *playdb.Queries, enc playdb.Encounter, held ...playdb.Combatant) sunReading {
	return sync.OnceValues(func() (sunlight, error) { return s.sunlightOf(ctx, q, enc, held) })
}

// read is a reading already made, as a sunReading.
func (u sunlight) read() (sunlight, error) { return u, nil }

func squareSet(sq []grid.Square) map[grid.Square]bool {
	out := make(map[grid.Square]bool, len(sq))
	for _, s := range sq {
		out[s] = true
	}
	return out
}
