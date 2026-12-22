package play

import (
	"strings"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// #1137: Vicious Mockery affects a creature only if it can hear the caster (SRD 5.1, Vicious Mockery). A deafened
// creature, and one inside a Silence, is spared: no save, no damage, no rider, and the master reads that the target
// cannot hear. These tests need the database (MEURPG_TEST_DATABASE_URL). The fixture is the cave of the Silence tests:
// Toren the cleric (Silence) at (5,7), Pensantus the bard at (12,7) and the goblin at (20,7), 40 ft from the bard.

const viciousMockery = "spell:vicious-mockery"

// mockeryCave is the silence cave with Pensantus a bard of level 5 (Charisma 16) who knows Vicious Mockery.
func mockeryCave(t *testing.T) *cave {
	defer costBuild(t)()

	t.Helper()
	return newCaveFrom(t, func(a *armed) {
		a.toren = a.caio.caster(t, a.campaignID, "Toren", "class:cleric", "race:human", 7, abilities(14, 12, 14, 16, 10),
			[]string{maceKey}, []string{sacredFlame}, nil, []string{silenceKey, blessKey})
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:bard", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 10, Wisdom: 10, Charisma: 16}, nil,
			[]string{viciousMockery}, []string{"spell:healing-word", "spell:thunderwave"}, nil)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:halfling", 2,
			&rulesv1.AbilityScores{Strength: 8, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil, []string{cureWounds})
	})
}

// hearingCase is how the goblin's hearing is set before the bard speaks.
type hearingCase struct {
	name string
	// start starts the combat of zoneFight (castSilence does it itself) and sets the goblin's hearing.
	start func(t *testing.T, c *cave)
}

// theGoblinCannotHear are the two ways of the issue: a deafened condition and a Silence over the goblin (the bard stands outside it).
var theGoblinCannotHear = []hearingCase{
	{"deafened", func(t *testing.T, c *cave) {
		t.Helper()
		c.setConditions(t, c.zoneFight(t), "Goblin", conditionDeafened)
	}},
	{"inside a Silence", func(t *testing.T, c *cave) {
		t.Helper()
		c.castSilence(t, 20, 7)
	}},
}

// mockeryFight starts the combat as start says (zoneFight when nil) and brings the bard's turn.
func mockeryFight(t *testing.T, start func(t *testing.T, c *cave)) (*cave, *playv1.Encounter) {
	t.Helper()
	c := mockeryCave(t)
	if start == nil {
		c.zoneFight(t)
	} else {
		start(t, c)
	}
	e := c.passTo(t, c.get(t, c.master), "Pensantus")
	return c, e
}

// wantSparedForThePlayer checks what the bard's player reads of a goblin that cannot hear: no save, no damage, no effect
// and no reason.
func wantSparedForThePlayer(t *testing.T, got *playv1.SpellTargetResult) {
	t.Helper()
	if got.GetSave() != nil || got.GetPendingDamageId() != "" {
		t.Errorf("the cast rolled a save or opened a damage on a goblin that cannot hear: %v", got)
	}
	if got.GetLastingEffect() != playv1.LastingEffectOutcome_LASTING_EFFECT_OUTCOME_NO_EFFECT || got.GetNoEffectReasonMaster() != "" {
		t.Errorf("the player reads %v, want no effect and no reason", got)
	}
}

// wantSparedForTheMaster checks what the master reads: no save, no damage and a reason that says the target cannot hear.
func wantSparedForTheMaster(t *testing.T, got *playv1.SpellTargetResult) {
	t.Helper()
	if got.GetSave() != nil || got.GetPendingDamageId() != "" || !strings.Contains(got.GetNoEffectReasonMaster(), "ouv") {
		t.Errorf("the master reads %v, want no save, no damage and a reason that says the target cannot hear", got)
	}
}

// Vicious Mockery at a goblin that cannot hear: the player of the bard reads that it had no effect (no reason), no save is
// rolled and no damage opened; the master, casting it again after an undo, reads that the target cannot hear. On main the
// goblin rolls the save.
func TestIssue1137_ViciousMockeryAtATargetThatCannotHear(t *testing.T) {
	t.Parallel()
	for _, tc := range theGoblinCannotHear {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, e := mockeryFight(t, tc.start)
			wantSparedForThePlayer(t, c.targetOf(t, e, c.mustCast(t, c.ana, e, "Pensantus", viciousMockery, nil, c.at(t, "Goblin"), noCastRoll), "Goblin"))
			if err := c.undo(t, c.master, e, c.log(t, c.master, e).GetUndoableEventId()); err != nil {
				t.Fatalf("UndoLastAction() error = %v", err)
			}
			wantSparedForTheMaster(t, c.targetOf(t, e, c.mustCast(t, c.master, e, "Pensantus", viciousMockery, nil, c.at(t, "Goblin"), noCastRoll), "Goblin"))
		})
	}
}

// Contrast: a goblin that is not deafened and stands outside the sphere rolls the Wisdom save as today (the master reads it).
func TestIssue1137_ViciousMockeryAtATargetThatHearsRollsTheSave(t *testing.T) {
	t.Parallel()
	c, e := mockeryFight(t, nil)
	got := c.targetOf(t, e, c.mustCast(t, c.master, e, "Pensantus", viciousMockery, nil, c.at(t, "Goblin"), noCastRoll), "Goblin")
	if got.GetSave() == nil || got.GetNoEffectReasonMaster() != "" {
		t.Errorf("Vicious Mockery at a goblin that hears = %v, want the save rolled and no no-effect reason", got)
	}
}
