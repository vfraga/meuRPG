package play

import "testing"

// #1260: a Multiattack's count is the attacks its text gives, and the most a die gives. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

// wantAttacksThenAWarning makes the creature attack Toren n times with no warning, and the next one is warned.
func wantAttacksThenAWarning(t *testing.T, creature, name string, n int) {
	t.Helper()
	a, e := multiattackFight(t, creature, name)
	for range n {
		a.mustAttack(t, a.master, e, name, sword, "Toren", d20(1))
	}
	a.statesEconomy(t, e, name, ruleAttacksUsed, a.economyAttack(t, e, name, sword, "Toren", false))
}

// The violet fungus: "makes 1d4 Rotting Touch attacks", four at most.
func TestIssue1260_AVioletFungusMakesFourTouchesAndTheFifthIsWarned(t *testing.T) {
	t.Parallel()
	wantAttacksThenAWarning(t, "monster:violet-fungus", "Fungo", 4)
}

// "The chuul makes two pincer attacks": the tentacles are a step, no third attack.
func TestIssue1260_AChuulsThirdPincerIsWarned(t *testing.T) {
	t.Parallel()
	wantAttacksThenAWarning(t, chuulKey, "Chuul", 2)
}
