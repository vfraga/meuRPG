// Package conditions adds conditions to a combatant's list and takes them off it.
package conditions

import "slices"

// With adds the conditions the list does not have, and returns the new list and the ones it added.
func With(have, add []string) (all, added []string) {
	all = slices.Clone(have)
	for _, key := range add {
		if !slices.Contains(all, key) {
			all, added = append(all, key), append(added, key)
		}
	}
	return all, added
}

// Without takes the conditions away from the list.
func Without(have, remove []string) []string {
	return slices.DeleteFunc(slices.Clone(have), func(k string) bool { return slices.Contains(remove, k) })
}
