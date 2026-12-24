package command

import (
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// What a commanded creature's turn offers: no standard action, feature, extra action or contest, and the actions of
// text of its entry.

// Own leaves in the options only what such a creature has: its attacks and jumps, and the actions of text, which are
// off once it acted.
func Own(opts *rulesv1.TurnOptions, texts []rules.ActionPlan, acted bool) {
	opts.StandardActions, opts.FeatureActions = nil, nil
	for _, t := range texts {
		o := &rulesv1.ActionOption{
			Action:  &rulesv1.Action{Key: t.Key, NamePt: t.NamePT, Economy: rulesv1.ActionEconomy_ACTION_ECONOMY_ACTION},
			Enabled: !acted, TextPt: t.Text,
		}
		if acted {
			o.Reason = &rulesv1.DisabledReason{Code: rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_DONE}
		}
		opts.StandardActions = append(opts.StandardActions, o)
	}
}

// AttackLeft says an attack of the options is still on: one action may be several attacks.
func AttackLeft(opts *rulesv1.TurnOptions) bool {
	return slices.ContainsFunc(opts.GetAttacks(), (*rulesv1.AttackOption).GetEnabled)
}

// Text is the action of text of the plans that has the key.
func Text(plans []rules.ActionPlan, key string) (rules.ActionPlan, bool) {
	i := slices.IndexFunc(plans, func(p rules.ActionPlan) bool { return p.Key == key })
	if i < 0 {
		return rules.ActionPlan{}, false
	}
	return plans[i], true
}

// Without takes from the answer of the turn options the extra action and the contests.
func Without(res *playv1.GetTurnOptionsResponse) {
	res.ExtraAction, res.ContestAttackOptions = nil, nil
}
