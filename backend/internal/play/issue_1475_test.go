package play

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// #1475: without a map a spell's range is the table's word, so a player's cast carries a mark "beyond reach" for a
// target the table says is too far, and the server refuses it as it does on a map. SRD 5.1, Spellcasting, Range: the
// target of a spell must be within its range, and a touch spell needs the caster to touch the target. A spell with an
// attack roll is #1165's, and the master is never refused. These tests need the database (MEURPG_TEST_DATABASE_URL).

// marked is the targets of a combat cast with the first of them marked as beyond the spell's reach.
func (a *armed) marked(t *testing.T, label string) []*playv1.SpellTarget {
	t.Helper()
	targets := a.at(t, label)
	seamMarkBeyondReach(t, targets[0])
	return targets
}

// wantOutOfReachNothingSpent fails unless a cast was refused for its reach and spent no slot of the level.
func (a *armed) wantOutOfReachNothingSpent(t *testing.T, err error, caster *charactersv1.Character, level int32) {
	t.Helper()
	wantEncounterBlocked(t, err, blockedOutOfReach)
	if used := usedSlots(a.vitals(t, caster), level); used != 0 {
		t.Errorf("slots of level %d used = %d after the refusal, want 0", level, used)
	}
}

// Without a map, Hold Person (60 ft) at a target marked beyond reach is refused and the slot stays.
func TestIssue1475_AMarkedTargetIsRefusedWithoutAMap(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.theatreCasters(t, 2)
	_, err := a.cast(t, a.ana, e, "Pensantus", holdPerson, slotOfLevel(2), a.marked(t, "Goblin 1"), noCastRoll)
	a.wantOutOfReachNothingSpent(t, err, a.pens, 2)
}

// The same cast with the target unmarked is accepted.
func TestIssue1475_AnUnmarkedTargetIsAcceptedWithoutAMap(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.theatreCasters(t, 2)
	a.mustCast(t, a.ana, e, "Pensantus", holdPerson, slotOfLevel(2), a.at(t, "Goblin 1"), noCastRoll)
	if used := usedSlots(a.vitals(t, a.pens), 2); used != 1 {
		t.Errorf("slots of level 2 used = %d, want 1", used)
	}
}

// Cure Wounds (touch) at an ally marked "more than 5 ft away" is refused.
func TestIssue1475_ATouchSpellAtAMarkedTargetIsRefused(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.theatreCasters(t, 2)
	a.passTo(t, e, "Brisa")
	a.correct(t, a.toren, hpIs(5))
	_, err := a.cast(t, a.bia, e, "Brisa", cureWounds, slotOfLevel(1), a.marked(t, "Toren"), noCastRoll)
	a.wantOutOfReachNothingSpent(t, err, a.bri, 1)
}

// The master casts for the caster at a marked target without a map: not refused.
func TestIssue1475_TheMastersCastIsNotRefusedByTheMark(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.theatreCasters(t, 2)
	a.mustCast(t, a.master, e, "Pensantus", holdPerson, slotOfLevel(2), a.marked(t, "Goblin 1"), noCastRoll)
}

// A spell with an attack roll is #1165's: the mark does not refuse Guiding Bolt.
func TestIssue1475_ASpellAttackIsNotRefusedByTheMark(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.theatreCasters(t, 2)
	a.passTo(t, e, "Brisa")
	_, err := a.cast(t, a.bia, e, "Brisa", guidingBolt, slotOfLevel(1), a.marked(t, "Goblin 1"), d20Face(15))
	if err != nil {
		t.Errorf("Guiding Bolt at a marked target error = %v, want it left to #1165", err)
	}
}

// outsideParty is a wizard (Pensantus, Hold Person prepared) and a fighter, with no token on the map.
func outsideParty(t *testing.T) *armed {
	defer costBuild(t)()

	t.Helper()
	return newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.castingHero(t, a.campaignID, "Pensantus", classLevel("class:wizard", 5, ""),
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, []string{fireBolt},
			[]string{holdPerson}, []string{holdPerson}, "")
	})
}

// markToren is the edit of an outside cast that marks Toren as beyond the spell's reach.
func (a *armed) markToren(t *testing.T) func(*playv1.CastSpellOutsideCombatRequest) {
	t.Helper()
	return func(r *playv1.CastSpellOutsideCombatRequest) { seamMarkOutsideBeyondReach(t, r, a.toren.GetId()) }
}

// Outside a combat, with no token, a player's Hold Person at a marked target is refused and nothing is spent.
func TestIssue1475_OutsideACombatAMarkedTargetIsRefused(t *testing.T) {
	t.Parallel()
	a := outsideParty(t)
	_, err := a.castOut(t, a.ana, a.pens, holdPerson, slotOfLevel(2), false, []*charactersv1.Character{a.toren}, a.markToren(t))
	wantCastingBlocked(t, "Hold Person at a marked target", err, playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_TARGET_OUT_OF_REACH)
	if used := usedSlots(a.vitals(t, a.pens), 2); used != 0 {
		t.Errorf("slots of level 2 used = %d after the refusal, want 0", used)
	}
}

// Outside a combat the same cast with the target unmarked is accepted, and so is the master's with the mark.
func TestIssue1475_OutsideACombatTheUnmarkedAndTheMastersCastsAreAccepted(t *testing.T) {
	t.Parallel()
	a := outsideParty(t)
	a.mustCastOut(t, a.ana, a.pens, holdPerson, slotOfLevel(2), false, []*charactersv1.Character{a.toren})
	a.mustCastOut(t, a.master, a.pens, holdPerson, slotOfLevel(2), false, []*charactersv1.Character{a.toren}, a.markToren(t))
}
