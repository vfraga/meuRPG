package play

import (
	"math"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/wall"
	"github.com/PuraFome/meuRPG/backend/internal/play/zonedef"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A wall (Wall of Fire, SRD 5.1) is a zone whose squares are a line or a ring laid from the point of origin.
// They are not a shape of the spell's area.
// A creature is inside the wall when its square is one of them.

// needsWall says the spell lays a wall: the cast must say its shape and its damaging side.
func needsWall(sp link.Spell) bool {
	d, ok := zonedef.OfSpell(sp)
	return ok && d.Kind == zonedef.Wall
}

// wallFor reads the wall of a cast or a preview on a map.
// A spell that lays a wall must have one, laid from a point of origin.
// No other spell takes one.
func wallFor(sp link.Spell, w *playv1.SpellWall, origin *playv1.SpellOrigin) (*wall.Spec, error) {
	switch {
	case !needsWall(sp):
		if w != nil {
			return nil, badArea("wall is for a spell that lays a wall")
		}
		return nil, nil
	case w == nil:
		return nil, errWallPlacementRequired()
	case origin == nil:
		return nil, badArea("a wall is laid from the point of origin: set origin")
	}
	spec, err := wall.Read(w)
	if err != nil {
		return nil, badArea(err.Error())
	}
	return &spec, nil
}

// errWallPlacementRequired is the refusal of a cast that lays a wall and comes without one.
func errWallPlacementRequired() error {
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WALL_PLACEMENT_REQUIRED,
		"this spell lays a wall: set wall with its shape, size and damaging side")
}

// burning is the squares of the damaging side the wall's own squares do not take, row by row from the top.
func (z *zone) burning() []grid.Square {
	if z.wall == nil {
		return nil
	}
	return z.wall.Burning(z.origin(), z.squares)
}

// hurtsAtEnd says whether the square is one the damaging side of the wall reaches.
func (z *zone) hurtsAtEnd(sq grid.Square) bool { return z.reach[sq] }

// wallStored are the columns of a zone row that keep the wall.
type wallStored struct {
	side     string
	dx, dy   int16
	lengthFt int32
}

// storedWall is the wall as the zone row keeps it; the zero value for a zone that is no wall.
func storedWall(w *wall.Spec) wallStored {
	if w == nil {
		return wallStored{}
	}
	return wallStored{
		side: w.SideName(), dx: int16(w.Dir.Dx), dy: int16(w.Dir.Dy), //nolint:gosec // -1 to 1
		lengthFt: clamp32(w.LengthFt, 0, math.MaxInt32),
	}
}
