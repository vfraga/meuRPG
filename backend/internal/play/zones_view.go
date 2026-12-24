package play

import (
	"math"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/apiwords"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/space"
	"github.com/PuraFome/meuRPG/backend/internal/play/zonedef"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The areas spells keep on the map, as a viewer reads them (Encounter.zones). A player gets the zone
// of a caster they see and no other: the zone of a hidden caster is the master's, who reads it marked
// as such, and nothing of it reaches a player (RN-10). The squares are the zone's own; the map draws them.

// zonesView lists the zones the viewer reads, oldest first.
func (d *encounterData) zonesView(v combatViewer, names func(string) string) []*playv1.SpellZone {
	if d.enc.Status != statusActive || isTheatre(d.enc) {
		return nil
	}
	var out []*playv1.SpellZone
	for _, z := range d.zones {
		owner, ok := combatantByID(d.cs, z.row.OwnerID)
		if !ok || !v.sees(owner) {
			continue
		}
		view := z.view(owner, d.enc.Round, names)
		if v.master || v.owns(owner) {
			z.addDetails(view, names, v.master)
		} else {
			view.DetailsHidden, view.RoundsLeft = true, 0
			if !z.onlySeen(view, v) {
				continue
			}
		}
		view.OccupantIds = z.occupantsFor(boardOf(d.enc), d.cs, v)
		out = append(out, view)
	}
	return out
}

// onlySeen cuts the squares of a zone the viewer reads to the ones they see now, never the ones they remember
// (RN-10): on a map with the fog of war a player does not read where a cloud or a wall lies in the dark. It says
// whether anything is left to send. The master, the caster's own player and a map without the fog read it whole.
func (z *zone) onlySeen(view *playv1.SpellZone, v combatViewer) bool {
	if v.sight == nil {
		return true
	}
	seen := func(sq grid.Square) bool { return v.sight.sight.Sees(v.userID, sq) }
	// The edge of a zone that blocks sight is read too; the squares behind it are not.
	own := func(sq grid.Square) bool {
		return seen(sq) || (z.def.Sight != zonedef.SightNone && space.Faces(sq, z.has, seen))
	}
	kept := slices.DeleteFunc(slices.Clone(z.squares), func(sq grid.Square) bool { return !own(sq) })
	if len(kept) == 0 {
		return false
	}
	view.Squares = squaresProto(kept)
	if !own(z.origin()) {
		view.Origin = originProto(kept[0]) // a square the viewer reads, so the answer holds nothing of the unseen ones
	}
	view.BurningSquares = squaresProto(slices.DeleteFunc(z.burning(), func(sq grid.Square) bool { return !seen(sq) }))
	if z.wall != nil && len(view.BurningSquares) == 0 {
		view.WallSide = playv1.WallSide_WALL_SIDE_UNSPECIFIED // no side is told before a burning square is in sight
	}
	if z.wall != nil && !z.wall.Ring && len(kept) < len(z.squares) {
		view.SizeFt = clamp32(grid.RangeFt(kept[0], kept[len(kept)-1])+grid.FeetPerSquare, 0, math.MaxInt32) // the length read, not the wall's
	}
	return true
}

// occupantsFor are the creatures inside the area now, as the zone asks it (holds), that the viewer sees.
func (z *zone) occupantsFor(board grid.Grid, cs []playdb.Combatant, v combatViewer) []string {
	var out []string
	pool := coverPool(cs, v) // a rider whose mount the viewer does not see is its own square (RN-10)
	for _, o := range pool {
		if !o.Defeated && z.holds(board, pool, o) {
			out = append(out, o.ID)
		}
	}
	return out
}

// view is the zone as the API tells it to anyone who sees its caster: the name, the shape, the squares, the
// concentration and how it moves.
func (z *zone) view(owner playdb.Combatant, round int32, names func(string) string) *playv1.SpellZone {
	shape, size := z.def.Shape, z.sizeFt()
	if z.wall != nil {
		shape, size = z.wall.Shape() // the wall the caster laid, not the spell's largest
	}
	out := &playv1.SpellZone{
		Id: z.row.ID, SpellKey: z.row.SpellKey, OwnerCombatantId: owner.ID, OwnerLabel: owner.Label,
		Shape: apiwords.Shape(shape), SizeFt: clamp32(size, 0, math.MaxInt32),
		Origin: originProto(z.origin()), Squares: squaresProto(z.squares),
		Concentration: z.row.Concentration, RoundsLeft: zonedef.RoundsLeft(z.row.EndsRound, round), Movement: z.def.Movement,
		Visibility: playv1.SpellZoneVisibility_SPELL_ZONE_VISIBILITY_EVERYONE,
	}
	if z.wall != nil {
		out.WallSide, out.BurningSquares = z.wall.Side, squaresProto(z.burning())
	}
	if names != nil {
		out.SpellNamePt = names(z.row.SpellKey)
	}
	if owner.Hidden {
		out.Visibility = playv1.SpellZoneVisibility_SPELL_ZONE_VISIBILITY_MASTER_ONLY
	}
	return out
}

// addDetails adds the numbers of the spell: the master's, and the caster's own player's.
func (z *zone) addDetails(out *playv1.SpellZone, names func(string) string, master bool) {
	out.SaveAbility, out.DamageDice, out.DamageTypeKey = z.row.SaveAbility, z.row.DamageDice, z.row.DamageType
	if z.row.SaveAbility != "" {
		out.SaveDc = new(z.row.SaveDc)
		out.HalfOnSave = z.row.DamageDice != ""
	}
	if z.def.Movement == playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_DRIFTS {
		out.MovesPerTurnFt = zonedef.DriftFt
	}
	out.Notes = z.def.Notes(master)
	if names != nil {
		if z.row.SaveAbility != "" {
			out.SaveAbilityNamePt = names("ability:" + z.row.SaveAbility)
		}
		if z.row.DamageType != "" {
			out.DamageTypeNamePt = names(z.row.DamageType)
		}
	}
}
