package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// When the floor decides the armor class, the cover is inside it: the master reads the degree and
// no number of it beside the armor class ("CA 16", never "CA 16: 14 + 2").

// lastLine is the newest line of the kind in the master's log.
func (a *armed) lastLine(t *testing.T, kind playv1.CombatLogKind) *playv1.CombatLogEntry {
	t.Helper()
	var found *playv1.CombatLogEntry
	for _, r := range a.log(t, a.master, a.get(t, a.master)).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() == kind && en.GetSeq() > found.GetSeq() {
				found = en
			}
		}
	}
	if found == nil {
		t.Fatalf("no line of %v in the master's log", kind)
	}
	return found
}

func wantFlooredCover(t *testing.T, what string, ac, bonus int32, cover playv1.CoverDegree) {
	t.Helper()
	if ac != barkFloor || bonus != 0 || cover != playv1.CoverDegree_COVER_DEGREE_HALF {
		t.Errorf("%s: armor class %d, cover bonus %d, %v; want %d, 0 and half cover", what, ac, bonus, cover, barkFloor)
	}
}

func TestTheFloorTakesTheCoverBonusOffTheAttackLine(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	e := a.barkFight(t, "Toren")
	a.halfCover(t, e, "Toren")
	roll := a.goblinSwings(t, e, "Toren", 11)
	wantFlooredCover(t, "the attack's answer", roll.GetTargetArmorClass(), 0, roll.GetCover())
	en := a.lastLine(t, playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK)
	wantFlooredCover(t, "the log", en.GetTargetArmorClass(), en.GetCoverBonus(), en.GetCover())
}

func TestTheFloorTakesTheCoverBonusOffTheSpellAttackLine(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	e := a.barkFight(t, "Toren")
	a.halfCover(t, e, "Toren")
	a.put(t, "Capitão Goblin", 12, 2) // no hostile beside the caster of the arrow
	e = a.passTo(t, e, "Pensantus")
	a.mustCast(t, a.ana, e, "Pensantus", acidArrow, slotOfLevel(2), a.at(t, "Toren"), d20Face(8))
	got := a.lastLine(t, playv1.CombatLogKind_COMBAT_LOG_KIND_SPELL_CAST).GetSpell().GetTargets()[0]
	wantFlooredCover(t, "the log", got.GetTargetArmorClass(), got.GetCoverBonus(), got.GetCover())
}
