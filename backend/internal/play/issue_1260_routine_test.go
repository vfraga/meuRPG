package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// #1260: what a turn did fits one routine of the creature's Multiattack. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

const (
	chimeraBreath = "monster:chimera#fire-breath"
	horns         = "basic:1"
	claws         = "basic:2"
)

// breathe is the master's Fire Breath of the chimera on Brisa, which goes with no warning.
func breathe(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Quimera", chimeraBreath, []string{"Brisa"})
}

func chimeraAttacks(t *testing.T, a *armed, e *playv1.Encounter, keys ...string) {
	t.Helper()
	for _, key := range keys {
		a.mustAttack(t, a.master, e, "Quimera", key, "Toren", d20(1))
	}
}

func TestIssue1260_AChimerasBreathTakesThePlaceOfOneAttack(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:chimera", "Quimera")
	breathe(t, a, e)
	if got := a.attacksLeft(t, e, "Quimera"); got != 2 {
		t.Errorf("attacks left after the breath = %d, want 2", got)
	}
	chimeraAttacks(t, a, e, horns, claws)
	a.statesEconomy(t, e, "Quimera", ruleAttacksUsed, a.economyAttack(t, e, "Quimera", sword, "Toren", false))
}

func TestIssue1260_AChimerasBreathBetweenItsAttacksGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:chimera", "Quimera")
	chimeraAttacks(t, a, e, sword)
	breathe(t, a, e)
	chimeraAttacks(t, a, e, claws)
}

func TestIssue1260_AChimerasBreathAfterItsThreeAttacksIsWarned(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:chimera", "Quimera")
	chimeraAttacks(t, a, e, sword, horns, claws)
	a.statesEconomy(t, e, "Quimera", ruleActionUsed, a.creatureCall(t, e, "Quimera", chimeraBreath, "Brisa"))
}

func TestIssue1260_ABreathWithNoMultiattackStepAfterTheBiteIsWarned(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, houndKey, "Cão")
	a.mustAttack(t, a.master, e, "Cão", sword, "Toren", d20(1))
	a.statesEconomy(t, e, "Cão", ruleActionUsed, a.creatureCall(t, e, "Cão", fireBreath, "Brisa"))
}

func TestIssue1260_ATurnGivenBackInTheSameRoundHasItsStepAgain(t *testing.T) {
	t.Parallel()
	a, e := mummyAfterItsRoutine(t)
	a.passTo(t, e, "Toren")
	a.orphan(t)
	if _, err := a.endTurn(t, a.master, e, true); err != nil {
		t.Fatalf("EndTurn() of the orphaned turn: %v", err)
	}
	if got := a.get(t, a.master); got.GetCurrentCombatantId() != a.id(t, "Guardião") || got.GetRound() != 1 {
		t.Fatalf("after the restart: round %d, on turn %s; want the mummy again in round 1", got.GetRound(), got.GetCurrentCombatantId())
	}
	a.mustAttack(t, a.master, e, "Guardião", sword, "Toren", d20(1))
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Guardião", mummyGlare, []string{"Toren"})
}

func TestIssue1260_AnUndoneGlareLeavesNoMarkOfTheRoutine(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:mummy", "Guardião")
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Guardião", mummyGlare, []string{"Toren"})
	(&cave{armed: a}).undoLast(t)
	var mark *string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT action_attack_key FROM combatants WHERE id = $1`, a.id(t, "Guardião")).Scan(&mark); err != nil || mark != nil {
		t.Errorf("after the undo: mark %v, error %v; want none", mark, err)
	}
	a.mustAttack(t, a.master, e, "Guardião", sword, "Toren", d20(1))
	var made int
	if err := a.h.pool.QueryRow(t.Context(), `SELECT attacks_made FROM combatants WHERE id = $1`, a.id(t, "Guardião")).Scan(&made); err != nil || made != 1 {
		t.Errorf("after one attack: attacks made %d, error %v; want 1", made, err)
	}
	a.statesEconomy(t, e, "Guardião", ruleActionUsed, a.economyAttack(t, e, "Guardião", sword, "Toren", false))
}

func TestIssue1260_AMastersListLeavesOutASpellWithNoSlot(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.wizardFight(t, true, nil)
	a.execSQL(t, `UPDATE combatants SET slots_used = '{"2": 9, "3": 9, "4": 9, "5": 9}' WHERE id = $1`, a.id(t, npcMage))
	a.mustCast(t, a.master, e, npcMage, magicMissileSpell, slotOfLevel(1), []*playv1.SpellTarget{darts(a, t, "Toren", 3)}, noCastRoll)
	if got := spellTargetOf(a.mustOptions(t, a.master, e, npcMage), holdPerson, a.id(t, "Toren")); got != nil {
		t.Errorf("the master's targets of Hold Person with no slot of the 2nd level or above = %v, want none", got)
	}
}

func TestIssue1260_TheMastersListForAPlayersCharacterLeavesThePlayersListAsItWas(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.passTo(t, a.castersFight(t, 1), "Brisa")
	a.h.roller.queue(20, 5)
	a.mustCast(t, a.bia, e, "Brisa", sacredFlame, nil, a.at(t, "Goblin"), noCastRoll)
	if spellTargetOf(a.mustOptions(t, a.master, e, "Brisa"), cureWounds, a.id(t, "Toren")) == nil {
		t.Error("the master's targets of Cure Wounds with the action spent have no Toren, want them listed")
	}
	if spellTargetOf(a.mustOptions(t, a.master, e, "Brisa"), sacredFlame, a.id(t, "Goblin")) == nil {
		t.Error("the master's targets of Sacred Flame, a cantrip with a save, with the action spent have no Goblin, want it listed")
	}
	if got := spellTargetOf(a.mustOptions(t, a.bia, e, "Brisa"), cureWounds, a.id(t, "Toren")); got != nil {
		t.Errorf("the player's targets of Cure Wounds after the master's read = %v, want none", got)
	}
}
