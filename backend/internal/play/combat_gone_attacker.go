package play

import (
	"context"
	"fmt"
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The attacker of a damage that waits may have left the fight: a creature the end of its caster's concentration takes away is
// dismissed, and its row stays whole. The hit was made, so its damage is rolled, applied and discarded as before.

// withAttackers is cs with the dismissed creatures that made one of the damages after them. Only who asks for the attacker of a
// damage reads it: in any other list a dismissed creature is not in the fight.
func withAttackers(ctx context.Context, q *playdb.Queries, encounterID string, cs []playdb.Combatant, damages ...playdb.PendingDamage) ([]playdb.Combatant, error) {
	gone := map[string]bool{}
	for _, p := range damages {
		if id := conv.OrZero(p.AttackerID); id != "" && !slices.ContainsFunc(cs, func(c playdb.Combatant) bool { return c.ID == id }) {
			gone[id] = true
		}
	}
	if len(gone) == 0 {
		return cs, nil
	}
	all, err := q.ListCombatantsWithDismissed(ctx, encounterID)
	if err != nil {
		return nil, fmt.Errorf("list the combatants that left: %w", err)
	}
	return slices.Concat(cs, slices.DeleteFunc(all, func(c playdb.Combatant) bool { return !gone[c.ID] })), nil
}

// attackerOf is who made the damage, in the fight or gone from it; the zero combatant for a damage with no attacker.
func attackerOf(ctx context.Context, c *combatTx, cs []playdb.Combatant, p playdb.PendingDamage) (playdb.Combatant, error) {
	all, err := withAttackers(ctx, c.q, c.enc.ID, cs, p)
	attacker, _ := combatantByID(all, conv.OrZero(p.AttackerID))
	return attacker, err
}

// mayRollFor refuses who may not roll the damage of the attacker. A creature that left is on nobody's page, so who does not
// play it is told that it is not there.
func (v combatViewer) mayRollFor(attacker playdb.Combatant) error {
	if attacker.ID == "" || !v.sees(attacker) || (attacker.Dismissed && !v.master && !v.owns(attacker)) {
		return errCombatantNotFound()
	}
	return v.mayAct(attacker)
}

// ownsGone says the attacker is a creature of who's, a player's character, that left the fight: its damages are listed with
// the character's own.
func ownsGone(who, attacker playdb.Combatant) bool {
	return attacker.Dismissed && who.Kind == kindPlayer && isCreature(attacker) && attacker.CharacterID == who.CharacterID
}
