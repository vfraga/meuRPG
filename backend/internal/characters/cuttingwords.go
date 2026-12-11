package characters

import (
	"context"
	"log/slog"
	"slices"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/characters/charactersdb"
	"github.com/PuraFome/meuRPG/backend/internal/platform/db"
	"github.com/PuraFome/meuRPG/backend/internal/platform/logging"
	"github.com/PuraFome/meuRPG/backend/internal/platform/uid"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// SetCuttingWords implements charactersv1connect.CharacterServiceHandler.
func (s *Service) SetCuttingWords(
	ctx context.Context,
	req *connect.Request[charactersv1.SetCuttingWordsRequest],
) (*connect.Response[charactersv1.SetCuttingWordsResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	id, ok := uid.Canonical(req.Msg.GetCharacterId())
	if !ok {
		return nil, errCharacterNotFound()
	}
	if req.Msg.Ask == nil && req.Msg.Allies == nil {
		return nil, invalidArgument(fieldErr("ask", "or allies is required"))
	}
	if req.Msg.Ask != nil && !knownCuttingWordsAsk(req.Msg.GetAsk()) {
		return nil, invalidArgument(fieldErr("ask", "must be one of the settings"))
	}
	var revision int32
	var changed bool
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		revision, changed, err = s.cuttingWordsIn(ctx, tx, m, id, req.Msg)
		return err
	})
	if err != nil {
		return nil, s.dbError(ctx, "change the Cutting Words settings", err)
	}
	if changed && s.reviewHost != nil {
		s.reviewHost.PublishOpenEncounterChanged(ctx, m.CampaignID) // the other person's combat view reads the new settings
	}
	logging.Event(ctx, s.logger, "character.cutting_words", slog.String("character_id", id), slog.Bool("by_master", isMaster(m)))
	return connect.NewResponse(&charactersv1.SetCuttingWordsResponse{Revision: revision}), nil
}

// knownCuttingWordsAsk says the ask is one of the settings: a number the enum does not name (99) is no setting, as
// UNSPECIFIED is none.
func knownCuttingWordsAsk(a charactersv1.CuttingWordsAsk) bool {
	_, named := charactersv1.CuttingWordsAsk_name[int32(a)]
	return named && a != charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_UNSPECIFIED
}

// cuttingWordsIn is the transaction of SetCuttingWords: the character locked, the sheet checked to be a full one with
// Cutting Words, and the sheet written with only the two settings changed. A locked sheet takes it.
func (s *Service) cuttingWordsIn(ctx context.Context, tx pgx.Tx, m authz.Membership, id string, msg *charactersv1.SetCuttingWordsRequest) (int32, bool, error) {
	q := s.queries.WithTx(tx)
	current, err := visibleForUpdate(ctx, q, m, id)
	if err != nil {
		return 0, false, err
	}
	if current.Status == statusDead {
		return 0, false, errBlocked(charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_CHARACTER_DEAD, current.ID)
	}
	stored, err := loadSheet(current.ID, current.Sheet)
	if err != nil {
		return 0, false, err
	}
	full := stored.GetFull()
	if full == nil {
		return 0, false, invalidArgument(fieldErr("character_id", "is a character with a basic sheet, which has no Cutting Words"))
	}
	content, err := s.contentFor(ctx, tx, m.CampaignID)
	if err != nil {
		return 0, false, wrap("read rules content", err)
	}
	if !slices.ContainsFunc(rules.Derive(buildOf(full), content).Features, func(f rules.Feature) bool { return f.Key == "feature:cutting-words" }) {
		return 0, false, invalidArgument(fieldErr("character_id", "is a character without Cutting Words"))
	}
	next := proto.CloneOf(full)
	if msg.Ask != nil {
		next.CuttingWordsAsk = msg.GetAsk()
	}
	if msg.Allies != nil {
		next.CuttingWordsAllies = msg.GetAllies()
	}
	if proto.Equal(next, full) {
		return current.Revision, false, nil // already as asked: the revision stays
	}
	doc, err := storeJSON.Marshal(&charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: next}})
	if err != nil {
		return 0, false, wrap("encode a sheet", err)
	}
	row, err := q.UpdateCharacterSheet(ctx, charactersdb.UpdateCharacterSheetParams{
		CampaignID: m.CampaignID, ID: current.ID, Revision: current.Revision, Name: current.Name, Sheet: doc, Now: s.now(),
	})
	if err != nil {
		return 0, false, wrap("update sheet", err)
	}
	return row.Revision, true, nil
}
