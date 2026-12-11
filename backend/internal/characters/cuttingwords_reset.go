package characters

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/characters/charactersdb"
	"github.com/PuraFome/meuRPG/backend/internal/platform/uid"
)

// ResetCuttingWordsAllies implements play.CombatRoster: the bard's switch "Também nas jogadas de aliados" goes off when a combat
// that held the character ends or the character leaves it. The sheet is written as SetCuttingWords writes it (the revision rises),
// and only when the switch was on: a basic sheet, a sheet with the switch off and a character that is gone are not written.
func (s *Service) ResetCuttingWordsAllies(ctx context.Context, tx pgx.Tx, campaignID, characterID string) error {
	id, ok := uid.Canonical(characterID)
	if !ok {
		return nil
	}
	q := s.queries.WithTx(tx)
	row, err := q.GetCharacterForUpdate(ctx, charactersdb.GetCharacterForUpdateParams{CampaignID: campaignID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return wrap("read character", err)
	}
	stored, err := loadSheet(row.ID, row.Sheet)
	if err != nil {
		return err
	}
	if !stored.GetFull().GetCuttingWordsAllies() {
		return nil
	}
	next := proto.CloneOf(stored.GetFull())
	next.CuttingWordsAllies = false
	doc, err := storeJSON.Marshal(&charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: next}})
	if err != nil {
		return wrap("encode a sheet", err)
	}
	if _, err := q.UpdateCharacterSheet(ctx, charactersdb.UpdateCharacterSheetParams{
		CampaignID: campaignID, ID: row.ID, Revision: row.Revision, Name: row.Name, Sheet: doc, Now: s.now(),
	}); err != nil {
		return wrap("update sheet", err)
	}
	return nil
}
