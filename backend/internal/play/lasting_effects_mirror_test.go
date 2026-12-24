package play

import (
	"fmt"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Mirror Image: the cast, the thresholds and the attack against a duplicate.

// 1 minute is 10 rounds, with no concentration (SRD 5.1, Mirror Image: "Duration: 1 minute").
func TestMirrorImagePutsThreeDuplicatesOnTheCardForTenRounds(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	e := a.castersFight(t, 1)
	a.mirror(t, e)
	card := a.mustMirror(t)
	if card.GetConcentration() || card.GetRoundsLeft() != 10 {
		t.Errorf("the card = concentration %v, %d rounds left; want 10 rounds and no concentration", card.GetConcentration(), card.GetRoundsLeft())
	}
	a.wantDuplicates(t, "the cast", 3)
	a.wantConcentrating(t, "")
	a.wantOthersRead(t, mirrorKey, "3 reflexos")
	e = a.passTo(t, e, "Toren")
	for who, u := range map[string]*user{"the master": a.master, "Toren's player": a.caio} {
		tg := a.battleaxeOn(t, u, e, "Pensantus")
		if tg.GetDuplicates() != 3 || tg.GetDuplicateFrom() != 6 {
			t.Errorf("%s reads %d duplicates from %d, want 3 from 6", who, tg.GetDuplicates(), tg.GetDuplicateFrom())
		}
	}
}

func TestMirrorImageDoesNotEndAConcentration(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	e := a.castersFight(t, 1)
	a.veil(t, e, "Toren")
	e = a.passTo(t, e, "Toren")
	e = a.passTo(t, e, "Pensantus")
	a.mirror(t, e)
	a.mustMirror(t)
	a.wantConcentrating(t, veilKey)
	a.wantVeil(t, "Toren", veilKey, true)
}

func TestUndoKindSpellCastMirrorImage(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	e := a.castersFight(t, 1)
	w := newUndoWatch(t, a)
	w.run(t, "Reflexos", nil, func() {
		a.mirror(t, e)
		a.mustMirror(t)
	})
	if cardOf(t, byLabel(t, a.get(t, a.master), "Pensantus"), mirrorKey) != nil {
		t.Error("the card of Mirror Image outlasts the undo")
	}
}

// Cast outside a combat it enters the fight with the time it has left (9 rounds after 6 seconds).
func TestMirrorImageCastBeforeTheFightEntersItWithItsClock(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	a.mustCastOut(t, a.ana, a.pens, mirrorKey, slotOfLevel(2), false, []*charactersv1.Character{})
	if n := a.effectRows(t, a.pens.GetId(), mirrorKey); n != 1 {
		t.Fatalf("Pensantus has %d rows of the spell, want 1", n)
	}
	a.advanceGameTime(t, 6)
	a.closeFight(t)
	card := a.mustMirror(t)
	if card.GetConcentration() || card.GetRoundsLeft() != 9 {
		t.Errorf("the card = concentration %v, %d rounds left; want 9 rounds", card.GetConcentration(), card.GetRoundsLeft())
	}
	a.wantDuplicates(t, "in the fight", 3)
}

// A d20 of 6 or higher with three duplicates, 8 or higher with two and 11 or higher with one sends
// the attack to a duplicate (SRD 5.1, Mirror Image), on the edge both ways.
func TestMirrorImageNeedsSixEightOrElevenByTheDuplicatesLeft(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		destroyed    int32
		face, needed int32
		struck       bool
	}{
		{0, 5, 6, false},
		{0, 6, 6, true},
		{1, 7, 8, false},
		{1, 8, 8, true},
		{2, 10, 11, false},
		{2, 11, 11, true},
	} {
		t.Run(fmt.Sprintf("%d left, a d20 of %d", 3-tc.destroyed, tc.face), func(t *testing.T) {
			t.Parallel()
			a := newMirrorers(t)
			e := a.destroyDuplicates(t, a.mirrorFight(t), tc.destroyed)
			left := 3 - tc.destroyed
			res := a.axePensantus(t, e, tc.face, 15) // 21: a hit on either
			if tc.struck {
				left--
			}
			got := res.GetRoll().GetDuplicateRoll()
			wantStruck(t, "the attack", got, tc.struck, tc.struck, left)
			wantFace(t, "the attack", got, tc.face, tc.needed, true)
			a.wantDuplicates(t, "after it", left)
			if goesToPensantus := res.GetPendingDamage() != nil; goesToPensantus == tc.struck {
				t.Errorf("the attack opened damage: %v, want %v", goesToPensantus, !tc.struck)
			}
		})
	}
}

// newArmoredMirror is a mirrored Pensantus who also has Mage Armor (armor class 15), so that the
// duplicate's 12 (10 plus Dexterity) differs from his own.
func newArmoredMirror(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newMirrorers(t)
	a.mustCastOut(t, a.ana, a.pens, mageArmorKey, slotOfLevel(1), false, []*charactersv1.Character{a.pens})
	e := a.mirrorFight(t)
	if ac := byLabel(t, a.get(t, a.master), "Pensantus").GetArmorClass(); ac != 15 {
		t.Fatalf("Pensantus's armor class = %d, want 15 with Mage Armor", ac)
	}
	return a, e
}

// wantNothingElse checks that an attack on a duplicate opens no damage and no Shield.
func (a *armed) wantNothingElse(t *testing.T, what string, res *playv1.RollAttackResponse) {
	t.Helper()
	if res.GetPendingDamage() != nil || res.GetRoll().GetHeldForReaction() {
		t.Errorf("%s: pending damage %v, held %v; want neither", what, res.GetPendingDamage(), res.GetRoll().GetHeldForReaction())
	}
	if w := a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_SHIELD); w != nil {
		t.Errorf("%s: Shield is offered: %v", what, w)
	}
}

// The duplicate has armor class 10 plus the Dexterity modifier and no other bonus: 12 here, where
// Pensantus has 15. A total of 11 misses it, 12 destroys it, and the attack is spent either way.
func TestAnAttackOnADuplicateComparesTheTotalWithTenPlusDexterity(t *testing.T) {
	t.Parallel()
	a, e := newArmoredMirror(t)
	miss := a.axePensantus(t, e, 20, 5) // 11
	wantStruck(t, "a total of 11", miss.GetRoll().GetDuplicateRoll(), true, false, 3)
	a.wantNothingElse(t, "a total of 11", miss)
	hit := a.axePensantus(t, e, 20, 6) // 12
	wantStruck(t, "a total of 12", hit.GetRoll().GetDuplicateRoll(), true, true, 2)
	a.wantNothingElse(t, "a total of 12", hit)
	if total := hit.GetRoll().GetD20().GetTotal(); total != 12 {
		t.Errorf("the total = %d, want 12 (the fixture's +6)", total)
	}
	a.wantDuplicates(t, "after both", 2)
	if _, err := a.attack(t, a.caio, e, "Toren", battleaxe, "Pensantus", typedBoth(20, 15)); err == nil {
		t.Error("a third attack was made: the two on duplicates must spend the action")
	}
}

// A natural 20 hits and a natural 1 misses; the last duplicate destroyed ends the spell.
func TestNaturalsOnADuplicateAndTheEndOfTheSpell(t *testing.T) {
	t.Parallel()
	a, e := newArmoredMirror(t)
	twenty := a.axePensantus(t, e, 20, 20)
	wantStruck(t, "a natural 20", twenty.GetRoll().GetDuplicateRoll(), true, true, 2)
	a.wantNothingElse(t, "a natural 20", twenty)
	one := a.axePensantus(t, e, 20, 1)
	wantStruck(t, "a natural 1", one.GetRoll().GetDuplicateRoll(), true, false, 2)
	a.wantNothingElse(t, "a natural 1", one)

	e = a.torenAgain(t, e)
	a.axePensantus(t, e, 20, 15)
	last := a.axePensantus(t, e, 20, 15)
	wantStruck(t, "the last one", last.GetRoll().GetDuplicateRoll(), true, true, 0)
	if cardOf(t, byLabel(t, a.get(t, a.master), "Pensantus"), mirrorKey) != nil {
		t.Error("the card outlasts the last duplicate")
	}
}

// Acid Arrow deals half damage on a miss: not when the attack went to a duplicate.
func TestAcidArrowOnADuplicateDealsNothing(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		face      int32
		destroyed bool
	}{{"a miss", 1, false}, {"a hit", 15, true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newMirrorers(t)
			e := a.passTo(t, a.mirrorFight(t), "Brisa")
			res := a.mustCast(t, a.bia, e, "Brisa", acidArrow, slotOfLevel(2), a.at(t, "Pensantus"), typedSpell(20, tc.face))
			left := int32(3)
			if tc.destroyed {
				left = 2
			}
			wantStruck(t, tc.name, res.GetCast().GetTargets()[0].GetDuplicateRoll(), true, tc.destroyed, left)
			if d := res.GetCast().GetPendingDamages(); len(d) != 0 {
				t.Errorf("pending damages = %v, want none", d)
			}
			if w := a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_SHIELD); w != nil {
				t.Errorf("Shield is offered: %v", w)
			}
		})
	}
}

// typedSpell is a physical spell attack: the duplicates' d20 and the attack's.
func typedSpell(duplicate, attack int32) func(*playv1.CastSpellRequest) {
	return func(r *playv1.CastSpellRequest) {
		d20Face(attack)(r)
		r.DuplicateD20Face = duplicate
	}
}
