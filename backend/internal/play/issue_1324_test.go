package play

import (
	"strings"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// #1324: Command has no effect on an undead creature (SRD 5.1, Command). Cast at one, the spell rolls no save and
// opens no damage, the slot is spent, a player reads only that nothing happened and the master reads why (the undead,
// and not a construct: Command still works on a construct). The spell's other limits (language, a harmful order) stay
// with the master. These tests need the database (MEURPG_TEST_DATABASE_URL).

const commandSpell = "spell:command"

// commandTable is a cleric of level 11 (Brisa, Wisdom 16, Command prepared) with a Zumbi (undead), an Armadura animada
// (a construct) and a Goblin next to her. Brisa has the turn.
func commandTable(t *testing.T) (*armed, *playv1.Encounter) {
	defer costBuild(t)()

	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt})
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 11,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey},
			nil, nil, []string{commandSpell})
	})
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{3},
		players: map[string]int32{"Brisa": 18, "Pensantus": 16, "Toren": 14}, reveal: []string{"Goblin"}, setup: true,
		at: map[string][2]int32{"Brisa": {3, 3}, "Pensantus": {3, 6}, "Toren": {2, 3}, "Goblin": {5, 3}},
	})
	for name, key := range map[string]string{"Zumbi": "monster:zombie", "Armadura": "monster:animated-armor"} {
		a.h.roller.queue(10)
		e = a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
			r.CreatureKey, r.Count, r.Name, r.Hidden = key, 1, name, new(false)
		}).GetEncounter()
	}
	for name, sq := range map[string][2]int32{"Zumbi": {4, 3}, "Armadura": {3, 4}} {
		a.put(t, name, sq[0], sq[1])
	}
	e = a.begin(t, e)
	out := a.passTo(t, e, "Brisa")
	return a, out
}

// A cleric casts Command at a zombie: the slot is spent, no save is rolled and no damage opened, and the player of the
// caster reads that it had no effect with no reason; the master, casting it again after an undo, reads the reason (the
// undead alone). On main the zombie rolls its Wisdom save.
func TestIssue1324_CommandAtAnUndeadHasNoEffect(t *testing.T) {
	t.Parallel()
	a, e := commandTable(t)
	res := a.mustCast(t, a.bia, e, "Brisa", commandSpell, slotOfLevel(1), a.at(t, "Zumbi"), noCastRoll)
	got := a.targetOf(t, e, res, "Zumbi")
	if got.GetLastingEffect() != playv1.LastingEffectOutcome_LASTING_EFFECT_OUTCOME_NO_EFFECT || got.GetNoEffectReasonMaster() != "" {
		t.Errorf("the player reads %v, want no effect and no reason", got)
	}
	if got.GetSave() != nil || got.GetPendingDamageId() != "" {
		t.Errorf("the cast rolled a save or opened a damage on the zombie: %v", got)
	}
	if used := usedSlots(a.vitals(t, a.bri), 1); used != 1 {
		t.Errorf("1st-level slots used = %d, want 1", used)
	}
	if err := a.undo(t, a.master, e, a.log(t, a.master, e).GetUndoableEventId()); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}
	master := a.targetOf(t, e, a.mustCast(t, a.master, e, "Brisa", commandSpell, slotOfLevel(1), a.at(t, "Zumbi"), noCastRoll), "Zumbi")
	why := master.GetNoEffectReasonMaster()
	if master.GetSave() != nil || !strings.Contains(why, "mortos-vivos") || strings.Contains(why, "construtos") {
		t.Errorf("the master reads save %v and reason %q, want no save and a reason that names the undead alone", master.GetSave(), why)
	}
}

// Contrast: Command works on a construct and on a goblin: the Wisdom save is rolled, as today (the master reads it).
func TestIssue1324_CommandAtAConstructOrAGoblinRollsTheSave(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"Armadura", "Goblin"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			a, e := commandTable(t)
			got := a.targetOf(t, e, a.mustCast(t, a.master, e, "Brisa", commandSpell, slotOfLevel(1), a.at(t, target), noCastRoll), target)
			if got.GetSave() == nil || got.GetNoEffectReasonMaster() != "" {
				t.Errorf("Command at %s = %v, want the save rolled and no no-effect reason", target, got)
			}
		})
	}
}

// Command at a higher slot takes a second target: cast at a zombie and a goblin together, the zombie is spared (no save,
// no damage) and the goblin rolls its Wisdom save.
func TestIssue1324_CommandAtAnUndeadAndAGoblinTogether(t *testing.T) {
	t.Parallel()
	a, e := commandTable(t)
	res := a.mustCast(t, a.master, e, "Brisa", commandSpell, slotOfLevel(2), a.at(t, "Zumbi", "Goblin"), noCastRoll)
	zombie, goblin := a.targetOf(t, e, res, "Zumbi"), a.targetOf(t, e, res, "Goblin")
	if zombie.GetSave() != nil || zombie.GetLastingEffect() != playv1.LastingEffectOutcome_LASTING_EFFECT_OUTCOME_NO_EFFECT {
		t.Errorf("the zombie = %v, want spared: no save and no effect", zombie)
	}
	if goblin.GetSave() == nil || goblin.GetNoEffectReasonMaster() != "" {
		t.Errorf("the goblin = %v, want the save rolled", goblin)
	}
}
