package statblock

import (
	"slices"
	"testing"

	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// sheetLine is the attack of the action as a sheet rolls it, the first figure.
func sheetLine(t *testing.T, action string) (rules.ActionPlan, link.Attack) {
	t.Helper()
	plan, ok := srd(t).MonsterActionPlan(action)
	if !ok {
		t.Fatalf("no action %s", action)
	}
	at := link.Attack{Melee: plan.Attack.Melee, ReachFt: plan.Attack.ReachFt, RangeFt: plan.Attack.RangeFt, LongRangeFt: plan.Attack.LongRangeFt}
	if len(plan.Damage) > 0 {
		d := plan.Damage[0]
		at.DamageType, at.DiceCount, at.DiceSides, at.DiceBonus = d.TypeKey, d.Dice.Count, d.Dice.Sides, d.Dice.Bonus
	}
	return plan, at
}

func TestForce_TheMastersChoiceIsKeptAndUndone(t *testing.T) {
	t.Parallel()
	plan, at := sheetLine(t, longsword)
	chosen, ok := Choose(plan, at, nil, two)
	if !ok || !slices.Equal(chosen, []string{"two_hands:" + longsword}) {
		t.Fatalf("choose two hands = %v, %v", chosen, ok)
	}
	if got, kind := InForce(plan, at, State{Chosen: chosen}); kind != rules.FigureTwoHands || got.DiceSides != 10 {
		t.Errorf("in force = %d sides, %q; want the two hands' d10", got.DiceSides, kind)
	}
	// Thrown past its reach the grip does not hold.
	if _, kind := InForce(plan, at, State{Chosen: chosen, AtRange: true}); kind != "" {
		t.Errorf("at range in force = %q", kind)
	}
	if back, ok := Choose(plan, at, chosen, first); !ok || len(back) != 0 {
		t.Errorf("back to the first = %v, %v", back, ok)
	}
}

func TestForce_OnlyAFigureTheAttackHas(t *testing.T) {
	t.Parallel()
	plan, at := sheetLine(t, longsword)
	if _, ok := Choose(plan, at, nil, rulesv1.DamageFigureKind_DAMAGE_FIGURE_KIND_ENLARGED); ok {
		t.Error("a longsword took the enlarged figure")
	}
	changed := at
	changed.DiceBonus++
	if _, ok := Choose(plan, changed, nil, two); ok {
		t.Error("an attack the master changed took a figure")
	}
	swarmPlan, bites := sheetLine(t, swarm)
	if _, ok := Choose(swarmPlan, bites, nil, rulesv1.DamageFigureKind_DAMAGE_FIGURE_KIND_HALF_HIT_POINTS); ok {
		t.Error("a swarm's half was chosen: it is the app's")
	}
	if _, kind := InForce(swarmPlan, bites, State{HalfHP: true}); kind != rules.FigureHalfHitPoints {
		t.Errorf("a half swarm = %q", kind)
	}
}

func TestForce_TheSizeHoldsForBothDuergarAttacks(t *testing.T) {
	t.Parallel()
	pick, pickAt := sheetLine(t, "monster:duergar#war-pick")
	chosen, ok := Choose(pick, pickAt, nil, rulesv1.DamageFigureKind_DAMAGE_FIGURE_KIND_ENLARGED)
	if !ok {
		t.Fatal("no enlarged pick")
	}
	spear, spearAt := sheetLine(t, "monster:duergar#javelin")
	if _, kind := InForce(spear, spearAt, State{Chosen: chosen}); kind != rules.FigureEnlarged {
		t.Errorf("the javelin = %q, want enlarged", kind)
	}
}

func TestForce_ThrownPastTheMeleeReach(t *testing.T) {
	t.Parallel()
	plan, at := sheetLine(t, javelin)
	if AtRange(at, 5) || !AtRange(at, 10) {
		t.Errorf("at range: 5 ft %v, 10 ft %v", AtRange(at, 5), AtRange(at, 10))
	}
	if got, kind := InForce(plan, at, State{AtRange: true}); kind != rules.FigureThrown || got.DiceCount != 1 {
		t.Errorf("thrown = %d dice, %q", got.DiceCount, kind)
	}
}
