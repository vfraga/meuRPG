package play

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/statblock"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// takenInTurn reads the stat block actions the combatant used in the turn that is on (statblock.TakenInTurn).
func takenInTurn(ctx context.Context, q *playdb.Queries, encounterID, actorID string) (map[string]int, error) {
	rows, err := q.ListEncounterEvents(ctx, playdb.ListEncounterEventsParams{EncounterID: &encounterID, Limit: logEventLimit})
	if err != nil {
		return nil, fmt.Errorf("read what the turn did: %w", err)
	}
	return statblock.TakenInTurn(len(rows), func(i int) (string, string, []byte) { return rows[i].ID, rows[i].Kind, rows[i].Payload }, actorID)
}

// attacksReplaced is how many attacks of an NPC's Multiattack the steps of its turn took the place of
// (combat.AttacksReplaced). The events are read for a creature with uneven routines that spent its action, and no other.
func (s *Service) attacksReplaced(ctx context.Context, tx pgx.Tx, campaignID string, who playdb.Combatant) (int, error) {
	if who.Kind != kindNPC || !who.ActionUsed {
		return 0, nil
	}
	monster, err := s.monsterKeyIn(ctx, tx, campaignID, who)
	if err != nil || monster == "" {
		return 0, err
	}
	content, err := s.roster.RulesContent(ctx, tx, campaignID)
	if err != nil {
		return 0, err
	}
	plan, ok := content.MonsterPlan(monster)
	if !ok || !combat.UnevenRoutines(plan) {
		return 0, nil
	}
	taken, err := takenInTurn(ctx, s.queriesIn(tx), who.EncounterID, who.ID)
	return combat.AttacksReplaced(plan, taken), err
}
