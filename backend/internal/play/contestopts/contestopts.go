// Package contestopts builds the contest side of a combatant's turn options (grapple, shove, Hide and Help) over plain
// values.
package contestopts

import (
	"math"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Special are the grapple and the shove over what was read of the combatant.
func Special(handless bool, reason *rulesv1.DisabledReason, left int, targets []*playv1.ContestTarget, roll *playv1.CheckOption, maneuvers []*playv1.ManeuverGrappleOption) []*playv1.ContestAttackOption {
	var out []*playv1.ContestAttackOption
	for _, kind := range []playv1.ContestAttackOptionKind{playv1.ContestAttackOptionKind_CONTEST_ATTACK_OPTION_KIND_GRAPPLE, playv1.ContestAttackOptionKind_CONTEST_ATTACK_OPTION_KIND_SHOVE} {
		if handless && kind == playv1.ContestAttackOptionKind_CONTEST_ATTACK_OPTION_KIND_GRAPPLE {
			continue // a beast form has no free hand to grapple; the shove needs none
		}
		opt := &playv1.ContestAttackOption{
			Kind: kind, ReplacesAttack: true, Enabled: reason == nil, Reason: reason, AttacksLeft: clamp32(left),
			Targets: targets, RollOption: roll,
		}
		if kind == playv1.ContestAttackOptionKind_CONTEST_ATTACK_OPTION_KIND_GRAPPLE {
			opt.Maneuvers = maneuvers
		}
		out = append(out, opt)
	}
	return out
}

// ActionOf is a standard or feature action as the contests list it.
func ActionOf(a *rulesv1.ActionOption) *playv1.ContestAction {
	return &playv1.ContestAction{Key: a.GetAction().GetKey(), Economy: a.GetAction().GetEconomy(), Enabled: a.GetEnabled(), Reason: a.GetReason()}
}

// Standard lists the standard Hide and Help of the turn options, under the keys of each.
func Standard(opts *rulesv1.TurnOptions, state *playv1.ContestTurnState, hide, help string) {
	for _, a := range opts.GetStandardActions() {
		switch a.GetAction().GetKey() {
		case hide:
			state.HideActions = append(state.HideActions, ActionOf(a))
		case help:
			state.HelpAction = ActionOf(a)
		}
	}
}

// clamp32 keeps a count within what the proto holds.
func clamp32(n int) int32 {
	return int32(min(max(n, 0), math.MaxInt32))
}
