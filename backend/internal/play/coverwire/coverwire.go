// Package coverwire takes a cover off what an attacker ignores it for.
package coverwire

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
)

// SpellIgnores is ignoresCover for a spell the caster casts: a ranged spell
// attack, when the caster's spell attacks ignore cover. A saving throw keeps the
// cover's bonus (Chama Sagrada's own rule aside).
func SpellIgnores(t link.Traits, sp link.Spell) bool {
	return sp.AttackType == "ranged" && t.SpellAttackIgnoresCover
}

// ClearPartial takes half and three-quarters cover off a target list's entry: the
// attacker ignores it for this attack. Total cover stays.
func ClearPartial(t *playv1.TargetInReach) {
	if t.GetCover() == playv1.CoverDegree_COVER_DEGREE_HALF || t.GetCover() == playv1.CoverDegree_COVER_DEGREE_THREE_QUARTERS {
		t.Cover, t.CoverSource = playv1.CoverDegree_COVER_DEGREE_NONE, playv1.CoverSource_COVER_SOURCE_UNSPECIFIED
	}
}

// OrNone is a stored cover, "none" for an unset one.
func OrNone(c string) string {
	if c == "" {
		return "none"
	}
	return c
}
