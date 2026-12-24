package latejoin

import (
	"encoding/json"
	"fmt"
)

// Came is a combatant that got its initiative from a roll in a running fight. Ahead says its place was still to come
// in the round of the roll.
type Came struct {
	ID    string `json:"id"`
	Ahead bool   `json:"ahead,omitempty"`
}

// Mark is Came with the round of the roll. Whether the first turn has begun is judged from the places in the order.
type Mark struct {
	Came
	Round int32
}

// Marks reads the stored events of the rolls, newest first: by combatant, the newest one that gave it its initiative.
func Marks(events [][]byte) (map[string]Mark, error) {
	out := map[string]Mark{}
	for _, payload := range events {
		var ev struct {
			Round int32 `json:"round"`
			Kept
		}
		if err := json.Unmarshal(payload, &ev); err != nil {
			return nil, fmt.Errorf("read an initiative rolled in the fight: %w", err)
		}
		if ev.LateRoll != nil {
			ev.Came = ev.LateRoll.Came
		}
		for _, c := range ev.Came {
			if _, newer := out[c.ID]; !newer {
				out[c.ID] = Mark{Came: c, Round: ev.Round}
			}
		}
	}
	return out, nil
}

// When is when the first turn of one that rolled in a running fight comes: the numbers of the FirstTurn enum.
const (
	NoFirstTurn int32 = iota
	ThisRound
	NextRound
)

// First says when the first turn comes, in the round now running. mine is the place of its group in the order and turn
// that of the group on turn (-1 when nobody is); inTurn says it is in the turn that runs.
func (m Mark) First(round int32, mine, turn int, inTurn bool) int32 {
	first := m.Round
	if !m.Ahead {
		first++
	}
	switch {
	case inTurn || round > first:
		return NoFirstTurn
	case round < first:
		return NextRound
	case turn >= mine: // its place went by
		return NoFirstTurn
	}
	return ThisRound
}

// InTurns are the place of id's group in the order, that of the group on turn (-1 when nobody is) and id's member
// itself. seat reads a member's id and whether it is on turn; an id in no group has place 0 and the zero member.
func InTurns[T any](groups [][]T, id string, seat func(T) (string, bool)) (mine, turn int, who T) {
	turn = -1
	for i, group := range groups {
		for _, o := range group {
			member, onTurn := seat(o)
			if member == id {
				mine, who = i, o
			}
			if onTurn {
				turn = i
			}
		}
	}
	return mine, turn, who
}
