package play

import (
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/riders"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// What the undo reads of the events of a hit that does more than its damage: the answer to a feature's offer and the
// damage of a second creature.

// undoableRiderAnswer says a hit_rider event is the answer to a feature's offer that reached no area, or keeps what the
// area did: the monk's, a creature's and the line of a spell's hit effect are not undone by themselves.
func undoableRiderAnswer(payload []byte) bool {
	ev, ok := featureAnswer(payload)
	return ok && (!ev.Rider.Area || ev.ZoneMove != nil)
}

// featureAnswer reads a hit_rider event that is the answer to a feature's offer, an action of its own.
func featureAnswer(payload []byte) (actionEvent, bool) {
	ev, err := readEvent(payload)
	return ev, err == nil && ev.Key == riders.Feature && ev.Rider != nil && ev.Rider.RiderID != ""
}

// startsAction says the event is an action's own, so what is older than it is not a newer action's change.
func startsAction(e playdb.ListRecentSessionEventsRow) bool {
	// Of these, an undo takes back a used Hellish Rebuke, and the answer to a window of a held action that is a pass or a
	// Counterspell. Cutting Words, its passes too, and every use with no undo of its own close the chain.
	if e.Kind == eventReactionAnswered {
		ev, err := readEvent(e.Payload)
		if err != nil || ev.Reaction == nil {
			return false
		}
		re := ev.Reaction
		if re.Used && re.Kind == string(reaction.HellishRebukeKind) {
			return true
		}
		held := re.Window != "" && re.Group != "" && re.Kind != string(reaction.CuttingWords)
		return held && (!re.Used || re.Kind == string(reaction.CounterspellKind))
	}
	if e.Kind != eventHitRider {
		return slices.Contains(undoableKinds, e.Kind)
	}
	_, ok := featureAnswer(e.Payload)
	return ok
}

// pendingsOf is the damages of an event: the hit's and, when there is one, the second creature's. A concentration a damage
// ended is filed under the damage that ended it.
func pendingsOf(ev actionEvent) []string {
	if ev.Second == nil {
		return []string{ev.Pending}
	}
	return []string{ev.Pending, ev.Second.Pending}
}
