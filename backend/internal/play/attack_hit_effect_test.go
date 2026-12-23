package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// A hit puts the attack's effect on its target (#967): a cantrip attacked through RollAttack leaves a lasting effect
// whose source is the attack's key. These tests need the database (MEURPG_TEST_DATABASE_URL).

const (
	shockingGrasp = "spell:shocking-grasp"
	frostTag      = "Deslocamento −3 m"
)

// newBeams is the party of the casters with Pensantus, a level 3 wizard, knowing the two cantrips, Shield and Acid Arrow.
func newBeams(t *testing.T) *armed {
	t.Helper()
	return newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil,
			[]string{rayOfFrost, shockingGrasp}, []string{shieldSpell, acidArrow}, []string{shieldSpell, acidArrow})
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil, nil)
	})
}

// beamFight is a theatre fight, Pensantus first, then Toren, Brisa, the Capitão and the Goblin.
func beamFight(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newBeams(t)
	e := a.hitFight(t)
	return a, e
}

// effectsOf are the lasting effects of the source on the combatant, as the master lists them.
func (a *armed) effectsOf(t *testing.T, e *playv1.Encounter, label, source string) []*playv1.LastingEffect {
	t.Helper()
	var out []*playv1.LastingEffect
	for _, ef := range a.effectsAs(t, a.master, e) {
		if ef.GetSourceKey() == source && slices.Contains(ef.GetTargetLabels(), label) {
			out = append(out, ef)
		}
	}
	return out
}

func (a *armed) wantEffects(t *testing.T, e *playv1.Encounter, when, label, source string, want int) {
	t.Helper()
	if got := len(a.effectsOf(t, e, label, source)); got != want {
		t.Errorf("%s: %s has %d effects of %s, want %d", when, label, got, source, want)
	}
}

// speedOf is the walking speed, in feet, that the effects leave the combatant now.
func (a *armed) speedOf(t *testing.T, label string) int32 {
	t.Helper()
	return byLabel(t, a.get(t, a.master), label).GetSpeedsNow().GetWalkDft() / 10
}

// wantSlowed wants the target with n Ray of Frost effects and the speed it reads.
func (a *armed) wantSlowed(t *testing.T, e *playv1.Encounter, when, label string, n int, speed int32) {
	t.Helper()
	a.wantEffects(t, e, when, label, rayOfFrost, n)
	if got := a.speedOf(t, label); got != speed {
		t.Errorf("%s: %s's speed = %d ft, want %d", when, label, got, speed)
	}
}

// anotherAction gives Pensantus the action back on the same turn, as Action Surge does.
func (a *armed) anotherAction(t *testing.T) {
	t.Helper()
	a.execSQL(t, `UPDATE combatants SET action_used = false, attacks_made = 0 WHERE id = $1`, a.id(t, "Pensantus"))
}

func TestARayOfFrostHitSlowsTheTargetUntilTheCastersNextTurn(t *testing.T) {
	t.Parallel()
	a, e := beamFight(t)
	const target = "Capitão Goblin"
	speed := a.speedOf(t, target)
	a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, target, d20(15))
	a.wantSlowed(t, e, "after the hit", target, 1, speed-10)
	for _, ef := range a.effectsOf(t, e, target, rayOfFrost) {
		if !slices.Contains(ef.GetTagsPt(), frostTag) {
			t.Errorf("the effect's tags = %v, want %q", ef.GetTagsPt(), frostTag)
		}
	}
	a.passTo(t, e, "Goblin") // the last turn before the caster's, the target's own turn passed
	a.wantSlowed(t, e, "before the caster's next turn", target, 1, speed-10)
	a.passTo(t, e, "Pensantus")
	a.wantSlowed(t, e, "at the start of the caster's next turn", target, 0, speed)
}

func TestAMissLeavesNoEffectAndTheNextHitDoes(t *testing.T) {
	t.Parallel()
	a, e := beamFight(t)
	const target = "Capitão Goblin"
	speed := a.speedOf(t, target)
	a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, target, d20(1))
	a.wantSlowed(t, e, "after a miss", target, 0, speed)
	e = a.nextTurn(t, e)
	a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, target, d20(15))
	a.wantSlowed(t, e, "after a hit", target, 1, speed-10)
}

func TestASecondRayOfFrostOnATargetDoesNotAddUp(t *testing.T) {
	t.Parallel()
	a, e := beamFight(t)
	const target = "Capitão Goblin"
	speed := a.speedOf(t, target)
	a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, target, d20(15))
	a.wantSlowed(t, e, "after the first ray", target, 1, speed-10)
	a.anotherAction(t)
	a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, target, d20(15))
	a.wantSlowed(t, e, "after the second ray", target, 1, speed-10)
}

func TestTheMasterDiscardingTheDamageKeepsTheHitsEffect(t *testing.T) {
	t.Parallel()
	a, e := beamFight(t)
	const target = "Goblin"
	speed := a.speedOf(t, target)
	hit := a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, target, d20(15)).GetPendingDamage()
	if hit.GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL {
		t.Fatalf("the hit = %v, want its damage still to roll", hit)
	}
	a.wantSlowed(t, e, "before the damage is rolled", target, 1, speed-10)
	if _, err := a.settle(t, a.master, e, hit.GetId(), false); err != nil {
		t.Fatalf("DiscardPendingDamage() error = %v", err)
	}
	a.wantSlowed(t, e, "after the damage is discarded", target, 1, speed-10)
}

func TestTheUndoOfAnAttackTakesTheHitsEffectAway(t *testing.T) {
	t.Parallel()
	a, e := beamFight(t)
	const target = "Capitão Goblin"
	w := newUndoWatch(t, a)
	w.run(t, "a Ray of Frost that hits", nil, func() {
		a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, target, d20(15))
		a.wantEffects(t, e, "after the hit", target, rayOfFrost, 1)
	})
	a.wantEffects(t, e, "after the undo", target, rayOfFrost, 0)
}
