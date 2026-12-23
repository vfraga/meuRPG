// Package reach is how far a spell or an attack reaches (SRD 5.1, "Spell Range"), in a combat and out of one, over plain
// values: the limit of a range, whether a target is beyond it, the words that say why a target is not in reach, and the
// marking of the targets a Distant Spell would bring back in reach.
package reach

import (
	"strconv"
	"strings"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// TouchFt is the reach of a Touch spell.
const TouchFt = 5

// Behind is the reason a target behind total cover is not in reach, in Portuguese; WearsArmor the one Mage Armor gives.
const (
	Behind     = "Atrás de cobertura total."
	WearsArmor = "Está de armadura: a Armadura Arcana não funciona."
)

// Limit is how far a spell of this range reaches, and whether it has a limit at all: the caster alone for a spell that stays
// on the caster, 5 ft for touch, the distance for a ranged spell, and no limit for sight, unlimited and special ranges, which
// are the table's to judge. It is Of for a spell with no reach of its own: a Self spell is limited when it is caster only.
func Limit(kind string, ft int32, casterOnly bool) (int32, bool) {
	return Of(kind, int(ft), 0, !casterOnly)
}

// NoSlack is the slack of a limit that already holds every foot the spell may stretch.
const NoSlack int32 = 0

// Beyond says whether a target at dist feet is farther than a range of limit feet and slack more: the comparison of the lists of
// targets, of the Distant marking and of the map check of a cast.
func Beyond(dist, limit, slack int32) bool { return dist > limit+slack }

// Meters writes feet as the app does, in meters at 1,5 m a square: "1,5 m", "9 m".
func Meters(ft int32) string {
	text := strconv.FormatFloat(float64(ft)*0.3, 'f', 1, 64)
	text = strings.TrimSuffix(text, ".0")
	return strings.Replace(text, ".", ",", 1) + " m"
}

// OutOfReach is the reason a target is too far, in Portuguese.
func OutOfReach(kind string, limit int32) string {
	if kind == rules.RangeTouch {
		return "Fora do alcance do toque (" + Meters(limit) + ")."
	}
	return "Fora do alcance da magia (" + Meters(limit) + ")."
}

// Between is the distance in feet between two characters on the map, false when either has no square.
func Between(pos map[string]grid.Square, a, b string) (int32, bool) {
	pa, okA := pos[a]
	pb, okB := pos[b]
	if !okA || !okB {
		return 0, false
	}
	return conv.Int32(max(grid.RangeFt(pa, pb), 0)), true
}

// BehindCover says, for each character, whether it stands behind total cover from the caster on the terrain; false for the
// caster and for a character with no square.
func BehindCover(t grid.Terrain, pos map[string]grid.Square, casterID string) func(string) bool {
	from, placed := pos[casterID]
	return func(id string) bool {
		to, ok := pos[id]
		return placed && ok && id != casterID && t.CoverBetween(from, to, nil) == grid.CoverTotal
	}
}

// WhyNot is why the spell does not reach a target other than its caster, or "" when it does.
func WhyNot(spell *playv1.CastingSpell, t *playv1.CastingTarget, limit int32, limited, behind bool) string {
	switch {
	case limited && spell.GetCasterOnly():
		return "Só quem conjura."
	case limited && t.GetDistanceKnown() && Beyond(t.GetDistanceFt(), limit, NoSlack):
		return OutOfReach(spell.GetRangeKind(), limit)
	case behind && spell.GetMaxTargets() > 0:
		return Behind
	}
	return ""
}
