package play

import (
	"context"
	"fmt"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/space"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A creature the terrain leaves less than its whole space squeezes (SRD 5.1, "Squeezing into a Smaller Space"). Its row
// keeps what it does not hold (space.Pack), worked out when a change of the combat opens and when it settles.

// The label of a squeezing creature, with no effect behind it.
const (
	squeezedLabelID = "squeezed"
	squeezedLabelPt = "Espremido"
)

// settleSpaces writes the rows whose space the terrain holds differently now.
func (s *Service) settleSpaces(ctx context.Context, c *combatTx) error {
	if c.enc.ID == "" || isTheatre(c.enc) {
		return nil
	}
	rows, err := c.q.ListSpaces(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the spaces: %w", err)
	}
	cs := make([]playdb.Combatant, len(rows))
	for i, r := range rows {
		cs[i] = playdb.Combatant{ID: r.ID, Size: r.Size, GridCol: r.GridCol, GridRow: r.GridRow, MountedOnID: r.MountedOnID, Hidden: r.Hidden, SpaceOff: r.SpaceOff}
	}
	now, err := s.standingNow(ctx, c, cs)
	if err != nil {
		return err
	}
	for i := range now {
		if conv.OrZero(now[i].SpaceOff) == conv.OrZero(cs[i].SpaceOff) {
			continue
		}
		if err := c.q.SetCombatantSpace(ctx, playdb.SetCombatantSpaceParams{ID: now[i].ID, SpaceOff: now[i].SpaceOff}); err != nil {
			return fmt.Errorf("keep a space: %w", err)
		}
	}
	return nil
}

// standingNow is cs with each creature's space as it stands on its square now, for a change that goes on after a move.
// The terrain is read only when a creature bigger than one square is placed, and once in a change: only a door the change
// opens alters the squares a creature can stand on.
func (s *Service) standingNow(ctx context.Context, c *combatTx, cs []playdb.Combatant) ([]playdb.Combatant, error) {
	if isTheatre(c.enc) || !slices.ContainsFunc(cs, func(x playdb.Combatant) bool {
		return x.SpaceOff != nil || placed(x) && !x.Dismissed && sizeToGrid[sizeKey(x.Size)].Side() > 1
	}) {
		return cs, nil
	}
	t, err := s.spaceGround(ctx, c)
	if err != nil {
		return nil, err
	}
	return standing(cs, t), nil
}

func (s *Service) spaceGround(ctx context.Context, c *combatTx) (grid.Terrain, error) {
	if c.spaceTerrain == nil {
		t, err := s.terrainOf(ctx, c.tx, c.session.CampaignID, c.enc)
		if err != nil {
			return grid.Terrain{}, err
		}
		c.spaceTerrain = &t
	}
	return *c.spaceTerrain, nil
}

// groundFor is spaceGround when one of cs takes more than a square, else the zero Terrain, which holds them all.
func (s *Service) groundFor(ctx context.Context, c *combatTx, cs ...playdb.Combatant) (grid.Terrain, error) {
	if !slices.ContainsFunc(cs, func(x playdb.Combatant) bool { return sizeToGrid[sizeKey(x.Size)].Side() > 1 }) {
		return grid.Terrain{}, nil
	}
	return s.spaceGround(ctx, c)
}

// standing is a copy of cs with each SpaceOff worked out on t; a rider carries its mount's.
func standing(cs []playdb.Combatant, t grid.Terrain) []playdb.Combatant {
	out := slices.Clone(cs)
	for i, x := range cs {
		out[i].SpaceOff = nil
		if !placed(x) {
			continue
		}
		veiled := false
		if m := ridingOn(cs, x); m != nil && placed(*m) {
			x, veiled = *m, m.Hidden
		}
		out[i].SpaceOff = space.Stored(t, sizeToGrid[sizeKey(x.Size)], squareOfCombatant(x), veiled)
	}
	return out
}

// squeezes says whether the combatant's row has it squeezing where it stands.
func squeezes(c playdb.Combatant) bool {
	return placed(c) && space.Squeezed(c.SpaceOff, squareOfCombatant(c))
}

// squeezeFor puts on out what the viewer reads of a squeezing creature (RN-10): a rider's is told to who sees the mount.
func squeezeFor(out *playv1.Combatant, c playdb.Combatant, cs []playdb.Combatant, v combatViewer) {
	if m := ridingOn(cs, c); !squeezes(c) || c.MountedOnID != nil && (m == nil || !v.sees(*m)) {
		return
	}
	out.Squeezed = true
	for _, sq := range spaceOf(cs, c).Squares() {
		out.SqueezedSquares = append(out.SqueezedSquares, &playv1.SunlightSquare{Col: conv.Int32(sq.Col), Row: conv.Int32(sq.Row)})
	}
}

func (c *combatTx) readGround() grid.Terrain {
	if c.spaceTerrain == nil {
		return grid.Terrain{}
	}
	return *c.spaceTerrain
}
