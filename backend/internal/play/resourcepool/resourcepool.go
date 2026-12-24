// Package resourcepool finds a combatant in the combat as the API says it and makes the empty target list of a resource's action.
package resourcepool

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// FindInEncounter finds a combatant in the combat as the caller sees it.
func FindInEncounter(e *playv1.Encounter, id string) (*playv1.Combatant, bool) {
	for _, c := range e.GetCombatants() {
		if c.GetId() == id {
			return c, true
		}
	}
	return nil, false
}

// ResourceList is the empty list of targets of an action.
func ResourceList(action string) *playv1.ResourceTargets {
	return &playv1.ResourceTargets{ActionKey: action}
}
