package play

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

func (u *undoer) setStatus(ctx context.Context, id, status string) error {
	_, err := u.c.q.SetPendingDamageStatus(ctx, playdb.SetPendingDamageStatusParams{ID: id, Status: status})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("put back the pending damage: %w", err)
	}
	return nil
}

// reactionUsed: the slot, the reaction and the armor class bonus come back, and the
// hit waits for the reaction again.
func (u *undoer) reactionUsed(ctx context.Context, ev actionEvent) error {
	who, ok := u.find(ev.Actor)
	if !ok {
		return nil
	}
	if err := u.reactionSpentBack(ctx, who, ev); err != nil {
		return err
	}
	if err := u.fallCutsBack(ctx, ev); err != nil {
		return err
	}
	if err := u.setEconomy(ctx, who, who.ActionUsed, who.BonusActionUsed, ev.ReactionBefore, who.Dashed); err != nil {
		return err
	}
	if err := u.s.reopenWindowOf(ctx, u.c, ev); err != nil {
		return err
	}
	if err := u.c.q.SetCombatantAcBonus(ctx, playdb.SetCombatantAcBonusParams{ID: who.ID, AcBonus: ev.ACBonusBefore}); err != nil {
		return fmt.Errorf("put back the armor class bonus: %w", err)
	}
	return u.hitsWaitAgain(ctx, ev)
}

// answerBack takes back an answered window: a used Hellish Rebuke, or a Counterspell or a pass on a held action.
func (u *undoer) answerBack(ctx context.Context, ev actionEvent) error {
	if ev.Reaction.Kind == string(reaction.HellishRebukeKind) {
		return u.rebukeBack(ctx, ev)
	}
	if !ev.Reaction.Used {
		return u.reactionDeclined(ctx, ev)
	}
	who, ok := u.find(ev.Actor)
	if !ok {
		return nil
	}
	ev.ACBonusBefore = who.AcBonus // a Shield in force stays
	return u.reactionUsed(ctx, ev)
}

// releaseBack takes back what an answer's release did, before the answer itself: the replayed action, by its own event,
// or the line of a dropped one. The action is held again. An answer that released nothing has nothing here.
func (s *Service) releaseBack(ctx context.Context, c *combatTx, run *undoRun, recent []playdb.ListRecentSessionEventsRow, ev actionEvent) error {
	if ev.Reaction == nil || ev.Reaction.Released == "" {
		return nil
	}
	if err := s.checkHolds(ctx, c, ev); err != nil { // the answer's event keeps what the release left
		return err
	}
	i := slices.IndexFunc(recent, func(e playdb.ListRecentSessionEventsRow) bool { return e.ID == ev.Reaction.Released })
	if i < 0 {
		return fmt.Errorf("the released event %s is not among the latest", ev.Reaction.Released)
	}
	row := recent[i]
	released, err := readEvent(row.Payload)
	if err != nil {
		return err
	}
	if released.Reaction == nil || released.Reaction.Kind != reactionHeldDropped { // a dropped action did nothing
		if err := s.takeBackAction(ctx, c, run, recent, row, released); err != nil {
			return err
		}
	}
	run.alsoUndone, run.back = append(run.alsoUndone, row.ID), append(run.back, row.Payload...)
	h, err := c.q.GetReactionHoldOfGroup(ctx, playdb.GetReactionHoldOfGroupParams{EncounterID: c.enc.ID, GroupID: ev.Reaction.Group})
	if err != nil {
		return fmt.Errorf("find the held action: %w", err)
	}
	if err := c.q.SetReactionHoldState(ctx, playdb.SetReactionHoldStateParams{ID: h.ID, State: "held", RestartedAt: c.now}); err != nil {
		return fmt.Errorf("hold the action again: %w", err)
	}
	return nil
}

// releasedVerdict is what the walk says of an action it would take, when it is an answer that released a held action: the
// rules judge the released event too, and a release that wrote none (a question waits) closes the chain.
func releasedVerdict(c chainEvent) chainVerdict {
	ev, ok := c.payload()
	if !ok || ev.Reaction == nil || ev.Reaction.Released == "" {
		return chainTake
	}
	i := slices.IndexFunc(c.recent, func(e playdb.ListRecentSessionEventsRow) bool { return e.ID == ev.Reaction.Released })
	if i < 0 {
		return chainClose
	}
	c.row = c.recent[i]
	if released, ok := c.payload(); ok && released.Reaction != nil && released.Reaction.Kind == reactionHeldDropped {
		return chainTake
	}
	if chainVerdictOf(c) != chainTake {
		return chainClose
	}
	return chainTake
}

// rebukeBack takes back one step of a used Hellish Rebuke. The event of the save has the fire's damage, which goes with
// what it did; the event of the cast gives back what it paid. The cast alone leaves the window at its first question.
func (u *undoer) rebukeBack(ctx context.Context, ev actionEvent) error {
	who, ok := u.find(ev.Actor)
	if !ok {
		return nil
	}
	fire := actionEvent{Pending: ev.Pending, Target: ev.Target, Applied: ev.Applied, Before: ev.Before}
	ev.Pending, ev.ACBonusBefore = "", who.AcBonus // no hit waits for this reaction, and a Shield in force stays
	if err := u.reactionUsed(ctx, ev); err != nil {
		return err
	}
	if fire.Pending != "" {
		if err := u.damageRolled(ctx, fire); err != nil {
			return err
		}
		if err := u.c.q.DeletePendingDamage(ctx, fire.Pending); err != nil {
			return fmt.Errorf("take the fire's damage away: %w", err)
		}
		return nil
	}
	w, err := u.c.q.GetReactionWindowForUpdate(ctx, playdb.GetReactionWindowForUpdateParams{EncounterID: u.c.enc.ID, ID: ev.Reaction.Window})
	if err != nil {
		return fmt.Errorf("find the reaction window: %w", err)
	}
	t := windowTriggerOf(w)
	t.CastLevel, t.Racial, t.Dice, t.ByMaster = 0, false, 0, false
	if _, err := u.c.q.SetReactionWindowStep(ctx, playdb.SetReactionWindowStepParams{ID: w.ID, Step: 1, Trigger: mustJSON(t)}); err != nil {
		return fmt.Errorf("ask the first question again: %w", err)
	}
	return nil
}

// fallCutsBack puts back the points Slow Fall took off a fall, and the status the damage had (a fall that
// waited for a window waits for it again).
func (u *undoer) fallCutsBack(ctx context.Context, ev actionEvent) error {
	for _, cut := range ev.FallCuts {
		if err := setFallAmount(ctx, u.c, cut.Pending, cut.Before); err != nil {
			return fmt.Errorf("put back the fall damage: %w", err)
		}
		if cut.Prev == "" {
			continue
		}
		if err := u.setStatus(ctx, cut.Pending, cut.Prev); err != nil {
			return err
		}
	}
	return nil
}

// concentrationSaved: the save waits for its answer again, and what its roll spent comes back.
func (u *undoer) concentrationSaved(ctx context.Context, ev actionEvent) error {
	who, ok := u.find(ev.Actor)
	if !ok {
		return nil
	}
	if err := u.s.reopenWindowOf(ctx, u.c, ev); err != nil {
		return err
	}
	if err := u.saveRollBack(ctx, who, ev); err != nil {
		return err
	}
	if err := u.rollUsesBack(ctx, who, ev); err != nil { // a maneuver's use and a reroll's
		return err
	}
	return spentOnSaveBack(ctx, u.c, who, ev)
}

// reactionSpentBack gives back the slot and the maneuver uses the reaction spent.
func (u *undoer) reactionSpentBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if ev.Slot != nil {
		if who.Kind == kindPlayer {
			if err := u.spendSlotBack(ctx, who, *ev.Slot); err != nil {
				return err
			}
		} else if err := u.s.giveBackNPCSlot(ctx, u.c, who, *ev.Slot); err != nil { // an NPC's slot is counted on the combatant
			return err
		}
	}
	if who.Kind != kindPlayer {
		return nil
	}
	if ev.Reaction != nil && ev.Reaction.Stroke != nil { // the use of Stroke of Luck on a Counterspell check
		if err := u.spendResourceBack(ctx, who, strokeResource); err != nil {
			return err
		}
	}
	for _, key := range ev.ManeuverSpent { // a table maneuver's use
		if err := u.spendResourceBack(ctx, who, key); err != nil {
			return err
		}
	}
	return nil
}

// hitsWaitAgain makes the hit the reaction answered, and the others it stopped, wait
// for the reaction again.
func (u *undoer) hitsWaitAgain(ctx context.Context, ev actionEvent) error {
	if err := u.emptyHitBack(ctx, ev.Pending); err != nil {
		return err
	}
	if ev.Pending != "" { // a reaction to a fall holds no hit
		if _, err := u.c.q.SetPendingDamageStatus(ctx, playdb.SetPendingDamageStatusParams{ID: ev.Pending, Status: pendingAwaitingReaction}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("put back the pending damage: %w", err)
		}
		if err := u.groupEffectsBack(ctx, ev.Pending); err != nil { // it waits again: its effect has not landed
			return err
		}
	}
	for _, h := range ev.AlsoStopped {
		if _, err := u.c.q.SetPendingDamageStatus(ctx, playdb.SetPendingDamageStatusParams{ID: h.Pending, Status: h.PrevStatus}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("put back the other hit: %w", err)
		}
	}
	return nil
}

// reactionDeclined: the offer or the window waits for its answer again.
func (u *undoer) reactionDeclined(ctx context.Context, ev actionEvent) error {
	if ev.OfferID != "" { // an opportunity offer turned down or skipped: it waits again
		return offerWaits(ctx, u.c, ev.OfferID)
	}
	if err := u.s.reopenWindowOf(ctx, u.c, ev); err != nil {
		return err
	}
	if ev.Pending == "" { // a window that holds no damage (a FEATURE window passed): nothing waits for a reaction
		return nil
	}
	if err := u.emptyHitBack(ctx, ev.Pending); err != nil {
		return err
	}
	if err := u.setStatus(ctx, ev.Pending, pendingAwaitingReaction); err != nil {
		return err
	}
	return u.groupEffectsBack(ctx, ev.Pending)
}
