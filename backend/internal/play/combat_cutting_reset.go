package play

import (
	"context"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// resetCuttingWords turns the Cutting Words allies switch off on the sheet of each player's character among who: the switch lasts
// for the combat, so it goes when the combat ends or the character leaves it.
func (s *Service) resetCuttingWords(ctx context.Context, c *combatTx, who []playdb.Combatant) error {
	for _, w := range who {
		if w.Kind != kindPlayer {
			continue
		}
		if err := s.roster.ResetCuttingWordsAllies(ctx, c.tx, c.session.CampaignID, w.CharacterID); err != nil {
			return err
		}
	}
	return nil
}
