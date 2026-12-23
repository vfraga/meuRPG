package combat

import (
	"maps"
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// RoutineAttackKey marks an action that a step of a Multiattack with no attack roll took first (a Frightful Presence): the
// routine's attacks are all still to make. Like ContestAttackKey it is no attack of the sheet.
const RoutineAttackKey = "special:multiattack"

// RoutineOpen says a step of a Multiattack can still be part of the turn's action: it is free, or the routine is what
// took it (its attacks or one of its other steps).
func RoutineOpen(turn TurnState) bool {
	return !turn.ActionUsed || turn.AttacksMade > 0 || turn.LastAttackKey == RoutineAttackKey
}

// A turn's Multiattack fits one routine of the stat block. An entry of a routine whose action has an attack roll is an
// attack (whatever its kind says), one whose action has none is a step, and one that is no action of the block (a spell)
// is neither and gives nothing.

// routine is one way a Multiattack goes: how many times it takes each step and how many attacks it makes.
type routine struct {
	steps   map[string]int
	attacks int
}

// routinesOf reads the routines of every Multiattack of the plan.
func routinesOf(plan *rules.MonsterPlan) []routine {
	var out []routine
	for _, a := range plan.Actions {
		for _, entries := range a.Routines {
			out = append(out, routineOf(plan, entries))
		}
	}
	return out
}

func routineOf(plan *rules.MonsterPlan, entries []rules.MultiattackStep) routine {
	r := routine{steps: map[string]int{}}
	for _, e := range entries {
		action, ok := plan.Action(e.ActionKey)
		switch {
		case !ok:
		case action.Attack != nil:
			r.attacks += max(e.Count, 1)
		default:
			r.steps[e.ActionKey] += max(e.Count, 1)
		}
	}
	return r
}

// takenSteps keeps of the actions taken those that are a step of some routine.
func takenSteps(routines []routine, taken map[string]int) map[string]int {
	out := map[string]int{}
	for key, times := range taken {
		if times > 0 && slices.ContainsFunc(routines, func(r routine) bool { return r.steps[key] > 0 }) {
			out[key] = times
		}
	}
	return out
}

// holds says the routine takes every step at least as many times as asked.
func (r routine) holds(steps map[string]int) bool {
	for key, times := range steps {
		if r.steps[key] < times {
			return false
		}
	}
	return true
}

// names says the routine has every step, however many times.
func (r routine) names(steps map[string]int) bool {
	for key := range steps {
		if r.steps[key] == 0 {
			return false
		}
	}
	return true
}

func mostAttacks(routines []routine) int {
	most := 0
	for _, r := range routines {
		most = max(most, r.attacks)
	}
	return most
}

// mostTimes is the most times a routine takes the step.
func mostTimes(routines []routine, key string) int {
	most := 0
	for _, r := range routines {
		most = max(most, r.steps[key])
	}
	return most
}

// StepAllowed says the turn may take the stat block action as a step of its Multiattack: some routine has room for it
// beside the steps already taken and holds at least the attacks already made. taken counts the stat block actions the
// turn used, by key.
func StepAllowed(plan *rules.MonsterPlan, taken map[string]int, key string, attacks int) bool {
	routines := routinesOf(plan)
	want := maps.Clone(taken)
	if want == nil {
		want = map[string]int{}
	}
	want[key]++
	want = takenSteps(routines, want)
	return want[key] > 0 && slices.ContainsFunc(routines, func(r routine) bool { return r.attacks >= attacks && r.holds(want) })
}

// AttacksReplaced is how many attacks of the Attack action the steps of the turn took the place of: what the routines
// that have every step taken make fewer than the routine with the most.
func AttacksReplaced(plan *rules.MonsterPlan, taken map[string]int) int {
	routines := routinesOf(plan)
	steps := takenSteps(routines, taken)
	for key, times := range steps { // one confirmed past every routine gives no attack back
		steps[key] = min(times, mostTimes(routines, key))
	}
	named := slices.DeleteFunc(slices.Clone(routines), func(r routine) bool { return !r.holds(steps) })
	if len(named) == 0 { // steps of two routines, one of them confirmed: the routines that have them all
		named = slices.DeleteFunc(slices.Clone(routines), func(r routine) bool { return !r.names(steps) })
	}
	if len(steps) == 0 || len(named) == 0 {
		return 0
	}
	return mostAttacks(routines) - mostAttacks(named)
}

// UnevenRoutines says some routine of the creature makes fewer attacks than another, so that a step may take the place
// of one.
func UnevenRoutines(plan *rules.MonsterPlan) bool {
	routines := routinesOf(plan)
	return slices.ContainsFunc(routines, func(r routine) bool { return r.attacks < mostAttacks(routines) })
}
