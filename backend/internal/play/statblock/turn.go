package statblock

import (
	"encoding/json"
	"fmt"
	"slices"
)

// The kinds of the combat's events TakenInTurn reads (play names them the same).
const (
	eventCombatBegun  = "combat_begun"
	eventTurnEnded    = "turn_ended"
	eventActionUndone = "action_undone"
	eventSpellCast    = "spell_cast"
)

// takenEvent is what TakenInTurn reads of an event.
type takenEvent struct {
	Actor      string          `json:"combatant_id"`
	Key        string          `json:"key"`
	Act        json.RawMessage `json:"creature_action"`
	Undone     string          `json:"undone_id"`
	UndoneAlso []string        `json:"undone_also"`
}

// TakenInTurn counts, by key, the stat block actions that are no attack roll the combatant used in the turn that is on:
// since the latest start of a turn, the undone ones left out. event gives the combat's i-th event of n, newest first.
func TakenInTurn(n int, event func(i int) (id, kind string, payload []byte), actorID string) (map[string]int, error) {
	taken, undone := map[string]int{}, []string{}
	for i := range n {
		id, kind, payload := event(i)
		if kind == eventTurnEnded || kind == eventCombatBegun {
			break
		}
		if kind != eventActionUndone && kind != eventSpellCast {
			continue
		}
		var ev takenEvent
		if err := json.Unmarshal(payload, &ev); err != nil {
			return nil, fmt.Errorf("read an event payload: %w", err)
		}
		switch {
		case kind == eventActionUndone:
			undone = append(append(undone, ev.Undone), ev.UndoneAlso...)
		case ev.Act != nil && ev.Actor == actorID && !slices.Contains(undone, id):
			taken[ev.Key]++
		}
	}
	return taken, nil
}
