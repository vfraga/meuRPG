package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// An attack that waits for an answer against Mirror Image: Stroke of Luck on a duplicate, and a typed duplicates' d20 kept with
// the held roll.

// Stroke of Luck (SRD 5.1, Rogue 20) turns the miss of an attack sent to a duplicate into a hit on that duplicate.
func TestStrokeOfLuckTurnsAMissOnADuplicateIntoAHitOnIt(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:rogue", "race:human", 20,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 10}, []string{rapier}, nil)
		mirrorCasters(t, a)
	})
	e := a.castersFight(t, 1)
	a.mirror(t, e)
	a.mustMirror(t)
	e = a.passTo(t, e, "Toren")
	held := a.mustAttack(t, a.caio, e, "Toren", rapier, "Pensantus", typedBoth(14, 2)) // 11 against the duplicate's 12
	wantStroke(t, "the attack on a duplicate", held.GetHeldRollOffer(), playv1.HeldRollKind_HELD_ROLL_KIND_WEAPON_ATTACK, true)
	out, err := a.answerHeldRoll(t, a.caio, held.GetHeldRollOffer().GetHoldId(), strokeAnswer(true))
	if err != nil {
		t.Fatalf("AnswerHeldRoll() error = %v", err)
	}
	if out.GetAttack().GetPendingDamage() != nil {
		t.Errorf("the attack opened damage %v, want none: a duplicate took it", out.GetAttack().GetPendingDamage())
	}
	wantStruck(t, "after Stroke of Luck", a.newestAttack(t, a.master, e).GetDuplicateRoll(), true, true, 2)
	a.wantDuplicates(t, "after Stroke of Luck", 2)
}

// The face typed with a held attack stays with it, also when the master hides the effect before the
// answer: the app rolls no other.
func TestATypedDuplicatesFaceStaysWithTheHeldAttack(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = mirrorToren(t, a, "race:halfling")
		mirrorCasters(t, a)
	})
	e := a.mirrorFight(t)
	a.h.roller.queue(heldSentinel)
	held := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Pensantus", typedBoth(14, 1))
	if held.GetHeldRollOffer() == nil {
		t.Fatalf("the attack = %v, want Lucky's question", held)
	}
	a.hideCard(t, e, a.mustMirror(t).GetId())
	if _, err := a.answerLucky(t, a.caio, e, held.GetHeldRollOffer().GetHoldId(), rerollTyped(15)); err != nil {
		t.Fatalf("AnswerLucky() error = %v", err)
	}
	a.wantOneFaceLeft(t)
	got := a.newestAttack(t, a.master, e).GetDuplicateRoll()
	wantFace(t, "after the answer", got, 14, 6, true)
	wantStruck(t, "after the answer", got, true, true, 2)
}
