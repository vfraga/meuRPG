package play

import (
	"context"
	"fmt"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/seat"
)

// A creature its owner's bonus action commands (#874) has no turn: it sits after its owner (play/seat), is
// 'commanded' while the owner's part runs, and what starts, ends or counts on a turn of it does so with the owner's.

// seatOf is the combatant as play/seat reads it.
func seatOf(c playdb.Combatant) seat.Member {
	return seat.Member{
		ID: c.ID, Owner: c.CharacterID, Commanded: c.ActsOnOwnerBonus, Player: c.Kind == kindPlayer,
		Down: c.Defeated, Idle: c.TurnState == turnIdle, Acting: c.TurnState == turnActing,
	}
}

// turnPartOf is current and the commanded creatures in the turn with it: what one part of the turn is.
func turnPartOf(cs []playdb.Combatant, current playdb.Combatant) []playdb.Combatant {
	out := []playdb.Combatant{current}
	for _, id := range seat.Followers(cs, seatOf, []string{current.ID}) {
		if who, ok := combatantByID(cs, id); ok && who.TurnState != turnIdle {
			out = append(out, who)
		}
	}
	return out
}

// joinCommanded puts in the turn the commanded creatures that joined while their owner's part runs.
func joinCommanded(ctx context.Context, c *combatTx, cs []playdb.Combatant) error {
	if c.enc.Status != statusActive {
		return nil
	}
	for _, id := range seat.Joiners(cs, seatOf) {
		if err := c.q.SetCombatantTurnState(ctx, playdb.SetCombatantTurnStateParams{ID: id, TurnState: turnCommanded}); err != nil {
			return fmt.Errorf("give the creature its owner's part: %w", err)
		}
	}
	return nil
}

// endCommanded ends the part of the creatures that have it with owner's, who leaves the fight while its own runs: the
// turn does not wait for them.
func (s *Service) endCommanded(ctx context.Context, c *combatTx, cs []playdb.Combatant, owner playdb.Combatant) error {
	for _, who := range turnPartOf(cs, owner)[1:] {
		if who.TurnState != turnCommanded {
			continue
		}
		if err := c.q.EndCombatantTurnPart(ctx, who.ID); err != nil {
			return fmt.Errorf("end the creature's part: %w", err)
		}
		if err := s.endedPart(ctx, c, who); err != nil {
			return err
		}
	}
	return nil
}

// passPlaces runs the start and then the end of a turn of the commanded creatures whose owner's place the order
// passes with its owner out of the fight, before the next group's turn starts. newRound is that group's round.
func (s *Service) passPlaces(ctx context.Context, c *combatTx, passed []seat.Passing, newRound int32) error {
	for _, p := range passed {
		round := c.enc.Round
		if p.Wrapped || c.enc.CurrentCombatantID == nil {
			round = newRound
		}
		if err := s.passPlace(ctx, c, p.ID, round); err != nil {
			return err
		}
	}
	return nil
}

// passPlace is passPlaces for one creature, in the round its owner's place is passed.
func (s *Service) passPlace(ctx context.Context, c *combatTx, id string, round int32) error {
	if err := s.startOfTurnEffects(ctx, c, []string{id}, round); err != nil {
		return err
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	who, ok := combatantByID(cs, id)
	if !ok {
		return nil
	}
	if err := s.effectsEndingWith(ctx, c, cs, []playdb.Combatant{who}, round); err != nil {
		return err
	}
	if err := s.zonesAtTurnEnd(ctx, c, who, round); err != nil {
		return err
	}
	return s.openEndSaves(ctx, c, who)
}
