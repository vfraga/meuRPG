package play

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/PuraFome/meuRPG/backend/internal/play/damagesteps"
	"github.com/PuraFome/meuRPG/backend/internal/play/featurestate"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// damageRolled: the damage waits to be rolled again; an NPC that took it is as it
// was, and a character a heal reached has its hit points and death saves back. A
// spell's roll settled every pending damage of the cast.
func (u *undoer) damageRolled(ctx context.Context, ev actionEvent) error {
	if err := putBackMove(ctx, u.c, ev.Target, ev.ReturnedFrom); err != nil {
		return err
	}
	hits := ev.Settled
	if len(hits) == 0 {
		hits = []damageHit{{Pending: ev.Pending, Target: ev.Target, Applied: ev.Applied, Before: ev.Before, DeathBefore: ev.DeathBefore}}
	}
	for _, h := range hits {
		if err := u.ridersBack(ctx, h.Pending); err != nil { // the offer the landing of this damage opened
			return err
		}
		if err := u.hitRolledBack(ctx, h); err != nil {
			return err
		}
	}
	if ev.Second != nil { // the second creature's damage was opened by this roll
		if err := u.c.q.DeletePendingDamage(ctx, ev.Second.Pending); err != nil {
			return fmt.Errorf("take the second creature's damage away: %w", err)
		}
	}
	if err := u.partsOfferedBack(ctx, ev); err != nil {
		return err
	}
	if err := u.sumWaitBack(ctx, ev); err != nil {
		return err
	}
	if err := u.effectsAddedBack(ctx, ev); err != nil {
		return err
	}
	return u.partsSpentBack(ctx, ev)
}

// sumWaitBack puts the damage back to waiting for the sum of its damage type when the roll was that sum (combat_group_sum.go):
// the other damage types keep what they rolled, and the first roll's costs stay paid, so the damage is not offered again as a
// first roll (which would spend them twice).
func (u *undoer) sumWaitBack(ctx context.Context, ev actionEvent) error {
	if ev.AwaitsSum == "" || ev.Pending == "" {
		return nil
	}
	p, err := u.c.q.GetPendingDamage(ctx, playdb.GetPendingDamageParams{EncounterID: u.c.enc.ID, ID: ev.Pending})
	if err != nil {
		return fmt.Errorf("find the pending damage: %w", err)
	}
	if _, err := u.c.q.SetPendingDamageGroupSum(ctx, playdb.SetPendingDamageGroupSumParams{
		ID: p.ID, AwaitedDamageTypeKey: ev.AwaitsSum, Parts: p.Parts, PartRolls: mustJSON(keptRolls(ev.Parts, ev.AwaitsSum)),
	}); err != nil {
		return fmt.Errorf("put the wait for the sum back: %w", err)
	}
	return nil
}

// effectsAddedBack takes away the effects the roll put on its target (the conditions of a spell's failed save).
func (u *undoer) effectsAddedBack(ctx context.Context, ev actionEvent) error {
	if len(ev.EffectsAdded) == 0 {
		return nil
	}
	return u.takeEffectsAway(ctx, ev.EffectsAdded, ev.Target)
}

// emptyJSONList is the value of the columns a roll leaves empty (part_rolls, steps).
var emptyJSONList = []byte("[]")

// partsOfferedBack puts back the list of parts the hit offered, which the roll rewrote with the
// choice made (Divine Smite and its slot, a maneuver): the damage that waits to be rolled again is
// offered as before. A roll that kept the list (no parts of its own) has nothing to put back.
func (u *undoer) partsOfferedBack(ctx context.Context, ev actionEvent) error {
	if len(ev.PartsBefore) == 0 || ev.Pending == "" {
		return nil
	}
	if err := u.c.q.SetPendingDamageDetail(ctx, playdb.SetPendingDamageDetailParams{ID: ev.Pending, Parts: ev.PartsBefore, PartRolls: emptyJSONList, Steps: emptyJSONList}); err != nil {
		return fmt.Errorf("put back the parts the hit offered: %w", err)
	}
	return nil
}

// hitRolledBack makes one pending damage wait for its roll again, and puts back the
// hit points it changed.
func (u *undoer) hitRolledBack(ctx context.Context, h damageHit) error {
	if _, err := u.c.q.ClearPendingDamageRoll(ctx, h.Pending); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("put back the pending damage: %w", err)
	}
	who, ok := u.find(h.Target)
	if !ok || !h.Applied || h.Before == nil {
		return nil
	}
	return u.putCreatureOrVitals(ctx, who, *h.Before, h.DeathBefore)
}

// partsSpentBack gives back what the parts of the roll spent: the slot a Divine
// Smite used, a table maneuver's use and the once-per-turn marks of Sneak Attack
// and Colossus Slayer.
func (u *undoer) partsSpentBack(ctx context.Context, ev actionEvent) error {
	who, ok := u.find(ev.Actor)
	if !ok {
		return nil
	}
	if who.Kind == kindPlayer {
		if ev.Slot != nil {
			if err := u.spendSlotBack(ctx, who, *ev.Slot); err != nil {
				return err
			}
		}
		for _, key := range ev.ManeuverSpent {
			if err := u.spendResourceBack(ctx, who, key); err != nil {
				return err
			}
		}
		if err := u.damageRerollBack(ctx, who, ev); err != nil {
			return err
		}
	}
	return u.onceMarksBack(ctx, who, ev)
}

// damageRerollBack gives back the uses a damage reroll spent.
func (u *undoer) damageRerollBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if ev.DamageReroll == nil {
		return nil
	}
	return u.spendResourcesBack(ctx, who, ev.DamageReroll.Resource, ev.DamageReroll.Cost)
}

// onceMarksBack puts the once-per-turn marks of the roll's attacker back: the entry each key the roll marked had before. An
// event written before the feature state holds them as once_before (legacyFeatureBefore).
func (u *undoer) onceMarksBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	state := featurestate.Read(who.FeatureState)
	now := stateNowOf(u.c.enc)
	before := ev.FeatureBefore
	if before == nil && ev.OnceBefore != nil {
		before = legacyFeatureBefore(*ev.OnceBefore, state, now)
	}
	if len(before) == 0 {
		return nil
	}
	for key, e := range before {
		if e == nil {
			state.Del(key)
			continue
		}
		state.Set(key, *e)
	}
	if err := saveFeatureState(ctx, u.c, who.ID, state, now); err != nil {
		return fmt.Errorf("put back the once-per-turn marks: %w", err)
	}
	return nil
}

// legacyFeatureBefore translates the once_before of an event written before the feature state into the entries to put back
// (all of scope turn): Sneak Attack's and Colossus Slayer's, always, and the table's when the roll changed them (the whole
// table is put back: a mark of the state that is not in it goes).
func legacyFeatureBefore(old onceMarks, state featurestate.State, now featurestate.Now) map[string]*featurestate.Entry {
	entry := func(mark string) *featurestate.Entry {
		if mark == "" {
			return nil
		}
		return &featurestate.Entry{S: featurestate.ScopeTurn, At: mark, N: 1}
	}
	out := map[string]*featurestate.Entry{featurestate.SneakAttack: entry(old.Sneak), featurestate.ColossusSlayer: entry(old.Colossus)}
	if !old.TableChanged {
		return out
	}
	for key, e := range state {
		if _, own := out[key]; !own && e.S == featurestate.ScopeTurn && e.Live(now) {
			out[key] = nil
		}
	}
	for key, mark := range old.Table {
		if key == featurestate.SneakAttack || key == featurestate.ColossusSlayer {
			continue
		}
		out[key] = entry(mark)
	}
	return out
}

// damageApplied: the character's vitals as they were, its death saves too, and the
// damage waits for the master again.
func (u *undoer) damageApplied(ctx context.Context, ev actionEvent) error {
	if err := u.ridersBack(ctx, ev.Pending); err != nil { // the offer this damage opened goes with it
		return err
	}
	if err := putBackMove(ctx, u.c, ev.Target, ev.ReturnedFrom); err != nil {
		return err
	}
	who, ok := u.find(ev.Target)
	if !ok || ev.Before == nil {
		return nil
	}
	after, err := u.putVitals(ctx, who, *ev.Before)
	if err != nil {
		return err
	}
	u.keep(after)
	if ev.Relentless { // the use of Relentless Endurance comes back with the hit points
		if err := u.spendResourceBack(ctx, who, damagesteps.ResRelentlessEndurance); err != nil {
			return err
		}
	}
	if err := u.hookBack(ctx, who, ev.Hook); err != nil { // the uses a drop_to_zero hook spent come back too
		return err
	}
	if err := u.setDeath(ctx, who, ev.DeathBefore); err != nil {
		return err
	}
	if _, err := u.c.q.ClearPendingDamageApplied(ctx, ev.Pending); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("put back the pending damage: %w", err)
	}
	return nil
}

// riderAnswered: the answer to a feature's offer is taken back: the creature it moved is back, the offer is open again
// with the ones it closed (the turn goes on, or the chain would have ended), and a Legendary Resistance the master spent
// on its save is back.
func (u *undoer) riderAnswered(ctx context.Context, ev actionEvent) error {
	r := ev.Rider
	if err := putPushedBack(ctx, u.c, r.Pushed); err != nil {
		return err
	}
	if err := u.featureEffectBack(ctx, r); err != nil {
		return err
	}
	ids := append([]string{r.RiderID}, r.Closed...)
	if err := u.c.q.ReopenHitRiders(ctx, playdb.ReopenHitRidersParams{EncounterID: u.c.enc.ID, Ids: ids}); err != nil {
		return fmt.Errorf("open the offer again: %w", err)
	}
	if _, here := u.find(ev.Target); here && r.Resisted {
		if _, err := bumpCreatureSpent(ctx, u.c.q, ev.Target, spentLegendaryResistance, -1); err != nil {
			return fmt.Errorf("give the Legendary Resistance back: %w", err)
		}
	}
	return nil
}

// ridersBack takes back the rider offers the landing of a pending damage opened.
func (u *undoer) ridersBack(ctx context.Context, pending string) error {
	if pending == "" {
		return nil
	}
	if err := u.c.q.DeleteHitRidersOfPending(ctx, &pending); err != nil {
		return fmt.Errorf("take the rider back: %w", err)
	}
	return nil
}

// damageDiscarded: the damage is back in the status it was discarded from, and a hit
// that waited for a reaction waits for it again: the windows the discard closed are open
// as they were (ev.ClosedWindows, opened by effectsBack), so that the next settleReactions
// does not let the hit go on.
func (u *undoer) damageDiscarded(ctx context.Context, ev actionEvent) error {
	prev := ev.PrevStatus
	if prev != pendingAwaitingReaction && prev != pendingAwaitingRoll && prev != pendingAwaitingGroupSum && prev != pendingRolled {
		prev = pendingRolled // never: only these can be discarded
	}
	return u.setStatus(ctx, ev.Pending, prev)
}

// closeDamageWindows closes the windows a damage opened (a concentration save, a
// Hellish Rebuke) when the damage is taken back: they were about it.
func closeDamageWindows(ctx context.Context, c *combatTx, kind string, ev actionEvent) error {
	if kind != eventDamageRolled && kind != eventDamageApplied && kind != eventLegendarySaveAnswered && kind != eventReactionAnswered && kind != eventHitPointsAdjusted {
		return nil
	}
	var pendings []string
	for _, roll := range append([]actionEvent{ev}, ev.Rolls...) { // an answer to a kept save holds its rolls
		pendings = append(pendings, roll.Pending)
		for _, h := range roll.Settled {
			pendings = append(pendings, h.Pending)
		}
	}
	for _, id := range pendings {
		if id == "" {
			continue
		}
		if err := c.q.CloseOpenReactionWindowsOfPending(ctx, playdb.CloseOpenReactionWindowsOfPendingParams{EncounterID: c.enc.ID, Pending: id, AnsweredAt: c.now}); err != nil {
			return fmt.Errorf("close the windows of a damage taken back: %w", err)
		}
	}
	return nil
}
