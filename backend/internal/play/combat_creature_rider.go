package play

import (
	"cmp"
	"context"
	"fmt"

	"github.com/google/uuid"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/rulewarn"
	"github.com/PuraFome/meuRPG/backend/internal/play/statblock"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The rider of a creature's attack (SRD 5.1, Monsters): a ghoul's claws and a giant spider's bite ask a saving throw of
// the creature they hit (a condition, or extra damage with half on a success), and a constrictor's attack grapples with
// no save (an escape DC). The stat block's plan says which attack has one (rules.ActionPlan.Save.OnHit, HitCondition).
// Once the hit has landed (the damage applied, afterDamage; for an attack with no damage, the hit's row closed,
// combat_attack_empty.go) the attack offers the rider to the master as a hit rider of
// the kind "creature", open until answered or the round ends: Apply has the server roll the target's save as a spell's
// save is rolled, open the damage the save governs as pending damage and give the condition to a target that fails; for
// a grapple it gives the condition, makes the attacker's hold with the escape DC and notes it in the line. Decline
// skips it. The offer and its line are the master's: the DC is a number of the stat block.

// offerCreatureRider opens what a hit offers once its damage landed, 0 included (statblock.AfterHit): the rider of the
// attack, or the reminder of what its text says after the hit (#1637). Only an attack's own damage offers one: the damage
// a rider or a cast opened (it has a cast) does not.
func (s *Service) offerCreatureRider(ctx context.Context, c *combatTx, target playdb.Combatant, d damageLanded) error {
	if d.pending.CastID != nil || d.attacker == "" || d.key == "" {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	attacker, ok := combatantByID(cs, d.attacker)
	if !ok || attacker.Side == target.Side {
		return nil
	}
	plan, ok, err := s.planOfAttack(ctx, c, attacker, d.key, false)
	if err != nil || !ok {
		return err
	}
	// A target the hit downed or defeated has no save to ask.
	card, reminder := statblock.AfterHit(plan, d.hit.After != nil && (d.hit.After.HP == 0 || d.hit.After.Defeated))
	switch {
	case card:
		return s.insertHitOffer(ctx, c, riderCreature, attacker, target, plan, d.pending.ID)
	case reminder:
		return s.insertHitOffer(ctx, c, riderReminder, attacker, target, plan, d.pending.ID)
	}
	return nil
}

// insertHitOffer writes a rider or a reminder, once for the damage that opened it.
func (s *Service) insertHitOffer(ctx context.Context, c *combatTx, kind string, attacker, target playdb.Combatant, plan rules.ActionPlan, pending string) error {
	if n, err := c.q.CountHitRidersOfPending(ctx, &pending); err != nil || n > 0 {
		return err
	}
	if _, err := c.q.InsertHitRider(ctx, playdb.InsertHitRiderParams{
		EncounterID: c.enc.ID, AttackerID: attacker.ID, TargetID: target.ID, Kind: kind, Round: c.enc.Round, CreatedAt: c.now, ActionKey: &plan.Key, PendingID: &pending,
	}); err != nil {
		return fmt.Errorf("offer what follows the hit: %w", err)
	}
	return nil
}

// answerCreatureRider answers a creature's rider: a decline writes the line; an apply gives the grapple's
// condition and rolls the save the attack asks.
func (s *Service) answerCreatureRider(ctx context.Context, c *combatTx, m authz.Membership, cs []playdb.Combatant, row playdb.HitRider, attacker, target playdb.Combatant, choice string, re *riderEvent) error {
	plan, ok, err := s.planByKey(ctx, c, conv.OrZero(row.ActionKey))
	if err != nil {
		return err
	}
	if !ok {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_CREATURE_ACTION_UNAVAILABLE, "the attack is no longer in the stat block")
	}
	re.ActionKey, re.ActionName = plan.Key, statblock.Name(plan)
	if choice == choiceDecline {
		return nil
	}
	re.Result = riderApplied
	if statblock.TooBig(plan.HitCondition, target.Size) {
		c.warn.Note(rulewarn.Break{Rule: playv1.MasterRule_MASTER_RULE_ATTACK_GRAPPLE_SIZE, Breaker: attacker.ID, Target: target.ID, MaxSize: plan.HitCondition.MaxSize})
	}
	if err := noteGripAtApply(ctx, c, plan, attacker.ID, target.ID, conv.OrZero(row.PendingID)); err != nil {
		return err
	}
	if err := c.settleRules(ctx, attacker.ID, nil); err != nil { // what the request confirmed is on c.warn already
		return err
	}
	if hc := plan.HitCondition; hc != nil {
		if err := s.grapplingRider(ctx, c, cs, attacker, target, plan, conv.OrZero(row.PendingID), re); err != nil {
			return err
		}
	}
	if sv := plan.Save; sv != nil && sv.OnHit {
		return s.savingRider(ctx, c, m, plan, attacker, target, re)
	}
	return nil
}

// grapplingRider gives the condition a hit gives with no save, and notes the escape DC. A grapple makes the attacker's
// hold, as a won contest does, taking over another creature's unless the attacker cannot hold the target any more; an
// immune target gets neither.
func (s *Service) grapplingRider(ctx context.Context, c *combatTx, cs []playdb.Combatant, attacker, target playdb.Combatant, plan rules.ActionPlan, pending string, re *riderEvent) error {
	hc := plan.HitCondition
	dc := conv.Int32(hc.EscapeDC)
	re.ConditionKey, re.ConditionName, re.EscapeDC = hc.ConditionKey, hc.ConditionNamePT, dc
	if hc.ConditionKey == condGrappled && isGrappled(target) {
		by := combatantsByID(cs)
		by[attacker.ID], by[target.ID] = attacker, target
		ends, err := s.holdEnds(ctx, c, by, playdb.CombatHold{GrappledID: target.ID, GrapplerID: attacker.ID})
		immune, immuneErr := c.immuneToCondition(ctx, target, condGrappled)
		if ends || immune || err != nil || immuneErr != nil { // a hold that is another creature's stays
			return cmp.Or(err, immuneErr)
		}
	}
	var given castHit
	if err := s.giveConditionFrom(ctx, c, attacker, target, hc.ConditionKey, &given); err != nil {
		return err
	}
	re.Given, re.NoEffectWhy = given.CondSet, given.NoEffectWhy
	if hc.ConditionKey != condGrappled || given.NoEffectWhy != "" {
		return nil
	}
	re.Given = true // nothing was set on a target already grappled, and the hold is new all the same
	return applyGrapple(ctx, c, attacker, target, &dc, pending, &plan.Key, hc.Restrained)
}

// savingRider has the server roll the target's save against the DC of the attack, as a spell's, opens the
// damage the save governs and gives the condition to a target that fails.
func (s *Service) savingRider(ctx context.Context, c *combatTx, m authz.Membership, plan rules.ActionPlan, attacker, target playdb.Combatant, re *riderEvent) error {
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	target, _ = combatantByID(cs, target.ID) // with the conditions a grapple of the same hit gave
	sv, sp := plan.Save, statblock.Spell(plan)
	modes, err := s.spellModes(ctx, c, m, c.viewer(m, cs), cs, attacker, &playv1.CastSpellRequest{}, "")
	if err != nil {
		return err
	}
	c.castID = uuid.New().String()
	var hit castHit
	if err := s.spellSave(ctx, c, m, sp, attacker, target, coverView{}, &hit, modes); err != nil {
		return err
	}
	re.Duration, re.RepeatSave, re.Pending, re.More = sv.Duration, sv.RepeatSave, hit.Pending, hit.More
	if hit.Save == nil {
		return nil
	}
	re.save = hit.Save
	re.D20, re.Total, re.DC, re.countedRoll = hit.Save.D20, hit.Save.Total, hit.Save.DC, hit.Save.countedRoll
	re.Resisted, re.ResistLeft = hit.Save.Resisted, hit.Save.ResistedLeft
	if hit.Save.Saved {
		re.Result = riderSaved
		return nil
	}
	re.Result = riderFailed
	if sv.ConditionKey != "" {
		if err := s.giveConditionFrom(ctx, c, attacker, target, sv.ConditionKey, &hit); err != nil {
			return err
		}
		re.ConditionKey, re.ConditionName, re.Given = sv.ConditionKey, sv.ConditionNamePT, hit.CondSet
		re.NoEffectWhy = cmp.Or(hit.NoEffectWhy, re.NoEffectWhy) // a grapple of the same hit may have been kept off
	}
	return nil
}

// decorateCreatureRiders fills in the creature offers and reminders the master reads with what the stat block says:
// the attack's name, the condition, the DC and the text. A player's copy has neither.
func (s *Service) decorateCreatureRiders(ctx context.Context, m authz.Membership, out *playv1.Encounter) error {
	if m.Role != authz.RoleMaster {
		return nil
	}
	var content *rules.Content
	for _, o := range out.GetHitRiders() {
		reminder := o.GetKind() == playv1.HitRiderKind_HIT_RIDER_KIND_REMINDER
		if o.GetKind() != playv1.HitRiderKind_HIT_RIDER_KIND_CREATURE && !reminder {
			continue
		}
		if content == nil {
			var err error
			if content, err = s.roster.RulesContent(ctx, nil, m.CampaignID); err != nil {
				return fmt.Errorf("read the content for the creature riders: %w", err)
			}
		}
		plan, ok := content.MonsterActionPlan(o.GetActionKey())
		if !ok {
			continue
		}
		statblock.DecorateOffer(o, plan, reminder)
	}
	return nil
}

// chainReminder: closing a reminder is no action, so it never closes the chain: the undo goes on to the action before
// it, and the undo of the hit takes the reminder away (ridersBack).
func chainReminder(c chainEvent) chainVerdict {
	if c.row.Kind != eventHitRider {
		return chainGoOn
	}
	if ev, ok := c.payload(); ok && ev.Rider != nil && ev.Rider.Reminder {
		return chainSkip
	}
	return chainGoOn
}
