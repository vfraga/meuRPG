// Package latejoin is what the undo of a fight that was already running keeps (#1625): of a character that came into
// it, and of the initiative rolled there. It is plain values, stored in the event's payload.
package latejoin

import (
	"slices"
	"time"
)

// Kept is what an event keeps of a fight that was already running.
type Kept struct {
	LateJoin *Entry `json:"late_join,omitempty"`
	LateRoll *Roll  `json:"late_roll,omitempty"`
	// Came is Roll.Came of a roll that started a turn: that one is not undone, so it keeps no LateRoll.
	Came []Came `json:"came,omitempty"`
}

// Store puts into the event of an initiative what is kept of it, with the round now running.
func (r *Roll) Store(ev map[string]any, round int32, started bool) {
	ev["round"] = round
	switch {
	case !started:
		ev["late_roll"] = r
	case len(r.Came) > 0:
		ev["came"] = r.Came
	}
}

// CameLate says a combatant was created after the fight started: the setup's are older.
func CameLate(created time.Time, started *time.Time) bool {
	return started != nil && created.After(*started)
}

// Entry is what the undo of an entry needs: who came in, the order as it was and the familiar's sights the entry ended.
type Entry struct {
	Added  []string `json:"added"`
	Order  []Place  `json:"order"`
	Sights []Sight  `json:"sights,omitempty"`
}

// Place is a combatant's place in the order.
type Place struct {
	ID    string `json:"id"`
	Index int32  `json:"index"`
	Tie   bool   `json:"tie,omitempty"`
}

// Sight is the sight through a familiar a character had before it came in (MR-036).
type Sight struct {
	Character string   `json:"character_id"`
	Creature  string   `json:"creature_id"`
	InCombat  bool     `json:"in_combat,omitempty"`
	Given     []string `json:"conditions_given,omitempty"`
}

// Roll is what the undo of an initiative needs: every combatant's columns as they were (the roll moves the order, and
// a mount may take its rider's) and the uses the roll spent or gave back.
type Roll struct {
	Rows []Row `json:"rows"`
	// Character and Used are the roller's character and the uses of its resources before the roll.
	Character string           `json:"character_id,omitempty"`
	Used      map[string]int32 `json:"used,omitempty"`
	// Came is who got its initiative from the roll: not for the undo, for what is read of its first turn.
	Came []Came `json:"came,omitempty"`
}

// Row is the columns of a combatant a roll may change.
type Row struct {
	Place
	Initiative *int32  `json:"initiative,omitempty"`
	Face       *int32  `json:"face,omitempty"`
	CountedAs  *int32  `json:"counted_as,omitempty"`
	CountedBy  string  `json:"counted_by,omitempty"`
	Bonus      int32   `json:"bonus"`
	Prior      []byte  `json:"prior,omitempty"`
	DieSides   *int32  `json:"die_sides,omitempty"`
	DieFrom    *string `json:"die_from,omitempty"`
	DieExpires *int32  `json:"die_expires,omitempty"`
}

// GiveBack is how many uses to spend of a resource with used uses now to have it as before the roll: negative gives
// back. It is 0 for a resource the roll did not read.
func (r Roll) GiveBack(key string, used int32) int32 {
	before, ok := r.Used[key]
	if !ok {
		return 0
	}
	return before - used
}

// Lines are the ids of the events, newest first, that say one of the entry's combatants came in: the older events of
// the entry that the undo takes back with it. A row has its event's id and, when it says somebody came in, who.
func (e Entry) Lines(rows []Line) []string {
	var ids []string
	for _, r := range rows {
		if r.Joined && slices.Contains(e.Added, r.Actor) {
			ids = append(ids, r.ID)
		}
	}
	return ids
}

// Line is an event as Lines reads it.
type Line struct {
	ID, Actor string
	Joined    bool
}
