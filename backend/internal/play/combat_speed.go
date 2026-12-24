package play

import (
	"context"
	"math"
	"slices"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/moving"
	playdb "github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The arithmetic of the speeds is package moving's; this file reads a combatant into it and reads the map's surface under it.

// bodyOf is the combatant's numbers as package moving reads them. The speeds are the combatant's own: the sheet's, the features' and
// effects' (what combatCharacter copied when it entered), the creature's, or the Wild Shape form's, with the climbing speed an
// effect gives (moving.Body.ClimbingAsWalk).
func bodyOf(c playdb.Combatant) moving.Body {
	return moving.Body{
		Airborne: c.Airborne && c.SpeedFlyFt > 0, Hovers: c.Hovers,
		WalkFt: c.SpeedFt, FlyFt: c.SpeedFlyFt, SwimFt: c.SpeedSwimFt, ClimbFt: c.SpeedClimbFt,
		Prone: isProne(c), Stopped: c.EffectNoMove || slices.ContainsFunc(c.Conditions, func(k string) bool { return slices.Contains(moving.NoSpeed, k) }),
		Dashed: c.Dashed, SpeedAddFt: c.EffectSpeedAddFt, SpeedPct: c.EffectSpeedPct,
		UsedDFt: c.MovementUsedDft, RunDFt: c.LastMoveDft, Size: sizeToGrid[sizeKey(c.Size)],
		JumpLongDFt: c.JumpLongDft, JumpLongBonusDFt: c.JumpLongBonusDft, JumpHighDFt: c.JumpHighDft, JumpDoubled: c.JumpDoubled,
	}.ClimbingAsWalk(c.EffectClimb)
}

// speedsNow is each of its speeds as the counters read it (moving.Body.At), for Combatant.speeds_now.
func speedsNow(c playdb.Combatant) *playv1.CombatantSpeeds {
	b := bodyOf(c)
	at := func(ft int32) int32 { return clamp32(b.At(ft), 0, math.MaxInt32) }
	return &playv1.CombatantSpeeds{WalkDft: at(c.SpeedFt), FlyDft: at(c.SpeedFlyFt), SwimDft: at(c.SpeedSwimFt), ClimbDft: at(b.ClimbFt), BurrowDft: at(c.SpeedBurrowFt)}
}

// speedsOf is the combatant's speed on each surface and what it has spent this turn.
func speedsOf(c playdb.Combatant) grid.Speeds { return bodyOf(c).Speeds() }

// moverOf says how a combatant moves (moving.Body.Mover).
func moverOf(c playdb.Combatant) grid.Mover { return bodyOf(c).Mover() }

// readiedSpeedsOf are the speeds of a readied move of up to moveFt (moving.Body.ReadiedSpeeds).
func readiedSpeedsOf(c playdb.Combatant, moveFt int32) grid.Speeds {
	return bodyOf(c).ReadiedSpeeds(int(moveFt) * dftPerFt)
}

// movementLeftAtDFt is the movement the combatant has left on a surface, in tenths of a foot.
func movementLeftAtDFt(c playdb.Combatant, sf grid.Surface) int { return speedsOf(c).LeftAt(sf) }

// mostLeftDFt is the movement left on a surface by any way the combatant may choose (moving.Body.MostLeftAt).
func mostLeftDFt(c playdb.Combatant, sf grid.Surface) int { return bodyOf(c).MostLeftAt(sf) }

// mostSpeedDFt is the speed mostLeftDFt is taken from (moving.Body.MostSpeedAt).
func mostSpeedDFt(c playdb.Combatant, sf grid.Surface) int { return bodyOf(c).MostSpeedAt(sf) }

// speedOnDFt is the combatant's speed on a surface, in tenths of a foot.
func speedOnDFt(c playdb.Combatant, sf grid.Surface) int { return speedsOf(c).Limit(sf) }

// surfaceLayerOf reads the surface layer of the combat's map: one indexed read of one column. It is nil for a combat without a map
// (the theatre of the mind) or one that ended, where everybody stands on the floor.
func (s *Service) surfaceLayerOf(ctx context.Context, tx pgx.Tx, enc playdb.Encounter) (*grid.SurfaceLayer, error) {
	if s.terrain == nil || enc.MapID == nil || enc.Status == statusEnded {
		return nil, nil
	}
	return s.terrain.Surface(ctx, tx, *enc.MapID, grid.Grid{Columns: int(enc.GridColumns), Rows: int(enc.GridRows)})
}

// surfaceUnder is the surface the viewer may know a combatant stands on (RN-10): the real one for the master, for a player when the fog
// lets them see the square (their own character's always) and for a map without the fog. A bigger creature is on the surface of most of the
// squares of its space the viewer sees; with none seen it is floor to them. A player takes the space of a mount they see (cs).
func surfaceUnder(layer *grid.SurfaceLayer, v combatViewer, cs []playdb.Combatant, c playdb.Combatant) grid.Surface {
	if layer == nil || !placed(c) {
		return grid.SurfaceFloor
	}
	seen := slices.DeleteFunc(spreadOf(coverPool(cs, v), c, true).Squares(), func(sq grid.Square) bool {
		return !layer.Grid().Contains(sq) || (!v.master && v.sight != nil && !v.sight.sight.Sees(v.userID, sq))
	})
	return grid.SurfaceOn(seen, func(sq grid.Square) grid.Surface { return layer.Get(sq.Col, sq.Row) })
}

// standingSurface is the surface one combatant stands on, as the viewer may know it.
func (s *Service) standingSurface(ctx context.Context, tx pgx.Tx, enc playdb.Encounter, v combatViewer, cs []playdb.Combatant, c playdb.Combatant) (grid.Surface, error) {
	layer, err := s.surfaceLayerOf(ctx, tx, enc)
	if err != nil {
		return grid.SurfaceFloor, err
	}
	return surfaceUnder(layer, v, cs, c), nil
}

// standingSurfaces says what each combatant a view carries a counter of stands on, as the viewer may know it: the counter of a swimmer
// reads its swim speed only while it is in water the viewer sees (RN-10). It reads the surface layer once and only when the view carries
// a counter (the master's, or a player with a placed character); nothing else of the map is read. A combatant it does not name stands on
// the floor.
func (s *Service) standingSurfaces(ctx context.Context, d *encounterData, v combatViewer) (map[string]grid.Surface, error) {
	if !v.master && !slices.ContainsFunc(d.cs, func(c playdb.Combatant) bool { return v.owns(c) && placed(c) }) {
		return nil, nil
	}
	layer, err := s.surfaceLayerOf(ctx, nil, d.enc)
	if err != nil || layer == nil {
		return nil, err
	}
	out := make(map[string]grid.Surface)
	for _, c := range d.cs {
		if sf := surfaceUnder(layer, v, d.cs, c); sf != grid.SurfaceFloor {
			out[c.ID] = sf
		}
	}
	return out, nil
}
