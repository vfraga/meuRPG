package play

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/statblock"
)

// The damage figure an attack of a stat block rolls (#1034, statblock.InForce). Every road to an attack comes through the attack's flow, so the figure goes with every roll of it.

// checkFigure reads the figure the master asks for and keeps it with the choices the attacker has.
func (f *attackFlow) checkFigure(context.Context) error {
	f.chosen = f.attacker.AttackFigures
	if f.req.Figure == nil {
		return nil
	}
	if !f.v.mayGoPast() {
		return connect.NewError(connect.CodePermissionDenied, errors.New("the master chooses the damage figure"))
	}
	var ok bool
	if f.chosen, ok = statblock.Choose(f.plan, f.attack, f.chosen, f.req.GetFigure()); !ok {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("figure is not one the attack has to choose"))
	}
	return nil
}

// applyFigure gives the attack the dice of the figure in force.
func (f *attackFlow) applyFigure() {
	dist, both := distanceFt(f.cs, f.attacker, f.coverTarget)
	f.attack, f.figure = statblock.InForce(f.plan, f.attack, statblock.State{
		Chosen: f.chosen, HalfHP: halfHitPoints(f.attacker),
		AtRange: both && !isTheatre(f.c.enc) && !f.call.opportunity() && statblock.AtRange(f.attack, int(dist)),
	})
}

// keepFigure keeps the choice the roll used, hit or miss, and notes what it was for the undo.
func (f *attackFlow) keepFigure(ctx context.Context) error {
	before := f.attacker.AttackFigures
	if slices.Equal(before, f.chosen) {
		return nil
	}
	if before == nil {
		before = []string{}
	}
	if err := f.c.q.SetCombatantAttackFigures(ctx, playdb.SetCombatantAttackFiguresParams{ID: f.attacker.ID, AttackFigures: f.chosen}); err != nil {
		return fmt.Errorf("keep the damage figure: %w", err)
	}
	f.out.made.FiguresBefore = &before
	return nil
}

// storedFigure is the kind of a pending damage's figure as its column keeps it: NULL for the first one.
func storedFigure(kind string) *string {
	if kind == "" {
		return nil
	}
	return &kind
}
