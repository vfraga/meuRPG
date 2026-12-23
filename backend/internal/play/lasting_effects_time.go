package play

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"uuid"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/play/castrow"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

const eventGameTimeAdvanced = "game_time_advanced"

// maxGameTimeStep is the most a call moves game time on: a day.
const maxGameTimeStep = 24 * 3600

type gameTimeEvent struct {
	Seconds int32         `json:"seconds"`
	Ended   int32         `json:"ended"`
	Told    *castrow.Told `json:"told,omitempty"`
}

// AdvanceGameTime implements playv1connect.LastingEffectServiceHandler.
func (s *Service) AdvanceGameTime(
	ctx context.Context,
	req *connect.Request[playv1.AdvanceGameTimeRequest],
) (*connect.Response[playv1.AdvanceGameTimeResponse], error) {
	m, err := authz.RequireCampaignRole(ctx, req.Msg.GetCampaignId(), authz.RoleMaster)
	if err != nil {
		return nil, err
	}
	key, err := uuid.Parse(req.Msg.GetIdempotencyKey())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("idempotency_key must be a UUID"))
	}
	if req.Msg.GetSeconds() < 1 || req.Msg.GetSeconds() > maxGameTimeStep {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("seconds must be 1 to 86400"))
	}
	keyText, hash := key.String(), idem.Hash(req.Msg)
	var done gameTimeDone
	err = s.txOpen(ctx, m.CampaignID, func(tx pgx.Tx, h *hints, session playdb.GameSession) error {
		done = gameTimeDone{}
		return s.advanceGameTimeIn(ctx, tx, h, session, m, keyText, hash, req.Msg.GetSeconds(), &done)
	})
	if err != nil {
		return nil, s.dbError(ctx, "move game time on", err)
	}
	return connect.NewResponse(&playv1.AdvanceGameTimeResponse{EffectsEnded: done.ended}), nil
}

// gameTimeDone is what the transaction of AdvanceGameTime leaves for the answer.
type gameTimeDone struct {
	ended int32
}

// advanceGameTimeIn is the transaction of AdvanceGameTime (the session is locked): the same key again answers with what
// the first call did; a combat that runs stops it. It collects what the streams are told.
func (s *Service) advanceGameTimeIn(ctx context.Context, tx pgx.Tx, h *hints, session playdb.GameSession, m authz.Membership, keyText string, hash *string, seconds int32, done *gameTimeDone) error {
	q := s.queries.WithTx(tx)
	first, again, err := eventByKey(ctx, q, session.ID, keyText, eventGameTimeAdvanced, hash)
	if err != nil {
		return err
	}
	if again {
		var ev gameTimeEvent
		_ = json.Unmarshal(first.Payload, &ev)
		done.ended = ev.Ended
		h.replay()
		return s.tellEffects(ctx, tx, h, m.CampaignID, ev.Told, nil)
	}
	if err := activeCombatBlocks(ctx, q, session.ID); err != nil {
		return err
	}
	before, err := q.ListCharacterEffectsOfCampaign(ctx, m.CampaignID)
	if err != nil {
		return fmt.Errorf("list the effects: %w", err)
	}
	c, err := s.openTx(ctx, combatTx{tx: tx, q: q, session: session, now: s.now(), kind: eventGameTimeAdvanced, actorUserID: m.UserID, svc: s, master: true, hints: h})
	if err != nil {
		return err
	}
	if err := s.advanceGameTime(ctx, c, seconds); err != nil {
		return err
	}
	after, err := q.ListCharacterEffectsOfCampaign(ctx, m.CampaignID)
	if err != nil {
		return fmt.Errorf("list the effects: %w", err)
	}
	done.ended = int32(len(before) - len(after)) //nolint:gosec // a handful of effects
	told, err := s.toldBy(ctx, c)
	if err != nil {
		return err
	}
	if err := s.appendKeyedEvent(ctx, q, keyedEvent{sessionID: session.ID, kind: eventGameTimeAdvanced, userID: m.UserID, key: keyText, hash: hash}, gameTimeEvent{Seconds: seconds, Ended: done.ended, Told: told}); err != nil {
		return err
	}
	return s.tellEffects(ctx, tx, h, m.CampaignID, told, c.told)
}
