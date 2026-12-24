// Package command decides, over plain values, when a creature may do what its owner gives it: a creature its
// owner's bonus action commands (owner.go), and the familiar of a warlock with the Pact of the Chain, which attacks
// only as one attack of the Attack action that the warlock gives up (SRD 5.1, "Pact of the Chain").
package command

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// Warlock is the turn of the familiar's warlock, as the decision reads it. The zero value is a warlock who is not
// in the combat.
type Warlock struct {
	OnTurn bool // in the running turn, the warlock's part of it not ended
	Able   bool // nothing keeps the warlock from acting: down, incapacitated, surprised, defeated
	// PerAction is the attacks of the warlock's Attack action, Turn what the turn spent of them.
	PerAction int
	Turn      combat.TurnState
	Cantrip   bool // the last attack was a cantrip's: the action was not the Attack action
}

const allowed = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED

// Familiar says whether the familiar's warlock may give up an attack to it now: UNSPECIFIED when it may, else why
// not. The warlock is on turn, able to act, and has the action free or an attack of the Attack action left; the
// familiar's reaction is free, and no effect takes its reactions away (noReaction), which answers as a used one.
func Familiar(reactionUsed, noReaction bool, w Warlock) rulesv1.DisabledReasonCode {
	switch {
	case reactionUsed, noReaction:
		return rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_REACTION_USED
	case !w.OnTurn:
		return rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_FAMILIAR_NOT_OWNER_TURN
	case !w.Able, w.Cantrip, combat.AttacksLeft(w.PerAction, w.Turn) == 0:
		return rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_FAMILIAR_NO_ATTACK_LEFT
	}
	return allowed
}

// Refusal is the blocked reason and the message of a code of Familiar, false for any other code. The message says
// nothing of the warlock a reader may not see.
func Refusal(code rulesv1.DisabledReasonCode) (playv1.EncounterBlockedReason, string, bool) {
	switch code {
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_REACTION_USED:
		return playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_USED, "the reaction is used", true
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_FAMILIAR_NOT_OWNER_TURN:
		return playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FAMILIAR_NOT_OWNER_TURN, "the familiar attacks only on its warlock's turn", true
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_FAMILIAR_NO_ATTACK_LEFT:
		return playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FAMILIAR_NO_ATTACK_LEFT, "there is no attack to give up to the familiar", true
	}
	return 0, "", false
}

// Offer sets the familiar's attacks of its turn options to what Familiar answered.
func Offer(opts *rulesv1.TurnOptions, code rulesv1.DisabledReasonCode) {
	for _, a := range opts.GetAttacks() {
		a.Enabled, a.Reason = code == allowed, nil
		if code != allowed {
			a.Reason = &rulesv1.DisabledReason{Code: code}
		}
	}
}

// Given is what a familiar's attack took from its warlock, kept on the attack's event: the undo puts it back and the
// log names the warlock to who sees them.
type Given struct {
	Warlock string `json:"warlock"`
	Hidden  bool   `json:"hidden,omitempty"` // the warlock was hidden when the attack was made
	// Action, Attacks and Key are the warlock's action, attacks made and attack of the action before.
	Action  bool   `json:"action,omitempty"`
	Attacks int32  `json:"attacks,omitempty"`
	Key     string `json:"key,omitempty"`
}

// Of is the warlock who gave up the attack and whether they were hidden then; "" for an attack nobody gave up.
func (g *Given) Of() (warlock string, hidden bool) {
	if g == nil {
		return "", false
	}
	return g.Warlock, g.Hidden
}
