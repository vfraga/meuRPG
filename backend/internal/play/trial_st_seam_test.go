package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The seams of the spelltarget trial (#1485, Find Traps): the reads a test needs that main's API cannot make,
// because the answer of the cast is a field the fix adds. The fix fills the body of each seam with that read and
// nothing more; each body starts with t.Helper(). The tests do not know the name or the shape of the field.

// seamCombatSense is what the player of the caster reads of a Find Traps cast made in a combat (the
// CastSpell response's cast), as the caster's own player gets it.
//
// answered says the cast carries an answer to the caster at all: a cast the app can answer (the caster stands on a
// square of a map with a grid) always does, even when no trap is sensed, and a cast it cannot (a combat without a
// map, a caster with no square) carries none and is the master's to narrate. sensed says that at least one trap was
// sensed: the answer is "presence" and not "none". names are the names of the danger of the sensed traps, as the
// answer writes them (each damage type and each condition once, in the order of the SRD's own lists, damage types
// first), with no count, no trap name, no square and no id. Nothing else of the traps is in the answer.
func seamCombatSense(t *testing.T, cast *playv1.SpellCast) (answered, sensed bool, names []string) {
	t.Helper()
	t.Fatalf("seam: the fix must add, to the cast the caster's player reads from CastSpell, the answer of Find Traps (whether it carries an answer, whether a trap is sensed, the names of the danger); read it here")
	return
}

// seamOutsideSense is seamCombatSense for a Find Traps cast made outside a combat: what the player of the caster
// reads of the OutsideCast that CastSpellOutsideCombat answers.
func seamOutsideSense(t *testing.T, cast *playv1.OutsideCast) (answered, sensed bool, names []string) {
	t.Helper()
	t.Fatalf("seam: the fix must add, to the OutsideCast the caster's player reads from CastSpellOutsideCombat, the answer of Find Traps (whether it carries an answer, whether a trap is sensed, the names of the danger); read it here")
	return
}

// seamMasterSense is what the master reads of a Find Traps cast made in a combat (the CastSpell response's cast, when
// the master casts for the caster): how many traps the cast sensed and the names the master gave them on the map,
// in any order. Both read what the cast sensed, and a trap that is not sensed is in neither.
func seamMasterSense(t *testing.T, cast *playv1.SpellCast) (count int, names []string) {
	t.Helper()
	t.Fatalf("seam: the fix must add, to the cast the master reads from CastSpell, the number of traps Find Traps sensed and their names on the map; read it here")
	return
}
