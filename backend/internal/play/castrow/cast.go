package castrow

import (
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// NonNil is t, never nil: what a cast keeps of its targets.
func NonNil(t []Target) []Target {
	if t == nil {
		return []Target{}
	}
	return t
}

// IndexOf is the place of the character among the targets, -1 for none.
func IndexOf(targets []Target, characterID string) int {
	return slices.IndexFunc(targets, func(t Target) bool { return t.ID == characterID })
}

// OwnVitals keeps the vitals a caller may read: the master reads every one, a
// player their own character's.
func OwnVitals(vitals []*playv1.CharacterVitals, master bool, userID string) []*playv1.CharacterVitals {
	if master {
		return vitals
	}
	var out []*playv1.CharacterVitals
	for _, v := range vitals {
		if v != nil && v.GetPlayerUserId() == userID {
			out = append(out, v)
		}
	}
	return out
}
