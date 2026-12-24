package command

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The order to a creature its owner's bonus action commands (#874): the first thing it does on its owner's turn, a
// walk or an action, spends the owner's bonus action; after it the creature walks as its speed allows and takes one
// action.

// Owned is what an order to such a creature is decided by.
type Owned struct {
	// OwnerPresent says the owner is in the fight; OwnerActs that the owner's part of the running turn is on (the
	// creature's own goes with it); OwnerAble that nothing keeps the owner from acting; OwnerDown that the owner fell.
	OwnerPresent, OwnerActs, OwnerAble, OwnerDown bool
	// BonusUsed is the owner's bonus action.
	BonusUsed bool
	// CreatureAble says nothing keeps the creature from acting; Commanded that the order was given in this turn;
	// ActionUsed that the creature took its action.
	CreatureAble, Commanded, ActionUsed bool
	// Measured says the distance between the two is known (a map, and both on it). RangeFt is the most the order
	// reaches, 0 for no limit.
	Measured            bool
	DistanceFt, RangeFt int32
}

// PastFt is how many feet the creature is past the distance its order reaches, 0 within it, with no limit or when
// nothing is measured.
func (o Owned) PastFt() int32 {
	if !o.Measured || o.RangeFt <= 0 {
		return 0
	}
	return max(o.DistanceFt-o.RangeFt, 0)
}

// Order says whether the creature may walk (action false) or act (action true) now, and why not. needsBonus says the
// call is the order itself, which spends the owner's bonus action.
func Order(o Owned, action bool) (needsBonus bool, code rulesv1.DisabledReasonCode) {
	switch {
	case !o.OwnerActs:
		return false, rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_NOT_YOUR_TURN
	case !o.CreatureAble:
		return false, rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_INCAPACITATED
	case action && o.ActionUsed:
		return false, rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_DONE
	case o.Commanded:
		return false, allowed
	case !o.OwnerPresent, !o.OwnerAble, o.OwnerDown:
		return false, rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_OWNER_CANNOT_ACT
	case o.BonusUsed:
		return false, rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_BONUS_ACTION_USED
	case o.PastFt() > 0:
		return false, rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_OUT_OF_RANGE
	}
	return true, allowed
}

// Block is why no order can be given now: Order of a walk, and COMMAND_DONE when the creature took its action and
// has no movement left.
func Block(o Owned, canMove bool) rulesv1.DisabledReasonCode {
	_, code := Order(o, false)
	if code == allowed && o.Commanded && o.ActionUsed && !canMove {
		return rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_DONE
	}
	return code
}

// Masters says the code is a rule the master goes past with a warning: the spent bonus action and the distance.
func Masters(code rulesv1.DisabledReasonCode) bool {
	return code == rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_BONUS_ACTION_USED ||
		code == rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_OUT_OF_RANGE
}

// OrderRefusal is the blocked reason and the message of a code of Order, false for any other code.
func OrderRefusal(code rulesv1.DisabledReasonCode) (playv1.EncounterBlockedReason, string, bool) {
	switch code {
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_NOT_YOUR_TURN:
		return playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_YOUR_TURN, "it is not the owner's turn", true
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_INCAPACITATED:
		return playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_CANNOT_ACT, "the creature cannot act now", true
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_OWNER_CANNOT_ACT:
		return playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_COMMAND_OWNER_CANNOT_ACT, "the owner cannot give the order now", true
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_BONUS_ACTION_USED:
		return playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_BONUS_ACTION_USED, "the owner's bonus action of this turn is used", true
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_OUT_OF_RANGE:
		return playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_COMMAND_OUT_OF_RANGE, "the creature is too far from its owner", true
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_DONE:
		return playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ACTION_USED, "the creature took its action of this turn", true
	}
	return 0, "", false
}

// Told is what an act of a commanded creature found, kept on its event: the undo puts exactly these back.
type Told struct {
	Owner     string `json:"owner"`
	Bonus     bool   `json:"bonus,omitempty"`     // the owner's bonus action before
	Commanded bool   `json:"commanded,omitempty"` // the creature was already commanded before
}
