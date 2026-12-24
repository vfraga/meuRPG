package play

import (
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/space"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// What the master hides from the players reaches them through no channel (RN-10), the sources
// of a roll included: a condition or a bonus that comes from an effect the master turned
// invisible to the players reads "Outra fonte".

// hiddenConditionsOf are the conditions a combatant carries only because of effects the master
// hides from the players.
func hiddenConditionsOf(states map[string][]playdb.CombatantState, c playdb.Combatant) []string {
	var hidden, shown []string
	for _, st := range effectsOn(states, c.ID) {
		if st.PlayerVisible {
			shown = append(shown, st.ConditionKeys...)
		} else {
			hidden = append(hidden, st.ConditionKeys...)
		}
	}
	return onlyHidden(hidden, append(shown, manualConditions(c)...))
}

// onlyHidden are the conditions that only hidden sources give: one a visible source gives too is read by its name.
func onlyHidden(hidden, shown []string) []string {
	return slices.DeleteFunc(hidden, func(k string) bool { return slices.Contains(shown, k) })
}

// manualConditions are the conditions the master set by hand.
func manualConditions(c playdb.Combatant) []string {
	return slices.DeleteFunc(slices.Clone(c.Conditions), func(k string) bool { return slices.Contains(c.EffectConditions, k) })
}

// hasHiddenEffect says a combatant carries an effect of the key that the master hides.
func hasHiddenEffect(states map[string][]playdb.CombatantState, id string) bool {
	return slices.ContainsFunc(effectsOn(states, id), func(st playdb.CombatantState) bool { return !st.PlayerVisible })
}

// hasUnreadEffect says a combatant carries an effect the viewer may not read: one the master hides, or one only
// the creature's player reads when the viewer is not that player.
func hasUnreadEffect(states map[string][]playdb.CombatantState, c playdb.Combatant, v combatViewer) bool {
	return slices.ContainsFunc(effectsOn(states, c.ID), func(st playdb.CombatantState) bool {
		return !st.PlayerVisible || (st.Audience == audienceOwner && !v.owns(c))
	})
}

// readsEffect says the viewer reads an effect row on the combatant it is on: the master always; its
// own player when the master leaves it visible; the others when it is visible to everyone and they see
// the combatant. What the master hides is his alone, the target's player included (RN-10).
func (v combatViewer) readsEffect(st playdb.CombatantState, on playdb.Combatant) bool {
	return v.master || (st.PlayerVisible && (v.owns(on) || (v.sees(on) && st.Audience == audienceAll)))
}

// hiddenToRoller says which sources of its own roll a combatant's player may not read the origin of: advantage.HideFor over the
// effects it carries, and a squeeze from a mount the master hides or unseen holds.
func hiddenToRoller(states map[string][]playdb.CombatantState, who playdb.Combatant, unseen map[string]bool) func(combat.Source) bool {
	veiled := space.VeiledFor(who.SpaceOff, who.MountedOnID, unseen)
	return advantage.Veiling(advantage.HideFor(hiddenConditionsOf(states, who), hasHiddenEffect(states, who.ID)), veiled, veiled)
}
