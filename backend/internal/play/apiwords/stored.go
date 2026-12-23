package apiwords

import playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"

// The stored words of a combatant's state, of a favor pass and of a contest.
const (
	StateRage               = "rage"
	StateMark               = "hunters_mark_target"
	StateDodging            = "dodging"
	StateReckless           = "reckless"
	StateTable              = "table"
	PassPending             = "pending"
	PassAccepted            = "accepted"
	PassRefused             = "refused"
	PassCanceled            = "canceled"
	ContestAwaitingDefender = "awaiting_defender"
	ContestAwaitingOutcome  = "awaiting_outcome"
	ContestResolved         = "resolved"
	ContestClosed           = "closed"
)

// StateKind is the API's kind of a combatant's state.
func StateKind(kind string) playv1.CombatantStateKind {
	switch kind {
	case StateRage:
		return playv1.CombatantStateKind_COMBATANT_STATE_KIND_RAGE
	case StateMark:
		return playv1.CombatantStateKind_COMBATANT_STATE_KIND_HUNTERS_MARK_TARGET
	case StateDodging:
		return playv1.CombatantStateKind_COMBATANT_STATE_KIND_DODGING
	case StateReckless:
		return playv1.CombatantStateKind_COMBATANT_STATE_KIND_RECKLESS
	case StateTable:
		return playv1.CombatantStateKind_COMBATANT_STATE_KIND_TABLE
	}
	return playv1.CombatantStateKind_COMBATANT_STATE_KIND_UNSPECIFIED
}

// PassStatus is the API's status of a favor pass.
func PassStatus(status string) playv1.FavorPassStatus {
	switch status {
	case PassPending:
		return playv1.FavorPassStatus_FAVOR_PASS_STATUS_PENDING
	case PassAccepted:
		return playv1.FavorPassStatus_FAVOR_PASS_STATUS_ACCEPTED
	case PassRefused:
		return playv1.FavorPassStatus_FAVOR_PASS_STATUS_REFUSED
	case PassCanceled:
		return playv1.FavorPassStatus_FAVOR_PASS_STATUS_CANCELED
	}
	return playv1.FavorPassStatus_FAVOR_PASS_STATUS_UNSPECIFIED
}

// ContestStatus is the API's status of a contest.
func ContestStatus(s string) playv1.ContestStatus {
	switch s {
	case ContestAwaitingDefender:
		return playv1.ContestStatus_CONTEST_STATUS_AWAITING_DEFENDER
	case ContestAwaitingOutcome:
		return playv1.ContestStatus_CONTEST_STATUS_AWAITING_OUTCOME
	case ContestResolved:
		return playv1.ContestStatus_CONTEST_STATUS_RESOLVED
	case ContestClosed:
		return playv1.ContestStatus_CONTEST_STATUS_CLOSED
	}
	return playv1.ContestStatus_CONTEST_STATUS_UNSPECIFIED
}

// StateLabelPT is a state's name on the screen: "Em fúria", "Esquivando", "Marcado" and "Ataque descuidado" are screen
// labels, not entries of names_pt.json.
func StateLabelPT(kind string) string {
	switch kind {
	case StateRage:
		return "Em fúria"
	case StateDodging:
		return "Esquivando"
	case StateMark:
		return "Marcado"
	case StateReckless:
		return "Ataque descuidado"
	}
	return ""
}
