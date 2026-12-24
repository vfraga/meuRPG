// Package seat decides, over plain values, where a creature that its owner's bonus action commands (#874) stands in a
// combat. It has no initiative and no turn of its own: it sits right after its owner, its owner's part of the turn
// stands for its own, and when the owner is out of the fight the owner's place in the order does.
package seat

import "slices"

// Member is a combatant as the seat reads it.
type Member struct {
	ID    string
	Owner string // the character it is, or the one a creature belongs to
	// Commanded says its owner's bonus action commands it; Player that it is a player's character.
	Commanded, Player bool
	Down              bool // defeated: dead, or gone to 0 hit points for good
	Idle, Acting      bool // not in the running turn; in it, with its part not ended
}

// follows says m is a commanded creature of the player's character o.
func follows(m, o Member) bool { return m.Commanded && o.Player && o.Owner == m.Owner }

// AfterOwners is cs with every commanded creature right after its owner, those of one owner in the order they are in.
// A creature whose owner is not in cs stays where it is. It does not change cs.
func AfterOwners[T any](cs []T, of func(T) Member) []T {
	behind := map[string][]T{} // owner's combatant ID to its creatures
	moved := map[string]bool{}
	for _, c := range cs {
		m := of(c)
		for _, o := range cs {
			if follows(m, of(o)) {
				behind[of(o).ID], moved[m.ID] = append(behind[of(o).ID], c), true
				break
			}
		}
	}
	if len(moved) == 0 {
		return cs
	}
	out := make([]T, 0, len(cs))
	for _, c := range cs {
		if id := of(c).ID; !moved[id] {
			out = append(append(out, c), behind[id]...)
		}
	}
	return out
}

// Owner is the place in cs of the owner of the commanded creature m, -1 for none (or an m that is no such creature).
func Owner[T any](cs []T, of func(T) Member, m Member) int {
	return slices.IndexFunc(cs, func(c T) bool { return follows(m, of(c)) })
}

// Followers are the commanded creatures that start and end the turn with the owners among ids.
func Followers[T any](cs []T, of func(T) Member, ids []string) []string {
	var out []string
	for _, c := range cs {
		m := of(c)
		if i := Owner(cs, of, m); !m.Down && i >= 0 && slices.Contains(ids, of(cs[i]).ID) {
			out = append(out, m.ID)
		}
	}
	return out
}

// Joiners are the commanded creatures that are not in the turn and whose owner's part runs: they are in it at once
// (a creature acts on the turn it is made).
func Joiners[T any](cs []T, of func(T) Member) []string {
	var out []string
	for _, c := range cs {
		m := of(c)
		if i := Owner(cs, of, m); m.Idle && !m.Down && i >= 0 && of(cs[i]).Acting {
			out = append(out, m.ID)
		}
	}
	return out
}

// Passing is a creature whose owner's place the order passes; Wrapped says that place is past the end of the order,
// in the next round.
type Passing struct {
	ID      string
	Wrapped bool
}

// Passed are the commanded creatures of owners out of the fight (gone or dead) whose place the order passes as the turn
// goes from the group of current to the group of next, that group included. runs are the groups of the order; a current
// in none of them ("" at the start) passes from the first.
func Passed[T any](runs [][]T, of func(T) Member, current, next string) []Passing {
	all := slices.Concat(runs...)
	holds := func(g []T, id string) bool { return slices.ContainsFunc(g, func(c T) bool { return of(c).ID == id }) }
	start := slices.IndexFunc(runs, func(g []T) bool { return holds(g, current) })
	var out []Passing
	for step := 1; step <= len(runs); step++ {
		i := start + step
		if start < 0 {
			i = step - 1
		}
		wrapped := i >= len(runs)
		run := runs[i%len(runs)]
		for _, c := range run {
			m := of(c)
			if o := Owner(all, of, m); m.Commanded && !m.Down && (o < 0 || of(all[o]).Down) {
				out = append(out, Passing{ID: m.ID, Wrapped: wrapped})
			}
		}
		if holds(run, next) {
			break
		}
	}
	return out
}

// IDs are the creatures of passed.
func IDs(passed []Passing) []string {
	var ids []string
	for _, p := range passed {
		ids = append(ids, p.ID)
	}
	return ids
}
