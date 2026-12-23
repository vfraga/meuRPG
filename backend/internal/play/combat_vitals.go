package play

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/vitalsdiff"
)

// How a combat changes a player's character's vitals (RN-02): the hit points
// (damage, healing), the spell slots and the class resources go through the
// same VitalsKeeper the master's correction uses, inside the change's own
// transaction, so there is one source of truth for them. Everything here runs
// after the session's row is locked.

// changeVitals applies a change to a character's vitals and, when it takes the
// character from 0 hit points (RN-03: any healing above 0, an undo included) or drops it there, gives its combatant in the
// session's combat the death save counts the vitals keep then (followKeptCounts). A drop on the character's own turn holds
// its death save to its next turn. It returns the vitals before and after.
func (s *Service) changeVitals(ctx context.Context, q *playdb.Queries, tx pgx.Tx, sessionID, campaignID, characterID string, req *playv1.AdjustCharacterVitalsRequest) (before, after *playv1.CharacterVitals, err error) {
	before, after, err = s.vitals.AdjustVitals(ctx, tx, campaignID, characterID, req)
	if err != nil {
		return nil, nil, err
	}
	// A druid whose own hit points reach 0 is itself again (SRD): the beast form
	// ends, whatever took them there (damage, the master's hand, a spell).
	if after.GetWildShape() != nil && after.GetHitPointsMax() > 0 && after.GetHitPointsCurrent() == 0 {
		if after, err = s.formEnds(ctx, q, tx, sessionID, campaignID, characterID, after.GetWildShape().GetBeastKey(), endedAtZero, 0); err != nil {
			return nil, nil, err
		}
	}
	if before.GetHitPointsCurrent() > 0 && after.GetHitPointsCurrent() == 0 {
		if err := q.MarkDeathSaveRolledOnTurn(ctx, playdb.MarkDeathSaveRolledOnTurnParams{CharacterID: characterID, GameSessionID: sessionID}); err != nil {
			return nil, nil, fmt.Errorf("hold the death save to the next turn: %w", err)
		}
	}
	return before, after, s.followKeptCounts(ctx, q, tx, sessionID, characterID, before, after)
}

// followKeptCounts gives the character's combatant the counts its vitals keep, when the change left 0 hit points or fell
// there: the vitals say what starts over and what a fall at exhaustion 6 leaves (UpsertVitals), so the two always agree.
func (s *Service) followKeptCounts(ctx context.Context, q *playdb.Queries, tx pgx.Tx, sessionID, characterID string, before, after *playv1.CharacterVitals) error {
	if (before.GetHitPointsCurrent() == 0) == (after.GetHitPointsCurrent() == 0) {
		return nil
	}
	successes, failures, err := s.vitals.KeptDeathSaves(ctx, tx, characterID)
	if err != nil {
		return err
	}
	if err := q.CopyDeathSavesToCombatant(ctx, playdb.CopyDeathSavesToCombatantParams{
		CharacterID: characterID, GameSessionID: sessionID, DeathSuccesses: successes, DeathFailures: failures,
	}); err != nil {
		return fmt.Errorf("copy the death saves to the combatant: %w", err)
	}
	return nil
}

// vitalsOf changes a character's vitals inside the combat's transaction.
func (s *Service) vitalsOf(ctx context.Context, c *combatTx, characterID string, req *playv1.AdjustCharacterVitalsRequest) (before, after *playv1.CharacterVitals, err error) {
	before, after, err = s.changeVitals(ctx, c.q, c.tx, c.session.ID, c.session.CampaignID, characterID, req)
	if err == nil && before.GetWildShape() != nil && after.GetWildShape() == nil {
		c.told = append(c.told, after) // the beast is gone: the streams and the fog hear of it
	}
	if err != nil {
		return before, after, err
	}
	// Hit points at 0 end the states that say so: the combatant loses what they gave.
	if ended := vitalsdiff.EndedBetween(before, after); len(ended) > 0 {
		c.told = append(c.told, after)
		err = s.followEndedStates(ctx, c, characterID, ended, func(string) string { return stateEndIncapacitated })
	}
	return before, after, err
}

// spendSlot spends one spell slot of a player's character (delta 1) or gives it
// back (delta -1: an undo), and returns its vitals after. NO_SLOT when none is
// free. Giving back never fails for what the sheet became meanwhile: a slot level
// the sheet no longer has is left alone, and a count above the new total is cut to it.
func (s *Service) spendSlot(ctx context.Context, c *combatTx, characterID string, slot slotRef, delta int32) (*playv1.CharacterVitals, error) {
	now, err := s.vitals.GetVitalsTx(ctx, c.tx, c.session.CampaignID, characterID)
	if err != nil {
		return nil, err
	}
	req, missing, err := slotAdjustment(now, slot, delta)
	if err != nil {
		return nil, err
	}
	if missing != "" {
		return s.lostOnGiveBack(ctx, now, delta, missing, errNoSlot(slot))
	}
	_, after, err := s.vitalsOf(ctx, c, characterID, req)
	return after, err
}

// errNoSlot is the refusal of a spend with no free slot of the level.
func errNoSlot(slot slotRef) error {
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_SLOT, "there is no free spell slot of that level",
		func(b *playv1.EncounterBlocked) { b.MinLevel = slot.Level })
}

// slotAdjustment is what the sheet is asked to change to spend (delta 1) or give back
// (delta -1) a slot. When the sheet has no slot of that kind or level it returns no request and
// names the one that is missing; when every slot of the level is used, the NO_SLOT refusal.
func slotAdjustment(now *playv1.CharacterVitals, slot slotRef, delta int32) (req *playv1.AdjustCharacterVitalsRequest, missing string, err error) {
	if slot.Pact {
		p := now.GetPactSlots()
		if p == nil || p.GetSlotLevel() != slot.Level {
			return nil, "pact slot", nil
		}
		used, ok := slotUsedAfter(p.GetUsed(), p.GetTotal(), delta)
		if !ok {
			return nil, "", errNoSlot(slot)
		}
		return &playv1.AdjustCharacterVitalsRequest{PactSlotsUsed: &used}, "", nil
	}
	i := slices.IndexFunc(now.GetSpellSlots(), func(u *playv1.SpellSlotUsage) bool { return u.GetLevel() == slot.Level })
	if i < 0 {
		return nil, "spell slot", nil
	}
	u := now.GetSpellSlots()[i]
	used, ok := slotUsedAfter(u.GetUsed(), u.GetTotal(), delta)
	if !ok {
		return nil, "", errNoSlot(slot)
	}
	return &playv1.AdjustCharacterVitalsRequest{SpellSlotsUsed: []*playv1.SpellSlotsUsed{{Level: slot.Level, Used: used}}}, "", nil
}

// slotUsedAfter is the count of used slots after a spend or a give-back; false when a spend
// finds none free. A give-back above the total is cut to it, and never goes below 0.
func slotUsedAfter(current, total, delta int32) (int32, bool) {
	used := current + delta
	if used > total {
		if delta >= 0 {
			return 0, false
		}
		used = total
	}
	return max(used, 0), true
}

// lostOnGiveBack answers a spend that finds nothing to spend: for a spend, the
// refusal; for a give-back (an undo), the sheet no longer has the slot or the
// resource, so there is nothing to give back and the vitals stay as they are.
func (s *Service) lostOnGiveBack(ctx context.Context, now *playv1.CharacterVitals, delta int32, what string, refusal error) (*playv1.CharacterVitals, error) {
	if delta >= 0 {
		return nil, refusal
	}
	s.logger.WarnContext(ctx, "play: an undo found nothing to give back", "what", what)
	return now, nil
}

// spendResource spends one use of a class or race resource of a player's
// character (delta 1) or gives it back (delta -1), and returns its vitals
// after. NO_USES when none is left. Giving back never fails for what the sheet
// became meanwhile (see spendSlot).
func (s *Service) spendResource(ctx context.Context, c *combatTx, characterID, key string, delta int32) (*playv1.CharacterVitals, error) {
	now, err := s.vitals.GetVitalsTx(ctx, c.tx, c.session.CampaignID, characterID)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(now.GetResources(), func(r *playv1.ResourceUsage) bool { return r.GetKey() == key })
	if i < 0 {
		if delta < 0 {
			return s.lostOnGiveBack(ctx, now, delta, "resource", nil)
		}
		return nil, fmt.Errorf("character %s has no resource %q", characterID, key) // the options said it had
	}
	r := now.GetResources()[i]
	used := r.GetUsed() + delta
	if used > r.GetTotal() && delta < 0 {
		used = r.GetTotal()
	}
	if used > r.GetTotal() {
		return nil, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_USES, "no uses left",
			func(b *playv1.EncounterBlocked) { b.Recharge = r.GetRecharge() })
	}
	_, after, err := s.vitalsOf(ctx, c, characterID, &playv1.AdjustCharacterVitalsRequest{
		ResourcesUsed: []*playv1.ResourceUsed{{Key: key, Used: max(used, 0)}},
	})
	return after, err
}
