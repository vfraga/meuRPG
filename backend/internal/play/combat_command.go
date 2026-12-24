package play

// The order to a creature its owner's bonus action commands (#874), inside the calls it acts with. The rule is in
// play/command; here are the facts it reads and what it writes.

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/command"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/rulewarn"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// ownedOf reads what an order to the creature who goes by, and its owner when the fight has it (a read passes no tx).
// The distance is the viewer's: a mount they do not see lends its rider no space.
func (s *Service) ownedOf(ctx context.Context, tx pgx.Tx, campaignID string, v combatViewer, enc playdb.Encounter, cs []playdb.Combatant, who playdb.Combatant) (command.Owned, *playdb.Combatant, error) {
	o := command.Owned{
		OwnerActs: actsNow(enc, who), Commanded: who.Commanded, ActionUsed: who.ActionUsed, RangeFt: conv.OrZero(who.CommandRangeFt),
		CreatureAble: !who.Defeated && cannotActCode(who) == rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED,
	}
	owner := ownerOf(cs, link.Creature{CharacterID: who.CharacterID})
	if owner == nil {
		return o, nil, nil
	}
	down, err := s.isDown(ctx, tx, campaignID, *owner)
	if err != nil {
		return o, nil, err
	}
	surprised, err := s.surprisedNow(ctx, tx, campaignID, enc, *owner)
	if err != nil {
		return o, nil, err
	}
	o.OwnerPresent, o.OwnerDown, o.BonusUsed = true, down || owner.Defeated, owner.BonusActionUsed
	o.OwnerAble = !surprised && cannotActCode(*owner) == rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED
	if !isTheatre(enc) {
		o.DistanceFt, o.Measured = distanceFt(coverPool(cs, v), *owner, who)
	}
	return o, owner, nil
}

// order is what a call does to the order: told is kept on its event (nil for others), pays spends the owner's bonus.
type order struct {
	told *command.Told
	pays bool
}

// checkOrder asks the order of an act of who before anything is written, nothing for any other combatant. With warns,
// the master has the spent bonus action and the distance noted for settleRules; without, he is refused them too.
func (s *Service) checkOrder(ctx context.Context, c *combatTx, v combatViewer, cs []playdb.Combatant, who playdb.Combatant, warns bool) (order, error) {
	if !who.ActsOnOwnerBonus {
		return order{}, nil
	}
	o, owner, err := s.ownedOf(ctx, c.tx, c.session.CampaignID, v, c.enc, cs, who)
	if err != nil {
		return order{}, err
	}
	out := order{}
	if owner != nil {
		out.told = &command.Told{Owner: owner.ID, Bonus: owner.BonusActionUsed, Commanded: who.Commanded}
	}
	pays, code := command.Order(o, false)
	switch {
	case code == rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED:
		out.pays = pays
		return out, nil
	case warns && command.Masters(code):
		out.pays = true
		return out, c.passOrder(v, who, o)
	}
	return out, orderError(code, o)
}

// orderError is the refusal of a code of command.Order.
func orderError(code rulesv1.DisabledReasonCode, o command.Owned) error {
	reason, message, _ := command.OrderRefusal(code)
	if reason == playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_COMMAND_OUT_OF_RANGE {
		return errEncounter(reason, message, func(b *playv1.EncounterBlocked) { b.MissingFt = o.PastFt() })
	}
	return errEncounter(reason, message)
}

// passOrder asks each broken rule of the two: a player is refused with the first, the master's are noted.
func (c *combatTx) passOrder(v combatViewer, who playdb.Combatant, o command.Owned) error {
	if o.BonusUsed {
		refusal := orderError(rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_BONUS_ACTION_USED, o)
		if err := c.takeEconomy(v, who.ID, refusal); err != nil {
			return err
		}
	}
	if past := o.PastFt(); past > 0 {
		far := rulewarn.Break{Rule: playv1.MasterRule_MASTER_RULE_COMMAND_RANGE, Breaker: who.ID, MissingFt: past}
		return c.warn.Take(v.mayGoPast(), far, orderError(rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_OUT_OF_RANGE, o))
	}
	return nil
}

// giveOrder writes what the order spends and keeps on the event what the undo puts back.
func giveOrder(ctx context.Context, c *combatTx, cs []playdb.Combatant, who playdb.Combatant, o order, ev *actionEvent) error {
	ev.Order = o.told
	if !o.pays {
		return nil
	}
	owner, ok := combatantByID(cs, o.told.Owner)
	if !ok {
		return nil
	}
	if err := c.q.SetCombatantEconomy(ctx, playdb.SetCombatantEconomyParams{
		ID: owner.ID, ActionUsed: owner.ActionUsed, BonusActionUsed: true, ReactionUsed: owner.ReactionUsed, Dashed: owner.Dashed,
	}); err != nil {
		return fmt.Errorf("spend the owner's bonus action: %w", err)
	}
	if err := c.q.SetCombatantCommanded(ctx, playdb.SetCombatantCommandedParams{ID: who.ID, Commanded: true}); err != nil {
		return fmt.Errorf("command the creature: %w", err)
	}
	return nil
}

// checkWalkOrder asks the order of a walk: a player's, or the master's paid drag. Placing the token asks nothing.
func (s *Service) checkWalkOrder(ctx context.Context, a *moveAttempt) error {
	if a.v.placesFreely(a.paysItsWay()) {
		return nil
	}
	var err error
	a.order, err = s.checkOrder(ctx, a.c, a.v, a.cs, a.target, false)
	return err
}

// giveOrder writes the order a walk gives; a move that went nowhere gives none.
func (a *moveAttempt) giveOrder(ctx context.Context) error {
	if a.cost == 0 {
		return nil
	}
	return giveOrder(ctx, a.c, a.cs, a.target, a.order, &a.made)
}

// orderMoveOptions refuses a player the squares of a creature that takes no order now.
func (s *Service) orderMoveOptions(ctx context.Context, campaignID string, v combatViewer, d *encounterData, who playdb.Combatant) error {
	if !who.ActsOnOwnerBonus {
		return nil
	}
	o, _, err := s.ownedOf(ctx, nil, campaignID, v, d.enc, d.cs, who)
	if err != nil {
		return s.dbError(ctx, "read the order", err)
	}
	if _, code := command.Order(o, false); code != rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED {
		return orderError(code, o)
	}
	return nil
}

// orderOptions makes the options a commanded creature's and answers why nothing of them can be done; code is the gate's.
func (s *Service) orderOptions(ctx context.Context, campaignID string, v combatViewer, d *encounterData, who playdb.Combatant, opts *rulesv1.TurnOptions, code rulesv1.DisabledReasonCode) (rulesv1.DisabledReasonCode, error) {
	if !who.ActsOnOwnerBonus {
		return code, nil
	}
	content, err := s.roster.RulesContent(ctx, nil, campaignID)
	if err != nil {
		return code, err
	}
	command.Own(opts, content.CreatureTextPlans(conv.OrZero(who.MonsterKey)), who.ActionUsed)
	if code != rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED {
		return code, nil
	}
	o, _, err := s.ownedOf(ctx, nil, campaignID, v, d.enc, d.cs, who)
	if err != nil {
		return code, err
	}
	o.ActionUsed = o.ActionUsed && !command.AttackLeft(opts)
	_, code = command.Order(o, true)
	return code, nil
}

// commandBlocks writes why no order can be given, on the creatures whose order the viewer reads.
func (s *Service) commandBlocks(ctx context.Context, campaignID string, d *encounterData, v combatViewer, out *playv1.Encounter) error {
	if d.enc.Status != statusActive {
		return nil
	}
	for _, p := range out.GetCombatants() {
		who, ok := combatantByID(d.cs, p.GetId())
		if !ok || !who.ActsOnOwnerBonus || who.Defeated || !v.readsOrderOf(who) {
			continue
		}
		o, _, err := s.ownedOf(ctx, nil, campaignID, v, d.enc, d.cs, who)
		if err != nil {
			return err
		}
		moves := mostLeftDFt(who, grid.SurfaceFloor) > 0
		if o.ActionUsed && !moves { // one action may be several attacks
			opts, err := s.optionsOf(ctx, nil, campaignID, who)
			if err != nil {
				return err
			}
			o.ActionUsed = !command.AttackLeft(opts)
		}
		p.CommandBlock = command.Block(o, moves)
	}
	return nil
}

// orderBack puts back the owner's bonus action and the creature's commanded as the act found them.
func (u *undoer) orderBack(ctx context.Context, ev actionEvent) error {
	if ev.Order == nil {
		return nil
	}
	if owner, ok := u.find(ev.Order.Owner); ok {
		if err := u.setEconomy(ctx, owner, owner.ActionUsed, ev.Order.Bonus, owner.ReactionUsed, owner.Dashed); err != nil {
			return err
		}
	}
	if err := u.c.q.SetCombatantCommanded(ctx, playdb.SetCombatantCommandedParams{ID: ev.Actor, Commanded: ev.Order.Commanded}); err != nil {
		return fmt.Errorf("put back the order: %w", err)
	}
	return nil
}
