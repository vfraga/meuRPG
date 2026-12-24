package play

import (
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Charm Person and Animal Friendship (SRD 5.1, RN-22): a creature fighting the caster saves with advantage; a failed save
// leaves Charmed for the spell's time; harm from the caster's side ends it. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

const (
	animalFriendshipSpell = "spell:animal-friendship"
	charmedC              = "condition:charmed"
	fightingCasterText    = "Vantagem: o alvo está lutando contra o conjurador ou seus aliados"
)

var (
	banditA   = tableMonster{"Bandido", "monster:bandit"}
	banditB   = tableMonster{"Bandida", "monster:bandit"}
	wolfOne   = tableMonster{"Lobo", "monster:wolf"}
	eagleOne  = tableMonster{"Águia", "monster:giant-eagle"}
	werewolf  = tableMonster{"Lobisomem", "monster:werewolf-human"}
	priestOne = tableMonster{"Sacerdote", "monster:priest"}
)

// The squares of the monsters a charm table adds: each is beside Toren, at (4,3).
var charmSquares = [][2]int32{{5, 3}, {5, 4}, {5, 1}} // the third has room for a Large one

// charmTable is a bard (Pensantus) who knows both charms, a fighter, a cleric, a goblin beside the first monster, its captain
// out of the way and the monsters named (all enemies), on Pensantus's turn.
func charmTable(t *testing.T, monsters ...tableMonster) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		spells := []string{charmPersonSpell, animalFriendshipSpell}
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:bard", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 10, Wisdom: 10, Charisma: 16}, nil, nil, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil,
			[]string{spiritGuardiansKey})
	})
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}, {CharacterId: a.capitao.GetId()}}, npcRolls: []int{3, 2},
		players: map[string]int32{"Pensantus": 18, "Toren": 16, "Brisa": 14}, reveal: []string{"Goblin", "Capitão Goblin"}, setup: true,
		at: squares{"Pensantus": {3, 3}, "Toren": {4, 3}, "Brisa": {3, 2}, "Goblin": {6, 3}, "Capitão Goblin": {14, 0}},
	})
	for i, m := range monsters {
		a.h.roller.queue(10)
		e = a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
			r.CreatureKey, r.Count, r.Name, r.Hidden = m.key, 1, m.name, new(false)
		}).GetEncounter()
		a.put(t, m.name, charmSquares[i][0], charmSquares[i][1])
	}
	e = a.begin(t, e)
	e = a.passTo(t, e, "Pensantus")
	return a, e
}

// castCharm queues the d20 faces of the saves and has u cast the spell for Pensantus at the slot level.
func (a *armed) castCharm(t *testing.T, u *user, e *playv1.Encounter, spell string, level int32, faces []int, labels ...string) *playv1.CastSpellResponse {
	t.Helper()
	a.h.roller.queue(faces...)
	return a.mustCast(t, u, e, "Pensantus", spell, slotOfLevel(level), a.at(t, labels...), noCastRoll)
}

// isCharmed says the combatant holds one Charmed effect of the spell.
func (a *armed) isCharmed(t *testing.T, e *playv1.Encounter, label, spell string) bool {
	t.Helper()
	held := a.effectsOf(t, e, label, spell)
	return len(held) == 1 && slices.Contains(held[0].GetConditionKeys(), charmedC) && hasCondition(a.get(t, a.master), t, label, charmedC)
}

func (a *armed) wantCharmed(t *testing.T, e *playv1.Encounter, when, spell string, labels ...string) {
	t.Helper()
	for _, label := range labels {
		if !a.isCharmed(t, e, label, spell) {
			t.Errorf("%s: %s is not charmed by %s", when, label, spell)
		}
	}
}

func (a *armed) wantNotCharmed(t *testing.T, e *playv1.Encounter, when, spell string, labels ...string) {
	t.Helper()
	for _, label := range labels {
		if len(a.effectsOf(t, e, label, spell)) != 0 || hasCondition(a.get(t, a.master), t, label, charmedC) {
			t.Errorf("%s: %s is charmed, want not", when, label)
		}
	}
}

func (a *armed) side(t *testing.T, e *playv1.Encounter, label string, side playv1.CombatantSide) {
	t.Helper()
	if _, err := a.master.combat.SetCombatantSide(t.Context(), connect.NewRequest(&playv1.SetCombatantSideRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, label), IdempotencyKey: newKey(), Side: side,
	})); err != nil {
		t.Fatalf("SetCombatantSide(%s) error = %v", label, err)
	}
}

// wantFightingSave checks the save of the first target: advantage with the charm's reason and two d20, or one d20 and no reason.
func wantFightingSave(t *testing.T, when string, res *playv1.CastSpellResponse, advantage bool) {
	t.Helper()
	save := res.GetCast().GetTargets()[0].GetSave()
	given := slices.ContainsFunc(save.GetSources(), func(s *playv1.AdvantageSource) bool {
		return s.GetTextPt() == fightingCasterText && s.GetEffect() == playv1.RollMode_ROLL_MODE_ADVANTAGE
	})
	dice := 1
	if advantage {
		dice = 2
	}
	if given != advantage || (save.GetMode() == playv1.RollMode_ROLL_MODE_ADVANTAGE) != advantage || len(save.GetRoll().GetFaces()) != dice {
		t.Errorf("%s: the save = %v, want advantage %v with %d d20", when, save, advantage, dice)
	}
}

// nextCasting passes the turns until Pensantus may cast again.
func (a *armed) nextCasting(t *testing.T, e *playv1.Encounter) *playv1.Encounter {
	t.Helper()
	a.mustEndTurnDiscarding(t, e)
	return a.passTo(t, e, "Pensantus")
}

// Charm Person's text gives the advantage; Animal Friendship's gives none (SRD 5.1).
func TestCharmPersonAloneGivesAdvantageToATargetFightingTheCaster(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA, wolfOne)
	res := a.castCharm(t, a.master, e, charmPersonSpell, 1, []int{1, 1}, "Bandido")
	wantFightingSave(t, "Charm Person", res, true)

	e = a.nextCasting(t, e)
	res = a.castCharm(t, a.master, e, animalFriendshipSpell, 1, []int{1}, "Lobo")
	wantFightingSave(t, "Animal Friendship", res, false)
}

// The master's change of side decides the next cast; a character of the party is never fighting its own side's caster.
func TestACharmsAdvantageFollowsTheSideTheMasterGivesTheTarget(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA)
	a.side(t, e, "Bandido", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	res := a.castCharm(t, a.master, e, charmPersonSpell, 1, []int{20}, "Bandido")
	wantFightingSave(t, "a monster moved to the party", res, false)

	e = a.nextCasting(t, e)
	res = a.castCharm(t, a.master, e, charmPersonSpell, 1, []int{20}, "Toren")
	wantFightingSave(t, "a character of the party", res, false)

	e = a.nextCasting(t, e)
	a.side(t, e, "Bandido", playv1.CombatantSide_COMBATANT_SIDE_ENEMY)
	res = a.castCharm(t, a.master, e, charmPersonSpell, 1, []int{20, 20}, "Bandido")
	wantFightingSave(t, "moved back to the enemies", res, true)
}

func TestADisadvantageCancelsACharmsAdvantage(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA)
	if _, err := a.setExhaustion(t, e, "Bandido", 3, 0, false); err != nil {
		t.Fatalf("SetExhaustion() error = %v", err)
	}
	res := a.castCharm(t, a.master, e, charmPersonSpell, 1, []int{20}, "Bandido")
	save := res.GetCast().GetTargets()[0].GetSave()
	var effects []playv1.RollMode
	for _, s := range save.GetSources() {
		effects = append(effects, s.GetEffect())
	}
	charm := slices.ContainsFunc(save.GetSources(), func(s *playv1.AdvantageSource) bool { return s.GetTextPt() == fightingCasterText })
	if !charm || !slices.Contains(effects, playv1.RollMode_ROLL_MODE_DISADVANTAGE) || save.GetMode() != playv1.RollMode_ROLL_MODE_NORMAL || len(save.GetRoll().GetFaces()) != 1 {
		t.Errorf("the save = %v, want the charm's advantage canceled by the exhaustion, one d20", save)
	}
}

// A failed save leaves Charmed for the spell's own time (1 hour, 24 hours), in rounds; a passed save leaves nothing.
func TestAFailedCharmSaveLeavesCharmedForTheSpellsTime(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, spell     string
		failed, resists tableMonster
		faces           []int
		rounds          int32
	}{
		{"Charm Person", charmPersonSpell, banditA, banditB, []int{1, 1, 20, 20}, 600},
		{"Animal Friendship", animalFriendshipSpell, wolfOne, tableMonster{"Loba", "monster:wolf"}, []int{1, 20}, 14400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e := charmTable(t, tc.failed, tc.resists)
			a.castCharm(t, a.master, e, tc.spell, 2, tc.faces, tc.failed.name, tc.resists.name)
			a.wantCharmed(t, e, "a failed save", tc.spell, tc.failed.name)
			a.wantNotCharmed(t, e, "a passed save", tc.spell, tc.resists.name)
			for _, f := range a.effectsOf(t, e, tc.failed.name, tc.spell) {
				if f.GetRoundsLeft() != tc.rounds {
					t.Errorf("the effect = %v, want %d rounds left", f, tc.rounds)
				}
			}
		})
	}
}

// The time left goes with the character out of the fight: Charm Person's hour of game time ends it.
func TestAfterTheFightAnHourOfGameTimeEndsCharmPersonOnACharacter(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA)
	a.castCharm(t, a.ana, e, charmPersonSpell, 1, []int{1}, "Toren")
	a.wantCharmed(t, e, "after the cast", charmPersonSpell, "Toren")
	a.endCombat(t, e)
	a.advanceGameTime(t, 59*60)
	if got := a.seenBy(t, a.caio, a.bia, a.toren.GetId()); got != "1/1/0" {
		t.Errorf("after 59 minutes the effects read as %s, want 1/1/0", got)
	}
	a.advanceGameTime(t, 60)
	if got := a.seenBy(t, a.caio, a.bia, a.toren.GetId()); got != "0/0/0" {
		t.Errorf("after 1 hour the effects read as %s, want 0/0/0", got)
	}
}

// Each charm takes one more creature for each slot level above 1st (SRD 5.1); the caster's player is held to the count.
func TestACharmTakesOneMoreCreatureForEachSlotLevel(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, spell   string
		first, second tableMonster
	}{
		{"Charm Person", charmPersonSpell, banditA, banditB},
		{"Animal Friendship", animalFriendshipSpell, wolfOne, tableMonster{"Loba", "monster:wolf"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e := charmTable(t, tc.first, tc.second)
			both := a.at(t, tc.first.name, tc.second.name)
			if _, err := a.cast(t, a.ana, e, "Pensantus", tc.spell, slotOfLevel(1), both, noCastRoll); err == nil {
				t.Fatal("two targets at slot level 1 were accepted, want a refusal")
			}
			a.h.roller.queue(1, 1, 1, 1)
			if _, err := a.cast(t, a.ana, e, "Pensantus", tc.spell, slotOfLevel(2), both, noCastRoll); err != nil {
				t.Fatalf("two targets at slot level 2: error = %v", err)
			}
			a.wantCharmed(t, e, "slot level 2", tc.spell, tc.first.name, tc.second.name)
		})
	}
}

// blankBonus takes the creature's own bonus out of a save, which differs between creatures in any save.
func blankBonus(save *playv1.SaveResult) {
	if roll := save.GetRoll(); roll != nil {
		roll.Modifier, roll.Total = 0, 0
	}
}

// unmarked is a target's result with what names the creature taken out, so two results compare.
func unmarked(r *playv1.SpellTargetResult) *playv1.SpellTargetResult {
	out := proto.CloneOf(r)
	out.CombatantId = ""
	blankBonus(out.GetSave())
	return out
}

func unnamed(r *playv1.CombatLogSpellTarget) *playv1.CombatLogSpellTarget {
	out := proto.CloneOf(r)
	out.TargetId, out.TargetLabel = "", ""
	blankBonus(out.GetSave())
	return out
}

// playerSpellTargets are the targets of the spell's line in the caster's player's log.
func (a *armed) playerSpellTargets(t *testing.T, e *playv1.Encounter, spell string) []*playv1.CombatLogSpellTarget {
	t.Helper()
	var out []*playv1.CombatLogSpellTarget
	for _, r := range a.log(t, a.ana, e).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_SPELL_CAST && en.GetKey() == spell {
				out = en.GetSpell().GetTargets()
			}
		}
	}
	return out
}

// wantReadAlike checks two targets passed over, in the player's answer and in the player's log: "no effect" with no reason, the
// same for both.
func wantReadAlike(t *testing.T, first, second *playv1.SpellTargetResult, firstLine, secondLine *playv1.CombatLogSpellTarget) {
	t.Helper()
	for _, r := range []*playv1.SpellTargetResult{first, second} {
		if r.GetLastingEffect() != playv1.LastingEffectOutcome_LASTING_EFFECT_OUTCOME_NO_EFFECT || r.GetNoEffectReasonMaster() != "" {
			t.Errorf("the player reads %v, want no effect and no reason", r)
		}
	}
	if !proto.Equal(unmarked(first), unmarked(second)) {
		t.Errorf("the two passed over read differently: %v and %v", first, second)
	}
	if !proto.Equal(unnamed(firstLine), unnamed(secondLine)) {
		t.Errorf("the player's log reads them differently: %v and %v", firstLine, secondLine)
	}
}

// wantNoReasonLeaks checks the caster's player's answer and log for the words of a reason.
func (a *armed) wantNoReasonLeaks(t *testing.T, e *playv1.Encounter, answer string) {
	t.Helper()
	text := answer + asJSON(t, a.log(t, a.ana, e))
	for _, leak := range []string{"Inteligência", "humanoide"} {
		if strings.Contains(text, leak) {
			t.Errorf("the player reads %q in %s", leak, text)
		}
	}
}

// Animal Friendship holds beasts with an Intelligence below 4: a humanoid and a clever beast are passed over, the slot is spent
// and only the master reads why.
func TestAnimalFriendshipPassesOverTheWrongCreatureAndOnlyTheMasterReadsWhy(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, wolfOne, banditA, eagleOne)
	a.h.roller.queue(1, 1, 1, 1, 1, 1)
	res := a.mustCast(t, a.master, e, "Pensantus", animalFriendshipSpell, slotOfLevel(3), a.at(t, "Lobo", "Bandido", "Águia"), noCastRoll)
	a.wantCharmed(t, e, "a wolf", animalFriendshipSpell, "Lobo")
	a.wantNotCharmed(t, e, "a humanoid and a clever beast", animalFriendshipSpell, "Bandido", "Águia")
	got := res.GetCast().GetTargets()
	wrongType, clever := got[1].GetNoEffectReasonMaster(), got[2].GetNoEffectReasonMaster()
	if wrongType == "" || wrongType == clever || !strings.Contains(clever, "Inteligência") {
		t.Errorf("the master reads %q and %q, want the type and the Intelligence", wrongType, clever)
	}
	if used := usedSlots(a.vitals(t, a.pens), 3); used != 1 {
		t.Errorf("slots of level 3 used = %d, want 1", used)
	}
}

// The caster's player casts it once on each.
func TestAPlayerReadsNoReasonForACreatureAnimalFriendshipPassesOver(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA, eagleOne)
	var answers []*playv1.SpellTargetResult
	var lines []*playv1.CombatLogSpellTarget
	for _, label := range []string{"Bandido", "Águia"} {
		res := a.castCharm(t, a.ana, e, animalFriendshipSpell, 1, []int{1}, label)
		answers = append(answers, res.GetCast().GetTargets()[0])
		lines = append(lines, a.playerSpellTargets(t, e, animalFriendshipSpell)[0])
		e = a.nextCasting(t, e)
	}
	wantReadAlike(t, answers[0], answers[1], lines[0], lines[1])
	a.wantNoReasonLeaks(t, e, asJSON(t, answers[0])+asJSON(t, answers[1]))
}

func TestCharmPersonPassesOverABeastAndOnlyTheMasterReadsWhy(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA, wolfOne)
	res := a.castCharm(t, a.master, e, charmPersonSpell, 2, []int{1, 1, 1, 1}, "Bandido", "Lobo")
	a.wantCharmed(t, e, "a humanoid", charmPersonSpell, "Bandido")
	a.wantNotCharmed(t, e, "a beast", charmPersonSpell, "Lobo")
	beast := res.GetCast().GetTargets()[1]
	if beast.GetLastingEffect() != playv1.LastingEffectOutcome_LASTING_EFFECT_OUTCOME_NO_EFFECT || beast.GetNoEffectReasonMaster() != whyNotHumanoid {
		t.Errorf("the master reads %v, want no effect because it is no humanoid", beast)
	}
	line := a.castLine(t, e, charmPersonSpell)
	if line == nil || len(line.GetSpell().GetTargets()) != 2 {
		t.Fatalf("the cast's line = %v, want two targets", line)
	}
	if used := usedSlots(a.vitals(t, a.pens), 2); used != 1 {
		t.Errorf("slots of level 2 used = %d, want 1", used)
	}
}

// The undo of a cast with one charmed and one unaffected creature puts everything back.
func TestTheUndoOfACharmTakesItBack(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA, wolfOne)
	w := newUndoWatch(t, a)
	w.run(t, "a Charm Person that holds one creature and passes over another", nil, func() {
		a.castCharm(t, a.ana, e, charmPersonSpell, 2, []int{1, 1, 1, 1}, "Bandido", "Lobo")
		a.wantCharmed(t, e, "after the cast", charmPersonSpell, "Bandido")
	})
	a.wantNotCharmed(t, e, "after the undo", charmPersonSpell, "Bandido", "Lobo")
}
