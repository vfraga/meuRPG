package play

import (
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Fear, Hypnotic Pattern, Blindness/Deafness and Slow (SRD 5.1, RN-22): a failed save leaves the spell's effect, a passed
// one nothing; each ends by its own ways. These tests need the database (MEURPG_TEST_DATABASE_URL).

const (
	blindnessSpell = "spell:blindness-deafness"
	fearSpell      = "spell:fear"
	hypnoticSpell  = "spell:hypnotic-pattern"
	enfeebleSpell  = "spell:ray-of-enfeeblement"
	passTraceSpell = "spell:pass-without-trace"

	frightenedC = "condition:frightened"
	incapC      = "condition:incapacitated"
)

var armorOne = tableMonster{"Armadura", "monster:animated-armor"}

// setConditionKey sets the request's condition_key, the pick of a spell that asks for one.
func setConditionKey(t *testing.T, m proto.Message, key string) {
	t.Helper()
	field := m.ProtoReflect().Descriptor().Fields().ByName("condition_key")
	if field == nil {
		t.Fatal("the request has no condition_key")
	}
	m.ProtoReflect().Set(field, protoreflect.ValueOfString(key))
}

// pickCondition is the roll option of a cast that picks the condition; "" picks none.
func pickCondition(t *testing.T, key string) func(*playv1.CastSpellRequest) {
	t.Helper()
	return func(r *playv1.CastSpellRequest) {
		if key != "" {
			setConditionKey(t, r, key)
		}
	}
}

// newHoldParty is a wizard (Pensantus) with the spells of these tests, a fighter and a druid with Pass without Trace.
func newHoldParty(t *testing.T) *armed {
	t.Helper()
	return newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		spells := []string{blindnessSpell, fearSpell, hypnoticSpell, slowSpell, enfeebleSpell, holdPerson, charmPersonSpell, burningHands}
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:human", 9,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:druid", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, nil, nil, nil,
			[]string{passTraceSpell, cureWounds})
	})
}

// holdTable is a fight of the hold party, a goblin, its captain and the monsters named (all enemies), on Pensantus's turn.
func holdTable(t *testing.T, monsters ...tableMonster) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newHoldParty(t)
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}, {CharacterId: a.capitao.GetId()}}, npcRolls: []int{3, 2},
		players: map[string]int32{"Pensantus": 18, "Toren": 16, "Brisa": 14}, reveal: []string{"Goblin", "Capitão Goblin"}, setup: true,
		at: squares{"Pensantus": {3, 3}, "Toren": {4, 3}, "Brisa": {3, 2}, "Goblin": {6, 3}, "Capitão Goblin": {14, 0}},
	})
	for i, m := range monsters {
		a.h.roller.queue(12 - 3*i) // apart in the order: no shared turn
		e = a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
			r.CreatureKey, r.Count, r.Name, r.Hidden = m.key, 1, m.name, new(false)
		}).GetEncounter()
		a.put(t, m.name, charmSquares[i][0], charmSquares[i][1])
	}
	e = a.begin(t, e)
	e = a.passTo(t, e, "Pensantus")
	return a, e
}

// Where the two bandits stand for each area: a cone from Pensantus, or a cube far from everybody.
var (
	coneStage = squares{"Toren": {1, 1}, "Goblin": {0, 8}, "Bandido": {5, 3}, "Bandida": {5, 4}}
	cubeStage = squares{"Bandido": {10, 3}, "Bandida": {10, 4}}
)

type holdCase struct {
	name, spell, pick string
	level             int32
	conditions        []string
	endSave           string // the ability of the save at the end of the target's turns; "" for none
	concentration     bool
	stage             squares
}

var holdCases = []holdCase{
	{name: "blinded", spell: blindnessSpell, pick: blindedC, level: 3, conditions: []string{blindedC}, endSave: "con"},
	{name: "deafened", spell: blindnessSpell, pick: deafenedC, level: 3, conditions: []string{deafenedC}, endSave: "con"},
	{name: "fear", spell: fearSpell, level: 3, conditions: []string{frightenedC}, endSave: "wis", concentration: true, stage: coneStage},
	{name: "hypnotic pattern", spell: hypnoticSpell, level: 3, conditions: []string{charmedC, incapC}, concentration: true, stage: cubeStage},
	{name: "slow", spell: slowSpell, level: 3, endSave: "wis", concentration: true},
}

// castHold stages the table and has u cast the case's spell for Pensantus on the labels, the saves' d20 queued.
func (a *armed) castHold(t *testing.T, u *user, e *playv1.Encounter, c holdCase, faces []int, labels ...string) *playv1.CastSpellResponse {
	t.Helper()
	a.stand(t, c.stage)
	a.h.roller.queue(faces...)
	return a.mustCast(t, u, e, "Pensantus", c.spell, slotOfLevel(c.level), a.at(t, labels...), pickCondition(t, c.pick))
}

// wantHeld wants one effect of the case on each label, with its conditions on the combatant.
func (a *armed) wantHeld(t *testing.T, e *playv1.Encounter, when string, c holdCase, labels ...string) {
	t.Helper()
	for _, label := range labels {
		if len(a.effectsOf(t, e, label, c.spell)) != 1 {
			t.Errorf("%s: %s has no single effect of %s", when, label, c.spell)
		}
		for _, key := range c.conditions {
			if !hasCondition(a.get(t, a.master), t, label, key) {
				t.Errorf("%s: %s is not %s", when, label, key)
			}
		}
	}
}

func (a *armed) wantFree(t *testing.T, e *playv1.Encounter, when string, c holdCase, labels ...string) {
	t.Helper()
	for _, label := range labels {
		if len(a.effectsOf(t, e, label, c.spell)) != 0 {
			t.Errorf("%s: %s is still under %s", when, label, c.spell)
		}
		for _, key := range c.conditions {
			if hasCondition(a.get(t, a.master), t, label, key) {
				t.Errorf("%s: %s is still %s", when, label, key)
			}
		}
	}
}

// endOfTurnSave ends the target's turn and has the master answer the save it asks there, returning its window as asked.
func (a *armed) endOfTurnSave(t *testing.T, e *playv1.Encounter, label string, face int32) *playv1.ReactionWindow {
	t.Helper()
	a.toTurnOf(t, e, label)
	if _, err := a.endTurnRaw(t, a.master, e, true); err != nil {
		t.Fatalf("EndTurn() error = %v", err)
	}
	w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil {
		t.Fatalf("no save asked at the end of %s's turn", label)
	}
	if _, err := a.rollEffectSave(t, a.master, e, w.GetId(), effectSaveFace(face)); err != nil {
		t.Fatalf("RollEffectSave() error = %v", err)
	}
	return w
}

func (a *armed) endConcentration(t *testing.T, e *playv1.Encounter, label string) {
	t.Helper()
	if _, err := a.conditions(t, a.master, e, label, nil, false, true); err != nil {
		t.Fatalf("SetCombatantConditions(end concentration) error = %v", err)
	}
}

func (a *armed) wantEffectShape(t *testing.T, e *playv1.Encounter, c holdCase, label string) {
	t.Helper()
	for _, f := range a.effectsOf(t, e, label, c.spell) {
		if f.GetEndSave().GetAbility() != c.endSave || f.GetConcentration() != c.concentration || f.GetRoundsLeft() != 10 {
			t.Errorf("the effect = %v, want end save %q, concentration %v and 10 rounds", f, c.endSave, c.concentration)
		}
	}
}

func TestAFailedHoldSaveLeavesTheEffectAndAPassedOneNothing(t *testing.T) {
	t.Parallel()
	for _, c := range holdCases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a, e := holdTable(t, banditA, banditB)
			a.castHold(t, a.ana, e, c, []int{1, 20}, "Bandido", "Bandida")
			a.wantHeld(t, e, "a failed save", c, "Bandido")
			a.wantFree(t, e, "a passed save", c, "Bandida")
			a.wantEffectShape(t, e, c, "Bandido")
		})
	}
}

// Toren is the target: the master and his player read the effect on his card.
func TestTheMasterAndTheHeldCharactersPlayerReadTheSpellOnTheCard(t *testing.T) {
	t.Parallel()
	for _, c := range holdCases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a, e := holdTable(t)
			c.stage = squares{"Goblin": {0, 8}}
			switch c.spell {
			case fearSpell:
				c.stage["Toren"] = [2]int32{5, 3}
			case hypnoticSpell:
				c.stage["Toren"] = [2]int32{10, 3}
			}
			a.castHold(t, a.master, e, c, []int{1}, "Toren")
			for who, u := range map[string]*user{"master": a.master, "Toren's player": a.caio} {
				if cardOf(t, byLabel(t, a.get(t, u), "Toren"), c.spell) == nil {
					t.Errorf("the %s reads no effect of %s on Toren", who, c.spell)
				}
			}
		})
	}
}

// Blindness/Deafness, Fear and Slow: each target repeats its save alone.
func TestASavePassedAtTheEndOfATurnEndsTheSpellOnThatTargetAlone(t *testing.T) {
	t.Parallel()
	for _, c := range holdCases {
		if c.endSave == "" {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a, e := holdTable(t, banditA, banditB)
			a.castHold(t, a.ana, e, c, []int{1, 1}, "Bandido", "Bandida")
			a.wantHeld(t, e, "after the cast", c, "Bandido", "Bandida")
			a.endOfTurnSave(t, e, "Bandido", 1)
			a.wantHeld(t, e, "after a failed save at the end", c, "Bandido")
			a.endOfTurnSave(t, e, "Bandido", 20)
			a.wantFree(t, e, "after a passed save", c, "Bandido")
			a.wantHeld(t, e, "the other target", c, "Bandida")
		})
	}
}

func TestEndingConcentrationEndsFearHypnoticPatternAndSlowOnEveryTarget(t *testing.T) {
	t.Parallel()
	for _, c := range holdCases {
		if !c.concentration {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a, e := holdTable(t, banditA, banditB)
			a.castHold(t, a.ana, e, c, []int{1, 1}, "Bandido", "Bandida")
			a.wantHeld(t, e, "after the cast", c, "Bandido", "Bandida")
			a.endConcentration(t, e, "Pensantus")
			a.wantFree(t, e, "after the concentration ended", c, "Bandido", "Bandida")
		})
	}
}

func TestTheUndoOfAHoldingCastLeavesNoDifference(t *testing.T) {
	t.Parallel()
	for _, c := range holdCases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a, e := holdTable(t, banditA, banditB)
			a.stand(t, c.stage) // before the watch: the move is not part of the cast
			c.stage = nil
			w := newUndoWatch(t, a)
			w.run(t, c.name, nil, func() {
				a.castHold(t, a.ana, e, c, []int{1, 20}, "Bandido", "Bandida")
				a.wantHeld(t, e, "after the cast", c, "Bandido")
			})
			a.wantFree(t, e, "after the undo", c, "Bandido", "Bandida")
		})
	}
}

// Fear's save at the end of a turn is for who no longer sees the caster; the app asks nothing about sight and says so.
func TestFearsEndSaveSaysItIsForWhoDoesNotSeeTheCaster(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditA)
	c := holdCases[2]
	c.stage = squares{"Toren": {1, 1}, "Goblin": {0, 8}, "Bandido": {5, 3}}
	a.castHold(t, a.ana, e, c, []int{1}, "Bandido")
	a.wantHeld(t, e, "after the cast", c, "Bandido")
	card := a.effectsOf(t, e, "Bandido", fearSpell)
	if len(card) != 1 {
		t.Fatalf("the effects = %v, want Fear", card)
	}
	if text := asJSON(t, card[0]); !strings.Contains(text, "não vê") {
		t.Errorf("the card does not say the save is for who does not see the caster: %s", text)
	}
	if text := a.endOfTurnSave(t, e, "Bandido", 1).GetEffectSave().GetTextPt(); !strings.Contains(text, "não vê") {
		t.Errorf("the save window reads %q, want it to say who repeats the save", text)
	}
}

func (a *armed) walkAndFly(t *testing.T, label string) [2]int32 {
	t.Helper()
	s := byLabel(t, a.get(t, a.master), label).GetSpeedsNow()
	return [2]int32{s.GetWalkDft() / 10, s.GetFlyDft() / 10}
}

func TestHypnoticPatternStopsWalkingAndFlying(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditB, eagleOne)
	c := holdCases[3]
	c.stage = squares{"Águia": {10, 3}, "Bandida": {10, 5}}
	bandit := a.walkAndFly(t, "Bandida")
	a.castHold(t, a.ana, e, c, []int{1, 20}, "Águia", "Bandida")
	if got := a.walkAndFly(t, "Águia"); got != [2]int32{} {
		t.Errorf("the held eagle walks and flies %v ft, want none", got)
	}
	if got := a.walkAndFly(t, "Bandida"); got != bandit {
		t.Errorf("the bandit that passed walks and flies %v ft, want %v", got, bandit)
	}
}

// harmHeld has the attacker hit the target and lands the damage.
func (a *armed) harmHeld(t *testing.T, u *user, e *playv1.Encounter, attacker, key, target string) {
	t.Helper()
	a.toTurnOf(t, e, attacker)
	hit := a.mustAttack(t, u, a.get(t, a.master), attacker, key, target, d20(15))
	a.h.roller.queue(1)
	a.landHit(t, u, e, hit, nil)
}

// Damage from anybody ends it, on the creature hurt alone; the undo of the damage gives it back.
func TestDamageFromAnySideEndsHypnoticPatternOnTheHurtCreature(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, attacker, weapon string }{
		{"the caster's side", "Toren", battleaxe},
		{"its own side", "Goblin", sword},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e := holdTable(t, banditA, banditB)
			c := holdCases[3]
			a.castHold(t, a.ana, e, c, []int{1, 1}, "Bandido", "Bandida")
			a.wantHeld(t, e, "after the cast", c, "Bandido", "Bandida")
			a.put(t, tc.attacker, 9, 3)
			u := a.master
			if tc.attacker == "Toren" {
				u = a.caio
			}
			a.harmHeld(t, u, e, tc.attacker, tc.weapon, "Bandido")
			a.wantFree(t, e, "after the damage", c, "Bandido")
			a.wantHeld(t, e, "the creature not hurt", c, "Bandida")
			a.undoLast(t, e)
			a.wantHeld(t, e, "after the undo of the damage", c, "Bandido", "Bandida")
		})
	}
}

func TestTheMasterEndsOneCreaturesHypnoticPatternAndTheOtherStaysHeld(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditA, banditB)
	c := holdCases[3]
	a.castHold(t, a.ana, e, c, []int{1, 1}, "Bandido", "Bandida")
	held := a.effectsOf(t, e, "Bandido", c.spell)
	if len(held) != 1 {
		t.Fatalf("the bandit's effects = %v, want Hypnotic Pattern", held)
	}
	if _, err := a.master.lasting.EndLastingEffect(t.Context(), connect.NewRequest(&playv1.EndLastingEffectRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), EffectId: held[0].GetId(), Scope: playv1.EffectEndScope_EFFECT_END_SCOPE_THIS,
	})); err != nil {
		t.Fatalf("EndLastingEffect() error = %v", err)
	}
	a.wantFree(t, e, "after the master ended it", c, "Bandido")
	a.wantHeld(t, e, "the other", c, "Bandida")
}

// logTargetOf is the target of the label in the spell's line as u reads it.
func (a *armed) logTargetOf(t *testing.T, u *user, e *playv1.Encounter, label string) *playv1.CombatLogSpellTarget {
	t.Helper()
	targets := spellEntry(t, a.log(t, u, e)).GetSpell().GetTargets()
	i := slices.IndexFunc(targets, func(tg *playv1.CombatLogSpellTarget) bool { return tg.GetTargetLabel() == label })
	if i < 0 {
		t.Fatalf("the log's targets = %v, want %s", targets, label)
	}
	return targets[i]
}

func TestHypnoticPatternPassesOverTheCharmImmuneAndOnlyTheMasterReadsWhy(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditA, armorOne)
	c := holdCases[3]
	c.stage = squares{"Bandido": {10, 3}, "Armadura": {10, 4}}
	res := a.castHold(t, a.ana, e, c, []int{1, 1}, "Bandido", "Armadura")
	a.wantHeld(t, e, "a humanoid", c, "Bandido")
	a.wantFree(t, e, "immune to being charmed", c, "Armadura")
	got := a.targetOf(t, e, res, "Armadura")
	if got.GetLastingEffect() != playv1.LastingEffectOutcome_LASTING_EFFECT_OUTCOME_NO_EFFECT || got.GetNoEffectReasonMaster() != "" {
		t.Errorf("the caster's player reads %v, want no effect and no reason", got)
	}
	if why := a.logTargetOf(t, a.master, e, "Armadura").GetNoEffectReason(); !strings.Contains(why, "enfeitiçado") {
		t.Errorf("the master reads %q, want the charm immunity", why)
	}
	for _, u := range []*user{a.ana, a.bia, a.caio} {
		if why := a.logTargetOf(t, u, e, "Armadura").GetNoEffectReason(); why != "" {
			t.Errorf("a player reads the reason %q", why)
		}
	}
}
