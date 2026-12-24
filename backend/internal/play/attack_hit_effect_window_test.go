package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
)

// A hit that waits for a reaction leaves its effect only when it goes on (#967).

var shieldKind = playv1.ReactionKind_REACTION_KIND_SHIELD

// beamMageFight is Pensantus on turn 10 ft from the Mage, which has Shield (armor class 12, 14 behind Toren's cover).
func beamMageFight(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := monsterFightOn(t, newBeams(t), mageKey, "Mago")
	a.pensantusTurn(t, e)
	return a, e
}

// shieldWindow is the Mage's open Shield window, which must exist.
func (a *armed) shieldWindow(t *testing.T) *playv1.ReactionWindow {
	t.Helper()
	w := a.windowOf(t, a.master, shieldKind)
	if w == nil {
		t.Fatal("the Mage has no Shield window")
	}
	return w
}

// shieldAnswers are what the Mage does with its Shield window: face is Pensantus's d20 (+6 to hit).
var shieldAnswers = []struct {
	name   string
	face   int32
	answer func(*playv1.AnswerReactionRequest)
	lands  int
}{
	{"Shield stops the hit", 9, useAnswer(1), 0},
	{"Shield passed", 9, passAnswer, 1},
	{"Shield used and the hit still lands", 15, useAnswer(1), 1},
}

func TestARayOfFrostThatWaitsForShieldLandsOnlyWhenTheHitGoesOn(t *testing.T) {
	t.Parallel()
	for _, tt := range shieldAnswers {
		a, e := beamMageFight(t)
		speed := a.speedOf(t, "Mago")
		a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, "Mago", d20(tt.face))
		w := a.shieldWindow(t)
		a.wantSlowed(t, e, tt.name+", while the window waits", "Mago", 0, speed)
		a.mustAnswer(t, a.master, e, w.GetId(), tt.answer)
		a.wantSlowed(t, e, tt.name, "Mago", tt.lands, speed-10*conv.Int32(tt.lands))
	}
}

// acidArrowAtTheMage casts Acid Arrow at the Mage and lets the cast go on (the Mage does not counter it): its Shield
// window is open.
func acidArrowAtTheMage(t *testing.T, face int32) (*armed, *playv1.Encounter, *playv1.ReactionWindow) {
	t.Helper()
	a, e := beamMageFight(t)
	a.mustCast(t, a.ana, e, "Pensantus", acidArrow, slotOfLevel(2), a.at(t, "Mago"), d20Face(face))
	if w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL); w != nil {
		a.mustAnswer(t, a.master, e, w.GetId(), passAnswer)
	}
	w := a.shieldWindow(t)
	return a, e, w
}

func TestASpellAttacksHitEffectWaitsForShield(t *testing.T) {
	t.Parallel()
	for _, tt := range shieldAnswers {
		a, e, w := acidArrowAtTheMage(t, tt.face)
		a.wantEffects(t, e, tt.name+", while the window waits", "Mago", acidArrow, 0)
		a.mustAnswer(t, a.master, e, w.GetId(), tt.answer)
		a.wantEffects(t, e, tt.name, "Mago", acidArrow, tt.lands)
	}
}

func TestTheUndoOfAPassedShieldMakesTheHitWaitAgainWithNoEffect(t *testing.T) {
	t.Parallel()
	a, e := beamMageFight(t)
	speed := a.speedOf(t, "Mago")
	hit := a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, "Mago", d20(9)).GetPendingDamage()
	a.shieldWindow(t)
	if _, err := a.declineReaction(t, a.master, e, hit.GetId()); err != nil {
		t.Fatalf("DeclineReaction() error = %v", err)
	}
	a.wantSlowed(t, e, "after Shield is passed", "Mago", 1, speed-10)
	a.undoLast(t, e)
	a.wantSlowed(t, e, "after the undo", "Mago", 0, speed)
	if got := a.pendingStatus(t, hit.GetId()); got != "awaiting_reaction" {
		t.Errorf("the hit is %q after the undo, want awaiting_reaction", got)
	}
	a.shieldWindow(t)
}

func TestAShieldOnALaterHitTakesTheEarlierHitsEffectAndItsUndoGivesItBack(t *testing.T) {
	t.Parallel()
	a, e := beamMageFight(t)
	speed := a.speedOf(t, "Mago")
	first := a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, "Mago", d20(9)).GetPendingDamage()
	a.mustAnswer(t, a.master, e, a.shieldWindow(t).GetId(), passAnswer)
	a.wantSlowed(t, e, "after the first hit", "Mago", 1, speed-10)

	a.anotherAction(t)
	second := a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, "Mago", d20(9)).GetPendingDamage()
	a.mustAnswer(t, a.master, e, a.shieldWindow(t).GetId(), useAnswer(1))
	if got := a.pendingStatus(t, first.GetId()); got != "discarded" {
		t.Errorf("the earlier hit is %q after Shield, want discarded", got)
	}
	a.wantSlowed(t, e, "after Shield stops both hits", "Mago", 0, speed)

	a.undoLast(t, e)
	a.wantSlowed(t, e, "after the undo of the Shield", "Mago", 1, speed-10)
	if got := a.pendingStatus(t, second.GetId()); got != "awaiting_reaction" {
		t.Errorf("the later hit is %q after the undo, want awaiting_reaction", got)
	}
}

// Parry answers a melee weapon attack alone, so a melee spell attack lands its effect at once.
func TestAShockingGraspOnACreatureWithParryLandsAtOnce(t *testing.T) {
	t.Parallel()
	a, e := monsterFightOn(t, newBeams(t), knightKey, knight)
	a.setParryAsk(t, e, knight, true)
	a.pensantusTurn(t, e)
	a.put(t, "Pensantus", 6, 4)
	a.mustAttack(t, a.ana, e, "Pensantus", shockingGrasp, knight, d20(19))
	if w := a.windowOf(t, a.master, parryKind); w != nil {
		t.Errorf("the Knight's Parry window = %v, want none for a spell attack", w)
	}
	a.wantEffects(t, e, "after the hit", knight, shockingGrasp, 1)
}

func TestAShockingGraspHitStopsReactionsUntilTheTargetsNextTurn(t *testing.T) {
	t.Parallel()
	a, e := beamMageFight(t)
	a.put(t, "Pensantus", 6, 4)
	a.put(t, "Brisa", 7, 6)
	a.mustAttack(t, a.ana, e, "Pensantus", shockingGrasp, "Mago", d20(9))
	a.mustAnswer(t, a.master, e, a.shieldWindow(t).GetId(), passAnswer)
	a.wantEffects(t, e, "after the hit", "Mago", shockingGrasp, 1)

	a.passTo(t, e, "Brisa")
	a.wantEffects(t, e, "before the Mage's turn", "Mago", shockingGrasp, 1)
	hit := a.mustAttack(t, a.bia, e, "Brisa", maceKey, "Mago", d20(15)).GetPendingDamage()
	if w := a.windowOf(t, a.master, shieldKind); w != nil || hit.GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL {
		t.Errorf("a hit on the shocked Mage = %v, window %v; want no Shield", hit, w)
	}

	a.passTo(t, e, "Mago")
	a.wantEffects(t, e, "at the start of the Mage's turn", "Mago", shockingGrasp, 0)
	a.passTo(t, e, "Toren")
	a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Mago", d20(9))
	a.shieldWindow(t)
}
