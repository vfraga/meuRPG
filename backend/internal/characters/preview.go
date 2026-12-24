package characters

import (
	"context"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/characters/charactersdb"
	"github.com/PuraFome/meuRPG/backend/internal/platform/uid"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// PreviewCharacter implements charactersv1connect.CharacterServiceHandler.
//
// It derives a sheet that is being created or edited and writes nothing, so it
// runs no transaction: it reads through the pool. It accepts the callers and
// sheets that the save it previews accepts (CreateCharacter without a
// character ID, UpdateCharacter with one), through the same checks, so it never
// shows a sheet the save refuses and never tells anyone more than the save
// would (RN-10). The ability method (RN-24) and the portrait are not checked:
// they do not change the numbers, and the save checks them.
func (s *Service) PreviewCharacter(
	ctx context.Context,
	req *connect.Request[charactersv1.PreviewCharacterRequest],
) (*connect.Response[charactersv1.PreviewCharacterResponse], error) {
	m, err := authz.RequireCampaignMemberOrPending(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	content, err := s.contentFor(ctx, nil, m.CampaignID)
	if err != nil {
		return nil, s.dbError(ctx, "read rules content", err)
	}
	var sheet *charactersv1.CharacterSheet
	var row charactersdb.Character // of a sheet being made: its kind alone
	if req.Msg.GetCharacterId() == "" {
		kind, ok := kindToDB[req.Msg.GetKind()]
		if !ok {
			return nil, invalidArgument(fieldErr("kind", "is required"))
		}
		row.Kind = kind
		if err := checkCreatorKindFor(m, kind, req.Msg.GetForPlayer()); err != nil {
			return nil, err
		}
		if sheet, err = checkNewSheetOf(content, m, pickKeysOnly, kind, req.Msg.GetSheet(), false); err != nil {
			return nil, err
		}
	} else if sheet, row, err = s.checkEditedSheetFor(ctx, m, content, pickKeysOnly, req.Msg.GetCharacterId(), req.Msg.GetSheet()); err != nil {
		return nil, err
	}
	r := reader{master: isMaster(m), name: row.Name} // a sheet being made has no name yet: its sentences say "o personagem"
	var derived rules.Derived
	if full := sheet.GetFull(); full != nil {
		if derived, err = s.previewDerived(ctx, content, req.Msg.GetCharacterId(), full, row.Kind != kindPlayer); err != nil {
			return nil, s.dbError(ctx, "read the infusions of a character to preview its sheet", err)
		}
	} else {
		derived = basicDerived(content, sheet.GetBasic())
	}
	return connect.NewResponse(&charactersv1.PreviewCharacterResponse{Derived: r.derived(derived)}), nil
}

// previewDerived derives the full sheet a preview shows. The sheet of a character that exists is derived with the
// character's live infusion records, as the save would show it; a sheet being made has none.
func (s *Service) previewDerived(ctx context.Context, content *rules.Content, characterID string, full *charactersv1.FullSheet, npc bool) (rules.Derived, error) {
	build := buildOf(full)
	build.NotPlayerCharacter = npc
	if id, ok := uid.Canonical(characterID); ok {
		var err error
		if build, err = s.withInfusions(ctx, s.queries, id, build); err != nil {
			return rules.Derived{}, err
		}
	}
	return rules.Derive(build, content), nil
}

// checkEditedSheet is what UpdateCharacter checks before it writes, for the
// character id: the caller sees it (otherwise not_found), may edit its sheet
// now (RN-01), the sheet fits the row's kind, and no choice is new that is
// kept out, closed, unfit or archived or switched off, judged against the stored
// sheet. The permission answers come first and the stored sheet is read once; the
// picks are checked once, by refuseNewChoices.
// mode says whether a new pick no list places is refused (pickFit, the save) or not (pickKeysOnly: the previews answer the
// lists of the draft and the save refuses the pick).
// It returns the checked sheet.
func (s *Service) checkEditedSheetFor(ctx context.Context, m authz.Membership, content *rules.Content, mode pickMode, characterID string, raw *charactersv1.CharacterSheet) (*charactersv1.CharacterSheet, charactersdb.Character, error) {
	id, ok := uid.Canonical(characterID)
	if !ok {
		return nil, charactersdb.Character{}, errCharacterNotFound()
	}
	sheet, err := checkSheet(content, raw)
	if err != nil {
		return nil, charactersdb.Character{}, invalidArgument(err)
	}
	row, err := s.queries.GetCharacter(ctx, charactersdb.GetCharacterParams{CampaignID: m.CampaignID, ID: id})
	if err != nil {
		return nil, charactersdb.Character{}, s.dbError(ctx, "read a character to preview its sheet", err)
	}
	if !canSee(m, row.Kind, row.Status, row.PlayerUserID) {
		return nil, charactersdb.Character{}, errCharacterNotFound()
	}
	if !mayEditSheet(m, row) {
		return nil, charactersdb.Character{}, errBlocked(blockedReason(characterState(row.Status, row.SheetLockedAt)), row.ID)
	}
	if err := checkSheetKind(row.Kind, sheet); err != nil {
		return nil, charactersdb.Character{}, invalidArgument(err)
	}
	stored, err := loadSheet(row.ID, row.Sheet)
	if err != nil {
		return nil, charactersdb.Character{}, s.dbError(ctx, "read a character to preview its sheet", err)
	}
	if err := refuseNewChoices(content, m, mode, row.ID, stored.GetFull(), sheet.GetFull()); err != nil {
		return nil, charactersdb.Character{}, err
	}
	return sheet, row, nil
}
