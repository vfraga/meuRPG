package play

// The grapple of a creature's hit (#1476): the hold's row, the restraint that comes and leaves with it, and the
// warning at the attack roll. The rules over plain values are in play/statblock.

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/statblock"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

const condGrappled, condRestrained = statblock.CondGrappled, statblock.CondRestrained

// holdOfGrappled is the hold on the grappled combatant, the zero value when there is none.
func holdOfGrappled(ctx context.Context, c *combatTx, grappled string) (playdb.CombatHold, error) {
	h, err := c.q.GetHold(ctx, grappled)
	if errors.Is(err, pgx.ErrNoRows) {
		return playdb.CombatHold{}, nil
	}
	if err != nil {
		return h, fmt.Errorf("read the hold: %w", err)
	}
	return h, nil
}

func holdsAs(holds []playdb.CombatHold) []statblock.Hold {
	out := make([]statblock.Hold, len(holds))
	for i, h := range holds {
		out[i] = statblock.Hold{Grappler: h.GrapplerID, Grappled: h.GrappledID, Action: conv.OrZero(h.ActionKey)}
	}
	return out
}

// keepHeldRestraint keeps the creature restrained when a lasting effect that did so ends and its hold still does.
func keepHeldRestraint(ctx context.Context, c *combatTx, cb playdb.Combatant, conditions []string) ([]string, error) {
	if !slices.Contains(cb.EffectConditions, condRestrained) || slices.Contains(conditions, condRestrained) {
		return conditions, nil
	}
	h, err := holdOfGrappled(ctx, c, cb.ID)
	if err != nil || !h.Restrained {
		return conditions, err
	}
	return append(conditions, condRestrained), nil
}

// applyGrapple makes the target Grappled by the grappler, restrained too when the grip says so and the target is not
// immune, and keeps who holds it; UpsertHold says when taken_ft is not 0.
func applyGrapple(ctx context.Context, c *combatTx, grappler, target playdb.Combatant, escapeDC *int32, madeBy string, action *string, restrains bool) error {
	old, err := holdOfGrappled(ctx, c, target.ID)
	if err != nil {
		return err
	}
	if old.GrapplerID == grappler.ID && action == nil { // by hand on one it holds already: the attack's hold stays the attack's
		action, restrains = old.ActionKey, old.Restrained
	}
	if restrains {
		immune, err := c.immuneToCondition(ctx, target, condRestrained)
		if err != nil {
			return err
		}
		restrains = !immune
	}
	conditions, byHold := statblock.Restraint(withCondition(target.Conditions, condGrappled), target.EffectConditions, old.Restrained, restrains)
	if err := setConditionsOf(ctx, c, target, conditions); err != nil {
		return err
	}
	cs, err := listCombatants(ctx, c) // the feet are between the spaces the two hold, mounts included
	if err != nil {
		return err
	}
	ft, _ := distanceFt(cs, grappler, target)
	if err := c.q.UpsertHold(ctx, playdb.UpsertHoldParams{
		GrappledID: target.ID, EncounterID: c.enc.ID, GrapplerID: grappler.ID, EscapeDc: escapeDC, CreatedAt: c.now, ActionKey: action, Restrained: byHold, MadeBy: madeBy, ReachRule: int32(playv1.MasterRule_MASTER_RULE_REACH), Feet: ft,
	}); err != nil {
		return fmt.Errorf("keep the hold: %w", err)
	}
	return nil
}

// releaseHold ends a grapple: the condition, the restraint the hold gave and the hold go.
func releaseHold(ctx context.Context, c *combatTx, grappled playdb.Combatant, h playdb.CombatHold) error {
	if err := setConditionsOf(ctx, c, grappled, statblock.LetGo(grappled.Conditions, grappled.EffectConditions, h.Restrained)); err != nil {
		return err
	}
	if err := c.q.DeleteHold(ctx, grappled.ID); err != nil {
		return fmt.Errorf("end the hold: %w", err)
	}
	return nil
}

// giveHoldsBack puts back the holds an undone action had ended, with the conditions they gave, when both creatures are
// still in the fight and the grappled one was not taken again. An event with none (an older one) has nothing to put back.
func giveHoldsBack(ctx context.Context, c *combatTx, ended []playdb.CombatHold) error {
	if len(ended) == 0 {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	by := combatantsByID(cs)
	for _, h := range ended {
		grappled, ok := by[h.GrappledID]
		if _, there := by[h.GrapplerID]; !ok || !there {
			continue
		}
		rows, err := c.q.RestoreHold(ctx, playdb.RestoreHoldParams(h))
		if err != nil {
			return fmt.Errorf("put the hold back: %w", err)
		}
		if rows == 0 {
			continue
		}
		conditions, _ := statblock.Restraint(withCondition(grappled.Conditions, condGrappled), grappled.EffectConditions, false, h.Restrained)
		if err := setConditionsOf(ctx, c, grappled, conditions); err != nil {
			return err
		}
	}
	return nil
}

// noteGripAtApply asks the limit again at "Aplicar", for a hold made since the roll; a master who went past it at that
// attack's roll is not asked again.
func noteGripAtApply(ctx context.Context, c *combatTx, plan rules.ActionPlan, attacker, target, pending string) error {
	holds, err := c.q.ListHolds(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the holds: %w", err)
	}
	full := statblock.GripFull(holdsAs(holds), plan, attacker, target)
	if full == nil {
		return nil
	}
	passed, err := c.q.RollPassedRule(ctx, playdb.RollPassedRuleParams{EncounterID: &c.enc.ID, Pending: pending, Rule: int32(full.Rule)})
	if err != nil {
		return fmt.Errorf("read the rules of the attack: %w", err)
	}
	if passed {
		c.warn.Inherit(attacker, full.Rule)
	}
	c.warn.Note(*full)
	return nil
}

// checkGrip is the attack roll of an attack that holds as many as it takes already: a player is refused and the master
// is warned.
func (f *attackFlow) checkGrip(ctx context.Context) error {
	if f.v.answersForPlayer() {
		return nil
	}
	holds, err := f.c.q.ListHolds(ctx, f.c.enc.ID)
	if err != nil || len(holds) == 0 {
		return err
	}
	plan, ok, err := f.s.planOfAttack(ctx, f.c, f.attacker, f.attackKey, false)
	if err != nil || !ok {
		return err
	}
	full := statblock.GripFull(holdsAs(holds), plan, f.attacker.ID, f.target.ID)
	if full == nil {
		return nil
	}
	return f.c.warn.Take(f.v.mayGoPast(), *full, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ATTACK_ALREADY_HOLDS, "the creature already holds as many as this attack takes"))
}
