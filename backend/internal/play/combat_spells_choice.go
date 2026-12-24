package play

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The condition a spell asks its caster to pick (Blindness/Deafness): one pick for the cast, checked before anything is
// spent, and kept by a readied spell in the event of its Ready.

// conditionPickOf checks the condition picked for the spell: one of its condition_choice, or none for a spell without
// one, which refuses a pick.
func (s *Service) conditionPickOf(ctx context.Context, c *combatTx, spellKey, pick string) (string, error) {
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return "", err
	}
	var choices []string
	if def, ok := content.CombatSpellEffect(spellKey); ok {
		choices = def.ConditionChoice
	}
	if len(choices) == 0 && pick == "" {
		return "", nil
	}
	if !slices.Contains(choices, pick) {
		return "", connect.NewError(connect.CodeInvalidArgument, errors.New("condition_key must be one of the conditions of a spell that asks the caster to pick one"))
	}
	return pick, nil
}

// pickCondition puts the picked condition on the spell of the cast. A release casts with the pick of its Ready.
func (f *castFlow) pickCondition(ctx context.Context) error {
	pick := f.req.GetConditionKey()
	if f.readied != nil {
		held, err := heldPickOf(ctx, f.c.q, f.c.enc.ID, f.readied.row.ID)
		if err != nil {
			return err
		}
		if pick != "" && pick != held {
			return connect.NewError(connect.CodeInvalidArgument, errors.New("a readied spell is released with the condition it was held with: name no condition or that one"))
		}
		pick = held
	}
	var err error
	f.sp.PickedCondition, err = f.s.conditionPickOf(ctx, f.c, f.call.spellKey, pick)
	return err
}

// heldPickOf is the condition picked at the Ready of the readied action, "" for one without.
func heldPickOf(ctx context.Context, q *playdb.Queries, encID, readiedID string) (string, error) {
	events, err := q.ListEncounterEvents(ctx, playdb.ListEncounterEventsParams{EncounterID: &encID, Limit: logEventLimit})
	if err != nil {
		return "", fmt.Errorf("list the combat's events: %w", err)
	}
	for _, e := range events {
		if e.Kind != eventActionReadied {
			continue
		}
		ev, err := readEvent(e.Payload)
		if err != nil {
			return "", err
		}
		if ev.Readied != nil && ev.Readied.ID == readiedID {
			return ev.Readied.ConditionKey, nil
		}
	}
	return "", nil
}
