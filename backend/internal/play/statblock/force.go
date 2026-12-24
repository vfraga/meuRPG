package statblock

import (
	"slices"

	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/reach"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The damage figure in force (#1034): the master's choice (the grip of an attack, the enlarged size or the form of a
// creature), else the app's pick (a swarm at half of its hit points, the thrown figure past the melee reach), else the
// one listed first. The choices are kept as entries of a list on the combatant: "enlarged",
// "small_or_medium_form" and "two_hands:<action key>".

// State is what the figure in force depends on besides the stat block: the choices kept, whether the hit points are at
// or below half of the maximum (temporary ones left out) and whether the attack is made at range, past its melee reach
// on a map.
type State struct {
	Chosen          []string
	HalfHP, AtRange bool
}

// entryOf is the entry that keeps a choice of the action's second figure, "" for a figure nobody chooses.
func entryOf(plan rules.ActionPlan) string {
	switch other := plan.Figures.Other; {
	case other == nil:
		return ""
	case other.Kind == rules.FigureTwoHands:
		return other.Kind + ":" + plan.Key
	case other.Kind == rules.FigureEnlarged, other.Kind == rules.FigureSmallOrMediumForm:
		return other.Kind
	}
	return ""
}

// hasDice says the attack rolls the dice and the type the stat block gives: one the master changed has no other figure.
func hasDice(at link.Attack, plan rules.ActionPlan) bool {
	if plan.Figures.Other == nil || len(plan.Damage) == 0 {
		return false
	}
	d := plan.Damage[0]
	return at.DamageType == d.TypeKey && at.DiceCount == d.Dice.Count && at.DiceSides == d.Dice.Sides && at.DiceBonus == d.Dice.Bonus
}

// Choose keeps the master's choice of the figure for the attack and answers the new list, or false for a figure the
// attack has not to choose.
func Choose(plan rules.ActionPlan, at link.Attack, chosen []string, figure rulesv1.DamageFigureKind) ([]string, bool) {
	entry := entryOf(plan)
	if entry == "" || !hasDice(at, plan) || (figure != 0 && figure != figureKinds[plan.Figures.Other.Kind]) {
		return chosen, false
	}
	out := slices.DeleteFunc(slices.Clone(chosen), func(e string) bool { return e == entry })
	if figure != 0 {
		out = append(out, entry)
	}
	if out == nil {
		out = []string{}
	}
	return out, true
}

// AtRange says an attack of a thrown weapon is made past its melee reach, at the distance given.
func AtRange(at link.Attack, distFt int) bool {
	melee := reach.AttackMelee(at)
	return at.Melee && max(at.RangeFt, at.LongRangeFt) > melee && distFt > melee
}

// inForce says the second figure of the action is the one the attack rolls.
func inForce(plan rules.ActionPlan, st State) bool {
	switch plan.Figures.Other.Kind {
	case rules.FigureHalfHitPoints:
		return st.HalfHP
	case rules.FigureThrown:
		return st.AtRange
	case rules.FigureTwoHands: // the text gives the grip's figure for a melee attack alone
		return !st.AtRange && slices.Contains(st.Chosen, entryOf(plan))
	}
	return slices.Contains(st.Chosen, entryOf(plan))
}

// InForce gives the attack the dice of the figure in force and answers its kind, UNSPECIFIED when it rolls the first.
func InForce(plan rules.ActionPlan, at link.Attack, st State) (link.Attack, string) {
	if !hasDice(at, plan) || !inForce(plan, st) {
		return at, ""
	}
	other := plan.Figures.Other
	at.DiceCount, at.DiceSides, at.DiceBonus = other.Dice.Count, other.Dice.Sides, other.Dice.Bonus
	return at, other.Kind
}

// FigureKind is the kind of a figure as the messages say it, UNSPECIFIED for "".
func FigureKind(kind string) rulesv1.DamageFigureKind { return figureKinds[kind] }
