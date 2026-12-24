package play

import (
	"context"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/mount"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// What a controlled mount does (SRD 5.1, "Mounted Combat"): while it carries a rider it acts as the rider directs and can take only the
// Dash, Disengage and Dodge actions. Every action of the combat goes through mustActNow, which refuses the others; TakeAction knows the
// action it is asked for and lets the three through. A reaction is not an action: it stays free (mustReactNow does not ask). The movement
// is the mount's own, on its own counter. An independent mount, or a controlled one with no rider, acts as any creature does.

// mountActionAllowed says the action is one a controlled mount that carries a rider takes.
func mountActionAllowed(key string) bool {
	return key == actionDash || key == actionDisengage || key == actionDodge
}

// carriesRider says the combatant is a controlled mount with a rider on it: the one whose actions are limited.
func carriesRider(cs []playdb.Combatant, who playdb.Combatant) bool {
	return who.MountKind == mountKindControlled && riderOf(cs, who.ID) != nil
}

// mustNotBeLimited refuses the action key of a controlled mount that carries a rider, unless it is one of the three it takes. key is
// empty for an action that is none of them (an attack, a spell, a contest, a creature's action).
func (s *Service) mustNotBeLimited(ctx context.Context, c *combatTx, who playdb.Combatant, key string) error {
	if who.ActsOnOwnerBonus { // it has its own attacks and actions of text alone (#874)
		return unavailable("a creature its owner commands takes no other action")
	}
	if who.MountKind != mountKindControlled || mountActionAllowed(key) {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	return mountLimit(cs, who, key)
}

// mustBeDirected refuses the player who takes Dash, Disengage or Dodge (the key) for a controlled mount whose rider is down: a rider at
// 0 hit points directs nothing (COMBATANT_DOWN, as its move gives). The master takes the action for the mount, which keeps the pair's
// turn. Any other action of a mount that carries a rider is refused by its own limit, whoever asks.
func (s *Service) mustBeDirected(ctx context.Context, c *combatTx, v combatViewer, who playdb.Combatant, key string) error {
	if v.master || who.MountKind != mountKindControlled || !mountActionAllowed(key) {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	rider := riderOf(cs, who.ID)
	if rider == nil {
		return nil
	}
	return s.mustNotBeDown(ctx, c.tx, c.session.CampaignID, *rider)
}

// riderIsDown says the rider of a controlled mount is at 0 hit points, for the player who reads its options: the three actions its
// rider directs are not the player's to take then. It is false for the master and for a mount that carries nobody.
func (s *Service) riderIsDown(ctx context.Context, campaignID string, cs []playdb.Combatant, v combatViewer, who playdb.Combatant) (bool, error) {
	if v.master || !carriesRider(cs, who) {
		return false, nil
	}
	return s.isDown(ctx, nil, campaignID, *riderOf(cs, who.ID))
}

// mountLimit is mustNotBeLimited for a caller that has the combatants (cs) in hand.
func mountLimit(cs []playdb.Combatant, who playdb.Combatant, key string) error {
	if mountActionAllowed(key) || !carriesRider(cs, who) {
		return nil
	}
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_MOUNT_ACTION_LIMITED, "a mount that carries a rider takes only Dash, Disengage and Dodge",
		func(b *playv1.EncounterBlocked) { b.CombatantIds = []string{who.ID} })
}

// limitMountOptions shows the turn options of a mount that carries a rider as it takes them (mount.Limit), and to the player who
// directs it without owning it the three actions and its economy alone (mount.ForDriver; RN-20).
func limitMountOptions(res *playv1.GetTurnOptionsResponse, cs []playdb.Combatant, v combatViewer, who playdb.Combatant, riderDown bool) {
	o := res.GetOptions()
	if o == nil || !carriesRider(cs, who) {
		return
	}
	keep := func(a *rulesv1.ActionOption) bool { return mountActionAllowed(a.GetAction().GetKey()) }
	if !v.master && !v.owns(who) {
		mount.ForDriver(res, o, keep, riderDown)
		return
	}
	mount.Limit(res, o, keep, riderDown)
}
