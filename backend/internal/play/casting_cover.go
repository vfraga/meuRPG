package play

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	maplink "github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/reach"
	"github.com/PuraFome/meuRPG/backend/internal/play/rulewarn"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A spell cast outside a combat does not reach a creature behind total cover (SRD 5.1, "A Clear Path to the Target"), as in a combat (RN-32).
// A player's cast is measured on the walls the player knows of the session's current map (RN-10), the master's on the map's
// walls; the master's past them is warned (TOTAL_COVER).
// What the players see is read before the transaction opens, never inside it, as a combat does; the master's cast reads it to
// say whether the caster's player knows the cover gone past.

// errMapStale says the session's map changed after the sight was read: the cast reads it again (not errSightStale, which write retries).
var errMapStale = errors.New("the session's map changed after the sight was read")

// castSight is the open session's map and what the players see of it now, nil for a map with no fog or no map. The
// known terrain of a player who casts is read with it, as sightForWrite does, so the transaction finds it read.
func (s *Service) castSight(ctx context.Context, m authz.Membership) (string, maplink.CombatSight, error) {
	mapID, sight, err := s.npcCheckSight(ctx, m.CampaignID)
	if err != nil || sight == nil {
		return mapID, nil, err
	}
	if _, err := (&fogSight{sight: sight}).knownTerrain(ctx, nil, viewerOf(m)); err != nil {
		return "", nil, err
	}
	return mapID, sight, nil
}

// writeOutside is write for a cast outside a combat: a player's cast reads the sight of the session's map first and carries it
// into the transaction, which refuses it (errMapStale) when the session's map is no longer the one it was read for, and then
// the sight is read again, at most maxSightTries times.
func (s *Service) writeOutside(ctx context.Context, w combatWrite, do func(c *combatTx) (any, error)) (combatResult, error) {
	for try := 1; ; try++ {
		mapID, sight, err := s.castSight(ctx, w.m)
		master := viewerOf(w.m).mayGoPast() // whose cast never depends on this read
		if err != nil && !master {
			return combatResult{}, err
		}
		res, err := s.write(ctx, w, func(c *combatTx) (any, error) {
			stale := s.fog != nil && conv.OrZero(c.session.CurrentMapID) != mapID
			if stale && !master {
				return nil, errMapStale
			}
			c.mapSight, c.sightLost = sight, stale || err != nil
			return do(c)
		})
		if errors.Is(err, errMapStale) {
			if try >= maxSightTries {
				return combatResult{}, connect.NewError(connect.CodeAborted, errors.New("the session keeps changing: try again"))
			}
			continue
		}
		return res, err
	}
}

// knownTerrain is the terrain the viewer knows of the session's current map: the map's own for the master, and for a player
// what they know of it (the players' map without the fog, that is, with no sight); false without a map, a grid or a source of terrain.
func (s *Service) knownTerrain(ctx context.Context, tx pgx.Tx, session playdb.GameSession, v combatViewer, sight maplink.CombatSight) (grid.Terrain, bool, error) {
	if s.terrain == nil || session.CurrentMapID == nil {
		return grid.Terrain{}, false, nil
	}
	t, err := s.terrain.Terrain(ctx, tx, session.CampaignID, *session.CurrentMapID)
	if connect.CodeOf(err) == connect.CodeNotFound || (err == nil && errors.Is(t.Validate(), grid.ErrBadGrid)) { // no map, or no usable grid
		return grid.Terrain{}, false, nil
	}
	if err != nil {
		return grid.Terrain{}, false, fmt.Errorf("read the map's terrain: %w", err)
	}
	if !v.readsKnownWalls() {
		return t, true, nil
	}
	if sight == nil {
		return t.ForPlayers(), true, nil
	}
	known, err := sight.KnownTerrain(ctx, tx, v.userID)
	if err != nil {
		return grid.Terrain{}, false, fmt.Errorf("read the terrain the player knows: %w", err)
	}
	if known.Grid != t.Grid {
		return t.ForPlayers(), true, nil
	}
	return known, true, nil
}

// coverFrom says whether a character stands behind total cover from the caster, on the terrain the viewer knows (knownTerrain); false without a map, a grid or a token.
func (s *Service) coverFrom(ctx context.Context, tx pgx.Tx, session playdb.GameSession, v combatViewer, casterID string, pos map[string]grid.Square, sight maplink.CombatSight) (func(string) bool, error) {
	none := func(string) bool { return false }
	if _, placed := pos[casterID]; !placed {
		return none, nil
	}
	t, ok, err := s.knownTerrain(ctx, tx, session, v, sight)
	if err != nil || !ok {
		return none, err
	}
	return reach.BehindCover(t, pos, casterID), nil
}

// coverOnSheet is coverFrom for the cast sheet, which reads a player's sight itself, outside any transaction.
func (s *Service) coverOnSheet(ctx context.Context, session playdb.GameSession, m authz.Membership, casterID string, pos map[string]grid.Square) (cover func(string) bool, err error) {
	var sight maplink.CombatSight
	if viewerOf(m).readsKnownWalls() && s.fog != nil && session.CurrentMapID != nil {
		if sight, err = s.fog.CombatSight(ctx, nil, session.CampaignID, *session.CurrentMapID); err != nil {
			return nil, fmt.Errorf("read what the players see: %w", err)
		}
	}
	return s.coverFrom(ctx, nil, session, viewerOf(m), casterID, pos, sight)
}

// checkCover measures the targets of a spell that is not an area against total cover on the map: a player is refused, and the
// master's cast is noted (TOTAL_COVER), with whether the caster's player knows that cover. pos are the squares of the tokens, read once by the caller.
func (s *Service) checkCover(ctx context.Context, c *combatTx, v combatViewer, plan castPlan, pos map[string]grid.Square) error {
	caster := plan.g.caster
	if plan.osp.Spell.Area || !slices.ContainsFunc(plan.g.targets, func(t link.Character) bool { return t.ID != caster.ID }) {
		return nil
	}
	behind, err := s.coverFrom(ctx, c.tx, c.session, v, plan.g.caster.ID, pos, c.mapSight)
	if err != nil {
		return err
	}
	var known func(string) bool // the cover on the terrain the caster's player knows; nil: none is told
	if v.mayGoPast() && caster.Player && !c.sightLost {
		player := c.actorSight(v, nil, playdb.Combatant{Kind: kindPlayer, UserID: &caster.PlayerUserID})
		if known, err = s.coverFrom(ctx, c.tx, c.session, player, caster.ID, pos, c.mapSight); err != nil {
			return err
		}
	}
	for _, t := range plan.g.targets {
		if !behind(t.ID) {
			continue
		}
		covered := rulewarn.Break{Rule: playv1.MasterRule_MASTER_RULE_TOTAL_COVER, Breaker: plan.g.caster.ID, Target: t.ID}
		if err := c.warn.Take(v.mayGoPast(), covered, errCoverTotal()); err != nil {
			return err
		}
		c.warn.NoteCover(known == nil || !known(t.ID), nil)
	}
	return nil
}
