package command_test

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/command"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The order to a creature its owner's bonus action commands (#874).
func TestOrder(t *testing.T) {
	t.Parallel()
	const none = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED
	// ready is an owner on turn who can act, with the bonus action free, and a creature that can act, 30 ft of 60 away.
	ready := command.Owned{OwnerPresent: true, OwnerActs: true, OwnerAble: true, CreatureAble: true, Measured: true, DistanceFt: 30, RangeFt: 60}
	far := func(o *command.Owned) { o.DistanceFt = 65 }
	bonus := func(o *command.Owned) { o.BonusUsed = true }
	down := func(o *command.Owned) { o.OwnerDown = true }
	mute := func(o *command.Owned) { o.CreatureAble = false }
	done := func(o *command.Owned) { o.ActionUsed = true }
	told := func(o *command.Owned) { o.Commanded, o.BonusUsed = true, true }

	for name, tc := range map[string]struct {
		change []func(*command.Owned)
		action bool
		needs  bool
		code   rulesv1.DisabledReasonCode
	}{
		"the first thing needs the bonus action": {needs: true, code: none},
		"the first action needs it too":          {action: true, needs: true, code: none},
		"exactly at the distance":                {change: []func(*command.Owned){func(o *command.Owned) { o.DistanceFt = 60 }}, needs: true, code: none},
		"past the distance":                      {change: []func(*command.Owned){far}, code: rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_OUT_OF_RANGE},
		"no distance in the entry":               {change: []func(*command.Owned){far, func(o *command.Owned) { o.RangeFt = 0 }}, needs: true, code: none},
		"distance not measured":                  {change: []func(*command.Owned){far, func(o *command.Owned) { o.Measured = false }}, needs: true, code: none},
		"the bonus action is used":               {change: []func(*command.Owned){bonus, far}, code: rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_BONUS_ACTION_USED},
		"the owner is down":                      {change: []func(*command.Owned){down, bonus, far}, code: rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_OWNER_CANNOT_ACT},
		"the owner cannot act":                   {change: []func(*command.Owned){func(o *command.Owned) { o.OwnerAble = false }, bonus}, code: rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_OWNER_CANNOT_ACT},
		"the owner is not there":                 {change: []func(*command.Owned){func(o *command.Owned) { o.OwnerPresent = false }}, code: rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_OWNER_CANNOT_ACT},
		"not the owner's turn":                   {change: []func(*command.Owned){func(o *command.Owned) { o.OwnerActs = false }}, code: rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_NOT_YOUR_TURN},
		"the creature cannot act comes first":    {change: []func(*command.Owned){mute, down, bonus, far}, action: true, code: rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_INCAPACITATED},
		"commanded: a walk costs nothing":        {change: []func(*command.Owned){told, down, far}, code: none},
		"commanded: the first action is free":    {change: []func(*command.Owned){told}, action: true, code: none},
		"commanded: a walk after the action":     {change: []func(*command.Owned){told, done}, code: none},
		"commanded: no second action":            {change: []func(*command.Owned){told, done}, action: true, code: rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_DONE},
	} {
		o := ready
		for _, change := range tc.change {
			change(&o)
		}
		if needs, code := command.Order(o, tc.action); needs != tc.needs || code != tc.code {
			t.Errorf("%s: needs %v, code %v; want %v, %v", name, needs, code, tc.needs, tc.code)
		}
	}
}

// A second action is refused as the action used.
func TestOrderRefusalOfASecondAction(t *testing.T) {
	t.Parallel()
	reason, message, ok := command.OrderRefusal(rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_DONE)
	if !ok || reason != playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ACTION_USED || message == "" {
		t.Errorf("OrderRefusal(COMMAND_DONE) = %v, %q, %v", reason, message, ok)
	}
}

// One action may be several attacks: with the action taken the text is off, and the attacks say whether any is left.
func TestOwnAfterTheAction(t *testing.T) {
	t.Parallel()
	texts := []rules.ActionPlan{{Key: "a#b", NamePT: "B"}}
	for _, acted := range []bool{false, true} {
		opts := &rulesv1.TurnOptions{Attacks: []*rulesv1.AttackOption{{Enabled: true}}}
		command.Own(opts, texts, acted)
		got := opts.GetStandardActions()[0]
		done := got.GetReason().GetCode() == rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_DONE
		if got.GetEnabled() == acted || done != acted {
			t.Errorf("acted %v: text = %v", acted, got)
		}
		if !command.AttackLeft(opts) {
			t.Error("AttackLeft with an attack on = false")
		}
		opts.Attacks[0].Enabled = false
		if command.AttackLeft(opts) {
			t.Error("AttackLeft with no attack on = true")
		}
	}
}
