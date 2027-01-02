package play

import (
	"cmp"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// undoStepKinds are the events whose step the message names even on a line of its own: no line's words say it.
var undoStepKinds = map[string]playv1.UndoStepKind{
	eventDamageRolled: playv1.UndoStepKind_UNDO_STEP_KIND_DAMAGE_ROLLED, eventDamageApplied: playv1.UndoStepKind_UNDO_STEP_KIND_DAMAGE_APPLIED,
	eventDamageDiscarded: playv1.UndoStepKind_UNDO_STEP_KIND_DAMAGE_DISCARDED, eventCombatantMoved: playv1.UndoStepKind_UNDO_STEP_KIND_MOVE,
	eventLegendarySaveAnswered: playv1.UndoStepKind_UNDO_STEP_KIND_LEGENDARY_SAVE_ANSWERED, eventReactionDeclined: playv1.UndoStepKind_UNDO_STEP_KIND_REACTION_DECLINED,
	eventTurnEnded: playv1.UndoStepKind_UNDO_STEP_KIND_TURN_ENDED, eventTurnPartEnded: playv1.UndoStepKind_UNDO_STEP_KIND_TURN_PART_ENDED,
}

// undoStepOf is the step the master's Desfazer of last takes back, nil when the line of last says it.
func undoStepOf(last playdb.ListRecentSessionEventsRow, entries []*logEntry) *playv1.UndoStep {
	ev, _ := readEvent(last.Payload) // this package wrote it
	kind := undoStepKinds[last.Kind]
	switch {
	case last.Kind == eventReactionDeclined && ev.OfferID != "":
		kind = playv1.UndoStepKind_UNDO_STEP_KIND_OPPORTUNITY_DECLINED
	case ev.Reaction != nil && ev.Reaction.Kind == string(reaction.MasterCheck): // its actor is no one who was asked
		kind = playv1.UndoStepKind_UNDO_STEP_KIND_OTHER
	case last.Kind == eventActionTaken && ev.Res != nil:
		kind = playv1.UndoStepKind_UNDO_STEP_KIND_RESOURCE_USED
	case last.Kind == eventConditionsSet && ev.ConcEnded != "" && !ev.CondSet:
		kind = playv1.UndoStepKind_UNDO_STEP_KIND_CONCENTRATION_ENDED
	}
	if kind == 0 && slices.ContainsFunc(entries, func(e *logEntry) bool { return e.id == last.ID }) {
		return nil
	}
	target, amount := ev.Target, ev.Amount
	if len(ev.Settled) > 1 { // one roll for several creatures names none, and says nothing of who took it at once
		target, amount, ev.Applied = "", ev.Total, false
	}
	return &playv1.UndoStep{
		Kind: cmp.Or(kind, playv1.UndoStepKind_UNDO_STEP_KIND_OTHER), ActorCombatantId: ev.Actor, TargetCombatantId: target,
		Amount: max(discardedAfter(last.Kind, entries, ev.Pending, amount), 0), AppliedAtOnce: ev.Applied, Heal: ev.Heal,
		NotRolled: last.Kind == eventDamageDiscarded && ev.PrevStatus != pendingRolled && ev.Amount == 0,
	}
}

// discardedAfter is the amount of the question about a discard: after the steps, as the card said it.
func discardedAfter(kind string, entries []*logEntry, pending string, amount int32) int32 {
	if kind != eventDamageDiscarded || len(entries) == 0 {
		return amount
	}
	return entries[0].rolls.afterOf(pending, amount)
}
