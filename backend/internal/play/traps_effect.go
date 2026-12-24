package play

import (
	"context"

	"github.com/PuraFome/meuRPG/backend/internal/play/traprolls"
)

// The arithmetic of a fired trap is play/traprolls; here are its names in play and the Service's part of the dice.

// trapTarget, trapOutcome and trapSaveRoll are the traprolls types with play's effect die.
type (
	trapTarget   = traprolls.Target[effectDie]
	trapOutcome  = traprolls.Outcome[effectDie]
	trapSaveRoll = traprolls.SaveRoll[effectDie]
)

// trapExtraDice rolls the dice an effect adds to a creature's saving throw against a trap: the app
// rolls them for everyone, as it rolls the trap's d20.
func (s *Service) trapExtraDice(dd []effectDie) ([]effectDie, int, error) {
	return s.rollEffectDice(rollInput{inApp: true}, dd, nil)
}

// spendTrapDice ends the effects whose die a creature's saving throw against the trap used.
func (s *Service) spendTrapDice(ctx context.Context, c *combatTx, outcomes []trapOutcome) error {
	for _, o := range outcomes {
		for _, sv := range o.Saves {
			if err := s.spendOnceEffects(ctx, c, sv.Extra); err != nil {
				return err
			}
		}
	}
	return nil
}
