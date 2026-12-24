package play

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/sunlit"
	"github.com/PuraFome/meuRPG/backend/internal/play/zonedef"
)

// The sunlight of a combat (RN-20, RN-29) is the master's switch: a creature with Sunlight Sensitivity or Weakness
// rolls at a disadvantage while it stands in it (sunlight.go). The state is the master's alone: a player reads
// none of it, only the roll's result, so the write goes to the master's screen and its event is secret.

// SetSunlight implements playv1connect.CombatServiceHandler.
func (s *Service) SetSunlight(
	ctx context.Context,
	req *connect.Request[playv1.SetSunlightRequest],
) (*connect.Response[playv1.SetSunlightResponse], error) {
	m, key, encID, err := masterCall(ctx, req.Msg.GetCampaignId(), req.Msg.GetIdempotencyKey(), req.Msg.GetEncounterId())
	if err != nil {
		return nil, err
	}
	res, err := s.write(ctx, combatWrite{m: m, key: key, hash: idem.Hash(req.Msg), kind: eventSunlightSet, encounterID: encID}, func(c *combatTx) (any, error) {
		return sunlightWrite(ctx, c, req.Msg)
	})
	if err != nil {
		return nil, s.dbError(ctx, "set the sunlight", err)
	}
	out, err := s.finish(ctx, m, res, func(_ context.Context, d *encounterData) { s.publishEncounterChangedToMaster(ctx, m.CampaignID, d.enc) })
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.SetSunlightResponse{Encounter: out}), nil
}

// sunlightWrite is the change of SetSunlight. Turning the sunlight off keeps the scope and the squares.
func sunlightWrite(ctx context.Context, c *combatTx, req *playv1.SetSunlightRequest) (any, error) {
	if err := notEnded(c.enc); err != nil {
		return nil, err
	}
	scope, squares, err := sunlit.Next(gridOfSun(c.enc), req)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	enc, err := c.q.SetEncounterSunlight(ctx, playdb.SetEncounterSunlightParams{
		ID: c.enc.ID, SunlightOn: req.GetOn(), SunlightScope: scope, SunlightSquares: zonedef.SquaresToJSON(squares),
	})
	if err != nil {
		return nil, fmt.Errorf("set the encounter's sunlight: %w", err)
	}
	c.enc = enc
	return actionEvent{Round: enc.Round, Secret: true, SunlightOn: enc.SunlightOn, SunlightScope: enc.SunlightScope, SunlightSquares: len(squares)}, nil
}

// gridOfSun is what the sunlight's squares are read on.
func gridOfSun(enc playdb.Encounter) sunlit.Grid {
	return sunlit.Grid{Scope: enc.SunlightScope, Theatre: isTheatre(enc), Columns: enc.GridColumns, Rows: enc.GridRows, Squares: zonedef.SquaresOfJSON(enc.SunlightSquares)}
}

// sunlightView sets the sunlight on the master's view; a player reads none of it (RN-20, RN-29).
func (d *encounterData) sunlightView(v combatViewer, out *playv1.Encounter) {
	if !v.master {
		return
	}
	sunlit.Show(d.enc.SunlightOn, gridOfSun(d.enc), out)
}
