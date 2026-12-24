package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// An attack held for its roller's answer keeps the two typed d20 it was rolled with when the caster of the effect on its
// target stops concentrating while it waits.

func TestAHeldAttackKeepsItsTwoDiceWhenTheConcentrationEnds(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = mirrorToren(t, a, "race:halfling")
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 7,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, []string{blurKey}, []string{blurKey})
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil, []string{cureWounds})
	})
	e := a.castersFight(t, 1)
	a.blur(t, e)
	a.mustBlur(t)
	e = a.passTo(t, e, "Toren")
	held := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Pensantus", func(r *playv1.RollAttackRequest) { r.D20Faces = []int32{1, 12} })
	if held.GetHeldRollOffer() == nil {
		t.Fatalf("the attack = %v, want Lucky's question", held)
	}
	a.dropVeil(t, e)
	if card := cardOf(t, byLabel(t, a.get(t, a.master), "Pensantus"), blurKey); card != nil {
		t.Fatalf("the card outlasts the concentration: %v", card)
	}
	res, err := a.answerLucky(t, a.caio, e, held.GetHeldRollOffer().GetHoldId(), rerollTyped(15))
	if err != nil {
		t.Fatalf("AnswerLucky() error = %v", err)
	}
	roll := res.GetAttack().GetRoll()
	if roll.GetMode() != playv1.RollMode_ROLL_MODE_DISADVANTAGE || !slices.Equal(roll.GetD20().GetFaces(), []int32{15, 12}) {
		t.Errorf("the answered attack = %v %v, want disadvantage over 15 and 12", roll.GetMode(), roll.GetD20().GetFaces())
	}
	if got := roll.GetD20().GetTotal() - roll.GetD20().GetModifier(); got != 12 || roll.GetOutcome() != playv1.AttackOutcome_ATTACK_OUTCOME_HIT {
		t.Errorf("the die that counted = %d, %v; want the 12, a hit", got, roll.GetOutcome())
	}
}
