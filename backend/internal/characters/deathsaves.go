package characters

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/PuraFome/meuRPG/backend/internal/characters/charactersdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The death save counts kept with a character's vitals (play.RestKeeper, RN-03). Like the
// other methods of the vitals keeper they take no caller and run in the transaction given.

// failedThrice says the character of the row is at 0 hit points with three failed death saves:
// it is dead, and no rest or hit die gives it anything.
func failedThrice(ctx context.Context, q *charactersdb.Queries, r restRow) (bool, error) {
	if r.view.GetHitPointsCurrent() > 0 {
		return false, nil
	}
	row, err := q.GetKeptDeathSaves(ctx, r.row.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, wrap("read the death saves", err)
	}
	return row.DeathFailures >= combat.DeathSaveGoal, nil
}

// KeptDeathSaves returns the death save counts kept for the character, zeros when there are none.
func (s *Service) KeptDeathSaves(ctx context.Context, tx pgx.Tx, characterID string) (successes, failures int32, err error) {
	row, err := s.queries.WithTx(tx).GetKeptDeathSaves(ctx, characterID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, wrap("read the death saves", err)
	}
	return row.DeathSuccesses, row.DeathFailures, nil
}

// SetKeptDeathSaves keeps the counts with a character at 0 hit points; for a character with hit
// points it keeps nothing.
func (s *Service) SetKeptDeathSaves(ctx context.Context, tx pgx.Tx, characterID string, successes, failures int32) error {
	err := s.queries.WithTx(tx).SetKeptDeathSaves(ctx, charactersdb.SetKeptDeathSavesParams{
		CharacterID: characterID, DeathSuccesses: successes, DeathFailures: failures,
	})
	if err != nil {
		return wrap("keep the death saves", err)
	}
	return nil
}
