package play

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// A hit with no damage to roll (#1034) opens a pending damage with no dice, so that the reactions to being hit (Shield, Parry, the
// master's check) hang on it as on any hit and a grapple's hold is tied to the attack. It is never a damage to roll or to
// apply: nobody reads it (pendingVisible), and once no window holds it, it closes by itself and what follows the hit is
// offered. The reminder of what an attack's text says is offered with the rider, by the same call.

// emptyHit says the row is a hit with nothing to roll: no dice, no flat damage, no type and no part to add, from an attack
// and not from a cast, a trap or a heal. It is the one test of the event's mark, of the closing and of the hiding, whether a
// stat block or a weapon (the Net) gave the hit. A weapon with no damage and something to add waits for that, and once rolled
// (it has an amount, the 0 of an extra left out too) it is a damage like any other: a roll rewrites the parts.
func emptyHit(p playdb.PendingDamage) bool {
	return p.Amount == nil && !p.Healing && p.CastID == nil && p.TrapPointID == nil && p.DamageType == "" &&
		p.DiceCount == 0 && p.DiceSides == 0 && p.DiceBonus == 0 && p.CriticalMax == 0 && !slices.ContainsFunc(readParts(p.Parts), addsDamage)
}

// addsDamage says the part has damage to roll or to add. A part listed off (its condition does not hold) has none.
func addsDamage(sp partRecord) bool { return sp.Available && (sp.Count > 0 || sp.Flat != 0) }

// closeEmptyHits closes each hit with no damage that waits for nothing any more.
func (s *Service) closeEmptyHits(ctx context.Context, c *combatTx) error {
	if c.enc.ID == "" {
		return nil
	}
	open, err := c.q.ListOpenPendingDamages(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the pending damage: %w", err)
	}
	for _, p := range open {
		if p.Status != pendingAwaitingRoll || !emptyHit(p) {
			continue
		}
		if err := s.closeEmptyHit(ctx, c, p); err != nil {
			return err
		}
	}
	return nil
}

// closeEmptyHit lands a hit of 0: no hit points change, no concentration save and no line, and the rider the attack's plan
// has is offered, tied to the row.
func (s *Service) closeEmptyHit(ctx context.Context, c *combatTx, p playdb.PendingDamage) error {
	if _, err := c.q.SetPendingDamageStatus(ctx, playdb.SetPendingDamageStatusParams{ID: p.ID, Status: pendingApplied, ResolvedAt: &c.now}); err != nil {
		return fmt.Errorf("close the hit: %w", err)
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	target, ok := combatantByID(cs, p.TargetID)
	if !ok {
		return nil
	}
	return s.offerCreatureRider(ctx, c, target, damageLanded{
		attacker: conv.OrZero(p.AttackerID), key: p.AttackKey, pending: p, hit: damageHit{Pending: p.ID, Target: target.ID},
	})
}

// emptyHitBack takes back the offer a hit with no damage got when it closed, when the undo makes it wait again.
func (u *undoer) emptyHitBack(ctx context.Context, pending string) error {
	if pending == "" {
		return nil
	}
	p, err := u.c.q.GetPendingDamage(ctx, playdb.GetPendingDamageParams{EncounterID: u.c.enc.ID, ID: pending})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find the pending damage: %w", err)
	}
	if !emptyHit(p) {
		return nil
	}
	return u.ridersBack(ctx, pending)
}
