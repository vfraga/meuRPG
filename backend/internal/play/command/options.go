package command

import (
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// GateReason is the reason a gate code gives for a disabled option, nil when the combatant can act.
func GateReason(code rulesv1.DisabledReasonCode) *rulesv1.DisabledReason {
	if code == rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED {
		return nil
	}
	return &rulesv1.DisabledReason{Code: code}
}
