package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Invisibility and Greater Invisibility (RN-22, SRD 5.1): the target is invisible while the
// caster concentrates. Invisibility ends for a target that attacks or casts a spell (a grapple
// and a shove are special melee attacks); Greater Invisibility does not.
// These tests need the database (MEURPG_TEST_DATABASE_URL). The fixture is Toren, a level 5
// fighter; Pensantus, a level 7 wizard with both spells; Brisa, a level 3 cleric.

const (
	veilKey        = "spell:invisibility"
	greaterVeilKey = "spell:greater-invisibility"
	veilCondition  = "condition:invisible"
)

func newVeilers(t *testing.T) *armed {
	t.Helper()
	return newVeilersOf(t, "")
}

// newVeilersOf is newVeilers with the three heroes of one race; "" keeps each one's own.
func newVeilersOf(t *testing.T, race string) *armed {
	t.Helper()
	raceOr := func(own string) string {
		if race == "" {
			return own
		}
		return race
	}
	spells := []string{magicMissileSpell, shieldSpell, mageArmorKey, veilKey, greaterVeilKey}
	return newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", raceOr("race:human"), 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", raceOr("race:gnome"), 7,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", raceOr("race:human"), 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil,
			[]string{cureWounds, healingWord, guidingBolt})
	})
}

// veil has Pensantus, on his turn, cast Invisibility with a 2nd level slot on the label.
func (a *armed) veil(t *testing.T, e *playv1.Encounter, label string) {
	t.Helper()
	a.mustCast(t, a.ana, e, "Pensantus", veilKey, slotOfLevel(2), a.at(t, label), noCastRoll)
}

// wantVeil checks whether the combatant has the spell's card and the invisible condition.
func (a *armed) wantVeil(t *testing.T, label, key string, want bool) {
	t.Helper()
	e := a.get(t, a.master)
	card := cardOf(t, byLabel(t, e, label), key) != nil
	if cond := hasCondition(e, t, label, veilCondition); card != want || cond != want {
		t.Errorf("%s: card of %s %v, invisible %v; want both %v", label, key, card, cond, want)
	}
}

// mustVeil is wantVeil for a setup step: the rest of the test means nothing without it.
func (a *armed) mustVeil(t *testing.T, label, key string) {
	t.Helper()
	a.wantVeil(t, label, key, true)
	if t.Failed() {
		t.FailNow()
	}
}

func (a *armed) wantConcentrating(t *testing.T, key string) {
	t.Helper()
	if got := byLabel(t, a.get(t, a.master), "Pensantus").GetConcentrationSpell(); got != key {
		t.Errorf("Pensantus concentrates on %q, want %q", got, key)
	}
}

func (a *armed) dropVeil(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.ana.combat.EndConcentration(t.Context(), connect.NewRequest(&playv1.EndConcentrationRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Pensantus"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("EndConcentration() error = %v", err)
	}
}

// 1 hour is 600 rounds (SRD 5.1, Invisibility: "Concentration, up to 1 hour").
func TestInvisibilityGivesTheConditionWhileTheCasterConcentrates(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	e := a.castersFight(t, 1)
	a.veil(t, e, "Toren")
	a.mustVeil(t, "Toren", veilKey)
	a.wantConcentrating(t, veilKey)
	card := cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), veilKey)
	if !card.GetConcentration() || card.GetRoundsLeft() != 600 {
		t.Errorf("the card = concentration %v, %d rounds left; want a concentration of 600 rounds", card.GetConcentration(), card.GetRoundsLeft())
	}
	a.dropVeil(t, e)
	a.wantVeil(t, "Toren", veilKey, false)
}

// "When you cast this spell using a spell slot of 3rd level or higher, you can target one
// additional creature for each slot level above 2nd" (SRD 5.1, Invisibility).
func TestInvisibilityTakesOneMoreTargetForEachSlotAboveTheSecond(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	e := a.castersFight(t, 1)
	_, err := a.cast(t, a.ana, e, "Pensantus", veilKey, slotOfLevel(2), a.at(t, "Toren", "Brisa"), noCastRoll)
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("two targets with a 2nd level slot: %v, want invalid_argument", err)
	}
	a.mustCast(t, a.ana, e, "Pensantus", veilKey, slotOfLevel(3), a.at(t, "Toren", "Brisa"), noCastRoll)
	a.wantVeil(t, "Toren", veilKey, true)
	a.wantVeil(t, "Brisa", veilKey, true)
}

// An attack ends it for the attacker alone, hit or miss, after rolling with the advantage of an
// unseen attacker; the concentration ends with the last target.
func TestAnAttackEndsInvisibilityForTheAttackerAlone(t *testing.T) {
	t.Parallel()
	for name, faces := range map[string][]int32{"hit": {2, 19}, "miss": {2, 3}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newVeilers(t)
			e := a.castersFight(t, 1)
			a.mustCast(t, a.ana, e, "Pensantus", veilKey, slotOfLevel(3), a.at(t, "Toren", "Brisa"), noCastRoll)
			a.mustVeil(t, "Toren", veilKey)
			e = a.passTo(t, e, "Toren")
			res := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", func(r *playv1.RollAttackRequest) { r.D20Faces = faces })
			wantVeiledRoll(t, res.GetRoll(), name == "hit")
			a.wantVeil(t, "Toren", veilKey, false)
			a.wantVeil(t, "Brisa", veilKey, true)
			a.wantConcentrating(t, veilKey)

			e = a.passTo(t, e, "Brisa")
			a.mustCast(t, a.bia, e, "Brisa", sacredFlame, nil, a.at(t, "Goblin"), noCastRoll)
			a.wantVeil(t, "Brisa", veilKey, false)
			a.wantConcentrating(t, "")
		})
	}
}

// wantVeiledRoll checks the attack had advantage over two d20 and hit or missed as wanted.
func wantVeiledRoll(t *testing.T, roll *playv1.AttackRoll, hit bool) {
	t.Helper()
	if roll.GetMode() != playv1.RollMode_ROLL_MODE_ADVANTAGE || len(roll.GetD20().GetFaces()) != 2 {
		t.Errorf("the attack while invisible = %v, want advantage over two d20", roll)
	}
	if got := roll.GetOutcome() == playv1.AttackOutcome_ATTACK_OUTCOME_HIT; got != hit {
		t.Errorf("outcome = %v, want a hit: %v", roll.GetOutcome(), hit)
	}
}

// An attack held for its roller's answer (Lucky on two 1s) has not been settled: the
// invisibility stays until the answer, then ends.
func TestAHeldAttackKeepsInvisibilityUntilItIsSettled(t *testing.T) {
	t.Parallel()
	a := newVeilersOf(t, "race:halfling")
	e := a.castersFight(t, 1)
	a.veil(t, e, "Toren")
	a.mustVeil(t, "Toren", veilKey)
	e = a.passTo(t, e, "Toren")
	held := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", func(r *playv1.RollAttackRequest) { r.D20Faces = []int32{1, 1} })
	offer := held.GetHeldRollOffer()
	if offer == nil {
		t.Fatalf("the attack = %v, want the Lucky question", held)
	}
	a.wantVeil(t, "Toren", veilKey, true)
	a.wantConcentrating(t, veilKey)
	if _, err := a.answerLucky(t, a.caio, e, offer.GetHoldId(), rerollTyped(15)); err != nil {
		t.Fatalf("AnswerLucky() error = %v", err)
	}
	a.wantVeil(t, "Toren", veilKey, false)
	a.wantConcentrating(t, "")
}

// The condition the master marked by hand is not the spell's: Toren's attack ends the spell on him,
// and the Capitão's leaves the mark on him.
func TestAnAttackLeavesTheInvisibilityTheMasterMarked(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	e := a.castersFight(t, 1)
	a.setConditions(t, e, "Capitão Goblin", veilCondition)
	a.veil(t, e, "Toren")
	a.mustVeil(t, "Toren", veilKey)
	e = a.passTo(t, e, "Toren")
	a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", func(r *playv1.RollAttackRequest) { r.D20Faces = []int32{2, 3} })
	a.wantVeil(t, "Toren", veilKey, false)
	e = a.passTo(t, e, "Capitão Goblin")
	a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Pensantus", inAppRoll)
	if !hasCondition(a.get(t, a.master), t, "Capitão Goblin", veilCondition) {
		t.Error("the condition the master marked went away with the attack")
	}
}

// Greater Invisibility lasts 1 minute (10 rounds) and the bearer's attack leaves it; it ends
// with the concentration.
func TestGreaterInvisibilityOutlastsAnAttackAndEndsWithTheConcentration(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	e := a.castersFight(t, 1)
	a.mustCast(t, a.ana, e, "Pensantus", greaterVeilKey, slotOfLevel(4), a.at(t, "Toren"), noCastRoll)
	a.mustVeil(t, "Toren", greaterVeilKey)
	a.wantConcentrating(t, greaterVeilKey)
	card := cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), greaterVeilKey)
	if !card.GetConcentration() || card.GetRoundsLeft() != 10 {
		t.Errorf("the card = concentration %v, %d rounds left; want a concentration of 10 rounds", card.GetConcentration(), card.GetRoundsLeft())
	}
	e = a.passTo(t, e, "Toren")
	res := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", func(r *playv1.RollAttackRequest) { r.D20Faces = []int32{2, 3} })
	wantVeiledRoll(t, res.GetRoll(), false)
	a.wantVeil(t, "Toren", greaterVeilKey, true)
	a.dropVeil(t, e)
	a.wantVeil(t, "Toren", greaterVeilKey, false)
}

// The bearer's cast leaves Greater Invisibility, which ends by the clock on the caster's turn of
// the 11th round.
func TestGreaterInvisibilityOutlastsACastAndEndsByTheClock(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	e := a.castersFight(t, 1)
	a.mustCast(t, a.ana, e, "Pensantus", greaterVeilKey, slotOfLevel(4), a.at(t, "Pensantus"), noCastRoll)
	a.mustVeil(t, "Pensantus", greaterVeilKey)
	a.passTo(t, e, "Toren")
	e = a.passTo(t, e, "Pensantus")
	a.mustCast(t, a.ana, e, "Pensantus", magicMissileSpell, slotOfLevel(1), []*playv1.SpellTarget{darts(a, t, "Goblin", 3)}, noCastRoll)
	a.wantVeil(t, "Pensantus", greaterVeilKey, true)
	for a.get(t, a.master).GetRound() < 10 {
		a.passTo(t, e, "Toren")
		a.passTo(t, e, "Pensantus")
	}
	a.wantVeil(t, "Pensantus", greaterVeilKey, true)
	a.passTo(t, e, "Toren")
	a.passTo(t, e, "Pensantus")
	a.wantVeil(t, "Pensantus", greaterVeilKey, false)
}
